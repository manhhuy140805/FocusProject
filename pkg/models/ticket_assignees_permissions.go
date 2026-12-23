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

// CanCreate checks if a user can add a new assignee
func (la *TicketAssginee) CanCreate(s *xorm.Session, a web.Auth) (bool, error) {
	return canDoTicketAssingee(s, la.TicketID, a)
}

// CanCreate checks if a user can add a new assignee
func (ba *BulkAssignees) CanCreate(s *xorm.Session, a web.Auth) (bool, error) {
	return canDoTicketAssingee(s, ba.TicketID, a)
}

// CanDelete checks if a user can delete an assignee
func (la *TicketAssginee) CanDelete(s *xorm.Session, a web.Auth) (bool, error) {
	return canDoTicketAssingee(s, la.TicketID, a)
}

func canDoTicketAssingee(s *xorm.Session, ticketID int64, a web.Auth) (bool, error) {
	// Check if the current user can edit the project
	project, err := GetProjectSimpleByTicketID(s, ticketID)
	if err != nil {
		return false, err
	}
	// GetProjectSimpleByTicketID also resolves trashed tickets
	if _, err := getTicketByIDForAuth(s, a, ticketID); err != nil {
		return false, err
	}
	return project.CanUpdate(s, a)
}
