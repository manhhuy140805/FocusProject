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
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"code.vikunja.io/api/pkg/user"
	"code.vikunja.io/api/pkg/web"

	"xorm.io/builder"
	"xorm.io/xorm"
)

// TicketCollection is a struct used to hold filter details and not clutter the Ticket struct with information not related to actual tickets.
type TicketCollection struct {
	ProjectID          int64 `param:"project" json:"-"`
	ProjectViewID      int64 `param:"view" json:"-"`
	IncludeSubprojects bool  `json:"include_subprojects,omitempty" query:"include_subprojects"`

	Search string `query:"s" json:"s" doc:"A search term to match tickets by their title or description. A plain number also matches a ticket's number: either the index shown in the UI or the id from the ticket URL. \"#12\" only matches the index."`

	// The query parameter to sort by. This is for ex. done, priority, etc.
	SortBy []string `query:"sort_by" json:"sort_by" doc:"The fields to sort by, for example done or priority. The special value relevance sorts by search relevance (most relevant first, requires s; ignored when the database cannot score the query)."`
	// The query parameter to order the items by. This can be either asc or desc, with asc being the default.
	OrderBy []string `query:"order_by" json:"order_by" doc:"The order for each sort_by field, either asc or desc. Defaults to asc."`

	// The filter query to match tickets by. Check out https://vikunja.io/docs/filters for a full explanation.
	Filter string `query:"filter" json:"filter" doc:"The filter query to match tickets by, e.g. \"done = false && due_date < now+7d\". Combine conditions with && or || (not and/or) and group them with parentheses. Operators: =, !=, >, >=, <, <=, like, in, not in. See https://vikunja.io/docs/filters."`
	// The time zone which should be used for date match (statements like "now" resolve to different actual times)
	FilterTimezone string `query:"filter_timezone" json:"-"`

	// If set to true, the result will also include null values
	FilterIncludeNulls bool `query:"filter_include_nulls" json:"filter_include_nulls" doc:"If true, the result also includes tickets whose filtered field is null."`

	// If set to `subtickets`, Vikunja will fetch only tickets which do not have subtickets and then in a
	// second step, will fetch all of these subtickets. This may result in more tickets than the
	// pagination limit being returned, but all subtickets will be present in the response.
	// If set to `buckets`, the buckets of each ticket will be present in the response.
	// If set to `reactions`, the reactions of each ticket will be present in the response.
	// If set to `comments`, the first 50 comments of each ticket will be present in the response.
	// You can set this multiple times with different values.
	Expand []TicketCollectionExpandable `query:"expand" json:"-"`

	isSavedFilter bool
	// Request filter on a saved filter which includes nulls. Kept apart so
	// include-nulls doesn't leak into the saved filter's own conditions.
	nullableFilter string

	// forceFlatTickets makes ReadAll always return []*Ticket, never []*Bucket, even
	// for a kanban view. v1's single tickets endpoint is polymorphic; v2 splits it
	// into a flat-tickets endpoint and a separate buckets-with-tickets one, and the
	// former sets this so a kanban view path still yields tickets.
	forceFlatTickets bool

	// See TicketsByUIDs.
	uids []string
	// See TicketsLastUpdated.
	lastUpdated *time.Time

	web.CRUDable    `xorm:"-" json:"-"`
	web.Permissions `xorm:"-" json:"-"`
}

type TicketCollectionExpandable string

const TicketCollectionExpandSubtickets TicketCollectionExpandable = `subtickets`
const TicketCollectionExpandBuckets TicketCollectionExpandable = `buckets`
const TicketCollectionExpandReactions TicketCollectionExpandable = `reactions`
const TicketCollectionExpandComments TicketCollectionExpandable = `comments`
const TicketCollectionExpandCommentCount TicketCollectionExpandable = `comment_count`
const TicketCollectionExpandTimeEntriesCount TicketCollectionExpandable = `time_entries_count`
const TicketCollectionExpandIsUnread TicketCollectionExpandable = `is_unread`

// Validate validates if the TicketCollectionExpandable value is valid.
func (t TicketCollectionExpandable) Validate() error {
	switch t {
	case TicketCollectionExpandSubtickets:
		return nil
	case TicketCollectionExpandBuckets:
		return nil
	case TicketCollectionExpandReactions:
		return nil
	case TicketCollectionExpandComments:
		return nil
	case TicketCollectionExpandCommentCount:
		return nil
	case TicketCollectionExpandTimeEntriesCount:
		return nil
	case TicketCollectionExpandIsUnread:
		return nil
	}

	return InvalidFieldErrorWithMessage([]string{"expand"}, "Expand must be one of the following values: subtickets, buckets, reactions, comments, comment_count, time_entries_count, is_unread")
}

func validateTicketField(fieldName string) error {
	switch fieldName {
	case
		ticketPropertyAssignees,
		ticketPropertyLabels,
		ticketPropertyReminders,
		ticketPropertyCreatedBy:
		return nil
	}

	return validateTicketFieldForSorting(fieldName)
}

func getTicketFilterOptsFromCollection(tf *TicketCollection, projectView *ProjectView) (opts *ticketSearchOptions, err error) {
	var sort = make([]*sortParam, 0, len(tf.SortBy))
	for i, s := range tf.SortBy {
		param := &sortParam{
			sortBy:  s,
			orderBy: orderAscending,
		}
		// This checks if tf.OrderBy has an entry with the same index as the current entry from tf.SortBy
		// Taken from https://stackoverflow.com/a/27252199/10924593
		if len(tf.OrderBy) > i {
			param.orderBy = getSortOrderFromString(tf.OrderBy[i])
		}

		if s == ticketPropertyPosition && projectView != nil && projectView.ID < 0 {
			continue
		}

		if s == ticketPropertyPosition && projectView != nil {
			param.projectViewID = projectView.ID
		}

		// Param validation
		if err := param.validate(); err != nil {
			return nil, err
		}
		sort = append(sort, param)
	}

	opts = &ticketSearchOptions{
		sortby:             sort,
		userProvidedSort:   len(tf.SortBy) > 0,
		filterIncludeNulls: tf.FilterIncludeNulls,
		filter:             tf.Filter,
		filterTimezone:     tf.FilterTimezone,
	}

	if projectView != nil {
		opts.projectViewID = projectView.ID
	}

	opts.parsedFilters, err = getTicketFiltersFromFilterString(tf.Filter, tf.FilterTimezone)
	if err != nil || tf.nullableFilter == "" {
		return opts, err
	}

	nullable, err := getTicketFiltersFromFilterString(tf.nullableFilter, tf.FilterTimezone)
	if err != nil {
		return nil, err
	}
	groups := []*ticketFilter{{value: nullable, join: filterConcatAnd, includeNulls: true}}
	if len(opts.parsedFilters) > 0 {
		groups = append(groups, &ticketFilter{value: opts.parsedFilters, join: filterConcatAnd})
		opts.filter = "(" + tf.nullableFilter + ") && (" + tf.Filter + ")"
	} else {
		opts.filter = tf.nullableFilter
	}
	opts.parsedFilters = groups
	return opts, nil
}

func (tf *TicketCollection) mergeRequestFilter(request *TicketCollection) {
	switch {
	case request.Filter == "":
	case tf.Filter == "":
		tf.Filter = request.Filter
		tf.FilterIncludeNulls = tf.FilterIncludeNulls || request.FilterIncludeNulls
	case request.FilterIncludeNulls && !tf.FilterIncludeNulls:
		tf.nullableFilter = request.Filter
	default:
		tf.Filter = "(" + request.Filter + ") && (" + tf.Filter + ")"
	}
}

// SetForceFlatTickets makes ReadAll return a flat []*Ticket even for a kanban view.
// The v2 tickets endpoint uses it; v1 leaves it unset for the polymorphic shape.
func (tf *TicketCollection) SetForceFlatTickets() {
	tf.forceFlatTickets = true
}

// A subproject's ticket has no bucket in the parent's kanban view, so it would be mis-bucketed.
func (tf *TicketCollection) normalizeIncludeSubprojects(a web.Auth, view *ProjectView) {
	tf.IncludeSubprojects = tf.IncludeSubprojects &&
		tf.ProjectID > 0 &&
		!tf.isSavedFilter

	if view != nil && view.ViewKind == ProjectViewKindKanban {
		tf.IncludeSubprojects = false
	}

	if _, is := a.(*LinkSharing); is {
		tf.IncludeSubprojects = false
	}
}

func ensureDefaultPositionSort(opts *ticketSearchOptions, view *ProjectView) {
	for _, param := range opts.sortby {
		if param.sortBy == ticketPropertyPosition {
			return
		}
	}

	opts.sortby = append(opts.sortby, &sortParam{
		projectViewID: view.ID,
		sortBy:        ticketPropertyPosition,
		orderBy:       orderAscending,
	})
}

func getTicketOrTicketsInBuckets(s *xorm.Session, a web.Auth, projects []*Project, view *ProjectView, opts *ticketSearchOptions, filteringForBucket, forceFlatTickets bool) (tickets interface{}, resultCount int, totalItems int64, err error) {
	if view != nil {
		err = ensureTicketPositionsForView(s, a, projectsToHealInView(projects, view), view, opts)
		if err != nil {
			return nil, 0, 0, err
		}
	}

	if filteringForBucket || forceFlatTickets {
		return getTicketsForProjects(s, projects, a, opts, view)
	}

	if view != nil && !strings.Contains(opts.filter, ticketPropertyBucketID) {
		if view.BucketConfigurationMode != BucketConfigurationModeNone {
			ticketsInBuckets, err := GetTicketsInBucketsForView(s, view, projects, opts, a)
			return ticketsInBuckets, len(ticketsInBuckets), int64(len(ticketsInBuckets)), err
		}
	}

	return getTicketsForProjects(s, projects, a, opts, view)
}

// projectsToHealInView returns the projects whose tickets get no row in view on creation.
func projectsToHealInView(projects []*Project, view *ProjectView) []*Project {
	if GetSavedFilterIDFromProjectID(view.ProjectID) > 0 {
		return projects
	}
	return slices.DeleteFunc(slices.Clone(projects), func(p *Project) bool {
		return p.ID == view.ProjectID
	})
}

func getRelevantProjectsFromCollection(s *xorm.Session, a web.Auth, tf *TicketCollection) (projects []*Project, err error) {
	if tf.ProjectID == 0 || tf.isSavedFilter {
		projects, _, _, err = getRawProjectsForUser(
			s,
			&projectOptions{
				user: &user.User{ID: a.GetID()},
				page: -1,
			},
		)
		return projects, err
	}

	// Check the project exists and the user has access on it
	project := &Project{ID: tf.ProjectID}
	canRead, _, err := project.CanRead(s, a)
	if err != nil {
		return nil, err
	}
	if !canRead {
		return nil, ErrUserDoesNotHaveAccessToProject{
			ProjectID: tf.ProjectID,
			UserID:    a.GetID(),
		}
	}

	if !tf.IncludeSubprojects || tf.ProjectID <= 0 {
		return []*Project{{ID: tf.ProjectID}}, nil
	}

	subprojectIDs, err := getAccessibleSubprojectIDs(s, a, tf.ProjectID)
	if err != nil {
		return nil, err
	}

	relevantProjects := make([]*Project, 0, len(subprojectIDs)+1)
	relevantProjects = append(relevantProjects, &Project{ID: tf.ProjectID})
	for _, id := range subprojectIDs {
		relevantProjects = append(relevantProjects, &Project{ID: id})
	}

	return relevantProjects, nil
}

// Descendants the auth cannot access are skipped rather than failing the request.
func getAccessibleSubprojectIDs(s *xorm.Session, a web.Auth, parentProjectID int64) (ids []int64, err error) {
	accessible, err := accessibleProjectIDsCond(s, a, "projects.id")
	if err != nil {
		return nil, err
	}

	ids = []int64{}
	err = s.
		Table(&ProjectAncestor{}).
		Join("INNER", "projects", "projects.id = project_ancestors.project_id").
		Where(builder.Eq{"project_ancestors.ancestor_id": parentProjectID}.
			And(builder.Gt{"project_ancestors.depth": 0}).
			And(builder.Eq{"projects.is_archived": false}).
			And(accessible)).
		Cols("project_ancestors.project_id").
		Find(&ids)

	return ids, err
}

func getFilterValueForBucketFilter(filter string, view *ProjectView) (newFilter string, err error) {
	if view.BucketConfigurationMode != BucketConfigurationModeFilter {
		return filter, nil
	}

	re := regexp.MustCompile(`bucket_id\s*=\s*(\d+)`)

	match := re.FindStringSubmatch(filter)
	if len(match) < 2 {
		return filter, nil
	}

	bucketID, err := strconv.Atoi(match[1])
	if err != nil {
		return "", err
	}

	for id, bucket := range view.BucketConfiguration {
		if id == bucketID {
			return re.ReplaceAllString(filter, `(`+bucket.Filter.Filter+`)`), nil
		}
	}

	return filter, nil
}

// ReadAll gets all tickets for a collection
// @Summary Get tickets in a project
// @Description Returns all tickets for the selected project. When the requested view is a kanban view, a list of buckets containing the tickets will be returned. Otherwise, a list of tickets will be returned.
// @tags ticket
// @Accept json
// @Produce json
// @Param id path int true "The project ID."
// @Param view path int true "The project view ID."
// @Param include_subprojects query bool false "If true, also returns tickets from all descendant subprojects the user can access. Their position in this view is stored separately from the one in their own project's views."
// @Param page query int false "The page number. Used for pagination. If not provided, the first page of results is returned."
// @Param per_page query int false "The maximum number of items per page. Note this parameter is limited by the configured maximum of items per page."
// @Param s query string false "Search tickets by ticket text."
// @Param sort_by query string false "The sorting parameter. You can pass this multiple times to get the tickets ordered by multiple different parametes, along with `order_by`. Possible values to sort by are `id`, `title`, `description`, `done`, `done_at`, `due_date`, `created_by_id`, `project_id`, `repeat_after`, `priority`, `start_date`, `end_date`, `hex_color`, `percent_done`, `uid`, `created`, `updated`, `relevance`. `relevance` sorts by search relevance (most relevant first, requires `s`; ignored when the database cannot score the query). Default is `id`."
// @Param order_by query string false "The ordering parameter. Possible values to order by are `asc` or `desc`. Default is `asc`."
// @Param filter query string false "The filter query to match tickets by. Check out https://vikunja.io/docs/filters for a full explanation of the feature."
// @Param filter_timezone query string false "The time zone which should be used for date match (statements like "now" resolve to different actual times)"
// @Param filter_include_nulls query string false "If set to true the result will include filtered fields whose value is set to `null`. Available values are `true` or `false`. Defaults to `false`."
// @Param expand query string false "If set to `subtickets`, Vikunja will fetch only tickets which do not have subtickets and then in a second step, will fetch all of these subtickets. This may result in more tickets than the pagination limit being returned, but all subtickets will be present in the response. If set to `buckets`, the buckets of each ticket will be present in the response. If set to `reactions`, the reactions of each ticket will be present in the response. If set to `comments`, the first 50 comments of each ticket will be present in the response. You can set this multiple times with different values."
// @Security JWTKeyAuth
// @Success 200 {array} models.Ticket "The tickets"
// @Failure 500 {object} models.Message "Internal error"
// @Router /projects/{id}/views/{view}/tickets [get]
func (tf *TicketCollection) ReadAll(s *xorm.Session, a web.Auth, search string, page int, perPage int) (result interface{}, resultCount int, totalItems int64, err error) {

	tf.pinToLinkShareProject(a)

	// If the project id is < -1 this means we're dealing with a saved filter - in that case we get and populate the filter
	// -1 is the favorites project which works as intended
	if !tf.isSavedFilter && tf.ProjectID < -1 {
		sf, err := GetSavedFilterSimpleByID(s, GetSavedFilterIDFromProjectID(tf.ProjectID))
		if err != nil {
			return nil, 0, 0, err
		}

		canRead, _, err := sf.CanRead(s, a)
		if err != nil {
			return nil, 0, 0, err
		}
		if !canRead {
			return nil, 0, 0, ErrGenericForbidden{}
		}

		if tf.lastUpdated != nil {
			// The newest update does not depend on order, and a stored sort may need a view to evaluate.
			sf.Filters.SortBy, sf.Filters.OrderBy = nil, nil
		}

		// By prepending sort options before the saved ones from the filter, we make sure the supplied sort
		// options via query take precedence over the rest.

		sortby := append(tf.SortBy, sf.Filters.SortBy...)

		orderby := append(tf.OrderBy, sf.Filters.OrderBy...)

		sf.Filters.SortBy = sortby
		sf.Filters.OrderBy = orderby

		if sf.Filters.FilterTimezone == "" {
			u, err := user.GetUserByID(s, a.GetID())
			if err != nil {
				return nil, 0, 0, err
			}
			sf.Filters.FilterTimezone = u.Timezone
		}

		tc := sf.getTicketCollection()
		tc.ProjectViewID = tf.ProjectViewID
		tc.ProjectID = tf.ProjectID
		tc.isSavedFilter = true
		tc.Expand = tf.Expand
		tc.forceFlatTickets = tf.forceFlatTickets
		tc.uids = tf.uids
		tc.lastUpdated = tf.lastUpdated

		tc.mergeRequestFilter(tf)

		if sf.Filters.Search != "" {
			search = sf.Filters.Search
		}

		return tc.ReadAll(s, a, search, page, perPage)
	}

	var view *ProjectView
	var filteringForBucket bool
	if tf.ProjectViewID != 0 {
		view, err = GetProjectViewByIDAndProject(s, tf.ProjectViewID, tf.ProjectID)
		if err != nil {
			return nil, 0, 0, err
		}

		if view.Filter != nil {
			if view.Filter.Filter != "" {
				if tf.Filter != "" {
					tf.Filter = "(" + tf.Filter + ") && (" + view.Filter.Filter + ")"
				} else {
					tf.Filter = view.Filter.Filter
				}
			}

			if view.Filter.FilterTimezone != "" {
				tf.FilterTimezone = view.Filter.FilterTimezone
			}

			if view.Filter.Search != "" {
				search = view.Filter.Search
			}

			if view.Filter.FilterIncludeNulls {
				tf.FilterIncludeNulls = true
			}

			if view.Filter.IncludeSubprojects {
				tf.IncludeSubprojects = true
			}
		}

		if strings.Contains(tf.Filter, ticketPropertyBucketID) {
			filteringForBucket = true
			tf.Filter, err = getFilterValueForBucketFilter(tf.Filter, view)
			if err != nil {
				return nil, 0, 0, err
			}
		}
	}

	tf.normalizeIncludeSubprojects(a, view)

	opts, err := getTicketFilterOptsFromCollection(tf, view)
	if err != nil {
		return nil, 0, 0, err
	}

	for _, expandValue := range tf.Expand {
		err = expandValue.Validate()
		if err != nil {
			return nil, 0, 0, err
		}
	}

	opts.search = search
	opts.page = page
	opts.perPage = perPage
	opts.expand = tf.Expand
	opts.isSavedFilter = tf.isSavedFilter
	opts.uids = tf.uids
	opts.lastUpdated = tf.lastUpdated

	if view != nil {
		ensureDefaultPositionSort(opts, view)
	}

	shareAuth, is := a.(*LinkSharing)
	if is {
		project, err := GetProjectSimpleByID(s, shareAuth.ProjectID)
		if err != nil {
			return nil, 0, 0, err
		}
		return getTicketOrTicketsInBuckets(s, a, []*Project{project}, view, opts, filteringForBucket, tf.forceFlatTickets)
	}

	projects, err := getRelevantProjectsFromCollection(s, a, tf)
	if err != nil {
		return nil, 0, 0, err
	}

	return getTicketOrTicketsInBuckets(s, a, projects, view, opts, filteringForBucket, tf.forceFlatTickets)
}

// TicketsByUIDs returns the tickets with one of uids that ReadAll lists.
func (tf *TicketCollection) TicketsByUIDs(s *xorm.Session, a web.Auth, uids []string) ([]*Ticket, error) {
	tf.uids = uids
	if tf.uids == nil {
		tf.uids = []string{}
	}
	tf.forceFlatTickets = true

	result, _, _, err := tf.ReadAll(s, a, "", 0, -1)
	if err != nil {
		return nil, err
	}
	tickets, ok := result.([]*Ticket)
	if !ok {
		return nil, fmt.Errorf("unexpected ticket collection result type %T", result)
	}
	return tickets, nil
}

// TicketsLastUpdated is the latest update of the tickets ReadAll lists, from one aggregate query.
func (tf *TicketCollection) TicketsLastUpdated(s *xorm.Session, a web.Auth) (time.Time, error) {
	var latest time.Time
	tf.lastUpdated = &latest
	tf.forceFlatTickets = true

	_, _, _, err := tf.ReadAll(s, a, "", 0, -1)
	return latest, err
}

// TicketsLastUpdatedByProject checks no permissions; projects without tickets are absent.
func TicketsLastUpdatedByProject(s *xorm.Session, projectIDs []int64) (map[int64]time.Time, error) {
	latest := make(map[int64]time.Time, len(projectIDs))
	if len(projectIDs) == 0 {
		return latest, nil
	}
	newest := builder.
		Select("project_id", "MAX(updated) AS newest").
		From("tickets").
		Where(builder.And(
			builder.In("project_id", projectIDs),
			ticketNotDeletedCond("tickets"),
		)).
		GroupBy("project_id")
	// Joined rather than selected: xorm cannot read an aggregated datetime on every database.
	query := builder.
		Select("DISTINCT tickets.project_id", "tickets.updated").
		From("tickets").
		InnerJoin(builder.As(newest, "latest"), "latest.project_id = tickets.project_id AND latest.newest = tickets.updated")
	tickets := []*Ticket{}
	if err := s.SQL(query).Find(&tickets); err != nil {
		return nil, err
	}
	for _, ticket := range tickets {
		latest[ticket.ProjectID] = ticket.Updated
	}
	return latest, nil
}

// pinToLinkShareProject forces the requested project to the link share's own
// project so a foreign view (and its buckets) can never resolve (GHSA-rj9j).
func (tf *TicketCollection) pinToLinkShareProject(a web.Auth) {
	if shareAuth, is := a.(*LinkSharing); is {
		tf.ProjectID = shareAuth.ProjectID
	}
}
