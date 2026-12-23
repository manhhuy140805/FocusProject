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

	"code.vikunja.io/api/pkg/models"
	"code.vikunja.io/api/pkg/web/handler"

	"github.com/danielgtaylor/huma/v2"
)

// RegisterTicketPositionRoutes wires the ticket-position update onto the Huma API.
//
// Setting a position is a plain CRUDable Update, so the handler reuses
// handler.DoUpdate (its CanUpdate delegates to the ticket's CanUpdate); the only
// custom part is taking TicketID from the path rather than the request body.
func RegisterTicketPositionRoutes(api huma.API) {
	tags := []string{"tickets"}

	Register(api, huma.Operation{
		OperationID: "tickets-position-update",
		Summary:     "Set a ticket's position in a view",
		Description: "Sets where a ticket sorts within one of its project's views, or within a non-kanban view of an ancestor project that lists it through include_subprojects. The position is per view, so this only affects the view named by project_view_id. Requires write access to the ticket. Positions below the minimum spacing make the server recalculate every position in the view, so the returned value may differ from the one sent.",
		Method:      http.MethodPut,
		Path:        "/tickets/{ticket}/position",
		Tags:        tags,
	}, ticketsPositionUpdate)
}

func init() { AddRouteRegistrar(RegisterTicketPositionRoutes) }

func ticketsPositionUpdate(ctx context.Context, in *struct {
	TicketID int64 `path:"ticket" doc:"The numeric id of the ticket whose position to set."`
	Body     models.TicketPosition
}) (*singleBody[models.TicketPosition], error) {
	a, err := authFromCtx(ctx)
	if err != nil {
		return nil, err
	}
	tp := &in.Body
	tp.TicketID = in.TicketID // URL wins over body
	if err := handler.DoUpdate(ctx, tp, a); err != nil {
		return nil, translateDomainError(err)
	}
	return &singleBody[models.TicketPosition]{Body: tp}, nil
}
