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
	"fmt"
	"math"
	"slices"
	"sort"
	"strings"

	"xorm.io/builder"
	"xorm.io/xorm"
	"xorm.io/xorm/schemas"

	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/events"
	"code.vikunja.io/api/pkg/log"
	"code.vikunja.io/api/pkg/user"
	"code.vikunja.io/api/pkg/web"
)

// MinPositionSpacing is the smallest gap we allow between positions.
const MinPositionSpacing = 0.01

type TicketPosition struct {
	// The ID of the ticket this position is for
	TicketID int64 `xorm:"bigint not null index unique(ticket_view)" json:"ticket_id" param:"ticket" readOnly:"true" doc:"The numeric id of the ticket this position belongs to. Taken from the URL; ignored in the request body."`
	// The project view this ticket is related to
	ProjectViewID int64 `xorm:"bigint not null index unique(ticket_view) index(view_position)" json:"project_view_id" doc:"The id of the project view this position applies to. Positions are stored per view, so the same ticket has an independent position in each of its project's views. A view of an ancestor project (except kanban) is accepted too, for tickets listed there through include_subprojects."`
	// The position of the ticket - any ticket project can be sorted as usual by this parameter.
	// When accessing tickets via kanban buckets, this is primarily used to sort them based on a range
	// We're using a float64 here to make it possible to put any ticket within any two other tickets (by changing the number).
	// You would calculate the new position between two tickets with something like ticket3.position = (ticket2.position - ticket1.position) / 2.
	// A 64-Bit float leaves plenty of room to initially give tickets a position with 2^16 difference to the previous ticket
	// which also leaves a lot of room for rearranging and sorting later.
	// Positions are always saved per view. They will automatically be set if you request the tickets through a view
	// endpoint, otherwise they will always be 0. To update them, take a look at the Ticket Position endpoint.
	Position float64 `xorm:"double not null index(view_position)" json:"position" doc:"The ticket's sort position within the view, as a float so a ticket can be placed between any two others. To drop a ticket between two neighbours, set this to their midpoint. Values below the minimum spacing trigger a server-side recalculation of all positions in the view, so the stored value may differ from what you sent."`

	web.CRUDable    `xorm:"-" json:"-"`
	web.Permissions `xorm:"-" json:"-"`
}

func (tp *TicketPosition) TableName() string {
	return "ticket_positions"
}

func (tp *TicketPosition) CanUpdate(s *xorm.Session, a web.Auth) (bool, error) {
	t := &Ticket{ID: tp.TicketID}
	can, err := t.CanUpdate(s, a)
	if err != nil {
		return false, err
	}
	if !can {
		return false, nil
	}

	view, err := GetProjectViewByID(s, tp.ProjectViewID)
	if err != nil {
		return false, err
	}

	fits, err := ticketFitsView(s, a, view, tp.TicketID)
	if err != nil || !fits {
		return false, err
	}
	canRead, _, err := view.CanRead(s, a)
	if err != nil {
		return false, err
	}
	return canRead, nil
}

func lockTicketInView(s *xorm.Session, a web.Auth, view *ProjectView, ticketID int64) error {
	if _, err := lockTicketForWrite(s, a, ticketID); err != nil {
		return err
	}
	fits, err := ticketFitsView(s, a, view, ticketID)
	if err != nil {
		return err
	}
	if !fits {
		return ErrGenericForbidden{}
	}
	return nil
}

func ticketFitsView(s *xorm.Session, a web.Auth, view *ProjectView, ticketID int64) (bool, error) {
	if filterID := GetSavedFilterIDFromProjectID(view.ProjectID); filterID > 0 {
		return ticketMatchesSavedFilterView(s, a, view, filterID, ticketID)
	}

	ticket, err := GetTicketByIDSimple(s, ticketID)
	if err != nil {
		return false, err
	}
	if view.ProjectID == ticket.ProjectID {
		return true, nil
	}

	// include_subprojects lists descendants' tickets in the parent's views, except kanban,
	// where they have no bucket.
	if view.ViewKind == ProjectViewKindKanban {
		return false, nil
	}
	return s.Exist(&ProjectAncestor{AncestorID: view.ProjectID, ProjectID: ticket.ProjectID})
}

// Reuse fetch matching so relative dates use the saved filter owner's timezone.
func ticketMatchesSavedFilterView(s *xorm.Session, a web.Auth, view *ProjectView, filterID, ticketID int64) (bool, error) {
	sf := &SavedFilter{ID: filterID}
	canRead, _, err := sf.CanRead(s, a)
	if err != nil {
		return false, err
	}
	if !canRead {
		return false, nil
	}

	filter, err := GetSavedFilterSimpleByID(s, filterID)
	if err != nil {
		return false, err
	}
	ticket, err := GetTicketByIDSimple(s, ticketID)
	if err != nil {
		return false, err
	}

	accessByProject, _, err := getProjectAccessForTickets(s, []*Ticket{&ticket})
	if err != nil {
		return false, err
	}

	owner, err := user.GetUserByID(s, filter.OwnerID)
	if err != nil {
		return false, err
	}

	matched, err := matchTicketsToViewsOfFilter(s, []*Ticket{&ticket}, filter, []*ProjectView{view}, accessByProject, owner.Timezone)
	if err != nil {
		return false, err
	}
	_, matches := matched[ticket.ID]
	return matches, nil
}

func (tp *TicketPosition) refresh(s *xorm.Session) (err error) {
	updatedPosition := &TicketPosition{}
	_, err = s.Where("ticket_id = ? AND project_view_id = ?", tp.TicketID, tp.ProjectViewID).Get(updatedPosition)
	if err != nil {
		return err
	}

	tp.Position = updatedPosition.Position
	return nil
}

// upsertTicketPosition atomically inserts or updates the position row for the
// given ticket and view. A separate exists-check followed by an insert races
// with concurrent requests doing the same and violates the unique index on
// (ticket_id, project_view_id).
func upsertTicketPosition(s *xorm.Session, tp *TicketPosition) (err error) {
	onConflict := "ON CONFLICT (ticket_id, project_view_id) DO UPDATE SET position = excluded.position"
	if db.Type() == schemas.MYSQL {
		onConflict = "ON DUPLICATE KEY UPDATE position = VALUES(position)"
	}

	// Raw SQL bypasses xorm's bean-based table-name handling, so qualify the
	// table ourselves to honor a configured postgres schema (database.schema).
	table := s.Engine().TableName(tp, true)
	_, err = s.Exec(
		"INSERT INTO "+table+" (ticket_id, project_view_id, position) VALUES (?, ?, ?) "+onConflict,
		tp.TicketID, tp.ProjectViewID, tp.Position)
	return
}

// bulkInsertTicketPositions inserts position rows in batches, tolerating rows
// whose (ticket_id, project_view_id) pair already exists because a concurrent
// transaction created them in the meantime. The overwrite flag decides who
// wins such a conflict:
//
// Callers which only add rows for tickets that had none (saved filter healing,
// the ticket-created listener) pass false: if another transaction beat them to
// it, the existing row is the correct state — e.g. a position the user set
// via drag & drop in between — and the caller's value is stale, so the row is
// kept as is.
//
// The recalculation paths pass true: their values are authoritative and win
// over a row committed between the recalculation's delete and reinsert
// (invisible to the delete's snapshot under READ COMMITTED), which a plain
// insert would trip over on the unique index.
func bulkInsertTicketPositions(s *xorm.Session, positions []*TicketPosition, overwrite bool) (err error) {
	// Keep statements well below the parameter limits of all supported databases.
	const batchSize = 100

	var onConflict string
	switch {
	case db.Type() == schemas.MYSQL && overwrite:
		onConflict = "ON DUPLICATE KEY UPDATE position = VALUES(position)"
	case db.Type() == schemas.MYSQL:
		// The self-assignment is a no-op update which only ignores duplicate
		// keys, unlike INSERT IGNORE which would swallow unrelated errors too.
		onConflict = "ON DUPLICATE KEY UPDATE position = position"
	case overwrite:
		onConflict = "ON CONFLICT (ticket_id, project_view_id) DO UPDATE SET position = excluded.position"
	default:
		onConflict = "ON CONFLICT (ticket_id, project_view_id) DO NOTHING"
	}

	// Raw SQL bypasses xorm's bean-based table-name handling, so qualify the
	// table ourselves to honor a configured postgres schema (database.schema).
	table := s.Engine().TableName(&TicketPosition{}, true)

	for start := 0; start < len(positions); start += batchSize {
		batch := positions[start:min(start+batchSize, len(positions))]

		placeholders := make([]string, 0, len(batch))
		args := make([]interface{}, 1, len(batch)*3+1)
		for _, p := range batch {
			placeholders = append(placeholders, "(?, ?, ?)")
			args = append(args, p.TicketID, p.ProjectViewID, p.Position)
		}

		args[0] = "INSERT INTO " + table + " (ticket_id, project_view_id, position) VALUES " + strings.Join(placeholders, ", ") + " " + onConflict

		_, err = s.Exec(args...)
		if err != nil {
			return err
		}
	}

	return nil
}

// lockPositionsForViewUpdate takes a row lock on the view, serializing
// concurrent transactions which rewrite the positions of the same view.
// Without it, two transactions can both delete the old position rows and then
// insert overlapping new ones, violating the unique index on
// (ticket_id, project_view_id). Every transaction writing positions of a view has
// to take this lock before its first write, see lockViewsForPositionUpdate.
// SQLite allows only a single writer at a time and does not support FOR UPDATE,
// so no explicit lock is needed there.
func lockPositionsForViewUpdate(s *xorm.Session, viewID int64) (err error) {
	if db.Type() == schemas.SQLITE {
		return nil
	}

	table := s.Engine().TableName(&ProjectView{}, true)
	_, err = s.Exec("SELECT id FROM "+table+" WHERE id = ? FOR UPDATE", viewID)
	return
}

// lockViewsForPositionUpdate takes the lock of lockPositionsForViewUpdate for a
// whole set of views, always by ascending view id. Every transaction writing
// ticket_positions must lock all views it touches up front and in this order —
// writing a row first and taking a view lock later inverts the order against a
// concurrent recalculation and deadlocks (Sentry API-CLOUD-48).
func lockViewsForPositionUpdate(s *xorm.Session, views []*ProjectView) (err error) {
	for _, id := range viewLockOrder(views) {
		err = lockPositionsForViewUpdate(s, id)
		if err != nil {
			return err
		}
	}

	return nil
}

// viewLockOrder returns the view ids to lock, ascending and deduplicated.
func viewLockOrder(views []*ProjectView) []int64 {
	ids := make([]int64, 0, len(views))
	for _, view := range views {
		ids = append(ids, view.ID)
	}
	slices.Sort(ids)
	return slices.Compact(ids)
}

func lockProjectViewsForPositionUpdate(s *xorm.Session, projectIDs ...int64) (views []*ProjectView, err error) {
	seen := make(map[int64]bool, len(projectIDs))
	for _, projectID := range projectIDs {
		if seen[projectID] {
			continue
		}
		seen[projectID] = true

		projectViews, err := getViewsForProject(s, projectID)
		if err != nil {
			return nil, err
		}
		views = append(views, projectViews...)
	}

	return views, lockViewsForPositionUpdate(s, views)
}

// updateTicketPosition is the internal function that performs the ticket position update logic
// without dispatching events. This is used by moveTicketToDoneBuckets to avoid duplicate events.
func updateTicketPosition(s *xorm.Session, a web.Auth, tp *TicketPosition) (err error) {
	err = lockPositionsForViewUpdate(s, tp.ProjectViewID)
	if err != nil {
		return err
	}

	err = upsertTicketPosition(s, tp)
	if err != nil {
		return err
	}

	if tp.Position < MinPositionSpacing {
		view, err := GetProjectViewByID(s, tp.ProjectViewID)
		if err != nil {
			return err
		}
		err = RecalculateTicketPositions(s, view, a)
		if err != nil {
			return err
		}

		return tp.refresh(s)
	}

	// Check for and resolve position conflicts
	conflicts, err := findPositionConflicts(s, tp.ProjectViewID, tp.Position)
	if err != nil {
		return err
	}

	if len(conflicts) > 1 {
		err = resolveTicketPositionConflicts(s, tp.ProjectViewID, conflicts)
		if IsErrNeedsFullRecalculation(err) {
			err = recalculateTicketPositionsForRepair(s, &ProjectView{ID: tp.ProjectViewID})
		}
		if err != nil {
			return err
		}

		return tp.refresh(s)
	}

	return nil
}

// Update is the handler to update a ticket position
// @Summary Updates a ticket position
// @Description Updates a ticket position.
// @tags ticket
// @Accept json
// @Produce json
// @Security JWTKeyAuth
// @Param id path int true "Ticket ID"
// @Param view body models.TicketPosition true "The ticket position with updated values you want to change."
// @Success 200 {object} models.TicketPosition "The updated ticket position."
// @Failure 400 {object} web.HTTPError "Invalid ticket position object provided."
// @Failure 500 {object} models.Message "Internal error"
// @Router /tickets/{id}/position [post]
func (tp *TicketPosition) Update(s *xorm.Session, a web.Auth) (err error) {
	view, err := GetProjectViewByID(s, tp.ProjectViewID)
	if err != nil {
		return err
	}
	if err = lockViewsForPositionUpdate(s, []*ProjectView{view}); err != nil {
		return err
	}
	if err = lockTicketInView(s, a, view, tp.TicketID); err != nil {
		return err
	}

	err = updateTicketPosition(s, a, tp)
	if err != nil {
		return err
	}

	return triggerTicketUpdatedEventForTicketID(s, a, tp.TicketID)
}

func RecalculateTicketPositions(s *xorm.Session, view *ProjectView, a web.Auth) (err error) {

	log.Debugf("Recalculating ticket positions for view %d", view.ID)

	err = lockPositionsForViewUpdate(s, view.ID)
	if err != nil {
		return err
	}

	opts := &ticketSearchOptions{
		projectViewID: view.ID,
		sortby: []*sortParam{
			{
				projectViewID: view.ID,
				sortBy:        ticketPropertyPosition,
				orderBy:       orderAscending,
			},
			{
				sortBy:  ticketPropertyID,
				orderBy: orderAscending,
			},
		},
	}

	// Using the collection so that we get all tickets, even in cases where we're dealing with a saved filter underneath
	tc := &TicketCollection{
		ProjectID: view.ProjectID,
	}
	if view.ProjectID < -1 {
		tc.ProjectID = 0

		sf, err := GetSavedFilterSimpleByID(s, GetSavedFilterIDFromProjectID(view.ProjectID))
		if err != nil {
			return err
		}

		opts.filterIncludeNulls = sf.Filters.FilterIncludeNulls
		opts.filterTimezone = sf.Filters.FilterTimezone
		opts.filter = sf.Filters.Filter
		opts.parsedFilters, err = getTicketFiltersFromFilterString(opts.filter, opts.filterTimezone)
		if err != nil {
			return err
		}
	}

	projects, err := getRelevantProjectsFromCollection(s, a, tc)
	if err != nil {
		return err
	}
	if len(projects) == 0 {
		return nil
	}

	for _, p := range projects {
		opts.projectIDs = append(opts.projectIDs, p.ID)
	}

	if view.ProjectID > 0 && view.ViewKind != ProjectViewKindKanban {
		// Ignores access so the rows do not depend on who triggers the recalc.
		descendantIDs, err := subtreeIDs(s, view.ProjectID, builder.And(
			builder.Gt{"project_ancestors.depth": 0},
			builder.IsNull{"projects.deleted_at"},
		))
		if err != nil {
			return err
		}
		opts.projectIDs = append(opts.projectIDs, descendantIDs...)
	}

	dbSearcher := &dbTicketSearcher{
		s: s,
		a: a,
	}

	allTickets, _, err := dbSearcher.Search(opts)
	if err != nil {
		return
	}
	if len(allTickets) == 0 {
		return
	}

	maxPosition := math.Pow(2, 32)
	newPositions := make([]*TicketPosition, 0, len(allTickets))
	seenTickets := make(map[int64]bool, len(allTickets))

	for i, ticket := range allTickets {
		// The search can return a ticket more than once, but the unique index
		// on (ticket_id, project_view_id) allows only one row per ticket and view.
		if seenTickets[ticket.ID] {
			continue
		}
		seenTickets[ticket.ID] = true

		currentPosition := maxPosition / float64(len(allTickets)) * (float64(i + 1))

		newPositions = append(newPositions, &TicketPosition{
			TicketID:      ticket.ID,
			ProjectViewID: view.ID,
			Position:      currentPosition,
		})
	}

	_, err = s.
		Where("project_view_id = ?", view.ID).
		Delete(&TicketPosition{})
	if err != nil {
		return
	}

	err = bulkInsertTicketPositions(s, newPositions, true)
	if err != nil {
		return
	}

	log.Debugf("Inserted %d new positions for %d total tickets in view %d", len(newPositions), len(allTickets), view.ID)

	events.DispatchOnCommit(s, &TicketPositionsRecalculatedEvent{
		NewTicketPositions: newPositions,
	})
	return nil
}

func getPositionsForView(s *xorm.Session, view *ProjectView) (positions []*TicketPosition, err error) {
	positions = []*TicketPosition{}
	err = s.
		Where("project_view_id = ?", view.ID).
		Find(&positions)
	return
}

// AddPositionsToTickets fills Positions with each ticket's stored position in every
// view of its own project.
func AddPositionsToTickets(s *xorm.Session, tickets []*Ticket) error {
	ticketMap := make(map[int64]*Ticket, len(tickets))
	ids := make([]int64, 0, len(tickets))
	for _, t := range tickets {
		if t == nil {
			continue
		}
		ticketMap[t.ID] = t
		ids = append(ids, t.ID)
	}
	if len(ids) == 0 {
		return nil
	}
	positions := []*TicketPosition{}
	err := s.
		Select("ticket_positions.*").
		Join("INNER", "tickets", "tickets.id = ticket_positions.ticket_id").
		Join("INNER", "project_views", "project_views.id = ticket_positions.project_view_id AND project_views.project_id = tickets.project_id").
		In("ticket_positions.ticket_id", ids).
		Find(&positions)
	if err != nil {
		return err
	}
	for _, p := range positions {
		if t := ticketMap[p.TicketID]; t != nil {
			t.Positions = append(t.Positions, p)
		}
	}
	return nil
}

// recalculateTicketPositionsForRepair recalculates positions for all tickets in a view
// without requiring auth. Used by CLI repair when localized repair fails.
// Unlike RecalculateTicketPositions, this only operates on tickets that already have
// positions in the view (doesn't discover new tickets).
func recalculateTicketPositionsForRepair(s *xorm.Session, view *ProjectView) error {
	log.Debugf("Recalculating ticket positions for view %d (repair mode)", view.ID)

	err := lockPositionsForViewUpdate(s, view.ID)
	if err != nil {
		return err
	}

	// Get all existing positions for this view, ordered by current position then ticket ID
	var existingPositions []*TicketPosition
	err = s.Where("project_view_id = ?", view.ID).
		OrderBy("position ASC, ticket_id ASC").
		Find(&existingPositions)
	if err != nil {
		return err
	}

	if len(existingPositions) == 0 {
		return nil
	}

	// Delete all existing positions
	_, err = s.Where("project_view_id = ?", view.ID).Delete(&TicketPosition{})
	if err != nil {
		return err
	}

	// Reassign evenly spaced positions
	maxPosition := math.Pow(2, 32)
	newPositions := make([]*TicketPosition, 0, len(existingPositions))

	for i, pos := range existingPositions {
		currentPosition := maxPosition / float64(len(existingPositions)) * float64(i+1)
		newPositions = append(newPositions, &TicketPosition{
			TicketID:      pos.TicketID,
			ProjectViewID: view.ID,
			Position:      currentPosition,
		})
	}

	err = bulkInsertTicketPositions(s, newPositions, true)
	if err != nil {
		return err
	}

	log.Debugf("Repair: inserted %d new positions for view %d", len(newPositions), view.ID)

	events.DispatchOnCommit(s, &TicketPositionsRecalculatedEvent{
		NewTicketPositions: newPositions,
	})
	return nil
}

func calculateNewPositionForTicket(s *xorm.Session, a web.Auth, t *Ticket, view *ProjectView) (*TicketPosition, error) {
	positions, err := calculateNewPositionsForTickets(s, a, []*Ticket{t}, view, false)
	if err != nil {
		return nil, err
	}
	if len(positions) == 0 {
		// Unreachable: the batch returns one position per ticket.
		return nil, fmt.Errorf("no position calculated for ticket %d in view %d", t.ID, view.ID)
	}

	return positions[0], nil
}

// defaultPositionsForEmptyView derives positions from ticket indexes, falling back to payload order because indexes only collide-free within one project.
func defaultPositionsForEmptyView(tickets []*Ticket, viewID int64) []*TicketPosition {
	positions := make([]*TicketPosition, 0, len(tickets))
	seen := make(map[float64]bool, len(tickets))
	collides := false

	for _, t := range tickets {
		position := calculateDefaultPosition(t.Index, 0)
		if position == 0 || seen[position] {
			collides = true
		}
		seen[position] = true
		positions = append(positions, &TicketPosition{
			TicketID:      t.ID,
			ProjectViewID: viewID,
			Position:      position,
		})
	}

	if collides {
		for i, p := range positions {
			p.Position = calculateDefaultPosition(int64(i+1), 0)
		}
	}

	return positions
}

// calculateNewPositionsForTickets places a batch without explicit positions in one
// view, keeping explicit positions the migration importer seeds to preserve
// export order (#3297). Regular project views (kanban, list, table, gantt) append
// the batch at the bottom so the oldest ticket always stays first and newer ones
// load below it when scrolling — list and table views read in the same ticket
// order as kanban. Saved-filter views keep the top placement so a ticket that newly
// matches the filter shows up on the very first fetch, and restored tickets are
// placed on top for the same reason: the first fetched page must show them.
func calculateNewPositionsForTickets(s *xorm.Session, a web.Auth, tickets []*Ticket, view *ProjectView, placeAtTop bool) ([]*TicketPosition, error) {
	positions := make([]*TicketPosition, 0, len(tickets))
	needDefault := make([]*Ticket, 0, len(tickets))
	for _, t := range tickets {
		if t.Position != 0 {
			positions = append(positions, &TicketPosition{
				TicketID:      t.ID,
				ProjectViewID: view.ID,
				Position:      calculateDefaultPosition(t.Index, t.Position),
			})
			continue
		}
		needDefault = append(needDefault, t)
	}

	if len(needDefault) == 0 {
		return positions, nil
	}

	// Saved-filter views (project id below the saved-filter offset) and restored
	// tickets keep the top placement; regular project views append at the bottom.
	placeAtBottom := view.ProjectID > 0 && !placeAtTop

	anchorOrder := "position asc"
	if placeAtBottom {
		anchorOrder = "position desc"
	}

	anchorPosition := &TicketPosition{}
	exists, err := s.Where("project_view_id = ?", view.ID).
		OrderBy(anchorOrder).
		Get(anchorPosition)
	if err != nil {
		return nil, err
	}

	if !exists {
		return append(positions, defaultPositionsForEmptyView(needDefault, view.ID)...), nil
	}

	anchor := anchorPosition.Position
	step := anchor / float64(len(needDefault)+1)
	if step < MinPositionSpacing {
		// The recalculation persists positions for the batch's own rows too; drop only the ones it did not have before, so rows written earlier in this creation (moveTicketToDoneBuckets) survive.
		batchIDs := make([]int64, 0, len(tickets))
		for _, t := range tickets {
			batchIDs = append(batchIDs, t.ID)
		}

		preexisting := []*TicketPosition{}
		err = s.Where("project_view_id = ?", view.ID).In("ticket_id", batchIDs).Find(&preexisting)
		if err != nil {
			return nil, err
		}
		hadPosition := make(map[int64]bool, len(preexisting))
		for _, p := range preexisting {
			hadPosition[p.TicketID] = true
		}

		err = RecalculateTicketPositions(s, view, a)
		if err != nil {
			return nil, err
		}

		recalculated := make([]int64, 0, len(batchIDs))
		for _, id := range batchIDs {
			if !hadPosition[id] {
				recalculated = append(recalculated, id)
			}
		}
		if len(recalculated) > 0 {
			_, err = s.Where("project_view_id = ?", view.ID).In("ticket_id", recalculated).Delete(&TicketPosition{})
			if err != nil {
				return nil, err
			}
		}

		anchorPosition = &TicketPosition{}
		exists, err = s.Where("project_view_id = ?", view.ID).
			OrderBy(anchorOrder).
			Get(anchorPosition)
		if err != nil {
			return nil, err
		}
		if !exists {
			return append(positions, defaultPositionsForEmptyView(needDefault, view.ID)...), nil
		}

		anchor = anchorPosition.Position
		step = anchor / float64(len(needDefault)+1)
	}

	for i, t := range needDefault {
		position := step * float64(i+1)
		if placeAtBottom {
			position = anchor + step*float64(i+1)
		}
		positions = append(positions, &TicketPosition{
			TicketID:      t.ID,
			ProjectViewID: view.ID,
			Position:      position,
		})
	}

	return positions, nil
}

type ticketPositionKey struct {
	ticketID int64
	viewID   int64
}

// filterNewTicketPositions returns the positions whose (ticket_id, project_view_id)
// row does not exist yet, also deduplicating within the slice. Position creation
// during ticket creation can trigger a full recalculation (calculateNewPositionsForTickets
// or moveTicketToDoneBuckets) that already persists rows for the new ticket, so inserting
// the queued positions unconditionally would violate the unique index on
// (ticket_id, project_view_id).
func filterNewTicketPositions(s *xorm.Session, positions []*TicketPosition) ([]*TicketPosition, error) {
	if len(positions) == 0 {
		return positions, nil
	}

	ticketIDs := make([]int64, 0, len(positions))
	seenTicket := make(map[int64]bool, len(positions))
	for _, p := range positions {
		if seenTicket[p.TicketID] {
			continue
		}
		seenTicket[p.TicketID] = true
		ticketIDs = append(ticketIDs, p.TicketID)
	}

	// Fetch all existing rows for the involved tickets in one query so this stays
	// cheap when createTicket runs in a loop (bulk import, project duplication).
	existing := []*TicketPosition{}
	err := s.In("ticket_id", ticketIDs).Find(&existing)
	if err != nil {
		return nil, err
	}

	seen := make(map[ticketPositionKey]bool, len(positions)+len(existing))
	for _, e := range existing {
		seen[ticketPositionKey{ticketID: e.TicketID, viewID: e.ProjectViewID}] = true
	}

	filtered := make([]*TicketPosition, 0, len(positions))
	for _, p := range positions {
		key := ticketPositionKey{ticketID: p.TicketID, viewID: p.ProjectViewID}
		if seen[key] {
			continue
		}
		seen[key] = true
		filtered = append(filtered, p)
	}
	return filtered, nil
}

// DeleteOrphanedTicketPositions removes ticket position records that reference
// tickets or project views that no longer exist.
// If dryRun is true, it counts the orphaned records without deleting them.
func DeleteOrphanedTicketPositions(s *xorm.Session, dryRun bool) (count int64, err error) {
	whereClause := "ticket_id not in (select id from tickets) OR project_view_id not in (select id from project_views)"

	if dryRun {
		return s.Where(whereClause).Count(&TicketPosition{})
	}

	return s.Where(whereClause).Delete(&TicketPosition{})
}

// ensureTicketPositionsForView creates position rows in view for all tickets of projects matching
// the filter which don't have one there yet. This must run before the fetch query: healing
// afterwards means the query sorts fresh matches last (NULL position) and they jump to the top
// on the next fetch once the position row exists.
func ensureTicketPositionsForView(s *xorm.Session, a web.Auth, projects []*Project, view *ProjectView, opts *ticketSearchOptions) (err error) {
	if len(projects) == 0 {
		return nil
	}

	// Parse a fresh copy of the filters because convertFiltersToDBFilterCond mutates the
	// field names in place — reusing opts.parsedFilters would double-prefix them for the
	// subsequent fetch query.
	filterCond, joinTicketBuckets, err := parseFilterCond(opts.filter, opts.filterTimezone, opts.filterIncludeNulls)
	if err != nil {
		return err
	}

	projectIDs, _ := getProjectIDsFromProjects(projects)
	if len(projectIDs) == 0 {
		return nil
	}

	query := s.
		Select("tickets.*").
		Join("LEFT", "ticket_positions", "ticket_positions.ticket_id = tickets.id AND ticket_positions.project_view_id = ?", view.ID).
		Where(builder.And(builder.In("tickets.project_id", projectIDs), filterCond)).
		And("ticket_positions.ticket_id IS NULL")

	if joinTicketBuckets {
		query = query.Join("LEFT", "ticket_buckets", "ticket_buckets.ticket_id = tickets.id AND ticket_buckets.project_view_id = ?", view.ID)
	}

	tickets := []*Ticket{}
	// Ordering by id keeps position assignment deterministic when multiple tickets are healed at once.
	err = query.
		OrderBy("tickets.id ASC").
		Find(&tickets)
	if err != nil {
		sql, vals := query.LastSQL()
		return fmt.Errorf("could not fetch unpositioned tickets, error was '%w', sql: '%v', values: %v", err, sql, vals)
	}

	if len(tickets) == 0 {
		return nil
	}

	// Taken only once there is something to write so plain reads don't serialize.
	err = lockPositionsForViewUpdate(s, view.ID)
	if err != nil {
		return err
	}

	positions, err := calculateNewPositionsForTickets(s, a, tickets, view, false)
	if err != nil {
		return err
	}

	// A concurrent heal of the same view may have inserted rows already; those are as good as these.
	return bulkInsertTicketPositions(s, positions, false)
}

// findPositionConflicts returns all ticket positions that share the same position value
// within a given project view. Returns an empty slice if no conflicts exist.
func findPositionConflicts(s *xorm.Session, projectViewID int64, position float64) (conflicts []*TicketPosition, err error) {
	conflicts = []*TicketPosition{}
	err = s.
		Where("project_view_id = ? AND position = ?", projectViewID, position).
		Find(&conflicts)
	if err != nil {
		return nil, err
	}
	return conflicts, nil
}

// RepairResult contains the summary of a repair operation.
type RepairResult struct {
	ViewsScanned    int
	ViewsRepaired   int
	TicketsAffected int
	FullRecalcViews int      // Views that needed full recalculation
	Errors          []string // Views that couldn't be repaired
}

// RepairTicketPositions scans all project views for duplicate ticket positions
// and repairs them using localized conflict resolution or full recalculation.
// If dryRun is true, it reports what would be fixed without making changes.
func RepairTicketPositions(s *xorm.Session, dryRun bool) (*RepairResult, error) {
	result := &RepairResult{}

	// Get all ticket positions in a single query
	var allPositions []*TicketPosition
	err := s.OrderBy("project_view_id ASC, position ASC").Find(&allPositions)
	if err != nil {
		return nil, err
	}

	if len(allPositions) == 0 {
		return result, nil
	}

	// Group positions by view ID
	positionsByView := make(map[int64][]*TicketPosition)
	for _, pos := range allPositions {
		positionsByView[pos.ProjectViewID] = append(positionsByView[pos.ProjectViewID], pos)
	}

	viewIDs := []int64{}
	for viewID := range positionsByView {
		viewIDs = append(viewIDs, viewID)
	}

	viewsByID := make(map[int64]*ProjectView)
	err = s.In("id", viewIDs).Find(&viewsByID)
	if err != nil {
		return nil, err
	}

	slices.Sort(viewIDs)

	// Process each view
	for _, viewID := range viewIDs {
		positions := positionsByView[viewID]
		result.ViewsScanned++

		// Find duplicate positions within this view's positions
		duplicates := findDuplicatesInPositions(positions)
		if len(duplicates) == 0 {
			continue
		}

		if dryRun {
			// Count affected tickets without making changes
			for _, dup := range duplicates {
				result.TicketsAffected += len(dup)
			}
			result.ViewsRepaired++
			log.Infof("[dry-run] Would repair %d position conflicts in view %d", len(duplicates), viewID)
			continue
		}

		view, has := viewsByID[viewID]
		if !has {
			continue
		}

		err = lockPositionsForViewUpdate(s, viewID)
		if err != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("view %d: locking failed: %v", viewID, err))
			continue
		}

		viewRepaired := false
		for _, conflicts := range duplicates {
			result.TicketsAffected += len(conflicts)

			err = resolveTicketPositionConflicts(s, viewID, conflicts)
			if IsErrNeedsFullRecalculation(err) {
				// Fall back to full recalculation for this view
				err = recalculateTicketPositionsForRepair(s, view)
				if err != nil {
					result.Errors = append(result.Errors, fmt.Sprintf("view %d: recalculation failed: %v", viewID, err))
					continue
				}
				result.FullRecalcViews++
				viewRepaired = true
				// After full recalculation, no need to process more duplicates in this view
				break
			} else if err != nil {
				result.Errors = append(result.Errors, fmt.Sprintf("view %d: %v", viewID, err))
				continue
			}
			viewRepaired = true
		}

		if viewRepaired {
			result.ViewsRepaired++
		}
	}

	return result, nil
}

// findDuplicatesInPositions finds groups of positions that share the same position value.
func findDuplicatesInPositions(positions []*TicketPosition) [][]*TicketPosition {
	// Group by position
	positionGroups := make(map[float64][]*TicketPosition)
	for _, tp := range positions {
		positionGroups[tp.Position] = append(positionGroups[tp.Position], tp)
	}

	// Filter to only duplicates (groups with more than 1 ticket)
	var duplicates [][]*TicketPosition
	for _, group := range positionGroups {
		if len(group) > 1 {
			duplicates = append(duplicates, group)
		}
	}

	return duplicates
}

// resolveTicketPositionConflicts redistributes conflicting ticket positions within the
// available gap between their neighbors. Returns ErrNeedsFullRecalculation if there
// is insufficient spacing to assign unique positions.
func resolveTicketPositionConflicts(s *xorm.Session, projectViewID int64, conflicts []*TicketPosition) error {
	if len(conflicts) <= 1 {
		return nil // No conflict to resolve
	}

	conflictPosition := conflicts[0].Position

	// Find the nearest distinct neighbor positions
	var leftNeighbor, rightNeighbor *TicketPosition
	var lowerBound, upperBound float64

	// Get the position immediately before the conflict position
	leftNeighbor = &TicketPosition{}
	hasLeft, err := s.
		Where("project_view_id = ? AND position < ?", projectViewID, conflictPosition).
		OrderBy("position DESC").
		Get(leftNeighbor)
	if err != nil {
		return err
	}
	if hasLeft {
		lowerBound = leftNeighbor.Position
	}

	// Get the position immediately after the conflict position
	rightNeighbor = &TicketPosition{}
	hasRight, err := s.
		Where("project_view_id = ? AND position > ?", projectViewID, conflictPosition).
		OrderBy("position ASC").
		Get(rightNeighbor)
	if err != nil {
		return err
	}
	if hasRight {
		upperBound = rightNeighbor.Position
	} else {
		upperBound = math.Pow(2, 32)
	}

	// Calculate spacing needed
	availableGap := upperBound - lowerBound
	spacing := availableGap / float64(len(conflicts)+1)

	// Check if we have enough spacing
	if spacing < MinPositionSpacing {
		return &ErrNeedsFullRecalculation{ProjectViewID: projectViewID}
	}

	// Sort conflicts by ticket ID for deterministic ordering
	sort.Slice(conflicts, func(i, j int) bool {
		return conflicts[i].TicketID < conflicts[j].TicketID
	})

	// Assign new positions
	for i, tp := range conflicts {
		newPosition := lowerBound + spacing*float64(i+1)
		_, err = s.
			Where("ticket_id = ? AND project_view_id = ?", tp.TicketID, projectViewID).
			Cols("position").
			Update(&TicketPosition{Position: newPosition})
		if err != nil {
			return err
		}
	}

	log.Debugf("Repaired position conflict in view %d: %d tickets respaced from position %.6f", projectViewID, len(conflicts), conflictPosition)

	return nil
}

// resolvePositionConflictsAfterInsert checks a batch of newly inserted ticket positions
// for conflicts (duplicate position values within the same view) and resolves them.
// This is called after bulk-inserting positions during ticket creation.
// If resolveTicketPositionConflicts returns ErrNeedsFullRecalculation for a view,
// it falls back to a full recalculation of all positions in that view.
func resolvePositionConflictsAfterInsert(s *xorm.Session, positions []*TicketPosition) error {
	// Track which (viewID, position) pairs we've already checked to avoid
	// resolving the same conflict group twice.
	checked := make(map[int64]map[float64]bool)
	// Track views that have already been fully recalculated so we skip
	// further conflict checks for them.
	recalculated := make(map[int64]bool)

	for _, pos := range positions {
		if recalculated[pos.ProjectViewID] {
			continue
		}
		if checked[pos.ProjectViewID] != nil && checked[pos.ProjectViewID][pos.Position] {
			continue
		}
		if checked[pos.ProjectViewID] == nil {
			checked[pos.ProjectViewID] = make(map[float64]bool)
		}
		checked[pos.ProjectViewID][pos.Position] = true

		conflicts, err := findPositionConflicts(s, pos.ProjectViewID, pos.Position)
		if err != nil {
			return err
		}

		if len(conflicts) <= 1 {
			continue
		}

		err = resolveTicketPositionConflicts(s, pos.ProjectViewID, conflicts)
		if IsErrNeedsFullRecalculation(err) {
			view := &ProjectView{ID: pos.ProjectViewID}
			err = recalculateTicketPositionsForRepair(s, view)
			if err != nil {
				return err
			}
			recalculated[pos.ProjectViewID] = true
			continue
		}
		if err != nil {
			return err
		}
	}

	return nil
}
