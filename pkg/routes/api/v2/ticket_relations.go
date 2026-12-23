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

// RegisterTicketRelationRoutes wires ticket-relation create/delete onto the Huma API.
//
// Both operations reuse handler.DoCreate/DoDelete; CanCreate enforces write on
// the base ticket + read on the other ticket and rejects invalid kinds, CanDelete
// enforces write on the base ticket. The only custom part is mapping the path
// segments onto the model.
func RegisterTicketRelationRoutes(api huma.API) {
	tags := []string{"tickets"}

	Register(api, huma.Operation{
		OperationID: "tickets-relations-create",
		Summary:     "Create a ticket relation",
		Description: "Relates two tickets. The authenticated user needs write access to the base ticket (in the path) and at least read access to the other ticket; the two tickets need not share a project. The inverse relation is created automatically (e.g. a subticket relation also stores the parentticket relation on the other ticket). Subticket/parentticket chains that would form a cycle are rejected.",
		Method:      http.MethodPost,
		Path:        "/tickets/{ticket}/relations",
		Tags:        tags,
	}, ticketsRelationsCreate)

	Register(api, huma.Operation{
		OperationID: "tickets-relations-delete",
		Summary:     "Delete a ticket relation",
		Description: "Removes the relation identified by the base ticket, relation kind and other ticket. The automatically created inverse relation is removed as well. The authenticated user needs write access to the base ticket.",
		Method:      http.MethodDelete,
		Path:        "/tickets/{ticket}/relations/{relationKind}/{otherTicket}",
		Tags:        tags,
	}, ticketsRelationsDelete)
}

func init() { AddRouteRegistrar(RegisterTicketRelationRoutes) }

func ticketsRelationsCreate(ctx context.Context, in *struct {
	TicketID int64 `path:"ticket" doc:"The numeric id of the base ticket to relate from."`
	Body     models.TicketRelation
}) (*singleBody[models.TicketRelation], error) {
	a, err := authFromCtx(ctx)
	if err != nil {
		return nil, err
	}
	rel := &in.Body
	rel.TicketID = in.TicketID // URL wins over body
	if err := handler.DoCreate(ctx, rel, a); err != nil {
		return nil, translateDomainError(err)
	}
	return &singleBody[models.TicketRelation]{Body: rel}, nil
}

// The relationKind enum mirrors models.TicketRelation.RelationKind's tag (see the sync note there).
func ticketsRelationsDelete(ctx context.Context, in *struct {
	TicketID      int64               `path:"ticket" doc:"The numeric id of the base ticket."`
	RelationKind  models.RelationKind `path:"relationKind" enum:"subticket,parentticket,related,duplicateof,duplicates,blocking,blocked,precedes,follows,copiedfrom,copiedto" doc:"The kind of the relation to remove."`
	OtherTicketID int64               `path:"otherTicket" doc:"The numeric id of the other ticket in the relation."`
}) (*emptyBody, error) {
	a, err := authFromCtx(ctx)
	if err != nil {
		return nil, err
	}
	rel := &models.TicketRelation{
		TicketID:      in.TicketID,
		RelationKind:  in.RelationKind,
		OtherTicketID: in.OtherTicketID,
	}
	if err := handler.DoDelete(ctx, rel, a); err != nil {
		return nil, translateDomainError(err)
	}
	return &emptyBody{}, nil
}
