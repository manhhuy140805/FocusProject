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
	"strconv"
	"strings"
	"time"

	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/log"
	"code.vikunja.io/api/pkg/user"
	"code.vikunja.io/api/pkg/web"

	"xorm.io/builder"
	"xorm.io/xorm"
)

// LabelTicket represents a relation between a label and a ticket
type LabelTicket struct {
	// The unique, numeric id of this label.
	ID       int64 `xorm:"bigint autoincr not null unique pk" json:"-"`
	TicketID int64 `xorm:"bigint INDEX not null" json:"-" param:"projectticket"`
	// The label id you want to associate with a ticket.
	LabelID int64 `xorm:"bigint INDEX not null" json:"label_id" param:"label" doc:"The id of the label to associate with the ticket."`
	// A timestamp when this ticket was created. You cannot change this value.
	Created time.Time `xorm:"created not null" json:"created" readOnly:"true" doc:"A timestamp when this label was added to the ticket. You cannot change this value."`

	web.CRUDable    `xorm:"-" json:"-"`
	web.Permissions `xorm:"-" json:"-"`
}

// TableName makes a pretty table name
func (*LabelTicket) TableName() string {
	return "label_tickets"
}

// Delete deletes a label on a ticket
// @Summary Remove a label from a ticket
// @Description Remove a label from a ticket. The user needs to have write-access to the project to be able do this.
// @tags labels
// @Accept json
// @Produce json
// @Security JWTKeyAuth
// @Param ticket path int true "Ticket ID"
// @Param label path int true "Label ID"
// @Success 200 {object} models.Message "The label was successfully removed."
// @Failure 403 {object} web.HTTPError "Not allowed to remove the label."
// @Failure 404 {object} web.HTTPError "Label not found."
// @Failure 500 {object} models.Message "Internal error"
// @Router /tickets/{ticket}/labels/{label} [delete]
func (lt *LabelTicket) Delete(s *xorm.Session, auth web.Auth) (err error) {
	if _, err = lockTicketForWrite(s, auth, lt.TicketID); err != nil {
		return err
	}

	_, err = s.Delete(&LabelTicket{LabelID: lt.LabelID, TicketID: lt.TicketID})
	if err != nil {
		return err
	}

	// Bump ticket and project updated times so delta syncs and the CalDAV ctag
	// pick up the label change.
	err = updateTicketLastUpdated(s, &Ticket{ID: lt.TicketID})
	if err != nil {
		return err
	}

	err = updateProjectByTicketID(s, lt.TicketID)
	if err != nil {
		return err
	}

	return triggerTicketUpdatedEventForTicketID(s, auth, lt.TicketID)
}

// Create adds a label to a ticket
// @Summary Add a label to a ticket
// @Description Add a label to a ticket. The user needs to have write-access to the project to be able do this.
// @tags labels
// @Accept json
// @Produce json
// @Security JWTKeyAuth
// @Param ticket path int true "Ticket ID"
// @Param label body models.LabelTicket true "The label object"
// @Success 201 {object} models.LabelTicket "The created label relation object."
// @Failure 400 {object} web.HTTPError "Invalid label object provided."
// @Failure 403 {object} web.HTTPError "Not allowed to add the label."
// @Failure 404 {object} web.HTTPError "The label does not exist."
// @Failure 500 {object} models.Message "Internal error"
// @Router /tickets/{ticket}/labels [put]
func (lt *LabelTicket) Create(s *xorm.Session, auth web.Auth) (err error) {
	if _, err = lockTicketForWrite(s, auth, lt.TicketID); err != nil {
		return err
	}

	// Check if the label is already added
	exists, err := s.Exist(&LabelTicket{LabelID: lt.LabelID, TicketID: lt.TicketID})
	if err != nil {
		return err
	}
	if exists {
		return ErrLabelIsAlreadyOnTicket{lt.LabelID, lt.TicketID}
	}

	// A ticket can only carry a single label: adding one replaces the current
	// label instead of stacking onto it.
	if _, err = s.Where("ticket_id = ? AND label_id != ?", lt.TicketID, lt.LabelID).
		Delete(&LabelTicket{}); err != nil {
		return err
	}

	lt.ID = 0
	_, err = s.Insert(lt)
	if err != nil {
		return err
	}

	// Bump the ticket updated time so delta syncs pick up the label change.
	err = updateTicketLastUpdated(s, &Ticket{ID: lt.TicketID})
	if err != nil {
		return err
	}

	err = triggerTicketUpdatedEventForTicketID(s, auth, lt.TicketID)
	if err != nil {
		return err
	}

	err = updateProjectByTicketID(s, lt.TicketID)
	return
}

// ReadAll gets all labels on a ticket
// @Summary Get all labels on a ticket
// @Description Returns all labels which are assicociated with a given ticket.
// @tags labels
// @Accept json
// @Produce json
// @Param ticket path int true "Ticket ID"
// @Param page query int false "The page number. Used for pagination. If not provided, the first page of results is returned."
// @Param per_page query int false "The maximum number of items per page. Note this parameter is limited by the configured maximum of items per page."
// @Param s query string false "Search labels by label text."
// @Security JWTKeyAuth
// @Success 200 {array} models.Label "The labels"
// @Failure 500 {object} models.Message "Internal error"
// @Router /tickets/{ticket}/labels [get]
func (lt *LabelTicket) ReadAll(s *xorm.Session, a web.Auth, search string, page int, _ int) (result interface{}, resultCount int, numberOfTotalItems int64, err error) {
	// Check if the user has the permission to see the ticket
	ticket := Ticket{ID: lt.TicketID}
	canRead, _, err := ticket.CanRead(s, a)
	if err != nil {
		return nil, 0, 0, err
	}
	if !canRead {
		return nil, 0, 0, ErrNoPermissionToSeeTicket{lt.TicketID, a.GetID()}
	}

	return GetLabelsByTicketIDs(s, []int64{lt.TicketID}, []string{search}, page)
}

// LabelWithTicketID is a helper struct, contains the label + its ticket ID
type LabelWithTicketID struct {
	TicketID int64 `json:"-"`
	Label    `xorm:"extends"`
}

// GetLabelsByTicketIDs returns the labels attached to the given tickets. It runs no
// permission check; callers must have verified read access to those tickets.
func GetLabelsByTicketIDs(s *xorm.Session, ticketIDs []int64, search []string, page int) (ls []*LabelWithTicketID, resultCount int, totalEntries int64, err error) {

	// builder.In on an empty slice renders 0=1, so skip the query instead of running a guaranteed-empty one.
	if len(ticketIDs) == 0 {
		return nil, 0, 0, nil
	}

	// Get all labels associated with these tickets
	var labels []*LabelWithTicketID
	cond := builder.And(
		builder.In("label_tickets.ticket_id", ticketIDs),
		builder.NotNull{"label_tickets.label_id"},
		labelSearchCond(search),
	)

	limit, start := getLimitFromPageIndex(page, 0)

	query := s.Table("labels").
		Select("labels.*, label_tickets.ticket_id").
		Join("LEFT", "label_tickets", "label_tickets.label_id = labels.id").
		Where(cond).
		// Group by ticket id too, else a label on multiple tickets would collapse into one row.
		GroupBy("labels.id,label_tickets.ticket_id").
		OrderBy("labels.id ASC")
	if limit > 0 {
		query = query.Limit(limit, start)
	}
	err = query.Find(&labels)
	if err != nil {
		return nil, 0, 0, err
	}

	if len(labels) == 0 {
		return nil, 0, 0, nil
	}

	err = addLabelCreators(s, labels)
	if err != nil {
		return nil, 0, 0, err
	}

	if limit > 0 {
		// One row per label-ticket pair, so len(labels) isn't the distinct label count.
		totalEntries, err = s.Table("labels").
			Select("count(DISTINCT labels.id)").
			Join("LEFT", "label_tickets", "label_tickets.label_id = labels.id").
			Where(cond).
			Count(&Label{})
		if err != nil {
			return nil, 0, 0, err
		}
	} else {
		distinct := make(map[int64]bool, len(labels))
		for _, l := range labels {
			distinct[l.ID] = true
		}
		totalEntries = int64(len(distinct))
	}

	return labels, len(labels), totalEntries, err
}

// GetLabelsForUser returns every label the caller can see.
func GetLabelsForUser(s *xorm.Session, a web.Auth, search []string, page, perPage int) (ls []*LabelWithTicketID, resultCount int, totalEntries int64, err error) {

	if _, isLinkShareAuth := a.(*LinkSharing); !isLinkShareAuth {
		caller, err := user.GetFromAuth(a)
		if err != nil {
			return nil, 0, 0, err
		}
		if caller == nil || caller.ID < 1 {
			return nil, 0, 0, user.ErrUserDoesNotExist{}
		}
	}

	visible, err := labelVisibleCond(s, a)
	if err != nil {
		return nil, 0, 0, err
	}

	cond := builder.And(visible, labelSearchCond(search))

	limit, start := getLimitFromPageIndex(page, perPage)

	var labels []*LabelWithTicketID
	query := s.Table("labels").
		Select("labels.*").
		Where(cond).
		OrderBy("labels.id ASC")
	if limit > 0 {
		query = query.Limit(limit, start)
	}
	err = query.Find(&labels)
	if err != nil {
		return nil, 0, 0, err
	}

	if len(labels) == 0 && start == 0 {
		return nil, 0, 0, nil
	}

	err = addLabelCreators(s, labels)
	if err != nil {
		return nil, 0, 0, err
	}

	// A non-full page is the last one, so start+len(labels) is already the total.
	totalEntries = int64(start + len(labels))
	if limit > 0 && (len(labels) == limit || len(labels) == 0) {
		totalEntries, err = s.Table("labels").Where(cond).Count(&Label{})
		if err != nil {
			return nil, 0, 0, err
		}
	}

	return labels, len(labels), totalEntries, nil
}

func labelSearchCond(searches []string) builder.Cond {
	ids := []int64{}

	for _, search := range searches {
		search = strings.Trim(search, " ")
		if search == "" {
			continue
		}

		vals := strings.Split(search, ",")
		for _, val := range vals {
			v, err := strconv.ParseInt(val, 10, 64)
			if err != nil {
				log.Debugf("Label search string part '%s' is not a number: %s", val, err)
				continue
			}
			ids = append(ids, v)
		}
	}

	if len(ids) > 0 {
		return builder.In("labels.id", ids)
	}

	var searchcond builder.Cond
	for _, search := range searches {
		search = strings.Trim(search, " ")
		if search == "" {
			continue
		}

		// Qualified with the table name: the per-ticket query joins label_tickets.
		searchcond = builder.Or(searchcond, db.MultiFieldSearchWithTableAlias([]string{"title", "description"}, search, "labels"))
	}

	return searchcond
}

func addLabelCreators(s *xorm.Session, labels []*LabelWithTicketID) (err error) {
	useridSet := make(map[int64]struct{}, len(labels))
	for _, l := range labels {
		useridSet[l.CreatedByID] = struct{}{}
	}
	if len(useridSet) == 0 {
		return nil
	}

	userids := make([]int64, 0, len(useridSet))
	for id := range useridSet {
		userids = append(userids, id)
	}

	users, err := user.GetUsersByIDs(s, userids)
	if err != nil {
		return err
	}

	for in, l := range labels {
		if createdBy, has := users[l.CreatedByID]; has {
			labels[in].CreatedBy = createdBy
		}
	}

	return nil
}

// Create or update a bunch of ticket labels
func (t *Ticket) UpdateTicketLabels(s *xorm.Session, creator web.Auth, labels []*Label) (err error) {

	// If we don't have any new labels, delete everything right away. Saves us some hassle.
	if len(labels) == 0 && len(t.Labels) > 0 {
		_, err = s.Where("ticket_id = ?", t.ID).
			Delete(LabelTicket{})
		return err
	}

	// If we didn't change anything (from 0 to zero) don't do anything.
	if len(labels) == 0 && len(t.Labels) == 0 {
		return nil
	}

	// A ticket can only carry a single label. The frontend already replaces the
	// current label when adding a new one; this cap also converges API clients
	// (and legacy multi-label tickets) to exactly one label per ticket on every
	// write. The last label wins, since callers append the newly picked label
	// at the end of the payload.
	if len(labels) > 1 {
		labels = labels[len(labels)-1:]
	}

	// Make a hashmap of the new labels for easier comparison
	newLabels := make(map[int64]*Label, len(labels))
	for _, newLabel := range labels {
		newLabels[newLabel.ID] = newLabel
	}

	// Get old labels to delete
	var found bool
	var labelsToDelete []int64
	oldLabels := make(map[int64]*Label, len(t.Labels))
	allLabels := t.Labels
	t.Labels = []*Label{} // We re-empty our labels struct here because we want it to be fully empty so we can put in all the actual labels.
	for _, oldLabel := range allLabels {
		found = false
		if newLabels[oldLabel.ID] != nil {
			found = true // If a new label is already in the project with old labels
		}

		// Put all labels which are only on the old project to the trash
		if !found {
			labelsToDelete = append(labelsToDelete, oldLabel.ID)
		} else {
			t.Labels = append(t.Labels, oldLabel)
		}

		// Put it in a project with all old labels, just using the loop here
		oldLabels[oldLabel.ID] = oldLabel
	}

	// Delete all labels not passed
	if len(labelsToDelete) > 0 {
		_, err = s.In("label_id", labelsToDelete).
			And("ticket_id = ?", t.ID).
			Delete(LabelTicket{})
		if err != nil {
			return err
		}
	}

	// Loop through our labels and add them
	for _, l := range labels {
		// Check if the label is already added on the ticket and only add it if not
		if oldLabels[l.ID] != nil {
			// continue outer loop
			continue
		}

		// Add the new label
		label, err := getLabelByIDSimple(s, l.ID)
		if err != nil {
			return err
		}

		// Check if the user has the permissions to see the label he is about to add
		hasAccessToLabel, _, err := label.hasAccessToLabel(s, creator)
		if err != nil {
			return err
		}
		if !hasAccessToLabel {
			return ErrUserHasNoAccessToLabel{LabelID: l.ID, UserID: creator.GetID()}
		}

		// Insert it
		_, err = s.Insert(&LabelTicket{
			LabelID:  l.ID,
			TicketID: t.ID,
		})
		if err != nil {
			return err
		}
		t.Labels = append(t.Labels, label)
	}

	err = triggerTicketUpdatedEventForTicketID(s, creator, t.ID)
	if err != nil {
		return
	}

	err = updateProjectLastUpdated(s, &Project{ID: t.ProjectID})
	return
}

// LabelTicketBulk is a helper struct to update a bunch of labels at once
type LabelTicketBulk struct {
	// All labels you want to update at once.
	Labels   []*Label `json:"labels" doc:"The complete set of labels the ticket should have after the call. Any label currently on the ticket that is not in this list is removed; any label in the list that is not yet on the ticket is added. You must be able to see every label you attach."`
	TicketID int64    `json:"-" param:"projectticket"`

	web.CRUDable    `json:"-"`
	web.Permissions `json:"-"`
}

// Create updates a bunch of labels on a ticket at once
// @Summary Update all labels on a ticket.
// @Description Updates all labels on a ticket. Every label which is not passed but exists on the ticket will be deleted. Every label which does not exist on the ticket will be added. All labels which are passed and already exist on the ticket won't be touched.
// @tags labels
// @Accept json
// @Produce json
// @Security JWTKeyAuth
// @Param label body models.LabelTicketBulk true "The array of labels"
// @Param ticketID path int true "Ticket ID"
// @Success 201 {object} models.LabelTicketBulk "The updated labels object."
// @Failure 400 {object} web.HTTPError "Invalid label object provided."
// @Failure 500 {object} models.Message "Internal error"
// @Router /tickets/{ticketID}/labels/bulk [post]
func (ltb *LabelTicketBulk) Create(s *xorm.Session, a web.Auth) (err error) {
	ticket, err := lockTicketForWrite(s, a, ltb.TicketID)
	if err != nil {
		return
	}
	labels, _, _, err := GetLabelsByTicketIDs(s, []int64{ltb.TicketID}, nil, 0)
	if err != nil {
		return err
	}
	for i := range labels {
		ticket.Labels = append(ticket.Labels, &labels[i].Label)
	}
	return ticket.UpdateTicketLabels(s, a, ltb.Labels)
}
