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

// TicketComment represents a ticket comment
type TicketComment struct {
	ID       int64      `xorm:"autoincr pk unique not null" json:"id" param:"commentid" readOnly:"true" doc:"The unique, numeric id of this comment."`
	Comment  string     `xorm:"text not null" json:"comment" valid:"dbtext,required" doc:"The comment text. May contain HTML; mentions are parsed and notify the mentioned users."`
	AuthorID int64      `xorm:"not null" json:"-"`
	Author   *user.User `xorm:"-" json:"author" readOnly:"true" doc:"The user who wrote the comment. Set from the authenticated user on create; ignored on write."`
	TicketID int64      `xorm:"index not null" json:"-" param:"ticket"`

	Reactions ReactionMap `xorm:"-" json:"reactions" readOnly:"true" doc:"The reactions on this comment, keyed by reaction value. Managed through the reactions endpoints, not by writing here."`

	OrderBy string `xorm:"-" json:"-" query:"order_by"`

	Created time.Time `xorm:"created" json:"created" readOnly:"true" doc:"A timestamp when this comment was created. You cannot change this value."`
	Updated time.Time `xorm:"updated" json:"updated" readOnly:"true" doc:"A timestamp when this comment was last updated. You cannot change this value."`

	web.CRUDable    `xorm:"-" json:"-"`
	web.Permissions `xorm:"-" json:"-"`
}

// TableName holds the table name for the ticket comments table
func (tc *TicketComment) TableName() string {
	return "ticket_comments"
}

// Create creates a new ticket comment
// @Summary Create a new ticket comment
// @Description Create a new ticket comment. The user doing this need to have at least write access to the ticket this comment should belong to.
// @tags ticket
// @Accept json
// @Produce json
// @Security JWTKeyAuth
// @Param relation body models.TicketComment true "The ticket comment object"
// @Param ticketID path int true "Ticket ID"
// @Success 201 {object} models.TicketComment "The created ticket comment object."
// @Failure 400 {object} web.HTTPError "Invalid ticket comment object provided."
// @Failure 500 {object} models.Message "Internal error"
// @Router /tickets/{ticketID}/comments [put]
func (tc *TicketComment) Create(s *xorm.Session, a web.Auth) (err error) {

	tc.ID = 0
	tc.Created = time.Time{}
	tc.Updated = time.Time{}

	return tc.CreateWithTimestamps(s, a)
}

func (tc *TicketComment) CreateWithTimestamps(s *xorm.Session, a web.Auth) (err error) {
	ticket, err := lockTicketForWrite(s, a, tc.TicketID)
	if err != nil {
		return err
	}

	tc.Author, err = GetUserOrLinkShareUser(s, a)
	if err != nil {
		return err
	}
	tc.AuthorID = tc.Author.ID

	if !tc.Created.IsZero() && !tc.Updated.IsZero() {
		_, err = s.NoAutoTime().Insert(tc)
		if err != nil {
			return
		}
	} else {
		_, err = s.Insert(tc)
		if err != nil {
			return
		}
	}

	events.DispatchOnCommit(s, &TicketCommentCreatedEvent{
		Ticket:  &ticket,
		Comment: tc,
		Doer:    tc.Author,
	})
	return nil
}

// Delete removes a ticket comment
// @Summary Remove a ticket comment
// @Description Remove a ticket comment. The user doing this need to have at least write access to the ticket this comment belongs to.
// @tags ticket
// @Accept json
// @Produce json
// @Security JWTKeyAuth
// @Param ticketID path int true "Ticket ID"
// @Param commentID path int true "Comment ID"
// @Success 200 {object} models.Message "The ticket comment was successfully deleted."
// @Failure 400 {object} web.HTTPError "Invalid ticket comment object provided."
// @Failure 404 {object} web.HTTPError "The ticket comment was not found."
// @Failure 500 {object} models.Message "Internal error"
// @Router /tickets/{ticketID}/comments/{commentID} [delete]
func (tc *TicketComment) Delete(s *xorm.Session, a web.Auth) error {
	err := tc.ReadOne(s, a)
	if err != nil {
		return err
	}
	if _, err = lockTicketForWrite(s, a, tc.TicketID); err != nil {
		return err
	}

	deleted, err := s.
		ID(tc.ID).
		NoAutoCondition().
		Delete(tc)
	if deleted == 0 {
		return ErrTicketCommentDoesNotExist{ID: tc.ID}
	}

	if err != nil {
		return err
	}

	doer := doerFromAuth(s, a)
	ticket, err := GetTicketByIDSimple(s, tc.TicketID)
	if err != nil {
		return err
	}

	events.DispatchOnCommit(s, &TicketCommentDeletedEvent{
		Ticket:  &ticket,
		Comment: tc,
		Doer:    doer,
	})
	return nil
}

// Update updates a ticket text by its ID
// @Summary Update an existing ticket comment
// @Description Update an existing ticket comment. The user doing this need to have at least write access to the ticket this comment belongs to.
// @tags ticket
// @Accept json
// @Produce json
// @Security JWTKeyAuth
// @Param ticketID path int true "Ticket ID"
// @Param commentID path int true "Comment ID"
// @Success 200 {object} models.TicketComment "The updated ticket comment object."
// @Failure 400 {object} web.HTTPError "Invalid ticket comment object provided."
// @Failure 404 {object} web.HTTPError "The ticket comment was not found."
// @Failure 500 {object} models.Message "Internal error"
// @Router /tickets/{ticketID}/comments/{commentID} [post]
func (tc *TicketComment) Update(s *xorm.Session, a web.Auth) error {
	// TicketID is optional here: only routes carrying it in the URL bind it, so fall back to the stored row.
	saved := &TicketComment{
		ID:       tc.ID,
		TicketID: tc.TicketID,
	}
	if err := getTicketCommentSimple(s, saved); err != nil {
		return err
	}
	tc.TicketID = saved.TicketID

	ticket, err := lockTicketForWrite(s, a, tc.TicketID)
	if err != nil {
		return err
	}

	updated, err := s.
		ID(tc.ID).
		Cols("comment").
		Update(tc)
	if updated == 0 {
		return ErrTicketCommentDoesNotExist{ID: tc.ID}
	}

	if err != nil {
		return err
	}

	// Resolve the doer from the session, not from tc.Author: the latter is bound
	// from the request body and could be omitted (nil) or spoofed.
	doer, err := GetUserOrLinkShareUser(s, a)
	if err != nil {
		return err
	}

	events.DispatchOnCommit(s, &TicketCommentUpdatedEvent{
		Ticket:  &ticket,
		Comment: tc,
		Doer:    doer,
	})
	return nil
}

func getTicketCommentSimple(s *xorm.Session, tc *TicketComment) error {
	query := s.
		Where("id = ?", tc.ID).
		NoAutoCondition()

	// When TicketID is provided (e.g. from URL parameters), verify the comment
	// belongs to that ticket to prevent IDOR attacks.
	if tc.TicketID != 0 {
		query = query.And("ticket_id = ?", tc.TicketID)
	}

	exists, err := query.Get(tc)
	if err != nil {
		return err
	}
	if !exists {
		return ErrTicketCommentDoesNotExist{
			ID:       tc.ID,
			TicketID: tc.TicketID,
		}
	}

	return nil
}

// ReadOne handles getting a single comment
// @Summary Get a ticket comment
// @Description Get a ticket comment. The user doing this need to have at least read access to the ticket this comment belongs to.
// @tags ticket
// @Accept json
// @Produce json
// @Security JWTKeyAuth
// @Param ticketID path int true "Ticket ID"
// @Param commentID path int true "Comment ID"
// @Success 200 {object} models.TicketComment "The ticket comment object."
// @Failure 400 {object} web.HTTPError "Invalid ticket comment object provided."
// @Failure 404 {object} web.HTTPError "The ticket comment was not found."
// @Failure 500 {object} models.Message "Internal error"
// @Router /tickets/{ticketID}/comments/{commentID} [get]
func (tc *TicketComment) ReadOne(s *xorm.Session, _ web.Auth) (err error) {
	err = getTicketCommentSimple(s, tc)
	if err != nil {
		return err
	}

	authors, err := getUsersOrLinkSharesFromIDs(s, []int64{tc.AuthorID})
	if err != nil {
		return err
	}

	tc.Author = authors[tc.AuthorID]
	return nil
}

// ReadAll returns all comments for a ticket
// @Summary Get all ticket comments
// @Description Get all ticket comments. The user doing this need to have at least read access to the ticket.
// @tags ticket
// @Accept json
// @Produce json
// @Security JWTKeyAuth
// @Param ticketID path int true "Ticket ID"
// @Param order_by query string false "Sort order. Can be 'asc' for ascending or 'desc' for descending. Defaults to 'asc'."
// @Success 200 {array} models.TicketComment "The array with all ticket comments"
// @Failure 500 {object} models.Message "Internal error"
// @Router /tickets/{ticketID}/comments [get]
func (tc *TicketComment) ReadAll(s *xorm.Session, auth web.Auth, search string, page int, perPage int) (result interface{}, resultCount int, numberOfTotalItems int64, err error) {

	// Check if the user has access to the ticket
	canRead, _, err := tc.CanRead(s, auth)
	if err != nil {
		return nil, 0, 0, err
	}
	if !canRead {
		return nil, 0, 0, ErrGenericForbidden{}
	}

	return getAllCommentsForTicketsWithoutPermissionCheck(s, []int64{tc.TicketID}, search, page, perPage, tc.OrderBy)
}

func addCommentsToTickets(s *xorm.Session, ticketIDs []int64, ticketMap map[int64]*Ticket) (err error) {
	// Only fetch the first page of comments when expanding tickets to avoid
	// loading all comments for tickets with many comments.
	comments, _, _, err := getAllCommentsForTicketsWithoutPermissionCheck(s, ticketIDs, "", 1, 50, "asc")
	if err != nil {
		return err
	}

	for _, comment := range comments {
		if ticket, exists := ticketMap[comment.TicketID]; exists {
			if ticket.Comments == nil {
				ticket.Comments = []*TicketComment{}
			}
			ticket.Comments = append(ticket.Comments, comment)
		}
	}

	return nil
}

func addCommentCountToTickets(s *xorm.Session, ticketIDs []int64, ticketMap map[int64]*Ticket) error {
	if len(ticketIDs) == 0 {
		return nil
	}

	zero := int64(0)
	for _, ticketID := range ticketIDs {
		if ticket, ok := ticketMap[ticketID]; ok {
			ticket.CommentCount = &zero
		}
	}

	type CommentCount struct {
		TicketID int64 `xorm:"ticket_id"`
		Count    int64 `xorm:"count"`
	}

	counts := []CommentCount{}

	if err := s.
		Select("ticket_id, COUNT(*) as count").
		Where(builder.In("ticket_id", ticketIDs)).
		GroupBy("ticket_id").
		Table("ticket_comments").
		Find(&counts); err != nil {
		return err
	}

	for _, c := range counts {
		if ticket, ok := ticketMap[c.TicketID]; ok {
			ticket.CommentCount = &c.Count
		}
	}

	return nil
}

func getAllCommentsForTicketsWithoutPermissionCheck(s *xorm.Session, ticketIDs []int64, search string, page int, perPage int, orderBy string) (result []*TicketComment, resultCount int, numberOfTotalItems int64, err error) {
	// Because we can't extend the type in general, we need to do this here.
	// Not a good solution, but saves performance.
	type TicketCommentWithAuthor struct {
		TicketComment
		AuthorFromDB *user.User `xorm:"extends" json:"-"`
	}

	order := "asc"
	if orderBy == "desc" {
		order = "desc"
	}

	limit, start := getLimitFromPageIndex(page, perPage)
	comments := []*TicketComment{}
	where := []builder.Cond{
		builder.In("ticket_id", ticketIDs),
	}

	if search != "" {
		where = append(where, db.ILIKE("comment", search))
	}
	query := s.
		Where(builder.And(where...)).
		Join("LEFT", "users", "users.id = ticket_comments.author_id").
		OrderBy("ticket_comments.created " + order)
	if limit > 0 {
		query = query.Limit(limit, start)
	}
	err = query.Find(&comments)
	if err != nil {
		return
	}

	var authorIDs []int64
	var commentIDs []int64
	for _, comment := range comments {
		authorIDs = append(authorIDs, comment.AuthorID)
		commentIDs = append(commentIDs, comment.ID)
	}

	authors, err := getUsersOrLinkSharesFromIDs(s, authorIDs)
	if err != nil {
		return
	}

	reactions, err := getReactionsForEntityIDs(s, ReactionKindComment, commentIDs)
	if err != nil {
		return
	}

	for _, comment := range comments {
		comment.Author = authors[comment.AuthorID]
		r, has := reactions[comment.ID]
		if has {
			comment.Reactions = r
		}
	}

	var totalItemsQuery = s.In("ticket_id", ticketIDs)
	if search != "" {
		totalItemsQuery = totalItemsQuery.And("comment like ?", "%"+search+"%")
	}
	numberOfTotalItems, err = totalItemsQuery.Count(&TicketCommentWithAuthor{})
	return comments, len(comments), numberOfTotalItems, err
}
