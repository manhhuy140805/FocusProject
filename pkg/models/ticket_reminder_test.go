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
	"time"

	"code.vikunja.io/api/pkg/config"
	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/mail"
	"code.vikunja.io/api/pkg/notifications"
	"code.vikunja.io/api/pkg/user"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestReminderGetTicketsInTheNextMinute(t *testing.T) {
	t.Run("Found Tickets", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		now, err := time.Parse(time.RFC3339Nano, "2018-12-01T01:12:00Z")
		require.NoError(t, err)
		notifications, err := getTicketsWithRemindersDueAndTheirUsers(s, now)
		require.NoError(t, err)
		assert.Len(t, notifications, 1)
		assert.Equal(t, int64(27), notifications[0].Ticket.ID)
		assert.Equal(t, "TEST1-18", notifications[0].Ticket.Identifier)
	})
	t.Run("skips tickets in trashed projects", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		now := time.Date(2018, 12, 1, 1, 12, 0, 0, time.UTC)
		_, err := s.Insert(&TicketReminder{
			TicketID: 53,
			Reminder: now,
		})
		require.NoError(t, err)
		_, err = s.Insert(&TicketAssginee{
			TicketID: 53,
			UserID:   1,
		})
		require.NoError(t, err)

		notifications, err := getTicketsWithRemindersDueAndTheirUsers(s, now)
		require.NoError(t, err)
		for _, n := range notifications {
			assert.NotEqual(t, int64(53), n.Ticket.ID)
		}
	})
	t.Run("reminder at window start", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		now := time.Date(2018, 12, 1, 1, 12, 0, 0, time.UTC)
		_, err := s.ID(1).Cols("reminder").Update(&TicketReminder{Reminder: now})
		require.NoError(t, err)

		notifications, err := getTicketsWithRemindersDueAndTheirUsers(s, now)
		require.NoError(t, err)
		require.Len(t, notifications, 1)
		assert.Equal(t, int64(27), notifications[0].Ticket.ID)
	})
	t.Run("completed ticket is excluded", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		_, err := s.ID(27).Cols("done").Update(&Ticket{Done: true})
		require.NoError(t, err)

		now := time.Date(2018, 12, 1, 1, 12, 0, 0, time.UTC)
		notifications, err := getTicketsWithRemindersDueAndTheirUsers(s, now)
		require.NoError(t, err)
		assert.Empty(t, notifications)
	})
	t.Run("Found No Tickets", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		now, err := time.Parse(time.RFC3339Nano, "2018-12-02T01:13:00Z")
		require.NoError(t, err)
		ticketIDs, err := getTicketsWithRemindersDueAndTheirUsers(s, now)
		require.NoError(t, err)
		assert.Empty(t, ticketIDs)
	})
}

func findTicketUser(ticketUsers []*ticketUser, ticketID, userID int64) *ticketUser {
	for _, tu := range ticketUsers {
		if tu.Ticket.ID == ticketID && tu.User.ID == userID {
			return tu
		}
	}
	return nil
}

func TestGetTicketUsersForTickets(t *testing.T) {
	t.Run("creator through their implicit subscription", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		ticket := &Ticket{Title: "Created", ProjectID: 1}
		require.NoError(t, ticket.Create(s, &user.User{ID: 1}))

		ticketUsers, err := getTicketUsersForTickets(s, []int64{ticket.ID}, nil)
		require.NoError(t, err)

		require.Len(t, ticketUsers, 1)
		assert.Equal(t, int64(1), ticketUsers[0].User.ID)
		assert.False(t, ticketUsers[0].IsAssignee)
	})

	t.Run("creator who unsubscribed", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		creator := &user.User{ID: 1}
		ticket := &Ticket{Title: "Created", ProjectID: 1}
		require.NoError(t, ticket.Create(s, creator))
		require.NoError(t, (&Subscription{EntityType: SubscriptionEntityTicket, EntityID: ticket.ID}).Delete(s, creator))

		ticketUsers, err := getTicketUsersForTickets(s, []int64{ticket.ID}, nil)
		require.NoError(t, err)
		assert.Empty(t, ticketUsers)
	})

	t.Run("project shared directly with user", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		// Ticket 32 is in project 3, which is shared directly with user 1 (users_projects id: 1)
		_, err := s.Insert(&Subscription{EntityType: SubscriptionEntityTicket, EntityID: 32, UserID: 1})
		require.NoError(t, err)

		ticketUsers, err := getTicketUsersForTickets(s, []int64{32}, nil)
		require.NoError(t, err)
		require.NotEmpty(t, ticketUsers)

		// Should include user 1 who has direct share
		hasUser1 := false
		for _, tu := range ticketUsers {
			if tu.User.ID == 1 && tu.Ticket.ID == 32 {
				hasUser1 = true
				break
			}
		}
		assert.True(t, hasUser1, "user with direct project share should be included")
	})

	t.Run("subscriber who lost project access", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		// Ticket 2 is in project 1 (owned by user 1)
		// Create a subscription for user 13 who has no access to project 1
		subscription := &Subscription{
			EntityType: SubscriptionEntityTicket,
			EntityID:   2,
			UserID:     13,
		}
		_, err := s.Insert(subscription)
		require.NoError(t, err)

		ticketUsers, err := getTicketUsersForTickets(s, []int64{2}, nil)
		require.NoError(t, err)

		// User 13 should NOT be in the results (subscribed but no access to project 1)
		hasUser13 := false
		for _, tu := range ticketUsers {
			if tu.User.ID == 13 && tu.Ticket.ID == 2 {
				hasUser13 = true
				break
			}
		}
		assert.False(t, hasUser13, "subscriber without project access should be filtered out")
	})

	t.Run("disabled subscriber", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		_, err := s.Insert(&ProjectUser{UserID: 17, ProjectID: 1, Permission: PermissionRead})
		require.NoError(t, err)
		_, err = s.Insert(&Subscription{EntityType: SubscriptionEntityTicket, EntityID: 2, UserID: 17})
		require.NoError(t, err)

		ticketUsers, err := getTicketUsersForTickets(s, []int64{2}, nil)
		require.NoError(t, err)

		assert.NotNil(t, findTicketUser(ticketUsers, 2, 1))
		assert.Nil(t, findTicketUser(ticketUsers, 2, 17))
	})

	t.Run("assignee through their implicit subscription", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		creator := &user.User{ID: 1}
		ticket := &Ticket{Title: "Assigned", ProjectID: 1}
		require.NoError(t, ticket.Create(s, creator))
		require.NoError(t, (&Subscription{EntityType: SubscriptionEntityTicket, EntityID: ticket.ID}).Delete(s, creator))
		_, err := s.Insert(&ProjectUser{UserID: 2, ProjectID: 1, Permission: PermissionRead})
		require.NoError(t, err)
		require.NoError(t, (&TicketAssginee{TicketID: ticket.ID, UserID: 2}).Create(s, creator))

		ticketUsers, err := getTicketUsersForTickets(s, []int64{ticket.ID}, nil)
		require.NoError(t, err)
		require.Len(t, ticketUsers, 1)
		assert.Equal(t, int64(2), ticketUsers[0].User.ID)
		assert.True(t, ticketUsers[0].IsAssignee)
	})

	t.Run("assignee who unsubscribed", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		creator := &user.User{ID: 1}
		assignee := &user.User{ID: 2}
		ticket := &Ticket{Title: "Assigned", ProjectID: 1}
		require.NoError(t, ticket.Create(s, creator))
		_, err := s.Insert(&ProjectUser{UserID: 2, ProjectID: 1, Permission: PermissionRead})
		require.NoError(t, err)
		require.NoError(t, (&TicketAssginee{TicketID: ticket.ID, UserID: 2}).Create(s, creator))
		require.NoError(t, (&Subscription{EntityType: SubscriptionEntityTicket, EntityID: ticket.ID}).Delete(s, assignee))

		ticketUsers, err := getTicketUsersForTickets(s, []int64{ticket.ID}, nil)
		require.NoError(t, err)
		require.Len(t, ticketUsers, 1)
		assert.Equal(t, int64(1), ticketUsers[0].User.ID)
		assert.False(t, ticketUsers[0].IsAssignee)
	})

	t.Run("assignee subscribed only through project", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		creator := &user.User{ID: 1}
		ticket := &Ticket{Title: "Assigned", ProjectID: 1}
		require.NoError(t, ticket.Create(s, creator))
		require.NoError(t, (&Subscription{EntityType: SubscriptionEntityTicket, EntityID: ticket.ID}).Delete(s, creator))
		_, err := s.Insert(&ProjectUser{UserID: 2, ProjectID: 1, Permission: PermissionRead})
		require.NoError(t, err)
		_, err = s.Insert(&Subscription{EntityType: SubscriptionEntityProject, EntityID: 1, UserID: 2})
		require.NoError(t, err)
		_, err = s.Insert(&TicketAssginee{TicketID: ticket.ID, UserID: 2})
		require.NoError(t, err)

		own, err := getOwnSubscription(s, SubscriptionEntityTicket, ticket.ID, 2)
		require.NoError(t, err)
		require.Nil(t, own)

		ticketUsers, err := getTicketUsersForTickets(s, []int64{ticket.ID}, nil)
		require.NoError(t, err)
		require.Len(t, ticketUsers, 1)
		assert.Equal(t, int64(2), ticketUsers[0].User.ID)
		assert.True(t, ticketUsers[0].IsAssignee)
	})

	t.Run("assignee who unsubscribed from the project", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		creator := &user.User{ID: 1}
		assignee := &user.User{ID: 2}
		_, err := s.Insert(&ProjectUser{
			UserID:     2,
			ProjectID:  1,
			Permission: PermissionRead,
		})
		require.NoError(t, err)
		_, err = s.Insert(&Subscription{
			EntityType: SubscriptionEntityProject,
			EntityID:   1,
			UserID:     2,
		})
		require.NoError(t, err)
		ticket := &Ticket{
			Title:     "Assigned",
			ProjectID: 1,
		}
		require.NoError(t, ticket.Create(s, creator))
		require.NoError(t, (&TicketAssginee{TicketID: ticket.ID, UserID: 2}).Create(s, creator))
		require.NoError(t, (&Subscription{EntityType: SubscriptionEntityProject, EntityID: 1}).Delete(s, assignee))

		ticketUsers, err := getTicketUsersForTickets(s, []int64{ticket.ID}, nil)
		require.NoError(t, err)
		require.Len(t, ticketUsers, 2)
		tu := findTicketUser(ticketUsers, ticket.ID, 2)
		require.NotNil(t, tu)
		assert.True(t, tu.IsAssignee)
		creatorTU := findTicketUser(ticketUsers, ticket.ID, 1)
		require.NotNil(t, creatorTU)
		assert.False(t, creatorTU.IsAssignee)
	})

	t.Run("creator who muted the project", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		creator := &user.User{ID: 1}
		ticket := &Ticket{Title: "Created", ProjectID: 1}
		require.NoError(t, ticket.Create(s, creator))
		_, err := s.Insert(&Subscription{EntityType: SubscriptionEntityProject, EntityID: 1, UserID: 1, Muted: true})
		require.NoError(t, err)
		require.NoError(t, (&Subscription{EntityType: SubscriptionEntityTicket, EntityID: ticket.ID}).Delete(s, creator))

		ticketUsers, err := getTicketUsersForTickets(s, []int64{ticket.ID}, nil)
		require.NoError(t, err)
		assert.Empty(t, ticketUsers)
	})

	t.Run("assignees - with and without project access", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		// Ticket 30 has assignees: user 1 and user 2 (ticket_assignees)
		// Ticket 30 is in project 1, owned by user 1
		// User 1 has access (owner), user 2 does NOT have access to project 1
		ticketUsers, err := getTicketUsersForTickets(s, []int64{30}, nil)
		require.NoError(t, err)
		require.NotEmpty(t, ticketUsers)

		// Should include user 1 (assignee WITH project access)
		// Should NOT include user 2 (assignee WITHOUT project access)
		hasUser1 := false
		hasUser2 := false
		for _, tu := range ticketUsers {
			if tu.Ticket.ID == 30 {
				if tu.User.ID == 1 {
					hasUser1 = true
				}
				if tu.User.ID == 2 {
					hasUser2 = true
				}
			}
		}
		assert.True(t, hasUser1, "assignee with project access should be included")
		assert.False(t, hasUser2, "assignee without project access should be filtered out")
	})

	t.Run("subscribers - with project access", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		// Ticket 2 has subscription from user 1 (subscriptions id: 1)
		// Ticket 2 is in project 1, owned by user 1
		// User 1 has access as the owner
		ticketUsers, err := getTicketUsersForTickets(s, []int64{2}, nil)
		require.NoError(t, err)
		require.NotEmpty(t, ticketUsers)

		// Should include the subscriber who has access
		hasUser1 := false
		for _, tu := range ticketUsers {
			if tu.User.ID == 1 && tu.Ticket.ID == 2 {
				hasUser1 = true
				break
			}
		}
		assert.True(t, hasUser1, "subscriber with project access should be included")
	})

	t.Run("no duplicate users", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		// Ticket 30 already has a direct subscription for user 1
		_, err := s.Insert(&Subscription{EntityType: SubscriptionEntityProject, EntityID: 1, UserID: 1})
		require.NoError(t, err)

		ticketUsers, err := getTicketUsersForTickets(s, []int64{30}, nil)
		require.NoError(t, err)
		require.Len(t, ticketUsers, 1)
		assert.Equal(t, int64(1), ticketUsers[0].User.ID)
		assert.True(t, ticketUsers[0].IsAssignee)
	})

	t.Run("empty ticket list", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		ticketUsers, err := getTicketUsersForTickets(s, []int64{}, nil)
		require.NoError(t, err)
		assert.Empty(t, ticketUsers)
	})

	t.Run("multiple tickets with various relationships", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		// Ticket 2: user 1 is subscriber and owner
		// Ticket 30: user 1 is assignee and owner, user 2 is assignee without access
		ticketUsers, err := getTicketUsersForTickets(s, []int64{2, 30}, nil)
		require.NoError(t, err)
		require.NotEmpty(t, ticketUsers)

		// Count unique ticket IDs in results
		ticketIDs := make(map[int64]bool)
		for _, tu := range ticketUsers {
			ticketIDs[tu.Ticket.ID] = true
		}
		assert.True(t, ticketIDs[2], "should include users for ticket 2")
		assert.True(t, ticketIDs[30], "should include users for ticket 30")

		// Verify user 2 is NOT included for any ticket (no access to project 1)
		hasUser2 := false
		for _, tu := range ticketUsers {
			if tu.User.ID == 2 {
				hasUser2 = true
				break
			}
		}
		assert.False(t, hasUser2, "user without project access should not be included for any ticket")
	})
}

func TestGetTicketUsersForTicketsIsAssignee(t *testing.T) {
	t.Run("assignee", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		// Ticket 30: user 1 is creator and assignee
		ticketUsers, err := getTicketUsersForTickets(s, []int64{30}, nil)
		require.NoError(t, err)

		tu := findTicketUser(ticketUsers, 30, 1)
		require.NotNil(t, tu)
		assert.True(t, tu.IsAssignee)
	})

	t.Run("subscriber", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		ticket := &Ticket{
			Title:       "Subscribed only",
			CreatedByID: 1,
			ProjectID:   1,
		}
		err := ticket.Create(s, &user.User{ID: 1})
		require.NoError(t, err)

		_, err = s.Insert(&ProjectUser{UserID: 2, ProjectID: 1, Permission: PermissionRead})
		require.NoError(t, err)
		_, err = s.Insert(&Subscription{EntityType: SubscriptionEntityTicket, EntityID: ticket.ID, UserID: 2})
		require.NoError(t, err)

		ticketUsers, err := getTicketUsersForTickets(s, []int64{ticket.ID}, nil)
		require.NoError(t, err)

		tu := findTicketUser(ticketUsers, ticket.ID, 2)
		require.NotNil(t, tu)
		assert.False(t, tu.IsAssignee)
	})

	t.Run("assigned and subscribed", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		ticket := &Ticket{
			Title:       "Assigned and subscribed",
			CreatedByID: 1,
			ProjectID:   1,
		}
		err := ticket.Create(s, &user.User{ID: 1})
		require.NoError(t, err)

		_, err = s.Insert(&ProjectUser{UserID: 2, ProjectID: 1, Permission: PermissionRead})
		require.NoError(t, err)
		_, err = s.Insert(&TicketAssginee{TicketID: ticket.ID, UserID: 2})
		require.NoError(t, err)
		_, err = s.Insert(&Subscription{EntityType: SubscriptionEntityTicket, EntityID: ticket.ID, UserID: 2})
		require.NoError(t, err)

		ticketUsers, err := getTicketUsersForTickets(s, []int64{ticket.ID}, nil)
		require.NoError(t, err)

		count := 0
		for _, tu := range ticketUsers {
			if tu.Ticket.ID == ticket.ID && tu.User.ID == 2 {
				count++
			}
		}
		assert.Equal(t, 1, count, "user should appear once per ticket")

		tu := findTicketUser(ticketUsers, ticket.ID, 2)
		require.NotNil(t, tu)
		assert.True(t, tu.IsAssignee)
	})

	t.Run("bot users are excluded", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		ticket := &Ticket{
			Title:       "Bot involved",
			CreatedByID: 1,
			ProjectID:   1,
		}
		err := ticket.Create(s, &user.User{ID: 1})
		require.NoError(t, err)
		_, err = s.ID(ticket.ID).Cols("created_by_id").Update(&Ticket{CreatedByID: 23})
		require.NoError(t, err)

		_, err = s.Insert(&ProjectUser{UserID: 23, ProjectID: 1, Permission: PermissionRead})
		require.NoError(t, err)
		_, err = s.Insert(&TicketAssginee{TicketID: ticket.ID, UserID: 23})
		require.NoError(t, err)
		_, err = s.Insert(&Subscription{EntityType: SubscriptionEntityTicket, EntityID: ticket.ID, UserID: 23})
		require.NoError(t, err)

		ticketUsers, err := getTicketUsersForTickets(s, []int64{ticket.ID}, nil)
		require.NoError(t, err)

		assert.Nil(t, findTicketUser(ticketUsers, ticket.ID, 23))
	})
}

func TestSendDueReminders(t *testing.T) {
	t.Run("stores in-app notification when mailer is disabled", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		oldMailer := config.MailerEnabled.GetBool()
		config.MailerEnabled.Set(false)
		t.Cleanup(func() { config.MailerEnabled.Set(oldMailer) })

		s := db.NewSession()
		defer s.Close()

		_, err := s.Where("id = ?", 1).Cols("email_reminders_enabled").Update(&user.User{EmailRemindersEnabled: false})
		require.NoError(t, err)

		now, err := time.Parse(time.RFC3339Nano, "2018-12-01T01:12:00Z")
		require.NoError(t, err)
		err = sendDueReminders(s, now, false)
		require.NoError(t, err)
		require.NoError(t, s.Commit())

		assertSingleReminderNotification(t, 1, 27, 1)
	})
	t.Run("queues mail only after commit when email reminders are on", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		enableReminderMail(t)

		s := db.NewSession()
		defer s.Close()

		_, err := s.Where("id = ?", 1).Cols("email_reminders_enabled").Update(&user.User{EmailRemindersEnabled: true})
		require.NoError(t, err)

		now, err := time.Parse(time.RFC3339Nano, "2018-12-01T01:12:00Z")
		require.NoError(t, err)
		err = sendDueReminders(s, now, false)
		require.NoError(t, err)
		assert.Empty(t, mail.SentMails())
		require.NoError(t, s.Commit())

		sent := mail.SentMails()
		require.Len(t, sent, 1)
		assert.Equal(t, "user1@example.com", sent[0].To)
		assertSingleReminderNotification(t, 1, 27, 1)
	})
	t.Run("stores in-app notification without mail when the user disabled email reminders", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		enableReminderMail(t)

		s := db.NewSession()
		defer s.Close()

		_, err := s.Where("id = ?", 1).Cols("email_reminders_enabled").Update(&user.User{EmailRemindersEnabled: false})
		require.NoError(t, err)

		now, err := time.Parse(time.RFC3339Nano, "2018-12-01T01:12:00Z")
		require.NoError(t, err)
		err = sendDueReminders(s, now, false)
		require.NoError(t, err)
		require.NoError(t, s.Commit())

		assert.Empty(t, mail.SentMails())
		assertSingleReminderNotification(t, 1, 27, 1)
	})
}

func enableReminderMail(t *testing.T) {
	t.Helper()

	oldMailer := config.MailerEnabled.GetBool()
	oldReminders := config.ServiceEnableEmailReminders.GetBool()
	config.MailerEnabled.Set(true)
	config.ServiceEnableEmailReminders.Set(true)
	mail.ResetSent()
	t.Cleanup(func() {
		config.MailerEnabled.Set(oldMailer)
		config.ServiceEnableEmailReminders.Set(oldReminders)
		mail.ResetSent()
	})
}

func assertSingleReminderNotification(t *testing.T, userID, ticketID, projectID int64) {
	t.Helper()

	s := db.NewSession()
	defer s.Close()

	rows := []*notifications.DatabaseNotification{}
	err := s.Where("notifiable_id = ? AND name = ?", userID, "ticket.reminder").Find(&rows)
	require.NoError(t, err)
	require.Len(t, rows, 1)
	assert.Equal(t, projectID, rows[0].ProjectID)

	payload, err := json.Marshal(rows[0].Notification)
	require.NoError(t, err)
	var parsed struct {
		Ticket struct {
			ID int64 `json:"id"`
		} `json:"ticket"`
	}
	require.NoError(t, json.Unmarshal(payload, &parsed))
	assert.Equal(t, ticketID, parsed.Ticket.ID)
}

func TestReminderDueNotificationToMail(t *testing.T) {
	n := &ReminderDueNotification{
		User:    &user.User{ID: 1, Name: "alice"},
		Ticket:  &Ticket{ID: 27, Title: "ticket"},
		Project: &Project{ID: 1, Title: "proj"},
	}

	t.Run("nil when user disabled email reminders", func(t *testing.T) {
		n.User.EmailRemindersEnabled = false
		assert.Nil(t, n.ToMail("en"))
	})
	t.Run("nil when email reminders disabled instance-wide", func(t *testing.T) {
		old := config.ServiceEnableEmailReminders.GetBool()
		config.ServiceEnableEmailReminders.Set(false)
		t.Cleanup(func() { config.ServiceEnableEmailReminders.Set(old) })

		n.User.EmailRemindersEnabled = true
		assert.Nil(t, n.ToMail("en"))
	})
	t.Run("mail when enabled", func(t *testing.T) {
		n.User.EmailRemindersEnabled = true
		assert.NotNil(t, n.ToMail("en"))
	})
}
