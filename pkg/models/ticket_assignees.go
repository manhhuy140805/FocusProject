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

	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/events"
	"code.vikunja.io/api/pkg/user"
	"code.vikunja.io/api/pkg/web"

	"xorm.io/builder"
	"xorm.io/xorm"
)

// TicketAssginee represents an assignment of a user to a ticket
type TicketAssginee struct {
	ID       int64     `xorm:"bigint autoincr not null unique pk" json:"-"`
	TicketID int64     `xorm:"bigint INDEX not null" json:"-" param:"projectticket"`
	UserID   int64     `xorm:"bigint INDEX not null" json:"user_id" param:"user" doc:"The id of the user to assign to the ticket. The user must have access to the ticket's project."`
	Created  time.Time `xorm:"created not null" json:"created" readOnly:"true" doc:"A timestamp when this assignment was created. You cannot change this value."`

	web.CRUDable    `xorm:"-" json:"-"`
	web.Permissions `xorm:"-" json:"-"`
}

// TableName makes a pretty table name
func (*TicketAssginee) TableName() string {
	return "ticket_assignees"
}

// TicketAssigneeWithUser is a helper type to deal with user joins
type TicketAssigneeWithUser struct {
	TicketID  int64
	user.User `xorm:"extends"`
}

func getRawTicketAssigneesForTickets(s *xorm.Session, ticketIDs []int64) (ticketAssignees []*TicketAssigneeWithUser, err error) {
	ticketAssignees = []*TicketAssigneeWithUser{}
	err = s.Table("ticket_assignees").
		Select("ticket_id, users.*").
		In("ticket_id", ticketIDs).
		Join("INNER", "users", "ticket_assignees.user_id = users.id").
		Find(&ticketAssignees)
	return
}

// Create or update a bunch of ticket assignees
func (t *Ticket) updateTicketAssignees(s *xorm.Session, assignees []*user.User, doer web.Auth) (err error) {

	// Load the current assignees
	currentAssignees, err := getRawTicketAssigneesForTickets(s, []int64{t.ID})
	if err != nil {
		return err
	}

	t.Assignees = make([]*user.User, 0, len(currentAssignees))
	for i := range currentAssignees {
		t.Assignees = append(t.Assignees, &currentAssignees[i].User)
	}

	// If we don't have any new assignees, delete everything right away. Saves us some hassle.
	if len(assignees) == 0 && len(t.Assignees) > 0 {
		_, err = s.Where("ticket_id = ?", t.ID).
			Delete(&TicketAssginee{})
		t.setTicketAssignees(assignees)
		return err
	}

	// If we didn't change anything (from 0 to zero) don't do anything.
	if len(assignees) == 0 && len(t.Assignees) == 0 {
		return nil
	}

	// Make a hashmap of the new assignees for easier comparison
	newAssignees := make(map[int64]*user.User, len(assignees))
	for _, newAssignee := range assignees {
		newAssignees[newAssignee.ID] = newAssignee
	}

	// Get old assignees to delete
	var found bool
	var assigneesToDelete []int64
	oldAssignees := make(map[int64]*user.User, len(t.Assignees))
	for _, oldAssignee := range t.Assignees {
		found = false
		if newAssignees[oldAssignee.ID] != nil {
			found = true // If a new assignee is already in the project with old assignees
		}

		// Put all assignees which are only on the old project to the trash
		if !found {
			assigneesToDelete = append(assigneesToDelete, oldAssignee.ID)
		}

		oldAssignees[oldAssignee.ID] = oldAssignee
	}

	// Delete all assignees not passed
	if len(assigneesToDelete) > 0 {
		_, err = s.In("user_id", assigneesToDelete).
			And("ticket_id = ?", t.ID).
			Delete(&TicketAssginee{})
		if err != nil {
			return err
		}
	}

	// Get the project to perform later checks
	project, err := GetProjectSimpleByID(s, t.ProjectID)
	if err != nil {
		return
	}

	// Loop through our users and add them
	for _, u := range assignees {
		// Check if the user is already assigned and assign him only if not
		if oldAssignees[u.ID] != nil {
			// continue outer loop
			continue
		}

		// Add the new assignee
		err = t.addNewAssigneeByID(s, u.ID, project, doer)
		if err != nil {
			return err
		}
	}

	t.setTicketAssignees(assignees)

	err = updateProjectLastUpdated(s, &Project{ID: t.ProjectID})
	return
}

// Small helper functions to set the new assignees in various places
func (t *Ticket) setTicketAssignees(assignees []*user.User) {
	if len(assignees) == 0 {
		t.Assignees = nil
		return
	}
	t.Assignees = assignees
}

// Delete a ticket assignee
// @Summary Delete an assignee
// @Description Un-assign a user from a ticket.
// @tags assignees
// @Accept json
// @Produce json
// @Security JWTKeyAuth
// @Param ticketID path int true "Ticket ID"
// @Param userID path int true "Assignee user ID"
// @Success 200 {object} models.Message "The assignee was successfully deleted."
// @Failure 403 {object} web.HTTPError "Not allowed to delete the assignee."
// @Failure 500 {object} models.Message "Internal error"
// @Router /tickets/{ticketID}/assignees/{userID} [delete]
func (la *TicketAssginee) Delete(s *xorm.Session, a web.Auth) (err error) {
	if _, err = lockTicketForWrite(s, a, la.TicketID); err != nil {
		return err
	}

	_, err = s.Delete(&TicketAssginee{TicketID: la.TicketID, UserID: la.UserID})
	if err != nil {
		return err
	}

	err = updateProjectByTicketID(s, la.TicketID)
	if err != nil {
		return err
	}

	doer := doerFromAuth(s, a)
	ticket, err := GetTicketByIDSimple(s, la.TicketID)
	if err != nil {
		return err
	}

	events.DispatchOnCommit(s, &TicketAssigneeDeletedEvent{
		Ticket:   &ticket,
		Assignee: &user.User{ID: la.UserID},
		Doer:     doer,
	})
	events.DispatchOnCommit(s, &TicketUpdatedEvent{
		Ticket: &ticket,
		Doer:   doer,
	})
	return nil
}

// Create adds a new assignee to a ticket
// @Summary Add a new assignee to a ticket
// @Description Adds a new assignee to a ticket. The assignee needs to have access to the project, the doer must be able to edit this ticket.
// @tags assignees
// @Accept json
// @Produce json
// @Security JWTKeyAuth
// @Param assignee body models.TicketAssginee true "The assingee object"
// @Param ticketID path int true "Ticket ID"
// @Success 201 {object} models.TicketAssginee "The created assingee object."
// @Failure 400 {object} web.HTTPError "Invalid assignee object provided."
// @Failure 500 {object} models.Message "Internal error"
// @Router /tickets/{ticketID}/assignees [put]
func (la *TicketAssginee) Create(s *xorm.Session, a web.Auth) (err error) {

	locked, err := lockTicketForWrite(s, a, la.TicketID)
	if err != nil {
		return err
	}
	project, err := GetProjectSimpleByID(s, locked.ProjectID)
	if err != nil {
		return
	}

	ticket := &Ticket{ID: la.TicketID}
	return ticket.addNewAssigneeByID(s, la.UserID, project, a)
}

func (t *Ticket) addNewAssigneeByID(s *xorm.Session, newAssigneeID int64, project *Project, auth web.Auth) (err error) {
	// Check if the user exists and has access to the project
	newAssignee, err := user.GetUserByID(s, newAssigneeID)
	if err != nil {
		return err
	}
	canRead, _, err := project.CanRead(s, newAssignee)
	if err != nil {
		return err
	}
	if !canRead {
		return ErrUserDoesNotHaveAccessToProject{project.ID, newAssigneeID}
	}

	exist, err := s.
		Where("ticket_id = ? AND user_id = ?", t.ID, newAssigneeID).
		Exist(&TicketAssginee{})
	if err != nil {
		return err
	}
	if exist {
		return &ErrUserAlreadyAssigned{
			UserID:   newAssigneeID,
			TicketID: t.ID,
		}
	}

	_, err = s.Insert(&TicketAssginee{
		TicketID: t.ID,
		UserID:   newAssigneeID,
	})
	if err != nil {
		return err
	}

	err = subscribeUserImplicitly(s, SubscriptionEntityTicket, t.ID, newAssignee)
	if err != nil {
		return err
	}

	doer := doerFromAuth(s, auth)
	ticket, err := GetTicketByIDSimple(s, t.ID)
	if err != nil {
		return err
	}
	events.DispatchOnCommit(s, &TicketAssigneeCreatedEvent{
		Ticket:   &ticket,
		Assignee: newAssignee,
		Doer:     doer,
	})
	events.DispatchOnCommit(s, &TicketUpdatedEvent{
		Ticket: &ticket,
		Doer:   doer,
	})

	err = updateProjectLastUpdated(s, &Project{ID: t.ProjectID})
	return
}

// ReadAll gets all assignees for a ticket
// @Summary Get all assignees for a ticket
// @Description Returns an array with all assignees for this ticket.
// @tags assignees
// @Accept json
// @Produce json
// @Param page query int false "The page number. Used for pagination. If not provided, the first page of results is returned."
// @Param per_page query int false "The maximum number of items per page. Note this parameter is limited by the configured maximum of items per page."
// @Param s query string false "Search assignees by their username."
// @Param ticketID path int true "Ticket ID"
// @Security JWTKeyAuth
// @Success 200 {array} user.User "The assignees"
// @Failure 500 {object} models.Message "Internal error"
// @Router /tickets/{ticketID}/assignees [get]
func (la *TicketAssginee) ReadAll(s *xorm.Session, a web.Auth, search string, page int, perPage int) (result interface{}, resultCount int, numberOfTotalItems int64, err error) {
	ticket, err := GetProjectSimpleByTicketID(s, la.TicketID)
	if err != nil {
		return nil, 0, 0, err
	}

	can, _, err := ticket.CanRead(s, a)
	if err != nil {
		return nil, 0, 0, err
	}
	if !can {
		return nil, 0, 0, ErrGenericForbidden{}
	}
	limit, start := getLimitFromPageIndex(page, perPage)

	// Resolve IDs through GetUsersByIDs so email addresses stay blanked.
	var assigneeIDs []int64
	query := s.Table("ticket_assignees").
		Select("ticket_assignees.user_id").
		Join("INNER", "users", "ticket_assignees.user_id = users.id").
		Where(builder.And(
			builder.Eq{"ticket_id": la.TicketID},
			db.ILIKE("users.username", search),
		))
	if limit > 0 {
		query = query.Limit(limit, start)
	}
	err = query.Find(&assigneeIDs)
	if err != nil {
		return nil, 0, 0, err
	}

	usersByIDs, err := user.GetUsersByIDs(s, assigneeIDs)
	if err != nil {
		return nil, 0, 0, err
	}
	var ticketAssignees []*user.User
	for _, id := range assigneeIDs {
		if u, ok := usersByIDs[id]; ok {
			ticketAssignees = append(ticketAssignees, u)
		}
	}

	numberOfTotalItems, err = s.Table("ticket_assignees").
		Join("INNER", "users", "ticket_assignees.user_id = users.id").
		Where(builder.And(
			builder.Eq{"ticket_id": la.TicketID},
			db.ILIKE("users.username", search),
		)).
		Count(&TicketAssginee{})
	return ticketAssignees, len(ticketAssignees), numberOfTotalItems, err
}

// BulkAssignees is a helper struct used to update multiple assignees at once.
type BulkAssignees struct {
	// A project with all assignees
	Assignees []*user.User `json:"assignees" doc:"The full set of users to assign to the ticket. This replaces the ticket's current assignees: users not in this list are unassigned. Pass an empty array to unassign everyone. Each user must have access to the ticket's project."`
	TicketID  int64        `json:"-" param:"projectticket"`

	web.CRUDable    `json:"-"`
	web.Permissions `json:"-"`
}

// Create adds new assignees to a ticket
// @Summary Add multiple new assignees to a ticket
// @Description Adds multiple new assignees to a ticket. The assignee needs to have access to the project, the doer must be able to edit this ticket. Every user not in the project will be unassigned from the ticket, pass an empty array to unassign everyone.
// @tags assignees
// @Accept json
// @Produce json
// @Security JWTKeyAuth
// @Param assignee body models.BulkAssignees true "The array of assignees"
// @Param ticketID path int true "Ticket ID"
// @Success 201 {object} models.TicketAssginee "The created assingees object."
// @Failure 400 {object} web.HTTPError "Invalid assignee object provided."
// @Failure 500 {object} models.Message "Internal error"
// @Router /tickets/{ticketID}/assignees/bulk [post]
func (ba *BulkAssignees) Create(s *xorm.Session, a web.Auth) (err error) {
	ticket, err := lockTicketForWrite(s, a, ba.TicketID)
	if err != nil {
		return
	}
	assignees, err := getRawTicketAssigneesForTickets(s, []int64{ticket.ID})
	if err != nil {
		return err
	}
	for i := range assignees {
		ticket.Assignees = append(ticket.Assignees, &assignees[i].User)
	}

	err = ticket.updateTicketAssignees(s, ba.Assignees, a)
	return
}
