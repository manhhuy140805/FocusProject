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

package caldav

import (
	"strconv"
	"time"

	"code.vikunja.io/api/pkg/models"
)

func TicketETag(t *models.Ticket) string {
	return `"` + strconv.FormatInt(t.ID, 10) + `-` + strconv.FormatInt(t.Updated.Unix(), 10) + `"`
}

// The ctag and sync-token derive from this, so a purge must move it too.
func CalendarETag(p *models.Project, ticketsUpdated time.Time) string {
	latest := p.Updated
	if ticketsUpdated.After(latest) {
		latest = ticketsUpdated
	}

	etag := strconv.FormatInt(p.ID, 10) + "-" + strconv.FormatInt(latest.Unix(), 10)
	if !p.LastPurgedAt.IsZero() {
		etag += ";purge=" + strconv.FormatInt(p.LastPurgedAt.Unix(), 10)
	}
	return `"` + etag + `"`
}

func RenderTicket(t *models.Ticket) string {
	return RenderCalendar(&models.Project{}, []*models.Ticket{t})
}

func RenderCalendar(p *models.Project, tickets []*models.Ticket) string {
	withComments := make([]*models.TicketWithComments, 0, len(tickets))
	for _, t := range tickets {
		withComments = append(withComments, &models.TicketWithComments{Ticket: *t})
	}
	return GetCaldavTodosForTickets(&models.ProjectWithTicketsAndBuckets{Project: *p}, withComments)
}
