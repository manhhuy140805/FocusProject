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

package apiv2

import (
	"context"
	"fmt"
	"net/http"

	"code.vikunja.io/api/pkg/models"
	"code.vikunja.io/api/pkg/web/handler"

	"github.com/danielgtaylor/huma/v2"
)

const ticketListFilterDoc = "Filtering, sorting and search apply to every variant. See https://vikunja.io/docs/filters for the filter language."

type ticketListBody struct {
	Body Paginated[*models.Ticket]
}

// bucketsWithTicketsBody is the buckets-with-tickets response. It is not paginated:
// the view's bucket configuration bounds how many tickets each bucket carries, so
// page/per_page don't apply and total is simply the number of buckets.
type bucketsWithTicketsBody struct {
	Body struct {
		Items []*models.Bucket `json:"items"`
		Total int64            `json:"total" doc:"The number of buckets returned."`
	}
}

// TicketListQueryParams is the shared filter/sort/search/expand query block for
// every ticket-list variant. It must stay EXPORTED: Huma promotes an anonymous
// embed's params only when the embed field is itself exported, and an embed
// field is exported iff its type name is (a lowercase type name silently drops
// all of its params from binding and the spec).
//
// The three input structs below embed it but keep their path params inline:
// Huma lists every path:"" field regardless of the route template, so a shared
// project/view field would leak onto a narrower route as a phantom path param.
// ticketListViewInput is shared by both view-scoped endpoints.
type TicketListQueryParams struct {
	ListParams
	Filter             string   `query:"filter" doc:"Filter query to match tickets by, e.g. \"done = false && due_date < now+7d\". Combine conditions with && or || (not and/or) and group them with parentheses. Operators: =, !=, >, >=, <, <=, like, in, not in. See https://vikunja.io/docs/filters."`
	FilterTimezone     string   `query:"filter_timezone" doc:"Timezone used to resolve relative date filters like \"now\"."`
	FilterIncludeNulls bool     `query:"filter_include_nulls" doc:"If true, also include tickets whose filtered field is null."`
	IncludeSubprojects bool     `query:"include_subprojects" doc:"If true, also returns tickets from all descendant subprojects the user can access. Ignored outside a concrete project, in kanban views and for link shares. Their position in this view is stored separately from the one in their own project's views."`
	SortBy             []string `query:"sort_by,explode" doc:"Fields to sort by (e.g. done, priority). Repeatable; pair positionally with order_by. The special value relevance sorts by search relevance (most relevant first, requires s; ignored when the database cannot score the query)."`
	OrderBy            []string `query:"order_by,explode" doc:"Sort order per sort_by field, asc or desc. Repeatable; defaults to asc."`
	Expand             []string `query:"expand,explode" enum:"subtickets,buckets,reactions,comments,comment_count,time_entries_count,is_unread" doc:"Embed extra, more expensive data per ticket. Repeatable."`
	Format             string   `query:"format" enum:"html,markdown" doc:"How rich-text fields are exchanged. See the API description."`
}

type ticketListAllInput struct {
	TicketListQueryParams
}

type ticketListProjectInput struct {
	ProjectID int64 `path:"project" doc:"The numeric id of the project."`
	TicketListQueryParams
}

type ticketListViewInput struct {
	ProjectID int64 `path:"project" doc:"The numeric id of the project."`
	ViewID    int64 `path:"view" doc:"The numeric id of the project view."`
	TicketListQueryParams
}

// ticketListFilters is the bound query carried into the shared collection builder.
// The three input structs convert into it so the collection logic lives once.
type ticketListFilters struct {
	Q                  string
	Filter             string
	FilterTimezone     string
	FilterIncludeNulls bool
	IncludeSubprojects bool
	SortBy             []string
	OrderBy            []string
	Expand             []string
}

func (in TicketListQueryParams) filters() ticketListFilters {
	return ticketListFilters{in.Q, in.Filter, in.FilterTimezone, in.FilterIncludeNulls, in.IncludeSubprojects, in.SortBy, in.OrderBy, in.Expand}
}

// collection turns the bound query into a TicketCollection. The search term
// arrives as `q` but reaches the model through DoReadAll's search argument, not
// the collection's Search field. forceFlat keeps a kanban view path returning
// flat tickets; the buckets endpoint leaves it false for the polymorphic shape.
func (f ticketListFilters) collection(projectID, viewID int64, forceFlat bool) (*models.TicketCollection, error) {
	expand, err := parseTicketExpand(f.Expand)
	if err != nil {
		return nil, translateDomainError(err)
	}
	tc := &models.TicketCollection{
		ProjectID:          projectID,
		ProjectViewID:      viewID,
		Filter:             f.Filter,
		FilterTimezone:     f.FilterTimezone,
		FilterIncludeNulls: f.FilterIncludeNulls,
		IncludeSubprojects: f.IncludeSubprojects,
		SortBy:             f.SortBy,
		OrderBy:            f.OrderBy,
		Expand:             expand,
	}
	if forceFlat {
		tc.SetForceFlatTickets()
	}
	return tc, nil
}

func RegisterTicketCollectionRoutes(api huma.API) {
	tags := []string{"tickets"}

	Register(api, huma.Operation{
		OperationID: "tickets-list",
		Summary:     "List tickets across all projects",
		Description: "Returns the tickets the authenticated user can see across every project they have access to, paginated and flat. " + ticketListFilterDoc,
		Method:      http.MethodGet,
		Path:        "/tickets",
		Tags:        tags,
	}, ticketsListAll)

	Register(api, huma.Operation{
		OperationID: "project-tickets-list",
		Summary:     "List tickets in a project",
		Description: "Returns the tickets in a project, paginated and flat. Requires read access to the project. " + ticketListFilterDoc,
		Method:      http.MethodGet,
		Path:        "/projects/{project}/tickets",
		Tags:        tags,
	}, projectTicketsList)

	Register(api, huma.Operation{
		OperationID: "project-view-tickets-list",
		Summary:     "List tickets in a project view",
		Description: "Returns the tickets in a project view, paginated and flat. The view's own filter, sort and search are applied on top of the query. Always returns flat tickets, even for a kanban view — use the buckets endpoint to get tickets grouped by bucket. " + ticketListFilterDoc,
		Method:      http.MethodGet,
		Path:        "/projects/{project}/views/{view}/tickets",
		Tags:        tags,
	}, projectViewTicketsList)

	Register(api, huma.Operation{
		OperationID: "project-view-buckets-tickets-list",
		Summary:     "List a kanban view's buckets with their tickets",
		Description: "Returns the buckets of a project's kanban view, each populated with the tickets in it. Requires read access to the project. Not paginated: the number and size of buckets follow the view's bucket configuration, so page/per_page do not apply. " + ticketListFilterDoc,
		Method:      http.MethodGet,
		Path:        "/projects/{project}/views/{view}/buckets/tickets",
		Tags:        tags,
	}, projectViewBucketsTicketsList)
}

func init() { AddRouteRegistrar(RegisterTicketCollectionRoutes) }

func ticketsListAll(ctx context.Context, in *ticketListAllInput) (*ticketListBody, error) {
	return readFlatTickets(ctx, in.filters(), in.Page, in.PerPage, 0, 0)
}

func projectTicketsList(ctx context.Context, in *ticketListProjectInput) (*ticketListBody, error) {
	return readFlatTickets(ctx, in.filters(), in.Page, in.PerPage, in.ProjectID, 0)
}

func projectViewTicketsList(ctx context.Context, in *ticketListViewInput) (*ticketListBody, error) {
	return readFlatTickets(ctx, in.filters(), in.Page, in.PerPage, in.ProjectID, in.ViewID)
}

// readFlatTickets runs DoReadAll for a flat-ticket endpoint and unwraps the result.
// The model authorizes (project/view CanRead) inside ReadAll, so there's no
// Can* call here.
func readFlatTickets(ctx context.Context, f ticketListFilters, page, perPage int, projectID, viewID int64) (*ticketListBody, error) {
	a, err := authFromCtx(ctx)
	if err != nil {
		return nil, err
	}
	tc, err := f.collection(projectID, viewID, true)
	if err != nil {
		return nil, err
	}
	result, _, total, err := handler.DoReadAll(ctx, tc, a, f.Q, page, perPage)
	if err != nil {
		return nil, translateDomainError(err)
	}
	tickets, ok := result.([]*models.Ticket)
	if !ok {
		return nil, fmt.Errorf("ticketCollection.ReadAll returned unexpected type %T (expected []*models.Ticket)", result)
	}
	convertTicketsToMarkdown(ctx, tickets...)
	return &ticketListBody{Body: NewPaginated(tickets, total, page, perPage)}, nil
}

func projectViewBucketsTicketsList(ctx context.Context, in *ticketListViewInput) (*bucketsWithTicketsBody, error) {
	a, err := authFromCtx(ctx)
	if err != nil {
		return nil, err
	}
	f := in.filters()
	tc, err := f.collection(in.ProjectID, in.ViewID, false)
	if err != nil {
		return nil, err
	}
	result, _, total, err := handler.DoReadAll(ctx, tc, a, f.Q, in.Page, in.PerPage)
	if err != nil {
		return nil, translateDomainError(err)
	}
	buckets, ok := result.([]*models.Bucket)
	if !ok {
		// ReadAll only yields []*Bucket from the kanban branch; a flat []*Ticket
		// here means the view has no bucket configuration, so there are no
		// buckets to return. That's a client error, not a 500.
		if _, isTickets := result.([]*models.Ticket); isTickets {
			return nil, huma.Error400BadRequest("this view has no buckets; use the tickets endpoint for non-kanban views")
		}
		return nil, fmt.Errorf("ticketCollection.ReadAll returned unexpected type %T (expected []*models.Bucket)", result)
	}
	var bucketTickets []*models.Ticket
	for _, bucket := range buckets {
		bucketTickets = append(bucketTickets, bucket.Tickets...)
	}
	convertTicketsToMarkdown(ctx, bucketTickets...)
	out := &bucketsWithTicketsBody{}
	out.Body.Items = buckets
	out.Body.Total = total
	return out, nil
}
