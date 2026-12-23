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
	"code.vikunja.io/api/pkg/config"
	"code.vikunja.io/api/pkg/models"
)

func MaxItems() int64 {
	if maxItems := config.MigrationMaxItems.GetInt64(); maxItems > 0 {
		return maxItems
	}
	return 100000
}

func CheckItemCount(count int64) error {
	if maxItems := MaxItems(); count > maxItems {
		return &ErrImportItemLimitExceeded{MaxItems: maxItems}
	}
	return nil
}

// Each imported ticket gets a position row in every view.
const maxViewsPerProject = 25

func CheckItemLimit(str []*models.ProjectWithTicketsAndBuckets) error {
	var count int64
	var walk func(projects []*models.ProjectWithTicketsAndBuckets) error
	walk = func(projects []*models.ProjectWithTicketsAndBuckets) error {
		for _, p := range projects {
			if p == nil {
				continue
			}
			views := int64(len(p.Views))
			if views > maxViewsPerProject {
				return &ErrImportTooManyViews{MaxViews: maxViewsPerProject}
			}
			count += 1 + int64(len(p.Buckets)) + int64(len(p.Tickets)) + views
			if err := CheckItemCount(count); err != nil {
				return err
			}
			tickets, err := countTickets(p.Tickets, &count)
			if err != nil {
				return err
			}
			count += tickets * views
			if err := CheckItemCount(count); err != nil {
				return err
			}
			if err := walk(p.ChildProjects); err != nil {
				return err
			}
		}
		return nil
	}
	return walk(str)
}

// countTickets mirrors the queueing in createProjectWithEverything, so nested related tickets count too.
// Returns how many tickets will be created.
func countTickets(tickets []*models.TicketWithComments, count *int64) (int64, error) {
	queued := make([]*models.Ticket, 0, len(tickets))
	queuedIDs := make(map[int64]bool, len(tickets))
	for _, t := range tickets {
		if t == nil {
			continue
		}
		*count += int64(len(t.Comments))
		if t.Title == "" {
			continue
		}
		queued = append(queued, &t.Ticket)
		if t.ID != 0 {
			queuedIDs[t.ID] = true
		}
	}
	for i := 0; i < len(queued); i++ {
		ticket := queued[i]
		*count += int64(len(ticket.Attachments)) + int64(len(ticket.Labels)) + int64(len(ticket.Assignees)) + int64(len(ticket.Reminders))
		for _, relatedTickets := range ticket.RelatedTickets {
			for _, related := range relatedTickets {
				if related == nil {
					continue
				}
				*count++
				if queuedIDs[related.ID] || related.Title == "" {
					continue
				}
				*count++
				queued = append(queued, related)
				if related.ID != 0 {
					queuedIDs[related.ID] = true
				}
			}
		}
		// Also stops a pointer cycle among id-less related tickets.
		if err := CheckItemCount(*count); err != nil {
			return 0, err
		}
	}
	return int64(len(queued)), nil
}
