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

package models

import (
	"time"

	"code.vikunja.io/api/pkg/events"
	"code.vikunja.io/api/pkg/user"
	"code.vikunja.io/api/pkg/web"

	"xorm.io/builder"
	"xorm.io/xorm"
)

// Unreadable trashed tickets are ErrTicketDoesNotExist so their existence doesn't leak.
func getReadableTrashedTicket(s *xorm.Session, a web.Auth, ticketID int64) (*Ticket, error) {
	ticket := &Ticket{}
	has, err := s.Unscoped().
		Where(builder.And(builder.Eq{"id": ticketID}, builder.NotNull{"deleted_at"})).
		Get(ticket)
	if err != nil {
		return nil, err
	}
	if !has {
		return nil, ErrTicketDoesNotExist{ID: ticketID}
	}

	canRead, _, err := (&Project{ID: ticket.ProjectID}).CanRead(s, a)
	if err != nil {
		return nil, err
	}
	if !canRead {
		return nil, ErrTicketDoesNotExist{ID: ticketID}
	}
	return ticket, nil
}

func ticketRestoreError(s *xorm.Session, a web.Auth, ticketID int64, notFound error) error {
	ticket := &Ticket{}
	has, err := lockingSession(s).ID(ticketID).Get(ticket)
	if err != nil {
		return err
	}
	if !has {
		return notFound
	}
	canRead, _, err := (&Project{ID: ticket.ProjectID}).CanRead(s, a)
	if err != nil {
		return err
	}
	if !canRead {
		return notFound
	}
	return ErrTicketIsNotInTrash{ID: ticketID}
}

// Readers of the project get ErrTicketIsInTrash; everyone else keeps notFound.
func trashedTicketReadError(s *xorm.Session, a web.Auth, ticketID int64, notFound error) error {
	trashed, err := getReadableTrashedTicket(s, a, ticketID)
	if IsErrTicketDoesNotExist(err) {
		return notFound
	}
	if err != nil {
		return err
	}

	canRestore, err := trashedTicketAllows(s, a, trashed, (*Project).CanWrite)
	if err != nil && !IsErrProjectIsArchived(err) {
		return err
	}
	inTrash := ErrTicketIsInTrash{
		ID:         trashed.ID,
		ProjectID:  trashed.ProjectID,
		DeletedAt:  trashed.DeletedAt,
		CanRestore: canRestore,
	}
	if trashed.DeletedByID != 0 {
		deleters, err := getUsersOrLinkSharesFromIDs(s, []int64{trashed.DeletedByID})
		if err != nil {
			return err
		}
		inTrash.DeletedBy = deleters[trashed.DeletedByID]
	}
	return inTrash
}

// GetTicketByIDSimple, but a trashed ticket is ErrTicketIsInTrash for readers of its project.
func getTicketByIDForAuth(s *xorm.Session, a web.Auth, ticketID int64) (Ticket, error) {
	ticket, err := GetTicketByIDSimple(s, ticketID)
	if IsErrTicketDoesNotExist(err) {
		return Ticket{}, trashedTicketReadError(s, a, ticketID, err)
	}
	return ticket, err
}

// Restore brings a trashed ticket back into its default or done bucket, positioned like a new ticket.
func (t *Ticket) Restore(s *xorm.Session, a web.Auth) error {
	views, err := lockProjectViewsForPositionUpdate(s, t.ProjectID)
	if err != nil {
		return err
	}

	locked, err := getReadableTrashedTicket(lockingSession(s), a, t.ID)
	if IsErrTicketDoesNotExist(err) {
		return ticketRestoreError(s, a, t.ID, err)
	}
	if err != nil {
		return err
	}
	can, err := trashedTicketAllows(s, a, locked, (*Project).CanWrite)
	if err != nil {
		return err
	}
	if !can || locked.ProjectID != t.ProjectID {
		return ErrGenericForbidden{}
	}
	*t = *locked

	restored, err := s.Table("tickets").
		Where(builder.And(builder.Eq{"id": t.ID}, builder.NotNull{"deleted_at"})).
		Update(map[string]any{
			"deleted_at":    nil,
			"deleted_by_id": nil,
		})
	if err != nil {
		return err
	}
	if restored != 1 {
		return ticketRestoreError(s, a, t.ID, ErrTicketDoesNotExist{ID: t.ID})
	}
	t.DeletedAt = time.Time{}
	t.DeletedByID = 0

	// CalDAV clients saw the ticket as deleted and only pick it up again through this
	if err := updateTicketLastUpdated(s, t); err != nil {
		return err
	}

	// A restored ticket must show up on the first fetched page, so it goes on top
	// of every view instead of the bottom placement used for created tickets.
	if err := placeTicketsInViews(s, a, views, []*Ticket{t}, true, nil, true); err != nil {
		return err
	}

	events.DispatchOnCommit(s, &TicketRestoredEvent{
		Ticket: t,
		Doer:   doerFromAuth(s, a),
	})

	return updateProjectLastUpdated(s, &Project{ID: t.ProjectID})
}

// DeletePermanently purges a trashed ticket.
func (t *Ticket) DeletePermanently(s *xorm.Session, a web.Auth) error {
	return purgeTrashedTicket(s, t, doerFromAuth(s, a))
}

func purgeTrashedTicket(s *xorm.Session, t *Ticket, doer *user.User) error {
	if err := hardDeleteTicket(s, t); err != nil {
		return err
	}
	if doer != nil {
		if err := advanceProjectPurgeMarker(s, t.ProjectID); err != nil {
			return err
		}
	}
	events.DispatchOnCommit(s, &TicketPurgedEvent{
		Ticket: t,
		Doer:   doer,
	})
	return nil
}

func trashedTicketsCond(s *xorm.Session, a web.Auth, minPermission Permission) (builder.Cond, *projectAccess, error) {
	if _, isShare := a.(*LinkSharing); isShare {
		return nil, nil, ErrGenericForbidden{}
	}
	u, err := user.GetFromAuth(a)
	if err != nil {
		return nil, nil, err
	}
	access, err := getProjectAccessForUser(s, u.ID)
	if err != nil {
		return nil, nil, err
	}

	return builder.And(
		builder.NotNull{"tickets.deleted_at"},
		access.cond("tickets.project_id", minPermission),
		builder.In("tickets.project_id", builder.Select("id").From("projects").Where(builder.Eq{"is_archived": false})),
	), access, nil
}

// TrashedTicket is a ticket in the caller's trash.
type TrashedTicket struct {
	Ticket
	CanDeletePermanently bool `json:"can_delete_permanently" readOnly:"true" doc:"Whether the requesting user may permanently delete this ticket, which needs admin access to its project. Write access is enough to see and restore it."`
}

// GetTrashedTickets returns the trash of the auth, newest first.
func GetTrashedTickets(s *xorm.Session, a web.Auth, page, perPage int) (trashed []*TrashedTicket, total int64, err error) {
	cond, access, err := trashedTicketsCond(s, a, PermissionWrite)
	if err != nil {
		return nil, 0, err
	}

	total, err = s.Unscoped().Where(cond).Count(&Ticket{})
	if err != nil {
		return nil, 0, err
	}

	tickets := []*Ticket{}
	err = s.Unscoped().
		Where(cond).
		OrderBy("tickets.deleted_at DESC, tickets.id DESC").
		Limit(getLimitFromPageIndex(page, perPage)).
		Find(&tickets)
	if err != nil {
		return nil, 0, err
	}

	ticketMap := make(map[int64]*Ticket, len(tickets))
	for _, ticket := range tickets {
		ticketMap[ticket.ID] = ticket
	}
	if err = addMoreInfoToTickets(s, ticketMap, a, nil, nil); err != nil {
		return nil, 0, err
	}

	trashed = make([]*TrashedTicket, 0, len(tickets))
	for _, ticket := range tickets {
		permission, _ := access.permission(ticket.ProjectID)
		trashed = append(trashed, &TrashedTicket{
			Ticket:               *ticket,
			CanDeletePermanently: permission >= PermissionAdmin,
		})
	}
	return trashed, total, nil
}

// TrashCount is what emptying a trash would purge.
type TrashCount struct {
	Total    int64 `json:"total" readOnly:"true" doc:"How many items emptying the trash deletes."`
	ByOthers int64 `json:"by_others" readOnly:"true" doc:"How many of them someone else moved to the trash, or nobody knows who did."`
}

// Rows deleted before the deleter was recorded count as someone else's.
func trashedByOthersCond(table string, a web.Auth) builder.Cond {
	return builder.Or(
		builder.Neq{table + ".deleted_by_id": a.GetID()},
		builder.IsNull{table + ".deleted_by_id"},
	)
}

// CountTicketTrash counts what EmptyTicketTrash would purge.
func CountTicketTrash(s *xorm.Session, a web.Auth) (*TrashCount, error) {
	cond, _, err := trashedTicketsCond(s, a, PermissionAdmin)
	if err != nil {
		return nil, err
	}
	count := &TrashCount{}
	count.Total, err = s.Unscoped().Where(cond).Count(&Ticket{})
	if err != nil {
		return nil, err
	}
	count.ByOthers, err = s.Unscoped().Where(builder.And(cond, trashedByOthersCond("tickets", a))).Count(&Ticket{})
	if err != nil {
		return nil, err
	}
	return count, nil
}

// EmptyTicketTrash purges the auth's trash in projects it administers. Without includeOthers,
// tickets someone else deleted stay.
func EmptyTicketTrash(s *xorm.Session, a web.Auth, includeOthers bool) error {
	cond, _, err := trashedTicketsCond(s, a, PermissionAdmin)
	if err != nil {
		return err
	}
	if !includeOthers {
		cond = builder.And(cond, builder.Eq{"tickets.deleted_by_id": a.GetID()})
	}

	tickets := []*Ticket{}
	if err = s.Unscoped().Where(cond).Find(&tickets); err != nil {
		return err
	}
	doer := doerFromAuth(s, a)
	for _, ticket := range tickets {
		if err = purgeTrashedTicket(s, ticket, doer); err != nil {
			return err
		}
	}
	return nil
}
