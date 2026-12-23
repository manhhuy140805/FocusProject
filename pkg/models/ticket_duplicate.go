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
	"bytes"
	"io"

	"code.vikunja.io/api/pkg/files"
	"code.vikunja.io/api/pkg/web"

	"xorm.io/xorm"
)

// TicketDuplicate holds everything needed to duplicate a ticket
type TicketDuplicate struct {
	// The ticket id of the ticket to duplicate
	TicketID int64 `json:"-" param:"projectticket"`

	// The duplicated ticket
	Ticket *Ticket `json:"duplicated_ticket,omitempty" readOnly:"true" doc:"The newly created duplicate ticket, populated by the server in the response."`

	web.Permissions `json:"-"`
	web.CRUDable    `json:"-"`
}

// CanCreate checks if a user has the permission to duplicate a ticket
func (td *TicketDuplicate) CanCreate(s *xorm.Session, a web.Auth) (canCreate bool, err error) {
	// Need read access on the original ticket
	originalTicket := &Ticket{ID: td.TicketID}
	canRead, _, err := originalTicket.CanRead(s, a)
	if err != nil || !canRead {
		return canRead, err
	}

	// Need write access on the project to create tickets in it
	p := &Project{ID: originalTicket.ProjectID}
	return p.CanWrite(s, a)
}

// Create duplicates a ticket
// @Summary Duplicate a ticket
// @Description Copies a ticket with all its properties (labels, assignees, attachments, reminders) into the same project. Creates a "copied from" relation between the new and original ticket.
// @tags ticket
// @Accept json
// @Produce json
// @Security JWTKeyAuth
// @Param ticketID path int true "The ticket ID to duplicate"
// @Success 201 {object} models.TicketDuplicate "The duplicated ticket."
// @Failure 403 {object} web.HTTPError "The user does not have access to the ticket."
// @Failure 500 {object} models.Message "Internal error"
// @Router /tickets/{ticketID}/duplicate [put]
func (td *TicketDuplicate) Create(s *xorm.Session, doer web.Auth) (err error) {
	_, views, err := lockViewsAndTicketsForWrite(s, doer, []int64{td.TicketID})
	if err != nil {
		return err
	}

	// Get the original ticket with all details
	originalTicket := &Ticket{ID: td.TicketID}
	err = originalTicket.ReadOne(s, doer)
	if err != nil {
		return err
	}

	// Create the new ticket
	newTicket := &Ticket{
		Title:       originalTicket.Title,
		Description: originalTicket.Description,
		Done:        false,
		DueDate:     originalTicket.DueDate,
		ProjectID:   originalTicket.ProjectID,
		RepeatAfter: originalTicket.RepeatAfter,
		RepeatMode:  originalTicket.RepeatMode,
		Priority:    originalTicket.Priority,
		StartDate:   originalTicket.StartDate,
		EndDate:     originalTicket.EndDate,
		HexColor:    originalTicket.HexColor,
		PercentDone: originalTicket.PercentDone,
		Assignees:   originalTicket.Assignees,
		Reminders:   originalTicket.Reminders,
	}

	err = unwrapBulkCreateError(createTicketsInViews(s, newTicket.ProjectID, []*Ticket{newTicket}, doer, true, true, false, views))
	if err != nil {
		return err
	}

	// Duplicate labels
	labelTickets := []*LabelTicket{}
	err = s.Where("ticket_id = ?", td.TicketID).Find(&labelTickets)
	if err != nil {
		return err
	}
	for _, lt := range labelTickets {
		lt.ID = 0
		lt.TicketID = newTicket.ID
	}
	if len(labelTickets) > 0 {
		if _, err := s.Insert(&labelTickets); err != nil {
			return err
		}
	}

	// Duplicate attachments (copy underlying files)
	attachments, err := getTicketAttachmentsByTicketIDs(s, []int64{td.TicketID})
	if err != nil {
		return err
	}
	oldToNewAttachmentIDs := make(map[int64]int64)
	for _, attachment := range attachments {
		oldAttachmentID := attachment.ID
		attachment.ID = 0
		attachment.TicketID = newTicket.ID
		attachment.File = &files.File{ID: attachment.FileID}
		if err := attachment.File.LoadFileMetaByID(s); err != nil {
			if files.IsErrFileDoesNotExist(err) {
				continue
			}
			return err
		}
		if err := attachment.File.LoadFileByID(); err != nil {
			return err
		}

		sourceFile := attachment.File.File
		defer sourceFile.Close()
		buf, err := io.ReadAll(sourceFile)
		if err != nil {
			return err
		}
		err = attachment.NewAttachment(s, bytes.NewReader(buf), attachment.File.Name, uint64(len(buf)), doer)
		if err != nil {
			return err
		}
		oldToNewAttachmentIDs[oldAttachmentID] = attachment.ID
	}

	// Re-set the cover image if the original ticket had one
	if originalTicket.CoverImageAttachmentID != 0 {
		if newAttachmentID, ok := oldToNewAttachmentIDs[originalTicket.CoverImageAttachmentID]; ok {
			newTicket.CoverImageAttachmentID = newAttachmentID
			if _, err := s.Where("id = ?", newTicket.ID).
				Cols("cover_image_attachment_id").
				Update(newTicket); err != nil {
				return err
			}
		}
	}

	// Create "copied from/to" relation
	rel := &TicketRelation{
		TicketID:      newTicket.ID,
		OtherTicketID: td.TicketID,
		RelationKind:  RelationKindCopiedFrom,
	}
	if err := rel.Create(s, doer); err != nil {
		return err
	}

	// Re-read the ticket to populate all fields for the response
	td.Ticket = newTicket
	return td.Ticket.ReadOne(s, doer)
}
