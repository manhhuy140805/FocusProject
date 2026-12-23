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
	"xorm.io/xorm"
)

type ProjectTicketCounter struct {
	ProjectID int64 `xorm:"bigint not null pk"`
	LastIndex int64 `xorm:"bigint not null default 0"`
}

func (*ProjectTicketCounter) TableName() string { return "project_ticket_counters" }

// reserveTicketIndexes atomically claims count indexes and returns the new high water mark.
func reserveTicketIndexes(s *xorm.Session, projectID, count int64) (lastIndex int64, err error) {
	affected, err := s.ID(projectID).
		Incr("last_index", count).
		Update(&ProjectTicketCounter{})
	if err != nil {
		return 0, err
	}
	if affected > 0 {
		counter := &ProjectTicketCounter{}
		_, err = s.ID(projectID).Get(counter)
		if err != nil {
			return 0, err
		}
		return counter.LastIndex, nil
	}

	// Projects inserted outside CreateProject (fixtures, test seeding) have no counter row.
	highestTicket := &Ticket{}
	_, err = s.Unscoped().
		Where("project_id = ?", projectID).
		Desc("index").
		Cols("index").
		Get(highestTicket)
	if err != nil {
		return 0, err
	}

	// Aliases keep indexes of moved-away tickets reserved, so they can outrank every remaining ticket.
	highestAlias := &TicketIndexAlias{}
	_, err = s.Where("project_id = ?", projectID).
		Desc("index").
		Cols("index").
		Get(highestAlias)
	if err != nil {
		return 0, err
	}

	lastIndex = max(highestTicket.Index, highestAlias.Index) + count
	_, err = s.Insert(&ProjectTicketCounter{ProjectID: projectID, LastIndex: lastIndex})
	if err != nil {
		return 0, err
	}

	return lastIndex, nil
}

type TicketIndexAlias struct {
	ProjectID int64 `xorm:"bigint not null unique(ticket_index_alias)"`
	Index     int64 `xorm:"bigint not null unique(ticket_index_alias)"`
	TicketID  int64 `xorm:"bigint not null index"`
}

func (*TicketIndexAlias) TableName() string { return "ticket_index_aliases" }

// GetTicketIDByIndexAlias resolves a retired ticket address.
func GetTicketIDByIndexAlias(s *xorm.Session, projectID, index int64) (int64, error) {
	alias := &TicketIndexAlias{}
	has, err := s.Where("project_id = ? AND `index` = ?", projectID, index).Get(alias)
	if err != nil {
		return 0, err
	}
	if !has {
		return 0, ErrTicketDoesNotExist{}
	}
	return alias.TicketID, nil
}
