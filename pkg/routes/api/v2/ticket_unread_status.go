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

// ticketReadBody confirms the mark-read action: the underlying model carries no
// JSON-exposed fields, so it returns a status message rather than a resource.
type ticketReadBody struct {
	Body struct {
		Message string `json:"message" readOnly:"true" doc:"A confirmation message."`
	}
}

// RegisterTicketUnreadStatusRoutes wires the mark-ticket-as-read action onto the Huma API.
//
// Marking a ticket read clears the caller's unread entry for it, which is what
// drives the per-ticket "unread" dot shown for mentions and other notifications.
// The model's Update deletes that entry, so the action is idempotent — PUT, not
// POST. It is also unconditional: there is no read entry to clear for a ticket the
// caller cannot see, so it succeeds as a no-op rather than refusing.
func RegisterTicketUnreadStatusRoutes(api huma.API) {
	tags := []string{"tickets"}

	Register(api, huma.Operation{
		OperationID: "tickets-mark-read",
		Summary:     "Mark a ticket as read",
		Description: "Clears the authenticated user's unread status for a ticket, dismissing the unread indicator raised by mentions and other ticket notifications. Idempotent: marking an already-read or inaccessible ticket succeeds as a no-op.",
		Method:      http.MethodPut,
		Path:        "/tickets/{ticket}/read",
		Tags:        tags,
	}, ticketsMarkRead)
}

func init() { AddRouteRegistrar(RegisterTicketUnreadStatusRoutes) }

func ticketsMarkRead(ctx context.Context, in *struct {
	TicketID int64 `path:"ticket" doc:"The numeric id of the ticket to mark as read."`
}) (*ticketReadBody, error) {
	a, err := authFromCtx(ctx)
	if err != nil {
		return nil, err
	}
	t := &models.TicketUnreadStatus{TicketID: in.TicketID}
	if err := handler.DoUpdate(ctx, t, a); err != nil {
		return nil, translateDomainError(err)
	}
	out := &ticketReadBody{}
	out.Body.Message = "success"
	return out, nil
}
