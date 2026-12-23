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

// RegisterTicketBulkCreateRoutes wires the bulk ticket creation onto the Huma API.
func RegisterTicketBulkCreateRoutes(api huma.API) {
	tags := []string{"tickets"}

	Register(api, huma.Operation{
		OperationID: "tickets-bulk-create",
		Summary:     "Create multiple tickets",
		Description: "Creates up to 100 tickets in the project from the URL in one atomic request: if any ticket is invalid, none are created and the error names the failing index. Tickets are created in payload order and land on top of every view in that order. The authenticated user needs write access to the project and becomes the creator of every ticket. Bucket limits are only enforced for tickets with an explicit bucket_id; tickets left to land in a view's default bucket are not counted against its limit.",
		Method:      http.MethodPost,
		Path:        "/projects/{project}/tickets/bulk",
		Tags:        tags,
	}, ticketsBulkCreate)
}

func init() { AddRouteRegistrar(RegisterTicketBulkCreateRoutes) }

func ticketsBulkCreate(ctx context.Context, in *struct {
	Project int64  `path:"project" doc:"The numeric id of the project to create the tickets in."`
	Format  string `query:"format" enum:"html,markdown" doc:"How rich-text fields are exchanged. See the API description."`
	Body    models.BulkTicketCreation
}) (*singleBody[models.BulkTicketCreation], error) {
	a, err := authFromCtx(ctx)
	if err != nil {
		return nil, err
	}
	in.Body.ProjectID = in.Project // URL wins over body

	descriptions := make([]*string, 0, len(in.Body.Tickets))
	for _, t := range in.Body.Tickets {
		if t != nil {
			descriptions = append(descriptions, &t.Description)
		}
	}
	if err := convertToHTML(ctx, descriptions...); err != nil {
		return nil, translateDomainError(err)
	}

	if err := handler.DoCreate(ctx, &in.Body, a); err != nil {
		return nil, translateDomainError(err)
	}
	if err := addPositionsToTickets(in.Body.Tickets...); err != nil {
		return nil, translateDomainError(err)
	}

	convertTicketsToMarkdown(ctx, in.Body.Tickets...)
	return &singleBody[models.BulkTicketCreation]{Body: &in.Body}, nil
}
