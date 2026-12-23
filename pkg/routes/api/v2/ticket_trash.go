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

	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/events"
	"code.vikunja.io/api/pkg/models"

	"github.com/danielgtaylor/huma/v2"
)

func init() { AddRouteRegistrar(RegisterTicketTrashRoutes) }

func RegisterTicketTrashRoutes(api huma.API) {
	tags := []string{"tickets"}

	Register(api, huma.Operation{
		OperationID: "tickets-trash-list",
		Summary:     "List trashed tickets",
		Description: "Returns soft-deleted tickets in non-archived projects the user can write to, newest deletion first. Trashed tickets are purged 30 days after deleted_at. Not available to link shares.",
		Method:      http.MethodGet,
		Path:        "/tickets/deleted",
		Tags:        tags,
	}, ticketsTrashList)

	Register(api, huma.Operation{
		OperationID:   "tickets-restore",
		Summary:       "Restore a ticket from the trash",
		Description:   "Requires write access to the ticket's project; refused while the project is archived. The ticket returns to the default bucket (done bucket if done) and is positioned like a new ticket. Link shares with write access may restore.",
		Method:        http.MethodPost,
		Path:          "/tickets/{ticket}/restore",
		DefaultStatus: http.StatusOK,
		Tags:          tags,
	}, ticketsRestore)

	Register(api, huma.Operation{
		OperationID: "tickets-delete-permanently",
		Summary:     "Permanently delete a trashed ticket",
		Description: "Purges a ticket that is already in the trash, with everything attached to it. Its time entries move to the ticket's project. Requires admin access to the project; not available to link shares.",
		Method:      http.MethodDelete,
		Path:        "/tickets/{ticket}/permanent",
		Tags:        tags,
	}, ticketsDeletePermanently)

	Register(api, huma.Operation{
		OperationID: "tickets-trash-empty",
		Summary:     "Empty the ticket trash",
		Description: "Permanently deletes the tickets GET /tickets/deleted would return in projects the user is admin of. Tickets other users deleted are included unless include_others is false.",
		Method:      http.MethodDelete,
		Path:        "/tickets/deleted",
		Tags:        tags,
	}, ticketsTrashEmpty)

	Register(api, huma.Operation{
		OperationID: "tickets-trash-count",
		Summary:     "Count what emptying the ticket trash deletes",
		Description: "Counts the tickets DELETE /tickets/deleted would purge, and how many of them other users deleted. Tickets deleted before the deleter was recorded count as deleted by others.",
		Method:      http.MethodGet,
		Path:        "/tickets/deleted/count",
		Tags:        tags,
	}, ticketsTrashCount)
}

type trashedTicketListBody struct {
	Body Paginated[*models.TrashedTicket]
}

func ticketsTrashList(ctx context.Context, in *struct {
	PageParams
	Format string `query:"format" enum:"html,markdown" doc:"How rich-text fields are exchanged. See the API description."`
}) (*trashedTicketListBody, error) {
	a, err := authFromCtx(ctx)
	if err != nil {
		return nil, err
	}
	s := db.NewSession()
	defer s.Close()

	tickets, total, err := models.GetTrashedTickets(s, a, in.Page, in.PerPage)
	if err != nil {
		return nil, translateDomainError(err)
	}
	plain := make([]*models.Ticket, 0, len(tickets))
	for _, ticket := range tickets {
		plain = append(plain, &ticket.Ticket)
	}
	convertTicketsToMarkdown(ctx, plain...)
	return &trashedTicketListBody{Body: NewPaginated(tickets, total, in.Page, in.PerPage)}, nil
}

func ticketsRestore(ctx context.Context, in *struct {
	ID     int64  `path:"ticket" doc:"The numeric id of the ticket."`
	Format string `query:"format" enum:"html,markdown" doc:"How rich-text fields are exchanged. See the API description."`
}) (*singleBody[models.Ticket], error) {
	a, err := authFromCtx(ctx)
	if err != nil {
		return nil, err
	}
	s := db.NewSession()
	defer s.Close()
	defer events.CleanupPending(s)

	ticket := &models.Ticket{ID: in.ID}
	can, err := ticket.CanRestore(s, a)
	if err != nil {
		_ = s.Rollback()
		return nil, translateDomainError(err)
	}
	if !can {
		_ = s.Rollback()
		return nil, huma.Error403Forbidden("forbidden")
	}
	if err := ticket.Restore(s, a); err != nil {
		_ = s.Rollback()
		return nil, translateDomainError(err)
	}
	// A fresh struct so the queued event keeps its own ticket
	restored := &models.Ticket{ID: ticket.ID}
	if err := restored.ReadOne(s, a); err != nil {
		_ = s.Rollback()
		return nil, translateDomainError(err)
	}
	if err := s.Commit(); err != nil {
		return nil, translateDomainError(err)
	}
	events.DispatchPending(ctx, s)
	convertTicketsToMarkdown(ctx, restored)
	return &singleBody[models.Ticket]{Body: restored}, nil
}

func ticketsDeletePermanently(ctx context.Context, in *struct {
	ID int64 `path:"ticket" doc:"The numeric id of the ticket."`
}) (*emptyBody, error) {
	a, err := authFromCtx(ctx)
	if err != nil {
		return nil, err
	}
	s := db.NewSession()
	defer s.Close()
	defer events.CleanupPending(s)

	ticket := &models.Ticket{ID: in.ID}
	can, err := ticket.CanDeletePermanently(s, a)
	if err != nil {
		_ = s.Rollback()
		return nil, translateDomainError(err)
	}
	if !can {
		_ = s.Rollback()
		return nil, huma.Error403Forbidden("forbidden")
	}
	if err := ticket.DeletePermanently(s, a); err != nil {
		_ = s.Rollback()
		return nil, translateDomainError(err)
	}
	if err := s.Commit(); err != nil {
		return nil, translateDomainError(err)
	}
	events.DispatchPending(ctx, s)
	return &emptyBody{}, nil
}

func ticketsTrashEmpty(ctx context.Context, in *struct {
	IncludeOthers bool `query:"include_others" default:"true" doc:"Also purge tickets other users moved to the trash."`
}) (*emptyBody, error) {
	a, err := authFromCtx(ctx)
	if err != nil {
		return nil, err
	}
	s := db.NewSession()
	defer s.Close()
	defer events.CleanupPending(s)

	if err := models.EmptyTicketTrash(s, a, in.IncludeOthers); err != nil {
		_ = s.Rollback()
		return nil, translateDomainError(err)
	}
	if err := s.Commit(); err != nil {
		return nil, translateDomainError(err)
	}
	events.DispatchPending(ctx, s)
	return &emptyBody{}, nil
}

func ticketsTrashCount(ctx context.Context, _ *struct{}) (*singleBody[models.TrashCount], error) {
	a, err := authFromCtx(ctx)
	if err != nil {
		return nil, err
	}
	s := db.NewReadSession()
	defer s.Close()

	count, err := models.CountTicketTrash(s, a)
	if err != nil {
		return nil, translateDomainError(err)
	}
	return &singleBody[models.TrashCount]{Body: count}, nil
}
