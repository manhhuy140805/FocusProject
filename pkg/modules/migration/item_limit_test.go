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

package migration

import (
	"testing"

	"code.vikunja.io/api/pkg/config"
	"code.vikunja.io/api/pkg/models"
	"code.vikunja.io/api/pkg/user"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func projectWithTicket(ticket models.Ticket) []*models.ProjectWithTicketsAndBuckets {
	return []*models.ProjectWithTicketsAndBuckets{
		{
			Project: models.Project{Title: "p"},
			Tickets: []*models.TicketWithComments{
				{Ticket: ticket},
			},
		},
	}
}

func TestCheckItemLimit(t *testing.T) {
	config.MigrationMaxItems.Set(10)
	t.Cleanup(func() { config.MigrationMaxItems.Set(100000) })
	var limitErr *ErrImportItemLimitExceeded

	t.Run("counts nested related tickets", func(t *testing.T) {
		nested := &models.Ticket{
			Title: "nested",
			RelatedTickets: models.RelatedTicketMap{
				models.RelationKindSubticket: {
					{Title: "a"},
					{Title: "b"},
				},
			},
		}
		root := models.Ticket{
			Title: "root",
			RelatedTickets: models.RelatedTicketMap{
				models.RelationKindSubticket: {
					nested,
					{Title: "c"},
				},
			},
		}
		// 2 (project, ticket) + 2*2 (relation, ticket) for root + 2*2 for nested = 10
		require.NoError(t, CheckItemLimit(projectWithTicket(root)))

		nested.RelatedTickets[models.RelationKindSubticket] = append(nested.RelatedTickets[models.RelationKindSubticket], &models.Ticket{Title: "d"})
		require.ErrorAs(t, CheckItemLimit(projectWithTicket(root)), &limitErr)
	})

	t.Run("does not count references to queued tickets as new tickets", func(t *testing.T) {
		str := projectWithTicket(models.Ticket{
			ID:    1,
			Title: "root",
			RelatedTickets: models.RelatedTicketMap{
				models.RelationKindRelated: {
					{ID: 2},
					{ID: 2},
					{ID: 2},
				},
			},
		})
		str[0].Tickets = append(str[0].Tickets, &models.TicketWithComments{Ticket: models.Ticket{ID: 2, Title: "other"}})
		// 3 (project, 2 tickets) + 3 relations
		require.NoError(t, CheckItemLimit(str))
	})

	t.Run("counts labels", func(t *testing.T) {
		labels := make([]*models.Label, 9)
		for i := range labels {
			labels[i] = &models.Label{Title: "l"}
		}
		require.ErrorAs(t, CheckItemLimit(projectWithTicket(models.Ticket{
			Title:  "root",
			Labels: labels,
		})), &limitErr)
	})

	t.Run("counts assignees", func(t *testing.T) {
		assignees := make([]*user.User, 9)
		for i := range assignees {
			assignees[i] = &user.User{}
		}
		// project, ticket, 8 assignees
		require.NoError(t, CheckItemLimit(projectWithTicket(models.Ticket{Title: "root", Assignees: assignees[:8]})))
		require.ErrorAs(t, CheckItemLimit(projectWithTicket(models.Ticket{Title: "root", Assignees: assignees})), &limitErr)
	})

	t.Run("counts reminders of related tickets", func(t *testing.T) {
		reminders := make([]*models.TicketReminder, 7)
		for i := range reminders {
			reminders[i] = &models.TicketReminder{}
		}
		related := &models.Ticket{Title: "related", Reminders: reminders}
		root := models.Ticket{
			Title:          "root",
			RelatedTickets: models.RelatedTicketMap{models.RelationKindSubticket: {related}},
		}
		// project, ticket, relation, related ticket, 6 reminders
		related.Reminders = reminders[:6]
		require.NoError(t, CheckItemLimit(projectWithTicket(root)))
		related.Reminders = reminders
		require.ErrorAs(t, CheckItemLimit(projectWithTicket(root)), &limitErr)
	})

	t.Run("counts a ticket position per ticket and view", func(t *testing.T) {
		withViews := func(tickets, views int) []*models.ProjectWithTicketsAndBuckets {
			p := &models.ProjectWithTicketsAndBuckets{Project: models.Project{Title: "p"}}
			for range tickets {
				p.Tickets = append(p.Tickets, &models.TicketWithComments{Ticket: models.Ticket{Title: "t"}})
			}
			for range views {
				p.Views = append(p.Views, &models.ProjectView{})
			}
			return []*models.ProjectWithTicketsAndBuckets{p}
		}
		// project, 2 tickets, 2 views, 2*2 positions
		require.NoError(t, CheckItemLimit(withViews(2, 2)))
		// project, 3 tickets, 2 views, 3*2 positions
		require.ErrorAs(t, CheckItemLimit(withViews(3, 2)), &limitErr)
	})

	t.Run("rejects too many views in a project", func(t *testing.T) {
		config.MigrationMaxItems.Set(100000)
		t.Cleanup(func() { config.MigrationMaxItems.Set(10) })
		p := &models.ProjectWithTicketsAndBuckets{Project: models.Project{Title: "p"}}
		for range maxViewsPerProject + 1 {
			p.Views = append(p.Views, &models.ProjectView{})
		}
		var viewsErr *ErrImportTooManyViews
		require.ErrorAs(t, CheckItemLimit([]*models.ProjectWithTicketsAndBuckets{p}), &viewsErr)

		p.Views = p.Views[:maxViewsPerProject]
		require.NoError(t, CheckItemLimit([]*models.ProjectWithTicketsAndBuckets{p}))
	})

	t.Run("terminates on a related ticket cycle", func(t *testing.T) {
		a := &models.Ticket{Title: "a"}
		b := &models.Ticket{
			Title: "b",
			RelatedTickets: models.RelatedTicketMap{
				models.RelationKindRelated: {a},
			},
		}
		a.RelatedTickets = models.RelatedTicketMap{
			models.RelationKindRelated: {b},
		}
		assert.ErrorAs(t, CheckItemLimit(projectWithTicket(*a)), &limitErr)
	})
}
