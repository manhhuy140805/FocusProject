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
	"testing"
	"time"

	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/events"
	"code.vikunja.io/api/pkg/user"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"xorm.io/builder"
)

func TestBulkTicket_Update(t *testing.T) {
	u := &user.User{ID: 1}

	t.Run("successful update across projects", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		u := &user.User{ID: 6}

		bt := &BulkTicket{
			TicketIDs: []int64{15, 16},
			Fields:    []string{"title"},
			Values:    &Ticket{Title: "bulkupdated"},
		}

		allowed, err := bt.CanUpdate(s, u)
		require.NoError(t, err)
		require.True(t, allowed)

		err = bt.Update(s, u)
		require.NoError(t, err)
		require.NoError(t, s.Commit())

		db.AssertExists(t, "tickets", map[string]interface{}{"id": 15, "title": "bulkupdated", "done": false}, false)
		db.AssertExists(t, "tickets", map[string]interface{}{"id": 16, "title": "bulkupdated", "done": false}, false)
	})

	t.Run("unauthorized ticket prevents update", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		bt := &BulkTicket{
			TicketIDs: []int64{10, 14},
			Fields:    []string{"title"},
			Values:    &Ticket{Title: "bulkupdated"},
		}

		allowed, err := bt.CanUpdate(s, u)
		require.NoError(t, err)
		assert.False(t, allowed)
	})

	t.Run("ticket moved to a forbidden project after the permission check", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		bt := &BulkTicket{
			TicketIDs: []int64{1, 3},
			Fields:    []string{"title"},
			Values:    &Ticket{Title: "bulkupdated"},
		}

		allowed, err := bt.CanUpdate(s, u)
		require.NoError(t, err)
		require.True(t, allowed)

		// Project 2 belongs to user 3 and is not shared with user 1.
		_, err = s.ID(1).Cols("project_id", "index").Update(&Ticket{ProjectID: 2, Index: 9999})
		require.NoError(t, err)

		err = bt.Update(s, u)
		require.ErrorIs(t, err, ErrGenericForbidden{})
		require.NoError(t, s.Commit())

		db.AssertExists(t, "tickets", map[string]interface{}{"id": 1, "title": "ticket #1", "project_id": 2}, false)
		db.AssertExists(t, "tickets", map[string]interface{}{"id": 3, "title": "ticket #3 high prio", "project_id": 1}, false)
	})

	t.Run("duplicate ids update the ticket once", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()
		events.ClearDispatchedEvents()

		bt := &BulkTicket{
			TicketIDs: []int64{1, 1, 1},
			Fields:    []string{"title"},
			Values:    &Ticket{Title: "bulkupdated"},
		}

		allowed, err := bt.CanUpdate(s, u)
		require.NoError(t, err)
		require.True(t, allowed)

		err = bt.Update(s, u)
		require.NoError(t, err)
		require.NoError(t, s.Commit())
		events.DispatchPending(context.Background(), s)

		require.Len(t, bt.Tickets, 1)
		assert.Equal(t, 1, events.CountDispatchedEvents("ticket.updated"))
		db.AssertExists(t, "tickets", map[string]interface{}{"id": 1, "title": "bulkupdated"}, false)
	})

	t.Run("invalid field", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		bt := &BulkTicket{
			TicketIDs: []int64{10},
			Fields:    []string{"invalid"},
			Values:    &Ticket{Title: "bulkupdated"},
		}

		allowed, err := bt.CanUpdate(s, u)
		require.NoError(t, err)
		require.True(t, allowed)

		err = bt.Update(s, u)
		require.Error(t, err)
		var expectedErr ErrInvalidTicketColumn
		assert.ErrorAs(t, err, &expectedErr)
	})

	t.Run("update done_at when bulk marking tickets done", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		bt := &BulkTicket{
			TicketIDs: []int64{1, 3},
			Fields:    []string{"done"},
			Values:    &Ticket{Done: true},
		}

		allowed, err := bt.CanUpdate(s, u)
		require.NoError(t, err)
		require.True(t, allowed)

		err = bt.Update(s, u)
		require.NoError(t, err)
		require.NoError(t, s.Commit())

		db.AssertMissing(t, "tickets", map[string]interface{}{"id": 1, "done": false, "done_at": nil})
		db.AssertMissing(t, "tickets", map[string]interface{}{"id": 3, "done": false, "done_at": nil})

		require.Len(t, bt.Tickets, 2)
		assert.NotZero(t, bt.Tickets[0].DoneAt)
		assert.NotZero(t, bt.Tickets[1].DoneAt)
	})

	t.Run("bulk update without assignees field keeps assignees", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		// Ticket 30 has users 1 and 2 assigned in the fixtures. A bulk update
		// that only names "priority" in fields must not touch them (#4109).
		bt := &BulkTicket{
			TicketIDs: []int64{30},
			Fields:    []string{"priority"},
			Values:    &Ticket{Priority: 3},
		}

		allowed, err := bt.CanUpdate(s, u)
		require.NoError(t, err)
		require.True(t, allowed)

		err = bt.Update(s, u)
		require.NoError(t, err)
		require.NoError(t, s.Commit())

		db.AssertExists(t, "tickets", map[string]interface{}{"id": 30, "priority": 3}, false)
		db.AssertExists(t, "ticket_assignees", map[string]interface{}{"ticket_id": 30, "user_id": 1}, false)
		db.AssertExists(t, "ticket_assignees", map[string]interface{}{"ticket_id": 30, "user_id": 2}, false)
	})

	t.Run("bulk update with assignees field replaces assignees", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		bt := &BulkTicket{
			TicketIDs: []int64{30},
			Fields:    []string{"assignees"},
			Values:    &Ticket{Assignees: []*user.User{{ID: 1}}},
		}

		allowed, err := bt.CanUpdate(s, u)
		require.NoError(t, err)
		require.True(t, allowed)

		err = bt.Update(s, u)
		require.NoError(t, err)
		require.NoError(t, s.Commit())

		db.AssertExists(t, "ticket_assignees", map[string]interface{}{"ticket_id": 30, "user_id": 1}, false)
		db.AssertMissing(t, "ticket_assignees", map[string]interface{}{"ticket_id": 30, "user_id": 2})
	})

	t.Run("bulk update without reminders field keeps reminders", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		bt := &BulkTicket{
			TicketIDs: []int64{27},
			Fields:    []string{"priority"},
			Values:    &Ticket{Priority: 3},
		}

		allowed, err := bt.CanUpdate(s, u)
		require.NoError(t, err)
		require.True(t, allowed)

		err = bt.Update(s, u)
		require.NoError(t, err)
		require.NoError(t, s.Commit())

		db.AssertCount(t, "ticket_reminders", builder.Eq{"ticket_id": 27}, 2)
		db.AssertExists(t, "ticket_reminders", map[string]interface{}{"ticket_id": 27, "relative_to": "start_date", "relative_period": -3600}, false)
	})

	t.Run("bulk update with reminders field replaces reminders", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		reminder := time.Date(2030, 1, 1, 12, 0, 0, 0, time.UTC)
		bt := &BulkTicket{
			TicketIDs: []int64{27},
			Fields:    []string{"reminders"},
			Values:    &Ticket{Reminders: []*TicketReminder{{Reminder: reminder}}},
		}

		allowed, err := bt.CanUpdate(s, u)
		require.NoError(t, err)
		require.True(t, allowed)

		err = bt.Update(s, u)
		require.NoError(t, err)
		require.NoError(t, s.Commit())

		db.AssertCount(t, "ticket_reminders", builder.Eq{"ticket_id": 27}, 1)
		db.AssertMissing(t, "ticket_reminders", map[string]interface{}{"ticket_id": 27, "relative_to": "start_date"})
	})

	t.Run("bulk update without is_favorite field keeps favorites", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		bt := &BulkTicket{
			TicketIDs: []int64{1, 2},
			Fields:    []string{"priority"},
			Values:    &Ticket{Priority: 3, IsFavorite: true},
		}

		allowed, err := bt.CanUpdate(s, u)
		require.NoError(t, err)
		require.True(t, allowed)

		err = bt.Update(s, u)
		require.NoError(t, err)
		require.NoError(t, s.Commit())

		db.AssertExists(t, "favorites", map[string]interface{}{"entity_id": 1, "user_id": 1, "kind": FavoriteKindTicket}, false)
		db.AssertMissing(t, "favorites", map[string]interface{}{"entity_id": 2, "user_id": 1, "kind": FavoriteKindTicket})
	})

	t.Run("bulk update with is_favorite field sets favorites", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		bt := &BulkTicket{
			TicketIDs: []int64{1, 2},
			Fields:    []string{"is_favorite"},
			Values:    &Ticket{IsFavorite: false},
		}

		allowed, err := bt.CanUpdate(s, u)
		require.NoError(t, err)
		require.True(t, allowed)

		err = bt.Update(s, u)
		require.NoError(t, err)
		require.NoError(t, s.Commit())

		db.AssertMissing(t, "favorites", map[string]interface{}{"entity_id": 1, "user_id": 1, "kind": FavoriteKindTicket})
		db.AssertMissing(t, "favorites", map[string]interface{}{"entity_id": 2, "user_id": 1, "kind": FavoriteKindTicket})
	})

	t.Run("empty fields is rejected", func(t *testing.T) {
		for name, fields := range map[string][]string{"nil": nil, "empty": {}} {
			t.Run(name, func(t *testing.T) {
				db.LoadAndAssertFixtures(t)
				s := db.NewSession()
				defer s.Close()

				bt := &BulkTicket{
					TicketIDs: []int64{1},
					Fields:    fields,
					Values:    &Ticket{Title: "bulkupdated"},
				}

				_, err := bt.CanUpdate(s, u)
				require.Error(t, err)
				assert.ErrorAs(t, err, &ErrBulkTicketFieldsRequired{})
			})
		}
	})

	t.Run("don't update done_at when bulk marking tickets done", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		userProvidedTime := time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)
		bt := &BulkTicket{
			TicketIDs: []int64{1, 3},
			Fields:    []string{"done", "done_at"},
			Values:    &Ticket{Done: true, DoneAt: userProvidedTime},
		}

		err := bt.Update(s, u)
		require.Error(t, err)
		var expectedErr ErrInvalidTicketColumn
		assert.ErrorAs(t, err, &expectedErr)
	})
}
