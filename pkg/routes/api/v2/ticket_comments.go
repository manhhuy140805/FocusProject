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

	"code.vikunja.io/api/pkg/config"
	"code.vikunja.io/api/pkg/models"
	"code.vikunja.io/api/pkg/web/handler"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/conditional"
)

type ticketCommentListBody struct {
	Body Paginated[*models.TicketComment]
}

// RegisterTicketCommentRoutes wires the nested TicketComment CRUD onto the Huma API.
//
// The feature gate is checked here, not in the central wiring: the registrar
// runs at RegisterAll time after the config has loaded, so a disabled instance
// registers no comment routes at all.
func RegisterTicketCommentRoutes(api huma.API) {
	if !config.ServiceEnableTicketComments.GetBool() {
		return
	}

	tags := []string{"ticket_comments"}

	Register(api, huma.Operation{
		OperationID: "ticket-comments-list",
		Summary:     "List the comments of a ticket",
		Description: "Returns the comments of the given ticket, paginated. Requires read access to the ticket. Pass order_by=desc to sort newest-first (default is oldest-first).",
		Method:      http.MethodGet,
		Path:        "/tickets/{ticket}/comments",
		Tags:        tags,
	}, ticketCommentsList)

	Register(api, huma.Operation{
		OperationID: "ticket-comments-read",
		Summary:     "Get a single comment of a ticket",
		Description: "Returns one comment of a ticket. The comment must belong to the ticket in the path. Sends an ETag; pass it as If-None-Match on a later read to get a 304 Not Modified.",
		Method:      http.MethodGet,
		Path:        "/tickets/{ticket}/comments/{commentid}",
		Tags:        tags,
	}, ticketCommentsRead)

	Register(api, huma.Operation{
		OperationID: "ticket-comments-create",
		Summary:     "Create a comment on a ticket",
		Description: "Adds a comment to the given ticket. The parent ticket is taken from the URL, not the body, and the author is the authenticated user. Requires write access to the ticket.",
		Method:      http.MethodPost,
		Path:        "/tickets/{ticket}/comments",
		Tags:        tags,
	}, ticketCommentsCreate)

	Register(api, huma.Operation{
		OperationID: "ticket-comments-update",
		Summary:     "Update a comment of a ticket",
		Description: "Replaces a comment's text. The comment must belong to the ticket in the path, and only its author may update it. Use PATCH for a partial update.",
		Method:      http.MethodPut,
		Path:        "/tickets/{ticket}/comments/{commentid}",
		Tags:        tags,
	}, ticketCommentsUpdate)

	Register(api, huma.Operation{
		OperationID: "ticket-comments-delete",
		Summary:     "Delete a comment of a ticket",
		Description: "Deletes a comment of a ticket. The comment must belong to the ticket in the path, and only its author may delete it.",
		Method:      http.MethodDelete,
		Path:        "/tickets/{ticket}/comments/{commentid}",
		Tags:        tags,
	}, ticketCommentsDelete)
}

func init() { AddRouteRegistrar(RegisterTicketCommentRoutes) }

func ticketCommentsList(ctx context.Context, in *struct {
	TicketID int64  `path:"ticket"`
	OrderBy  string `query:"order_by" enum:"asc,desc" default:"asc" doc:"Sort order by creation time: 'asc' (oldest first, default) or 'desc' (newest first)."`
	Format   string `query:"format" enum:"html,markdown" doc:"How rich-text fields are exchanged. See the API description."`
	ListParams
}) (*ticketCommentListBody, error) {
	a, err := authFromCtx(ctx)
	if err != nil {
		return nil, err
	}
	result, _, total, err := handler.DoReadAll(ctx, &models.TicketComment{TicketID: in.TicketID, OrderBy: in.OrderBy}, a, in.Q, in.Page, in.PerPage)
	if err != nil {
		return nil, translateDomainError(err)
	}
	items, ok := result.([]*models.TicketComment)
	if !ok {
		return nil, fmt.Errorf("ticketComments.ReadAll returned unexpected type %T (expected []*models.TicketComment)", result)
	}
	for _, c := range items {
		convertToMarkdown(ctx, &c.Comment)
	}
	return &ticketCommentListBody{Body: NewPaginated(items, total, in.Page, in.PerPage)}, nil
}

type ticketCommentReadBody struct {
	models.TicketComment
	// Reports the parent ticket's permission, not the comment's: TicketComment.CanRead
	// delegates to Ticket.CanRead, but edit/delete also require being the author.
	MaxPermission models.Permission `json:"max_permission" readOnly:"true" doc:"The maximum permission the requesting user has on this comment's parent ticket (0=read, 1=read/write, 2=admin). Editing or deleting a comment also requires being its author, so this can over-state what the user may do to the comment."`
}

func ticketCommentsRead(ctx context.Context, in *struct {
	TicketID int64  `path:"ticket"`
	ID       int64  `path:"commentid"`
	Format   string `query:"format" enum:"html,markdown" doc:"How rich-text fields are exchanged. See the API description."`
	conditional.Params
}) (*singleReadBody[ticketCommentReadBody], error) {
	a, err := authFromCtx(ctx)
	if err != nil {
		return nil, err
	}
	// TicketID scopes the lookup to the parent ticket, guarding against reading a
	// comment of one ticket through another (IDOR).
	comment := &models.TicketComment{ID: in.ID, TicketID: in.TicketID}
	maxPermission, err := handler.DoReadOne(ctx, comment, a)
	if err != nil {
		return nil, translateDomainError(err)
	}
	body := &ticketCommentReadBody{TicketComment: *comment, MaxPermission: models.Permission(maxPermission)}
	convertToMarkdown(ctx, &body.Comment)
	return conditionalReadResponse(&in.Params, body, comment.Updated, maxPermission)
}

func ticketCommentsCreate(ctx context.Context, in *struct {
	TicketID int64  `path:"ticket"`
	Format   string `query:"format" enum:"html,markdown" doc:"How rich-text fields are exchanged. See the API description."`
	Body     models.TicketComment
}) (*singleBody[models.TicketComment], error) {
	a, err := authFromCtx(ctx)
	if err != nil {
		return nil, err
	}
	in.Body.TicketID = in.TicketID // URL wins over body
	if err := convertToHTML(ctx, &in.Body.Comment); err != nil {
		return nil, translateDomainError(err)
	}
	if err := handler.DoCreate(ctx, &in.Body, a); err != nil {
		return nil, translateDomainError(err)
	}
	convertToMarkdown(ctx, &in.Body.Comment)
	return &singleBody[models.TicketComment]{Body: &in.Body}, nil
}

// Body matches the read shape so AutoPatch's GET→PUT echo of max_permission validates.
func ticketCommentsUpdate(ctx context.Context, in *struct {
	TicketID int64  `path:"ticket"`
	ID       int64  `path:"commentid"`
	Format   string `query:"format" enum:"html,markdown" doc:"How rich-text fields are exchanged. See the API description."`
	Body     ticketCommentReadBody
}) (*singleBody[models.TicketComment], error) {
	a, err := authFromCtx(ctx)
	if err != nil {
		return nil, err
	}
	comment := &in.Body.TicketComment
	comment.ID = in.ID             // URL wins over body
	comment.TicketID = in.TicketID // parent from the path scopes the update
	if err := convertToHTML(ctx, &comment.Comment); err != nil {
		return nil, translateDomainError(err)
	}
	if err := handler.DoUpdate(ctx, comment, a); err != nil {
		return nil, translateDomainError(err)
	}
	convertToMarkdown(ctx, &comment.Comment)
	return &singleBody[models.TicketComment]{Body: comment}, nil
}

func ticketCommentsDelete(ctx context.Context, in *struct {
	TicketID int64 `path:"ticket"`
	ID       int64 `path:"commentid"`
}) (*emptyBody, error) {
	a, err := authFromCtx(ctx)
	if err != nil {
		return nil, err
	}
	if err := handler.DoDelete(ctx, &models.TicketComment{ID: in.ID, TicketID: in.TicketID}, a); err != nil {
		return nil, translateDomainError(err)
	}
	return &emptyBody{}, nil
}
