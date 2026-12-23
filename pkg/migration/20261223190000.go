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

package migration

import (
	"fmt"
	"sort"
	"time"

	"src.techknowlogick.com/xormigrate"
	"xorm.io/xorm"
)

type ticketRenumber20261223190000 struct {
	ID        int64      `xorm:"pk autoincr"`
	ProjectID int64      `xorm:"project_id"`
	Index     int64      `xorm:"index"`
	DeletedAt *time.Time `xorm:"deleted_at"`
}

func (ticketRenumber20261223190000) TableName() string {
	return "tickets"
}

type projectTicketCounter20261223190000 struct {
	ProjectID int64 `xorm:"pk project_id"`
	LastIndex int64 `xorm:"last_index"`
}

func (projectTicketCounter20261223190000) TableName() string {
	return "project_ticket_counters"
}

type projectID20261223190000 struct {
	ID int64 `xorm:"pk id"`
}

func (projectID20261223190000) TableName() string {
	return "projects"
}

type ticketIndexAlias20261223190000 struct {
	ProjectID int64 `xorm:"project_id"`
	Index     int64 `xorm:"index"`
	TicketID  int64 `xorm:"ticket_id"`
}

func (ticketIndexAlias20261223190000) TableName() string {
	return "ticket_index_aliases"
}

func renumberProjectTickets20261223190000(sess *xorm.Session, tickets []*ticketRenumber20261223190000, maxIndex int64) error {
	offset := maxIndex + int64(len(tickets)) + 1000
	newIndexes := make([]int64, len(tickets))
	for i, ticket := range tickets {
		newIndex := int64(i + 1)
		newIndexes[i] = newIndex
		staged := &ticketRenumber20261223190000{Index: offset + newIndex}
		if _, err := sess.ID(ticket.ID).Cols("index").Update(staged); err != nil {
			return fmt.Errorf("could not stage ticket %d index: %w", ticket.ID, err)
		}
	}
	for i, ticket := range tickets {
		renumbered := &ticketRenumber20261223190000{Index: newIndexes[i]}
		if _, err := sess.ID(ticket.ID).Cols("index").Update(renumbered); err != nil {
			return fmt.Errorf("could not renumber ticket %d: %w", ticket.ID, err)
		}
		if err := storeTicketAlias20261223190000(sess, ticket, newIndexes[i]); err != nil {
			return err
		}
	}
	return nil
}

func storeTicketAlias20261223190000(sess *xorm.Session, ticket *ticketRenumber20261223190000, newIndex int64) error {
	if ticket.Index <= 0 || ticket.Index == newIndex {
		return nil
	}
	hasAlias, err := sess.Where("project_id = ? AND `index` = ?", ticket.ProjectID, ticket.Index).
		Exist(&ticketIndexAlias20261223190000{})
	if err != nil {
		return fmt.Errorf("could not check alias for project %d index %d: %w", ticket.ProjectID, ticket.Index, err)
	}
	if hasAlias {
		return nil
	}
	alias := &ticketIndexAlias20261223190000{
		ProjectID: ticket.ProjectID,
		Index:     ticket.Index,
		TicketID:  ticket.ID,
	}
	if _, err := sess.Insert(alias); err != nil {
		return fmt.Errorf("could not store alias for project %d index %d: %w", ticket.ProjectID, ticket.Index, err)
	}
	return nil
}

func updateProjectTicketCounters20261223190000(sess *xorm.Session, counts map[int64]int64) error {
	projects := []*projectID20261223190000{}
	if err := sess.Table("projects").Cols("id").Find(&projects); err != nil {
		return fmt.Errorf("could not load projects for ticket counters: %w", err)
	}
	for _, project := range projects {
		lastIndex := counts[project.ID]
		updated, err := sess.ID(project.ID).Cols("last_index").
			Update(&projectTicketCounter20261223190000{LastIndex: lastIndex})
		if err != nil {
			return fmt.Errorf("could not update ticket counter for project %d: %w", project.ID, err)
		}
		if updated == 0 {
			if _, err := sess.Insert(&projectTicketCounter20261223190000{ProjectID: project.ID, LastIndex: lastIndex}); err != nil {
				return fmt.Errorf("could not create ticket counter for project %d: %w", project.ID, err)
			}
		}
	}
	return nil
}

func migrateRenumberTicketsPerProject20261223190000(tx *xorm.Engine) error {
	sess := tx.NewSession()
	defer sess.Close()

	if err := sess.Begin(); err != nil {
		return fmt.Errorf("could not start transaction to renumber tickets: %w", err)
	}

	tickets := []*ticketRenumber20261223190000{}
	if err := sess.Find(&tickets); err != nil {
		return fmt.Errorf("could not load tickets for renumbering: %w", err)
	}

	sort.SliceStable(tickets, func(i, j int) bool {
		if tickets[i].ProjectID != tickets[j].ProjectID {
			return tickets[i].ProjectID < tickets[j].ProjectID
		}
		iDeleted := tickets[i].DeletedAt != nil && !tickets[i].DeletedAt.IsZero()
		jDeleted := tickets[j].DeletedAt != nil && !tickets[j].DeletedAt.IsZero()
		if iDeleted != jDeleted {
			return !iDeleted
		}
		if tickets[i].Index != tickets[j].Index {
			return tickets[i].Index < tickets[j].Index
		}
		return tickets[i].ID < tickets[j].ID
	})

	maxIndex := int64(0)
	for _, ticket := range tickets {
		if ticket.Index > maxIndex {
			maxIndex = ticket.Index
		}
	}

	counts := map[int64]int64{}
	start := 0
	for start < len(tickets) {
		projectID := tickets[start].ProjectID
		end := start
		for end < len(tickets) && tickets[end].ProjectID == projectID {
			end++
		}
		if err := renumberProjectTickets20261223190000(sess, tickets[start:end], maxIndex); err != nil {
			return err
		}
		counts[projectID] = int64(end - start)
		start = end
	}

	if err := updateProjectTicketCounters20261223190000(sess, counts); err != nil {
		return err
	}

	if err := sess.Commit(); err != nil {
		return fmt.Errorf("could not commit ticket renumbering: %w", err)
	}
	return nil
}
func init() {
	migrations = append(migrations, &xormigrate.Migration{
		ID:          "20261223190000",
		Description: "Renumber tickets contiguously per project, active tickets first, and record old indexes as aliases",
		Migrate:     migrateRenumberTicketsPerProject20261223190000,
		Rollback: func(_ *xorm.Engine) error {
			return nil
		},
	})
}
