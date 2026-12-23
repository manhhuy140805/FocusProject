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
	"net/http"
	"net/url"
	"strconv"

	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/models"
	"code.vikunja.io/api/pkg/modules/humabridge"
	"code.vikunja.io/api/pkg/web"
	"code.vikunja.io/api/pkg/web/handler"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/conditional"
)

// expandDoc lists the accepted expand values; shared between the by-id and
// by-index operations so the docs stay in sync.
const expandDoc = "Embed extra, more expensive data in each ticket. Repeatable. One of: subtickets, buckets, reactions, comments, comment_count, time_entries_count, is_unread. Expanding can return more tickets than the page limit (subtickets) and inflate the response."

// parseTicketExpand turns the raw `expand` query values into validated
// TicketCollectionExpandable entries. Kept package-level for the TicketCollection
// list endpoint, which accepts the same option. An invalid value returns the
// model's own validation error, which translateDomainError maps to 422.
func parseTicketExpand(raw []string) ([]models.TicketCollectionExpandable, error) {
	if len(raw) == 0 {
		return nil, nil
	}
	expand := make([]models.TicketCollectionExpandable, 0, len(raw))
	for _, e := range raw {
		v := models.TicketCollectionExpandable(e)
		if err := v.Validate(); err != nil {
			return nil, err
		}
		expand = append(expand, v)
	}
	return expand, nil
}

// RegisterTicketRoutes wires Ticket CRUD onto the Huma API. The list lives on
// TicketCollection, not here.
func RegisterTicketRoutes(api huma.API) {
	tags := []string{"tickets"}

	Register(api, huma.Operation{
		OperationID: "tickets-read",
		Summary:     "Get a ticket",
		Description: "Returns a single ticket by its numeric id. Sends an ETag; pass it as If-None-Match on a later read to get a 304 Not Modified. " + expandDoc,
		Method:      "GET",
		Path:        "/tickets/{ticket}",
		Tags:        tags,
	}, ticketsRead)

	Register(api, huma.Operation{
		OperationID: "tickets-read-by-index",
		Summary:     "Get a ticket by its project index",
		Description: "Returns a single ticket addressed by its per-project index. Historical addresses redirect. The {project} segment accepts either a numeric project id or a textual project identifier (e.g. \"PROJ\"); a value made solely of digits is always treated as an id. " + expandDoc,
		Method:      "GET",
		Path:        "/projects/{project}/tickets/by-index/{index}",
		Tags:        tags,
		Responses: map[string]*huma.Response{
			"default": defaultErrorResponse(api),
			"307": {
				Description: "Historical address; Location holds the ticket's current one.",
				Headers: map[string]*huma.Param{
					"Location": {
						Description: "Current v2 by-index address, query string preserved.",
						Schema:      &huma.Schema{Type: huma.TypeString, Format: "uri-reference"},
					},
					"Cache-Control": {
						Description: "no-store",
						Schema:      &huma.Schema{Type: huma.TypeString},
					},
				},
			},
		},
	}, ticketsReadByIndex)

	Register(api, huma.Operation{
		OperationID: "tickets-create",
		Summary:     "Create a ticket",
		Description: "Creates a ticket in the project from the URL. The authenticated user needs write access to that project and becomes the ticket's creator.",
		Method:      "POST",
		Path:        "/projects/{project}/tickets",
		Tags:        tags,
	}, ticketsCreate)

	Register(api, huma.Operation{
		OperationID: "tickets-update",
		Summary:     "Update a ticket",
		Description: "Replaces all of a ticket's fields; requires write access. Setting project_id to a different project moves the ticket and also requires write access to the target project. Use PATCH for a partial update.",
		Method:      "PUT",
		Path:        "/tickets/{ticket}",
		Tags:        tags,
	}, ticketsUpdate)

	Register(api, huma.Operation{
		OperationID: "tickets-delete",
		Summary:     "Delete a ticket",
		Description: "Moves a ticket to the trash. Requires write access to its project. Trashed tickets can be restored for 30 days before they are deleted permanently.",
		Method:      "DELETE",
		Path:        "/tickets/{ticket}",
		Tags:        tags,
	}, ticketsDelete)
}

func init() { AddRouteRegistrar(RegisterTicketRoutes) }

type ticketReadOneBody struct {
	models.Ticket
	MaxPermission models.Permission `json:"max_permission" readOnly:"true" doc:"The maximum permission the requesting user has on this ticket (0=read, 1=read/write, 2=admin)."`
}

func ticketsRead(ctx context.Context, in *struct {
	ID     int64    `path:"ticket" doc:"The numeric id of the ticket."`
	Expand []string `query:"expand,explode" enum:"subtickets,buckets,reactions,comments,comment_count,time_entries_count,is_unread" doc:"Embed extra data per ticket. Repeatable."`
	Format string   `query:"format" enum:"html,markdown" doc:"How rich-text fields are exchanged. See the API description."`
	conditional.Params
}) (*singleReadBody[ticketReadOneBody], error) {
	a, err := authFromCtx(ctx)
	if err != nil {
		return nil, err
	}
	expand, err := parseTicketExpand(in.Expand)
	if err != nil {
		return nil, translateDomainError(err)
	}
	ticket := &models.Ticket{ID: in.ID, Expand: expand}
	maxPermission, err := handler.DoReadOne(ctx, ticket, a)
	if err != nil {
		return nil, translateDomainError(err)
	}
	body := &ticketReadOneBody{Ticket: *ticket, MaxPermission: models.Permission(maxPermission)}
	convertTicketsToMarkdown(ctx, &body.Ticket)
	return conditionalReadResponse(&in.Params, body, ticket.Updated, maxPermission)
}

type ticketReadByIndexResponse struct {
	Status       int
	ETag         string  `header:"ETag"`
	Location     *string `header:"Location" hidden:"true"`
	CacheControl *string `header:"Cache-Control" hidden:"true"`
	Body         *ticketReadOneBody
}

func ticketsReadByIndex(ctx context.Context, in *struct {
	Project string   `path:"project" doc:"A numeric project id or a textual project identifier (e.g. \"PROJ\")."`
	Index   int64    `path:"index" doc:"The per-project ticket index."`
	Legacy  bool     `query:"legacy" doc:"Resolve historical ticket-code addresses: look up old-index aliases before the current index."`
	Expand  []string `query:"expand,explode" enum:"subtickets,buckets,reactions,comments,comment_count,time_entries_count,is_unread" doc:"Embed extra data per ticket. Repeatable."`
	Format  string   `query:"format" enum:"html,markdown" doc:"How rich-text fields are exchanged. See the API description."`
	conditional.Params
}) (*ticketReadByIndexResponse, error) {
	a, err := authFromCtx(ctx)
	if err != nil {
		return nil, err
	}
	expand, err := parseTicketExpand(in.Expand)
	if err != nil {
		return nil, translateDomainError(err)
	}
	projectID, err := resolveProjectIdentifier(a, in.Project)
	if err != nil {
		return nil, err
	}

	if in.Legacy {
		s := db.NewSession()
		ticketID, aliasErr := models.GetTicketIDByIndexAlias(s, projectID, in.Index)
		if aliasErr == nil {
			canReadProject, _, err := (&models.Project{ID: projectID}).CanRead(s, a)
			s.Close()
			if err != nil {
				return nil, translateDomainError(err)
			}
			if !canReadProject {
				return nil, errReadForbidden(a)
			}
			ticket := &models.Ticket{ID: ticketID, Expand: expand}
			maxPermission, err := handler.DoReadOne(ctx, ticket, a)
			if err != nil {
				return nil, translateDomainError(err)
			}
			body := &ticketReadOneBody{Ticket: *ticket, MaxPermission: models.Permission(maxPermission)}
			convertTicketsToMarkdown(ctx, &body.Ticket)
			response, err := conditionalReadResponse(&in.Params, body, ticket.Updated, maxPermission)
			if err != nil {
				return nil, err
			}
			return &ticketReadByIndexResponse{
				Status: http.StatusOK,
				ETag:   response.ETag,
				Body:   response.Body,
			}, nil
		}
		if !models.IsErrTicketDoesNotExist(aliasErr) {
			s.Close()
			return nil, translateDomainError(aliasErr)
		}
		s.Close()
	}

	ticket := &models.Ticket{ProjectID: projectID, Index: in.Index, Expand: expand}
	maxPermission, err := handler.DoReadOne(ctx, ticket, a)
	if err == nil {
		body := &ticketReadOneBody{Ticket: *ticket, MaxPermission: models.Permission(maxPermission)}
		convertTicketsToMarkdown(ctx, &body.Ticket)
		response, err := conditionalReadResponse(&in.Params, body, ticket.Updated, maxPermission)
		if err != nil {
			return nil, err
		}
		return &ticketReadByIndexResponse{
			Status: http.StatusOK,
			ETag:   response.ETag,
			Body:   response.Body,
		}, nil
	}
	if !models.IsErrTicketDoesNotExist(err) {
		return nil, translateDomainError(err)
	}

	s := db.NewSession()
	defer s.Close()

	// Otherwise 307/403 vs 404 lets callers probe retired indexes of projects they cannot read.
	canReadProject, _, err := (&models.Project{ID: projectID}).CanRead(s, a)
	if err != nil {
		return nil, translateDomainError(err)
	}
	if !canReadProject {
		return nil, errReadForbidden(a)
	}

	ticketID, err := models.GetTicketIDByIndexAlias(s, projectID, in.Index)
	if err != nil {
		return nil, translateDomainError(err)
	}

	ticket = &models.Ticket{ID: ticketID}
	canRead, _, err := ticket.CanRead(s, a)
	if err != nil {
		return nil, translateDomainError(err)
	}
	if !canRead {
		return nil, errReadForbidden(a)
	}

	location := &url.URL{
		Path: GroupPrefix + "/projects/" + strconv.FormatInt(ticket.ProjectID, 10) +
			"/tickets/by-index/" + strconv.FormatInt(ticket.Index, 10),
	}
	if ec := humabridge.EchoContextFrom(ctx); ec != nil {
		location.RawQuery = (*ec).Request().URL.RawQuery
	}
	locationValue := location.String()
	cacheControl := "no-store"
	return &ticketReadByIndexResponse{
		Status:       http.StatusTemporaryRedirect,
		Location:     &locationValue,
		CacheControl: &cacheControl,
	}, nil
}

func ticketsCreate(ctx context.Context, in *struct {
	Project int64  `path:"project" doc:"The numeric id of the project to create the ticket in."`
	Format  string `query:"format" enum:"html,markdown" doc:"How rich-text fields are exchanged. See the API description."`
	Body    models.Ticket
}) (*singleBody[models.Ticket], error) {
	a, err := authFromCtx(ctx)
	if err != nil {
		return nil, err
	}
	ticket := &in.Body
	ticket.ProjectID = in.Project // URL wins over body
	if err := convertToHTML(ctx, &ticket.Description); err != nil {
		return nil, translateDomainError(err)
	}
	if err := handler.DoCreate(ctx, ticket, a); err != nil {
		return nil, translateDomainError(err)
	}
	if err := addPositionsToTickets(ticket); err != nil {
		return nil, translateDomainError(err)
	}
	convertTicketsToMarkdown(ctx, ticket)
	return &singleBody[models.Ticket]{Body: ticket}, nil
}

func addPositionsToTickets(tickets ...*models.Ticket) error {
	s := db.NewSession()
	defer s.Close()
	return models.AddPositionsToTickets(s, tickets)
}

// Body matches the read shape so AutoPatch's GET→PUT echo of max_permission validates.
func ticketsUpdate(ctx context.Context, in *struct {
	ID     int64  `path:"ticket"`
	Format string `query:"format" enum:"html,markdown" doc:"How rich-text fields are exchanged. See the API description."`
	Body   ticketReadOneBody
}) (*singleBody[models.Ticket], error) {
	a, err := authFromCtx(ctx)
	if err != nil {
		return nil, err
	}
	ticket := &in.Body.Ticket
	ticket.ID = in.ID // URL wins over body
	if err := convertToHTML(ctx, &ticket.Description); err != nil {
		return nil, translateDomainError(err)
	}
	if err := handler.DoUpdate(ctx, ticket, a); err != nil {
		return nil, translateDomainError(err)
	}
	convertTicketsToMarkdown(ctx, ticket)
	return &singleBody[models.Ticket]{Body: ticket}, nil
}

func ticketsDelete(ctx context.Context, in *struct {
	ID int64 `path:"ticket"`
}) (*emptyBody, error) {
	a, err := authFromCtx(ctx)
	if err != nil {
		return nil, err
	}
	if err := handler.DoDelete(ctx, &models.Ticket{ID: in.ID}, a); err != nil {
		return nil, translateDomainError(err)
	}
	return &emptyBody{}, nil
}

// resolveProjectIdentifier turns the {project} path segment into a numeric
// project id. A pure-digit value is always an id (mirroring v1's
// ResolveProjectIdentifier middleware); anything else is looked up as a
// case-insensitive identifier among the projects a can read and 404s otherwise.
func resolveProjectIdentifier(a web.Auth, raw string) (int64, error) {
	if id, err := strconv.ParseInt(raw, 10, 64); err == nil {
		return id, nil
	}
	s := db.NewSession()
	defer s.Close()
	project, err := models.GetProjectSimpleByIdentifier(s, a, raw)
	if err != nil {
		return 0, translateDomainError(err)
	}
	return project.ID, nil
}
