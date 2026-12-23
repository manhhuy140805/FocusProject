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
	"encoding/json"
	"testing"

	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/events"
	"code.vikunja.io/api/pkg/notifications"
	"code.vikunja.io/api/pkg/user"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// assertNotifiedTicketIdentifier reads back the notification persisted for the mentioned
// user and checks the ticket identifier in its payload - this is what the web client renders.
func assertNotifiedTicketIdentifier(t *testing.T, notificationName string) {
	t.Helper()

	s := db.NewSession()
	defer s.Close()

	dbn := &notifications.DatabaseNotification{}
	has, err := s.
		Where("notifiable_id = ? AND name = ?", notifiedUserID, notificationName).
		Desc("id").
		Get(dbn)
	require.NoError(t, err)
	require.True(t, has, "expected a %s notification for user %d", notificationName, notifiedUserID)

	payload, err := json.Marshal(dbn.Notification)
	require.NoError(t, err)

	var parsed struct {
		Ticket struct {
			Identifier string `json:"identifier"`
		} `json:"ticket"`
	}
	require.NoError(t, json.Unmarshal(payload, &parsed))
	assert.Equal(t, ticketIdentifierTestWant, parsed.Ticket.Identifier)
}

// Ticket 32 lives in project 3 which has the identifier TEST3 and holds the ticket at index 1.
// User 2 has access to that project.
const ticketIdentifierTestTicketID = 32
const ticketIdentifierTestWant = "TEST3-1"
const notifiedUserID = 2

func TestNotificationsIncludeProjectPrefix(t *testing.T) {
	doer := &user.User{ID: 1}

	t.Run("ticket comment", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		grantUser1WriteOnProject3(t, s)

		ticket, err := GetTicketByIDSimple(s, ticketIdentifierTestTicketID)
		require.NoError(t, err)
		require.Empty(t, ticket.Identifier, "the event payload carries a ticket without an identifier")

		tc := &TicketComment{
			Comment:  `<p>Lorem Ipsum <mention-user data-id="user2">@user2</mention-user></p>`,
			TicketID: ticketIdentifierTestTicketID,
		}
		require.NoError(t, tc.Create(s, doer))
		require.NoError(t, s.Commit())
		_ = s.Close()

		events.TestListener(t, &TicketCommentCreatedEvent{
			Ticket:  &ticket,
			Doer:    doer,
			Comment: tc,
		}, &SendTicketCommentNotification{})

		assertNotifiedTicketIdentifier(t, (&TicketCommentNotification{}).Name())
	})

	t.Run("ticket assigned", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		grantUser1WriteOnProject3(t, s)

		ticket, err := GetTicketByIDSimple(s, ticketIdentifierTestTicketID)
		require.NoError(t, err)

		assignee, err := user.GetUserByID(s, notifiedUserID)
		require.NoError(t, err)

		sub := &Subscription{
			UserID:     notifiedUserID,
			EntityType: SubscriptionEntityTicket,
			EntityID:   ticketIdentifierTestTicketID,
		}
		require.NoError(t, sub.Create(s, assignee))
		require.NoError(t, s.Commit())
		_ = s.Close()

		events.TestListener(t, &TicketAssigneeCreatedEvent{
			Ticket:   &ticket,
			Assignee: assignee,
			Doer:     doer,
		}, &SendTicketAssignedNotification{})

		assertNotifiedTicketIdentifier(t, (&TicketAssignedNotification{}).Name())
	})

	t.Run("ticket deleted", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()

		ticket, err := GetTicketByIDSimple(s, ticketIdentifierTestTicketID)
		require.NoError(t, err)

		subscriber, err := user.GetUserByID(s, notifiedUserID)
		require.NoError(t, err)

		sub := &Subscription{
			UserID:     notifiedUserID,
			EntityType: SubscriptionEntityTicket,
			EntityID:   ticketIdentifierTestTicketID,
		}
		require.NoError(t, sub.Create(s, subscriber))
		require.NoError(t, s.Commit())
		_ = s.Close()

		events.TestListener(t, &TicketDeletedEvent{
			Ticket: &ticket,
			Doer:   doer,
		}, &SendTicketDeletedNotification{})

		assertNotifiedTicketIdentifier(t, (&TicketDeletedNotification{}).Name())
	})

	t.Run("mentioned in ticket description", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()

		ticket, err := GetTicketByIDSimple(s, ticketIdentifierTestTicketID)
		require.NoError(t, err)
		ticket.Description = `<p><mention-user data-id="user2">@user2</mention-user></p>`
		require.NoError(t, s.Commit())
		_ = s.Close()

		events.TestListener(t, &TicketUpdatedEvent{
			Ticket: &ticket,
			Doer:   doer,
		}, &HandleTicketUpdatedMentions{})

		assertNotifiedTicketIdentifier(t, (&UserMentionedInTicketNotification{}).Name())
	})
}
