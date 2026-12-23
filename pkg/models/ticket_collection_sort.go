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

type (
	sortParam struct {
		sortBy        string
		orderBy       sortOrder // asc or desc
		projectViewID int64
	}

	sortOrder string
)

const (
	ticketPropertyID            string = "id"
	ticketPropertyTitle         string = "title"
	ticketPropertyDescription   string = "description"
	ticketPropertyDone          string = "done"
	ticketPropertyDoneAt        string = "done_at"
	ticketPropertyDueDate       string = "due_date"
	ticketPropertyCreatedByID   string = "created_by_id"
	ticketPropertyProjectID     string = "project_id"
	ticketPropertyRepeatAfter   string = "repeat_after"
	ticketPropertyPriority      string = "priority"
	ticketPropertyStartDate     string = "start_date"
	ticketPropertyEndDate       string = "end_date"
	ticketPropertyHexColor      string = "hex_color"
	ticketPropertyPercentDone   string = "percent_done"
	ticketPropertyUID           string = "uid"
	ticketPropertyCreated       string = "created"
	ticketPropertyUpdated       string = "updated"
	ticketPropertyPosition      string = "position"
	ticketPropertyBucketID      string = "bucket_id"
	ticketPropertyIndex         string = "index"
	ticketPropertyProjectViewID string = "project_view_id"
	ticketPropertyAssignees     string = "assignees"
	ticketPropertyLabels        string = "labels"
	ticketPropertyReminders     string = "reminders"
	ticketPropertyCreatedBy     string = "created_by"
	// Not a ticket column: sorts by search relevance on ParadeDB. Valid for
	// sorting only, silently skipped when the database or query cannot score.
	ticketPropertyRelevance string = "relevance"
)

const (
	orderInvalid    sortOrder = "invalid"
	orderAscending  sortOrder = "asc"
	orderDescending sortOrder = "desc"
)

func (o sortOrder) String() string {
	return string(o)
}

func getSortOrderFromString(s string) sortOrder {
	if s == "asc" {
		return orderAscending
	}
	if s == "desc" {
		return orderDescending
	}
	return orderInvalid
}

func (sp *sortParam) validate() error {
	if sp.orderBy != orderDescending && sp.orderBy != orderAscending {
		return ErrInvalidSortOrder{OrderBy: sp.orderBy}
	}

	if sp.sortBy == ticketPropertyPosition && sp.projectViewID == 0 {
		return ErrMustHaveProjectViewToSortByPosition{}
	}

	// Deliberately not part of validateTicketFieldForSorting: that list doubles as
	// the filterable-field list via validateTicketField, and relevance is not filterable.
	if sp.sortBy == ticketPropertyRelevance {
		return nil
	}

	return validateTicketFieldForSorting(sp.sortBy)
}

func validateTicketFieldForSorting(fieldName string) error {
	switch fieldName {
	case
		ticketPropertyID,
		ticketPropertyTitle,
		ticketPropertyDescription,
		ticketPropertyDone,
		ticketPropertyDoneAt,
		ticketPropertyDueDate,
		ticketPropertyCreatedByID,
		ticketPropertyProjectID,
		ticketPropertyRepeatAfter,
		ticketPropertyPriority,
		ticketPropertyStartDate,
		ticketPropertyEndDate,
		ticketPropertyHexColor,
		ticketPropertyPercentDone,
		ticketPropertyUID,
		ticketPropertyCreated,
		ticketPropertyUpdated,
		ticketPropertyPosition,
		ticketPropertyBucketID,
		ticketPropertyIndex:
		return nil
	}
	return ErrInvalidTicketField{TicketField: fieldName}
}
