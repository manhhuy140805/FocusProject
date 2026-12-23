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
	"code.vikunja.io/api/pkg/user"
	"code.vikunja.io/api/pkg/web/handler"

	"github.com/danielgtaylor/huma/v2"
)

// Assignees are returned as the assigned users, not the join rows:
// models.TicketAssginee.ReadAll yields []*user.User, so that's the element type.
type ticketAssigneeListBody struct {
	Body Paginated[*user.User]
}

// RegisterTicketAssigneeRoutes wires the nested TicketAssignee create/list/delete
// onto the Huma API. There is no read-one or update, so no max_permission body.
func RegisterTicketAssigneeRoutes(api huma.API) {
	tags := []string{"assignees"}

	Register(api, huma.Operation{
		OperationID: "ticket-assignees-list",
		Summary:     "List the assignees of a ticket",
		Description: "Returns the users assigned to the given ticket, paginated. Requires read access to the ticket. Pass q to filter assignees by username.",
		Method:      http.MethodGet,
		Path:        "/tickets/{ticket}/assignees",
		Tags:        tags,
	}, ticketAssigneesList)

	Register(api, huma.Operation{
		OperationID: "ticket-assignees-create",
		Summary:     "Assign a user to a ticket",
		Description: "Assigns a user to the given ticket. The parent ticket is taken from the URL; the assignee is named by user_id in the body. The assignee must have access to the ticket's project, and the caller needs write access to the ticket.",
		Method:      http.MethodPost,
		Path:        "/tickets/{ticket}/assignees",
		Tags:        tags,
	}, ticketAssigneesCreate)

	Register(api, huma.Operation{
		OperationID: "ticket-assignees-delete",
		Summary:     "Remove an assignee from a ticket",
		Description: "Un-assigns a user from the given ticket, identified by their user id in the path. Requires write access to the ticket.",
		Method:      http.MethodDelete,
		Path:        "/tickets/{ticket}/assignees/{user}",
		Tags:        tags,
	}, ticketAssigneesDelete)
}

func init() { AddRouteRegistrar(RegisterTicketAssigneeRoutes) }

func ticketAssigneesList(ctx context.Context, in *struct {
	TicketID int64 `path:"ticket"`
	ListParams
}) (*ticketAssigneeListBody, error) {
	a, err := authFromCtx(ctx)
	if err != nil {
		return nil, err
	}
	result, _, total, err := handler.DoReadAll(ctx, &models.TicketAssginee{TicketID: in.TicketID}, a, in.Q, in.Page, in.PerPage)
	if err != nil {
		return nil, translateDomainError(err)
	}
	items, ok := result.([]*user.User)
	if !ok {
		return nil, fmt.Errorf("ticketAssignees.ReadAll returned unexpected type %T (expected []*user.User)", result)
	}
	return &ticketAssigneeListBody{Body: NewPaginated(items, total, in.Page, in.PerPage)}, nil
}

func ticketAssigneesCreate(ctx context.Context, in *struct {
	TicketID int64 `path:"ticket"`
	Body     models.TicketAssginee
}) (*singleBody[models.TicketAssginee], error) {
	a, err := authFromCtx(ctx)
	if err != nil {
		return nil, err
	}
	in.Body.TicketID = in.TicketID // URL wins over body
	if err := handler.DoCreate(ctx, &in.Body, a); err != nil {
		return nil, translateDomainError(err)
	}
	return &singleBody[models.TicketAssginee]{Body: &in.Body}, nil
}

func ticketAssigneesDelete(ctx context.Context, in *struct {
	TicketID int64 `path:"ticket"`
	UserID   int64 `path:"user"`
}) (*emptyBody, error) {
	a, err := authFromCtx(ctx)
	if err != nil {
		return nil, err
	}
	if err := handler.DoDelete(ctx, &models.TicketAssginee{TicketID: in.TicketID, UserID: in.UserID}, a); err != nil {
		return nil, translateDomainError(err)
	}
	return &emptyBody{}, nil
}
