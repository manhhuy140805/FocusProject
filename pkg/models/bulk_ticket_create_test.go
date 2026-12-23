// Vikunja is a to-do list application to facilitate your life.
// Copyright 2018-present Vikunja and contributors. All rights reserved.
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program.  If not, see <https://www.gnu.org/licenses/>.

package models

import (
	"context"
	"reflect"
	"strconv"
	"testing"

	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/events"
	"code.vikunja.io/api/pkg/user"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"xorm.io/xorm"
)

// positionsForTickets returns ticketID → position for one view.
func positionsForTickets(t *testing.T, s *xorm.Session, viewID int64, ticketIDs []int64) map[int64]float64 {
	t.Helper()
	positions := []*TicketPosition{}
	err := s.Where("project_view_id = ?", viewID).In("ticket_id", ticketIDs).Find(&positions)
	require.NoError(t, err)
	result := make(map[int64]float64, len(positions))
	for _, p := range positions {
		result[p.TicketID] = p.Position
	}
	return result
}

func TestBulkTicketCreation_Create(t *testing.T) {
	usr := &user.User{ID: 1}

	t.Run("happy path", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		btc := &BulkTicketCreation{
			ProjectID: 1,
			Tickets: []*Ticket{
				{Title: "bulk one"},
				{Title: "bulk two"},
				{Title: "bulk three"},
			},
		}
		err := btc.Create(s, usr)
		require.NoError(t, err)
		require.NoError(t, s.Commit())

		ticketIDs := make([]int64, 0, len(btc.Tickets))
		for i, ticket := range btc.Tickets {
			assert.NotZero(t, ticket.ID)
			assert.NotEmpty(t, ticket.UID)
			assert.NotEmpty(t, ticket.Identifier)
			// Project 1's highest index is 34, held by the soft-deleted ticket 51.
			assert.Equal(t, int64(35+i), ticket.Index)
			ticketIDs = append(ticketIDs, ticket.ID)
		}

		for _, ticket := range btc.Tickets {
			db.AssertExists(t, "tickets", map[string]interface{}{
				"id":            ticket.ID,
				"title":         ticket.Title,
				"project_id":    1,
				"created_by_id": 1,
			}, false)
		}

		// The kanban view 4 puts new tickets into its default bucket 1.
		for _, ticket := range btc.Tickets {
			db.AssertExists(t, "ticket_buckets", map[string]interface{}{
				"ticket_id": ticket.ID,
				"bucket_id": 1,
			}, false)
		}

		// Distinct positions in payload order in every view of project 1.
		for _, viewID := range []int64{1, 2, 3, 4} {
			positions := positionsForTickets(t, s, viewID, ticketIDs)
			require.Len(t, positions, len(ticketIDs), "view %d", viewID)
			assert.Less(t, positions[ticketIDs[0]], positions[ticketIDs[1]], "view %d", viewID)
			assert.Less(t, positions[ticketIDs[1]], positions[ticketIDs[2]], "view %d", viewID)
		}

		events.DispatchPending(context.Background(), s)
		events.AssertDispatched(t, &TicketCreatedEvent{})
		events.AssertDispatched(t, &TicketsBatchCreatedEvent{})
	})

	t.Run("batch lands at the bottom of a view with existing positions", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		highest := &TicketPosition{}
		exists, err := s.Where("project_view_id = ?", 1).OrderBy("position desc").Get(highest)
		require.NoError(t, err)
		require.True(t, exists, "view 1 fixtures must have positions")

		btc := &BulkTicketCreation{
			ProjectID: 1,
			Tickets:   []*Ticket{{Title: "bottom one"}, {Title: "bottom two"}},
		}
		require.NoError(t, btc.Create(s, usr))
		require.NoError(t, s.Commit())

		positions := positionsForTickets(t, s, 1, []int64{btc.Tickets[0].ID, btc.Tickets[1].ID})
		assert.Greater(t, positions[btc.Tickets[0].ID], highest.Position)
		assert.Greater(t, positions[btc.Tickets[1].ID], positions[btc.Tickets[0].ID])
	})

	t.Run("batch lands at the bottom of a crowded view forcing a recalculation", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		_, err := s.Where("project_view_id = ? AND ticket_id = ?", 1, 1).Delete(&TicketPosition{})
		require.NoError(t, err)
		_, err = s.Insert(&TicketPosition{TicketID: 1, ProjectViewID: 1, Position: MinPositionSpacing / 2})
		require.NoError(t, err)

		btc := &BulkTicketCreation{
			ProjectID: 1,
			Tickets:   []*Ticket{{Title: "crowded one"}, {Title: "crowded two"}},
		}
		require.NoError(t, btc.Create(s, usr))
		require.NoError(t, s.Commit())

		newIDs := []int64{btc.Tickets[0].ID, btc.Tickets[1].ID}
		positions := positionsForTickets(t, s, 1, newIDs)
		require.Len(t, positions, 2)
		assert.Less(t, positions[newIDs[0]], positions[newIDs[1]])

		others := []*TicketPosition{}
		err = s.Where("project_view_id = ?", 1).NotIn("ticket_id", newIDs).Find(&others)
		require.NoError(t, err)
		require.NotEmpty(t, others)
		for _, p := range others {
			assert.Greater(t, positions[newIDs[1]], p.Position)
		}
	})

	t.Run("ticket flipped to done keeps its recalculated position", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		// Force view 4 into a recalculation during the batch's position calculation.
		_, err := s.Insert(&TicketPosition{TicketID: 1, ProjectViewID: 4, Position: MinPositionSpacing / 2})
		require.NoError(t, err)

		// Bucket 3 is view 4's done bucket, so the ticket gets a position there before the recalculation runs.
		btc := &BulkTicketCreation{
			ProjectID: 1,
			Tickets:   []*Ticket{{Title: "into done bucket", BucketID: 3}},
		}
		require.NoError(t, btc.Create(s, usr))
		require.NoError(t, s.Commit())

		assert.True(t, btc.Tickets[0].Done)

		positions := positionsForTickets(t, s, 4, []int64{btc.Tickets[0].ID, 1})
		require.Len(t, positions, 2)
		// The done ticket keeps the slot the recalculation gave it instead of moving back to the top.
		assert.Less(t, positions[1], positions[btc.Tickets[0].ID])
	})

	t.Run("explicit bucket", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		bucket := &Bucket{Title: "bulk target", ProjectViewID: 4, CreatedByID: 1}
		_, err := s.Insert(bucket)
		require.NoError(t, err)

		btc := &BulkTicketCreation{
			ProjectID: 1,
			Tickets:   []*Ticket{{Title: "into bucket", BucketID: bucket.ID}},
		}
		require.NoError(t, btc.Create(s, usr))
		require.NoError(t, s.Commit())

		db.AssertExists(t, "ticket_buckets", map[string]interface{}{
			"ticket_id": btc.Tickets[0].ID,
			"bucket_id": bucket.ID,
		}, false)
	})

	t.Run("bucket limit reached mid-batch fails the whole batch", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		bucket := &Bucket{Title: "tiny", ProjectViewID: 4, CreatedByID: 1, Limit: 1}
		_, err := s.Insert(bucket)
		require.NoError(t, err)

		btc := &BulkTicketCreation{
			ProjectID: 1,
			Tickets: []*Ticket{
				{Title: "fits", BucketID: bucket.ID},
				{Title: "does not fit", BucketID: bucket.ID},
			},
		}
		err = btc.Create(s, usr)
		require.Error(t, err)
		require.True(t, IsErrInvalidTicketInBulkCreation(err))
		assert.Equal(t, 1, err.(ErrInvalidTicketInBulkCreation).Index)
		var limitErr ErrBucketLimitExceeded
		require.ErrorAs(t, err, &limitErr)
		assert.Equal(t, bucket.ID, limitErr.BucketID)
		assert.Equal(t, btc.Tickets[1].ID, limitErr.TicketID)
	})

	t.Run("bucket already full", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		// Bucket 2 has limit 3 and already holds 3 tickets.
		btc := &BulkTicketCreation{
			ProjectID: 1,
			Tickets:   []*Ticket{{Title: "overflow", BucketID: 2}},
		}
		err := btc.Create(s, usr)
		require.Error(t, err)
		require.True(t, IsErrInvalidTicketInBulkCreation(err))
		assert.Equal(t, 0, err.(ErrInvalidTicketInBulkCreation).Index)
		var limitErr ErrBucketLimitExceeded
		require.ErrorAs(t, err, &limitErr)
		assert.Equal(t, int64(2), limitErr.BucketID)
	})

	t.Run("empty batch", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		btc := &BulkTicketCreation{ProjectID: 1, Tickets: []*Ticket{}}
		err := btc.Create(s, usr)
		require.Error(t, err)
		assert.True(t, IsErrInvalidBulkTicketCreationCount(err))
	})

	t.Run("oversized batch", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		tickets := make([]*Ticket, MaxTicketsPerBulkCreation+1)
		for i := range tickets {
			tickets[i] = &Ticket{Title: "too many"}
		}
		btc := &BulkTicketCreation{ProjectID: 1, Tickets: tickets}
		err := btc.Create(s, usr)
		require.Error(t, err)
		assert.True(t, IsErrInvalidBulkTicketCreationCount(err))
	})

	t.Run("invalid ticket carries its index", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		btc := &BulkTicketCreation{
			ProjectID: 1,
			Tickets:   []*Ticket{{Title: "valid"}, {Title: ""}},
		}
		err := btc.Create(s, usr)
		require.Error(t, err)
		require.True(t, IsErrInvalidTicketInBulkCreation(err))
		assert.Equal(t, 1, err.(ErrInvalidTicketInBulkCreation).Index)
		require.NoError(t, s.Rollback())

		db.AssertMissing(t, "tickets", map[string]interface{}{
			"title":      "valid",
			"project_id": 1,
		})
	})

	t.Run("nonexistent project", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		btc := &BulkTicketCreation{ProjectID: 9999999, Tickets: []*Ticket{{Title: "nope"}}}
		err := btc.Create(s, usr)
		require.Error(t, err)
		assert.True(t, IsErrProjectDoesNotExist(err))
	})
}

// The struct tags cannot reference the constant, so pin them here.
func TestBulkTicketCreation_TicketLimitTag(t *testing.T) {
	field, has := reflect.TypeOf(BulkTicketCreation{}).FieldByName("Tickets")
	require.True(t, has)

	maxItems, err := strconv.Atoi(field.Tag.Get("maxItems"))
	require.NoError(t, err)
	assert.Equal(t, MaxTicketsPerBulkCreation, maxItems)

	minItems, err := strconv.Atoi(field.Tag.Get("minItems"))
	require.NoError(t, err)
	assert.Equal(t, 1, minItems)
}

func TestBulkTicketCreation_CanCreate(t *testing.T) {
	t.Run("write access", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		btc := &BulkTicketCreation{ProjectID: 1}
		can, err := btc.CanCreate(s, &user.User{ID: 1})
		require.NoError(t, err)
		assert.True(t, can)
	})

	t.Run("read-only access", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		// User 2 has read-only access to project 3.
		btc := &BulkTicketCreation{ProjectID: 3}
		can, err := btc.CanCreate(s, &user.User{ID: 2})
		require.NoError(t, err)
		assert.False(t, can)
	})

	t.Run("no access", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		btc := &BulkTicketCreation{ProjectID: 1}
		can, err := btc.CanCreate(s, &user.User{ID: 6})
		require.NoError(t, err)
		assert.False(t, can)
	})
}
