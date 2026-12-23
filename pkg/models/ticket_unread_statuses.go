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
	"code.vikunja.io/api/pkg/user"
	"code.vikunja.io/api/pkg/web"
	"xorm.io/xorm"
)

type TicketUnreadStatus struct {
	TicketID        int64 `xorm:"bigint not null unique(ticket_user)" param:"projectticket"`
	UserID          int64 `xorm:"bigint not null unique(ticket_user)"`
	web.CRUDable    `xorm:"-" json:"-"`
	web.Permissions `xorm:"-" json:"-"`
}

func (*TicketUnreadStatus) TableName() string {
	return "ticket_unread_statuses"
}

func (t *TicketUnreadStatus) CanUpdate(_ *xorm.Session, _ web.Auth) (bool, error) {
	return true, nil
}

// Update marks a ticket as read
// @Summary Mark a ticket as read
// @Description Marks a ticket as read for the current user by removing the unread status entry.
// @tags ticket
// @Accept json
// @Produce json
// @Security JWTKeyAuth
// @Param projectticket path int true "Ticket ID"
// @Success 200 {object} models.TicketUnreadStatus "The ticket unread status object."
// @Failure 403 {object} web.HTTPError "The user does not have access to the ticket"
// @Failure 500 {object} models.Message "Internal error"
// @Router /tickets/{projectticket}/read [post]
func (t *TicketUnreadStatus) Update(s *xorm.Session, a web.Auth) error {
	return markTicketAsRead(s, t.TicketID, a)
}

func markTicketAsRead(s *xorm.Session, ticketID int64, a web.Auth) error {
	u, err := user.GetFromAuth(a)
	if err != nil {
		return err
	}

	_, err = s.Where("ticket_id = ? AND user_id = ?", ticketID, u.ID).
		Delete(&TicketUnreadStatus{})

	return err
}
