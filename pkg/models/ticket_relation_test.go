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
	"fmt"
	"testing"

	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/events"
	"code.vikunja.io/api/pkg/user"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"xorm.io/xorm"
)

func TestTicketRelation_Create(t *testing.T) {
	t.Run("Normal", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		rel := TicketRelation{
			TicketID:      1,
			OtherTicketID: 2,
			RelationKind:  RelationKindSubticket,
		}
		err := rel.Create(s, &user.User{ID: 1})
		require.NoError(t, err)
		err = s.Commit()
		require.NoError(t, err)
		db.AssertExists(t, "ticket_relations", map[string]interface{}{
			"ticket_id":       1,
			"other_ticket_id": 2,
			"relation_kind":   RelationKindSubticket,
			"created_by_id":   1,
		}, false)
	})
	t.Run("link share is the event doer", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()
		events.ClearDispatchedEvents()

		share := &LinkSharing{
			ID:         2,
			ProjectID:  1,
			Permission: PermissionWrite,
		}
		rel := TicketRelation{
			TicketID:      1,
			OtherTicketID: 2,
			RelationKind:  RelationKindSubticket,
		}
		require.NoError(t, rel.Create(s, share))
		require.NoError(t, s.Commit())
		events.DispatchPending(context.Background(), s)

		dispatched := events.GetDispatchedEvents((&TicketRelationCreatedEvent{}).Name())
		require.Len(t, dispatched, 1)
		doer := dispatched[0].(*TicketRelationCreatedEvent).Doer
		require.NotNil(t, doer)
		assert.Equal(t, share.GetID(), doer.ID)
	})
	t.Run("Two Tickets In Different Projects", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		rel := TicketRelation{
			TicketID:      1,
			OtherTicketID: 32,
			RelationKind:  RelationKindSubticket,
		}
		err := rel.Create(s, &user.User{ID: 1})
		require.NoError(t, err)
		err = s.Commit()
		require.NoError(t, err)
		db.AssertExists(t, "ticket_relations", map[string]interface{}{
			"ticket_id":       1,
			"other_ticket_id": 32,
			"relation_kind":   RelationKindSubticket,
			"created_by_id":   1,
		}, false)
	})
	t.Run("Already Existing", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		rel := TicketRelation{
			TicketID:      1,
			OtherTicketID: 29,
			RelationKind:  RelationKindSubticket,
		}
		err := rel.Create(s, &user.User{ID: 1})
		require.Error(t, err)
		assert.True(t, IsErrRelationAlreadyExists(err))
	})
	t.Run("Same Ticket", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		rel := TicketRelation{
			TicketID:      1,
			OtherTicketID: 1,
		}
		err := rel.Create(s, &user.User{ID: 1})
		require.Error(t, err)
		assert.True(t, IsErrRelationTicketsCannotBeTheSame(err))
	})
	t.Run("cycle with one subticket", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		rel := TicketRelation{
			TicketID:      29,
			OtherTicketID: 1,
			RelationKind:  RelationKindSubticket,
		}
		err := rel.Create(s, &user.User{ID: 1})
		require.Error(t, err)
		assert.True(t, IsErrTicketRelationCycle(err))
	})
	t.Run("cycle with multiple subtickets", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		rel1 := TicketRelation{
			TicketID:      1,
			OtherTicketID: 2,
			RelationKind:  RelationKindSubticket,
		}
		err := rel1.Create(s, &user.User{ID: 1})
		require.NoError(t, err)
		rel2 := TicketRelation{
			TicketID:      2,
			OtherTicketID: 3,
			RelationKind:  RelationKindSubticket,
		}
		err = rel2.Create(s, &user.User{ID: 1})
		require.NoError(t, err)
		rel3 := TicketRelation{
			TicketID:      3,
			OtherTicketID: 4,
			RelationKind:  RelationKindSubticket,
		}
		err = rel3.Create(s, &user.User{ID: 1})
		require.NoError(t, err)

		// Cycle happens here
		rel4 := TicketRelation{
			TicketID:      4,
			OtherTicketID: 2,
			RelationKind:  RelationKindSubticket,
		}
		err = rel4.Create(s, &user.User{ID: 1})
		require.Error(t, err)
		assert.True(t, IsErrTicketRelationCycle(err))
	})
	t.Run("cycle with multiple subtickets tickets and relation back to parent", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		rel1 := TicketRelation{
			TicketID:      1,
			OtherTicketID: 2,
			RelationKind:  RelationKindSubticket,
		}
		err := rel1.Create(s, &user.User{ID: 1})
		require.NoError(t, err)
		rel2 := TicketRelation{
			TicketID:      2,
			OtherTicketID: 3,
			RelationKind:  RelationKindSubticket,
		}
		err = rel2.Create(s, &user.User{ID: 1})
		require.NoError(t, err)
		rel3 := TicketRelation{
			TicketID:      3,
			OtherTicketID: 4,
			RelationKind:  RelationKindSubticket,
		}
		err = rel3.Create(s, &user.User{ID: 1})
		require.NoError(t, err)

		// Cycle happens here
		rel4 := TicketRelation{
			TicketID:      4,
			OtherTicketID: 1,
			RelationKind:  RelationKindSubticket,
		}
		err = rel4.Create(s, &user.User{ID: 1})
		require.Error(t, err)
		assert.True(t, IsErrTicketRelationCycle(err))
	})
	t.Run("hierarchy too large to check", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		previous := maxTicketRelationCycleCheckVisits
		maxTicketRelationCycleCheckVisits = 2
		t.Cleanup(func() { maxTicketRelationCycleCheckVisits = previous })

		for _, pair := range [][2]int64{{1, 2}, {2, 3}} {
			rel := TicketRelation{TicketID: pair[0], OtherTicketID: pair[1], RelationKind: RelationKindSubticket}
			require.NoError(t, rel.Create(s, &user.User{ID: 1}))
		}

		rel := TicketRelation{TicketID: 3, OtherTicketID: 4, RelationKind: RelationKindSubticket}
		err := rel.Create(s, &user.User{ID: 1})
		require.Error(t, err)
		assert.Equal(t, ErrTicketRelationHierarchyTooLarge{TicketID: 1, MaxTickets: 2}, err)
	})
	t.Run("cycle with one parentticket", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		rel := TicketRelation{
			TicketID:      1,
			OtherTicketID: 29,
			RelationKind:  RelationKindParentticket,
		}
		err := rel.Create(s, &user.User{ID: 1})
		require.Error(t, err)
		assert.True(t, IsErrTicketRelationCycle(err))
	})
	t.Run("cycle with multiple parenttickets", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		rel1 := TicketRelation{
			TicketID:      1,
			OtherTicketID: 2,
			RelationKind:  RelationKindParentticket,
		}
		err := rel1.Create(s, &user.User{ID: 1})
		require.NoError(t, err)
		rel2 := TicketRelation{
			TicketID:      2,
			OtherTicketID: 3,
			RelationKind:  RelationKindParentticket,
		}
		err = rel2.Create(s, &user.User{ID: 1})
		require.NoError(t, err)
		rel3 := TicketRelation{
			TicketID:      3,
			OtherTicketID: 4,
			RelationKind:  RelationKindParentticket,
		}
		err = rel3.Create(s, &user.User{ID: 1})
		require.NoError(t, err)

		// Cycle happens here
		rel4 := TicketRelation{
			TicketID:      4,
			OtherTicketID: 2,
			RelationKind:  RelationKindParentticket,
		}
		err = rel4.Create(s, &user.User{ID: 1})
		require.Error(t, err)
		assert.True(t, IsErrTicketRelationCycle(err))
	})
	t.Run("cycle with multiple parenttickets and relation back to parent", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		rel1 := TicketRelation{
			TicketID:      1,
			OtherTicketID: 2,
			RelationKind:  RelationKindParentticket,
		}
		err := rel1.Create(s, &user.User{ID: 1})
		require.NoError(t, err)
		rel2 := TicketRelation{
			TicketID:      2,
			OtherTicketID: 3,
			RelationKind:  RelationKindParentticket,
		}
		err = rel2.Create(s, &user.User{ID: 1})
		require.NoError(t, err)
		rel3 := TicketRelation{
			TicketID:      3,
			OtherTicketID: 4,
			RelationKind:  RelationKindParentticket,
		}
		err = rel3.Create(s, &user.User{ID: 1})
		require.NoError(t, err)

		// Cycle happens here
		rel4 := TicketRelation{
			TicketID:      4,
			OtherTicketID: 1,
			RelationKind:  RelationKindParentticket,
		}
		err = rel4.Create(s, &user.User{ID: 1})
		require.Error(t, err)
		assert.True(t, IsErrTicketRelationCycle(err))
	})
}

func TestCreateTicketRelationsForImport(t *testing.T) {
	doer := &user.User{ID: 1}
	importTickets := func(t *testing.T, s *xorm.Session, count int) []*Ticket {
		tickets := make([]*Ticket, count)
		for i := range tickets {
			tickets[i] = &Ticket{Title: fmt.Sprintf("imported %d", i), RelatedTickets: RelatedTicketMap{}}
		}
		require.NoError(t, CreateTicketsForImport(s, 1, tickets, doer))
		return tickets
	}
	relate := func(ticket *Ticket, kind RelationKind, other *Ticket) {
		ticket.RelatedTickets[kind] = append(ticket.RelatedTickets[kind], other)
	}

	t.Run("long chain is not limited by the cycle check cap", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		previous := maxTicketRelationCycleCheckVisits
		maxTicketRelationCycleCheckVisits = 2
		t.Cleanup(func() { maxTicketRelationCycleCheckVisits = previous })

		tickets := importTickets(t, s, 4)
		relate(tickets[0], RelationKindSubticket, tickets[1])
		relate(tickets[1], RelationKindSubticket, tickets[2])
		relate(tickets[3], RelationKindParentticket, tickets[2])
		relate(tickets[2], RelationKindSubticket, tickets[3])
		relate(tickets[0], RelationKindRelated, tickets[3])

		require.NoError(t, CreateTicketRelationsForImport(s, tickets, doer))
		require.NoError(t, s.Commit())

		db.AssertExists(t, "ticket_relations", map[string]interface{}{
			"ticket_id":       tickets[2].ID,
			"other_ticket_id": tickets[3].ID,
			"relation_kind":   RelationKindSubticket,
		}, false)
		db.AssertExists(t, "ticket_relations", map[string]interface{}{
			"ticket_id":       tickets[3].ID,
			"other_ticket_id": tickets[2].ID,
			"relation_kind":   RelationKindParentticket,
		}, false)
	})
	t.Run("cycle", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		tickets := importTickets(t, s, 3)
		relate(tickets[0], RelationKindSubticket, tickets[1])
		relate(tickets[1], RelationKindSubticket, tickets[2])
		relate(tickets[0], RelationKindParentticket, tickets[2])

		err := CreateTicketRelationsForImport(s, tickets, doer)
		require.Error(t, err)
		assert.True(t, IsErrTicketRelationCycle(err))
		require.NoError(t, s.Commit())
		db.AssertMissing(t, "ticket_relations", map[string]interface{}{
			"ticket_id":       tickets[0].ID,
			"other_ticket_id": tickets[1].ID,
		})
	})
	t.Run("related ticket outside the batch", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		tickets := importTickets(t, s, 2)
		relate(tickets[0], RelationKindSubticket, tickets[1])
		relate(tickets[1], RelationKindSubticket, &Ticket{ID: 1})

		err := CreateTicketRelationsForImport(s, tickets, doer)
		require.Error(t, err)
		assert.False(t, IsErrTicketRelationCycle(err))
		require.NoError(t, s.Commit())
		db.AssertMissing(t, "ticket_relations", map[string]interface{}{
			"ticket_id": tickets[0].ID,
		})
	})
}

func TestTicketRelation_Delete(t *testing.T) {
	u := &user.User{ID: 1}

	t.Run("Normal", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		rel := TicketRelation{
			TicketID:      1,
			OtherTicketID: 29,
			RelationKind:  RelationKindSubticket,
		}
		err := rel.Delete(s, u)
		require.NoError(t, err)
		err = s.Commit()
		require.NoError(t, err)
		db.AssertMissing(t, "ticket_relations", map[string]interface{}{
			"ticket_id":       1,
			"other_ticket_id": 29,
			"relation_kind":   RelationKindSubticket,
		})
		db.AssertMissing(t, "ticket_relations", map[string]interface{}{
			"ticket_id":       29,
			"other_ticket_id": 1,
			"relation_kind":   RelationKindParentticket,
		})
	})
	t.Run("link share is the event doer", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()
		events.ClearDispatchedEvents()

		share := &LinkSharing{
			ID:         2,
			ProjectID:  1,
			Permission: PermissionWrite,
		}
		rel := TicketRelation{
			TicketID:      1,
			OtherTicketID: 29,
			RelationKind:  RelationKindSubticket,
		}
		require.NoError(t, rel.Delete(s, share))
		require.NoError(t, s.Commit())
		events.DispatchPending(context.Background(), s)

		dispatched := events.GetDispatchedEvents((&TicketRelationDeletedEvent{}).Name())
		require.Len(t, dispatched, 1)
		doer := dispatched[0].(*TicketRelationDeletedEvent).Doer
		require.NotNil(t, doer)
		assert.Equal(t, share.GetID(), doer.ID)
	})
	t.Run("Not existing", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		rel := TicketRelation{
			TicketID:      9999,
			OtherTicketID: 3,
			RelationKind:  RelationKindSubticket,
		}
		err := rel.Delete(s, u)
		require.Error(t, err)
		assert.True(t, IsErrRelationDoesNotExist(err))
	})
}

func TestTicketRelation_CanDelete(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	s := db.NewSession()
	defer s.Close()

	u1 := &user.User{ID: 1}
	u2 := &user.User{ID: 2}

	sharedProject := &Project{Title: "CanDelete shared project"}
	require.NoError(t, sharedProject.Create(s, u1))
	_, err := s.Insert(&ProjectUser{UserID: u2.ID, ProjectID: sharedProject.ID, Permission: PermissionWrite})
	require.NoError(t, err)

	baseTicket := &Ticket{Title: "CanDelete base", ProjectID: sharedProject.ID}
	require.NoError(t, baseTicket.Create(s, u1))

	privateProject := &Project{Title: "CanDelete private project"}
	require.NoError(t, privateProject.Create(s, u1))
	otherTicket := &Ticket{Title: "CanDelete other", ProjectID: privateProject.ID}
	require.NoError(t, otherTicket.Create(s, u1))

	rel := &TicketRelation{
		TicketID:      baseTicket.ID,
		OtherTicketID: otherTicket.ID,
		RelationKind:  RelationKindSubticket,
	}
	require.NoError(t, rel.Create(s, u1))
	require.NoError(t, s.Commit())

	t.Run("writer without access to the other ticket", func(t *testing.T) {
		can, err := rel.CanDelete(s, u2)
		require.NoError(t, err)
		require.False(t, can, "deleting a relation to a ticket the caller cannot read must be denied")
	})

	t.Run("writer with access to both tickets", func(t *testing.T) {
		can, err := rel.CanDelete(s, u1)
		require.NoError(t, err)
		require.True(t, can)
	})
}

func TestTicketRelation_CanCreate(t *testing.T) {
	t.Run("Normal", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		rel := TicketRelation{
			TicketID:      1,
			OtherTicketID: 2,
			RelationKind:  RelationKindSubticket,
		}
		can, err := rel.CanCreate(s, &user.User{ID: 1})
		require.NoError(t, err)
		assert.True(t, can)
	})
	t.Run("Two tickets on different projects", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		rel := TicketRelation{
			TicketID:      1,
			OtherTicketID: 32,
			RelationKind:  RelationKindSubticket,
		}
		can, err := rel.CanCreate(s, &user.User{ID: 1})
		require.NoError(t, err)
		assert.True(t, can)
	})
	t.Run("No update permissions on base ticket", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		rel := TicketRelation{
			TicketID:      14,
			OtherTicketID: 1,
			RelationKind:  RelationKindSubticket,
		}
		can, err := rel.CanCreate(s, &user.User{ID: 1})
		require.NoError(t, err)
		assert.False(t, can)
	})
	t.Run("No update permissions on base ticket, but read permissions", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		rel := TicketRelation{
			TicketID:      15,
			OtherTicketID: 1,
			RelationKind:  RelationKindSubticket,
		}
		can, err := rel.CanCreate(s, &user.User{ID: 1})
		require.NoError(t, err)
		assert.False(t, can)
	})
	t.Run("No read permissions on other ticket", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		rel := TicketRelation{
			TicketID:      1,
			OtherTicketID: 14,
			RelationKind:  RelationKindSubticket,
		}
		can, err := rel.CanCreate(s, &user.User{ID: 1})
		require.NoError(t, err)
		assert.False(t, can)
	})
	t.Run("Nonexisting base ticket", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		rel := TicketRelation{
			TicketID:      999999,
			OtherTicketID: 1,
			RelationKind:  RelationKindSubticket,
		}
		can, err := rel.CanCreate(s, &user.User{ID: 1})
		require.Error(t, err)
		assert.True(t, IsErrTicketDoesNotExist(err))
		assert.False(t, can)
	})
	t.Run("Nonexisting other ticket", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		rel := TicketRelation{
			TicketID:      1,
			OtherTicketID: 999999,
			RelationKind:  RelationKindSubticket,
		}
		can, err := rel.CanCreate(s, &user.User{ID: 1})
		require.Error(t, err)
		assert.True(t, IsErrTicketDoesNotExist(err))
		assert.False(t, can)
	})
}
