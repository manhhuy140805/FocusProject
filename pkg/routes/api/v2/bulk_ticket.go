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

// RegisterBulkTicketRoutes wires the bulk ticket update action onto the Huma API.
//
// BulkTicket is a CRUDable Update, so the handler reuses handler.DoUpdate; its
// CanUpdate fans the write check out across every project the involved tickets
// belong to, so a single project the user can't write to rejects the request.
func RegisterBulkTicketRoutes(api huma.API) {
	tags := []string{"tickets"}

	Register(api, huma.Operation{
		OperationID: "tickets-bulk-update",
		Summary:     "Bulk update tickets",
		Description: "Applies the fields named in `fields` from `values` to every ticket in `ticket_ids`. The user needs write access to every project the involved tickets belong to; if write is missing on even one, the whole request is rejected and nothing is changed. Returns the updated tickets.",
		Method:      http.MethodPut,
		Path:        "/tickets/bulk",
		Tags:        tags,
	}, ticketsBulkUpdate)
}

func init() { AddRouteRegistrar(RegisterBulkTicketRoutes) }

func ticketsBulkUpdate(ctx context.Context, in *struct {
	Format string `query:"format" enum:"html,markdown" doc:"How rich-text fields are exchanged. See the API description."`
	Body   models.BulkTicket
}) (*singleBody[models.BulkTicket], error) {
	a, err := authFromCtx(ctx)
	if err != nil {
		return nil, err
	}
	bt := &in.Body
	if bt.Values != nil {
		if err := convertToHTML(ctx, &bt.Values.Description); err != nil {
			return nil, translateDomainError(err)
		}
	}
	if err := handler.DoUpdate(ctx, bt, a); err != nil {
		return nil, translateDomainError(err)
	}
	// Echo values + updated tickets back in the requested format (values.description
	// was converted to HTML above for persistence).
	convertTicketsToMarkdown(ctx, append([]*models.Ticket{bt.Values}, bt.Tickets...)...)
	return &singleBody[models.BulkTicket]{Body: bt}, nil
}
