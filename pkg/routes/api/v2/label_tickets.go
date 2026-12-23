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

// Element type is *models.LabelWithTicketID because that's what
// models.LabelTicket.ReadAll returns; TicketID is json:"-", so the wire shape
// matches plain Label.
type labelTicketListBody struct {
	Body Paginated[*models.LabelWithTicketID]
}

// RegisterLabelTicketRoutes wires the nested labels-on-a-ticket routes onto the
// Huma API: list, attach and detach. There is no read-one or update — a
// label-ticket is just a relation, so it has no max_permission.
func RegisterLabelTicketRoutes(api huma.API) {
	tags := []string{"labels"}

	Register(api, huma.Operation{
		OperationID: "ticket-labels-list",
		Summary:     "List the labels on a ticket",
		Description: "Returns the labels attached to the given ticket, paginated. Requires read access to the ticket.",
		Method:      http.MethodGet,
		Path:        "/tickets/{ticket}/labels",
		Tags:        tags,
	}, labelTicketsList)

	Register(api, huma.Operation{
		OperationID: "ticket-labels-create",
		Summary:     "Add a label to a ticket",
		Description: "Attaches an existing label to the given ticket. Requires write access to the ticket and access to the label. Fails if the label is already on the ticket.",
		Method:      http.MethodPost,
		Path:        "/tickets/{ticket}/labels",
		Tags:        tags,
	}, labelTicketsCreate)

	Register(api, huma.Operation{
		OperationID: "ticket-labels-delete",
		Summary:     "Remove a label from a ticket",
		Description: "Detaches a label from the given ticket. Requires write access to the ticket.",
		Method:      http.MethodDelete,
		Path:        "/tickets/{ticket}/labels/{label}",
		Tags:        tags,
	}, labelTicketsDelete)
}

func init() { AddRouteRegistrar(RegisterLabelTicketRoutes) }

func labelTicketsList(ctx context.Context, in *struct {
	TicketID int64 `path:"ticket"`
	ListParams
}) (*labelTicketListBody, error) {
	a, err := authFromCtx(ctx)
	if err != nil {
		return nil, err
	}
	result, _, total, err := handler.DoReadAll(ctx, &models.LabelTicket{TicketID: in.TicketID}, a, in.Q, in.Page, in.PerPage)
	if err != nil {
		return nil, translateDomainError(err)
	}
	items, ok := result.([]*models.LabelWithTicketID)
	if !ok {
		return nil, fmt.Errorf("labelTickets.ReadAll returned unexpected type %T (expected []*models.LabelWithTicketID)", result)
	}
	return &labelTicketListBody{Body: NewPaginated(items, total, in.Page, in.PerPage)}, nil
}

func labelTicketsCreate(ctx context.Context, in *struct {
	TicketID int64 `path:"ticket"`
	Body     models.LabelTicket
}) (*singleBody[models.LabelTicket], error) {
	a, err := authFromCtx(ctx)
	if err != nil {
		return nil, err
	}
	in.Body.TicketID = in.TicketID // parent from the path, not the body
	if err := handler.DoCreate(ctx, &in.Body, a); err != nil {
		return nil, translateDomainError(err)
	}
	return &singleBody[models.LabelTicket]{Body: &in.Body}, nil
}

func labelTicketsDelete(ctx context.Context, in *struct {
	TicketID int64 `path:"ticket"`
	LabelID  int64 `path:"label"`
}) (*emptyBody, error) {
	a, err := authFromCtx(ctx)
	if err != nil {
		return nil, err
	}
	if err := handler.DoDelete(ctx, &models.LabelTicket{TicketID: in.TicketID, LabelID: in.LabelID}, a); err != nil {
		return nil, translateDomainError(err)
	}
	return &emptyBody{}, nil
}
