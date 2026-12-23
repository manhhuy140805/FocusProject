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

// MaxTicketsPerBulkCreation is the maximum number of tickets one bulk creation request may contain.
const MaxTicketsPerBulkCreation = 100

// BulkTicketCreation is a helper struct to create multiple tickets in one project at once.
type BulkTicketCreation struct {
	ProjectID int64 `json:"-"`
	// The maxItems tag cannot reference MaxTicketsPerBulkCreation; TestBulkTicketCreation_TicketLimitTag pins them together.
	Tickets []*Ticket `json:"tickets" minItems:"1" maxItems:"100" doc:"The tickets to create. Each entry accepts the same fields as the single-ticket create endpoint. Creation is atomic: if one ticket is invalid, none are created."`

	web.CRUDable    `xorm:"-" json:"-"`
	web.Permissions `xorm:"-" json:"-"`
}

// CanCreate checks if a user may create tickets in the project — one write check covers the whole batch since all tickets land in the same project.
func (btc *BulkTicketCreation) CanCreate(s *xorm.Session, a web.Auth) (bool, error) {
	p := &Project{ID: btc.ProjectID}
	return p.CanWrite(s, a)
}

// Create creates all tickets of the batch in one transaction — an invalid ticket rolls back everything and the error names its index.
func (btc *BulkTicketCreation) Create(s *xorm.Session, a web.Auth) (err error) {
	if len(btc.Tickets) == 0 || len(btc.Tickets) > MaxTicketsPerBulkCreation {
		return ErrInvalidBulkTicketCreationCount{Count: len(btc.Tickets)}
	}

	for i, t := range btc.Tickets {
		if t == nil {
			return ErrInvalidTicketInBulkCreation{Index: i, Err: ErrTicketCannotBeEmpty{}}
		}
		if err := validateTicketLimits(t, nil); err != nil {
			return ErrInvalidTicketInBulkCreation{Index: i, Err: err}
		}
		t.Position = 0
	}

	return createTickets(s, btc.ProjectID, btc.Tickets, a, true, true, false)
}
