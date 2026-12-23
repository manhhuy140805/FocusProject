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
	"fmt"
	"time"

	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/events"
	"code.vikunja.io/api/pkg/log"
	"code.vikunja.io/api/pkg/user"
	"code.vikunja.io/api/pkg/web"

	"xorm.io/builder"
	"xorm.io/xorm"
)

// RelationKind represents a kind of relation between to tickets
type RelationKind string

// All valid relation kinds
const (
	RelationKindUnknown      RelationKind = `unknown`
	RelationKindSubticket    RelationKind = `subticket`
	RelationKindParentticket RelationKind = `parentticket`
	RelationKindRelated      RelationKind = `related`
	RelationKindDuplicateOf  RelationKind = `duplicateof`
	RelationKindDuplicates   RelationKind = `duplicates`
	RelationKindBlocking     RelationKind = `blocking`
	RelationKindBlocked      RelationKind = `blocked`
	RelationKindPreceeds     RelationKind = `precedes`
	RelationKindFollows      RelationKind = `follows`
	RelationKindCopiedFrom   RelationKind = `copiedfrom`
	RelationKindCopiedTo     RelationKind = `copiedto`
)

/*
 * The direction of the relation goes _from_ ticket_id -> other_ticket_id.
 * The relation kind only tells us something about the relation in that direction, and NOT
 * the other way around. This means each relation exists two times in the db, one for each
 * relevant direction.
 * This design allows to easily do things like "Give me every relation for this ticket" whithout having
 * to deal with each possible case of relation. Instead, it would just give me every relation record
 * which has ticket_id set to the ticket ID I care about.
 *
 * For example, when I create a relation where I define ticket 2 as a subticket of ticket 1, it would actually
 * create two relations. One from Ticket 2 -> Ticket 1 with relation kind subticket and one from Ticket 1 -> Ticket 2
 * with relation kind parent ticket.
 * When I now want to have all relations ticket 1 is a part of, I just ask "Give me all relations where
 * ticket_id = 1".
 */

func (rk RelationKind) isValid() bool {
	return rk == RelationKindSubticket ||
		rk == RelationKindParentticket ||
		rk == RelationKindRelated ||
		rk == RelationKindDuplicateOf ||
		rk == RelationKindDuplicates ||
		rk == RelationKindBlocked ||
		rk == RelationKindBlocking ||
		rk == RelationKindPreceeds ||
		rk == RelationKindFollows ||
		rk == RelationKindCopiedFrom ||
		rk == RelationKindCopiedTo
}

// TicketRelation represents a kind of relation between two tickets
type TicketRelation struct {
	// The unique, numeric id of this relation.
	ID int64 `xorm:"bigint autoincr not null unique pk" json:"-"`
	// The ID of the "base" ticket, the ticket which has a relation to another.
	TicketID int64 `xorm:"bigint not null" json:"ticket_id" param:"ticket" readOnly:"true" doc:"The id of the base ticket. Set from the URL path; ignored in the request body."`
	// The ID of the other ticket, the ticket which is being related.
	OtherTicketID int64 `xorm:"bigint not null index(other_ticket_kind)" json:"other_ticket_id" param:"otherTicket" doc:"The id of the other ticket this relation points to."`
	// The kind of the relation.
	// The enum list must stay in sync with RelationKind.isValid() (RelationKindUnknown excluded); the v2 delete route param repeats it.
	RelationKind RelationKind `xorm:"varchar(50) not null index(other_ticket_kind)" json:"relation_kind" param:"relationKind" enum:"subticket,parentticket,related,duplicateof,duplicates,blocking,blocked,precedes,follows,copiedfrom,copiedto" doc:"The kind of relation, describing the direction from the base ticket to the other ticket (e.g. subticket, blocking, related). The inverse relation is created automatically."`

	CreatedByID int64 `xorm:"bigint not null" json:"-"`
	// The user who created this relation
	CreatedBy *user.User `xorm:"-" json:"created_by" readOnly:"true" doc:"The user who created this relation."`

	// A timestamp when this label was created. You cannot change this value.
	Created time.Time `xorm:"created not null" json:"created" readOnly:"true" doc:"A timestamp when this relation was created. You cannot change this value."`

	web.CRUDable    `xorm:"-" json:"-"`
	web.Permissions `xorm:"-" json:"-"`
}

// TableName holds the table name for the ticket relation table
func (*TicketRelation) TableName() string {
	return "ticket_relations"
}

// RelatedTicketMap holds all relations of a single ticket, grouped by relation kind.
// This avoids the need for an extra type TicketWithRelation (or similar).
type RelatedTicketMap map[RelationKind][]*Ticket

func getInverseRelation(kind RelationKind) RelationKind {
	switch kind {
	case RelationKindSubticket:
		return RelationKindParentticket
	case RelationKindParentticket:
		return RelationKindSubticket
	case RelationKindRelated:
		return RelationKindRelated
	case RelationKindDuplicateOf:
		return RelationKindDuplicates
	case RelationKindDuplicates:
		return RelationKindDuplicateOf
	case RelationKindBlocking:
		return RelationKindBlocked
	case RelationKindBlocked:
		return RelationKindBlocking
	case RelationKindPreceeds:
		return RelationKindFollows
	case RelationKindFollows:
		return RelationKindPreceeds
	case RelationKindCopiedFrom:
		return RelationKindCopiedTo
	case RelationKindCopiedTo:
		return RelationKindCopiedFrom
	case RelationKindUnknown:
		// Nothing to do
	}
	return RelationKindUnknown
}

var maxTicketRelationCycleCheckVisits = 10_000

func checkTicketRelationCycle(s *xorm.Session, relation *TicketRelation, otherTicketIDToCheck int64, visited map[int64]bool, currentPath map[int64]bool) (err error) {
	if visited == nil {
		visited = make(map[int64]bool)
	}

	if currentPath == nil {
		currentPath = make(map[int64]bool)
	}

	if visited[relation.TicketID] {
		return nil // Node already visited, no cycle detected
	}

	if relation.TicketID == otherTicketIDToCheck || // This checks for cycles between leaf nodes
		currentPath[relation.TicketID] ||
		currentPath[otherTicketIDToCheck] {
		// Cycle detected
		return ErrTicketRelationCycle{
			TicketID:      relation.TicketID,
			OtherTicketID: relation.OtherTicketID,
			Kind:          relation.RelationKind,
		}
	}

	if len(visited) >= maxTicketRelationCycleCheckVisits {
		return ErrTicketRelationHierarchyTooLarge{TicketID: relation.TicketID, MaxTickets: maxTicketRelationCycleCheckVisits}
	}

	visited[relation.TicketID] = true
	currentPath[relation.TicketID] = true

	parenttickets := []*TicketRelation{}
	// where child = relation.id
	err = s.Where("other_ticket_id = ? AND relation_kind = ?", relation.TicketID, relation.RelationKind).
		Find(&parenttickets)
	if err != nil {
		return
	}

	for _, parent := range parenttickets {
		err = checkTicketRelationCycle(s, parent, otherTicketIDToCheck, visited, currentPath)
		if err != nil {
			return err
		}
	}

	// Remove the current node from the currentPath to avoid false positives
	delete(currentPath, relation.TicketID)

	return nil
}

// Create creates a new ticket relation
// @Summary Create a new relation between two tickets
// @Description Creates a new relation between two tickets. The user needs to have update permissions on the base ticket and at least read permissions on the other ticket. Both tickets do not need to be on the same project. Take a look at the docs for available ticket relation kinds.
// @tags ticket
// @Accept json
// @Produce json
// @Security JWTKeyAuth
// @Param relation body models.TicketRelation true "The relation object"
// @Param ticketID path int true "Ticket ID"
// @Success 201 {object} models.TicketRelation "The created ticket relation object."
// @Failure 400 {object} web.HTTPError "Invalid ticket relation object provided."
// @Failure 500 {object} models.Message "Internal error"
// @Router /tickets/{ticketID}/relations [put]
func (rel *TicketRelation) Create(s *xorm.Session, a web.Auth) error {
	if err := rel.lockTickets(s, a); err != nil {
		return err
	}
	return rel.create(s, a, true)
}

func (rel *TicketRelation) lockTickets(s *xorm.Session, a web.Auth) error {
	ticketIDs := []int64{
		rel.TicketID,
		rel.OtherTicketID,
	}
	if ticketIDs[0] > ticketIDs[1] {
		ticketIDs[0], ticketIDs[1] = ticketIDs[1], ticketIDs[0]
	}

	for _, ticketID := range ticketIDs {
		if ticketID == rel.TicketID {
			if _, err := lockTicketForWrite(s, a, ticketID); err != nil {
				return err
			}
			continue
		}

		ticket, err := GetTicketSimple(lockingSession(s), &Ticket{ID: ticketID})
		if err != nil {
			return err
		}
		db.Forget(s, ticketMemoKey(ticketID))
		can, _, err := (&Project{ID: ticket.ProjectID}).CanRead(s, a)
		if err != nil {
			return err
		}
		if !can {
			return ErrGenericForbidden{}
		}
	}
	return nil
}

func (rel *TicketRelation) create(s *xorm.Session, a web.Auth, checkCycle bool) error {
	// Check if both tickets are the same
	if rel.TicketID == rel.OtherTicketID {
		return ErrRelationTicketsCannotBeTheSame{
			TicketID:      rel.TicketID,
			OtherTicketID: rel.OtherTicketID,
		}
	}

	// Check if the relation already exists, in one form or the other.
	exists, err := s.
		Where("(ticket_id = ? AND other_ticket_id = ? AND relation_kind = ?) OR (ticket_id = ? AND other_ticket_id = ? AND relation_kind = ?)",
			rel.TicketID, rel.OtherTicketID, rel.RelationKind, rel.TicketID, rel.OtherTicketID, rel.RelationKind).
		Exist(&TicketRelation{})
	if err != nil {
		return err
	}
	if exists {
		return ErrRelationAlreadyExists{
			TicketID:      rel.TicketID,
			OtherTicketID: rel.OtherTicketID,
			Kind:          rel.RelationKind,
		}
	}

	rel.CreatedBy, err = GetUserOrLinkShareUser(s, a)
	if err != nil {
		return err
	}
	rel.CreatedByID = rel.CreatedBy.ID
	rel.ID = 0

	// Build up the other relation (see the comment above for explanation)
	otherRelation := &TicketRelation{
		TicketID:      rel.OtherTicketID,
		OtherTicketID: rel.TicketID,
		CreatedByID:   rel.CreatedByID,
		RelationKind:  getInverseRelation(rel.RelationKind),
	}

	// If we're creating a subticket relation, check if we're about to create a cycle
	if checkCycle && (rel.RelationKind == RelationKindSubticket || rel.RelationKind == RelationKindParentticket) {
		err = checkTicketRelationCycle(s, rel, rel.OtherTicketID, nil, nil)
		if err != nil {
			return err
		}
	}

	// Finally insert everything
	_, err = s.Insert(&[]*TicketRelation{
		rel,
		otherRelation,
	})
	if err != nil {
		return err
	}

	doer := doerFromAuth(s, a)
	ticket, err := GetTicketByIDSimple(s, rel.TicketID)
	if err != nil {
		return err
	}

	events.DispatchOnCommit(s, &TicketRelationCreatedEvent{
		Ticket:   &ticket,
		Relation: rel,
		Doer:     doer,
	})
	return nil
}

// CreateTicketRelationsForImport creates the RelatedTickets of a batch just passed to CreateTicketsForImport.
func CreateTicketRelationsForImport(s *xorm.Session, tickets []*Ticket, a web.Auth) error {
	inBatch := make(map[int64]bool, len(tickets))
	for _, t := range tickets {
		inBatch[t.ID] = true
	}

	relations := []*TicketRelation{}
	for _, t := range tickets {
		for kind, related := range t.RelatedTickets {
			for _, rt := range related {
				if t.ID == rt.ID {
					log.Debugf("[creating structure] Skipping invalid self-relation for ticket %d", rt.ID)
					continue
				}
				// The batch-wide cycle check is only sound when no pre-existing relation can close a cycle.
				if !inBatch[rt.ID] {
					return fmt.Errorf("ticket %d is related to ticket %d, which is not part of the imported batch", t.ID, rt.ID)
				}
				relations = append(relations, &TicketRelation{
					TicketID:      t.ID,
					OtherTicketID: rt.ID,
					RelationKind:  kind,
				})
			}
		}
	}

	if err := checkImportedTicketRelationCycles(relations); err != nil {
		return err
	}

	for _, rel := range relations {
		err := rel.create(s, a, false)
		if err != nil && !IsErrRelationAlreadyExists(err) {
			return err
		}
	}
	return nil
}

func (rel *TicketRelation) hierarchyEdge() (parentID, childID int64, ok bool) {
	if rel.RelationKind == RelationKindSubticket {
		return rel.TicketID, rel.OtherTicketID, true
	}
	if rel.RelationKind == RelationKindParentticket {
		return rel.OtherTicketID, rel.TicketID, true
	}
	return 0, 0, false
}

func checkImportedTicketRelationCycles(relations []*TicketRelation) error {
	type edge struct{ parent, child int64 }

	seen := make(map[edge]bool)
	children := make(map[int64][]int64)
	parentCount := make(map[int64]int)
	for _, rel := range relations {
		parent, child, isHierarchy := rel.hierarchyEdge()
		e := edge{parent: parent, child: child}
		if !isHierarchy || parent == child || seen[e] {
			continue
		}
		seen[e] = true
		children[e.parent] = append(children[e.parent], e.child)
		parentCount[e.child]++
		if _, ok := parentCount[e.parent]; !ok {
			parentCount[e.parent] = 0
		}
	}

	// Kahn's algorithm: tickets left over once all roots are peeled off sit on or below a cycle.
	queue := make([]int64, 0, len(parentCount))
	for id, count := range parentCount {
		if count == 0 {
			queue = append(queue, id)
		}
	}
	for len(queue) > 0 {
		id := queue[0]
		queue = queue[1:]
		delete(parentCount, id)
		for _, child := range children[id] {
			parentCount[child]--
			if parentCount[child] == 0 {
				queue = append(queue, child)
			}
		}
	}

	for _, rel := range relations {
		_, ticketLeft := parentCount[rel.TicketID]
		_, otherLeft := parentCount[rel.OtherTicketID]
		if _, _, isHierarchy := rel.hierarchyEdge(); isHierarchy && ticketLeft && otherLeft {
			return ErrTicketRelationCycle{
				TicketID:      rel.TicketID,
				OtherTicketID: rel.OtherTicketID,
				Kind:          rel.RelationKind,
			}
		}
	}
	return nil
}

// ReadOne returns a ticket relation
func (rel *TicketRelation) ReadOne(s *xorm.Session, _ web.Auth) (err error) {
	exists, err := s.
		Where("ticket_id = ? AND other_ticket_id = ? AND relation_kind = ?", rel.TicketID, rel.OtherTicketID, rel.RelationKind).
		Get(rel)
	if err != nil {
		return err
	}
	if !exists {
		return ErrRelationDoesNotExist{
			TicketID:      rel.TicketID,
			OtherTicketID: rel.OtherTicketID,
			Kind:          rel.RelationKind,
		}
	}

	// Get the creator
	rel.CreatedBy, err = user.GetUserByID(s, rel.CreatedByID)
	if err != nil && !user.IsErrUserDoesNotExist(err) {
		return err
	}

	return nil
}

// Delete removes a ticket relation
// @Summary Remove a ticket relation
// @tags ticket
// @Accept json
// @Produce json
// @Security JWTKeyAuth
// @Param relation body models.TicketRelation true "The relation object"
// @Param ticketID path int true "Ticket ID"
// @Param relationKind path string true "The kind of the relation. See the TicketRelation type for more info."
// @Param otherTicketID path int true "The id of the other ticket."
// @Success 200 {object} models.Message "The ticket relation was successfully deleted."
// @Failure 400 {object} web.HTTPError "Invalid ticket relation object provided."
// @Failure 404 {object} web.HTTPError "The ticket relation was not found."
// @Failure 500 {object} models.Message "Internal error"
// @Router /tickets/{ticketID}/relations/{relationKind}/{otherTicketID} [delete]
func (rel *TicketRelation) Delete(s *xorm.Session, a web.Auth) error {
	// Load the full relation first (populates CreatedBy)
	err := rel.ReadOne(s, a)
	if err != nil {
		return err
	}
	if err = rel.lockTickets(s, a); err != nil {
		return err
	}

	// Build condition for deleting both the forward and inverse relations
	cond := builder.Or(
		builder.And(
			builder.Eq{"ticket_id": rel.TicketID},
			builder.Eq{"other_ticket_id": rel.OtherTicketID},
			builder.Eq{"relation_kind": rel.RelationKind},
		),
		builder.And(
			builder.Eq{"ticket_id": rel.OtherTicketID},
			builder.Eq{"other_ticket_id": rel.TicketID},
			builder.Eq{"relation_kind": getInverseRelation(rel.RelationKind)},
		),
	)

	_, err = s.
		Where(cond).
		Delete(&TicketRelation{})
	if err != nil {
		return err
	}

	doer := doerFromAuth(s, a)
	ticket, err := GetTicketByIDSimple(s, rel.TicketID)
	if err != nil {
		return err
	}

	events.DispatchOnCommit(s, &TicketRelationDeletedEvent{
		Ticket:   &ticket,
		Relation: rel,
		Doer:     doer,
	})
	return nil
}
