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
	"testing"

	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/user"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"xorm.io/xorm"
)

type subticketAccessEnv struct {
	s           *xorm.Session
	owner       *user.User
	reader      *user.User
	shared      *Project
	crossShared *Project
	private     *Project
	ticketA     *Ticket // in shared, root of the subticket tree
}

func setupSubticketAccessEnv(t *testing.T) *subticketAccessEnv {
	t.Helper()
	db.LoadAndAssertFixtures(t)
	s := db.NewSession()

	owner := &user.User{ID: 1}
	reader := &user.User{ID: 2}

	shared := &Project{Title: "subticket-access shared"}
	require.NoError(t, shared.Create(s, owner))
	_, err := s.Insert(&ProjectUser{UserID: reader.ID, ProjectID: shared.ID, Permission: PermissionWrite})
	require.NoError(t, err)

	crossShared := &Project{Title: "subticket-access cross shared"}
	require.NoError(t, crossShared.Create(s, owner))
	_, err = s.Insert(&ProjectUser{UserID: reader.ID, ProjectID: crossShared.ID, Permission: PermissionRead})
	require.NoError(t, err)

	private := &Project{Title: "subticket-access private"}
	require.NoError(t, private.Create(s, owner))

	ticketA := &Ticket{Title: "subticket-access root", ProjectID: shared.ID}
	require.NoError(t, ticketA.Create(s, owner))
	require.NoError(t, s.Commit())

	return &subticketAccessEnv{
		s:           s,
		owner:       owner,
		reader:      reader,
		shared:      shared,
		crossShared: crossShared,
		private:     private,
		ticketA:     ticketA,
	}
}

func (e *subticketAccessEnv) newTicket(t *testing.T, title string, project *Project) *Ticket {
	t.Helper()
	ticket := &Ticket{Title: title, ProjectID: project.ID}
	require.NoError(t, ticket.Create(e.s, e.owner))
	return ticket
}

func (e *subticketAccessEnv) insertSubticketRelation(t *testing.T, parent, child *Ticket) {
	t.Helper()
	_, err := e.s.Insert(&TicketRelation{
		TicketID:      parent.ID,
		OtherTicketID: child.ID,
		RelationKind:  RelationKindSubticket,
		CreatedByID:   e.owner.ID,
	})
	require.NoError(t, err)
	_, err = e.s.Insert(&TicketRelation{
		TicketID:      child.ID,
		OtherTicketID: parent.ID,
		RelationKind:  RelationKindParentticket,
		CreatedByID:   e.owner.ID,
	})
	require.NoError(t, err)
	require.NoError(t, e.s.Commit())
}

func (e *subticketAccessEnv) expandForReader(t *testing.T) []*Ticket {
	t.Helper()
	tickets, _, _, err := getRawTicketsForProjects(e.s, []*Project{e.shared}, e.reader, &ticketSearchOptions{
		expand: []TicketCollectionExpandable{TicketCollectionExpandSubtickets},
	})
	require.NoError(t, err)
	return tickets
}

func ticketIDsOf(tickets []*Ticket) map[int64]bool {
	ids := make(map[int64]bool, len(tickets))
	for _, t := range tickets {
		ids[t.ID] = true
	}
	return ids
}

// Guards inaccessible subticket traversal (GHSA-3hc7-r24j-rpwc).
func TestExpandSubtickets_PrivateSubtreeExcluded(t *testing.T) {
	env := setupSubticketAccessEnv(t)
	defer env.s.Close()

	privateSub := env.newTicket(t, "private subticket", env.private)
	privateSubSub := env.newTicket(t, "private sub-subticket", env.private)
	publicSub := env.newTicket(t, "public subticket", env.shared)
	env.insertSubticketRelation(t, env.ticketA, privateSub)
	env.insertSubticketRelation(t, privateSub, privateSubSub)
	env.insertSubticketRelation(t, env.ticketA, publicSub)

	tickets := env.expandForReader(t)
	ids := ticketIDsOf(tickets)
	assert.Contains(t, ids, env.ticketA.ID, "the root ticket must be returned")
	assert.Contains(t, ids, publicSub.ID, "a readable subticket must be returned")
	assert.NotContains(t, ids, privateSub.ID, "a subticket the caller cannot read must not be returned")
	assert.NotContains(t, ids, privateSubSub.ID, "the subtree behind an inaccessible ticket must not be returned")
}

func TestExpandSubtickets_CrossProjectChildIncluded(t *testing.T) {
	env := setupSubticketAccessEnv(t)
	defer env.s.Close()

	crossSub := env.newTicket(t, "cross-project subticket", env.crossShared)
	env.insertSubticketRelation(t, env.ticketA, crossSub)

	tickets := env.expandForReader(t)
	ids := ticketIDsOf(tickets)
	assert.Contains(t, ids, env.ticketA.ID)
	assert.Contains(t, ids, crossSub.ID, "a readable subticket in another project must be returned")
}

func TestExpandSubtickets_CycleTerminates(t *testing.T) {
	env := setupSubticketAccessEnv(t)
	defer env.s.Close()

	loopB := env.newTicket(t, "cycle b", env.shared)
	env.insertSubticketRelation(t, env.ticketA, loopB)
	_, err := env.s.Insert(&TicketRelation{
		TicketID:      loopB.ID,
		OtherTicketID: env.ticketA.ID,
		RelationKind:  RelationKindSubticket,
		CreatedByID:   env.owner.ID,
	})
	require.NoError(t, err)
	require.NoError(t, env.s.Commit())

	tickets := env.expandForReader(t)
	counts := map[int64]int{}
	for _, t := range tickets {
		counts[t.ID]++
	}
	assert.Equal(t, 1, counts[env.ticketA.ID], "a ticket in a relation cycle must be returned exactly once")
	assert.Equal(t, 1, counts[loopB.ID], "a ticket in a relation cycle must be returned exactly once")
}

func TestExpandSubtickets_FavoritedInaccessibleParentKeepsChildRoot(t *testing.T) {
	env := setupSubticketAccessEnv(t)
	defer env.s.Close()

	favoritedParent := env.newTicket(t, "favorited parent", env.private)
	child := env.newTicket(t, "accessible child", env.shared)

	_, err := env.s.Insert(&TicketRelation{
		TicketID:      child.ID,
		OtherTicketID: favoritedParent.ID,
		RelationKind:  RelationKindParentticket,
		CreatedByID:   env.owner.ID,
	})
	require.NoError(t, err)
	_, err = env.s.Insert(&Favorite{
		UserID:   env.reader.ID,
		Kind:     FavoriteKindTicket,
		EntityID: favoritedParent.ID,
	})
	require.NoError(t, err)
	require.NoError(t, env.s.Commit())

	plain, _, _, err := getRawTicketsForProjects(env.s, []*Project{env.shared}, env.reader, &ticketSearchOptions{})
	require.NoError(t, err)
	require.Contains(t, ticketIDsOf(plain), child.ID)

	expanded, _, _, err := getRawTicketsForProjects(env.s, []*Project{env.shared}, env.reader, &ticketSearchOptions{
		expand: []TicketCollectionExpandable{TicketCollectionExpandSubtickets},
	})
	require.NoError(t, err)
	assert.Contains(t, ticketIDsOf(expanded), child.ID,
		"an accessible child of an inaccessible favorited parent must remain a root and be returned")
	assert.NotContains(t, ticketIDsOf(expanded), favoritedParent.ID,
		"the inaccessible favorited parent itself must never be returned")
}
