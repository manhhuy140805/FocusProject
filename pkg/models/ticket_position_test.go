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

	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/user"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"xorm.io/builder"
)

func TestFindPositionConflicts(t *testing.T) {
	t.Run("no conflicts", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		// Project view 1 has tickets at positions 2 and 4 - no conflicts
		conflicts, err := findPositionConflicts(s, 1, 2)
		require.NoError(t, err)
		assert.Len(t, conflicts, 1) // Only one ticket at position 2
	})

	t.Run("finds conflicts", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		// Insert two tickets with the same position
		_, err := s.Insert(&TicketPosition{TicketID: 100, ProjectViewID: 1, Position: 999})
		require.NoError(t, err)
		_, err = s.Insert(&TicketPosition{TicketID: 101, ProjectViewID: 1, Position: 999})
		require.NoError(t, err)

		conflicts, err := findPositionConflicts(s, 1, 999)
		require.NoError(t, err)
		assert.Len(t, conflicts, 2)
	})

	t.Run("no conflicts at nonexistent position", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		conflicts, err := findPositionConflicts(s, 1, 12345)
		require.NoError(t, err)
		assert.Empty(t, conflicts)
	})
}

func TestResolveTicketPositionConflicts(t *testing.T) {
	t.Run("no conflict to resolve", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		// Single ticket - no conflict
		conflicts := []*TicketPosition{
			{TicketID: 1, ProjectViewID: 1, Position: 100},
		}
		err := resolveTicketPositionConflicts(s, 1, conflicts)
		require.NoError(t, err)
	})

	t.Run("resolves conflicts with neighbors", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		// Set up: Create positions at 100, 200 (conflict), 200 (conflict), 300
		_, err := s.Insert(&TicketPosition{TicketID: 100, ProjectViewID: 1, Position: 100})
		require.NoError(t, err)
		_, err = s.Insert(&TicketPosition{TicketID: 101, ProjectViewID: 1, Position: 200})
		require.NoError(t, err)
		_, err = s.Insert(&TicketPosition{TicketID: 102, ProjectViewID: 1, Position: 200})
		require.NoError(t, err)
		_, err = s.Insert(&TicketPosition{TicketID: 103, ProjectViewID: 1, Position: 300})
		require.NoError(t, err)

		conflicts := []*TicketPosition{
			{TicketID: 101, ProjectViewID: 1, Position: 200},
			{TicketID: 102, ProjectViewID: 1, Position: 200},
		}

		err = resolveTicketPositionConflicts(s, 1, conflicts)
		require.NoError(t, err)

		// Check that the positions are now different
		var pos1, pos2 TicketPosition
		_, err = s.Where("ticket_id = ? AND project_view_id = ?", 101, 1).Get(&pos1)
		require.NoError(t, err)
		_, err = s.Where("ticket_id = ? AND project_view_id = ?", 102, 1).Get(&pos2)
		require.NoError(t, err)

		assert.NotEqual(t, pos1.Position, pos2.Position)
		// Both should be between 100 and 300
		assert.Greater(t, pos1.Position, 100.0)
		assert.Less(t, pos1.Position, 300.0)
		assert.Greater(t, pos2.Position, 100.0)
		assert.Less(t, pos2.Position, 300.0)
	})

	t.Run("resolves conflicts at start (no left neighbor)", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		// Clear existing positions for this view to control test data
		_, err := s.Where("project_view_id = ?", 99).Delete(&TicketPosition{})
		require.NoError(t, err)

		// Set up: positions at 50 (conflict), 50 (conflict), 100
		_, err = s.Insert(&TicketPosition{TicketID: 200, ProjectViewID: 99, Position: 50})
		require.NoError(t, err)
		_, err = s.Insert(&TicketPosition{TicketID: 201, ProjectViewID: 99, Position: 50})
		require.NoError(t, err)
		_, err = s.Insert(&TicketPosition{TicketID: 202, ProjectViewID: 99, Position: 100})
		require.NoError(t, err)

		conflicts := []*TicketPosition{
			{TicketID: 200, ProjectViewID: 99, Position: 50},
			{TicketID: 201, ProjectViewID: 99, Position: 50},
		}

		err = resolveTicketPositionConflicts(s, 99, conflicts)
		require.NoError(t, err)

		// Check positions are unique and between 0 and 100
		var pos1, pos2 TicketPosition
		_, err = s.Where("ticket_id = ? AND project_view_id = ?", 200, 99).Get(&pos1)
		require.NoError(t, err)
		_, err = s.Where("ticket_id = ? AND project_view_id = ?", 201, 99).Get(&pos2)
		require.NoError(t, err)

		assert.NotEqual(t, pos1.Position, pos2.Position)
		assert.GreaterOrEqual(t, pos1.Position, 0.0)
		assert.Less(t, pos1.Position, 100.0)
		assert.GreaterOrEqual(t, pos2.Position, 0.0)
		assert.Less(t, pos2.Position, 100.0)
	})

	t.Run("resolves conflicts at end (no right neighbor)", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		// Clear existing positions for this view
		_, err := s.Where("project_view_id = ?", 98).Delete(&TicketPosition{})
		require.NoError(t, err)

		// Set up: positions at 100, 200 (conflict), 200 (conflict) - no right neighbor
		_, err = s.Insert(&TicketPosition{TicketID: 300, ProjectViewID: 98, Position: 100})
		require.NoError(t, err)
		_, err = s.Insert(&TicketPosition{TicketID: 301, ProjectViewID: 98, Position: 200})
		require.NoError(t, err)
		_, err = s.Insert(&TicketPosition{TicketID: 302, ProjectViewID: 98, Position: 200})
		require.NoError(t, err)

		conflicts := []*TicketPosition{
			{TicketID: 301, ProjectViewID: 98, Position: 200},
			{TicketID: 302, ProjectViewID: 98, Position: 200},
		}

		err = resolveTicketPositionConflicts(s, 98, conflicts)
		require.NoError(t, err)

		// Check positions are unique and > 100
		var pos1, pos2 TicketPosition
		_, err = s.Where("ticket_id = ? AND project_view_id = ?", 301, 98).Get(&pos1)
		require.NoError(t, err)
		_, err = s.Where("ticket_id = ? AND project_view_id = ?", 302, 98).Get(&pos2)
		require.NoError(t, err)

		assert.NotEqual(t, pos1.Position, pos2.Position)
		assert.Greater(t, pos1.Position, 100.0)
		assert.Greater(t, pos2.Position, 100.0)
	})

	t.Run("returns error when spacing exhausted", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		// Clear existing positions for this view
		_, err := s.Where("project_view_id = ?", 97).Delete(&TicketPosition{})
		require.NoError(t, err)

		// Set up: extremely tight spacing that can't accommodate multiple tickets
		// Gap of 2e-9 with 2 conflicts means spacing of ~6.67e-10 < MinPositionSpacing (1e-9)
		basePos := 100.0
		tinyGap := 1e-9
		_, err = s.Insert(&TicketPosition{TicketID: 400, ProjectViewID: 97, Position: basePos})
		require.NoError(t, err)
		_, err = s.Insert(&TicketPosition{TicketID: 401, ProjectViewID: 97, Position: basePos + tinyGap})
		require.NoError(t, err)
		_, err = s.Insert(&TicketPosition{TicketID: 402, ProjectViewID: 97, Position: basePos + tinyGap})
		require.NoError(t, err)
		_, err = s.Insert(&TicketPosition{TicketID: 403, ProjectViewID: 97, Position: basePos + 2*tinyGap})
		require.NoError(t, err)

		conflicts := []*TicketPosition{
			{TicketID: 401, ProjectViewID: 97, Position: basePos + tinyGap},
			{TicketID: 402, ProjectViewID: 97, Position: basePos + tinyGap},
		}

		err = resolveTicketPositionConflicts(s, 97, conflicts)
		assert.True(t, IsErrNeedsFullRecalculation(err))
	})

	t.Run("handles multiple conflicts deterministically", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		// Clear existing positions for this view
		_, err := s.Where("project_view_id = ?", 96).Delete(&TicketPosition{})
		require.NoError(t, err)

		// Set up: 4 tickets at the same position
		_, err = s.Insert(&TicketPosition{TicketID: 504, ProjectViewID: 96, Position: 0})
		require.NoError(t, err)
		_, err = s.Insert(&TicketPosition{TicketID: 501, ProjectViewID: 96, Position: 500})
		require.NoError(t, err)
		_, err = s.Insert(&TicketPosition{TicketID: 503, ProjectViewID: 96, Position: 500})
		require.NoError(t, err)
		_, err = s.Insert(&TicketPosition{TicketID: 502, ProjectViewID: 96, Position: 500})
		require.NoError(t, err)
		_, err = s.Insert(&TicketPosition{TicketID: 500, ProjectViewID: 96, Position: 500})
		require.NoError(t, err)
		_, err = s.Insert(&TicketPosition{TicketID: 505, ProjectViewID: 96, Position: 1000})
		require.NoError(t, err)

		conflicts := []*TicketPosition{
			{TicketID: 501, ProjectViewID: 96, Position: 500},
			{TicketID: 503, ProjectViewID: 96, Position: 500},
			{TicketID: 502, ProjectViewID: 96, Position: 500},
			{TicketID: 500, ProjectViewID: 96, Position: 500},
		}

		err = resolveTicketPositionConflicts(s, 96, conflicts)
		require.NoError(t, err)

		// Fetch all positions and verify they are unique and ordered by ticket ID
		var positions []*TicketPosition
		err = s.Where("project_view_id = ? AND ticket_id IN (500, 501, 502, 503)", 96).
			OrderBy("ticket_id ASC").
			Find(&positions)
		require.NoError(t, err)
		require.Len(t, positions, 4)

		// Positions should be strictly increasing (sorted by ticket_id)
		for i := 1; i < len(positions); i++ {
			assert.Greater(t, positions[i].Position, positions[i-1].Position,
				"Position for ticket %d should be greater than ticket %d",
				positions[i].TicketID, positions[i-1].TicketID)
		}

		// All should be between 0 and 1000
		for _, p := range positions {
			assert.Greater(t, p.Position, 0.0)
			assert.Less(t, p.Position, 1000.0)
		}
	})
}

func TestTicketPosition_Update(t *testing.T) {
	t.Run("ticket moved to a forbidden project after the permission check", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		u := &user.User{ID: 1}
		tp := &TicketPosition{
			TicketID:      1,
			ProjectViewID: 1,
			Position:      12345,
		}
		can, err := tp.CanUpdate(s, u)
		require.NoError(t, err)
		require.True(t, can)

		// Project 2 belongs to user 3 and is not shared with user 1.
		_, err = s.ID(1).Cols("project_id", "index").Update(&Ticket{
			ProjectID: 2,
			Index:     9999,
		})
		require.NoError(t, err)

		err = tp.Update(s, u)
		require.ErrorIs(t, err, ErrGenericForbidden{})
		require.NoError(t, s.Commit())

		db.AssertMissing(t, "ticket_positions", map[string]interface{}{
			"ticket_id": 1,
			"position":  12345,
		})
	})
}

func TestUpdateTicketPositionWithConflictResolution(t *testing.T) {
	t.Run("resolves conflict on update", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		// Clear existing positions for this view
		_, err := s.Where("project_view_id = ?", 95).Delete(&TicketPosition{})
		require.NoError(t, err)

		// Set up: two tickets with different positions
		_, err = s.Insert(&TicketPosition{TicketID: 600, ProjectViewID: 95, Position: 100})
		require.NoError(t, err)
		_, err = s.Insert(&TicketPosition{TicketID: 601, ProjectViewID: 95, Position: 200})
		require.NoError(t, err)

		// Update ticket 600 to have the same position as ticket 601
		tp := &TicketPosition{
			TicketID:      600,
			ProjectViewID: 95,
			Position:      200,
		}

		err = updateTicketPosition(s, nil, tp)
		require.NoError(t, err)

		// Verify both tickets now have unique positions
		var pos1, pos2 TicketPosition
		_, err = s.Where("ticket_id = ? AND project_view_id = ?", 600, 95).Get(&pos1)
		require.NoError(t, err)
		_, err = s.Where("ticket_id = ? AND project_view_id = ?", 601, 95).Get(&pos2)
		require.NoError(t, err)

		assert.NotEqual(t, pos1.Position, pos2.Position)
	})

	t.Run("falls back to full recalculation when neighbours are too close", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		_, err := s.Where("project_view_id = ?", 93).Delete(&TicketPosition{})
		require.NoError(t, err)

		// The gap between the neighbours of the target position only leaves
		// 0.01/3 for two conflicting tickets, less than MinPositionSpacing.
		conflictPosition := 100.005
		_, err = s.Insert(&TicketPosition{TicketID: 900, ProjectViewID: 93, Position: 100})
		require.NoError(t, err)
		_, err = s.Insert(&TicketPosition{TicketID: 901, ProjectViewID: 93, Position: conflictPosition})
		require.NoError(t, err)
		_, err = s.Insert(&TicketPosition{TicketID: 902, ProjectViewID: 93, Position: 100.01})
		require.NoError(t, err)

		tp := &TicketPosition{
			TicketID:      903,
			ProjectViewID: 93,
			Position:      conflictPosition,
		}

		err = updateTicketPosition(s, nil, tp)
		require.NoError(t, err)

		var positions []*TicketPosition
		err = s.Where("project_view_id = ?", 93).OrderBy("position ASC").Find(&positions)
		require.NoError(t, err)
		require.Len(t, positions, 4)

		for i := 1; i < len(positions); i++ {
			assert.Greater(t, positions[i].Position, positions[i-1].Position,
				"position of ticket %d should be greater than the one of ticket %d",
				positions[i].TicketID, positions[i-1].TicketID)
			assert.GreaterOrEqual(t, positions[i].Position-positions[i-1].Position, MinPositionSpacing)
		}

		updated := &TicketPosition{}
		_, err = s.Where("ticket_id = ? AND project_view_id = ?", 903, 93).Get(updated)
		require.NoError(t, err)
		assert.InDelta(t, updated.Position, tp.Position, 0, "the returned position should be refreshed")
		assert.Greater(t, tp.Position, 1000.0, "positions should have been spread over the full range")
	})
}

func TestRepairTicketPositions(t *testing.T) {
	t.Run("no duplicates to repair", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		// Clear all positions and set up clean data with no duplicates
		_, err := s.Where("project_view_id = ?", 94).Delete(&TicketPosition{})
		require.NoError(t, err)

		_, err = s.Insert(&TicketPosition{TicketID: 700, ProjectViewID: 94, Position: 100})
		require.NoError(t, err)
		_, err = s.Insert(&TicketPosition{TicketID: 701, ProjectViewID: 94, Position: 200})
		require.NoError(t, err)

		result, err := RepairTicketPositions(s, false)
		require.NoError(t, err)

		// View 94 should be scanned but not repaired (no duplicates)
		assert.GreaterOrEqual(t, result.ViewsScanned, 1)
		assert.Empty(t, result.Errors)
	})

	t.Run("repairs duplicates in view", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		// Clear and set up duplicates
		_, err := s.Where("project_view_id = ?", 93).Delete(&TicketPosition{})
		require.NoError(t, err)

		_, err = s.Insert(&TicketPosition{TicketID: 800, ProjectViewID: 93, Position: 100})
		require.NoError(t, err)
		_, err = s.Insert(&TicketPosition{TicketID: 801, ProjectViewID: 93, Position: 200})
		require.NoError(t, err)
		_, err = s.Insert(&TicketPosition{TicketID: 802, ProjectViewID: 93, Position: 200}) // Duplicate!
		require.NoError(t, err)
		_, err = s.Insert(&TicketPosition{TicketID: 803, ProjectViewID: 93, Position: 300})
		require.NoError(t, err)

		result, err := RepairTicketPositions(s, false)
		require.NoError(t, err)

		assert.GreaterOrEqual(t, result.ViewsRepaired, 1)
		assert.GreaterOrEqual(t, result.TicketsAffected, 2)
		assert.Empty(t, result.Errors)

		// Verify positions are now unique
		var pos1, pos2 TicketPosition
		_, err = s.Where("ticket_id = ? AND project_view_id = ?", 801, 93).Get(&pos1)
		require.NoError(t, err)
		_, err = s.Where("ticket_id = ? AND project_view_id = ?", 802, 93).Get(&pos2)
		require.NoError(t, err)

		assert.NotEqual(t, pos1.Position, pos2.Position)
	})

	t.Run("dry run reports without changes - view 92", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		// Clear and set up duplicates
		_, err := s.Where("project_view_id = ?", 92).Delete(&TicketPosition{})
		require.NoError(t, err)

		_, err = s.Insert(&TicketPosition{TicketID: 900, ProjectViewID: 92, Position: 500})
		require.NoError(t, err)
		_, err = s.Insert(&TicketPosition{TicketID: 901, ProjectViewID: 92, Position: 500}) // Duplicate!
		require.NoError(t, err)

		result, err := RepairTicketPositions(s, true) // dry run
		require.NoError(t, err)

		assert.GreaterOrEqual(t, result.ViewsRepaired, 1)
		assert.GreaterOrEqual(t, result.TicketsAffected, 2)

		// Verify positions are still duplicates (dry run shouldn't change them)
		var pos1, pos2 TicketPosition
		_, err = s.Where("ticket_id = ? AND project_view_id = ?", 900, 92).Get(&pos1)
		require.NoError(t, err)
		_, err = s.Where("ticket_id = ? AND project_view_id = ?", 901, 92).Get(&pos2)
		require.NoError(t, err)

		assert.InDelta(t, pos1.Position, pos2.Position, 0) // Still duplicates
	})

	t.Run("handles multiple views", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		// Set up duplicates in two different views
		_, err := s.Where("project_view_id IN (90, 91)").Delete(&TicketPosition{})
		require.NoError(t, err)

		// View 90: duplicates
		_, err = s.Insert(&TicketPosition{TicketID: 1000, ProjectViewID: 90, Position: 100})
		require.NoError(t, err)
		_, err = s.Insert(&TicketPosition{TicketID: 1001, ProjectViewID: 90, Position: 100})
		require.NoError(t, err)

		// View 91: duplicates
		_, err = s.Insert(&TicketPosition{TicketID: 1002, ProjectViewID: 91, Position: 200})
		require.NoError(t, err)
		_, err = s.Insert(&TicketPosition{TicketID: 1003, ProjectViewID: 91, Position: 200})
		require.NoError(t, err)

		result, err := RepairTicketPositions(s, false)
		require.NoError(t, err)

		assert.GreaterOrEqual(t, result.ViewsRepaired, 2)
		assert.GreaterOrEqual(t, result.TicketsAffected, 4)
		assert.Empty(t, result.Errors)
	})
}

func TestCreateTicketPositionConflictResolution(t *testing.T) {
	t.Run("resolves conflicts after position insert", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		// Insert two positions with the same value for the same view
		pos1 := &TicketPosition{TicketID: 600, ProjectViewID: 1, Position: 12345}
		pos2 := &TicketPosition{TicketID: 601, ProjectViewID: 1, Position: 12345}

		_, err := s.Insert(pos1)
		require.NoError(t, err)
		_, err = s.Insert(pos2)
		require.NoError(t, err)

		// Call the new function that should detect and resolve conflicts
		err = resolvePositionConflictsAfterInsert(s, []*TicketPosition{pos1, pos2})
		require.NoError(t, err)

		// Verify positions are now unique
		var updated1, updated2 TicketPosition
		_, err = s.Where("ticket_id = ? AND project_view_id = ?", 600, 1).Get(&updated1)
		require.NoError(t, err)
		_, err = s.Where("ticket_id = ? AND project_view_id = ?", 601, 1).Get(&updated2)
		require.NoError(t, err)

		assert.NotEqual(t, updated1.Position, updated2.Position)
	})

	t.Run("no-op when no conflicts", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		pos1 := &TicketPosition{TicketID: 700, ProjectViewID: 1, Position: 11111}
		pos2 := &TicketPosition{TicketID: 701, ProjectViewID: 1, Position: 22222}

		_, err := s.Insert(pos1)
		require.NoError(t, err)
		_, err = s.Insert(pos2)
		require.NoError(t, err)

		err = resolvePositionConflictsAfterInsert(s, []*TicketPosition{pos1, pos2})
		require.NoError(t, err)

		// Positions should remain unchanged
		var updated1, updated2 TicketPosition
		_, err = s.Where("ticket_id = ? AND project_view_id = ?", 700, 1).Get(&updated1)
		require.NoError(t, err)
		_, err = s.Where("ticket_id = ? AND project_view_id = ?", 701, 1).Get(&updated2)
		require.NoError(t, err)

		assert.InDelta(t, 11111.0, updated1.Position, 0)
		assert.InDelta(t, 22222.0, updated2.Position, 0)
	})
}

func TestSetTicketInBucketInViewsResolvesConflicts(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	s := db.NewSession()
	defer s.Close()

	// Pre-insert a position that will conflict with the one calculateNewPositionForTicket produces.
	views, err := getViewsForProject(s, 1)
	require.NoError(t, err)
	require.NotEmpty(t, views)

	// Pick the first view
	view := views[0]

	// Get the current lowest position to predict the new ticket's position
	lowestPosition := &TicketPosition{}
	exists, err := s.Where("project_view_id = ?", view.ID).
		OrderBy("position asc").
		Get(lowestPosition)
	require.NoError(t, err)

	require.True(t, exists)
	require.GreaterOrEqual(t, lowestPosition.Position, MinPositionSpacing)

	predictedPosition := lowestPosition.Position / 2

	// Insert a conflicting position at the predicted value
	_, err = s.Insert(&TicketPosition{
		TicketID:      999,
		ProjectViewID: view.ID,
		Position:      predictedPosition,
	})
	require.NoError(t, err)

	// Now create positions as ticket creation would
	newPos := &TicketPosition{
		TicketID:      998,
		ProjectViewID: view.ID,
		Position:      predictedPosition,
	}
	_, err = s.Insert(newPos)
	require.NoError(t, err)

	// Resolve conflicts
	err = resolvePositionConflictsAfterInsert(s, []*TicketPosition{newPos})
	require.NoError(t, err)

	// Verify they have different positions
	var p1, p2 TicketPosition
	_, err = s.Where("ticket_id = ? AND project_view_id = ?", 999, view.ID).Get(&p1)
	require.NoError(t, err)
	_, err = s.Where("ticket_id = ? AND project_view_id = ?", 998, view.ID).Get(&p2)
	require.NoError(t, err)

	assert.NotEqual(t, p1.Position, p2.Position,
		"Positions should be unique after conflict resolution")
}

func TestResolvePositionConflictsAfterInsertFallsBackToRecalculation(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	s := db.NewSession()
	defer s.Close()

	viewID := int64(1)

	// Clear existing positions for this view
	_, err := s.Where("project_view_id = ?", viewID).Delete(&TicketPosition{})
	require.NoError(t, err)

	// Set up extremely tight spacing that forces ErrNeedsFullRecalculation:
	// Two existing positions with a gap smaller than MinPositionSpacing * (conflicts+1)
	basePos := 100.0
	tinyGap := MinPositionSpacing * 0.1 // Much smaller than needed
	_, err = s.Insert(&TicketPosition{TicketID: 800, ProjectViewID: viewID, Position: basePos})
	require.NoError(t, err)
	_, err = s.Insert(&TicketPosition{TicketID: 801, ProjectViewID: viewID, Position: basePos + tinyGap})
	require.NoError(t, err)
	_, err = s.Insert(&TicketPosition{TicketID: 802, ProjectViewID: viewID, Position: basePos + tinyGap})
	require.NoError(t, err)
	_, err = s.Insert(&TicketPosition{TicketID: 803, ProjectViewID: viewID, Position: basePos + 2*tinyGap})
	require.NoError(t, err)

	// The conflicting positions that would trigger ErrNeedsFullRecalculation
	conflictPositions := []*TicketPosition{
		{TicketID: 801, ProjectViewID: viewID, Position: basePos + tinyGap},
		{TicketID: 802, ProjectViewID: viewID, Position: basePos + tinyGap},
	}

	// This should NOT return an error -- it should fall back to full recalculation
	err = resolvePositionConflictsAfterInsert(s, conflictPositions)
	require.NoError(t, err)

	// Verify all positions are now unique
	var positions []*TicketPosition
	err = s.Where("project_view_id = ?", viewID).OrderBy("position ASC").Find(&positions)
	require.NoError(t, err)

	seen := make(map[float64]bool)
	for _, p := range positions {
		assert.False(t, seen[p.Position], "duplicate position found: %f for ticket %d", p.Position, p.TicketID)
		seen[p.Position] = true
	}
}

func TestUpsertTicketPosition(t *testing.T) {
	t.Run("inserts a new row", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		err := upsertTicketPosition(s, &TicketPosition{TicketID: 100, ProjectViewID: 1, Position: 42})
		require.NoError(t, err)
		require.NoError(t, s.Commit())

		db.AssertExists(t, "ticket_positions", map[string]interface{}{
			"ticket_id":       100,
			"project_view_id": 1,
			"position":        42,
		}, false)
	})

	t.Run("updates an existing row instead of failing on the unique index", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		_, err := s.Insert(&TicketPosition{TicketID: 100, ProjectViewID: 1, Position: 42})
		require.NoError(t, err)

		err = upsertTicketPosition(s, &TicketPosition{TicketID: 100, ProjectViewID: 1, Position: 555})
		require.NoError(t, err)
		require.NoError(t, s.Commit())

		db.AssertExists(t, "ticket_positions", map[string]interface{}{
			"ticket_id":       100,
			"project_view_id": 1,
			"position":        555,
		}, false)
		db.AssertCount(t, "ticket_positions", builder.Eq{"ticket_id": 100, "project_view_id": 1}, 1)
	})
}

func TestBulkInsertTicketPositions(t *testing.T) {
	t.Run("skips rows which already exist", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		_, err := s.Insert(&TicketPosition{TicketID: 100, ProjectViewID: 1, Position: 50})
		require.NoError(t, err)

		err = bulkInsertTicketPositions(s, []*TicketPosition{
			{TicketID: 100, ProjectViewID: 1, Position: 60},
			{TicketID: 101, ProjectViewID: 1, Position: 70},
		}, false)
		require.NoError(t, err)
		require.NoError(t, s.Commit())

		// The existing row must not be overwritten.
		db.AssertExists(t, "ticket_positions", map[string]interface{}{
			"ticket_id":       100,
			"project_view_id": 1,
			"position":        50,
		}, false)
		db.AssertExists(t, "ticket_positions", map[string]interface{}{
			"ticket_id":       101,
			"project_view_id": 1,
			"position":        70,
		}, false)
	})

	t.Run("overwrites rows which already exist", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		_, err := s.Insert(&TicketPosition{TicketID: 100, ProjectViewID: 1, Position: 50})
		require.NoError(t, err)

		err = bulkInsertTicketPositions(s, []*TicketPosition{
			{TicketID: 100, ProjectViewID: 1, Position: 60},
			{TicketID: 101, ProjectViewID: 1, Position: 70},
		}, true)
		require.NoError(t, err)
		require.NoError(t, s.Commit())

		db.AssertExists(t, "ticket_positions", map[string]interface{}{
			"ticket_id":       100,
			"project_view_id": 1,
			"position":        60,
		}, false)
		db.AssertCount(t, "ticket_positions", builder.Eq{"ticket_id": 100, "project_view_id": 1}, 1)
		db.AssertExists(t, "ticket_positions", map[string]interface{}{
			"ticket_id":       101,
			"project_view_id": 1,
			"position":        70,
		}, false)
	})

	t.Run("inserts more rows than a single batch", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		positions := make([]*TicketPosition, 0, 150)
		for i := 0; i < 150; i++ {
			positions = append(positions, &TicketPosition{
				TicketID:      int64(10000 + i),
				ProjectViewID: 1,
				Position:      float64(i + 1),
			})
		}

		err := bulkInsertTicketPositions(s, positions, false)
		require.NoError(t, err)
		require.NoError(t, s.Commit())

		db.AssertCount(t, "ticket_positions", builder.And(
			builder.Eq{"project_view_id": 1},
			builder.Gte{"ticket_id": 10000},
		), 150)
	})
}

func TestViewLockOrder(t *testing.T) {
	ids := viewLockOrder([]*ProjectView{{ID: 4}, {ID: 1}, {ID: 4}, {ID: 2}})
	assert.Equal(t, []int64{1, 2, 4}, ids)
}

func TestAddPositionsToTickets(t *testing.T) {
	t.Run("only includes positions of views in the ticket's project", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		// View 5 belongs to project 2, ticket 1 to project 1.
		_, err := s.Insert(&TicketPosition{TicketID: 1, ProjectViewID: 5, Position: 10})
		require.NoError(t, err)

		ticket := &Ticket{ID: 1}
		require.NoError(t, AddPositionsToTickets(s, []*Ticket{ticket}))

		viewIDs := make([]int64, 0, len(ticket.Positions))
		for _, p := range ticket.Positions {
			viewIDs = append(viewIDs, p.ProjectViewID)
		}
		assert.Contains(t, viewIDs, int64(1))
		assert.NotContains(t, viewIDs, int64(5))
	})
}

// Project 32 (ticket 21, views list 125 / kanban 128) is the parent of 15 (ticket 24, list view 57).
func TestTicketPosition_CanUpdate_Subprojects(t *testing.T) {
	canUpdate := func(t *testing.T, u *user.User, ticketID, viewID int64) bool {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		can, err := (&TicketPosition{TicketID: ticketID, ProjectViewID: viewID, Position: 10}).CanUpdate(s, u)
		require.NoError(t, err)
		return can
	}

	t.Run("subproject ticket in the parent's list view", func(t *testing.T) {
		assert.True(t, canUpdate(t, &user.User{ID: 6}, 24, 125))
	})
	t.Run("without update permission on the ticket", func(t *testing.T) {
		assert.False(t, canUpdate(t, &user.User{ID: 1}, 24, 125))
	})
	t.Run("parent ticket in the child's view", func(t *testing.T) {
		assert.False(t, canUpdate(t, &user.User{ID: 6}, 21, 57))
	})
	t.Run("subproject ticket in the parent's kanban view", func(t *testing.T) {
		assert.False(t, canUpdate(t, &user.User{ID: 6}, 24, 128))
	})
}

func TestTicketPosition_Update_SubprojectTicketInParentView(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	s := db.NewSession()
	defer s.Close()

	_, err := s.Insert(&TicketPosition{TicketID: 24, ProjectViewID: 57, Position: 777})
	require.NoError(t, err)

	tp := &TicketPosition{TicketID: 24, ProjectViewID: 125, Position: 250}
	require.NoError(t, tp.Update(s, &user.User{ID: 6}))
	require.NoError(t, s.Commit())

	db.AssertExists(t, "ticket_positions", map[string]interface{}{"ticket_id": 24, "project_view_id": 125, "position": 250}, false)
	db.AssertExists(t, "ticket_positions", map[string]interface{}{"ticket_id": 24, "project_view_id": 57, "position": 777}, false)
}

func TestRecalculateTicketPositions_KeepsSubprojectTickets(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	s := db.NewSession()
	defer s.Close()

	_, err := s.Insert([]*TicketPosition{
		{TicketID: 21, ProjectViewID: 125, Position: 300},
		{TicketID: 24, ProjectViewID: 125, Position: 100},
		{TicketID: 24, ProjectViewID: 57, Position: 777},
		// Ticket 1 is neither in project 32 nor below it.
		{TicketID: 1, ProjectViewID: 125, Position: 200},
	})
	require.NoError(t, err)

	view, err := GetProjectViewByID(s, 125)
	require.NoError(t, err)
	require.NoError(t, RecalculateTicketPositions(s, view, &LinkSharing{ID: 100, ProjectID: 32, Permission: PermissionWrite}))
	require.NoError(t, s.Commit())

	readSession := db.NewSession()
	defer readSession.Close()
	positions := []*TicketPosition{}
	require.NoError(t, readSession.Where("project_view_id = ?", 125).OrderBy("position asc").Find(&positions))
	ticketIDs := make([]int64, 0, len(positions))
	for _, p := range positions {
		ticketIDs = append(ticketIDs, p.TicketID)
	}
	assert.Equal(t, []int64{24, 21}, ticketIDs, "the subproject ticket keeps its row and its place before ticket 21")

	db.AssertExists(t, "ticket_positions", map[string]interface{}{"ticket_id": 24, "project_view_id": 57, "position": 777}, false)
}

func TestTicketPosition_CanUpdate_SubprojectTicketWithoutParentAccess(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	s := db.NewSession()
	defer s.Close()

	// User 3 gets write on child project 15 but has no access to its parent 32.
	_, err := s.Insert(&ProjectUser{UserID: 3, ProjectID: 15, Permission: PermissionWrite})
	require.NoError(t, err)
	u := &user.User{ID: 3}

	canUpdateTicket, err := (&Ticket{ID: 24}).CanUpdate(s, u)
	require.NoError(t, err)
	assert.True(t, canUpdateTicket)

	canUpdatePosition, err := (&TicketPosition{TicketID: 24, ProjectViewID: 125, Position: 10}).CanUpdate(s, u)
	require.NoError(t, err)
	assert.False(t, canUpdatePosition)
}

func TestCalculateNewPositionsForTicketsAppendsAtBottom(t *testing.T) {
	for kind, name := range map[ProjectViewKind]string{
		ProjectViewKindKanban: "kanban",
		ProjectViewKindList:   "list",
		ProjectViewKindTable:  "table",
	} {
		t.Run(name, func(t *testing.T) {
			appendsAtBottomForKind(t, kind)
		})
	}
}

func appendsAtBottomForKind(t *testing.T, kind ProjectViewKind) {
	db.LoadAndAssertFixtures(t)
	s := db.NewSession()
	defer s.Close()

	views, err := getViewsForProject(s, 1)
	require.NoError(t, err)
	var view *ProjectView
	for _, candidate := range views {
		if candidate.ViewKind == kind {
			view = candidate
			break
		}
	}
	require.NotNil(t, view, "project 1 fixtures must have a kanban/list/table view")

	highestPosition := &TicketPosition{}
	exists, err := s.Where("project_view_id = ?", view.ID).
		OrderBy("position desc").
		Get(highestPosition)
	require.NoError(t, err)
	if !exists {
		// The fixture kanban view has no positions yet; seed one so there is a
		// bottom to append below.
		seed := &TicketPosition{TicketID: 8999, ProjectViewID: view.ID, Position: 1 << 17}
		_, err = s.Insert(seed)
		require.NoError(t, err)
		highestPosition = seed
	}

	// Two new tickets without an explicit position: they must land below every
	// existing ticket, in payload order, so the oldest ticket stays first.
	tickets := []*Ticket{
		{ID: 9001, Index: 9001, ProjectID: 1},
		{ID: 9002, Index: 9002, ProjectID: 1},
	}
	positions, err := calculateNewPositionsForTickets(s, &user.User{ID: 1}, tickets, view, false)
	require.NoError(t, err)
	require.Len(t, positions, 2)

	previous := highestPosition.Position
	for i, p := range positions {
		assert.Greater(t, p.Position, previous, "ticket %d must land below all existing tickets", i)
		previous = p.Position
	}
}

func TestCalculateNewPositionsForTicketsPlacesRestoredTicketOnTop(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	s := db.NewSession()
	defer s.Close()

	views, err := getViewsForProject(s, 1)
	require.NoError(t, err)
	var view *ProjectView
	for _, candidate := range views {
		if candidate.ViewKind == ProjectViewKindList {
			view = candidate
			break
		}
	}
	require.NotNil(t, view, "project 1 fixtures must have a list view")

	lowest := &TicketPosition{}
	exists, err := s.Where("project_view_id = ?", view.ID).
		OrderBy("position asc").
		Get(lowest)
	require.NoError(t, err)
	require.True(t, exists, "view 1 fixtures must have positions")

	// A restored ticket must show up on the first fetched page, so it lands above
	// every existing ticket.
	positions, err := calculateNewPositionsForTickets(s, &user.User{ID: 1}, []*Ticket{{ID: 9003, Index: 9003, ProjectID: 1}}, view, true)
	require.NoError(t, err)
	require.Len(t, positions, 1)
	assert.Less(t, positions[0].Position, lowest.Position)
}
