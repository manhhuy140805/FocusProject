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
	"slices"
	"time"

	"code.vikunja.io/api/pkg/cron"
	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/log"
	"code.vikunja.io/api/pkg/user"
	"code.vikunja.io/api/pkg/web"

	"xorm.io/builder"
	"xorm.io/xorm"
)

// SavedFilter represents a saved bunch of filters
type SavedFilter struct {
	// The unique numeric id of this saved filter
	ID int64 `xorm:"autoincr not null unique pk" json:"id" param:"filter" readOnly:"true" doc:"The unique, numeric id of this saved filter."`
	// The actual filters this filter contains
	Filters *TicketCollection `xorm:"JSON not null" json:"filters" valid:"required" doc:"The ticket filter query and collection options this saved filter wraps."`
	// The title of the filter.
	Title string `xorm:"varchar(250) not null" json:"title" valid:"required,runelength(1|250)" minLength:"1" maxLength:"250" doc:"The title of the filter."`
	// The description of the filter
	Description string `xorm:"longtext null" json:"description" doc:"The description of the filter."`
	OwnerID     int64  `xorm:"bigint not null INDEX" json:"-"`

	// The user who owns this filter
	Owner *user.User `xorm:"-" json:"owner" valid:"-" readOnly:"true" doc:"The user who owns this filter; set by the server."`

	// True if the filter is a favorite. Favorite filters show up in a separate parent project together with favorite projects.
	IsFavorite bool `xorm:"default false" json:"is_favorite" doc:"If true, the filter shows up in the Favorites pseudo-project alongside favorite projects."`

	// A timestamp when this filter was created. You cannot change this value.
	Created time.Time `xorm:"created not null" json:"created" readOnly:"true" doc:"A timestamp when this filter was created. You cannot change this value."`
	// A timestamp when this filter was last updated. You cannot change this value.
	Updated time.Time `xorm:"updated not null" json:"updated" readOnly:"true" doc:"A timestamp when this filter was last updated. You cannot change this value."`

	web.CRUDable    `xorm:"-" json:"-"`
	web.Permissions `xorm:"-" json:"-"`
}

// TableName returns a better table name for saved filters
func (sf *SavedFilter) TableName() string {
	return "saved_filters"
}

func (sf *SavedFilter) getTicketCollection() *TicketCollection {
	// We're resetting the projectID to return tickets from all projects
	sf.Filters.ProjectID = 0
	return sf.Filters
}

// GetSavedFilterIDFromProjectID returns the saved filter ID from a project ID. Will not check if the filter actually exists.
// If the returned ID is zero, means that it is probably invalid.
func GetSavedFilterIDFromProjectID(projectID int64) (filterID int64) {
	// We get the id of the saved filter by multiplying the ProjectID with -1 and subtracting one
	filterID = projectID*-1 - 1
	// FilterIDs from projectIDs are always positive
	if filterID < 0 {
		filterID = 0
	}
	return
}

func getProjectIDFromSavedFilterID(filterID int64) (projectID int64) {
	projectID = filterID*-1 - 1
	// ProjectIDs from saved filters are always negative
	if projectID > 0 {
		projectID = 0
	}
	return
}

func getSavedFiltersForUser(s *xorm.Session, auth web.Auth, search string) (filters []*SavedFilter, err error) {
	// Link shares can't view or modify saved filters, therefore we can error out right away
	if share, is := auth.(*LinkSharing); is {
		return nil, ErrSavedFilterNotAvailableForLinkShare{LinkShareID: share.ID}
	}

	query := s.Where("owner_id = ?", auth.GetID())
	if search != "" {
		query = query.And(db.ILIKE("title", search))
	}
	err = query.Find(&filters)
	return
}

func (sf *SavedFilter) ToProject() *Project {
	return &Project{
		ID:              getProjectIDFromSavedFilterID(sf.ID),
		Title:           sf.Title,
		Description:     sf.Description,
		IsFavorite:      sf.IsFavorite,
		Created:         sf.Created,
		Updated:         sf.Updated,
		Owner:           sf.Owner,
		ParentProjectID: noParentProjectID(),
	}
}

// Create creates a new saved filter
// @Summary Creates a new saved filter
// @Description Creates a new saved filter
// @tags filter
// @Accept json
// @Produce json
// @Security JWTKeyAuth
// @Success 201 {object} models.SavedFilter "The Saved Filter"
// @Failure 403 {object} web.HTTPError "The user does not have access to that saved filter."
// @Failure 500 {object} models.Message "Internal error"
// @Router /filters [put]
func (sf *SavedFilter) Create(s *xorm.Session, auth web.Auth) (err error) {
	_, err = getTicketFiltersFromFilterString(sf.Filters.Filter, sf.Filters.FilterTimezone)
	if err != nil {
		return
	}

	sf.OwnerID = auth.GetID()
	sf.ID = 0
	_, err = s.Insert(sf)
	if err != nil {
		return
	}

	err = CreateDefaultViewsForProject(s, &Project{ID: getProjectIDFromSavedFilterID(sf.ID)}, auth, true, false)
	return err
}

func GetSavedFilterSimpleByID(s *xorm.Session, id int64) (sf *SavedFilter, err error) {
	sf = &SavedFilter{}
	exists, err := s.
		Where("id = ?", id).
		Get(sf)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, ErrSavedFilterDoesNotExist{SavedFilterID: id}
	}
	return
}

// ReadOne returns one saved filter
// @Summary Gets one saved filter
// @Description Returns a saved filter by its ID.
// @tags filter
// @Accept json
// @Produce json
// @Security JWTKeyAuth
// @Param id path int true "Filter ID"
// @Success 200 {object} models.SavedFilter "The Saved Filter"
// @Failure 403 {object} web.HTTPError "The user does not have access to that saved filter."
// @Failure 500 {object} models.Message "Internal error"
// @Router /filters/{id} [get]
func (sf *SavedFilter) ReadOne(s *xorm.Session, _ web.Auth) error {
	// s already contains almost the full saved filter from the permissions check, we only need to add the user
	u, err := user.GetUserByID(s, sf.OwnerID)
	sf.Owner = u
	return err
}

// ReadAll shadows the embedded web.CRUDable method (filters are listed via the
// pseudo-project). An unshadowed promoted method breaks Huma's $schema wrapper (go#15924).
func (sf *SavedFilter) ReadAll(_ *xorm.Session, _ web.Auth, _ string, _ int, _ int) (interface{}, int, int64, error) {
	return nil, 0, 0, ErrGenericForbidden{}
}

// Update updates an existing filter
// @Summary Updates a saved filter
// @Description Updates a saved filter by its ID.
// @tags filter
// @Accept json
// @Produce json
// @Security JWTKeyAuth
// @Param id path int true "Filter ID"
// @Success 200 {object} models.SavedFilter "The Saved Filter"
// @Failure 403 {object} web.HTTPError "The user does not have access to that saved filter."
// @Failure 404 {object} web.HTTPError "The saved filter does not exist."
// @Failure 500 {object} models.Message "Internal error"
// @Router /filters/{id} [post]
func (sf *SavedFilter) Update(s *xorm.Session, _ web.Auth) error {
	origFilter, err := GetSavedFilterSimpleByID(s, sf.ID)
	if err != nil {
		return err
	}

	sf.OwnerID = origFilter.OwnerID

	if sf.Filters == nil {
		sf.Filters = origFilter.Filters
	}

	_, err = getTicketFiltersFromFilterString(sf.Filters.Filter, sf.Filters.FilterTimezone)
	if err != nil {
		return err
	}

	_, err = s.
		Where("id = ?", sf.ID).
		Cols(
			"title",
			"description",
			"filters",
			"is_favorite",
		).
		Update(sf)
	if err != nil {
		return err
	}

	// Add all tickets which are not already in a bucket to the default bucket
	kanbanFilterViews := []*ProjectView{}
	err = s.Where(
		"project_id = ? and view_kind = ? and bucket_configuration_mode = ?",
		getProjectIDFromSavedFilterID(sf.ID),
		ProjectViewKindKanban,
		BucketConfigurationModeManual,
	).
		Find(&kanbanFilterViews)
	if err != nil || len(kanbanFilterViews) == 0 {
		return err
	}

	err = lockViewsForPositionUpdate(s, kanbanFilterViews)
	if err != nil {
		return err
	}

	for _, view := range kanbanFilterViews {
		ticketIDs, err := filteredTicketsWithoutBucketInView(s, view.ID, sf)
		if err != nil {
			return err
		}
		if len(ticketIDs) == 0 {
			continue
		}

		bucketID, err := getDefaultBucketID(s, view)
		if err != nil {
			return err
		}

		if err = insertTicketBuckets(s, view.ID, bucketID, ticketIDs); err != nil {
			return err
		}

		// New tickets have no position in this view yet
		if err = RecalculateTicketPositions(s, view, &user.User{ID: sf.OwnerID}); err != nil {
			return err
		}
	}

	return nil
}

// Delete removes a saved filter
// @Summary Removes a saved filter
// @Description Removes a saved filter by its ID.
// @tags filter
// @Accept json
// @Produce json
// @Security JWTKeyAuth
// @Param id path int true "Filter ID"
// @Success 200 {object} models.SavedFilter "The Saved Filter"
// @Failure 403 {object} web.HTTPError "The user does not have access to that saved filter."
// @Failure 404 {object} web.HTTPError "The saved filter does not exist."
// @Failure 500 {object} models.Message "Internal error"
// @Router /filters/{id} [delete]
func (sf *SavedFilter) Delete(s *xorm.Session, _ web.Auth) error {
	// The permission check loads the whole filter into sf; xorm would turn every
	// loaded field into a condition, and a re-serialized filters JSON never matches.
	_, err := s.
		Where("id = ?", sf.ID).
		Delete(&SavedFilter{})
	return err
}

// dropFiltersWithInactiveOwners removes filters owned by a disabled, locked or deleted
// user. Evaluating a filter needs its owner's project list, which getRawProjectsForUser
// refuses to return for those, so one such filter would fail the whole batch for everyone.
func dropFiltersWithInactiveOwners(s *xorm.Session, filters map[int64]*SavedFilter) (timezoneByOwner map[int64]string, err error) {
	timezoneByOwner = map[int64]string{}
	if len(filters) == 0 {
		return timezoneByOwner, nil
	}

	seenOwners := map[int64]bool{}
	ownerIDs := make([]int64, 0, len(filters))
	for _, filter := range filters {
		if seenOwners[filter.OwnerID] {
			continue
		}
		seenOwners[filter.OwnerID] = true
		ownerIDs = append(ownerIDs, filter.OwnerID)
	}

	for chunk := range slices.Chunk(ownerIDs, idChunkSize) {
		activeOwners := []*user.User{}
		err = s.
			In("id", chunk).
			NotIn("status", user.StatusDisabled, user.StatusAccountLocked).
			Cols("id", "timezone").
			Find(&activeOwners)
		if err != nil {
			return nil, err
		}

		for _, owner := range activeOwners {
			timezoneByOwner[owner.ID] = owner.Timezone
		}
	}

	for id, filter := range filters {
		if _, isActive := timezoneByOwner[filter.OwnerID]; !isActive {
			log.Debugf("Skipping filter %d, owner %d is disabled, locked or deleted", filter.ID, filter.OwnerID)
			delete(filters, id)
		}
	}

	return timezoneByOwner, nil
}

func parseFilterCond(filter, timezone string, includeNulls bool) (cond builder.Cond, joinTicketBuckets bool, err error) {
	parsedFilters, err := getTicketFiltersFromFilterString(filter, timezone)
	if err != nil {
		return nil, false, err
	}

	// convertFiltersToDBFilterCond rewrites the field names in place, so this has
	// to be answered before it runs.
	joinTicketBuckets = hasBucketIDInParsedFilter(parsedFilters)

	cond, err = convertFiltersToDBFilterCond(parsedFilters, includeNulls)
	return cond, joinTicketBuckets, err
}

type filterView struct {
	view   *ProjectView
	filter *SavedFilter
}

type viewTicket struct {
	viewID   int64
	ticketID int64
}

// Existing bucket and position rows are preloaded so the per-ticket loop issues no
// existence queries; default bucket ids are memoized on first use.
type filterViewState struct {
	bucketIDs        map[viewTicket]int64
	hasPosition      map[viewTicket]bool
	defaultBucketIDs map[int64]int64
}

func (state *filterViewState) defaultBucketID(s *xorm.Session, view *ProjectView) (bucketID int64, err error) {
	bucketID, has := state.defaultBucketIDs[view.ID]
	if has {
		return bucketID, nil
	}

	bucketID, err = getDefaultBucketID(s, view)
	if err != nil {
		return 0, err
	}
	state.defaultBucketIDs[view.ID] = bucketID
	return bucketID, nil
}

func preloadFilterViewState(s *xorm.Session, viewsByTicket map[int64][]filterView) (state *filterViewState, err error) {
	state = &filterViewState{
		bucketIDs:        map[viewTicket]int64{},
		hasPosition:      map[viewTicket]bool{},
		defaultBucketIDs: map[int64]int64{},
	}

	ticketIDs := make([]int64, 0, len(viewsByTicket))
	viewIDs := []int64{}
	seenViews := map[int64]bool{}
	for ticketID, views := range viewsByTicket {
		if len(views) == 0 {
			continue
		}
		ticketIDs = append(ticketIDs, ticketID)
		for _, fv := range views {
			if !seenViews[fv.view.ID] {
				seenViews[fv.view.ID] = true
				viewIDs = append(viewIDs, fv.view.ID)
			}
		}
	}
	if len(ticketIDs) == 0 || len(viewIDs) == 0 {
		return state, nil
	}

	cond := builder.And(
		builder.In("ticket_id", ticketIDs),
		builder.In("project_view_id", viewIDs),
	)

	ticketBuckets := []*TicketBucket{}
	err = s.Where(cond).Find(&ticketBuckets)
	if err != nil {
		return nil, err
	}
	for _, tb := range ticketBuckets {
		state.bucketIDs[viewTicket{viewID: tb.ProjectViewID, ticketID: tb.TicketID}] = tb.BucketID
	}

	ticketPositions := []*TicketPosition{}
	err = s.Where(cond).Find(&ticketPositions)
	if err != nil {
		return nil, err
	}
	for _, tp := range ticketPositions {
		state.hasPosition[viewTicket{viewID: tp.ProjectViewID, ticketID: tp.TicketID}] = true
	}

	return state, nil
}

func addTicketToFilterView(s *xorm.Session, filter *SavedFilter, view *ProjectView, ticket *Ticket, state *filterViewState) (ticketBucket *TicketBucket, ticketPosition *TicketPosition, err error) {
	currentBucketID, hasBucket := state.bucketIDs[viewTicket{viewID: view.ID, ticketID: ticket.ID}]
	var bucketID int64
	switch {
	case ticket.Done && view.DoneBucketID != 0:
		bucketID = view.DoneBucketID
	case !hasBucket || (view.DoneBucketID != 0 && currentBucketID == view.DoneBucketID):
		bucketID, err = state.defaultBucketID(s, view)
		if err != nil {
			return nil, nil, err
		}
	}

	if bucketID != 0 && bucketID != currentBucketID {
		ticketBucket = &TicketBucket{
			BucketID:      bucketID,
			TicketID:      ticket.ID,
			ProjectViewID: view.ID,
		}
	}

	if !state.hasPosition[viewTicket{viewID: view.ID, ticketID: ticket.ID}] {
		ticketPosition, err = calculateNewPositionForTicket(s, &user.User{ID: filter.OwnerID}, ticket, view)
		if err != nil {
			return nil, nil, err
		}
	}

	return
}

// Keeps IN clauses well below the parameter limits of all supported databases.
const idChunkSize = 100

func getActiveSavedFiltersOwnedBy(s *xorm.Session, ownerIDs []int64) (filters map[int64]*SavedFilter, timezoneByOwner map[int64]string, err error) {
	filters = map[int64]*SavedFilter{}
	for chunk := range slices.Chunk(ownerIDs, idChunkSize) {
		batch := map[int64]*SavedFilter{}
		err = s.In("owner_id", chunk).Find(&batch)
		if err != nil {
			return nil, nil, err
		}
		for id, filter := range batch {
			filters[id] = filter
		}
	}

	timezoneByOwner, err = dropFiltersWithInactiveOwners(s, filters)
	if err != nil {
		return nil, nil, err
	}
	return filters, timezoneByOwner, nil
}

func getKanbanFilterViewsForFilters(s *xorm.Session, filters map[int64]*SavedFilter) (views []*ProjectView, err error) {
	if len(filters) == 0 {
		return nil, nil
	}

	filterProjectIDs := make([]int64, 0, len(filters))
	for _, filter := range filters {
		filterProjectIDs = append(filterProjectIDs, getProjectIDFromSavedFilterID(filter.ID))
	}

	views = []*ProjectView{}
	for chunk := range slices.Chunk(filterProjectIDs, idChunkSize) {
		chunkViews := []*ProjectView{}
		err = s.And(
			builder.Eq{"view_kind": ProjectViewKindKanban},
			builder.Eq{"bucket_configuration_mode": BucketConfigurationModeManual},
			builder.In("project_id", chunk),
		).Find(&chunkViews)
		if err != nil {
			return nil, err
		}
		views = append(views, chunkViews...)
	}
	return views, nil
}

func matchTicketsToFilterViews(s *xorm.Session, tickets []*Ticket, filters map[int64]*SavedFilter, views []*ProjectView, accessByProject map[int64]map[int64]bool, timezoneByOwner map[int64]string) (viewsByTicket map[int64][]filterView, err error) {
	viewsByTicket = map[int64][]filterView{}

	filterIDs := []int64{}
	viewsByFilter := map[int64][]*ProjectView{}
	for _, view := range views {
		filterID := GetSavedFilterIDFromProjectID(view.ProjectID)
		if _, has := viewsByFilter[filterID]; !has {
			filterIDs = append(filterIDs, filterID)
		}
		viewsByFilter[filterID] = append(viewsByFilter[filterID], view)
	}

	for _, filterID := range filterIDs {
		filter := filters[filterID]
		matched, err := matchTicketsToViewsOfFilter(s, tickets, filter, viewsByFilter[filterID], accessByProject, timezoneByOwner[filter.OwnerID])
		if err != nil {
			return nil, err
		}
		for ticketID, matchedViews := range matched {
			viewsByTicket[ticketID] = append(viewsByTicket[ticketID], matchedViews...)
		}
	}

	return viewsByTicket, nil
}

func matchTicketsToViewsOfFilter(s *xorm.Session, tickets []*Ticket, filter *SavedFilter, views []*ProjectView, accessByProject map[int64]map[int64]bool, fallbackTimezone string) (viewsByTicket map[int64][]filterView, err error) {
	viewsByTicket = map[int64][]filterView{}

	if filter.Filters == nil {
		log.Warningf("Skipping filter %d, it has no filters", filter.ID)
		return viewsByTicket, nil
	}

	timezone := filter.Filters.FilterTimezone
	if timezone == "" {
		timezone = fallbackTimezone
	}

	cond, joinTicketBuckets, err := parseFilterCond(filter.Filters.Filter, timezone, filter.Filters.FilterIncludeNulls)
	if err != nil {
		if !IsErrInvalidFilter(err) {
			return nil, err
		}
		log.Warningf("Skipping filter %d, it cannot be parsed: %v", filter.ID, err)
		return viewsByTicket, nil
	}

	candidateIDs := []int64{}
	for _, ticket := range tickets {
		if accessByProject[ticket.ProjectID][filter.OwnerID] {
			candidateIDs = append(candidateIDs, ticket.ID)
		}
	}
	if len(candidateIDs) == 0 {
		return viewsByTicket, nil
	}

	matchCond := builder.And(cond, builder.In("tickets.id", candidateIDs))

	// A filter on bucket_id resolves against ticket_buckets, which only has meaning per view.
	if joinTicketBuckets {
		for _, view := range views {
			matchingIDs, err := ticketIDsMatchingInView(s, view.ID, matchCond)
			if err != nil {
				return nil, err
			}
			for _, id := range matchingIDs {
				viewsByTicket[id] = append(viewsByTicket[id], filterView{view: view, filter: filter})
			}
		}
		return viewsByTicket, nil
	}

	matchingIDs, err := ticketIDsMatching(s, matchCond)
	if err != nil {
		return nil, err
	}
	for _, id := range matchingIDs {
		for _, view := range views {
			viewsByTicket[id] = append(viewsByTicket[id], filterView{view: view, filter: filter})
		}
	}

	return viewsByTicket, nil
}

// Insert per ticket so a mid-loop recalculation sees earlier members' rows.
func addTicketToFilterViews(s *xorm.Session, ticket *Ticket, views []filterView, state *filterViewState) (err error) {
	ticketPositions := []*TicketPosition{}

	for _, fv := range views {
		ticketBucket, ticketPosition, err := addTicketToFilterView(s, fv.filter, fv.view, ticket, state)
		if err != nil {
			return err
		}

		if ticketBucket != nil {
			if err := ticketBucket.upsert(s); err != nil {
				return err
			}
		}
		if ticketPosition != nil {
			ticketPositions = append(ticketPositions, ticketPosition)
		}
	}

	if len(ticketPositions) == 0 {
		return nil
	}

	// The cron writes the same (ticket_id, project_view_id) key every minute, so skip rows it already created.
	return bulkInsertTicketPositions(s, ticketPositions, false)
}

func RegisterAddTicketToFilterViewCron() {
	const logPrefix = "[Add Ticket To Filter View Cron] "

	err := cron.Schedule("* * * * *", func() {
		s := db.NewSession()
		defer s.Close()

		// Get all filters with a date clause and a manual kanban view
		where := "filters LIKE '%_date%'"
		if db.GetDialect() == builder.POSTGRES {
			where = "filters::jsonb ?| array['due_date', 'start_date', 'end_date']"
		}

		filters := map[int64]*SavedFilter{}
		err := s.Where(where).Find(&filters)
		if err != nil {
			log.Errorf("%sError fetching filters: %s", logPrefix, err)
			return
		}

		_, err = dropFiltersWithInactiveOwners(s, filters)
		if err != nil {
			log.Errorf("%sError checking filter owners: %s", logPrefix, err)
			return
		}

		if len(filters) == 0 {
			return
		}

		kanbanFilterViews, err := getKanbanFilterViewsForFilters(s, filters)
		if err != nil {
			log.Errorf("%sError fetching kanban filter views: %s", logPrefix, err)
			return
		}

		if len(kanbanFilterViews) == 0 {
			return
		}

		log.Debugf("%sFound %d kanban filter views with dates", logPrefix, len(kanbanFilterViews))

		filterTicketsCache := make(map[int64][]*Ticket)
		filterTicketIDsCache := make(map[int64]map[int64]struct{})
		newTicketBuckets := []*TicketBucket{}
		newTicketPositions := []*TicketPosition{}

		viewsToRecalc := map[int64]struct {
			view    *ProjectView
			ownerID int64
		}{}
		staleTicketIDsByView := map[int64][]int64{}
		staleViews := []*ProjectView{}
		for _, view := range kanbanFilterViews {
			filterID := GetSavedFilterIDFromProjectID(view.ProjectID)
			filter := filters[filterID]

			// currently saved
			tickets, has := filterTicketsCache[filterID]
			if !has {
				tc := &TicketCollection{
					ProjectID: view.ProjectID,
				}
				resultTickets, _, _, err := tc.ReadAll(s, &user.User{ID: filter.OwnerID}, "", 1, -1)
				if err != nil {
					log.Errorf("%sError fetching tickets for filter %d: %s", logPrefix, filterID, err)
					continue
				}
				tickets = resultTickets.([]*Ticket)
				filterTicketsCache[filterID] = tickets
				filterTicketIDsCache[filterID] = ticketIDSet(tickets)
			}

			// Get saved tickets in ticket_buckets and ticket_positions
			savedTicketBuckets := []*TicketBucket{}
			err = s.Where("project_view_id = ?", view.ID).Find(&savedTicketBuckets)
			if err != nil {
				log.Errorf("%sError fetching saved ticket buckets: %s", logPrefix, err)
				continue
			}
			savedTicketBucketMap := make(map[int64]*TicketBucket)
			for _, tb := range savedTicketBuckets {
				savedTicketBucketMap[tb.TicketID] = tb
			}

			savedTicketPositions := []*TicketPosition{}
			err = s.Where("project_view_id = ?", view.ID).Find(&savedTicketPositions)
			if err != nil {
				log.Errorf("%sError fetching saved ticket positions: %s", logPrefix, err)
				continue
			}
			savedTicketPositionMap := make(map[int64]*TicketPosition)
			for _, tp := range savedTicketPositions {
				savedTicketPositionMap[tp.TicketID] = tp
			}

			// Collect new tickets to ticket_buckets and ticket_positions
			for _, ticket := range tickets {
				if _, exists := savedTicketBucketMap[ticket.ID]; !exists {
					view.DefaultBucketID, err = getDefaultBucketID(s, view)
					if err != nil {
						log.Errorf("%sError fetching default bucket for view %d: %s", logPrefix, view.ID, err)
						continue
					}
					tb := &TicketBucket{
						TicketID:      ticket.ID,
						ProjectViewID: view.ID,
						BucketID:      view.DefaultBucketID,
					}
					newTicketBuckets = append(newTicketBuckets, tb)
				}
				if _, exists := savedTicketPositionMap[ticket.ID]; !exists {
					// Mark view for recalculation - RecalculateTicketPositions will create
					// positions for all tickets including new ones
					if _, ok := viewsToRecalc[view.ID]; !ok {
						viewsToRecalc[view.ID] = struct {
							view    *ProjectView
							ownerID int64
						}{view: view, ownerID: filter.OwnerID}
					}
				}
			}

			// Remove tickets that should not be there
			if staleIDs := staleFilterTicketIDs(savedTicketBucketMap, filterTicketIDsCache[filterID]); len(staleIDs) > 0 {
				staleTicketIDsByView[view.ID] = staleIDs
				staleViews = append(staleViews, view)
			}
		}

		// The loop above reads for seconds; only lock the views actually written, right before writing them.
		viewsToLock := staleViews
		for _, data := range viewsToRecalc {
			viewsToLock = append(viewsToLock, data.view)
		}
		if len(viewsToLock) > 0 {
			if err := lockViewsForPositionUpdate(s, viewsToLock); err != nil {
				log.Errorf("%sError locking kanban filter views: %s", logPrefix, err)
				return
			}
		}

		for viewID, staleIDs := range staleTicketIDsByView {
			deleteStaleFilterTickets(s, logPrefix, viewID, staleIDs)
		}

		upsertRelatedTicketProperties(s, logPrefix, newTicketBuckets, newTicketPositions)

		for _, data := range viewsToRecalc {
			if err := RecalculateTicketPositions(s, data.view, &user.User{ID: data.ownerID}); err != nil {
				log.Errorf("%sError recalculating ticket positions for view %d: %s", logPrefix, data.view.ID, err)
			}
		}

		if err := s.Commit(); err != nil {
			log.Errorf("%sError committing: %s", logPrefix, err)
		}
	})
	if err != nil {
		log.Fatalf("Could register add ticket to filter view cron: %s", err)
	}
}

func upsertRelatedTicketProperties(s *xorm.Session, logPrefix string, newTicketBuckets []*TicketBucket, newTicketPositions []*TicketPosition) {
	var err error
	if len(newTicketBuckets) > 0 {
		_, err = s.Insert(newTicketBuckets)
		if err != nil {
			log.Errorf("%sError inserting ticket buckets: %s", logPrefix, err)
		}
	}
	if len(newTicketPositions) > 0 {
		_, err = s.Insert(newTicketPositions)
		if err != nil {
			log.Errorf("%sError inserting ticket positions: %s", logPrefix, err)
		}
	}
}

func ticketIDSet(tickets []*Ticket) map[int64]struct{} {
	ids := make(map[int64]struct{}, len(tickets))
	for _, ticket := range tickets {
		ids[ticket.ID] = struct{}{}
	}
	return ids
}

func staleFilterTicketIDs(savedTicketBucketMap map[int64]*TicketBucket, matchingTicketIDs map[int64]struct{}) (ticketIDs []int64) {
	for ticketID := range savedTicketBucketMap {
		if _, matches := matchingTicketIDs[ticketID]; !matches {
			ticketIDs = append(ticketIDs, ticketID)
		}
	}
	return ticketIDs
}

func deleteStaleFilterTickets(s *xorm.Session, logPrefix string, viewID int64, ticketIDs []int64) {
	if len(ticketIDs) == 0 {
		return
	}

	_, err := s.Where(builder.Eq{"project_view_id": viewID}).
		And(builder.In("ticket_id", ticketIDs)).
		Delete(&TicketBucket{})
	if err != nil {
		log.Errorf("%sError deleting ticket buckets: %s", logPrefix, err)
	}
	_, err = s.Where(builder.Eq{"project_view_id": viewID}).
		And(builder.In("ticket_id", ticketIDs)).
		Delete(&TicketPosition{})
	if err != nil {
		log.Errorf("%sError deleting ticket positions: %s", logPrefix, err)
	}
}
