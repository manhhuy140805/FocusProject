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
)

func TestAddRelatedTicketsToTickets_InheritedProjectAccess(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	s := db.NewSession()
	defer s.Close()

	// User 14 has access to project 41 via team 16.
	// Project 42 is a child of project 41.
	// Ticket 49 is in project 41, ticket 50 is in project 42.
	// Ticket 49 has a subticket relation to ticket 50.
	// User 14 should see ticket 50 as a related ticket of ticket 49
	// because they inherit access to project 42 through project 41.
	u := &user.User{ID: 14}

	ticketMap := map[int64]*Ticket{
		49: {
			ID:             49,
			ProjectID:      41,
			RelatedTickets: make(RelatedTicketMap),
		},
	}
	ticketIDs := []int64{49}

	err := addRelatedTicketsToTickets(s, ticketIDs, ticketMap, u, nil)
	require.NoError(t, err)

	foundTicket50 := false
	for _, relatedTickets := range ticketMap[49].RelatedTickets {
		for _, rt := range relatedTickets {
			if rt.ID == 50 {
				foundTicket50 = true
			}
		}
	}

	assert.True(t, foundTicket50, "Ticket 50 (child project 42) should be visible via inherited access from parent project 41")
}

func TestAddRelatedTicketsToTickets_NoAccessToHierarchy(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	s := db.NewSession()
	defer s.Close()

	// User 13 has NO access to project 41 or 42.
	// They should NOT see ticket 50 even though a relation exists.
	u := &user.User{ID: 13}

	ticketMap := map[int64]*Ticket{
		49: {
			ID:             49,
			ProjectID:      41,
			RelatedTickets: make(RelatedTicketMap),
		},
	}
	ticketIDs := []int64{49}

	err := addRelatedTicketsToTickets(s, ticketIDs, ticketMap, u, nil)
	require.NoError(t, err)

	foundTicket50 := false
	for _, relatedTickets := range ticketMap[49].RelatedTickets {
		for _, rt := range relatedTickets {
			if rt.ID == 50 {
				foundTicket50 = true
			}
		}
	}

	assert.False(t, foundTicket50, "Ticket 50 should NOT be visible to user 13 who has no access to the hierarchy")
}

func TestAddRelatedTicketsToTickets_FiltersInaccessibleProjects(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	s := db.NewSession()
	defer s.Close()

	u := &user.User{ID: 1}

	// Ticket 1 is in project 1 (owned by user 1).
	// The fixture adds a "related" relation from ticket 1 -> ticket 41.
	// Ticket 41 is in project 36 (owned by user 15, not shared with user 1).
	// User 1 should NOT see ticket 41 in the related tickets.

	ticketMap := map[int64]*Ticket{
		1: {
			ID:             1,
			ProjectID:      1,
			RelatedTickets: make(RelatedTicketMap),
		},
	}
	ticketIDs := []int64{1}

	err := addRelatedTicketsToTickets(s, ticketIDs, ticketMap, u, nil)
	require.NoError(t, err)

	// Ticket 29 is in project 1 (same project, user 1 has access) — should be present
	foundTicket29 := false
	// Ticket 41 is in project 36 (user 1 has no access) — must NOT be present
	foundTicket41 := false

	for _, relatedTickets := range ticketMap[1].RelatedTickets {
		for _, rt := range relatedTickets {
			if rt.ID == 29 {
				foundTicket29 = true
			}
			if rt.ID == 41 {
				foundTicket41 = true
			}
		}
	}

	assert.True(t, foundTicket29, "Ticket 29 (same project) should be visible as a related ticket")
	assert.False(t, foundTicket41, "Ticket 41 (different project, no access) should NOT be visible as a related ticket")
}
