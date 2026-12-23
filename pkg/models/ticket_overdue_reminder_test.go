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
	"time"

	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/events"
	"code.vikunja.io/api/pkg/user"
	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"xorm.io/builder"
)

func TestGetUndoneOverDueTickets(t *testing.T) {
	t.Run("no undone tickets", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		now, err := time.Parse(time.RFC3339Nano, "2018-01-01T01:13:00Z")
		require.NoError(t, err)
		tickets, err := getUndoneOverdueTickets(s, now, builder.Eq{"users.overdue_tickets_reminders_enabled": true})
		require.NoError(t, err)
		assert.Empty(t, tickets)
	})
	t.Run("skips tickets in trashed projects", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		_, err := s.Table("tickets").Where("id = ?", 53).Update(map[string]any{"due_date": "2018-11-30 00:00:00"})
		require.NoError(t, err)
		_, err = s.Insert(&TicketAssginee{
			TicketID: 53,
			UserID:   1,
		})
		require.NoError(t, err)

		now, err := time.Parse(time.RFC3339Nano, "2018-12-01T09:00:00Z")
		require.NoError(t, err)
		uts, err := getUndoneOverdueTickets(s, now, builder.Eq{"users.overdue_tickets_reminders_enabled": true})
		require.NoError(t, err)
		for _, ut := range uts {
			assert.NotContains(t, ut.followed, int64(53))
			assert.NotContains(t, ut.assigned, int64(53))
		}
	})
	t.Run("undone overdue", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		now, err := time.Parse(time.RFC3339Nano, "2018-12-01T09:00:00Z")
		require.NoError(t, err)
		uts, err := getUndoneOverdueTickets(s, now, builder.Eq{"users.overdue_tickets_reminders_enabled": true})
		require.NoError(t, err)
		require.Len(t, uts, 1)
		// User 1 created tickets 5 and 6 but is not assigned to them
		assert.Empty(t, uts[1].assigned)
		assert.Len(t, uts[1].followed, 2)
		assert.Contains(t, uts[1].followed, int64(5))
		assert.Contains(t, uts[1].followed, int64(6))
	})
	t.Run("assigned and followed are split", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		overdueTime, err := time.Parse(time.RFC3339, "2018-11-30T10:00:00Z")
		require.NoError(t, err)

		assignedTicket := &Ticket{Title: "Assigned overdue", CreatedByID: 1, ProjectID: 1, DueDate: overdueTime}
		require.NoError(t, assignedTicket.Create(s, &user.User{ID: 1}))
		_, err = s.Insert(&TicketAssginee{TicketID: assignedTicket.ID, UserID: 1})
		require.NoError(t, err)

		now, err := time.Parse(time.RFC3339Nano, "2018-12-01T09:00:00Z")
		require.NoError(t, err)
		uts, err := getUndoneOverdueTickets(s, now, builder.Eq{"users.overdue_tickets_reminders_enabled": true})
		require.NoError(t, err)
		require.Contains(t, uts, int64(1))

		assert.Contains(t, uts[1].assigned, assignedTicket.ID)
		assert.NotContains(t, uts[1].followed, assignedTicket.ID)
		assert.Contains(t, uts[1].followed, int64(5))
		assert.Contains(t, uts[1].followed, int64(6))
	})
	t.Run("done overdue", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		now, err := time.Parse(time.RFC3339Nano, "2018-11-01T01:13:00Z")
		require.NoError(t, err)
		tickets, err := getUndoneOverdueTickets(s, now, builder.Eq{"users.overdue_tickets_reminders_enabled": true})
		require.NoError(t, err)
		assert.Empty(t, tickets)
	})
	t.Run("unparseable reminder time does not fail for other users", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		_, err := s.ID(2).Cols("overdue_tickets_reminders_time").Update(&user.User{
			OverdueTicketsRemindersTime: "xx:yy",
		})
		require.NoError(t, err)

		now, err := time.Parse(time.RFC3339Nano, "2018-12-01T09:00:00Z")
		require.NoError(t, err)

		uts, err := getUndoneOverdueTickets(s, now, nil)
		require.NoError(t, err)
		require.Contains(t, uts, int64(1))
	})
	t.Run("user timezone local date differs from service date", func(t *testing.T) {
		cases := []struct {
			name          string
			timezone      string
			remindersTime string
			now           string
		}{
			// 09:00 on Dec 2 in Sydney, still Dec 1 in UTC
			{"ahead of service timezone", "Australia/Sydney", "09:00", "2018-12-01T22:00:00Z"},
			// 23:00 on Dec 1 in New York, already Dec 2 in UTC
			{"behind service timezone", "America/New_York", "23:00", "2018-12-02T04:00:00Z"},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				db.LoadAndAssertFixtures(t)
				s := db.NewSession()
				defer s.Close()

				_, err := s.ID(1).Cols("timezone", "overdue_tickets_reminders_time").Update(&user.User{
					Timezone:                    tc.timezone,
					OverdueTicketsRemindersTime: tc.remindersTime,
				})
				require.NoError(t, err)

				now, err := time.Parse(time.RFC3339, tc.now)
				require.NoError(t, err)

				uts, err := getUndoneOverdueTickets(s, now, builder.Eq{"users.overdue_tickets_reminders_enabled": true})
				require.NoError(t, err)
				require.Contains(t, uts, int64(1))
				assert.Contains(t, uts[1].followed, int64(5))
				assert.Contains(t, uts[1].followed, int64(6))
			})
		}
	})
}

func TestGetTicketUsersForTicketsPermissionFiltering(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	s := db.NewSession()
	defer s.Close()

	usersWithAccess, err := getTicketUsersForTickets(s, []int64{35}, nil)
	require.NoError(t, err)

	var hasAssignee bool
	for _, tu := range usersWithAccess {
		if tu.User.ID == 2 {
			hasAssignee = true
			break
		}
	}
	assert.True(t, hasAssignee)
}

// Tests for issue #1581: Assignees not receiving overdue notifications
func TestOverdueTicketNotificationsForAssignees(t *testing.T) {
	t.Run("assignee with direct project share receives overdue notification", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		// Create an overdue ticket in project 1 (owned by user 1)
		overdueTime, err := time.Parse(time.RFC3339, "2018-11-30T10:00:00Z")
		require.NoError(t, err)

		ticket := &Ticket{
			Title:       "Overdue ticket assigned to user with direct share",
			Done:        false,
			CreatedByID: 1, // Admin/creator
			ProjectID:   1,
			DueDate:     overdueTime,
		}
		err = ticket.Create(s, &user.User{ID: 1})
		require.NoError(t, err)

		// Give user 2 direct read/write access to project 1
		projectUser := &ProjectUser{
			UserID:     2,
			ProjectID:  1,
			Permission: PermissionWrite, // Read/write access
		}
		_, err = s.Insert(projectUser)
		require.NoError(t, err)

		// Assign ticket to user 2
		assignee := &TicketAssginee{
			TicketID: ticket.ID,
			UserID:   2,
		}
		_, err = s.Insert(assignee)
		require.NoError(t, err)

		// Subscribe user 2 (simulating auto-subscribe on assignment)
		subscription := &Subscription{
			EntityType: SubscriptionEntityTicket,
			EntityID:   ticket.ID,
			UserID:     2,
		}
		_, err = s.Insert(subscription)
		require.NoError(t, err)

		// Get users who should receive overdue notifications
		ticketUsers, err := getTicketUsersForTickets(s, []int64{ticket.ID}, builder.Eq{"users.overdue_tickets_reminders_enabled": true})
		require.NoError(t, err)
		require.NotEmpty(t, ticketUsers, "should have users for overdue ticket")

		// Verify both creator (user 1) and assignee (user 2) are included
		var hasCreator bool
		var hasAssignee bool
		for _, tu := range ticketUsers {
			if tu.User.ID == 1 && tu.Ticket.ID == ticket.ID {
				hasCreator = true
			}
			if tu.User.ID == 2 && tu.Ticket.ID == ticket.ID {
				hasAssignee = true
			}
		}

		assert.True(t, hasCreator, "ticket creator should receive overdue notification")
		assert.True(t, hasAssignee, "assignee with direct project share should receive overdue notification")
	})

	t.Run("assignee with team access receives overdue notification", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		// Create an overdue ticket in project 1 (owned by user 1)
		overdueTime, err := time.Parse(time.RFC3339, "2018-11-30T10:00:00Z")
		require.NoError(t, err)

		ticket := &Ticket{
			Title:       "Overdue ticket assigned to user with team access",
			Done:        false,
			CreatedByID: 1, // Admin/creator
			ProjectID:   1,
			DueDate:     overdueTime,
		}
		err = ticket.Create(s, &user.User{ID: 1})
		require.NoError(t, err)

		// Create a team and add user 2 to it
		team := &Team{
			Name: "Test Team for Issue 1581",
		}
		_, err = s.Insert(team)
		require.NoError(t, err)

		teamMember := &TeamMember{
			TeamID: team.ID,
			UserID: 2,
		}
		_, err = s.Insert(teamMember)
		require.NoError(t, err)

		// Share project 1 with the team (read permission)
		teamProject := &TeamProject{
			TeamID:     team.ID,
			ProjectID:  1,
			Permission: PermissionRead,
		}
		_, err = s.Insert(teamProject)
		require.NoError(t, err)

		// Assign ticket to user 2
		assignee := &TicketAssginee{
			TicketID: ticket.ID,
			UserID:   2,
		}
		_, err = s.Insert(assignee)
		require.NoError(t, err)

		// Subscribe user 2 (simulating auto-subscribe on assignment)
		subscription := &Subscription{
			EntityType: SubscriptionEntityTicket,
			EntityID:   ticket.ID,
			UserID:     2,
		}
		_, err = s.Insert(subscription)
		require.NoError(t, err)

		// Get users who should receive overdue notifications
		ticketUsers, err := getTicketUsersForTickets(s, []int64{ticket.ID}, builder.Eq{"users.overdue_tickets_reminders_enabled": true})
		require.NoError(t, err)
		require.NotEmpty(t, ticketUsers, "should have users for overdue ticket")

		// Verify both creator (user 1) and assignee (user 2) are included
		var hasCreator bool
		var hasAssignee bool
		for _, tu := range ticketUsers {
			if tu.User.ID == 1 && tu.Ticket.ID == ticket.ID {
				hasCreator = true
			}
			if tu.User.ID == 2 && tu.Ticket.ID == ticket.ID {
				hasAssignee = true
			}
		}

		assert.True(t, hasCreator, "ticket creator should receive overdue notification")
		assert.True(t, hasAssignee, "assignee with team access should receive overdue notification")
	})

	t.Run("unassigned user who lost team access does not receive notification", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		// Create an overdue ticket
		overdueTime, err := time.Parse(time.RFC3339, "2018-11-30T10:00:00Z")
		require.NoError(t, err)

		ticket := &Ticket{
			Title:       "Overdue ticket - user lost access",
			Done:        false,
			CreatedByID: 1,
			ProjectID:   1,
			DueDate:     overdueTime,
		}
		err = ticket.Create(s, &user.User{ID: 1})
		require.NoError(t, err)

		// User 13 was previously subscribed but no longer has access
		subscription := &Subscription{
			EntityType: SubscriptionEntityTicket,
			EntityID:   ticket.ID,
			UserID:     13, // User 13 has no access to project 1
		}
		_, err = s.Insert(subscription)
		require.NoError(t, err)

		// Get users who should receive overdue notifications
		ticketUsers, err := getTicketUsersForTickets(s, []int64{ticket.ID}, builder.Eq{"users.overdue_tickets_reminders_enabled": true})
		require.NoError(t, err)

		// Verify user 13 is NOT included (no access)
		var hasUser13 bool
		for _, tu := range ticketUsers {
			if tu.User.ID == 13 && tu.Ticket.ID == ticket.ID {
				hasUser13 = true
			}
		}

		assert.False(t, hasUser13, "user without project access should not receive notification")
	})
}

func TestOverdueTicketNotificationsIncludeSubscribers(t *testing.T) {
	t.Run("subscriber with access receives overdue notification", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		// Create an overdue ticket in project 1 (owned by user 1)
		overdueTime, err := time.Parse(time.RFC3339, "2018-11-30T10:00:00Z")
		require.NoError(t, err)

		ticket := &Ticket{
			Title:       "Overdue ticket with subscriber",
			Done:        false,
			CreatedByID: 1,
			ProjectID:   1,
			DueDate:     overdueTime,
		}
		err = ticket.Create(s, &user.User{ID: 1})
		require.NoError(t, err)

		// Subscribe user 2 to this ticket
		// User 2 needs access to project 1 first - let's give them read access
		projectUser := &ProjectUser{
			UserID:     2,
			ProjectID:  1,
			Permission: PermissionRead,
		}
		_, err = s.Insert(projectUser)
		require.NoError(t, err)

		subscription := &Subscription{
			EntityType: SubscriptionEntityTicket,
			EntityID:   ticket.ID,
			UserID:     2,
		}
		_, err = s.Insert(subscription)
		require.NoError(t, err)

		// Get users who should receive overdue notifications
		// Use the same condition as the actual overdue reminder code
		ticketUsers, err := getTicketUsersForTickets(s, []int64{ticket.ID}, builder.Eq{"users.overdue_tickets_reminders_enabled": true})
		require.NoError(t, err)
		require.NotEmpty(t, ticketUsers, "should have users for overdue ticket")

		// Verify both creator (user 1) and subscriber (user 2) are included
		var hasCreator bool
		var hasSubscriber bool
		for _, tu := range ticketUsers {
			if tu.User.ID == 1 && tu.Ticket.ID == ticket.ID {
				hasCreator = true
			}
			if tu.User.ID == 2 && tu.Ticket.ID == ticket.ID {
				hasSubscriber = true
				assert.False(t, tu.IsAssignee, "subscriber should be listed as follower, not assignee")
			}
		}

		assert.True(t, hasCreator, "ticket creator should receive overdue notification")
		assert.True(t, hasSubscriber, "ticket subscriber should receive overdue notification")
	})

	t.Run("subscriber without overdue reminders enabled does not receive notification", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		// Create an overdue ticket
		overdueTime, err := time.Parse(time.RFC3339, "2018-11-30T10:00:00Z")
		require.NoError(t, err)

		ticket := &Ticket{
			Title:       "Overdue ticket with subscriber who disabled reminders",
			Done:        false,
			CreatedByID: 1,
			ProjectID:   1,
			DueDate:     overdueTime,
		}
		err = ticket.Create(s, &user.User{ID: 1})
		require.NoError(t, err)

		// Give user 2 access to project 1
		projectUser := &ProjectUser{
			UserID:     2,
			ProjectID:  1,
			Permission: PermissionRead,
		}
		_, err = s.Insert(projectUser)
		require.NoError(t, err)

		// Subscribe user 2 to this ticket but disable their overdue reminders
		subscription := &Subscription{
			EntityType: SubscriptionEntityTicket,
			EntityID:   ticket.ID,
			UserID:     2,
		}
		_, err = s.Insert(subscription)
		require.NoError(t, err)

		// Disable overdue reminders for user 2
		_, err = s.Exec("UPDATE users SET overdue_tickets_reminders_enabled = false WHERE id = ?", 2)
		require.NoError(t, err)

		// Get users who should receive overdue notifications
		// Use the same condition as the actual overdue reminder code
		ticketUsers, err := getTicketUsersForTickets(s, []int64{ticket.ID}, builder.Eq{"users.overdue_tickets_reminders_enabled": true})
		require.NoError(t, err)

		// Verify subscriber (user 2) is NOT included because they disabled reminders
		var hasSubscriber bool
		for _, tu := range ticketUsers {
			if tu.User.ID == 2 && tu.Ticket.ID == ticket.ID {
				hasSubscriber = true
			}
		}

		assert.False(t, hasSubscriber, "subscriber with overdue reminders disabled should not receive notification")
	})

	t.Run("subscriber without project access does not receive notification", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		// Create an overdue ticket
		overdueTime, err := time.Parse(time.RFC3339, "2018-11-30T10:00:00Z")
		require.NoError(t, err)

		ticket := &Ticket{
			Title:       "Overdue ticket with subscriber without access",
			Done:        false,
			CreatedByID: 1,
			ProjectID:   1,
			DueDate:     overdueTime,
		}
		err = ticket.Create(s, &user.User{ID: 1})
		require.NoError(t, err)

		// Subscribe user 13 who has NO access to project 1
		subscription := &Subscription{
			EntityType: SubscriptionEntityTicket,
			EntityID:   ticket.ID,
			UserID:     13,
		}
		_, err = s.Insert(subscription)
		require.NoError(t, err)

		// Get users who should receive overdue notifications
		// Use the same condition as the actual overdue reminder code
		ticketUsers, err := getTicketUsersForTickets(s, []int64{ticket.ID}, builder.Eq{"users.overdue_tickets_reminders_enabled": true})
		require.NoError(t, err)

		// Verify subscriber (user 13) is NOT included because they don't have project access
		var hasSubscriber bool
		for _, tu := range ticketUsers {
			if tu.User.ID == 13 && tu.Ticket.ID == ticket.ID {
				hasSubscriber = true
			}
		}

		assert.False(t, hasSubscriber, "subscriber without project access should not receive notification")
	})
}

func TestOverdueEventsWithListeners(t *testing.T) {
	t.Run("no webhook subscribed", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		single, batch, err := overdueEventsWithListeners(s)
		require.NoError(t, err)
		assert.False(t, single)
		assert.False(t, batch)
	})
	t.Run("batch event subscribed", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		_, err := s.Insert(&Webhook{
			TargetURL:   "https://example.com/overdue",
			Events:      []string{"ticket.updated", (&TicketsOverdueEvent{}).Name()},
			UserID:      1,
			CreatedByID: 1,
		})
		require.NoError(t, err)

		single, batch, err := overdueEventsWithListeners(s)
		require.NoError(t, err)
		assert.False(t, single)
		assert.True(t, batch)
	})
}

type testOverdueListener struct{}

func (*testOverdueListener) Handle(*message.Message) error { return nil }
func (*testOverdueListener) Name() string                  { return "testOverdueListener" }

func TestHasNonWebhookListener(t *testing.T) {
	// Unique names: the listener registry is global and has no unregister.
	t.Run("webhook listener only", func(t *testing.T) {
		name := "test.overdue.webhook-only"
		events.RegisterListener(name, &WebhookListener{EventName: name})
		assert.False(t, hasNonWebhookListener(name))
	})
	t.Run("plugin listener", func(t *testing.T) {
		name := "test.overdue.plugin"
		events.RegisterListener(name, &WebhookListener{EventName: name})
		events.RegisterListener(name, &testOverdueListener{})
		assert.True(t, hasNonWebhookListener(name))
	})
}

func TestSendOverdueRemindersScopesProjectsPerUser(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	s := db.NewSession()
	defer s.Close()
	events.ClearDispatchedEvents()

	ticket1 := &Ticket{ID: 1, ProjectID: 1}
	ticket32 := &Ticket{ID: 32, ProjectID: 3}
	uts := map[int64]*userWithTickets{
		1: {user: &user.User{ID: 1}, assigned: map[int64]*Ticket{}, followed: map[int64]*Ticket{1: ticket1}},
		3: {user: &user.User{ID: 3}, assigned: map[int64]*Ticket{}, followed: map[int64]*Ticket{32: ticket32}},
	}

	require.NoError(t, sendOverdueReminders(s, uts, false, false, true))

	dispatched := events.GetDispatchedEvents((&TicketsOverdueEvent{}).Name())
	require.Len(t, dispatched, 2)
	for _, e := range dispatched {
		ev := e.(*TicketsOverdueEvent)
		switch ev.User.ID {
		case 1:
			assert.Len(t, ev.Projects, 1)
			assert.Contains(t, ev.Projects, int64(1))
		case 3:
			assert.Len(t, ev.Projects, 1)
			assert.Contains(t, ev.Projects, int64(3))
		default:
			t.Fatalf("unexpected user %d", ev.User.ID)
		}
	}
}
