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
	"fmt"
	"testing"

	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/user"

	"github.com/stretchr/testify/require"
	"xorm.io/builder"
	"xorm.io/xorm"
)

func TestTicket_SetRelatedTicketsByUID(t *testing.T) {
	owner := &user.User{ID: 1}

	setup := func(t *testing.T) (s *xorm.Session, project *Project, base *Ticket) {
		t.Helper()
		db.LoadAndAssertFixtures(t)
		s = db.NewSession()

		project = &Project{Title: "set-rel project"}
		require.NoError(t, project.Create(s, owner))
		base = &Ticket{
			Title:     "set-rel base",
			ProjectID: project.ID,
			UID:       "uid-set-rel-base",
		}
		require.NoError(t, base.Create(s, owner))
		require.NoError(t, s.Commit())
		return s, project, base
	}

	createTicket := func(t *testing.T, s *xorm.Session, projectID int64, uid string) *Ticket {
		t.Helper()
		ticket := &Ticket{
			Title:     "set-rel " + uid,
			ProjectID: projectID,
			UID:       uid,
		}
		require.NoError(t, ticket.Create(s, owner))
		return ticket
	}

	relationCond := func(base, other *Ticket, kind RelationKind) map[string]interface{} {
		return map[string]interface{}{
			"ticket_id":       base.ID,
			"other_ticket_id": other.ID,
			"relation_kind":   kind,
		}
	}

	t.Run("replaces the relations of the kinds given", func(t *testing.T) {
		s, project, base := setup(t)
		defer s.Close()
		kept := createTicket(t, s, project.ID, "uid-set-rel-kept")
		stale := createTicket(t, s, project.ID, "uid-set-rel-stale")
		related := createTicket(t, s, project.ID, "uid-set-rel-related")
		for _, rel := range []*TicketRelation{
			{
				TicketID:      base.ID,
				OtherTicketID: stale.ID,
				RelationKind:  RelationKindParentticket,
			},
			{
				TicketID:      base.ID,
				OtherTicketID: related.ID,
				RelationKind:  RelationKindRelated,
			},
		} {
			require.NoError(t, rel.Create(s, owner))
		}
		require.NoError(t, s.Commit())

		_, err := base.SetRelatedTicketsByUID(s, owner, map[RelationKind][]string{
			RelationKindParentticket: {"uid-set-rel-kept"},
		})
		require.NoError(t, err)
		require.NoError(t, s.Commit())

		db.AssertExists(t, "ticket_relations", relationCond(base, kept, RelationKindParentticket), false)
		db.AssertMissing(t, "ticket_relations", relationCond(base, stale, RelationKindParentticket))
		db.AssertMissing(t, "ticket_relations", relationCond(stale, base, RelationKindSubticket))
		db.AssertExists(t, "ticket_relations", relationCond(base, related, RelationKindRelated), false)
	})

	t.Run("an empty uid list clears the kind", func(t *testing.T) {
		s, project, base := setup(t)
		defer s.Close()
		parent := createTicket(t, s, project.ID, "uid-set-rel-parent")
		rel := &TicketRelation{
			TicketID:      base.ID,
			OtherTicketID: parent.ID,
			RelationKind:  RelationKindParentticket,
		}
		require.NoError(t, rel.Create(s, owner))
		require.NoError(t, s.Commit())

		_, err := base.SetRelatedTicketsByUID(s, owner, map[RelationKind][]string{RelationKindParentticket: {}})
		require.NoError(t, err)
		require.NoError(t, s.Commit())

		db.AssertMissing(t, "ticket_relations", relationCond(base, parent, RelationKindParentticket))
	})

	t.Run("a relation the auth may not delete is skipped", func(t *testing.T) {
		s, project, base := setup(t)
		defer s.Close()
		reader := &user.User{ID: 2}
		_, err := s.Insert(&ProjectUser{
			UserID:     reader.ID,
			ProjectID:  project.ID,
			Permission: PermissionRead,
		})
		require.NoError(t, err)
		parent := createTicket(t, s, project.ID, "uid-set-rel-parent")
		rel := &TicketRelation{
			TicketID:      base.ID,
			OtherTicketID: parent.ID,
			RelationKind:  RelationKindParentticket,
		}
		require.NoError(t, rel.Create(s, owner))
		require.NoError(t, s.Commit())

		_, err = base.SetRelatedTicketsByUID(s, reader, map[RelationKind][]string{RelationKindParentticket: {}})
		require.NoError(t, err)
		require.NoError(t, s.Commit())

		db.AssertExists(t, "ticket_relations", relationCond(base, parent, RelationKindParentticket), false)
	})

	t.Run("a relation to a ticket the auth cannot read is kept", func(t *testing.T) {
		s, project, base := setup(t)
		defer s.Close()
		writer := &user.User{ID: 2}
		_, err := s.Insert(&ProjectUser{
			UserID:     writer.ID,
			ProjectID:  project.ID,
			Permission: PermissionWrite,
		})
		require.NoError(t, err)
		private := &Project{Title: "set-rel private project"}
		require.NoError(t, private.Create(s, owner))
		hidden := createTicket(t, s, private.ID, "uid-set-rel-hidden")
		rel := &TicketRelation{
			TicketID:      base.ID,
			OtherTicketID: hidden.ID,
			RelationKind:  RelationKindParentticket,
		}
		require.NoError(t, rel.Create(s, owner))
		require.NoError(t, s.Commit())

		_, err = base.SetRelatedTicketsByUID(s, writer, map[RelationKind][]string{RelationKindParentticket: {}})
		require.NoError(t, err)
		require.NoError(t, s.Commit())

		db.AssertExists(t, "ticket_relations", relationCond(base, hidden, RelationKindParentticket), false)
	})

	// GHSA-g38j-7v97-x298
	t.Run("an inaccessible uid yields a placeholder, never a relation to the foreign ticket", func(t *testing.T) {
		s, project, base := setup(t)
		defer s.Close()
		writer := &user.User{ID: 2}
		_, err := s.Insert(&ProjectUser{
			UserID:     writer.ID,
			ProjectID:  project.ID,
			Permission: PermissionWrite,
		})
		require.NoError(t, err)
		private := &Project{Title: "set-rel private project"}
		require.NoError(t, private.Create(s, owner))
		foreign := createTicket(t, s, private.ID, "uid-set-rel-foreign")
		require.NoError(t, s.Commit())

		_, err = base.SetRelatedTicketsByUID(s, writer, map[RelationKind][]string{RelationKindParentticket: {"uid-set-rel-foreign"}})
		require.NoError(t, err)
		require.NoError(t, s.Commit())

		db.AssertMissing(t, "ticket_relations", map[string]interface{}{
			"ticket_id":       base.ID,
			"other_ticket_id": foreign.ID,
		})
		db.AssertCount(t, "tickets", builder.Eq{"project_id": private.ID}, 1)
		placeholder := &Ticket{}
		found, err := s.Where(builder.Eq{
			"project_id": project.ID,
			"title":      "DUMMY-UID-uid-set-rel-foreign",
		}).Get(placeholder)
		require.NoError(t, err)
		require.True(t, found)
		db.AssertExists(t, "ticket_relations", relationCond(base, placeholder, RelationKindParentticket), false)
	})

	t.Run("an unknown uid yields a placeholder", func(t *testing.T) {
		s, project, base := setup(t)
		defer s.Close()

		_, err := base.SetRelatedTicketsByUID(s, owner, map[RelationKind][]string{RelationKindParentticket: {"uid-set-rel-unknown"}})
		require.NoError(t, err)
		require.NoError(t, s.Commit())

		placeholder := &Ticket{}
		found, err := s.Where(builder.Eq{
			"project_id": project.ID,
			"title":      "DUMMY-UID-uid-set-rel-unknown",
		}).Get(placeholder)
		require.NoError(t, err)
		require.True(t, found)
		db.AssertExists(t, "ticket_relations", relationCond(base, placeholder, RelationKindParentticket), false)
	})

	// GHSA-c934-xjq2-mrg3
	t.Run("duplicate uids create one placeholder", func(t *testing.T) {
		s, project, base := setup(t)
		defer s.Close()

		_, err := base.SetRelatedTicketsByUID(s, owner, map[RelationKind][]string{
			RelationKindParentticket: {
				"uid-dup",
				"uid-dup",
				"uid-dup",
			},
		})
		require.NoError(t, err)
		require.NoError(t, s.Commit())

		db.AssertCount(t, "tickets", builder.Eq{"project_id": project.ID, "title": "DUMMY-UID-uid-dup"}, 1)
	})

	t.Run("placeholders are capped per call", func(t *testing.T) {
		s, _, base := setup(t)
		defer s.Close()

		uids := make([]string, 0, maxRelationPlaceholders+10)
		for i := range maxRelationPlaceholders + 10 {
			uids = append(uids, fmt.Sprintf("uid-fanout-%d", i))
		}
		_, err := base.SetRelatedTicketsByUID(s, owner, map[RelationKind][]string{RelationKindParentticket: uids})
		require.NoError(t, err)
		require.NoError(t, s.Commit())

		db.AssertCount(t, "tickets", builder.Like{"title", "DUMMY-UID-uid-fanout-%"}, 50)
	})

	t.Run("existing tickets are linked beyond the placeholder cap", func(t *testing.T) {
		s, project, base := setup(t)
		defer s.Close()

		uids := make([]string, 0, maxRelationPlaceholders+10)
		existingIDs := make([]int64, 0, maxRelationPlaceholders+10)
		for i := range maxRelationPlaceholders + 10 {
			existing := createTicket(t, s, project.ID, fmt.Sprintf("uid-existing-%d", i))
			uids = append(uids, existing.UID)
			existingIDs = append(existingIDs, existing.ID)
		}
		require.NoError(t, s.Commit())

		_, err := base.SetRelatedTicketsByUID(s, owner, map[RelationKind][]string{RelationKindSubticket: uids})
		require.NoError(t, err)
		require.NoError(t, s.Commit())

		db.AssertCount(t, "ticket_relations", builder.And(
			builder.Eq{
				"ticket_id":     base.ID,
				"relation_kind": RelationKindSubticket,
			},
			builder.In("other_ticket_id", existingIDs),
		), 60)
	})
}
