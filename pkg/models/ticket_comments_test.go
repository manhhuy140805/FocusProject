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
	"fmt"
	"testing"

	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/events"
	"code.vikunja.io/api/pkg/user"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTicketComment_Create(t *testing.T) {
	u := &user.User{ID: 1}
	t.Run("normal", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		tc := &TicketComment{
			Comment:  "test",
			TicketID: 1,
		}
		err := tc.Create(s, u)
		require.NoError(t, err)
		assert.Equal(t, "test", tc.Comment)
		assert.Equal(t, int64(1), tc.Author.ID)
		err = s.Commit()
		require.NoError(t, err)
		events.DispatchPending(context.Background(), s)
		events.AssertDispatched(t, &TicketCommentCreatedEvent{})

		db.AssertExists(t, "ticket_comments", map[string]interface{}{
			"id":        tc.ID,
			"author_id": u.ID,
			"comment":   "test",
			"ticket_id": 1,
		}, false)
	})
	t.Run("nonexisting ticket", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		tc := &TicketComment{
			Comment:  "test",
			TicketID: 99999,
		}
		err := tc.Create(s, u)
		require.Error(t, err)
		assert.True(t, IsErrTicketDoesNotExist(err))
	})
	t.Run("should send notifications for comment mentions", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()
		grantUser1WriteOnProject3(t, s)

		ticket, err := GetTicketByIDSimple(s, 32)
		require.NoError(t, err)
		tc := &TicketComment{
			Comment:  `<p>Lorem Ipsum <mention-user data-id="user2">@user2</mention-user></p>`,
			TicketID: 32, // user2 has access to the project that ticket belongs to
		}
		err = tc.Create(s, u)
		require.NoError(t, err)
		require.NoError(t, s.Commit())
		ev := &TicketCommentCreatedEvent{
			Ticket:  &ticket,
			Doer:    u,
			Comment: tc,
		}

		events.TestListener(t, ev, &SendTicketCommentNotification{})
		db.AssertExists(t, "notifications", map[string]interface{}{
			"subject_id":    tc.ID,
			"notifiable_id": 2,
			"name":          (&TicketCommentNotification{}).Name(),
		}, false)
	})
	t.Run("should mark ticket unread for project members on comment", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()
		grantUser1WriteOnProject3(t, s)

		ticket, err := GetTicketByIDSimple(s, 32)
		require.NoError(t, err)

		tc := &TicketComment{
			Comment:  "test comment",
			TicketID: 32,
		}
		err = tc.Create(s, u)
		require.NoError(t, err)
		require.NoError(t, s.Commit())

		ev := &TicketCommentCreatedEvent{
			Ticket:  &ticket,
			Doer:    u,
			Comment: tc,
		}

		events.TestListener(t, ev, &MarkTicketUnreadOnComment{})

		db.AssertExists(t, "ticket_unread_statuses", map[string]interface{}{
			"ticket_id": ticket.ID,
			"user_id":   2,
		}, false)

		db.AssertMissing(t, "ticket_unread_statuses", map[string]interface{}{
			"ticket_id": ticket.ID,
			"user_id":   u.ID,
		})
	})
}

func TestTicketComment_Delete(t *testing.T) {
	u := &user.User{ID: 1}

	t.Run("normal", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		tc := &TicketComment{
			ID:       1,
			TicketID: 1,
		}
		err := tc.Delete(s, u)
		require.NoError(t, err)
		err = s.Commit()
		require.NoError(t, err)

		db.AssertMissing(t, "ticket_comments", map[string]interface{}{
			"id": 1,
		})
	})
	t.Run("link share is the event doer", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()
		events.ClearDispatchedEvents()

		share := &LinkSharing{
			ID:         2,
			ProjectID:  1,
			Permission: PermissionWrite,
		}
		tc := &TicketComment{ID: 1, TicketID: 1}
		require.NoError(t, tc.Delete(s, share))
		require.NoError(t, s.Commit())
		events.DispatchPending(context.Background(), s)

		dispatched := events.GetDispatchedEvents((&TicketCommentDeletedEvent{}).Name())
		require.Len(t, dispatched, 1)
		doer := dispatched[0].(*TicketCommentDeletedEvent).Doer
		require.NotNil(t, doer)
		assert.Equal(t, share.GetID(), doer.ID)
	})
	t.Run("nonexisting comment", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		tc := &TicketComment{ID: 9999}
		err := tc.Delete(s, u)
		require.Error(t, err)
		assert.True(t, IsErrTicketCommentDoesNotExist(err))
	})
	t.Run("not the own comment", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		tc := &TicketComment{ID: 1, TicketID: 1}
		can, err := tc.CanDelete(s, &user.User{ID: 2})
		require.NoError(t, err)
		assert.False(t, can)
	})
}

func TestTicketComment_Update(t *testing.T) {
	u := &user.User{ID: 1}

	t.Run("normal", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		tc := &TicketComment{
			ID:      1,
			Comment: "testing",
		}
		err := tc.Update(s, u)
		require.NoError(t, err)
		err = s.Commit()
		require.NoError(t, err)

		db.AssertExists(t, "ticket_comments", map[string]interface{}{
			"id":      1,
			"comment": "testing",
		}, false)
	})
	t.Run("nonexisting comment", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		tc := &TicketComment{
			ID: 9999,
		}
		err := tc.Update(s, u)
		require.Error(t, err)
		assert.True(t, IsErrTicketCommentDoesNotExist(err))
	})
	t.Run("not the own comment", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		tc := &TicketComment{ID: 1, TicketID: 1}
		can, err := tc.CanUpdate(s, &user.User{ID: 2})
		require.NoError(t, err)
		assert.False(t, can)
	})
}

func TestTicketComment_ReadOne(t *testing.T) {
	u := &user.User{ID: 1}

	t.Run("normal", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		tc := &TicketComment{ID: 1, TicketID: 1}
		err := tc.ReadOne(s, u)
		require.NoError(t, err)
		assert.Equal(t, "Lorem Ipsum Dolor Sit Amet", tc.Comment)
		assert.NotEmpty(t, tc.Author.ID)
		assert.Empty(t, tc.Author.Email)
	})
	t.Run("nonexisting", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		tc := &TicketComment{ID: 9999}
		err := tc.ReadOne(s, u)
		require.Error(t, err)
		assert.True(t, IsErrTicketCommentDoesNotExist(err))
	})
}

func TestTicketComment_ReadAll(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		tc := &TicketComment{TicketID: 1}
		u := &user.User{ID: 1}
		result, resultCount, total, err := tc.ReadAll(s, u, "", 0, -1)
		require.NoError(t, err)
		resultComment := result.([]*TicketComment)
		assert.Equal(t, 1, resultCount)
		assert.Equal(t, int64(1), total)
		assert.Equal(t, int64(1), resultComment[0].ID)
		assert.Equal(t, "Lorem Ipsum Dolor Sit Amet", resultComment[0].Comment)
		assert.NotEmpty(t, resultComment[0].Author.ID)
	})
	t.Run("no access to ticket", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		tc := &TicketComment{TicketID: 14}
		u := &user.User{ID: 1}
		_, _, _, err := tc.ReadAll(s, u, "", 0, -1)
		require.Error(t, err)
		assert.True(t, IsErrGenericForbidden(err))
	})
	t.Run("comment from link share", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		tc := &TicketComment{TicketID: 35}
		u := &user.User{ID: 1}
		result, _, _, err := tc.ReadAll(s, u, "", 0, -1)
		require.NoError(t, err)
		comments := result.([]*TicketComment)
		assert.Len(t, comments, 2)
		var foundComment bool
		for _, comment := range comments {
			if comment.AuthorID == -2 {
				foundComment = true
			}
			assert.NotNil(t, comment.Author)
		}
		assert.True(t, foundComment)
	})
	t.Run("normal", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		tc := &TicketComment{TicketID: 35}
		u := &user.User{ID: 1}
		result, _, _, err := tc.ReadAll(s, u, "COMMENT 15", 0, -1)
		require.NoError(t, err)
		resultComment := result.([]*TicketComment)
		assert.Equal(t, int64(15), resultComment[0].ID)
	})
}

func TestAddCommentsToTicketsLimit(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	s := db.NewSession()
	defer s.Close()

	ticketID := int64(1)

	// Add a bunch of comments to exceed the pagination limit
	for i := 0; i < 60; i++ {
		_, err := s.Insert(&TicketComment{Comment: fmt.Sprintf("bulk %d", i), TicketID: ticketID, AuthorID: 1})
		require.NoError(t, err)
	}

	ticket := &Ticket{ID: ticketID}
	ticketMap := map[int64]*Ticket{ticketID: ticket}

	err := addCommentsToTickets(s, []int64{ticketID}, ticketMap)
	require.NoError(t, err)
	assert.Len(t, ticket.Comments, 50)
}
