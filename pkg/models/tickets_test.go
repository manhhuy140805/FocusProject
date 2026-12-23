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
	"testing"
	"time"

	"code.vikunja.io/api/pkg/config"
	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/events"
	"code.vikunja.io/api/pkg/files"
	"code.vikunja.io/api/pkg/user"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"xorm.io/builder"
)

func TestTicket_Create(t *testing.T) {
	usr := &user.User{
		ID:       1,
		Username: "user1",
		Email:    "user1@example.com",
	}

	// We only test creating a ticket here, the permissions are all well tested in the web tests.

	t.Run("normal", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		ticket := &Ticket{
			Title:       "Lorem",
			Description: "Lorem Ipsum Dolor",
			ProjectID:   1,
		}
		err := ticket.Create(s, usr)
		require.NoError(t, err)
		// Assert getting a uid
		assert.NotEmpty(t, ticket.UID)
		// The soft-deleted ticket 51 holds index 34, which must not be reused
		assert.NotEmpty(t, ticket.Index)
		assert.Equal(t, int64(35), ticket.Index)
		err = s.Commit()
		require.NoError(t, err)

		db.AssertExists(t, "tickets", map[string]interface{}{
			"id":            ticket.ID,
			"title":         "Lorem",
			"description":   "Lorem Ipsum Dolor",
			"project_id":    1,
			"created_by_id": 1,
		}, false)
		db.AssertExists(t, "ticket_buckets", map[string]interface{}{
			"ticket_id": ticket.ID,
			"bucket_id": 1,
		}, false)
		db.AssertExists(t, "subscriptions", map[string]interface{}{
			"entity_type": SubscriptionEntityTicket,
			"entity_id":   ticket.ID,
			"user_id":     usr.ID,
		}, false)

		events.DispatchPending(context.Background(), s)
		events.AssertDispatched(t, &TicketCreatedEvent{})
	})
	t.Run("already subscribed to the project", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		// user6 is subscribed to project 12 (fixture)
		usr6 := &user.User{ID: 6, Username: "user6"}
		ticket := &Ticket{
			Title:     "Lorem",
			ProjectID: 12,
		}
		err := ticket.Create(s, usr6)
		require.NoError(t, err)
		err = s.Commit()
		require.NoError(t, err)

		db.AssertExists(t, "subscriptions", map[string]interface{}{
			"entity_type": SubscriptionEntityTicket,
			"entity_id":   ticket.ID,
			"user_id":     usr6.ID,
			"muted":       false,
		}, false)
		db.AssertCount(t, "subscriptions", builder.Eq{
			"entity_type": SubscriptionEntityTicket,
			"entity_id":   ticket.ID,
		}, 1)
	})
	t.Run("created by link share is not subscribed", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		linkShare := &LinkSharing{ID: 2, ProjectID: 2, Permission: PermissionWrite}
		ticket := &Ticket{
			Title:     "Lorem",
			ProjectID: 2,
		}
		err := ticket.Create(s, linkShare)
		require.NoError(t, err)
		err = s.Commit()
		require.NoError(t, err)

		db.AssertMissing(t, "subscriptions", map[string]interface{}{
			"entity_type": SubscriptionEntityTicket,
			"entity_id":   ticket.ID,
		})
	})
	t.Run("with reminders", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		ticket := &Ticket{
			Title:       "Lorem",
			Description: "Lorem Ipsum Dolor",
			ProjectID:   1,
			DueDate:     time.Date(2023, time.March, 7, 22, 5, 0, 0, time.UTC),
			StartDate:   time.Date(2023, time.March, 7, 22, 5, 10, 0, time.UTC),
			EndDate:     time.Date(2023, time.March, 7, 22, 5, 20, 0, time.UTC),
			Reminders: []*TicketReminder{
				{
					RelativeTo:     "due_date",
					RelativePeriod: 1,
				},
				{
					RelativeTo:     "start_date",
					RelativePeriod: -2,
				},
				{
					RelativeTo:     "end_date",
					RelativePeriod: -1,
				},
				{
					Reminder: time.Date(2023, time.March, 7, 23, 0, 0, 0, time.UTC),
				},
			}}
		err := ticket.Create(s, usr)
		require.NoError(t, err)
		assert.Equal(t, time.Date(2023, time.March, 7, 22, 5, 1, 0, time.UTC), ticket.Reminders[0].Reminder)
		assert.Equal(t, int64(1), ticket.Reminders[0].RelativePeriod)
		assert.Equal(t, ReminderRelationDueDate, ticket.Reminders[0].RelativeTo)
		assert.Equal(t, time.Date(2023, time.March, 7, 22, 5, 8, 0, time.UTC), ticket.Reminders[1].Reminder)
		assert.Equal(t, ReminderRelationStartDate, ticket.Reminders[1].RelativeTo)
		assert.Equal(t, time.Date(2023, time.March, 7, 22, 5, 19, 0, time.UTC), ticket.Reminders[2].Reminder)
		assert.Equal(t, ReminderRelationEndDate, ticket.Reminders[2].RelativeTo)
		assert.Equal(t, time.Date(2023, time.March, 7, 23, 0, 0, 0, time.UTC), ticket.Reminders[3].Reminder)
		err = s.Commit()
		require.NoError(t, err)
	})
	t.Run("empty title", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		ticket := &Ticket{
			Title:       "",
			Description: "Lorem Ipsum Dolor",
			ProjectID:   1,
		}
		err := ticket.Create(s, usr)
		require.Error(t, err)
		assert.True(t, IsErrTicketCannotBeEmpty(err))
	})
	t.Run("nonexistant project", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		ticket := &Ticket{
			Title:       "Test",
			Description: "Lorem Ipsum Dolor",
			ProjectID:   9999999,
		}
		err := ticket.Create(s, usr)
		require.Error(t, err)
		assert.True(t, IsErrProjectDoesNotExist(err))
	})
	t.Run("nonexistant user", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		nUser := &user.User{ID: 99999999}
		ticket := &Ticket{
			Title:       "Test",
			Description: "Lorem Ipsum Dolor",
			ProjectID:   1,
		}
		err := ticket.Create(s, nUser)
		require.Error(t, err)
		assert.True(t, user.IsErrUserDoesNotExist(err))
	})
	t.Run("default bucket different", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		ticket := &Ticket{
			Title:       "Lorem",
			Description: "Lorem Ipsum Dolor",
			ProjectID:   6,
		}
		err := ticket.Create(s, usr)
		require.NoError(t, err)
		require.NoError(t, s.Commit())
		db.AssertExists(t, "ticket_buckets", map[string]interface{}{
			"ticket_id": ticket.ID,
			"bucket_id": 22, // default bucket of project 6 but with a position of 2
		}, false)
	})
}

func TestTicket_Update(t *testing.T) {
	u := &user.User{ID: 1}

	t.Run("normal", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		ticket := &Ticket{
			ID:          1,
			Title:       "test10000",
			Description: "Lorem Ipsum Dolor",
			ProjectID:   1,
		}
		err := ticket.Update(s, u)
		require.NoError(t, err)
		err = s.Commit()
		require.NoError(t, err)

		db.AssertExists(t, "tickets", map[string]interface{}{
			"id":          1,
			"title":       "test10000",
			"description": "Lorem Ipsum Dolor",
			"project_id":  1,
		}, false)
	})
	t.Run("ticket moved to a forbidden project after the permission check", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		ticket := &Ticket{ID: 1, Title: "test10000"}
		can, err := ticket.CanUpdate(s, u)
		require.NoError(t, err)
		require.True(t, can)

		// Project 2 belongs to user 3 and is not shared with user 1.
		_, err = s.ID(1).Cols("project_id", "index").Update(&Ticket{ProjectID: 2, Index: 9999})
		require.NoError(t, err)

		err = ticket.Update(s, u)
		require.ErrorIs(t, err, ErrGenericForbidden{})
		require.NoError(t, s.Commit())

		db.AssertExists(t, "tickets", map[string]interface{}{
			"id":         1,
			"title":      "ticket #1",
			"project_id": 2,
		}, false)
	})
	t.Run("ticket moved to a writable project after the permission check", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		ticket := &Ticket{ID: 1, Title: "test10000"}
		can, err := ticket.CanUpdate(s, u)
		require.NoError(t, err)
		require.True(t, can)

		// User 1 has write access to project 10 through a share.
		_, err = s.ID(1).Cols("project_id", "index").Update(&Ticket{ProjectID: 10, Index: 9999})
		require.NoError(t, err)

		err = ticket.Update(s, u)
		require.NoError(t, err)
		require.NoError(t, s.Commit())

		db.AssertExists(t, "tickets", map[string]interface{}{
			"id":         1,
			"title":      "test10000",
			"project_id": 10,
		}, false)
	})
	t.Run("hex color with leading #", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		ticket := &Ticket{
			ID:        1,
			Title:     "test",
			ProjectID: 1,
			HexColor:  "#f0f0f0",
		}
		err := ticket.Update(s, u)
		require.NoError(t, err)
		err = s.Commit()
		require.NoError(t, err)

		assert.Equal(t, "f0f0f0", ticket.HexColor)
		db.AssertExists(t, "tickets", map[string]interface{}{
			"id":        1,
			"hex_color": "f0f0f0",
		}, false)
	})
	t.Run("nonexistant ticket", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		ticket := &Ticket{
			ID:          9999999,
			Title:       "test10000",
			Description: "Lorem Ipsum Dolor",
			ProjectID:   1,
		}
		err := ticket.Update(s, u)
		require.Error(t, err)
		assert.True(t, IsErrTicketDoesNotExist(err))
	})
	t.Run("default bucket when moving a ticket between projects", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		ticket := &Ticket{
			ID:        1,
			ProjectID: 2,
		}
		err := ticket.Update(s, u)
		require.NoError(t, err)
		err = s.Commit()
		require.NoError(t, err)

		db.AssertExists(t, "ticket_buckets", map[string]interface{}{
			"ticket_id": ticket.ID,
			// bucket 40 is the default bucket on project 2
			"bucket_id": 40,
		}, false)
	})
	t.Run("marking a ticket as done should move it to the done bucket", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		ticket := &Ticket{
			ID:   1,
			Done: true,
		}
		err := ticket.Update(s, u)
		require.NoError(t, err)
		err = s.Commit()
		require.NoError(t, err)
		assert.True(t, ticket.Done)

		db.AssertExists(t, "tickets", map[string]interface{}{
			"id":   1,
			"done": true,
		}, false)
		db.AssertExists(t, "ticket_buckets", map[string]interface{}{
			"ticket_id": 1,
			"bucket_id": 3,
		}, false)
	})
	t.Run("marking a ticket as done should fire exactly ONE ticket.updated event", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		// Clear any events from previous operations
		events.ClearDispatchedEvents()

		ticket := &Ticket{
			ID:   1,
			Done: true,
		}
		err := ticket.Update(s, u)
		require.NoError(t, err)
		err = s.Commit()
		require.NoError(t, err)

		events.DispatchPending(context.Background(), s)
		// Verify exactly ONE ticket.updated event was dispatched
		count := events.CountDispatchedEvents("ticket.updated")
		assert.Equal(t, 1, count, "Expected exactly 1 ticket.updated event, got %d", count)
	})
	t.Run("move ticket to another project should use the default bucket", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		ticket := &Ticket{
			ID:        1,
			ProjectID: 2,
		}
		err := ticket.Update(s, u)
		require.NoError(t, err)
		err = s.Commit()
		require.NoError(t, err)

		db.AssertExists(t, "tickets", map[string]interface{}{
			"id":         1,
			"project_id": 2,
		}, false)
		db.AssertExists(t, "ticket_buckets", map[string]interface{}{
			"ticket_id": 1,
			"bucket_id": 40,
		}, false)
	})
	t.Run("move done ticket to another project with a done bucket", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		ticket := &Ticket{
			ID:        2,
			Done:      true,
			ProjectID: 2,
		}
		err := ticket.Update(s, u)
		require.NoError(t, err)
		err = s.Commit()
		require.NoError(t, err)

		db.AssertExists(t, "tickets", map[string]interface{}{
			"id":         ticket.ID,
			"project_id": 2,
			"done":       true,
		}, false)
		db.AssertExists(t, "ticket_buckets", map[string]interface{}{
			"ticket_id": ticket.ID,
			"bucket_id": 4, // 4 is the done bucket
		}, false)
	})
	t.Run("repeating tickets should not be moved to the done bucket", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		ticket := &Ticket{
			ID:          28,
			Done:        true,
			RepeatAfter: 3600,
		}
		err := ticket.Update(s, u)
		require.NoError(t, err)
		err = s.Commit()
		require.NoError(t, err)
		assert.False(t, ticket.Done)

		db.AssertExists(t, "tickets", map[string]interface{}{
			"id":   28,
			"done": false,
		}, false)
		db.AssertExists(t, "ticket_buckets", map[string]interface{}{
			"ticket_id": 28,
			"bucket_id": 1,
		}, false)
	})
	t.Run("repeating tickets should set done_at when marked done", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		// Get the ticket before updating to check done_at was empty
		ticketBefore := &Ticket{ID: 28}
		err := ticketBefore.ReadOne(s, u)
		require.NoError(t, err)
		assert.True(t, ticketBefore.DoneAt.IsZero())
		assert.False(t, ticketBefore.Done)

		// Mark the repeating ticket as done
		ticket := &Ticket{
			ID:          28,
			Done:        true,
			RepeatAfter: 3600,
		}
		err = ticket.Update(s, u)
		require.NoError(t, err)
		err = s.Commit()
		require.NoError(t, err)

		// Ticket should be reset to not done (because it repeats) but done_at should be set
		assert.False(t, ticket.Done)
		assert.False(t, ticket.DoneAt.IsZero(), "done_at should be set for repeating tickets when marked as done")

		// Verify in database
		updatedTicket := &Ticket{ID: 28}
		err = updatedTicket.ReadOne(s, u)
		require.NoError(t, err)
		assert.False(t, updatedTicket.Done)
		assert.False(t, updatedTicket.DoneAt.IsZero(), "done_at should be persisted in database for repeating tickets")
	})
	t.Run("repeating tickets marked done from a non-default bucket are moved to the default bucket", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		// Pre-position ticket 28 in bucket 2 (non-default, non-done) via a
		// raw update to bypass the bucket-limit check.
		_, err := s.Where("ticket_id = ? AND project_view_id = ?", 28, 4).
			Cols("bucket_id").
			Update(&TicketBucket{BucketID: 2})
		require.NoError(t, err)

		// Mark the repeating ticket as done via Ticket.Update (same code path
		// the frontend hits when the user clicks "Done" in the ticket
		// detail pane).
		ticket := &Ticket{
			ID:          28,
			Done:        true,
			RepeatAfter: 3600,
		}
		err = ticket.Update(s, u)
		require.NoError(t, err)
		err = s.Commit()
		require.NoError(t, err)

		// updateDone should have re-opened the ticket for the next iteration.
		assert.False(t, ticket.Done)

		// And the ticket should now be sitting in the default bucket (1),
		// not left in bucket 2 or moved to the done bucket (3).
		db.AssertExists(t, "ticket_buckets", map[string]interface{}{
			"ticket_id":       28,
			"project_view_id": 4,
			"bucket_id":       1,
		}, false)
		db.AssertMissing(t, "ticket_buckets", map[string]interface{}{
			"ticket_id":       28,
			"project_view_id": 4,
			"bucket_id":       2,
		})
		db.AssertMissing(t, "ticket_buckets", map[string]interface{}{
			"ticket_id":       28,
			"project_view_id": 4,
			"bucket_id":       3,
		})
	})
	t.Run("repeating tickets marked done when no default bucket is configured stay in their bucket", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		// View 4 has default_bucket_id: 1. Remove it to hit the
		// no-default branch of moveTicketToDefaultBuckets.
		_, err := s.ID(4).Cols("default_bucket_id").Update(&ProjectView{DefaultBucketID: 0})
		require.NoError(t, err)

		// Pre-position ticket 28 in bucket 2 (non-default, non-done) via a
		// raw update to bypass the bucket-limit check.
		_, err = s.Where("ticket_id = ? AND project_view_id = ?", 28, 4).
			Cols("bucket_id").
			Update(&TicketBucket{BucketID: 2})
		require.NoError(t, err)

		ticket := &Ticket{
			ID:          28,
			Done:        true,
			RepeatAfter: 3600,
		}
		err = ticket.Update(s, u)
		require.NoError(t, err)
		err = s.Commit()
		require.NoError(t, err)

		// updateDone should have re-opened the ticket for the next iteration.
		assert.False(t, ticket.Done)

		// The ticket stays in bucket 2 — not moved to the first bucket (1)
		// and not into the done bucket (3).
		db.AssertExists(t, "ticket_buckets", map[string]interface{}{
			"ticket_id":       28,
			"project_view_id": 4,
			"bucket_id":       2,
		}, false)
		db.AssertMissing(t, "ticket_buckets", map[string]interface{}{
			"ticket_id":       28,
			"project_view_id": 4,
			"bucket_id":       1,
		})
		db.AssertMissing(t, "ticket_buckets", map[string]interface{}{
			"ticket_id":       28,
			"project_view_id": 4,
			"bucket_id":       3,
		})
	})
	t.Run("moving a ticket between projects should give it a correct index", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		ticket := &Ticket{
			ID:        12,
			ProjectID: 2, // From project 1
		}
		err := ticket.Update(s, u)
		require.NoError(t, err)
		err = s.Commit()
		require.NoError(t, err)
		assert.Equal(t, int64(3), ticket.Index)
	})

	t.Run("reminders will be updated", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		ticket := &Ticket{
			ID:        1,
			ProjectID: 1,
			Title:     "test",
			DueDate:   time.Date(2023, time.March, 7, 22, 5, 0, 0, time.UTC),
			StartDate: time.Date(2023, time.March, 7, 22, 5, 10, 0, time.UTC),
			EndDate:   time.Date(2023, time.March, 7, 22, 5, 20, 0, time.UTC),
			Reminders: []*TicketReminder{
				{
					RelativeTo:     "due_date",
					RelativePeriod: 1,
				},
				{
					RelativeTo:     "start_date",
					RelativePeriod: -2,
				},
				{
					RelativeTo:     "end_date",
					RelativePeriod: -1,
				},
				{
					Reminder: time.Date(2023, time.March, 7, 23, 0, 0, 0, time.UTC),
				},
			}}
		err := ticket.Update(s, u)
		require.NoError(t, err)
		assert.Equal(t, time.Date(2023, time.March, 7, 22, 5, 1, 0, time.UTC), ticket.Reminders[0].Reminder)
		assert.Equal(t, int64(1), ticket.Reminders[0].RelativePeriod)
		assert.Equal(t, ReminderRelationDueDate, ticket.Reminders[0].RelativeTo)
		assert.Equal(t, time.Date(2023, time.March, 7, 22, 5, 8, 0, time.UTC), ticket.Reminders[1].Reminder)
		assert.Equal(t, ReminderRelationStartDate, ticket.Reminders[1].RelativeTo)
		assert.Equal(t, time.Date(2023, time.March, 7, 22, 5, 19, 0, time.UTC), ticket.Reminders[2].Reminder)
		assert.Equal(t, ReminderRelationEndDate, ticket.Reminders[2].RelativeTo)
		assert.Equal(t, time.Date(2023, time.March, 7, 23, 0, 0, 0, time.UTC), ticket.Reminders[3].Reminder)
		err = s.Commit()
		require.NoError(t, err)
		db.AssertCount(t, "ticket_reminders", builder.Eq{"ticket_id": 1}, 4)
	})
	t.Run("the same reminder multiple times should be saved once", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		ticket := &Ticket{
			ID:    1,
			Title: "test",
			Reminders: []*TicketReminder{
				{
					Reminder: time.Unix(1674745156, 0),
				},
				{
					Reminder: time.Unix(1674745156, 223),
				},
			},
			ProjectID: 1,
		}
		err := ticket.Update(s, u)
		require.NoError(t, err)
		err = s.Commit()
		require.NoError(t, err)
		db.AssertCount(t, "ticket_reminders", builder.Eq{"ticket_id": 1}, 1)
	})
	t.Run("update relative reminder when start_date changes", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		// given ticket with start_date and relative reminder for start_date
		ticketBefore := &Ticket{
			Title:     "test",
			ProjectID: 1,
			StartDate: time.Date(2022, time.March, 8, 8, 5, 20, 0, time.UTC),
			Reminders: []*TicketReminder{
				{
					RelativeTo:     "start_date",
					RelativePeriod: -60,
				},
			}}
		err := ticketBefore.Create(s, u)
		require.NoError(t, err)
		err = s.Commit()
		require.NoError(t, err)
		assert.Equal(t, time.Date(2022, time.March, 8, 8, 4, 20, 0, time.UTC), ticketBefore.Reminders[0].Reminder)

		// when start_date is modified
		ticket := ticketBefore
		ticket.StartDate = time.Date(2023, time.March, 8, 8, 5, 0, 0, time.UTC)
		err = ticket.Update(s, u)
		require.NoError(t, err)

		// then reminder time is updated
		assert.Equal(t, time.Date(2023, time.March, 8, 8, 4, 0, 0, time.UTC), ticket.Reminders[0].Reminder)
		err = s.Commit()
		require.NoError(t, err)
	})
	t.Run("don't allow done_at change when passing fields", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		ticket := &Ticket{
			ID:     1,
			DoneAt: time.Now(),
		}

		err := ticket.updateSingleTicket(s, u, []string{"done_at"})

		require.Error(t, err)
		assert.Contains(t, err.Error(), `Ticket column done_at is invalid`)
		require.NoError(t, s.Commit())
	})
	t.Run("ignore done_at when updating unrelated values", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		ticket := &Ticket{
			ID:     1,
			Title:  "updated",
			DoneAt: time.Now(),
		}

		err := ticket.Update(s, u)

		require.NoError(t, err)
		require.NoError(t, s.Commit())

		updatedTicket := &Ticket{ID: 1}
		err = updatedTicket.ReadOne(s, u)
		require.NoError(t, err)
		assert.Equal(t, "updated", updatedTicket.Title)
		assert.True(t, updatedTicket.DoneAt.IsZero())
	})
	t.Run("passing fields restricts the write to the given columns", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		// Priority stays zero to simulate a caller not parsing that column (fixture has 100).
		ticket := &Ticket{
			ID:       3,
			Title:    "updated with a field list",
			Priority: 0,
		}

		err := ticket.updateSingleTicket(s, u, []string{"title"})

		require.NoError(t, err)
		require.NoError(t, s.Commit())

		updatedTicket := &Ticket{ID: 3}
		err = updatedTicket.ReadOne(s, u)
		require.NoError(t, err)
		assert.Equal(t, "updated with a field list", updatedTicket.Title)
		assert.Equal(t, int64(100), updatedTicket.Priority, "priority must survive since it wasn't in the fields list")
	})
}

func TestTicket_Delete(t *testing.T) {
	t.Run("ticket moved to a forbidden project after the permission check", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		u := &user.User{ID: 1}
		ticket := &Ticket{ID: 1}
		can, err := ticket.CanDelete(s, u)
		require.NoError(t, err)
		require.True(t, can)

		// Project 2 belongs to user 3 and is not shared with user 1.
		_, err = s.ID(1).Cols("project_id", "index").Update(&Ticket{
			ProjectID: 2,
			Index:     9999,
		})
		require.NoError(t, err)

		err = ticket.Delete(s, u)
		require.ErrorIs(t, err, ErrGenericForbidden{})
		require.NoError(t, s.Commit())

		s2 := db.NewSession()
		defer s2.Close()
		stillThere, err := s2.Where("id = ? AND project_id = ?", 1, 2).Exist(&Ticket{})
		require.NoError(t, err)
		assert.True(t, stillThere)
	})
	t.Run("normal", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		ticket := &Ticket{
			ID: 1,
		}
		err := ticket.Delete(s, &user.User{ID: 1})
		require.NoError(t, err)
		err = s.Commit()
		require.NoError(t, err)

		events.DispatchPending(context.Background(), s)
		events.AssertDispatched(t, &TicketDeletedEvent{})

		s2 := db.NewSession()
		defer s2.Close()

		// The row is still there, only marked as deleted
		deletedTicket := &Ticket{}
		has, err := s2.Unscoped().Where("id = ?", 1).Get(deletedTicket)
		require.NoError(t, err)
		require.True(t, has)
		assert.False(t, deletedTicket.DeletedAt.IsZero())

		readTicket := &Ticket{ID: 1}
		err = readTicket.ReadOne(s2, &user.User{ID: 1})
		require.Error(t, err)
		assert.True(t, IsErrTicketDoesNotExist(err))

		// Position and bucket rows are removed right away because bucket counts
		// don't join the tickets table
		db.AssertMissing(t, "ticket_positions", map[string]interface{}{"ticket_id": 1})
		db.AssertMissing(t, "ticket_buckets", map[string]interface{}{"ticket_id": 1})

		// Everything else is kept for a possible restore
		db.AssertExists(t, "ticket_comments", map[string]interface{}{"ticket_id": 1}, false)
		db.AssertExists(t, "ticket_attachments", map[string]interface{}{"ticket_id": 1}, false)
		db.AssertExists(t, "label_tickets", map[string]interface{}{"ticket_id": 1}, false)
		db.AssertExists(t, "ticket_relations", map[string]interface{}{"ticket_id": 1}, false)
		db.AssertExists(t, "favorites", map[string]interface{}{"entity_id": 1, "kind": FavoriteKindTicket}, false)
		db.AssertExists(t, "reactions", map[string]interface{}{"entity_id": 1, "entity_kind": ReactionKindTicket}, false)

		// The project's updated timestamp is bumped — regression for the delete
		// receiver only carrying the ticket id, not the project id
		project := &Project{}
		has, err = s2.Where("id = ?", 1).Get(project)
		require.NoError(t, err)
		require.True(t, has)
		assert.True(t, project.Updated.After(deletedTicket.Created))
		assert.Equal(t, int64(1), deletedTicket.DeletedByID)
	})
	t.Run("link share is recorded as deleter", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		err := (&Ticket{ID: 13}).Delete(s, &LinkSharing{
			ID:         2,
			ProjectID:  2,
			Permission: PermissionWrite,
		})
		require.NoError(t, err)
		require.NoError(t, s.Commit())

		db.AssertExists(t, "tickets", map[string]interface{}{
			"id":            13,
			"deleted_by_id": -2,
		}, false)
	})
	t.Run("stops running timers on the ticket", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		err := (&Ticket{ID: 1}).Delete(s, &user.User{ID: 1})
		require.NoError(t, err)
		require.NoError(t, s.Commit())

		// Fixture 4 is user 1's running timer on ticket 1
		s2 := db.NewSession()
		defer s2.Close()
		entry := &TimeEntry{}
		has, err := s2.Where("id = ?", 4).Get(entry)
		require.NoError(t, err)
		require.True(t, has)
		assert.NotNil(t, entry.EndTime)
	})
	t.Run("event payload carries no doer-scoped data", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()
		events.ClearDispatchedEvents()

		doer := &user.User{ID: 1}
		_, err := s.Insert(&Subscription{EntityType: SubscriptionEntityTicket, EntityID: 1, UserID: doer.ID})
		require.NoError(t, err)

		before := &Ticket{ID: 1}
		require.NoError(t, before.ReadOne(s, doer))
		require.NotEmpty(t, before.RelatedTickets)
		require.True(t, before.IsFavorite)
		require.NotNil(t, before.Subscription)

		require.NoError(t, (&Ticket{ID: 1}).Delete(s, doer))
		require.NoError(t, s.Commit())
		events.DispatchPending(context.Background(), s)

		dispatched := events.GetDispatchedEvents((&TicketDeletedEvent{}).Name())
		require.Len(t, dispatched, 1)
		deleted := dispatched[0].(*TicketDeletedEvent).Ticket
		assert.Equal(t, int64(1), deleted.ID)
		assert.Empty(t, deleted.RelatedTickets)
		assert.False(t, deleted.IsFavorite)
		assert.Nil(t, deleted.Subscription)
	})
}

func TestHardDeleteTicket(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	files.InitTestFileFixtures(t)
	s := db.NewSession()
	defer s.Close()

	// Add the child rows ticket 1 doesn't have in the fixtures so the sweep covers
	// every related table
	_, err := s.Insert(&TicketAssginee{TicketID: 1, UserID: 2})
	require.NoError(t, err)
	_, err = s.Insert(&TicketReminder{TicketID: 1, Reminder: time.Now()})
	require.NoError(t, err)
	_, err = s.Insert(&TicketUnreadStatus{TicketID: 1, UserID: 2})
	require.NoError(t, err)
	_, err = s.Insert(
		&TicketIndexAlias{ProjectID: 2, Index: 99, TicketID: 1},
		&TicketIndexAlias{ProjectID: 3, Index: 99, TicketID: 1},
	)
	require.NoError(t, err)
	_, err = s.Insert(&Subscription{EntityType: SubscriptionEntityTicket, EntityID: 1, UserID: 2})
	require.NoError(t, err)
	// Comment 1 belongs to ticket 1
	_, err = s.Insert(&Reaction{EntityID: 1, EntityKind: ReactionKindComment, UserID: 1, Value: "👍"})
	require.NoError(t, err)

	err = hardDeleteTicket(s, &Ticket{
		ID:        1,
		ProjectID: 1,
	})
	require.NoError(t, err)
	_, err = files.FileStat(&files.File{ID: 1})
	require.NoError(t, err, "blob must survive until commit")
	require.NoError(t, s.Commit())
	events.DispatchPending(t.Context(), s)
	_, err = files.FileStat(&files.File{ID: 1})
	require.Error(t, err)

	db.AssertMissing(t, "tickets", map[string]interface{}{"id": 1})
	for _, table := range []string{
		"ticket_assignees",
		"ticket_comments",
		"ticket_attachments",
		"label_tickets",
		"ticket_relations",
		"ticket_reminders",
		"ticket_positions",
		"ticket_buckets",
		"ticket_unread_statuses",
	} {
		db.AssertMissing(t, table, map[string]interface{}{"ticket_id": 1})
	}
	db.AssertMissing(t, "ticket_relations", map[string]interface{}{"other_ticket_id": 1})
	db.AssertMissing(t, "favorites", map[string]interface{}{"entity_id": 1, "kind": FavoriteKindTicket})
	db.AssertMissing(t, "subscriptions", map[string]interface{}{"entity_id": 1, "entity_type": SubscriptionEntityTicket})
	db.AssertMissing(t, "ticket_index_aliases", map[string]interface{}{"ticket_id": 1})
	db.AssertMissing(t, "reactions", map[string]interface{}{"entity_id": 1, "entity_kind": ReactionKindTicket})
	db.AssertMissing(t, "reactions", map[string]interface{}{"entity_id": 1, "entity_kind": ReactionKindComment})
	// The attachment files are gone too
	db.AssertMissing(t, "files", map[string]interface{}{"id": 1})
	db.AssertMissing(t, "time_entries", map[string]interface{}{"ticket_id": 1})
	db.AssertExists(t, "time_entries", map[string]interface{}{
		"id":         1,
		"ticket_id":  0,
		"project_id": 1,
	}, false)
	db.AssertExists(t, "time_entries", map[string]interface{}{
		"id":         4,
		"ticket_id":  0,
		"project_id": 1,
	}, false)
}

func TestHardDeleteTicket_RollbackKeepsAttachmentBlobs(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	files.InitTestFileFixtures(t)
	s := db.NewSession()
	defer s.Close()

	require.NoError(t, hardDeleteTicket(s, &Ticket{
		ID:        1,
		ProjectID: 1,
	}))
	require.NoError(t, s.Rollback())
	events.CleanupPending(s)

	db.AssertExists(t, "files", map[string]interface{}{"id": 1}, false)
	_, err := files.FileStat(&files.File{ID: 1})
	require.NoError(t, err)
}

func TestUpdateTicketsHelper(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	s := db.NewSession()
	defer s.Close()

	u := &user.User{ID: 1}
	updates := &Ticket{Title: "helper"}
	updated, err := updateTickets(s, u, updates, []int64{10}, []string{"title"})
	require.NoError(t, err)
	require.Len(t, updated, 1)
	assert.Equal(t, "helper", updated[0].Title)
	assert.False(t, updated[0].Done)
}

func TestUpdateDone(t *testing.T) {
	t.Run("marking a ticket as done", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		oldTicket := &Ticket{Done: false}
		newTicket := &Ticket{Done: true}
		updateDone(oldTicket, newTicket)
		assert.NotEqual(t, time.Time{}, newTicket.DoneAt)
	})
	t.Run("unmarking a ticket as done", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		oldTicket := &Ticket{Done: true}
		newTicket := &Ticket{Done: false}
		updateDone(oldTicket, newTicket)
		assert.Equal(t, time.Time{}, newTicket.DoneAt)
	})
	t.Run("no interval set, default repeat mode", func(t *testing.T) {
		dueDate := time.Unix(1550000000, 0)
		oldTicket := &Ticket{
			Done:        false,
			RepeatAfter: 0,
			RepeatMode:  TicketRepeatModeDefault,
			DueDate:     dueDate,
		}
		newTicket := &Ticket{
			Done:    true,
			DueDate: dueDate,
		}
		updateDone(oldTicket, newTicket)

		assert.Equal(t, dueDate.Unix(), newTicket.DueDate.Unix())
		assert.True(t, newTicket.Done)
	})
	t.Run("repeating interval", func(t *testing.T) {
		t.Run("normal", func(t *testing.T) {
			oldTicket := &Ticket{
				Done:        false,
				RepeatAfter: 8600,
				DueDate:     time.Unix(1550000000, 0),
			}
			newTicket := &Ticket{
				Done: true,
			}
			updateDone(oldTicket, newTicket)

			var expected = time.Unix(1550008600, 0)
			for time.Since(expected) > 0 {
				expected = expected.Add(time.Second * time.Duration(oldTicket.RepeatAfter))
			}

			assert.Equal(t, expected, newTicket.DueDate)
			assert.False(t, newTicket.Done)
		})
		t.Run("don't update if due date is zero", func(t *testing.T) {
			oldTicket := &Ticket{
				Done:        false,
				RepeatAfter: 8600,
				DueDate:     time.Time{},
			}
			newTicket := &Ticket{
				Done:    true,
				DueDate: time.Unix(1543626724, 0),
			}
			updateDone(oldTicket, newTicket)
			assert.Equal(t, time.Unix(1543626724, 0), newTicket.DueDate)
			assert.False(t, newTicket.Done)
		})
		t.Run("update reminders", func(t *testing.T) {
			oldTicket := &Ticket{
				Done:        false,
				RepeatAfter: 8600,
				Reminders: []*TicketReminder{
					{
						Reminder: time.Unix(1550000000, 0),
					},
					{
						Reminder: time.Unix(1555000000, 0),
					},
				},
			}
			newTicket := &Ticket{
				Done: true,
			}
			updateDone(oldTicket, newTicket)

			var expected1 = time.Unix(1550008600, 0)
			var expected2 = time.Unix(1555008600, 0)
			for time.Since(expected1) > 0 {
				expected1 = expected1.Add(time.Duration(oldTicket.RepeatAfter) * time.Second)
			}
			for time.Since(expected2) > 0 {
				expected2 = expected2.Add(time.Duration(oldTicket.RepeatAfter) * time.Second)
			}

			assert.Len(t, newTicket.Reminders, 2)
			assert.Equal(t, expected1, newTicket.Reminders[0].Reminder)
			assert.Equal(t, expected2, newTicket.Reminders[1].Reminder)
			assert.False(t, newTicket.Done)
		})
		t.Run("update start date", func(t *testing.T) {
			oldTicket := &Ticket{
				Done:        false,
				RepeatAfter: 8600,
				StartDate:   time.Unix(1550000000, 0),
			}
			newTicket := &Ticket{
				Done: true,
			}
			updateDone(oldTicket, newTicket)

			var expected = time.Unix(1550008600, 0)
			for time.Since(expected) > 0 {
				expected = expected.Add(time.Second * time.Duration(oldTicket.RepeatAfter))
			}

			assert.Equal(t, expected, newTicket.StartDate)
			assert.False(t, newTicket.Done)
		})
		t.Run("update end date", func(t *testing.T) {
			oldTicket := &Ticket{
				Done:        false,
				RepeatAfter: 8600,
				EndDate:     time.Unix(1550000000, 0),
			}
			newTicket := &Ticket{
				Done: true,
			}
			updateDone(oldTicket, newTicket)

			var expected = time.Unix(1550008600, 0)
			for time.Since(expected) > 0 {
				expected = expected.Add(time.Second * time.Duration(oldTicket.RepeatAfter))
			}

			assert.Equal(t, expected, newTicket.EndDate)
			assert.False(t, newTicket.Done)
		})
		t.Run("ensure due date is repeated even if the original one is in the future", func(t *testing.T) {
			oldTicket := &Ticket{
				Done:        false,
				RepeatAfter: 8600,
				DueDate:     time.Now().Add(time.Hour),
			}
			newTicket := &Ticket{
				Done: true,
			}
			updateDone(oldTicket, newTicket)
			expected := oldTicket.DueDate.Add(time.Duration(oldTicket.RepeatAfter) * time.Second)
			assert.Equal(t, expected, newTicket.DueDate)
			assert.False(t, newTicket.Done)
		})
		t.Run("repeat from current date", func(t *testing.T) {
			t.Run("due date", func(t *testing.T) {
				oldTicket := &Ticket{
					Done:        false,
					RepeatAfter: 8600,
					RepeatMode:  TicketRepeatModeFromCurrentDate,
					DueDate:     time.Unix(1550000000, 0),
				}
				newTicket := &Ticket{
					Done: true,
				}
				updateDone(oldTicket, newTicket)

				// Only comparing unix timestamps because time.Time use nanoseconds which can't ever possibly have the same value
				assert.Equal(t, time.Now().Add(time.Duration(oldTicket.RepeatAfter)*time.Second).Unix(), newTicket.DueDate.Unix())
				assert.False(t, newTicket.Done)
			})
			t.Run("reminders", func(t *testing.T) {
				oldTicket := &Ticket{
					Done:        false,
					RepeatAfter: 8600,
					RepeatMode:  TicketRepeatModeFromCurrentDate,
					Reminders: []*TicketReminder{
						{
							Reminder: time.Unix(1550000000, 0),
						},
						{
							Reminder: time.Unix(1555000000, 0),
						},
					}}
				newTicket := &Ticket{
					Done: true,
				}
				updateDone(oldTicket, newTicket)

				diff := oldTicket.Reminders[1].Reminder.Sub(oldTicket.Reminders[0].Reminder)

				assert.Len(t, newTicket.Reminders, 2)
				// Only comparing unix timestamps because time.Time use nanoseconds which can't ever possibly have the same value
				assert.Equal(t, time.Now().Add(time.Duration(oldTicket.RepeatAfter)*time.Second).Unix(), newTicket.Reminders[0].Reminder.Unix())
				assert.Equal(t, time.Now().Add(diff+time.Duration(oldTicket.RepeatAfter)*time.Second).Unix(), newTicket.Reminders[1].Reminder.Unix())
				assert.False(t, newTicket.Done)
			})
			t.Run("reminders spanning more than 292 years", func(t *testing.T) {
				// time.Duration saturates at ~292 years; the offset between reminders
				// must not be computed as a single Duration.
				oldTicket := &Ticket{
					Done:        false,
					RepeatAfter: 315360000,
					RepeatMode:  TicketRepeatModeFromCurrentDate,
					Reminders: []*TicketReminder{
						{Reminder: time.Date(1734, 1, 1, 0, 0, 0, 0, time.UTC)},
						{Reminder: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)},
					}}
				newTicket := &Ticket{
					Done: true,
				}
				updateDone(oldTicket, newTicket)

				assert.Len(t, newTicket.Reminders, 2)
				expectedFirst := time.Now().Add(time.Duration(oldTicket.RepeatAfter) * time.Second)
				assert.Equal(t, expectedFirst.Unix(), newTicket.Reminders[0].Reminder.Unix())
				assert.Equal(t, expectedFirst.Year()+292, newTicket.Reminders[1].Reminder.Year())
				assert.True(t, newTicket.Reminders[1].Reminder.After(newTicket.Reminders[0].Reminder))
				assert.False(t, newTicket.Done)
			})
			t.Run("start date", func(t *testing.T) {
				oldTicket := &Ticket{
					Done:        false,
					RepeatAfter: 8600,
					RepeatMode:  TicketRepeatModeFromCurrentDate,
					StartDate:   time.Unix(1550000000, 0),
				}
				newTicket := &Ticket{
					Done: true,
				}
				updateDone(oldTicket, newTicket)

				// Only comparing unix timestamps because time.Time use nanoseconds which can't ever possibly have the same value
				assert.Equal(t, time.Now().Add(time.Duration(oldTicket.RepeatAfter)*time.Second).Unix(), newTicket.StartDate.Unix())
				assert.False(t, newTicket.Done)
			})
			t.Run("end date", func(t *testing.T) {
				oldTicket := &Ticket{
					Done:        false,
					RepeatAfter: 8600,
					RepeatMode:  TicketRepeatModeFromCurrentDate,
					EndDate:     time.Unix(1560000000, 0),
				}
				newTicket := &Ticket{
					Done: true,
				}
				updateDone(oldTicket, newTicket)

				// Only comparing unix timestamps because time.Time use nanoseconds which can't ever possibly have the same value
				assert.Equal(t, time.Now().Add(time.Duration(oldTicket.RepeatAfter)*time.Second).Unix(), newTicket.EndDate.Unix())
				assert.False(t, newTicket.Done)
			})
			t.Run("start and end date", func(t *testing.T) {
				oldTicket := &Ticket{
					Done:        false,
					RepeatAfter: 8600,
					RepeatMode:  TicketRepeatModeFromCurrentDate,
					StartDate:   time.Unix(1550000000, 0),
					EndDate:     time.Unix(1560000000, 0),
				}
				newTicket := &Ticket{
					Done: true,
				}
				updateDone(oldTicket, newTicket)

				diff := oldTicket.EndDate.Sub(oldTicket.StartDate)

				// Only comparing unix timestamps because time.Time use nanoseconds which can't ever possibly have the same value
				assert.Equal(t, time.Now().Add(time.Duration(oldTicket.RepeatAfter)*time.Second).Unix(), newTicket.StartDate.Unix())
				assert.Equal(t, time.Now().Add(diff+time.Duration(oldTicket.RepeatAfter)*time.Second).Unix(), newTicket.EndDate.Unix())
				assert.False(t, newTicket.Done)
			})
		})
		t.Run("repeat each month", func(t *testing.T) {
			t.Run("due date", func(t *testing.T) {
				oldTicket := &Ticket{
					Done:       false,
					RepeatMode: TicketRepeatModeMonth,
					DueDate:    time.Unix(1550000000, 0),
				}
				newTicket := &Ticket{
					Done: true,
				}
				oldDueDate := oldTicket.DueDate

				updateDone(oldTicket, newTicket)

				assert.True(t, newTicket.DueDate.After(oldDueDate))
				assert.NotEqual(t, oldDueDate.Month(), newTicket.DueDate.Month())
				assert.False(t, newTicket.Done)
			})
			t.Run("reminders", func(t *testing.T) {
				oldTicket := &Ticket{
					Done:       false,
					RepeatMode: TicketRepeatModeMonth,
					Reminders: []*TicketReminder{
						{
							Reminder: time.Unix(1550000000, 0),
						},
						{
							Reminder: time.Unix(1555000000, 0),
						},
					}}
				newTicket := &Ticket{
					Done: true,
				}
				oldReminders := make([]time.Time, len(oldTicket.Reminders))
				for i, r := range newTicket.Reminders {
					oldReminders[i] = r.Reminder
				}

				updateDone(oldTicket, newTicket)

				assert.Len(t, newTicket.Reminders, len(oldReminders))
				for i, r := range newTicket.Reminders {
					assert.True(t, r.Reminder.After(oldReminders[i]))
					assert.NotEqual(t, oldReminders[i].Month(), r.Reminder.Month())
				}
				assert.False(t, newTicket.Done)
			})
			t.Run("start date", func(t *testing.T) {
				oldTicket := &Ticket{
					Done:       false,
					RepeatMode: TicketRepeatModeMonth,
					StartDate:  time.Unix(1550000000, 0),
				}
				newTicket := &Ticket{
					Done: true,
				}
				oldStartDate := oldTicket.StartDate

				updateDone(oldTicket, newTicket)

				assert.True(t, newTicket.StartDate.After(oldStartDate))
				assert.NotEqual(t, oldStartDate.Month(), newTicket.StartDate.Month())
				assert.False(t, newTicket.Done)
			})
			t.Run("end date", func(t *testing.T) {
				oldTicket := &Ticket{
					Done:       false,
					RepeatMode: TicketRepeatModeMonth,
					EndDate:    time.Unix(1560000000, 0),
				}
				newTicket := &Ticket{
					Done: true,
				}
				oldEndDate := oldTicket.EndDate

				updateDone(oldTicket, newTicket)

				assert.True(t, newTicket.EndDate.After(oldEndDate))
				assert.NotEqual(t, oldEndDate.Month(), newTicket.EndDate.Month())
				assert.False(t, newTicket.Done)
			})
			t.Run("start and end date", func(t *testing.T) {
				oldTicket := &Ticket{
					Done:       false,
					RepeatMode: TicketRepeatModeMonth,
					StartDate:  time.Unix(1550000000, 0),
					EndDate:    time.Unix(1560000000, 0),
				}
				newTicket := &Ticket{
					Done: true,
				}
				oldStartDate := oldTicket.StartDate
				oldEndDate := oldTicket.EndDate
				oldDiff := oldTicket.EndDate.Sub(oldTicket.StartDate)

				updateDone(oldTicket, newTicket)

				assert.True(t, newTicket.StartDate.After(oldStartDate))
				assert.NotEqual(t, oldStartDate.Month(), newTicket.StartDate.Month())
				assert.True(t, newTicket.EndDate.After(oldEndDate))
				assert.NotEqual(t, oldEndDate.Month(), newTicket.EndDate.Month())
				assert.Equal(t, oldDiff, newTicket.EndDate.Sub(newTicket.StartDate))
				assert.False(t, newTicket.Done)
			})
		})
		t.Run("reset checklist on recurrence", func(t *testing.T) {
			const checked = `before<ul data-type="taskList"><li data-checked="true" data-type="taskItem"><label><input type="checkbox" checked="checked"><span></span></label><div><p>Item</p></li></ul>after`
			const unchecked = `before<ul data-type="taskList"><li data-checked="false" data-type="taskItem"><label><input type="checkbox"><span></span></label><div><p>Item</p></li></ul>after`

			oldTicket := &Ticket{
				Done:        false,
				RepeatAfter: 8600,
				DueDate:     time.Unix(1550000000, 0),
			}
			newTicket := &Ticket{
				Done:        true,
				Description: checked,
			}

			updateDone(oldTicket, newTicket)

			assert.False(t, newTicket.Done)
			assert.True(t, newTicket.DueDate.After(oldTicket.DueDate))
			assert.Equal(t, unchecked, newTicket.Description)
		})
		t.Run("non-recurring description untouched", func(t *testing.T) {
			const checked = `before<ul data-type="taskList"><li data-checked="true" data-type="taskItem"><label><input type="checkbox" checked="checked"><span></span></label><div><p>Item</p></li></ul>after`

			oldTicket := &Ticket{
				Done:        false,
				RepeatAfter: 0,
				RepeatMode:  TicketRepeatModeDefault,
				DueDate:     time.Unix(1550000000, 0),
			}
			newTicket := &Ticket{
				Done:        true,
				Description: checked,
			}

			updateDone(oldTicket, newTicket)

			assert.True(t, newTicket.Done)
			assert.Equal(t, checked, newTicket.Description)
		})
	})
}

func TestTicket_RepeatAfterCap(t *testing.T) {
	const maxRepeat int64 = 10 * 365 * 24 * 3600

	t.Run("create rejects repeat_after above cap", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		usr := &user.User{ID: 1, Username: "user1"}
		ticket := &Ticket{
			Title:       "nope",
			ProjectID:   1,
			RepeatAfter: maxRepeat + 1,
		}
		err := ticket.Create(s, usr)
		require.Error(t, err)
		assert.True(t, IsErrInvalidTicketRepeatInterval(err))
	})

	t.Run("create accepts repeat_after at cap", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		usr := &user.User{ID: 1, Username: "user1"}
		ticket := &Ticket{
			Title:       "ok",
			ProjectID:   1,
			RepeatAfter: maxRepeat,
		}
		require.NoError(t, ticket.Create(s, usr))
		require.NoError(t, s.Commit())
	})

	t.Run("update rejects repeat_after above cap", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		usr := &user.User{ID: 1, Username: "user1"}
		ticket := &Ticket{
			ID:          1,
			RepeatAfter: maxRepeat + 1,
		}
		err := ticket.Update(s, usr)
		require.Error(t, err)
		assert.True(t, IsErrInvalidTicketRepeatInterval(err))
	})
}

func TestErrInvalidTicketRepeatInterval(t *testing.T) {
	err := ErrInvalidTicketRepeatInterval{RepeatAfter: 999999999999}
	assert.True(t, IsErrInvalidTicketRepeatInterval(err))
	assert.False(t, IsErrInvalidTicketRepeatInterval(ErrTicketCannotBeEmpty{}))
	httpErr := err.HTTPError()
	assert.Equal(t, 400, httpErr.HTTPCode)
	assert.Equal(t, ErrCodeInvalidTicketRepeatInterval, httpErr.Code)
}

func TestUpdateDone_DoSRegression_AncientDueDate(t *testing.T) {
	// GHSA-r4fg-73rc-hhh7: ancient due_date + 1s interval used to spin
	// for billions of iterations. The <1s assertion catches a regression
	// to the O(n) loop.
	oldTicket := &Ticket{
		Done:        false,
		RepeatAfter: 1,
		RepeatMode:  TicketRepeatModeDefault,
		DueDate:     time.Date(1900, 1, 1, 0, 0, 0, 0, time.UTC),
		StartDate:   time.Date(1900, 1, 1, 0, 0, 0, 0, time.UTC),
		EndDate:     time.Date(1900, 1, 2, 0, 0, 0, 0, time.UTC),
		Reminders: []*TicketReminder{
			{Reminder: time.Date(1900, 1, 1, 0, 0, 0, 0, time.UTC)},
		},
	}
	newTicket := &Ticket{Done: true}

	start := time.Now()
	updateDone(oldTicket, newTicket)
	elapsed := time.Since(start)

	require.Less(t, elapsed, time.Second, "updateDone must not take seconds for ancient due dates")
	assert.True(t, newTicket.DueDate.After(start), "new due date must be strictly after now")
	assert.True(t, newTicket.StartDate.After(start), "new start date must be strictly after now")
	assert.True(t, newTicket.EndDate.After(start), "new end date must be strictly after now")
	assert.False(t, newTicket.Done, "repeating ticket should be unmarked as done")
}

func TestAddRepeatIntervalToTime(t *testing.T) {
	now := time.Date(2026, 4, 9, 12, 0, 0, 0, time.UTC)
	day := 24 * time.Hour

	tests := []struct {
		name     string
		now      time.Time
		t        time.Time
		duration time.Duration
		want     time.Time
	}{
		{
			name:     "one day interval, t one day before now",
			now:      now,
			t:        now.Add(-day),
			duration: day,
			want:     now.Add(day),
		},
		{
			name:     "one day interval, t exactly one week before now",
			now:      now,
			t:        now.Add(-7 * day),
			duration: day,
			want:     now.Add(day),
		},
		{
			name:     "t in the far past (PoC case) completes with sane result",
			now:      now,
			t:        time.Date(1900, 1, 1, 0, 0, 0, 0, time.UTC),
			duration: time.Second,
			want:     now.Add(time.Second),
		},
		{
			name:     "zero t saturates and falls back",
			now:      now,
			t:        time.Time{},
			duration: time.Hour,
			want:     now.Add(time.Hour),
		},
		{
			name:     "t after now still advances by one interval",
			now:      now,
			t:        now.Add(time.Hour),
			duration: day,
			want:     now.Add(time.Hour + day),
		},
		{
			name:     "t equals now still advances",
			now:      now,
			t:        now,
			duration: day,
			want:     now.Add(day),
		},
		{
			name:     "zero duration returns t unchanged",
			now:      now,
			t:        now.Add(-day),
			duration: 0,
			want:     now.Add(-day),
		},
		{
			name:     "negative duration returns t unchanged",
			now:      now,
			t:        now.Add(-day),
			duration: -time.Hour,
			want:     now.Add(-day),
		},
		{
			name:     "tiny duration on ancient date does not overflow",
			now:      now,
			t:        time.Date(1800, 1, 1, 0, 0, 0, 0, time.UTC),
			duration: 1,
			want:     now.Add(1),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := addRepeatIntervalToTime(tc.now, tc.t, tc.duration)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestTicket_ReadOne(t *testing.T) {
	u := &user.User{ID: 1}

	t.Run("default", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		ticket := &Ticket{ID: 1}
		err := ticket.ReadOne(s, u)
		require.NoError(t, err)
		assert.Equal(t, "ticket #1", ticket.Title)
	})
	t.Run("nonexisting", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		ticket := &Ticket{ID: 99999}
		err := ticket.ReadOne(s, u)
		require.Error(t, err)
		assert.True(t, IsErrTicketDoesNotExist(err))
	})
	t.Run("with subscription", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		ticket := &Ticket{ID: 22}
		err := ticket.ReadOne(s, &user.User{ID: 6})
		require.NoError(t, err)
		assert.NotNil(t, ticket.Subscription)
	})
	t.Run("created by link share", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		ticket := &Ticket{ID: 37}
		err := ticket.ReadOne(s, u)
		require.NoError(t, err)
		assert.Equal(t, "ticket #37", ticket.Title)
		assert.Equal(t, int64(-2), ticket.CreatedByID)
		assert.NotNil(t, ticket.CreatedBy)
		assert.Equal(t, int64(-2), ticket.CreatedBy.ID)
	})
	t.Run("favorite", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		ticket := &Ticket{ID: 1}
		err := ticket.ReadOne(s, u)
		require.NoError(t, err)
		assert.True(t, ticket.IsFavorite)
	})
	t.Run("favorite for a different user", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		ticket := &Ticket{ID: 1}
		err := ticket.ReadOne(s, &user.User{ID: 2})
		require.NoError(t, err)
		assert.False(t, ticket.IsFavorite)
	})
}

func Test_getTicketIndexFromSearchString(t *testing.T) {
	type args struct {
		s string
	}
	tests := []struct {
		name      string
		args      args
		wantIndex int64
	}{
		{
			name:      "ticket index in text",
			args:      args{s: "Ticket #12"},
			wantIndex: 12,
		},
		{
			name:      "no ticket index",
			args:      args{s: "Ticket"},
			wantIndex: 0,
		},
		{
			name:      "not numeric but with prefix",
			args:      args{s: "Ticket #aaaaa"},
			wantIndex: 0,
		},
		{
			name:      "plain number",
			args:      args{s: "12"},
			wantIndex: 12,
		},
		{
			name:      "number in text",
			args:      args{s: "Ticket 12"},
			wantIndex: 0,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if gotIndex := getTicketIndexFromSearchString(tt.args.s); gotIndex != tt.wantIndex {
				t.Errorf("getTicketIndexFromSearchString() = %v, want %v", gotIndex, tt.wantIndex)
			}
		})
	}
}

func Test_getTicketIDFromSearchString(t *testing.T) {
	tests := []struct {
		name   string
		search string
		wantID int64
	}{
		{
			name:   "plain number",
			search: "2620",
			wantID: 2620,
		},
		{
			name:   "index notation is not an id",
			search: "#2620",
			wantID: 0,
		},
		{
			name:   "number in text",
			search: "Ticket 2620",
			wantID: 0,
		},
		{
			name:   "no number",
			search: "Ticket",
			wantID: 0,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.wantID, getTicketIDFromSearchString(tt.search))
		})
	}
}

func TestGetTicketsByUIDs(t *testing.T) {
	t.Run("returns ticket for authorized user", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		owner := &user.User{ID: 15}
		tickets, err := GetTicketsByUIDs(s, []string{"uid-caldav-test"}, owner)
		require.NoError(t, err)
		require.Len(t, tickets, 1)
		assert.Equal(t, int64(40), tickets[0].ID)
		assert.Equal(t, "Title Caldav Test", tickets[0].Title)
	})

	t.Run("does not return ticket for unauthorized user", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		// user 6 has no access to project 36 where uid-caldav-test lives
		outsider := &user.User{ID: 6}
		tickets, err := GetTicketsByUIDs(s, []string{"uid-caldav-test"}, outsider)
		require.NoError(t, err)
		assert.Empty(t, tickets, "unauthorized user must not receive tickets by UID")
	})

	t.Run("mixed authorized and unauthorized UIDs returns only authorized", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		// Give ticket 1 (project 1, owned by user 1) a UID so we can look it up.
		_, err := s.ID(1).Cols("uid").Update(&Ticket{UID: "uid-user1-test"})
		require.NoError(t, err)

		user1 := &user.User{ID: 1}
		tickets, err := GetTicketsByUIDs(s, []string{"uid-user1-test", "uid-caldav-test"}, user1)
		require.NoError(t, err)
		require.Len(t, tickets, 1)
		assert.Equal(t, int64(1), tickets[0].ID, "only user 1's ticket should be returned")
	})
}

func TestGetTicketByProjectAndIndex(t *testing.T) {
	t.Run("existing ticket", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		ticket, err := GetTicketByProjectAndIndex(s, 1, 1)
		require.NoError(t, err)
		assert.Equal(t, int64(1), ticket.ID)
		assert.Equal(t, "ticket #1", ticket.Title)
	})

	t.Run("nonexistent index", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		_, err := GetTicketByProjectAndIndex(s, 1, 99999)
		require.Error(t, err)
		assert.True(t, IsErrTicketDoesNotExist(err))
	})

	t.Run("wrong project", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		// Project 4 has no tickets at all.
		_, err := GetTicketByProjectAndIndex(s, 4, 1)
		require.Error(t, err)
		assert.True(t, IsErrTicketDoesNotExist(err))
	})

	t.Run("index exists only in another project", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		// Project 2 has indexes 1 and 2; index 5 lives under project 1 (ticket 5).
		// A non-scoped WHERE clause would leak ticket 5 here.
		_, err := GetTicketByProjectAndIndex(s, 2, 5)
		require.Error(t, err)
		assert.True(t, IsErrTicketDoesNotExist(err))
	})

	t.Run("invalid input", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		_, err := GetTicketByProjectAndIndex(s, 0, 1)
		require.Error(t, err)
		assert.True(t, IsErrTicketDoesNotExist(err))

		_, err = GetTicketByProjectAndIndex(s, 1, 0)
		require.Error(t, err)
		assert.True(t, IsErrTicketDoesNotExist(err))
	})
}

func TestTicketIndexUniqueConstraint(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	s := db.NewSession()
	defer s.Close()

	// (project_id=1, index=1) is already taken by ticket 1 in fixtures.
	_, err := s.Insert(&Ticket{
		Title:       "duplicate index",
		ProjectID:   1,
		Index:       1,
		CreatedByID: 1,
	})
	require.Error(t, err, "unique constraint on (project_id, index) must reject duplicates")
}

func TestGetTicketByIDSimpleMemo(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	t.Cleanup(func() { db.LoadAndAssertFixtures(t) })
	s := db.NewSession()
	defer s.Close()
	require.NoError(t, s.Commit())

	first, err := GetTicketByIDSimple(s, 1)
	require.NoError(t, err)
	assert.Equal(t, "ticket #1", first.Title)
	first.Title = "mutated"

	updateTitleBehindTheBack(t, 1, &Ticket{Title: behindTheBackTitle})

	second, err := GetTicketByIDSimple(s, 1)
	require.NoError(t, err)
	assert.Equal(t, "ticket #1", second.Title, "a re-read that reaches the db would see the other session's write")

	_, err = s.ID(2).Cols("title").Update(&Ticket{Title: "any write invalidates the memo"})
	require.NoError(t, err)

	afterWrite, err := GetTicketByIDSimple(s, 1)
	require.NoError(t, err)
	assert.Equal(t, behindTheBackTitle, afterWrite.Title)
}

func TestAddOneMonthToDate(t *testing.T) {
	// addOneMonthToDate returns times in the configured time zone
	loc := config.GetTimeZone()
	tests := []struct {
		name string
		in   time.Time
		want time.Time
	}{
		{
			name: "regular day",
			in:   time.Date(2027, time.January, 15, 9, 0, 0, 0, loc),
			want: time.Date(2027, time.February, 15, 9, 0, 0, 0, loc),
		},
		{
			name: "january 31 clamps to february 28 in a non-leap year",
			in:   time.Date(2027, time.January, 31, 9, 0, 0, 0, loc),
			want: time.Date(2027, time.February, 28, 9, 0, 0, 0, loc),
		},
		{
			name: "january 31 clamps to february 29 in a leap year",
			in:   time.Date(2028, time.January, 31, 9, 0, 0, 0, loc),
			want: time.Date(2028, time.February, 29, 9, 0, 0, 0, loc),
		},
		{
			name: "march 31 clamps to april 30",
			in:   time.Date(2027, time.March, 31, 9, 0, 0, 0, loc),
			want: time.Date(2027, time.April, 30, 9, 0, 0, 0, loc),
		},
		{
			name: "october 31 clamps to november 30",
			in:   time.Date(2027, time.October, 31, 9, 0, 0, 0, loc),
			want: time.Date(2027, time.November, 30, 9, 0, 0, 0, loc),
		},
		{
			name: "december rolls into january of the next year",
			in:   time.Date(2027, time.December, 31, 9, 0, 0, 0, loc),
			want: time.Date(2028, time.January, 31, 9, 0, 0, 0, loc),
		},
		{
			name: "february 28 advances to march 28",
			in:   time.Date(2027, time.February, 28, 9, 0, 0, 0, loc),
			want: time.Date(2027, time.March, 28, 9, 0, 0, 0, loc),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, addOneMonthToDate(tt.in))
		})
	}
}
