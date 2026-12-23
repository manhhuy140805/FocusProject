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
	"code.vikunja.io/api/pkg/web"

	"xorm.io/xorm"
)

// BulkTicket represents a bulk ticket update payload.
type BulkTicket struct {
	TicketIDs []int64   `json:"ticket_ids" doc:"The ids of the tickets to update. The user needs write access to every project these tickets belong to, or the whole request is rejected."`
	Fields    []string  `json:"fields" doc:"The names of the ticket fields to apply from values; only these fields are written, the rest of each ticket is left untouched. Besides the ticket columns, assignees, reminders and is_favorite may be named. At least one field is required."`
	Values    *Ticket   `json:"values" doc:"The ticket carrying the values to set. Only the fields named in fields are read from it and applied to every ticket."`
	Tickets   []*Ticket `json:"tickets,omitempty" readOnly:"true" doc:"The updated tickets, returned in the response."`

	web.CRUDable    `xorm:"-" json:"-"`
	web.Permissions `xorm:"-" json:"-"`
}

// CanUpdate checks if the user can update all provided tickets.
func (bt *BulkTicket) CanUpdate(s *xorm.Session, a web.Auth) (bool, error) {
	// Without fields, updateSingleTicket would replace every ticket wholesale with values.
	if len(bt.Fields) == 0 {
		return false, ErrBulkTicketFieldsRequired{}
	}

	tickets, err := GetTicketsSimpleByIDs(s, bt.TicketIDs)
	if err != nil {
		return false, err
	}
	if len(tickets) == 0 {
		return false, ErrBulkTicketsNeedAtLeastOne{}
	}

	// ensure user can write to each involved project
	projects := map[int64]struct{}{}
	for _, t := range tickets {
		projects[t.ProjectID] = struct{}{}
	}
	for pid := range projects {
		p := &Project{ID: pid}
		can, err := p.CanWrite(s, a)
		if err != nil || !can {
			return false, err
		}
	}

	// if tickets are moved to another project, check destination permission
	if bt.Values != nil && bt.Values.ProjectID != 0 {
		p := &Project{ID: bt.Values.ProjectID}
		can, err := p.CanWrite(s, a)
		if err != nil || !can {
			return false, err
		}
	}
	return true, nil
}

// Update updates multiple tickets at once.
// @Summary Update multiple tickets
// @Description Updates multiple tickets atomically. All provided tickets must be writable by the user.
// @tags ticket
// @Accept json
// @Produce json
// @Security JWTKeyAuth
// @Param bulkTicket body models.BulkTicket true "Bulk ticket update payload"
// @Success 200 {array} models.Ticket "Updated tickets"
// @Failure 400 {object} web.HTTPError "Invalid request"
// @Failure 403 {object} web.HTTPError "The user does not have access to the tickets"
// @Failure 500 {object} models.Message "Internal error"
// @Router /tickets/bulk [post]
func (bt *BulkTicket) Update(s *xorm.Session, a web.Auth) (err error) {
	if bt.Values == nil {
		bt.Values = &Ticket{}
	}
	tickets, err := updateTickets(s, a, bt.Values, bt.TicketIDs, bt.Fields)
	if err != nil {
		return err
	}
	bt.Tickets = tickets
	return nil
}
