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

// RegisterTicketDuplicateRoutes wires the ticket-duplicate action onto the Huma API.
//
// TicketDuplicate is a CRUDable Create, so the handler reuses handler.DoCreate
// (its CanCreate enforces read-source + write-project); the only custom part is
// taking TicketID from the path rather than a request body.
func RegisterTicketDuplicateRoutes(api huma.API) {
	tags := []string{"tickets"}

	Register(api, huma.Operation{
		OperationID: "tickets-duplicate",
		Summary:     "Duplicate a ticket",
		Description: "Copies a ticket — including its labels, assignees, attachments and reminders — into the same project, and records a \"copied from\" relation back to the original. The authenticated user needs read access to the source ticket and write access to its project. Returns the newly created duplicate.",
		Method:      http.MethodPost,
		Path:        "/tickets/{ticket}/duplicate",
		Tags:        tags,
	}, ticketsDuplicate)
}

func init() { AddRouteRegistrar(RegisterTicketDuplicateRoutes) }

func ticketsDuplicate(ctx context.Context, in *struct {
	TicketID int64 `path:"ticket" doc:"The numeric id of the ticket to duplicate."`
}) (*singleBody[models.TicketDuplicate], error) {
	a, err := authFromCtx(ctx)
	if err != nil {
		return nil, err
	}
	td := &models.TicketDuplicate{TicketID: in.TicketID}
	if err := handler.DoCreate(ctx, td, a); err != nil {
		return nil, translateDomainError(err)
	}
	if err := addPositionsToTickets(td.Ticket); err != nil {
		return nil, translateDomainError(err)
	}
	return &singleBody[models.TicketDuplicate]{Body: td}, nil
}
