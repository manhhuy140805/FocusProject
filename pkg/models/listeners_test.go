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
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"code.vikunja.io/api/pkg/audit"
	"code.vikunja.io/api/pkg/config"
	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/events"
	"code.vikunja.io/api/pkg/files"
	"code.vikunja.io/api/pkg/license"
	"code.vikunja.io/api/pkg/modules/keyvalue"
	"code.vikunja.io/api/pkg/user"

	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"xorm.io/xorm"
)

// The CalDAV ctag derives from the project's updated timestamp, so the
// listener must bump it on sub-entity changes or clients never refetch.
func TestHandleTicketUpdateLastUpdated(t *testing.T) {
	t.Run("bumps ticket and project updated times", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		ticketBefore, err := GetTicketByIDSimple(s, 1)
		require.NoError(t, err)
		projectBefore, err := GetProjectSimpleByID(s, 1)
		require.NoError(t, err)
		_ = s.Close()

		events.TestListener(t, &TicketRelationCreatedEvent{
			Ticket: &ticketBefore,
			Doer:   &user.User{ID: 1},
		}, &HandleTicketUpdateLastUpdated{})

		s2 := db.NewSession()
		defer s2.Close()
		ticketAfter, err := GetTicketByIDSimple(s2, 1)
		require.NoError(t, err)
		projectAfter, err := GetProjectSimpleByID(s2, 1)
		require.NoError(t, err)

		require.True(t, ticketAfter.Updated.After(ticketBefore.Updated), "ticket updated time must advance")
		require.True(t, projectAfter.Updated.After(projectBefore.Updated), "project updated time must advance")
	})

	t.Run("does not fail for a nonexistent ticket", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)

		events.TestListener(t, &TicketRelationCreatedEvent{
			Ticket: &Ticket{ID: 99999},
			Doer:   &user.User{ID: 1},
		}, &HandleTicketUpdateLastUpdated{})
	})
}

// Access-filtering only excludes owners without access to the ticket's project, not disabled
// ones: recalculating positions for a disabled owner's filter must not fail it for everyone.
func TestUpdateTicketInSavedFilterViews_InactiveFilterOwner(t *testing.T) {
	// Positions are crowded enough to force a recalculation when a ticket is added.
	createCrowdedFilterView := func(t *testing.T, s *xorm.Session, filterID, viewID, ownerID int64) *ProjectView {
		view, _ := createKanbanFilterView(t, s, filterID, viewID, ownerID, "done = false")
		_, err := s.Insert(&TicketPosition{TicketID: 2, ProjectViewID: view.ID, Position: MinPositionSpacing / 2})
		require.NoError(t, err)
		return view
	}

	db.LoadAndAssertFixtures(t)
	s := db.NewSession()
	disabledOwnerView := createCrowdedFilterView(t, s, 9998, 9998, 17)
	activeOwnerView := createCrowdedFilterView(t, s, 9999, 9999, 1)
	// Filters of users without access are skipped anyway, so share project 1 with the disabled owner.
	_, err := s.Insert(&ProjectUser{UserID: 17, ProjectID: 1, Permission: PermissionRead})
	require.NoError(t, err)
	require.NoError(t, s.Commit())
	_ = s.Close()

	events.TestListener(t, &TicketUpdatedEvent{
		Ticket: &Ticket{ID: 1, ProjectID: 1},
		Doer:   &user.User{ID: 1},
	}, &UpdateTicketInSavedFilterViews{})

	s2 := db.NewSession()
	defer s2.Close()

	// The filter of the active owner is still maintained,
	db.AssertExists(t, "ticket_buckets", map[string]interface{}{
		"ticket_id":       1,
		"project_view_id": activeOwnerView.ID,
	}, false)

	// the one of the disabled owner is skipped.
	db.AssertMissing(t, "ticket_buckets", map[string]interface{}{
		"ticket_id":       1,
		"project_view_id": disabledOwnerView.ID,
	})
}

func TestUpdateTicketsBatchInSavedFilterViews(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	s := db.NewSession()

	view, _ := createKanbanFilterView(t, s, 9999, 9999, 1, "done = false")
	require.NoError(t, s.Commit())
	_ = s.Close()

	events.TestListener(t, &TicketsBatchCreatedEvent{
		Tickets: []*Ticket{
			{ID: 1, ProjectID: 1, Index: 1},
			{ID: 3, ProjectID: 1, Index: 3},
		},
		Doer: &user.User{ID: 1},
	}, &UpdateTicketsBatchInSavedFilterViews{})

	for _, ticketID := range []int64{1, 3} {
		db.AssertExists(t, "ticket_buckets", map[string]interface{}{
			"ticket_id":       ticketID,
			"project_view_id": view.ID,
		}, false)
		db.AssertExists(t, "ticket_positions", map[string]interface{}{
			"ticket_id":       ticketID,
			"project_view_id": view.ID,
		}, false)
	}

	s2 := db.NewSession()
	defer s2.Close()
	positions := []*TicketPosition{}
	require.NoError(t, s2.Where("project_view_id = ?", view.ID).In("ticket_id", 1, 3).Find(&positions))
	require.Len(t, positions, 2)

	positionByTicket := map[int64]float64{}
	for _, p := range positions {
		positionByTicket[p.TicketID] = p.Position
	}
	assert.NotZero(t, positionByTicket[1])
	assert.NotZero(t, positionByTicket[3])
	// Each ticket lands on top of the view, so later batch members get smaller positions.
	assert.Less(t, positionByTicket[3], positionByTicket[1])
}

func newKanbanView(t *testing.T, s *xorm.Session, viewID, projectID, ownerID int64) (*ProjectView, *Bucket) {
	view := &ProjectView{
		ID:                      viewID,
		ProjectID:               projectID,
		Title:                   "kanban",
		ViewKind:                ProjectViewKindKanban,
		BucketConfigurationMode: BucketConfigurationModeManual,
	}
	_, err := s.Insert(view)
	require.NoError(t, err)

	bucket := &Bucket{ProjectViewID: view.ID, Title: "backlog", CreatedByID: ownerID}
	_, err = s.Insert(bucket)
	require.NoError(t, err)

	return view, bucket
}

func createKanbanFilterView(t *testing.T, s *xorm.Session, filterID, viewID, ownerID int64, filter string) (*ProjectView, *Bucket) {
	_, err := s.Insert(&SavedFilter{
		ID:      filterID,
		Title:   "filter",
		OwnerID: ownerID,
		Filters: &TicketCollection{Filter: filter},
	})
	require.NoError(t, err)

	return newKanbanView(t, s, viewID, getProjectIDFromSavedFilterID(filterID), ownerID)
}

// A filter can only contain tickets its owner can see, so filters of users without
// access to the ticket's project must neither be evaluated nor receive rows.
// Ticket 1 lives on project 1 (owner user 1), ticket 34 on project 20 (owner user 13); neither is shared.
func TestUpdateTicketsInSavedFilterViews_OnlyFiltersOfUsersWithAccess(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	s := db.NewSession()
	user1View, _ := createKanbanFilterView(t, s, 9999, 9999, 1, "done = false")
	user13View, _ := createKanbanFilterView(t, s, 9998, 9998, 13, "done = false")
	require.NoError(t, s.Commit())
	_ = s.Close()

	events.TestListener(t, &TicketsBatchCreatedEvent{
		Tickets: []*Ticket{
			{ID: 1, ProjectID: 1, Index: 1},
			{ID: 34, ProjectID: 20, Index: 20},
		},
		Doer: &user.User{ID: 1},
	}, &UpdateTicketsBatchInSavedFilterViews{})

	for _, table := range []string{"ticket_buckets", "ticket_positions"} {
		db.AssertExists(t, table, map[string]interface{}{"ticket_id": 1, "project_view_id": user1View.ID}, false)
		db.AssertExists(t, table, map[string]interface{}{"ticket_id": 34, "project_view_id": user13View.ID}, false)
		db.AssertMissing(t, table, map[string]interface{}{"ticket_id": 34, "project_view_id": user1View.ID})
		db.AssertMissing(t, table, map[string]interface{}{"ticket_id": 1, "project_view_id": user13View.ID})
	}
}

// Access via share, team or ancestor ownership must feed the filter like direct ownership.
func TestUpdateTicketsInSavedFilterViews_AccessViaShareOrParent(t *testing.T) {
	assertHasRows := func(t *testing.T, ticketID, viewID int64) {
		for _, table := range []string{"ticket_buckets", "ticket_positions"} {
			db.AssertExists(t, table, map[string]interface{}{"ticket_id": ticketID, "project_view_id": viewID}, false)
		}
	}
	assertNoRows := func(t *testing.T, ticketID, viewID int64) {
		for _, table := range []string{"ticket_buckets", "ticket_positions"} {
			db.AssertMissing(t, table, map[string]interface{}{"ticket_id": ticketID, "project_view_id": viewID})
		}
	}

	// Project 9 is owned by user 6 and shared read-only with user 1 only via users_projects id 3 (no team path); user 16 has no access.
	t.Run("direct project share", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		sharedView, _ := createKanbanFilterView(t, s, 9999, 9999, 1, "done = false")
		noAccessView, _ := createKanbanFilterView(t, s, 9998, 9998, 16, "done = false")
		require.NoError(t, s.Commit())
		_ = s.Close()

		events.TestListener(t, &TicketUpdatedEvent{
			Ticket: &Ticket{ID: 18, ProjectID: 9},
			Doer:   &user.User{ID: 1},
		}, &UpdateTicketInSavedFilterViews{})

		assertHasRows(t, 18, sharedView.ID)
		assertNoRows(t, 18, noAccessView.ID)
	})

	// Project 6 is owned by user 6 and shared read-only with team 2 (team_projects id 2), whose only member is user 1.
	t.Run("team project share", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		teamView, _ := createKanbanFilterView(t, s, 9999, 9999, 1, "done = false")
		noAccessView, _ := createKanbanFilterView(t, s, 9998, 9998, 16, "done = false")
		require.NoError(t, s.Commit())
		_ = s.Close()

		events.TestListener(t, &TicketUpdatedEvent{
			Ticket: &Ticket{ID: 15, ProjectID: 6},
			Doer:   &user.User{ID: 1},
		}, &UpdateTicketInSavedFilterViews{})

		assertHasRows(t, 15, teamView.ID)
		assertNoRows(t, 15, noAccessView.ID)
	})

	// Fresh parent/child pair so ancestor ownership is the only access path (project 19's
	// owner, user 6, has a direct admin share on it too, which would otherwise mask this).
	t.Run("parent project owner", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		const (
			childProjectID int64 = 9991
			ticketID       int64 = 9990
			parentOwnerID  int64 = 16
			childOwnerID   int64 = 13
			noAccessID     int64 = 2
		)
		parentProjectID := int64(9990)
		insertTestProject(t, s, &Project{ID: parentProjectID, Title: "ancestor parent", Identifier: "ANCPARENT", OwnerID: parentOwnerID})
		insertTestProject(t, s, &Project{ID: childProjectID, Title: "ancestor child", Identifier: "ANCCHILD", OwnerID: childOwnerID, ParentProjectID: &parentProjectID})
		_, err := s.Insert(&Ticket{ID: ticketID, Title: "child project ticket", ProjectID: childProjectID, Index: 1, CreatedByID: childOwnerID})
		require.NoError(t, err)

		parentOwnerView, _ := createKanbanFilterView(t, s, 9999, 9999, parentOwnerID, "done = false")
		noAccessView, _ := createKanbanFilterView(t, s, 9998, 9998, noAccessID, "done = false")
		require.NoError(t, s.Commit())
		_ = s.Close()

		events.TestListener(t, &TicketUpdatedEvent{
			Ticket: &Ticket{ID: ticketID, ProjectID: childProjectID},
			Doer:   &user.User{ID: 1},
		}, &UpdateTicketInSavedFilterViews{})

		assertHasRows(t, ticketID, parentOwnerView.ID)
		assertNoRows(t, ticketID, noAccessView.ID)
	})
}

// Tickets not matching the filter expression get no rows even though the owner can see them.
func TestUpdateTicketsInSavedFilterViews_TicketNotInFilter(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	s := db.NewSession()
	view, _ := createKanbanFilterView(t, s, 9999, 9999, 1, "done = false")
	require.NoError(t, s.Commit())
	_ = s.Close()

	// Ticket 2 is done.
	events.TestListener(t, &TicketUpdatedEvent{
		Ticket: &Ticket{ID: 2, ProjectID: 1},
		Doer:   &user.User{ID: 1},
	}, &UpdateTicketInSavedFilterViews{})

	db.AssertMissing(t, "ticket_buckets", map[string]interface{}{"ticket_id": 2, "project_view_id": view.ID})
	db.AssertMissing(t, "ticket_positions", map[string]interface{}{"ticket_id": 2, "project_view_id": view.ID})
}

// Covers multi-view fan-out and the per-view bucket_id LEFT JOIN match, neither tested above.
func TestUpdateTicketsInSavedFilterViews_BucketIDFilterAndMultipleViews(t *testing.T) {
	t.Run("multiple views of one filter", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		// createKanbanFilterView already inserts the filter, so the second view only adds a ProjectView + Bucket.
		view1, bucket1 := createKanbanFilterView(t, s, 9990, 9990, 1, "done = false")
		view2, bucket2 := newKanbanView(t, s, 9991, view1.ProjectID, 1)
		require.NoError(t, s.Commit())
		_ = s.Close()

		events.TestListener(t, &TicketUpdatedEvent{
			Ticket: &Ticket{ID: 1, ProjectID: 1},
			Doer:   &user.User{ID: 1},
		}, &UpdateTicketInSavedFilterViews{})

		for _, vb := range []struct {
			view   *ProjectView
			bucket *Bucket
		}{{view1, bucket1}, {view2, bucket2}} {
			// Each view has its own default bucket; the ticket must land in that view's own bucket, not the other view's.
			db.AssertExists(t, "ticket_buckets", map[string]interface{}{"ticket_id": 1, "project_view_id": vb.view.ID, "bucket_id": vb.bucket.ID}, false)
			db.AssertExists(t, "ticket_positions", map[string]interface{}{"ticket_id": 1, "project_view_id": vb.view.ID}, false)
		}
	})

	t.Run("filter on bucket_id", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()

		const filterID, viewID int64 = 9992, 9992
		view, _ := newKanbanView(t, s, viewID, getProjectIDFromSavedFilterID(filterID), 1)
		bucket := &Bucket{ProjectViewID: view.ID, Title: "target", CreatedByID: 1}
		_, err := s.Insert(bucket)
		require.NoError(t, err)

		_, err = s.Insert(&SavedFilter{
			ID:      filterID,
			Title:   "bucket filter",
			OwnerID: 1,
			Filters: &TicketCollection{Filter: fmt.Sprintf("done = false && bucket_id = %d", bucket.ID)},
		})
		require.NoError(t, err)

		plainView, _ := createKanbanFilterView(t, s, 9993, 9993, 1, "done = false")
		require.NoError(t, s.Commit())
		_ = s.Close()

		events.TestListener(t, &TicketUpdatedEvent{
			Ticket: &Ticket{ID: 1, ProjectID: 1},
			Doer:   &user.User{ID: 1},
		}, &UpdateTicketInSavedFilterViews{})

		// The plain done=false filter is unaffected by the bucket_id filter's join path.
		db.AssertExists(t, "ticket_buckets", map[string]interface{}{"ticket_id": 1, "project_view_id": plainView.ID}, false)
		db.AssertExists(t, "ticket_positions", map[string]interface{}{"ticket_id": 1, "project_view_id": plainView.ID}, false)

		// Ticket 1 has no ticket_buckets row in this view yet, so the LEFT JOIN yields no match.
		db.AssertMissing(t, "ticket_buckets", map[string]interface{}{"ticket_id": 1, "project_view_id": view.ID})
		db.AssertMissing(t, "ticket_positions", map[string]interface{}{"ticket_id": 1, "project_view_id": view.ID})
	})

	t.Run("filter on bucket_id, ticket already in bucket", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()

		const filterID, viewID int64 = 9994, 9994
		view, _ := newKanbanView(t, s, viewID, getProjectIDFromSavedFilterID(filterID), 1)
		bucket := &Bucket{ProjectViewID: view.ID, Title: "target", CreatedByID: 1}
		_, err := s.Insert(bucket)
		require.NoError(t, err)

		_, err = s.Insert(&SavedFilter{
			ID:      filterID,
			Title:   "bucket filter",
			OwnerID: 1,
			Filters: &TicketCollection{Filter: fmt.Sprintf("done = false && bucket_id = %d", bucket.ID)},
		})
		require.NoError(t, err)

		// Ticket 1 is already in the matching bucket for this view, so the join now matches it.
		_, err = s.Insert(&TicketBucket{TicketID: 1, ProjectViewID: view.ID, BucketID: bucket.ID})
		require.NoError(t, err)
		require.NoError(t, s.Commit())
		_ = s.Close()

		events.TestListener(t, &TicketUpdatedEvent{
			Ticket: &Ticket{ID: 1, ProjectID: 1},
			Doer:   &user.User{ID: 1},
		}, &UpdateTicketInSavedFilterViews{})

		// The freshly computed position is written even though the bucket already existed.
		db.AssertExists(t, "ticket_buckets", map[string]interface{}{"ticket_id": 1, "project_view_id": view.ID, "bucket_id": bucket.ID}, false)
		db.AssertExists(t, "ticket_positions", map[string]interface{}{"ticket_id": 1, "project_view_id": view.ID}, false)

		s3 := db.NewSession()
		defer s3.Close()
		position := &TicketPosition{}
		has, err := s3.Where("ticket_id = ? AND project_view_id = ?", 1, view.ID).Get(position)
		require.NoError(t, err)
		require.True(t, has)
		assert.NotZero(t, position.Position)
	})
}

// A filter that fails to parse is logged and skipped, not treated as a listener error
// that would abort processing for every other filter.
func TestUpdateTicketsInSavedFilterViews_InvalidFilterIsSkipped(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	s := db.NewSession()

	const brokenFilterID, brokenViewID int64 = 9995, 9995
	// bogus_field has no corresponding Ticket struct field, so parsing rejects it with ErrInvalidTicketField.
	brokenView, _ := createKanbanFilterView(t, s, brokenFilterID, brokenViewID, 1, "bogus_field = 1")

	healthyView, _ := createKanbanFilterView(t, s, 9996, 9996, 1, "done = false")
	require.NoError(t, s.Commit())
	_ = s.Close()

	events.TestListener(t, &TicketUpdatedEvent{
		Ticket: &Ticket{ID: 1, ProjectID: 1},
		Doer:   &user.User{ID: 1},
	}, &UpdateTicketInSavedFilterViews{})

	db.AssertExists(t, "ticket_buckets", map[string]interface{}{"ticket_id": 1, "project_view_id": healthyView.ID}, false)
	db.AssertExists(t, "ticket_positions", map[string]interface{}{"ticket_id": 1, "project_view_id": healthyView.ID}, false)

	db.AssertMissing(t, "ticket_buckets", map[string]interface{}{"ticket_id": 1, "project_view_id": brokenView.ID})
	db.AssertMissing(t, "ticket_positions", map[string]interface{}{"ticket_id": 1, "project_view_id": brokenView.ID})
}

// Subscriptions survive losing access to the entity they point at: nothing
// purges them when a share is removed, and access can change with no
// revocation event at all. Every notification listener must therefore re-check
// read permission before delivering.
//
// Ticket 32 lives on project 3, which user 2 can read and user 6 cannot.
func TestSubscriberNotifications_SkipUsersWithoutReadAccess(t *testing.T) {
	const (
		ticketID    int64 = 32
		projectID   int64 = 3
		withAccess  int64 = 2
		lostAccess  int64 = 6
		doerID      int64 = 1
		assigneeID  int64 = 3
		childProjID int64 = 9990
	)

	subscribeBoth := func(t *testing.T, s *xorm.Session, entityType SubscriptionEntityType, entityID int64) {
		for _, userID := range []int64{withAccess, lostAccess} {
			_, err := s.Insert(&Subscription{
				UserID:     userID,
				EntityType: entityType,
				EntityID:   entityID,
			})
			require.NoError(t, err)
		}
	}

	assertOnlySubscriberWithAccessNotified := func(t *testing.T, notificationName string) {
		db.AssertExists(t, "notifications", map[string]interface{}{
			"notifiable_id": withAccess,
			"name":          notificationName,
		}, false)
		db.AssertMissing(t, "notifications", map[string]interface{}{
			"notifiable_id": lostAccess,
			"name":          notificationName,
		})
	}

	t.Run("ticket comment", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		subscribeBoth(t, s, SubscriptionEntityTicket, ticketID)

		ticket, err := GetTicketByIDSimple(s, ticketID)
		require.NoError(t, err)

		comment := &TicketComment{Comment: "secret", TicketID: ticketID, AuthorID: doerID}
		_, err = s.Insert(comment)
		require.NoError(t, err)
		require.NoError(t, s.Commit())
		_ = s.Close()

		events.TestListener(t, &TicketCommentCreatedEvent{
			Ticket:  &ticket,
			Doer:    &user.User{ID: doerID},
			Comment: comment,
		}, &SendTicketCommentNotification{})

		assertOnlySubscriberWithAccessNotified(t, (&TicketCommentNotification{}).Name())
	})

	t.Run("ticket assigned", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		subscribeBoth(t, s, SubscriptionEntityTicket, ticketID)

		ticket, err := GetTicketByIDSimple(s, ticketID)
		require.NoError(t, err)
		assignee, err := user.GetUserByID(s, assigneeID)
		require.NoError(t, err)
		require.NoError(t, s.Commit())
		_ = s.Close()

		events.TestListener(t, &TicketAssigneeCreatedEvent{
			Ticket:   &ticket,
			Assignee: assignee,
			Doer:     &user.User{ID: doerID},
		}, &SendTicketAssignedNotification{})

		assertOnlySubscriberWithAccessNotified(t, (&TicketAssignedNotification{}).Name())
	})

	t.Run("ticket deleted", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		subscribeBoth(t, s, SubscriptionEntityTicket, ticketID)

		ticket, err := GetTicketByIDSimple(s, ticketID)
		require.NoError(t, err)
		require.NoError(t, s.Commit())
		_ = s.Close()

		events.TestListener(t, &TicketDeletedEvent{
			Ticket: &ticket,
			Doer:   &user.User{ID: doerID},
		}, &SendTicketDeletedNotification{})

		assertOnlySubscriberWithAccessNotified(t, (&TicketDeletedNotification{}).Name())
	})

	t.Run("ticket created", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		subscribeBoth(t, s, SubscriptionEntityTicket, ticketID)

		ticket, err := GetTicketByIDSimple(s, ticketID)
		require.NoError(t, err)
		require.NoError(t, s.Commit())
		_ = s.Close()

		events.TestListener(t, &TicketCreatedEvent{
			Ticket: &ticket,
			Doer:   &user.User{ID: doerID},
		}, &SendTicketCreatedNotification{})

		assertOnlySubscriberWithAccessNotified(t, (&TicketCreatedNotification{}).Name())
	})

	// Subscribers are inherited from the parent project, but the notification
	// discloses the newly created child, so the child is what gets checked.
	t.Run("project created", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		subscribeBoth(t, s, SubscriptionEntityProject, projectID)

		parentID := projectID
		child := &Project{
			ID:              childProjID,
			Title:           "child",
			Identifier:      "CHILD",
			OwnerID:         doerID,
			ParentProjectID: &parentID,
		}
		insertTestProject(t, s, child)
		require.NoError(t, s.Commit())
		_ = s.Close()

		events.TestListener(t, &ProjectCreatedEvent{
			Project: child,
			Doer:    &user.User{ID: doerID},
		}, &SendProjectCreatedNotification{})

		assertOnlySubscriberWithAccessNotified(t, (&ProjectCreatedNotification{}).Name())
	})
}

// The listener runs after the deleting transaction committed, so the ticket is already
// soft-deleted by the time it looks up who to notify.
func TestSendTicketDeletedNotification(t *testing.T) {
	// Ticket 32 belongs to project 3, which user 2 can read and user 6 cannot.
	const (
		ticketID     = 32
		projectID    = 3
		subscriberID = 2
		outsiderID   = 6
	)

	doer := &user.User{ID: 3}
	notificationName := (&TicketDeletedNotification{}).Name()

	deleteSubscribedTicket := func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()

		for _, userID := range []int64{subscriberID, outsiderID} {
			_, err := s.Insert(&Subscription{
				EntityType: SubscriptionEntityTicket,
				EntityID:   ticketID,
				UserID:     userID,
			})
			require.NoError(t, err)
		}

		ticket := &Ticket{ID: ticketID}
		require.NoError(t, ticket.ReadOne(s, doer))
		require.Equal(t, int64(projectID), ticket.ProjectID)

		canRead, _, err := (&Project{ID: projectID}).CanRead(s, &user.User{ID: subscriberID})
		require.NoError(t, err)
		require.True(t, canRead)
		canRead, _, err = (&Project{ID: projectID}).CanRead(s, &user.User{ID: outsiderID})
		require.NoError(t, err)
		require.False(t, canRead)

		require.NoError(t, ticket.Delete(s, doer))
		require.NoError(t, s.Commit())
		_ = s.Close()

		s2 := db.NewSession()
		softDeleted, err := s2.Unscoped().Where("id = ? AND deleted_at IS NOT NULL", ticketID).Exist(&Ticket{})
		require.NoError(t, err)
		require.True(t, softDeleted, "the ticket must be soft-deleted before the event fires")
		_ = s2.Close()

		events.TestListener(t, &TicketDeletedEvent{Ticket: ticket, Doer: doer}, &SendTicketDeletedNotification{})
	}

	t.Run("notifies a subscriber who can read the project", func(t *testing.T) {
		deleteSubscribedTicket(t)

		db.AssertExists(t, "notifications", map[string]interface{}{
			"notifiable_id": subscriberID,
			"name":          notificationName,
		}, false)
	})
	t.Run("does not notify a subscriber who cannot read the project", func(t *testing.T) {
		deleteSubscribedTicket(t)

		db.AssertMissing(t, "notifications", map[string]interface{}{
			"notifiable_id": outsiderID,
			"name":          notificationName,
		})
	})
}

// The listener registry is global and watermill rejects duplicate handler
// names, so register once per process (relevant for -count > 1).
var registerAuditEventsOnce sync.Once

// Driving events through the real router instead of calling the listener
// directly is what makes these regression tests of the registration itself.
func startAuditLogForTest(t *testing.T) string {
	t.Helper()
	logfile := filepath.Join(t.TempDir(), "audit.log")
	config.AuditLogfile.Set(logfile)
	require.NoError(t, audit.Init())
	t.Cleanup(audit.Close)

	license.SetForTests([]license.Feature{license.FeatureAuditLogs})
	t.Cleanup(license.ResetForTests)

	registerAuditEventsOnce.Do(registerEventsForAuditLogging)

	events.Unfake()
	t.Cleanup(events.Fake)
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	ready, err := events.InitEventsForTesting(ctx)
	require.NoError(t, err)
	<-ready
	return logfile
}

func waitForAuditEntries(t *testing.T, logfile string, n int) []audit.Entry {
	t.Helper()
	var lines [][]byte
	require.Eventually(t, func() bool {
		c, err := os.ReadFile(logfile)
		if err != nil {
			return false
		}
		content := bytes.TrimSpace(c)
		if len(content) == 0 {
			return false
		}
		lines = bytes.Split(content, []byte("\n"))
		return len(lines) >= n
	}, 5*time.Second, 10*time.Millisecond, "expected %d audit entries", n)

	entries := make([]audit.Entry, 0, len(lines))
	for _, line := range lines {
		var entry audit.Entry
		require.NoError(t, json.Unmarshal(line, &entry))
		entries = append(entries, entry)
	}
	return entries
}

// A full personal data export is the most sensitive self-service action there is.
func TestAuditUserDataExportRequested(t *testing.T) {
	logfile := startAuditLogForTest(t)

	require.NoError(t, events.Dispatch(&UserDataExportRequestedEvent{User: &user.User{ID: 42}}))

	entries := waitForAuditEntries(t, logfile, 1)
	require.Len(t, entries, 1)
	entry := entries[0]
	assert.Equal(t, audit.ActionUserDataExportRequested, entry.Action)
	assert.Equal(t, audit.UserActor(42), entry.Actor)
	assert.Equal(t, audit.UserTarget(42), entry.Target)
	assert.Equal(t, audit.OutcomeSuccess, entry.Outcome)
}

func TestAuditTicketPurged(t *testing.T) {
	logfile := startAuditLogForTest(t)

	require.NoError(t, events.Dispatch(&TicketPurgedEvent{
		Ticket: &Ticket{
			ID:        51,
			ProjectID: 1,
		},
		Doer: &user.User{ID: 3},
	}))
	waitForAuditEntries(t, logfile, 1)
	require.NoError(t, events.Dispatch(&TicketPurgedEvent{Ticket: &Ticket{
		ID:        52,
		ProjectID: 1,
	}}))
	entries := waitForAuditEntries(t, logfile, 2)
	require.Len(t, entries, 2)

	assert.Equal(t, audit.ActionTicketPurged, entries[0].Action)
	assert.Equal(t, audit.ActorFromDoerID(3), entries[0].Actor)
	assert.Equal(t, audit.TicketTarget(51), entries[0].Target)
	assert.Equal(t, map[string]any{"project_id": float64(1)}, entries[0].Metadata)

	assert.Equal(t, audit.ActionTicketPurged, entries[1].Action)
	assert.Equal(t, audit.SystemActor(), entries[1].Actor, "retention cron")
	assert.Equal(t, audit.TicketTarget(52), entries[1].Target)
}

func TestAuditProjectPurged(t *testing.T) {
	logfile := startAuditLogForTest(t)

	require.NoError(t, events.Dispatch(&ProjectPurgedEvent{
		Project: &Project{ID: 45},
		Doer:    &user.User{ID: 3},
	}))
	waitForAuditEntries(t, logfile, 1)
	require.NoError(t, events.Dispatch(&ProjectPurgedEvent{Project: &Project{ID: 46}}))
	entries := waitForAuditEntries(t, logfile, 2)
	require.Len(t, entries, 2)

	assert.Equal(t, audit.ActionProjectPurged, entries[0].Action)
	assert.Equal(t, audit.ActorFromDoerID(3), entries[0].Actor)
	assert.Equal(t, audit.ProjectTarget(45), entries[0].Target)

	assert.Equal(t, audit.ActionProjectPurged, entries[1].Action)
	assert.Equal(t, audit.SystemActor(), entries[1].Actor, "retention cron")
	assert.Equal(t, audit.ProjectTarget(46), entries[1].Target)
}

func TestWebhookDeliveryListenerSkipsErrorReporting(t *testing.T) {
	db.LoadAndAssertFixtures(t)

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer ts.Close()

	// httptest binds to loopback, which the SSRF-safe client blocks by default.
	previousAllowNonRoutable := config.OutgoingRequestsAllowNonRoutableIPs.GetBool()
	config.OutgoingRequestsAllowNonRoutableIPs.Set(true)
	previousClient := webhookClient
	webhookClient = nil
	t.Cleanup(func() {
		config.OutgoingRequestsAllowNonRoutableIPs.Set(previousAllowNonRoutable)
		webhookClient = previousClient
	})

	s := db.NewSession()
	webhook := &Webhook{
		TargetURL:   ts.URL,
		Events:      []string{"ticket.updated"},
		ProjectID:   1,
		CreatedByID: 1,
	}
	_, err := s.Insert(webhook)
	require.NoError(t, err)
	require.NoError(t, s.Commit())
	_ = s.Close()

	payload, err := json.Marshal(&WebhookDeliveryEvent{
		WebhookID: webhook.ID,
		Payload:   &WebhookPayload{EventName: "ticket.updated"},
	})
	require.NoError(t, err)

	msg := message.NewMessage("test", payload)
	err = (&WebhookDeliveryListener{}).Handle(msg)

	require.Error(t, err)
	assert.Equal(t, "true", msg.Metadata.Get(events.MetadaticketipErrorReporting))
}

// Existing rows must follow the ticket's done state into and out of the view's done bucket.
func TestUpdateTicketsInSavedFilterViews_DoneBucket(t *testing.T) {
	setup := func(t *testing.T, ticketID int64, startInDoneBucket bool) (view *ProjectView, defaultBucket, doneBucket *Bucket) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		view, defaultBucket = createKanbanFilterView(t, s, 9999, 9999, 1, "project = 1")
		doneBucket = &Bucket{ProjectViewID: view.ID, Title: "done", CreatedByID: 1}
		_, err := s.Insert(doneBucket)
		require.NoError(t, err)
		view.DoneBucketID = doneBucket.ID
		_, err = s.ID(view.ID).Cols("done_bucket_id").Update(view)
		require.NoError(t, err)

		startBucket := defaultBucket
		if startInDoneBucket {
			startBucket = doneBucket
		}
		_, err = s.Insert(&TicketBucket{TicketID: ticketID, ProjectViewID: view.ID, BucketID: startBucket.ID})
		require.NoError(t, err)
		require.NoError(t, s.Commit())
		_ = s.Close()
		return
	}

	t.Run("done ticket moves to done bucket", func(t *testing.T) {
		view, _, doneBucket := setup(t, 2, false)

		events.TestListener(t, &TicketUpdatedEvent{
			Ticket: &Ticket{ID: 2, ProjectID: 1, Done: true},
			Doer:   &user.User{ID: 1},
		}, &UpdateTicketInSavedFilterViews{})

		db.AssertExists(t, "ticket_buckets", map[string]interface{}{"ticket_id": 2, "project_view_id": view.ID, "bucket_id": doneBucket.ID}, false)
	})

	t.Run("undone ticket moves out of done bucket", func(t *testing.T) {
		view, defaultBucket, _ := setup(t, 1, true)

		events.TestListener(t, &TicketUpdatedEvent{
			Ticket: &Ticket{ID: 1, ProjectID: 1, Done: false},
			Doer:   &user.User{ID: 1},
		}, &UpdateTicketInSavedFilterViews{})

		db.AssertExists(t, "ticket_buckets", map[string]interface{}{"ticket_id": 1, "project_view_id": view.ID, "bucket_id": defaultBucket.ID}, false)
	})
}

// GHSA-4hv6-xc92-j86g
func TestTOTPAccountLockRevokesSessions(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	events.ClearDispatchedEvents()
	u := &user.User{ID: 2}
	// keyvalue store is process-global; reset counter between runs.
	_ = keyvalue.Del(u.GetFailedTOTPAttemptsKey())

	for i := 0; i < 10; i++ {
		user.HandleFailedTOTPAuth(u)
	}

	locked := events.GetDispatchedEvents((&user.AccountLockedEvent{}).Name())
	require.Len(t, locked, 1)
	assert.Equal(t, &user.AccountLockedEvent{UserID: 2}, locked[0])
	db.AssertExists(t, "sessions", map[string]interface{}{"user_id": 2}, false)

	events.TestListener(t, locked[0], &RevokeSessionsOnAccountLock{})

	db.AssertMissing(t, "sessions", map[string]interface{}{"user_id": 2})
	db.AssertExists(t, "sessions", map[string]interface{}{"user_id": 1}, false)
	assert.Equal(t, &SessionsRevokedEvent{UserID: 2}, singleDispatchedEvent[*SessionsRevokedEvent](t))
}

func webhookDeliveriesByID(t *testing.T) map[int64]*WebhookDeliveryEvent {
	t.Helper()
	delivered := map[int64]*WebhookDeliveryEvent{}
	for _, e := range events.GetDispatchedEvents((&WebhookDeliveryEvent{}).Name()) {
		d := e.(*WebhookDeliveryEvent)
		delivered[d.WebhookID] = d
	}
	return delivered
}

func TestWebhookListener_RoutesByStoredTicketProject(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	events.ClearDispatchedEvents()

	// Ticket 13 lives in project 2, which user 1 can't read.
	forged := &TicketUpdatedEvent{
		Ticket: &Ticket{ID: 13, ProjectID: 1},
		Doer:   &user.User{ID: 1},
	}
	events.TestListener(t, forged, &WebhookListener{EventName: "ticket.updated"})

	delivered := webhookDeliveriesByID(t)
	assert.NotContains(t, delivered, int64(1))
	assert.Contains(t, delivered, int64(5), "project 2's own webhook should get the event")
}

func TestWebhookListener_TicketPayloadUsesCreatorAccess(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	s := db.NewSession()
	defer s.Close()

	// User 15 reads project 1 but not project 10 (related ticket 19); user 1 reads both.
	_, err := s.Insert(&ProjectUser{UserID: 15, ProjectID: 1, Permission: PermissionRead})
	require.NoError(t, err)
	readerHook := &Webhook{
		TargetURL:   "https://example.com/reader",
		Events:      []string{"ticket.updated"},
		ProjectID:   1,
		CreatedByID: 15,
	}
	_, err = s.Insert(readerHook)
	require.NoError(t, err)
	_, err = s.Insert(&TicketRelation{TicketID: 1, OtherTicketID: 19, RelationKind: RelationKindRelated, CreatedByID: 1})
	require.NoError(t, err)
	require.NoError(t, s.Commit())

	events.ClearDispatchedEvents()
	events.TestListener(t, &TicketUpdatedEvent{Ticket: &Ticket{ID: 1, ProjectID: 1}, Doer: &user.User{ID: 1}}, &WebhookListener{EventName: "ticket.updated"})

	relatedIDs := func(d *WebhookDeliveryEvent) []int64 {
		require.NotNil(t, d)
		ticket, ok := d.Payload.Data.(map[string]interface{})["ticket"].(Ticket)
		require.True(t, ok, "ticket should be reloaded")
		ids := []int64{}
		for _, related := range ticket.RelatedTickets[RelationKindRelated] {
			ids = append(ids, related.ID)
		}
		return ids
	}

	delivered := webhookDeliveriesByID(t)
	assert.Contains(t, relatedIDs(delivered[1]), int64(19))
	assert.NotContains(t, relatedIDs(delivered[readerHook.ID]), int64(19))
}

func TestWebhookListener_DeliversTicketDeletedForTrashedTicket(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	s := db.NewSession()
	defer s.Close()

	hook := &Webhook{
		TargetURL:   "https://example.com/deleted",
		Events:      []string{"ticket.deleted"},
		ProjectID:   1,
		CreatedByID: 1,
	}
	_, err := s.Insert(hook)
	require.NoError(t, err)
	require.NoError(t, s.Commit())

	doer := &user.User{ID: 1}
	trashTicketForTest(t, 1, doer)

	events.ClearDispatchedEvents()
	events.TestListener(t, &TicketDeletedEvent{
		Ticket: &Ticket{
			ID:        1,
			ProjectID: 1,
			Title:     "ticket #1",
		},
		Doer: doer,
	}, &WebhookListener{EventName: "ticket.deleted"})

	delivered := webhookDeliveriesByID(t)
	require.Contains(t, delivered, hook.ID)
	ticket, ok := delivered[hook.ID].Payload.Data.(map[string]interface{})["ticket"].(map[string]interface{})
	require.True(t, ok, "ticket should be the event's copy")
	assert.Equal(t, "ticket #1", ticket["title"])
}

func TestWebhookListener_DeliversTicketPurged(t *testing.T) {
	// Ticket 51 in project 1 is in the fixture trash, deleted long enough ago for the cron.
	deliverPurge := func(t *testing.T, purge func(t *testing.T)) map[string]interface{} {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()
		hook := &Webhook{
			TargetURL:   "https://example.com/purged",
			Events:      []string{"ticket.purged"},
			ProjectID:   1,
			CreatedByID: 1,
		}
		_, err := s.Insert(hook)
		require.NoError(t, err)
		require.NoError(t, s.Commit())

		events.ClearDispatchedEvents()
		purge(t)
		purged := events.GetDispatchedEvents((&TicketPurgedEvent{}).Name())
		require.Len(t, purged, 1)

		events.ClearDispatchedEvents()
		events.TestListener(t, purged[0], &WebhookListener{EventName: "ticket.purged"})

		delivered := webhookDeliveriesByID(t)
		require.Contains(t, delivered, hook.ID)
		data, ok := delivered[hook.ID].Payload.Data.(map[string]interface{})
		require.True(t, ok)
		ticket, ok := data["ticket"].(map[string]interface{})
		require.True(t, ok, "ticket should be the event's copy")
		assert.InDelta(t, 51, ticket["id"], 0)
		return data
	}

	t.Run("purged by a user", func(t *testing.T) {
		data := deliverPurge(t, func(t *testing.T) {
			require.NoError(t, deletePermanentlyForTest(t, 51, &user.User{ID: 1}))
		})
		doer, ok := data["doer"].(*user.User)
		require.True(t, ok, "doer should be reloaded")
		assert.Equal(t, int64(1), doer.ID)
	})
	t.Run("purged by the retention cron", func(t *testing.T) {
		data := deliverPurge(t, func(t *testing.T) {
			files.InitTestFileFixtures(t)
			deleteExpiredTickets(time.Now())
		})
		assert.Nil(t, data["doer"])
	})
}
