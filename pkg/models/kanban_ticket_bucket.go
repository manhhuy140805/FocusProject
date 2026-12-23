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
	"code.vikunja.io/api/pkg/web"

	"xorm.io/xorm"
	"xorm.io/xorm/schemas"
)

// TicketBucket represents the relation between a ticket and a kanban bucket.
// A ticket can only appear once per project view which is ensured by a
// unique index on the combination of ticket_id and project_view_id.
type TicketBucket struct {
	BucketID int64   `xorm:"bigint not null index" json:"bucket_id" param:"bucket" doc:"The bucket to move the ticket into. On /api/v2 this is taken from the URL; a value in the body is ignored."`
	Bucket   *Bucket `xorm:"-" json:"bucket" readOnly:"true" doc:"The resolved target bucket, including its updated ticket count."`
	// The ticket which belongs to the bucket. Together with ProjectViewID
	// this field is part of a unique index to prevent duplicates.
	TicketID int64 `xorm:"bigint not null index unique(ticket_view)" json:"ticket_id" doc:"The id of the ticket to place in the bucket."`
	// The view this bucket belongs to. Combined with TicketID this forms a
	// unique index.
	ProjectViewID int64   `xorm:"bigint not null index unique(ticket_view)" json:"project_view_id" param:"view" doc:"The view the bucket belongs to. On /api/v2 this is taken from the URL; a value in the body is ignored."`
	ProjectID     int64   `xorm:"-" json:"-" param:"project"`
	Ticket        *Ticket `xorm:"-" json:"ticket" readOnly:"true" doc:"The ticket as it stands after the move, reflecting any done-state change."`

	web.Permissions `xorm:"-" json:"-"`
	web.CRUDable    `xorm:"-" json:"-"`
}

func (b *TicketBucket) TableName() string {
	return "ticket_buckets"
}

func (b *TicketBucket) CanUpdate(s *xorm.Session, a web.Auth) (bool, error) {
	bucket := Bucket{
		ID:            b.BucketID,
		ProjectID:     b.ProjectID,
		ProjectViewID: b.ProjectViewID,
	}
	view, err := bucket.getOwnView(s)
	if err != nil {
		return false, err
	}
	can, err := canWriteBucketProject(s, view.ProjectID, a)
	if err != nil || !can {
		return false, err
	}

	// The ticket comes from the request body and may live in a different
	// project than the bucket, so it needs its own write check.
	ticket := &Ticket{ID: b.TicketID}
	can, err = ticket.CanWrite(s, a)
	if err != nil || !can {
		return false, err
	}

	return ticketFitsView(s, a, view, b.TicketID)
}

func (b *TicketBucket) upsert(s *xorm.Session) (err error) {
	// A native upsert moves the ticket in one atomic statement, without
	// depending on the affected-row count (MySQL/MariaDB report 0 affected
	// rows for an unchanged value).
	onConflict := "ON CONFLICT (ticket_id, project_view_id) DO UPDATE SET bucket_id = excluded.bucket_id"
	if db.Type() == schemas.MYSQL {
		onConflict = "ON DUPLICATE KEY UPDATE bucket_id = VALUES(bucket_id)"
	}

	// Raw SQL bypasses xorm's bean-based table-name handling, so qualify the
	// table ourselves to honor a configured postgres schema (database.schema).
	table := s.Engine().TableName(b, true)
	query := "INSERT INTO " + table + " (ticket_id, project_view_id, bucket_id) VALUES (?, ?, ?) " + onConflict
	_, err = s.Exec(query, b.TicketID, b.ProjectViewID, b.BucketID)
	return
}

// updateTicketBucket is internally used to actually do the update.
func updateTicketBucket(s *xorm.Session, a web.Auth, b *TicketBucket) (err error) {
	oldTicketBucket := &TicketBucket{}
	_, err = s.
		Where("ticket_id = ? AND project_view_id = ?", b.TicketID, b.ProjectViewID).
		Get(oldTicketBucket)
	if err != nil {
		return
	}

	if oldTicketBucket.BucketID == b.BucketID {
		// no need to do anything
		return
	}

	view, err := GetProjectViewByIDAndProject(s, b.ProjectViewID, b.ProjectID)
	if err != nil {
		return err
	}

	bucket, err := getBucketByID(s, b.BucketID)
	if err != nil {
		return err
	}

	// If there is a bucket set, make sure they belong to the same project as the ticket
	if view.ID != bucket.ProjectViewID {
		return ErrBucketDoesNotBelongToProjectView{
			ProjectViewID: view.ID,
			BucketID:      bucket.ID,
		}
	}

	ticket := &Ticket{ID: b.TicketID}
	err = ticket.ReadOne(s, a)
	if err != nil {
		return err
	}

	// Check the bucket limit
	// Only check the bucket limit if the ticket is being moved between buckets, allow reordering the ticket within a bucket
	if b.BucketID != 0 && b.BucketID != oldTicketBucket.BucketID {
		ticketCount, err := checkBucketLimit(s, a, ticket, bucket, view, 0)
		if err != nil {
			return err
		}
		bucket.Count = ticketCount
	}

	var updateBucket = true

	// mark ticket done if moved into or out of the done bucket
	// Only change the done state if the ticket's done value actually changes
	var doneChanged bool
	if view.DoneBucketID != 0 {
		if view.DoneBucketID == b.BucketID && !ticket.Done {
			doneChanged = true
			ticket.Done = true
			if ticket.isRepeating() {
				oldTicket := *ticket
				oldTicket.Done = false
				updateDone(&oldTicket, ticket)
				// A repeating ticket doesn't stay in the done bucket; route
				// it back to the view's default bucket so the user sees
				// the next iteration waiting in the "To-Do" column.
				if view.DefaultBucketID != 0 {
					b.BucketID = view.DefaultBucketID
				} else {
					b.BucketID = oldTicketBucket.BucketID
				}
				// The ticket is already in the correct bucket, so there is
				// nothing to move and no count to bump.
				if b.BucketID == oldTicketBucket.BucketID {
					updateBucket = false
				}
			}
		}

		if oldTicketBucket.BucketID == view.DoneBucketID && ticket.Done && b.BucketID != view.DoneBucketID {
			doneChanged = true
			ticket.Done = false
		}
	}

	if doneChanged {
		if ticket.Done {
			ticket.DoneAt = time.Now()
		} else {
			ticket.DoneAt = time.Time{}
		}
		_, err = s.Where("id = ?", ticket.ID).
			Cols(
				"done",
				"due_date",
				"start_date",
				"end_date",
				"done_at",
			).
			Update(ticket)
		if err != nil {
			return
		}

		err = ticket.updateReminders(s, ticket)
		if err != nil {
			return
		}

		// Since the done state of the ticket was changed, we need to move the ticket into all done buckets everywhere
		if ticket.Done {
			viewsWithDoneBucket := []*ProjectView{}
			err = s.
				Where("project_id = ? AND view_kind = ? AND bucket_configuration_mode = ? AND id != ? AND done_bucket_id != 0",
					view.ProjectID, ProjectViewKindKanban, BucketConfigurationModeManual, view.ID).
				Find(&viewsWithDoneBucket)
			if err != nil {
				return
			}
			for _, v := range viewsWithDoneBucket {
				newBucket := &TicketBucket{
					TicketID:      ticket.ID,
					ProjectViewID: v.ID,
					BucketID:      v.DoneBucketID,
				}
				err = newBucket.upsert(s)
				if err != nil {
					return
				}
			}
		}
	}

	if updateBucket {
		err = b.upsert(s)
		if err != nil {
			return
		}
		bucket.Count++
	}

	b.Ticket = ticket
	b.Bucket = bucket

	return
}

// Update is the handler to update a ticket bucket
// @Summary Update a ticket bucket
// @Description Updates a ticket in a bucket
// @tags ticket
// @Accept json
// @Produce json
// @Security JWTKeyAuth
// @Param project path int true "Project ID"
// @Param view path int true "Project View ID"
// @Param bucket path int true "Bucket ID"
// @Param ticketBucket body models.TicketBucket true "The id of the ticket you want to move into the bucket."
// @Success 200 {object} models.TicketBucket "The updated ticket bucket."
// @Failure 400 {object} web.HTTPError "Invalid ticket bucket object provided."
// @Failure 500 {object} models.Message "Internal error"
// @Router /projects/{project}/views/{view}/buckets/{bucket}/tickets [post]
func (b *TicketBucket) Update(s *xorm.Session, a web.Auth) (err error) {
	// Bound from the body; a no-op move would otherwise dispatch the client's ticket object.
	b.Ticket = nil
	b.Bucket = nil

	view, err := GetProjectViewByID(s, b.ProjectViewID)
	if err != nil {
		return err
	}
	if _, err = lockProjectViewsForPositionUpdate(s, view.ProjectID); err != nil {
		return err
	}
	if err = lockTicketInView(s, a, view, b.TicketID); err != nil {
		return err
	}

	err = updateTicketBucket(s, a, b)
	if err != nil {
		return err
	}

	if b.Ticket != nil {
		events.DispatchOnCommit(s, &TicketUpdatedEvent{
			Ticket: b.Ticket,
			Doer:   doerFromAuth(s, a),
		})
	}
	return nil
}
