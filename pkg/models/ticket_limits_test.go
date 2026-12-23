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
	"strings"
	"testing"
	"time"

	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/user"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func remindersForTest(count int) []*TicketReminder {
	reminders := make([]*TicketReminder, count)
	for i := range reminders {
		reminders[i] = &TicketReminder{Reminder: time.Unix(int64(1_700_000_000+i*60), 0)}
	}
	return reminders
}

func assertInvalidField(t *testing.T, err error, field string) {
	t.Helper()
	require.Error(t, err)
	var verr ValidationHTTPError
	require.ErrorAs(t, err, &verr)
	assert.Contains(t, verr.InvalidFields, field)
}

func TestTicketLimits(t *testing.T) {
	u := &user.User{ID: 1}

	t.Run("create with too many reminders", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		ticket := &Ticket{Title: "x", ProjectID: 1, Reminders: remindersForTest(MaxRemindersPerTicket + 1)}
		assertInvalidField(t, ticket.Create(s, u), "reminders")
	})

	t.Run("create with the maximum reminders", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		ticket := &Ticket{Title: "x", ProjectID: 1, Reminders: remindersForTest(MaxRemindersPerTicket)}
		require.NoError(t, ticket.Create(s, u))
	})

	t.Run("create with too long title", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		ticket := &Ticket{Title: strings.Repeat("a", MaxTicketTitleLength+1), ProjectID: 1}
		assertInvalidField(t, ticket.Create(s, u), "title")
	})

	t.Run("title length counts characters", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		ticket := &Ticket{Title: strings.Repeat("ä", MaxTicketTitleLength), ProjectID: 1}
		require.NoError(t, ticket.Create(s, u))
	})

	t.Run("bulk create checks every ticket", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		btc := &BulkTicketCreation{ProjectID: 1, Tickets: []*Ticket{
			{Title: "ok"},
			{Title: "x", Reminders: remindersForTest(MaxRemindersPerTicket + 1)},
		}}
		err := btc.Create(s, u)
		var berr ErrInvalidTicketInBulkCreation
		require.ErrorAs(t, err, &berr)
		assert.Equal(t, 1, berr.Index)
	})

	t.Run("update with too many reminders", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		ticket := &Ticket{ID: 1, Title: "ticket #1", ProjectID: 1, Reminders: remindersForTest(MaxRemindersPerTicket + 1)}
		assertInvalidField(t, ticket.Update(s, u), "reminders")
	})

	t.Run("update to too long title", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		ticket := &Ticket{ID: 1, Title: strings.Repeat("a", MaxTicketTitleLength+1), ProjectID: 1}
		assertInvalidField(t, ticket.Update(s, u), "title")
	})

	t.Run("update keeps an existing long title", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		long := strings.Repeat("a", MaxTicketTitleLength+1)
		_, err := s.ID(1).Cols("title").Update(&Ticket{Title: long})
		require.NoError(t, err)

		ticket := &Ticket{ID: 1, Title: long, ProjectID: 1, Done: true}
		require.NoError(t, ticket.Update(s, u))
	})

	t.Run("update keeps existing reminders over the limit", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		stored := remindersForTest(MaxRemindersPerTicket + 1)
		for _, r := range stored {
			r.TicketID = 1
		}
		_, err := s.Insert(stored)
		require.NoError(t, err)

		ticket := &Ticket{ID: 1, Done: true}
		require.NoError(t, ticket.updateSingleTicket(s, u, []string{"done"}))

		ticket = &Ticket{ID: 1, Title: "ticket #1", ProjectID: 1, Reminders: remindersForTest(MaxRemindersPerTicket + 2)}
		assertInvalidField(t, ticket.Update(s, u), "reminders")
	})
}
