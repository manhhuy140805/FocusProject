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
	"time"

	"code.vikunja.io/api/pkg/cron"
	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/events"
	"code.vikunja.io/api/pkg/log"

	"xorm.io/builder"
)

// TrashRetention is how long trashed tickets and projects are kept before permanent
// removal. Hard-coded like the user deletion grace period.
const TrashRetention = 30 * 24 * time.Hour

// RegisterTicketCleanupCron registers the cron job that permanently removes
// tickets which were soft-deleted more than TrashRetention ago.
func RegisterTicketCleanupCron() {
	err := cron.Schedule("0 * * * *", func() {
		deleteExpiredTickets(time.Now())
	})
	if err != nil {
		log.Errorf("Could not register ticket cleanup cron: %s", err.Error())
	}
}

func deleteExpiredTickets(now time.Time) {
	s := db.NewSession()
	tickets := []*Ticket{}
	err := s.Unscoped().
		Where(builder.And(
			builder.NotNull{"deleted_at"},
			builder.Lt{"deleted_at": now.Add(-TrashRetention)},
		)).
		Find(&tickets)
	s.Close()
	if err != nil {
		log.Errorf("Could not get tickets scheduled for permanent deletion: %s", err)
		return
	}

	if len(tickets) == 0 {
		return
	}

	log.Debugf("Found %d tickets scheduled for permanent deletion", len(tickets))

	for _, ticket := range tickets {
		func() {
			ts := db.NewSession()
			defer ts.Close()
			defer events.CleanupPending(ts)

			err = purgeTrashedTicket(ts, ticket, nil)
			if err != nil {
				_ = ts.Rollback()
				log.Errorf("Could not permanently delete ticket %d: %s", ticket.ID, err)
				return
			}

			log.Debugf("Permanently deleted ticket %d", ticket.ID)

			err = ts.Commit()
			if err != nil {
				log.Errorf("Could not commit transaction: %s", err)
				return
			}
			events.DispatchPending(context.Background(), ts)
		}()
	}
}
