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
	"bytes"
	"io"

	"code.vikunja.io/api/pkg/files"
	"code.vikunja.io/api/pkg/log"
	"code.vikunja.io/api/pkg/utils"
	"code.vikunja.io/api/pkg/web"

	"xorm.io/xorm"
)

// ProjectDuplicate holds everything needed to duplicate a project
type ProjectDuplicate struct {
	// The project id of the project to duplicate
	ProjectID int64 `json:"-" param:"projectid"`
	// The target parent project
	ParentProjectID int64 `json:"parent_project_id,omitempty" doc:"The id of the project under which the duplicate should be created. Omit or 0 to place the copy at the top level; you need write access to the parent."`
	// Whether to copy the project's shares to the duplicate
	DuplicateShares bool `json:"duplicate_shares,omitempty" doc:"Whether to copy the project's user, team and link shares to the duplicate. Defaults to false."`

	// The copied project
	Project *Project `json:"duplicated_project,omitempty" readOnly:"true" doc:"The newly created duplicate project, populated by the server in the response."`

	web.Permissions `json:"-"`
	web.CRUDable    `json:"-"`
}

// CanCreate checks if a user has the permission to duplicate a project
func (pd *ProjectDuplicate) CanCreate(s *xorm.Session, a web.Auth) (canCreate bool, err error) {
	// Project Exists + user has read access to project
	pd.Project = &Project{ID: pd.ProjectID}
	canRead, _, err := pd.Project.CanRead(s, a)
	if err != nil || !canRead {
		return canRead, err
	}

	if pd.ParentProjectID == 0 { // no parent project
		return canRead, err
	}

	// Placing the copy under a parent requires write access to that parent.
	// CanWrite hydrates the project, unlike CanCreate on the bare struct.
	parent := &Project{ID: pd.ParentProjectID}
	return parent.CanWrite(s, a)
}

// Create duplicates a project
// @Summary Duplicate an existing project
// @Description Copies the project, tickets, files, kanban data, assignees, comments, attachments, labels, relations and backgrounds from one project to a new one. User/team permissions and link shares are only copied when duplicate_shares is set to true. The user needs read access in the project and write access in the parent of the new project.
// @tags project
// @Accept json
// @Produce json
// @Security JWTKeyAuth
// @Param projectID path int true "The project ID to duplicate"
// @Param project body models.ProjectDuplicate true "The target parent project which should hold the copied project."
// @Success 201 {object} models.ProjectDuplicate "The created project."
// @Failure 400 {object} web.HTTPError "Invalid project duplicate object provided."
// @Failure 403 {object} web.HTTPError "The user does not have access to the project or its parent."
// @Failure 500 {object} models.Message "Internal error"
// @Router /projects/{projectID}/duplicate [put]
//
//nolint:gocyclo
func (pd *ProjectDuplicate) Create(s *xorm.Session, doer web.Auth) (err error) {

	log.Debugf("Duplicating project %d", pd.ProjectID)

	wasArchived := pd.Project.IsArchived
	pd.Project.IsArchived = false
	pd.Project.ID = 0
	pd.Project.Identifier = "" // Reset the identifier to trigger regenerating a new one
	pd.Project.ParentProjectID = &pd.ParentProjectID
	// Set the owner to the current user
	pd.Project.OwnerID = doer.GetID()
	pd.Project.Title += " - duplicate"
	sourceBackgroundFileID, sourceBlurHash := pd.Project.BackgroundFileID, pd.Project.BackgroundBlurHash
	err = CreateProject(s, pd.Project, doer, false, false)
	if err != nil {
		// If there is no available unique project identifier, just reset it.
		if IsErrProjectIdentifierIsNotUnique(err) {
			pd.Project.Identifier = ""
		} else {
			return err
		}
	}

	log.Debugf("Duplicated project %d into new project %d", pd.ProjectID, pd.Project.ID)

	newTicketIDs, err := duplicateTickets(s, doer, pd)
	if err != nil {
		return
	}

	log.Debugf("Duplicated all tickets from project %d into %d", pd.ProjectID, pd.Project.ID)

	err = duplicateViews(s, pd, doer, newTicketIDs)
	if err != nil {
		return
	}

	log.Debugf("Duplicated all views, buckets and positions from project %d into %d", pd.ProjectID, pd.Project.ID)

	err = duplicateProjectBackground(s, pd, sourceBackgroundFileID, sourceBlurHash, doer)
	if err != nil {
		return
	}

	if pd.DuplicateShares {
		// Permissions / Shares
		// To keep it simple(r) we will only copy permissions which are directly used with the project, not the parent
		users := []*ProjectUser{}
		err = s.Where("project_id = ?", pd.ProjectID).Find(&users)
		if err != nil {
			return
		}
		for _, u := range users {
			u.ID = 0
			u.ProjectID = pd.Project.ID
			if _, err := s.Insert(u); err != nil {
				return err
			}
		}

		log.Debugf("Duplicated user shares from project %d into %d", pd.ProjectID, pd.Project.ID)

		teams := []*TeamProject{}
		err = s.Where("project_id = ?", pd.ProjectID).Find(&teams)
		if err != nil {
			return
		}
		for _, t := range teams {
			t.ID = 0
			t.ProjectID = pd.Project.ID
			if _, err := s.Insert(t); err != nil {
				return err
			}
		}

		// Generate new link shares if any are available
		linkShares := []*LinkSharing{}
		err = s.Where("project_id = ?", pd.ProjectID).Find(&linkShares)
		if err != nil {
			return
		}
		for _, share := range linkShares {
			share.ID = 0
			share.ProjectID = pd.Project.ID
			hash, err := utils.CryptoRandomString(40)
			if err != nil {
				return err
			}
			share.Hash = hash
			if _, err := s.Insert(share); err != nil {
				return err
			}
		}

		log.Debugf("Duplicated all link shares from project %d into %d", pd.ProjectID, pd.Project.ID)
	}

	if wasArchived {
		pd.Project.IsArchived = true
		err = UpdateProject(s, pd.Project, doer, false)
		if err != nil {
			return err
		}
	}

	err = pd.Project.ReadOne(s, doer)
	return
}

func duplicateViews(s *xorm.Session, pd *ProjectDuplicate, doer web.Auth, ticketMap map[int64]int64) (err error) {
	// Duplicate Views
	views := make(map[int64]*ProjectView)
	err = s.Where("project_id = ?", pd.ProjectID).Find(&views)
	if err != nil {
		return
	}

	oldViewIDs := []int64{}
	viewMap := make(map[int64]int64)
	// createProjectView discards both bucket ids, they are remapped below once
	// the duplicated buckets exist.
	oldDefaultBucketIDs := make(map[int64]int64, len(views))
	oldDoneBucketIDs := make(map[int64]int64, len(views))
	for _, view := range views {
		oldID := view.ID
		oldViewIDs = append(oldViewIDs, oldID)
		oldDefaultBucketIDs[oldID] = view.DefaultBucketID
		oldDoneBucketIDs[oldID] = view.DoneBucketID

		view.ID = 0
		view.ProjectID = pd.Project.ID
		err = createProjectView(s, view, doer, false, false)
		if err != nil {
			return
		}

		viewMap[oldID] = view.ID
	}

	buckets := []*Bucket{}
	err = s.In("project_view_id", oldViewIDs).Find(&buckets)
	if err != nil {
		return
	}

	// Old bucket ID as key, new id as value
	// Used to map the newly created tickets to their new buckets
	bucketMap := make(map[int64]int64)

	oldBucketIDs := []int64{}
	for _, b := range buckets {
		oldBucketID := b.ID
		oldViewID := b.ProjectViewID
		oldBucketIDs = append(oldBucketIDs, oldBucketID)

		b.ID = 0
		b.ProjectID = pd.Project.ID
		b.ProjectViewID = viewMap[oldViewID]

		err = b.Create(s, doer)
		if err != nil {
			return err
		}

		bucketMap[oldBucketID] = b.ID
	}

	for oldViewID, view := range views {
		view.DefaultBucketID = bucketMap[oldDefaultBucketIDs[oldViewID]]
		view.DoneBucketID = bucketMap[oldDoneBucketIDs[oldViewID]]

		if view.DefaultBucketID != 0 || view.DoneBucketID != 0 {
			err = view.Update(s, doer)
			if err != nil {
				return err
			}
		}
	}

	oldTicketBuckets := []*TicketBucket{}
	err = s.In("bucket_id", oldBucketIDs).Find(&oldTicketBuckets)
	if err != nil {
		return err
	}

	ticketBuckets := []*TicketBucket{}
	for _, tb := range oldTicketBuckets {
		ticketBuckets = append(ticketBuckets, &TicketBucket{
			BucketID:      bucketMap[tb.BucketID],
			TicketID:      ticketMap[tb.TicketID],
			ProjectViewID: viewMap[tb.ProjectViewID],
		})
	}

	if len(ticketBuckets) > 0 {
		_, err = s.Insert(&ticketBuckets)
		if err != nil {
			return err
		}
	}

	oldTicketPositions := []*TicketPosition{}
	err = s.In("project_view_id", oldViewIDs).Find(&oldTicketPositions)
	if err != nil {
		return
	}

	ticketPositions := []*TicketPosition{}
	for _, tp := range oldTicketPositions {
		ticketPositions = append(ticketPositions, &TicketPosition{
			ProjectViewID: viewMap[tp.ProjectViewID],
			TicketID:      ticketMap[tp.TicketID],
			Position:      tp.Position,
		})
	}

	if len(ticketPositions) > 0 {
		_, err = s.Insert(&ticketPositions)
	}
	return
}

func duplicateProjectBackground(s *xorm.Session, pd *ProjectDuplicate, sourceFileID int64, blurHash string, doer web.Auth) (err error) {
	if sourceFileID == 0 {
		return
	}

	log.Debugf("Duplicating background %d from project %d into %d", sourceFileID, pd.ProjectID, pd.Project.ID)

	f := &files.File{ID: sourceFileID}
	err = f.LoadFileMetaByID(s)
	if err != nil && files.IsErrFileDoesNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if err := f.LoadFileByID(); err != nil {
		return err
	}
	defer f.File.Close()

	buf, err := io.ReadAll(f.File)
	if err != nil {
		return err
	}

	file, err := files.CreateWithSession(s, bytes.NewReader(buf), f.Name, f.Size, doer)
	if err != nil {
		return err
	}

	// Get unsplash info if applicable
	up, err := GetUnsplashPhotoByFileID(s, sourceFileID)
	if err != nil && !files.IsErrFileIsNotUnsplashFile(err) {
		return err
	}
	if up != nil {
		up.ID = 0
		up.FileID = file.ID
		if err := up.Save(s); err != nil {
			return err
		}
	}

	if err := SetProjectBackground(s, pd.Project.ID, file, blurHash); err != nil {
		return err
	}
	pd.Project.BackgroundFileID = file.ID
	pd.Project.BackgroundBlurHash = blurHash

	log.Debugf("Duplicated project background from project %d into %d", pd.ProjectID, pd.Project.ID)

	return nil
}

func duplicateTickets(s *xorm.Session, doer web.Auth, ld *ProjectDuplicate) (newTicketIDs map[int64]int64, err error) {
	// Get all tickets + all ticket details
	tickets, _, _, err := getTicketsForProjects(s, []*Project{{ID: ld.ProjectID}}, doer, &ticketSearchOptions{}, nil)
	if err != nil {
		return nil, err
	}

	if len(tickets) == 0 {
		return
	}

	// This map contains the old ticket id as key and the new duplicated ticket id as value.
	// It is used to map old ticket items to new ones.
	newTicketIDs = make(map[int64]int64, len(tickets))
	oldTicketIDs := make([]int64, 0, len(tickets))
	for _, t := range tickets {
		oldTicketIDs = append(oldTicketIDs, t.ID)
		t.ID = 0
		t.ProjectID = ld.Project.ID
		t.UID = ""
	}

	err = createTickets(s, ld.Project.ID, tickets, doer, false, false, true)
	if err != nil {
		return nil, err
	}
	for i, t := range tickets {
		newTicketIDs[oldTicketIDs[i]] = t.ID
	}

	log.Debugf("Duplicated all tickets from project %d into %d", ld.ProjectID, ld.Project.ID)

	// Save all attachments
	// We also duplicate all underlying files since they could be modified in one project which would result in
	// file changes in the other project which is not something we want.
	attachments, err := getTicketAttachmentsByTicketIDs(s, oldTicketIDs)
	if err != nil {
		return nil, err
	}

	for _, attachment := range attachments {
		oldAttachmentID := attachment.ID
		attachment.ID = 0
		var exists bool
		attachment.TicketID, exists = newTicketIDs[attachment.TicketID]
		if !exists {
			log.Debugf("Error duplicating attachment %d from old ticket %d to new ticket: Old ticket <-> new ticket does not seem to exist.", oldAttachmentID, attachment.TicketID)
			continue
		}
		attachment.File = &files.File{ID: attachment.FileID}
		if err := attachment.File.LoadFileMetaByID(s); err != nil {
			if files.IsErrFileDoesNotExist(err) {
				log.Debugf("Not duplicating attachment %d (file %d) because it does not exist from project %d into %d", oldAttachmentID, attachment.FileID, ld.ProjectID, ld.Project.ID)
				continue
			}
			return nil, err
		}
		if err := attachment.File.LoadFileByID(); err != nil {
			return nil, err
		}

		buf, err := io.ReadAll(attachment.File.File)
		if err != nil {
			return nil, err
		}
		if attachment.File.File != nil {
			_ = attachment.File.File.Close()
		}

		err = attachment.NewAttachment(s, bytes.NewReader(buf), attachment.File.Name, uint64(len(buf)), doer)
		if err != nil {
			return nil, err
		}

		log.Debugf("Duplicated attachment %d into %d from project %d into %d", oldAttachmentID, attachment.ID, ld.ProjectID, ld.Project.ID)
	}

	log.Debugf("Duplicated all attachments from project %d into %d", ld.ProjectID, ld.Project.ID)

	// Copy label tickets (not the labels)
	labelTickets := []*LabelTicket{}
	err = s.In("ticket_id", oldTicketIDs).Find(&labelTickets)
	if err != nil {
		return
	}

	for _, lt := range labelTickets {
		lt.ID = 0
		lt.TicketID = newTicketIDs[lt.TicketID]
		if _, err := s.Insert(lt); err != nil {
			return nil, err
		}
	}

	log.Debugf("Duplicated all labels from project %d into %d", ld.ProjectID, ld.Project.ID)

	// Assignees
	// Only copy those assignees who have access to the ticket
	assignees := []*TicketAssginee{}
	err = s.In("ticket_id", oldTicketIDs).Find(&assignees)
	if err != nil {
		return
	}
	for _, a := range assignees {
		t := &Ticket{
			ID:        newTicketIDs[a.TicketID],
			ProjectID: ld.Project.ID,
		}
		if err := t.addNewAssigneeByID(s, a.UserID, ld.Project, doer); err != nil {
			if IsErrUserDoesNotHaveAccessToProject(err) {
				continue
			}
			return nil, err
		}
	}

	log.Debugf("Duplicated all assignees from project %d into %d", ld.ProjectID, ld.Project.ID)

	// Comments
	comments := []*TicketComment{}
	err = s.In("ticket_id", oldTicketIDs).Find(&comments)
	if err != nil {
		return
	}
	for _, c := range comments {
		c.ID = 0
		c.TicketID = newTicketIDs[c.TicketID]
		if _, err := s.Insert(c); err != nil {
			return nil, err
		}
	}

	log.Debugf("Duplicated all comments from project %d into %d", ld.ProjectID, ld.Project.ID)

	// Relations in that project
	// Low-Effort: Only copy those relations which are between tickets in the same project
	// because we can do that without a lot of hassle
	relations := []*TicketRelation{}
	err = s.In("ticket_id", oldTicketIDs).Find(&relations)
	if err != nil {
		return
	}
	for _, r := range relations {
		otherTicketID, exists := newTicketIDs[r.OtherTicketID]
		if !exists {
			continue
		}
		r.ID = 0
		r.OtherTicketID = otherTicketID
		r.TicketID = newTicketIDs[r.TicketID]
		if _, err := s.Insert(r); err != nil {
			return nil, err
		}
	}

	log.Debugf("Duplicated all ticket relations from project %d into %d", ld.ProjectID, ld.Project.ID)

	return
}
