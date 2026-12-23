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

// CanDelete checks if a user can delete a ticket relation
func (rel *TicketRelation) CanDelete(s *xorm.Session, a web.Auth) (bool, error) {
	// A user can delete a relation if it can update the base ticket
	baseTicket := &Ticket{ID: rel.TicketID}
	can, err := baseTicket.CanUpdate(s, a)
	if err != nil || !can {
		return false, err
	}

	// Deletion also changes the other ticket's relation set.
	otherTicket := &Ticket{ID: rel.OtherTicketID}
	can, _, err = otherTicket.CanRead(s, a)
	return can, err
}

// CanCreate checks if a user can create a new relation between two relations
func (rel *TicketRelation) CanCreate(s *xorm.Session, a web.Auth) (bool, error) {
	// Check if the relation kind is valid
	if !rel.RelationKind.isValid() {
		return false, ErrInvalidRelationKind{Kind: rel.RelationKind}
	}

	// Needs have write access to the base ticket and at least read access to the other ticket
	baseTicket := &Ticket{ID: rel.TicketID}
	has, err := baseTicket.CanUpdate(s, a)
	if err != nil || !has {
		return false, err
	}

	// We explicitly don't check if the two tickets are on the same project.
	otherTicket := &Ticket{ID: rel.OtherTicketID}
	has, _, err = otherTicket.CanRead(s, a)
	if err != nil {
		return false, err
	}
	return has, nil
}
