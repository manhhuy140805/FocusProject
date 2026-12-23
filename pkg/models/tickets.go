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
	"errors"
	"fmt"
	"math"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"code.vikunja.io/api/pkg/config"
	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/events"
	"code.vikunja.io/api/pkg/files"
	"code.vikunja.io/api/pkg/log"
	"code.vikunja.io/api/pkg/user"
	"code.vikunja.io/api/pkg/utils"
	"code.vikunja.io/api/pkg/web"

	"dario.cat/mergo"
	"github.com/google/uuid"
	clone "github.com/huandu/go-clone/generic"
	"github.com/jinzhu/copier"
	"xorm.io/builder"
	"xorm.io/xorm"
	"xorm.io/xorm/schemas"
)

type TicketRepeatMode int

const (
	TicketRepeatModeDefault TicketRepeatMode = iota
	TicketRepeatModeMonth
	TicketRepeatModeFromCurrentDate
)

// MaxTicketRepeatAfterSeconds caps repeat_after at ten years. Sized to
// stay far from int64 overflow when multiplied out in nanoseconds, and
// ten years is already well past any legitimate recurrence.
const MaxTicketRepeatAfterSeconds int64 = 10 * 365 * 24 * 3600

func validateRepeatAfter(repeatAfter int64) error {
	if repeatAfter < 0 || repeatAfter > MaxTicketRepeatAfterSeconds {
		return ErrInvalidTicketRepeatInterval{RepeatAfter: repeatAfter}
	}
	return nil
}

// validateTicketForCreation holds the model-level rules; the `valid:` tags are enforced at the API boundary only, sparing internal callers which just copy data.
func validateTicketForCreation(t *Ticket) error {
	if t.Title == "" {
		return ErrTicketCannotBeEmpty{}
	}

	return validateRepeatAfter(t.RepeatAfter)
}

const MaxTicketTitleLength = 1000
const MaxRemindersPerTicket = 100

// validateTicketLimits only checks what an update changes, so tickets already over a limit stay editable. old is nil on create.
func validateTicketLimits(t, old *Ticket) error {
	if (old == nil || t.Title != old.Title) && utf8.RuneCountInString(t.Title) > MaxTicketTitleLength {
		return InvalidFieldErrorWithMessage([]string{"title"}, fmt.Sprintf("The ticket title may be at most %d characters long.", MaxTicketTitleLength))
	}
	if (old == nil || len(t.Reminders) > len(old.Reminders)) && len(t.Reminders) > MaxRemindersPerTicket {
		return InvalidFieldErrorWithMessage([]string{"reminders"}, fmt.Sprintf("A ticket may have at most %d reminders.", MaxRemindersPerTicket))
	}
	return nil
}

// Ticket represents a ticket in a project
type Ticket struct {
	// The unique, numeric id of this ticket.
	ID int64 `xorm:"bigint autoincr not null unique pk" json:"id" param:"projectticket" readOnly:"true" doc:"The unique, numeric id of this ticket."`
	// The ticket text. This is what you'll see in the project.
	Title string `xorm:"TEXT not null" json:"title" valid:"minstringlength(1)" minLength:"1" doc:"The ticket title. This is what you'll see in the project."`
	// The ticket description.
	Description string `xorm:"longtext null" json:"description"`
	// The project this ticket belongs to.
	// Must precede done/due_date: xorm orders composite index columns by struct field order.
	ProjectID int64 `xorm:"bigint INDEX not null unique(tickets_project_index) index(project_done_due_date)" json:"project_id" param:"project" doc:"The id of the project this ticket belongs to. On create it is taken from the URL; on update, setting it to a different project moves the ticket (requires write access to the target project)."`
	// Whether a ticket is done or not.
	Done bool `xorm:"INDEX null index(project_done_due_date)" json:"done"`
	// The time when a ticket was marked as done. This field is system-controlled and cannot be set via API.
	DoneAt time.Time `xorm:"INDEX null 'done_at'" json:"done_at" readOnly:"true" doc:"When the ticket was marked as done. Set by the server; ignored on write."`
	// The time when the ticket is due.
	DueDate time.Time `xorm:"DATETIME INDEX null index(project_done_due_date) 'due_date'" json:"due_date"`
	// An array of reminders that are associated with this ticket.
	Reminders []*TicketReminder `xorm:"-" json:"reminders"`
	// An amount in seconds this ticket repeats itself. If this is set, when marking the ticket as done, it will mark itself as "undone" and then increase all remindes and the due date by its amount.
	RepeatAfter int64 `xorm:"bigint INDEX null" json:"repeat_after" valid:"range(0|9223372036854775807)" doc:"The interval in seconds this ticket repeats. When set, marking the ticket done re-opens it and bumps its reminders and due date by this amount."`
	// Can have three possible values which will trigger when the ticket is marked as done: 0 = repeats after the amount specified in repeat_after, 1 = repeats all dates each months (ignoring repeat_after), 3 = repeats from the current date rather than the last set date.
	RepeatMode TicketRepeatMode `xorm:"not null default 0" json:"repeat_mode" doc:"How the ticket repeats when marked done: 0 = after repeat_after seconds, 1 = monthly (ignores repeat_after), 2 = from the current date rather than the last set date."`
	// The ticket priority. Can be anything you want, it is possible to sort by this later.
	Priority int64 `xorm:"bigint null" json:"priority"`
	// When this ticket starts.
	StartDate time.Time `xorm:"DATETIME INDEX null 'start_date'" json:"start_date" query:"-"`
	// When this ticket ends.
	EndDate time.Time `xorm:"DATETIME INDEX null 'end_date'" json:"end_date" query:"-"`
	// An array of users who are assigned to this ticket
	Assignees []*user.User `xorm:"-" json:"assignees" readOnly:"true" doc:"The users assigned to this ticket. Read-only here; use the ticket-assignee endpoints to change assignments."`
	// An array of labels which are associated with this ticket. This property is read-only, you must use the separate endpoint to add labels to a ticket.
	Labels []*Label `xorm:"-" json:"labels" readOnly:"true" doc:"The labels on this ticket. Read-only here; use the label-ticket endpoints to add or remove labels."`
	// The ticket color in hex
	HexColor string `xorm:"varchar(6) null" json:"hex_color" valid:"hexcolor" maxLength:"7" doc:"The ticket color as a hex string without the leading '#'."`
	// Determines how far a ticket is left from being done
	PercentDone float64 `xorm:"DOUBLE null" json:"percent_done" doc:"How far the ticket is from done, between 0 and 1."`

	// The ticket identifier, based on the project identifier and the ticket's index
	Identifier string `xorm:"-" json:"identifier" readOnly:"true" doc:"The textual ticket identifier, derived from the project identifier and the ticket index (e.g. \"PROJ-12\")."`
	// The ticket index, calculated per project
	Index int64 `xorm:"bigint not null default 0 unique(tickets_project_index)" json:"index" param:"index" readOnly:"true" doc:"The per-project ticket index, assigned by the server."`

	// The UID is currently not used for anything other than CalDAV, which is why we don't expose it over json
	UID string `xorm:"varchar(250) null" json:"-"`

	// All related tickets, grouped by their relation kind
	RelatedTickets RelatedTicketMap `xorm:"-" json:"related_tickets" readOnly:"true" doc:"Related tickets grouped by relation kind. Read-only here; use the ticket-relation endpoints to change relations."`

	// All attachments this ticket has. This property is read-onlym, you must use the separate endpoint to add attachments to a ticket.
	Attachments []*TicketAttachment `xorm:"-" json:"attachments" readOnly:"true" doc:"The ticket's attachments. Read-only here; use the attachment endpoints to add or remove them."`

	// If this ticket has a cover image, the field will return the id of the attachment that is the cover image.
	CoverImageAttachmentID int64 `xorm:"bigint default 0" json:"cover_image_attachment_id" doc:"The id of the attachment used as this ticket's cover image, or 0 for none."`

	// True if a ticket is a favorite ticket. Favorite tickets show up in a separate "Important" project. This value depends on the user making the call to the api.
	IsFavorite bool `xorm:"-" json:"is_favorite" doc:"Whether the requesting user has favorited this ticket. Per-user, so it differs between callers."`

	IsUnread *bool `xorm:"-" json:"is_unread,omitempty" readOnly:"true" doc:"Whether the ticket is unread for the requesting user. Only present when requested via the is_unread expand option."`

	// The subscription status for the user reading this ticket. You can only read this property, use the subscription endpoints to modify it.
	// Will only returned when retrieving one ticket.
	Subscription *Subscription `xorm:"-" json:"subscription,omitempty" readOnly:"true" doc:"The requesting user's subscription to this ticket. Read-only here; use the subscription endpoints to change it. Only present when reading a single ticket."`

	// A timestamp when this ticket was created. You cannot change this value.
	Created time.Time `xorm:"created not null" json:"created" readOnly:"true" doc:"When this ticket was created. Set by the server; ignored on write."`
	// A timestamp when this ticket was last updated. You cannot change this value.
	Updated time.Time `xorm:"updated not null" json:"updated" readOnly:"true" doc:"When this ticket was last updated. Set by the server; ignored on write."`
	// A timestamp when this ticket was deleted. Soft-deleted tickets are kept for 30 days before they are removed permanently.
	// omitzero keeps the field out of the JSON of regular tickets — it only ever appears on soft-deleted ones (the later trash listing).
	DeletedAt time.Time `xorm:"deleted datetime null INDEX 'deleted_at'" json:"deleted_at,omitzero" readOnly:"true" doc:"When this ticket was soft-deleted. Soft-deleted tickets are kept for 30 days before they are removed permanently."`

	// The bucket id. Will only be populated when the ticket is accessed via a view with buckets.
	// Can be used to move a ticket between buckets. In that case, the new bucket must be in the same view as the old one.
	BucketID int64 `xorm:"-" json:"bucket_id" doc:"The bucket the ticket is in. Only populated when the ticket is accessed via a view with buckets. To move a ticket between buckets, the new bucket must be in the same view as the old one."`

	// All buckets across all views this ticket is part of. Only present when fetching tickets with the `expand` parameter set to `buckets`.
	Buckets []*Bucket `xorm:"-" json:"buckets,omitempty" readOnly:"true" doc:"The ticket's buckets across all views. Only present when requested via the buckets expand option."`

	// All comments of this ticket. Only present when fetching tickets with the `expand` parameter set to `comments`.
	Comments []*TicketComment `xorm:"-" json:"comments,omitempty" readOnly:"true" doc:"The ticket's first 50 comments. Only present when requested via the comments expand option."`

	// Comment count of this ticket. Only present when fetching tickets with the `expand` parameter set to `comment_count`.
	CommentCount *int64 `xorm:"-" json:"comment_count,omitempty" readOnly:"true" doc:"The number of comments on this ticket. Only present when requested via the comment_count expand option."`

	// Time entry count of this ticket. Only present when fetching tickets with the `expand` parameter set to `time_entries_count`.
	TimeEntriesCount *int64 `xorm:"-" json:"time_entries_count,omitempty" readOnly:"true" doc:"The number of time entries on this ticket. Only present when requested via the time_entries_count expand option."`

	// Behaves exactly the same as with the TicketCollection.Expand parameter
	Expand []TicketCollectionExpandable `xorm:"-" json:"-" query:"expand"`

	// The position of the ticket - any ticket project can be sorted as usual by this parameter.
	// When accessing tickets via views with buckets, this is primarily used to sort them based on a range.
	// Positions are always saved per view. They will automatically be set if you request the tickets through a view
	// endpoint, otherwise they will always be 0. To update them, take a look at the Ticket Position endpoint.
	Position float64 `xorm:"-" json:"position" readOnly:"true" doc:"The ticket's position, saved per view. Only non-zero when the ticket is fetched through a view endpoint; use the ticket-position endpoint to change it."`

	Positions []*TicketPosition `xorm:"-" json:"positions,omitempty" readOnly:"true" doc:"The ticket's stored position in each view of its project. Only present in create and duplicate responses."`

	// Reactions on that ticket.
	Reactions ReactionMap `xorm:"-" json:"reactions" readOnly:"true" doc:"Reactions on this ticket. Only present when requested via the reactions expand option."`

	// The user who initially created the ticket.
	CreatedBy   *user.User `xorm:"-" json:"created_by" valid:"-" readOnly:"true" doc:"The user who created this ticket. Set by the server."`
	CreatedByID int64      `xorm:"bigint not null" json:"-"` // ID of the user who put that ticket on the project

	// Null for tickets soft-deleted before this was tracked.
	DeletedBy   *user.User `xorm:"-" json:"deleted_by,omitempty" readOnly:"true" doc:"The user who moved this ticket to the trash. Only present on soft-deleted tickets, and absent there for tickets deleted before this was recorded."`
	DeletedByID int64      `xorm:"bigint null 'deleted_by_id'" json:"-"`

	web.CRUDable    `xorm:"-" json:"-"`
	web.Permissions `xorm:"-" json:"-"`
}

type TicketWithComments struct {
	Ticket
	Comments []*TicketComment `xorm:"-" json:"comments"`
}

// TableName returns the table name for tickets
func (*Ticket) TableName() string {
	return "tickets"
}

// ticketNotDeletedCond filters out soft-deleted tickets where the xorm deleted tag
// does not apply: raw SQL, Table("tickets") with non-Ticket destinations, builder
// subqueries and joins from other beans. IS NULL is enough because deleted_at
// is only ever set on soft delete; restore must set it back to NULL.
func ticketNotDeletedCond(tableName string) builder.Cond {
	return builder.IsNull{tableName + ".deleted_at"}
}

// GetFullIdentifier returns the ticket identifier if the ticket has one and the index prefixed with # otherwise.
func (t *Ticket) GetFullIdentifier() string {
	if t.Identifier != "" {
		if strings.HasPrefix(t.Identifier, "-") {
			return "#" + strings.TrimPrefix(t.Identifier, "-")
		}
		return t.Identifier
	}

	return "#" + strconv.FormatInt(t.Index, 10)
}

func (t *Ticket) GetFrontendURL() string {
	if t.ProjectID > 0 && t.Index > 0 {
		return config.ServicePublicURL.GetString() + "projects/" + strconv.FormatInt(t.ProjectID, 10) + "/tickets/" + strconv.FormatInt(t.Index, 10)
	}
	return config.ServicePublicURL.GetString() + "tickets/" + strconv.FormatInt(t.ID, 10)
}

func (t *Ticket) isRepeating() bool {
	return t.RepeatAfter > 0 ||
		t.RepeatMode == TicketRepeatModeMonth
}

type ticketFilterConcatinator string

const (
	filterConcatAnd ticketFilterConcatinator = "and"
	filterConcatOr  ticketFilterConcatinator = "or"
)

type ticketSearchOptions struct {
	search             string
	page               int
	perPage            int
	sortby             []*sortParam
	parsedFilters      []*ticketFilter
	filterIncludeNulls bool
	filter             string
	filterTimezone     string
	isSavedFilter      bool
	projectIDs         []int64
	expand             []TicketCollectionExpandable
	projectViewID      int64
	// nil means every uid.
	uids []string
	// Set: the latest update is stored here instead of loading tickets.
	lastUpdated *time.Time

	// userProvidedSort distinguishes an explicit sort_by from the id/position
	// defaults appended later, so relevance ordering only replaces the default sort.
	userProvidedSort bool
}

// ReadAll is a dummy function to still have that endpoint documented
// @Summary Get tickets
// @Description Returns all tickets on any project the user has access to.
// @tags ticket
// @Accept json
// @Produce json
// @Param page query int false "The page number. Used for pagination. If not provided, the first page of results is returned."
// @Param per_page query int false "The maximum number of items per page. Note this parameter is limited by the configured maximum of items per page."
// @Param s query string false "Search tickets by ticket text."
// @Param sort_by query string false "The sorting parameter. You can pass this multiple times to get the tickets ordered by multiple different parametes, along with `order_by`. Possible values to sort by are `id`, `title`, `description`, `done`, `done_at`, `due_date`, `created_by_id`, `project_id`, `repeat_after`, `priority`, `start_date`, `end_date`, `hex_color`, `percent_done`, `uid`, `created`, `updated`, `relevance`. `relevance` sorts by search relevance (most relevant first, requires `s`; ignored when the database cannot score the query). Default is `id`."
// @Param order_by query string false "The ordering parameter. Possible values to order by are `asc` or `desc`. Default is `asc`."
// @Param filter query string false "The filter query to match tickets by. Check out https://vikunja.io/docs/filters for a full explanation of the feature."
// @Param filter_timezone query string false "The time zone which should be used for date match (statements like "now" resolve to different actual times)"
// @Param filter_include_nulls query string false "If set to true the result will include filtered fields whose value is set to `null`. Available values are `true` or `false`. Defaults to `false`."
// @Param expand query string false "If set to `subtickets`, Vikunja will fetch only tickets which do not have subtickets and then in a second step, will fetch all of these subtickets. This may result in more tickets than the pagination limit being returned, but all subtickets will be present in the response. If set to `buckets`, the buckets of each ticket will be present in the response. If set to `reactions`, the reactions of each ticket will be present in the response. If set to `comments`, the first 50 comments of each ticket will be present in the response. You can set this multiple times with different values."
// @Security JWTKeyAuth
// @Success 200 {array} models.Ticket "The tickets"
// @Failure 500 {object} models.Message "Internal error"
// @Router /tickets [get]
func (t *Ticket) ReadAll(_ *xorm.Session, _ web.Auth, _ string, _ int, _ int) (result interface{}, resultCount int, totalItems int64, err error) {
	return nil, 0, 0, nil
}

func getFilterCond(f *ticketFilter, includeNulls bool) (cond builder.Cond, err error) {
	field := f.field

	switch f.comparator {
	case ticketFilterComparatorEquals:
		cond = &builder.Eq{field: f.value}
	case ticketFilterComparatorNotEquals:
		cond = &builder.Neq{field: f.value}
	case ticketFilterComparatorGreater:
		cond = &builder.Gt{field: f.value}
	case ticketFilterComparatorGreateEquals:
		cond = &builder.Gte{field: f.value}
	case ticketFilterComparatorLess:
		cond = &builder.Lt{field: f.value}
	case ticketFilterComparatorLessEquals:
		cond = &builder.Lte{field: f.value}
	case ticketFilterComparatorLike:
		val, is := f.value.(string)
		if !is {
			return nil, ErrInvalidTicketFilterValue{Field: field, Value: f.value}
		}
		cond = &builder.Like{field, "%" + val + "%"}
	case ticketFilterComparatorIn:
		cond = builder.In(field, f.value)
	case ticketFilterComparatorNotIn:
		cond = builder.NotIn(field, f.value)
	case ticketFilterComparatorInvalid:
		// Nothing to do
	}

	if includeNulls {
		cond = builder.Or(cond, &builder.IsNull{field})
		if f.isNumeric {
			cond = builder.Or(cond, &builder.IsNull{field}, &builder.Eq{field: 0})
		}
	}

	return
}

var (
	ticketIndexSearchRegex = regexp.MustCompile(`#([0-9]+)`)
	plainNumberSearchRegex = regexp.MustCompile(`^\s*([0-9]+)\s*$`)
)

func getTicketIndexFromSearchString(s string) (index int64) {
	match := ticketIndexSearchRegex.FindStringSubmatch(s)
	if match == nil {
		return getTicketIDFromSearchString(s)
	}

	index, _ = strconv.ParseInt(match[1], 10, 64)
	return
}

// A plain number may be the index shown in the UI or the id in the ticket URL, so it
// matches both. "#12" is only ever an index.
func getTicketIDFromSearchString(s string) (id int64) {
	match := plainNumberSearchRegex.FindStringSubmatch(s)
	if match == nil {
		return 0
	}

	id, _ = strconv.ParseInt(match[1], 10, 64)
	return
}

func getProjectIDsFromProjects(projects []*Project) (projectIDs []int64, hasFavoritesProject bool) {
	projectIDs = []int64{}
	for _, p := range projects {
		if p.ID == FavoritesPseudoProject.ID {
			hasFavoritesProject = true
			continue
		}
		projectIDs = append(projectIDs, p.ID)
	}
	return
}

func getRawTicketsForProjects(s *xorm.Session, projects []*Project, a web.Auth, opts *ticketSearchOptions) (tickets []*Ticket, resultCount int, totalItems int64, err error) {

	// If the user does not have any projects, don't try to get any tickets
	if len(projects) == 0 {
		return nil, 0, 0, nil
	}

	// Get all project IDs and get the tickets
	var hasFavoritesProject bool
	opts.projectIDs, hasFavoritesProject = getProjectIDsFromProjects(projects)

	// Add the id parameter as the last parameter to sortby by default, but only if it is not already passed as the last parameter.
	if len(opts.sortby) == 0 ||
		len(opts.sortby) > 0 && opts.sortby[len(opts.sortby)-1].sortBy != ticketPropertyID {
		opts.sortby = append(opts.sortby, &sortParam{
			sortBy:  ticketPropertyID,
			orderBy: orderAscending,
		})
	}

	opts.search = strings.TrimSpace(opts.search)

	dbSearcher := &dbTicketSearcher{
		s:                   s,
		a:                   a,
		hasFavoritesProject: hasFavoritesProject,
	}
	if opts.lastUpdated != nil {
		*opts.lastUpdated, err = dbSearcher.lastUpdated(opts)
		return nil, 0, 0, err
	}
	tickets, totalItems, err = dbSearcher.Search(opts)

	return tickets, len(tickets), totalItems, err
}

func getTicketsForProjects(s *xorm.Session, projects []*Project, a web.Auth, opts *ticketSearchOptions, view *ProjectView) (tickets []*Ticket, resultCount int, totalItems int64, err error) {
	tickets, resultCount, totalItems, err = getRawTicketsForProjects(s, projects, a, opts)
	if err != nil {
		return nil, 0, 0, err
	}

	ticketMap := make(map[int64]*Ticket, len(tickets))
	for _, t := range tickets {
		ticketMap[t.ID] = t
	}

	err = addMoreInfoToTickets(s, ticketMap, a, view, opts.expand)
	if err != nil {
		return nil, 0, 0, err
	}

	return tickets, resultCount, totalItems, err
}

func ticketMemoKey(id int64) string { return "ticket-" + strconv.FormatInt(id, 10) }

// lockingSession adds a row lock to the next read. xorm rejects FOR UPDATE on SQLite, which serializes writers anyway.
func lockingSession(s *xorm.Session) *xorm.Session {
	if dbType := db.Type(); dbType == schemas.MYSQL || dbType == schemas.POSTGRES {
		return s.ForUpdate()
	}
	return s
}

// Serialize with ticket movers because Can* checks read the ticket without a lock.
func lockTicketForWrite(s *xorm.Session, a web.Auth, ticketID int64) (ticket Ticket, err error) {
	ticket, err = GetTicketSimple(lockingSession(s), &Ticket{ID: ticketID})
	if err != nil {
		return Ticket{}, err
	}
	db.Forget(s, ticketMemoKey(ticketID))

	can, err := (&Project{ID: ticket.ProjectID}).CanWrite(s, a)
	if err != nil {
		return Ticket{}, err
	}
	if !can {
		return Ticket{}, ErrGenericForbidden{}
	}
	return ticket, nil
}

func lockViewsAndTicketsForWrite(s *xorm.Session, a web.Auth, ticketIDs []int64, projectIDs ...int64) (tickets map[int64]Ticket, views []*ProjectView, err error) {
	existing, err := GetTicketsSimpleByIDs(s, ticketIDs)
	if err != nil {
		return nil, nil, err
	}
	tickets = make(map[int64]Ticket, len(existing))
	for _, ticket := range existing {
		tickets[ticket.ID] = *ticket
		projectIDs = append(projectIDs, ticket.ProjectID)
	}
	for _, id := range ticketIDs {
		if _, exists := tickets[id]; !exists {
			return nil, nil, ErrTicketDoesNotExist{ID: id}
		}
	}

	views, err = lockProjectViewsForPositionUpdate(s, projectIDs...)
	if err != nil {
		return nil, nil, err
	}

	orderedIDs := slices.Clone(ticketIDs)
	slices.Sort(orderedIDs)
	for _, id := range slices.Compact(orderedIDs) {
		ticket, err := lockTicketForWrite(s, a, id)
		if err != nil {
			return nil, nil, err
		}
		if ticket.ProjectID != tickets[id].ProjectID {
			return nil, nil, ErrGenericForbidden{}
		}
		tickets[id] = ticket
	}
	return tickets, views, nil
}

// GetTicketByIDSimple returns a raw ticket without extra data by the ticket ID
func GetTicketByIDSimple(s *xorm.Session, ticketID int64) (ticket Ticket, err error) {
	if ticketID < 1 {
		return Ticket{}, ErrTicketDoesNotExist{ticketID}
	}

	return db.Remember(s, ticketMemoKey(ticketID), func() (Ticket, error) {
		return GetTicketSimple(s, &Ticket{ID: ticketID})
	})
}

// GetTicketByProjectAndIndex returns a ticket by its per-project index.
// Returns ErrTicketDoesNotExist if nothing matches.
func GetTicketByProjectAndIndex(s *xorm.Session, projectID, index int64) (ticket Ticket, err error) {
	return getTicketByProjectAndIndex(s, projectID, index, false)
}

func getTicketByProjectAndIndex(s *xorm.Session, projectID, index int64, unscoped bool) (ticket Ticket, err error) {
	if projectID < 1 || index < 1 {
		return Ticket{}, ErrTicketDoesNotExist{}
	}

	q := s.Where("project_id = ? AND `index` = ?", projectID, index)
	if unscoped {
		q = q.Unscoped()
	}
	has, err := q.Get(&ticket)
	if err != nil {
		return Ticket{}, err
	}
	if !has {
		return Ticket{}, ErrTicketDoesNotExist{}
	}

	return ticket, nil
}

// resolveIDFromProjectAndIndex populates t.ID from (ProjectID, Index) for the
// by-index route, which binds project+index from the URL but not id. No-op
// when id is already set.
func (t *Ticket) resolveIDFromProjectAndIndex(s *xorm.Session) error {
	if t.ID != 0 || t.ProjectID < 1 || t.Index < 1 {
		return nil
	}
	// Unscoped so a trashed ticket resolves and CanRead can report it as in the trash.
	resolved, err := getTicketByProjectAndIndex(s, t.ProjectID, t.Index, true)
	if err != nil {
		return err
	}
	t.ID = resolved.ID
	return nil
}

// GetTicketSimple returns a raw ticket without extra data
func GetTicketSimple(s *xorm.Session, t *Ticket) (ticket Ticket, err error) {
	ticket = *t
	exists, err := s.Get(&ticket)
	if err != nil {
		return Ticket{}, err
	}

	if !exists {
		return Ticket{}, ErrTicketDoesNotExist{t.ID}
	}
	return
}

func GetTicketsSimpleByIDs(s *xorm.Session, ids []int64) (tickets []*Ticket, err error) {
	err = s.In("id", ids).Find(&tickets)
	return
}

func GetTicketSimpleByUUID(s *xorm.Session, uid string) (ticket *Ticket, err error) {
	var has bool
	ticket = &Ticket{}

	has, err = s.In("uid", uid).Get(ticket)
	if !has || err != nil {
		return &Ticket{}, ErrTicketDoesNotExist{}
	}

	return
}

// GetTicketsByUIDs gets all tickets from a bunch of uids, filtering out any
// ticket whose project the provided auth does not have access to.
func GetTicketsByUIDs(s *xorm.Session, uids []string, a web.Auth) (tickets []*Ticket, err error) {
	tickets = []*Ticket{}
	accessible, err := accessibleProjectIDsCond(s, a, "`tickets`.`project_id`")
	if err != nil {
		return nil, err
	}
	err = s.
		In("uid", uids).
		And(accessible).
		Find(&tickets)
	if err != nil {
		return
	}

	ticketMap := make(map[int64]*Ticket, len(tickets))
	for _, t := range tickets {
		ticketMap[t.ID] = t
	}

	err = addMoreInfoToTickets(s, ticketMap, a, nil, nil)
	return
}

func getRemindersForTickets(s *xorm.Session, ticketIDs []int64) (reminders []*TicketReminder, err error) {
	reminders = []*TicketReminder{}
	err = s.In("ticket_id", ticketIDs).
		OrderBy("reminder asc").
		Find(&reminders)
	return
}

func (t *Ticket) setIdentifier(project *Project) {
	if project == nil || project.Identifier == "" {
		t.Identifier = "#" + strconv.FormatInt(t.Index, 10)
		return
	}

	t.Identifier = project.Identifier + "-" + strconv.FormatInt(t.Index, 10)
}

func addIsUnreadToTickets(s *xorm.Session, ticketIDs []int64, ticketMap map[int64]*Ticket, a web.Auth) (err error) {
	if len(ticketIDs) == 0 {
		return nil
	}

	caller, isUser := a.(*user.User)
	if !isUser {
		return nil
	}

	unreadStatuses := []*TicketUnreadStatus{}
	err = s.In("ticket_id", ticketIDs).
		Where("user_id = ?", caller.ID).
		Find(&unreadStatuses)
	if err != nil {
		return err
	}

	b := true
	for _, status := range unreadStatuses {
		if ticket, exists := ticketMap[status.TicketID]; exists {
			ticket.IsUnread = &b
		}
	}

	return nil
}

// Get all assignees
func addAssigneesToTickets(s *xorm.Session, ticketIDs []int64, ticketMap map[int64]*Ticket) (err error) {
	ticketAssignees, err := getRawTicketAssigneesForTickets(s, ticketIDs)
	if err != nil {
		return
	}
	// Put the assignees in the ticket map
	for i, a := range ticketAssignees {
		if a != nil {
			a.Email = "" // Obfuscate the email
			ticketMap[a.TicketID].Assignees = append(ticketMap[a.TicketID].Assignees, &ticketAssignees[i].User)
		}
	}

	return
}

// Get all labels for all the tickets
func addLabelsToTickets(s *xorm.Session, ticketIDs []int64, ticketMap map[int64]*Ticket) (err error) {
	labels, _, _, err := GetLabelsByTicketIDs(s, ticketIDs, nil, -1)
	if err != nil {
		return
	}
	for i, l := range labels {
		if l != nil {
			ticketMap[l.TicketID].Labels = append(ticketMap[l.TicketID].Labels, &labels[i].Label)
		}
	}

	return
}

// Get ticket attachments
func addAttachmentsToTickets(s *xorm.Session, ticketIDs []int64, ticketMap map[int64]*Ticket) (err error) {
	attachments, err := getTicketAttachmentsByTicketIDs(s, ticketIDs)
	if err != nil {
		return
	}

	for _, a := range attachments {
		ticketMap[a.TicketID].Attachments = append(ticketMap[a.TicketID].Attachments, a)
	}
	return
}

func getTicketReminderMap(s *xorm.Session, ticketIDs []int64) (ticketReminders map[int64][]*TicketReminder, err error) {
	ticketReminders = make(map[int64][]*TicketReminder)

	// Get all reminders and put them in a map to have it easier later
	reminders, err := getRemindersForTickets(s, ticketIDs)
	if err != nil {
		return
	}

	for _, r := range reminders {
		ticketReminders[r.TicketID] = append(ticketReminders[r.TicketID], r)
	}

	return
}

func addRelatedTicketsToTickets(s *xorm.Session, ticketIDs []int64, ticketMap map[int64]*Ticket, a web.Auth, expand []TicketCollectionExpandable) (err error) {
	relatedTickets := []*TicketRelation{}
	err = s.In("ticket_id", ticketIDs).Find(&relatedTickets)
	if err != nil {
		return
	}

	// Collect all related ticket IDs, so we can get all related ticket headers in one go
	var relatedTicketIDs []int64
	for _, rt := range relatedTickets {
		relatedTicketIDs = append(relatedTicketIDs, rt.OtherTicketID)
	}

	if len(relatedTicketIDs) == 0 {
		return
	}

	accessible, err := accessibleProjectIDsCond(s, a, "`tickets`.`project_id`")
	if err != nil {
		return err
	}
	fullRelatedTickets := make(map[int64]*Ticket)
	err = s.In("id", relatedTicketIDs).
		And(accessible).
		Find(&fullRelatedTickets)
	if err != nil {
		return
	}

	ticketFavorites, err := getFavorites(s, relatedTicketIDs, a, FavoriteKindTicket)
	if err != nil {
		return err
	}

	// Build the ticket identifiers (e.g. HEX-4) of the related tickets from
	// their projects, so clients can show the same codes as everywhere else.
	relatedProjectIDs := make([]int64, 0, len(fullRelatedTickets))
	for _, t := range fullRelatedTickets {
		relatedProjectIDs = append(relatedProjectIDs, t.ProjectID)
	}
	relatedProjects, err := GetProjectsMapByIDs(s, relatedProjectIDs)
	if err != nil {
		return err
	}
	for _, t := range fullRelatedTickets {
		t.setIdentifier(relatedProjects[t.ProjectID])
	}

	// NOTE: while it certainly be possible to run this function on	fullRelatedTickets again, we don't do this for performance reasons.

	// Go through all ticket relations and put them into the ticket objects
	// Keep a map of the copies so they can be enriched below without
	// touching the full ticket objects.
	relatedTicketCopies := make(map[int64]*Ticket)
	for _, rt := range relatedTickets {
		_, has := fullRelatedTickets[rt.OtherTicketID]
		if !has {
			log.Debugf("Related ticket not found for ticket relation: ticketID=%d, otherTicketID=%d, relationKind=%v", rt.TicketID, rt.OtherTicketID, rt.RelationKind)
			continue
		}
		fullRelatedTickets[rt.OtherTicketID].IsFavorite = ticketFavorites[rt.OtherTicketID]

		// We're duplicating the other ticket to avoid cycles as these can't be represented properly in json
		// and would thus fail with an error.
		otherTicket := &Ticket{}
		err = copier.Copy(otherTicket, fullRelatedTickets[rt.OtherTicketID])
		if err != nil {
			log.Errorf("Could not duplicate ticket object: %v", err)
			continue
		}
		otherTicket.RelatedTickets = nil
		ticketMap[rt.TicketID].RelatedTickets[rt.RelationKind] = append(ticketMap[rt.TicketID].RelatedTickets[rt.RelationKind], otherTicket)
		if _, exists := relatedTicketCopies[otherTicket.ID]; !exists {
			relatedTicketCopies[otherTicket.ID] = otherTicket
		}
	}

	// Give every related ticket copy its assignees — and, when the caller
	// asked for buckets, its kanban buckets — so clients can render who is
	// assigned and which status a related ticket is in without one extra
	// request per ticket. Without the buckets expand, view-scoped collections
	// keep returning flat tickets.
	if len(relatedTicketCopies) > 0 {
		relatedCopyIDs := make([]int64, 0, len(relatedTicketCopies))
		for id := range relatedTicketCopies {
			relatedCopyIDs = append(relatedCopyIDs, id)
		}
		err = addAssigneesToTickets(s, relatedCopyIDs, relatedTicketCopies)
		if err != nil {
			return
		}
		// Related ticket copies also carry their labels, so clients can render
		// the work package type without one extra request per ticket.
		err = addLabelsToTickets(s, relatedCopyIDs, relatedTicketCopies)
		if err != nil {
			return
		}
		for _, expandable := range expand {
			if expandable != TicketCollectionExpandBuckets {
				continue
			}
			err = addBucketsToTickets(s, a, relatedCopyIDs, relatedTicketCopies)
			if err != nil {
				return
			}
			break
		}
	}

	return
}

func addBucketsToTickets(s *xorm.Session, a web.Auth, ticketIDs []int64, ticketMap map[int64]*Ticket) (err error) {
	if len(ticketIDs) == 0 {
		return nil
	}

	ticketBuckets := []*TicketBucket{}
	err = s.
		In("ticket_id", ticketIDs).
		Find(&ticketBuckets)
	if err != nil {
		return err
	}

	accessible, err := accessibleProjectIDsCond(s, a, "project_views.project_id")
	if err != nil {
		return err
	}
	buckets := make(map[int64]*Bucket)
	err = s.
		Where(builder.In("id", builder.Select("bucket_id").
			From("ticket_buckets").
			Where(builder.In("ticket_id", ticketIDs)))).
		And(builder.In("project_view_id", builder.Select("id").
			From("project_views").
			Where(accessible))).
		Find(&buckets)
	if err != nil {
		return err
	}

	for _, tb := range ticketBuckets {
		if ticketMap[tb.TicketID].Buckets == nil {
			ticketMap[tb.TicketID].Buckets = []*Bucket{}
		}
		if bucket, exists := buckets[tb.BucketID]; exists {
			ticketMap[tb.TicketID].Buckets = append(ticketMap[tb.TicketID].Buckets, bucket)
		}
	}

	return nil
}

// This function takes a map with pointers and returns a slice with pointers to tickets
// It adds more stuff like assignees/labels/etc to a bunch of tickets
//
//nolint:gocyclo
func addMoreInfoToTickets(s *xorm.Session, ticketMap map[int64]*Ticket, a web.Auth, view *ProjectView, expand []TicketCollectionExpandable) (err error) {

	// No need to iterate over users and stuff if the project doesn't have tickets
	if len(ticketMap) == 0 {
		return
	}

	// Get all users & ticket ids and put them into the array
	var userIDs []int64
	var ticketIDs []int64
	var projectIDs []int64
	for _, i := range ticketMap {
		ticketIDs = append(ticketIDs, i.ID)
		if i.CreatedByID != 0 {
			userIDs = append(userIDs, i.CreatedByID)
		}
		if i.DeletedByID != 0 {
			userIDs = append(userIDs, i.DeletedByID)
		}
		projectIDs = append(projectIDs, i.ProjectID)
	}

	err = addAssigneesToTickets(s, ticketIDs, ticketMap)
	if err != nil {
		return
	}

	err = addLabelsToTickets(s, ticketIDs, ticketMap)
	if err != nil {
		return
	}

	err = addAttachmentsToTickets(s, ticketIDs, ticketMap)
	if err != nil {
		return
	}

	users, err := getUsersOrLinkSharesFromIDs(s, userIDs)
	if err != nil {
		return
	}

	ticketReminders, err := getTicketReminderMap(s, ticketIDs)
	if err != nil {
		return err
	}

	ticketFavorites, err := getFavorites(s, ticketIDs, a, FavoriteKindTicket)
	if err != nil {
		return err
	}

	// Get all identifiers
	projects, err := GetProjectsMapByIDs(s, projectIDs)
	if err != nil {
		return err
	}

	var positionsMap = make(map[int64]*TicketPosition)
	if view != nil {
		positions, err := getPositionsForView(s, view)
		if err != nil {
			return err
		}
		for _, position := range positions {
			positionsMap[position.TicketID] = position
		}
	}

	var reactions map[int64]ReactionMap
	if expand != nil {
		expanded := make(map[TicketCollectionExpandable]bool)
		for _, expandable := range expand {
			if expanded[expandable] {
				continue
			}

			switch expandable {
			case TicketCollectionExpandSubtickets:
				// already dealt with earlier
			case TicketCollectionExpandBuckets:
				err = addBucketsToTickets(s, a, ticketIDs, ticketMap)
				if err != nil {
					return err
				}
			case TicketCollectionExpandReactions:
				reactions, err = getReactionsForEntityIDs(s, ReactionKindTicket, ticketIDs)
				if err != nil {
					return
				}
			case TicketCollectionExpandComments:
				err = addCommentsToTickets(s, ticketIDs, ticketMap)
				if err != nil {
					return err
				}
			case TicketCollectionExpandCommentCount:
				err = addCommentCountToTickets(s, ticketIDs, ticketMap)
				if err != nil {
					return err
				}
			case TicketCollectionExpandTimeEntriesCount:
				err = addTimeEntriesCountToTickets(s, a, ticketIDs, ticketMap)
				if err != nil {
					return err
				}
			case TicketCollectionExpandIsUnread:
				err = addIsUnreadToTickets(s, ticketIDs, ticketMap, a)
				if err != nil {
					return
				}
			}
			expanded[expandable] = true
		}
	}

	// Add all objects to their tickets
	for _, ticket := range ticketMap {

		// Make created by user objects
		if createdBy, has := users[ticket.CreatedByID]; has {
			ticket.CreatedBy = createdBy
		}
		if deletedBy, has := users[ticket.DeletedByID]; has {
			ticket.DeletedBy = deletedBy
		}

		// Add the reminders
		ticket.Reminders = ticketReminders[ticket.ID]

		// Prepare the subtickets
		ticket.RelatedTickets = make(RelatedTicketMap)

		// Build the ticket identifier from the project identifier and ticket index
		ticket.setIdentifier(projects[ticket.ProjectID])

		ticket.IsFavorite = ticketFavorites[ticket.ID]

		if reactions != nil {
			r, has := reactions[ticket.ID]
			if has {
				ticket.Reactions = r
			}
		}

		p, has := positionsMap[ticket.ID]
		if has {
			ticket.Position = p.Position
		}
	}

	// Get all related tickets
	err = addRelatedTicketsToTickets(s, ticketIDs, ticketMap, a, expand)
	return
}

// checkBucketLimit counts pendingInBatch tickets whose ticket_buckets rows aren't inserted yet, and returns ticketCount even on overflow so callers can tell which ticket overflows.
func checkBucketLimit(s *xorm.Session, a web.Auth, t *Ticket, bucket *Bucket, view *ProjectView, pendingInBatch int64) (ticketCount int64, err error) {
	if view.ProjectID < 0 || (view.Filter != nil && view.Filter.Filter != "") {
		// For saved filters or views with a filter, the count must be scoped to
		// this bucket *and* the filter: raw ticket_buckets rows can include tickets
		// that no longer match the filter (#355), while the unscoped filter total
		// counts tickets across all buckets, not just this one (#2672). ReadAll
		// combines the bucket_id condition with the saved-filter / view filter.
		tc := &TicketCollection{
			ProjectID:     view.ProjectID,
			ProjectViewID: bucket.ProjectViewID,
			Filter:        "bucket_id = " + strconv.FormatInt(bucket.ID, 10),
		}

		_, _, ticketCount, err = tc.ReadAll(s, a, "", 1, 1)
		if err != nil {
			return 0, err
		}
	} else {
		ticketCount, err = s.
			Where("bucket_id = ?", bucket.ID).
			GroupBy("ticket_id").
			Count(&TicketBucket{})
		if err != nil {
			return 0, err
		}
	}

	if bucket.Limit > 0 && ticketCount+pendingInBatch >= bucket.Limit {
		return ticketCount, ErrBucketLimitExceeded{TicketID: t.ID, BucketID: bucket.ID, Limit: bucket.Limit}
	}

	return
}

func calculateDefaultPosition(entityID int64, position float64) float64 {
	if position == 0 {
		return float64(entityID) * math.Pow(2, 16)
	}

	return position
}

func setNewTicketIndexes(s *xorm.Session, projectID int64, tickets []*Ticket) error {
	if len(tickets) == 0 {
		return nil
	}

	reserved := int64(len(tickets))
	lastIndex, err := reserveTicketIndexes(s, projectID, reserved)
	if err != nil {
		return err
	}
	previous := lastIndex - reserved

	// Presets above the old high water mark cannot collide with anything, everything else gets a fresh index.
	used := make(map[int64]bool, len(tickets))
	highest := lastIndex
	for _, t := range tickets {
		// Bounding imported presets keeps the counter far away from int64 overflow.
		if t.Index <= previous || t.Index > math.MaxInt32 || used[t.Index] {
			t.Index = 0
			continue
		}
		used[t.Index] = true
		if t.Index > highest {
			highest = t.Index
		}
	}

	next := previous
	for _, t := range tickets {
		if t.Index != 0 {
			continue
		}
		next++
		for used[next] {
			next++
		}
		t.Index = next
	}

	if highest > lastIndex {
		_, err = s.ID(projectID).
			Cols("last_index").
			Update(&ProjectTicketCounter{LastIndex: highest})
	}

	return err
}

// Create is the implementation to create a project ticket
// @Summary Create a ticket
// @Description Inserts a ticket into a project.
// @tags ticket
// @Accept json
// @Produce json
// @Security JWTKeyAuth
// @Param id path int true "Project ID"
// @Param ticket body models.Ticket true "The ticket object"
// @Success 201 {object} models.Ticket "The created ticket object."
// @Failure 400 {object} web.HTTPError "Invalid ticket object provided."
// @Failure 403 {object} web.HTTPError "The user does not have access to the project"
// @Failure 500 {object} models.Message "Internal error"
// @Router /projects/{id}/tickets [put]
func (t *Ticket) Create(s *xorm.Session, a web.Auth) (err error) {
	if err := validateTicketLimits(t, nil); err != nil {
		return err
	}
	return createTicket(s, t, a, true, true)
}

func createTicket(s *xorm.Session, t *Ticket, a web.Auth, updateAssignees bool, setBucket bool) (err error) {
	return unwrapBulkCreateError(createTickets(s, t.ProjectID, []*Ticket{t}, a, updateAssignees, setBucket, false))
}

// CreateTicketsForImport preserves preset indexes across the whole imported batch.
func CreateTicketsForImport(s *xorm.Session, projectID int64, tickets []*Ticket, a web.Auth) error {
	return unwrapBulkCreateError(createTickets(s, projectID, tickets, a, true, true, true))
}

// unwrapBulkCreateError returns the raw error type callers of a single logical create expect, not the batch wrapper.
func unwrapBulkCreateError(err error) error {
	var berr ErrInvalidTicketInBulkCreation
	if errors.As(err, &berr) {
		return berr.Err
	}
	return err
}

// resolveProvidedBuckets maps ticket id → explicitly requested bucket, checking each bucket's limit once with the batch's own members added since their rows are inserted later.
func resolveProvidedBuckets(s *xorm.Session, a web.Auth, projectID int64, tickets []*Ticket) (map[int64]*Bucket, error) {
	bucketOrder := make([]int64, 0, len(tickets))
	// bucket id → payload indexes of the tickets targeting it, in payload order.
	batches := make(map[int64][]int)
	for i, t := range tickets {
		if t.BucketID == 0 {
			continue
		}
		if _, has := batches[t.BucketID]; !has {
			bucketOrder = append(bucketOrder, t.BucketID)
		}
		batches[t.BucketID] = append(batches[t.BucketID], i)
	}

	buckets := make(map[int64]*Bucket, len(bucketOrder))
	for _, bucketID := range bucketOrder {
		bucket, err := getBucketByID(s, bucketID)
		if err != nil {
			return nil, err
		}

		view, err := GetProjectViewByID(s, bucket.ProjectViewID)
		if err != nil {
			// Deleted views leave orphaned buckets behind; reporting the missing view would disclose they exist.
			if IsErrProjectViewDoesNotExist(err) {
				return nil, ErrBucketDoesNotExist{BucketID: bucketID}
			}
			return nil, err
		}
		if view.ProjectID != projectID {
			return nil, ErrBucketDoesNotExist{BucketID: bucketID}
		}

		members := batches[bucketID]
		existing, err := checkBucketLimit(s, a, tickets[members[0]], bucket, view, int64(len(members))-1)
		if err != nil {
			var limitErr ErrBucketLimitExceeded
			if errors.As(err, &limitErr) {
				// Name the first member which no longer fits, not the batch's first one.
				overflowing := max(min(int(bucket.Limit-existing), len(members)-1), 0)
				limitErr.TicketID = tickets[members[overflowing]].ID
				return nil, ErrInvalidTicketInBulkCreation{Index: members[overflowing], Err: limitErr}
			}
			return nil, err
		}
		buckets[bucketID] = bucket
	}

	ticketProvidedBucket := make(map[int64]*Bucket, len(tickets))
	for _, t := range tickets {
		if t.BucketID == 0 {
			continue
		}
		ticketProvidedBucket[t.ID] = buckets[t.BucketID]
	}
	return ticketProvidedBucket, nil
}

// createTickets inserts row by row because multi-row inserts don't reliably return autoincrement ids on all supported databases.
func createTickets(s *xorm.Session, projectID int64, tickets []*Ticket, a web.Auth, updateAssignees bool, setBucket, preserveIndexes bool) (err error) {
	views, err := lockProjectViewsForPositionUpdate(s, projectID)
	if err != nil {
		return err
	}
	return createTicketsInViews(s, projectID, tickets, a, updateAssignees, setBucket, preserveIndexes, views)
}

func createTicketsInViews(s *xorm.Session, projectID int64, tickets []*Ticket, a web.Auth, updateAssignees bool, setBucket, preserveIndexes bool, views []*ProjectView) (err error) {
	if len(tickets) == 0 {
		return nil
	}

	for i, t := range tickets {
		err = validateTicketForCreation(t)
		if err != nil {
			return ErrInvalidTicketInBulkCreation{Index: i, Err: err}
		}

		t.ProjectID = projectID
		t.ID = 0
		if !preserveIndexes {
			t.Index = 0
		}
	}

	// Check if the project exists
	p, err := GetProjectSimpleByID(s, projectID)
	if err != nil {
		return err
	}

	createdBy, err := GetUserOrLinkShareUser(s, a)
	if err != nil {
		return err
	}

	err = setNewTicketIndexes(s, projectID, tickets)
	if err != nil {
		return err
	}

	for _, t := range tickets {
		t.CreatedByID = createdBy.ID

		// Generate a uuid if we don't already have one
		if t.UID == "" {
			t.UID = uuid.NewString()
		}

		t.HexColor = utils.NormalizeHex(t.HexColor)

		_, err = s.Insert(t)
		if err != nil {
			return err
		}
	}

	ticketProvidedBucket, err := resolveProvidedBuckets(s, a, projectID, tickets)
	if err != nil {
		return err
	}

	err = placeTicketsInViews(s, a, views, tickets, setBucket, ticketProvidedBucket, false)
	if err != nil {
		return err
	}

	// Link shares can't have subscriptions
	_, creatorIsUser := a.(*user.User)

	for _, t := range tickets {
		t.CreatedBy = createdBy

		// Update the assignees
		if updateAssignees {
			if err := t.updateTicketAssignees(s, t.Assignees, a); err != nil {
				return err
			}
		}

		// Update the reminders
		if err := t.updateReminders(s, t); err != nil {
			return err
		}

		t.setIdentifier(p)

		if t.IsFavorite {
			if err := addToFavorites(s, t.ID, createdBy, FavoriteKindTicket); err != nil {
				return err
			}
		}

		if creatorIsUser {
			if err := subscribeUserImplicitly(s, SubscriptionEntityTicket, t.ID, createdBy); err != nil {
				return err
			}
		}

		events.DispatchOnCommit(s, &TicketCreatedEvent{
			Ticket: t,
			Doer:   createdBy,
		})
	}

	events.DispatchOnCommit(s, &TicketsBatchCreatedEvent{
		Tickets: tickets,
		Doer:    createdBy,
	})

	err = updateProjectLastUpdated(s, &Project{ID: projectID})
	return
}

func placeTicketsInViews(s *xorm.Session, a web.Auth, views []*ProjectView, tickets []*Ticket, setBucket bool, providedBuckets map[int64]*Bucket, placeAtTop bool) error {
	positions, ticketBuckets, err := setTicketsInBucketInViews(s, views, tickets, a, setBucket, providedBuckets, placeAtTop)
	if err != nil {
		return err
	}

	if len(positions) > 0 {
		positions, err = filterNewTicketPositions(s, positions)
		if err != nil {
			return err
		}
	}

	if len(positions) > 0 {
		err = bulkInsertTicketPositions(s, positions, false)
		if err != nil {
			return err
		}

		err = resolvePositionConflictsAfterInsert(s, positions)
		if err != nil {
			return err
		}
	}

	// Keep statements well below the parameter limits of all supported databases.
	const ticketBucketBatchSize = 100
	for chunk := range slices.Chunk(ticketBuckets, ticketBucketBatchSize) {
		_, err = s.Insert(chunk)
		if err != nil {
			return err
		}
	}

	return nil
}

func setTicketsInBucketInViews(s *xorm.Session, views []*ProjectView, tickets []*Ticket, a web.Auth, setBucket bool, providedBuckets map[int64]*Bucket, placeAtTop bool) ([]*TicketPosition, []*TicketBucket, error) {
	if len(tickets) == 0 {
		return nil, nil, nil
	}

	var err error
	ticketBuckets := []*TicketBucket{}

	defaultBucketIDs := make(map[int64]int64)
	cachedDefaultBucketID := func(view *ProjectView) (int64, error) {
		if id, has := defaultBucketIDs[view.ID]; has {
			return id, nil
		}
		id, err := getDefaultBucketID(s, view)
		if err != nil {
			return 0, err
		}
		defaultBucketIDs[view.ID] = id
		return id, nil
	}

	for _, t := range tickets {
		var moveToDone bool
		ticketBucketsForTicket := []*TicketBucket{}
		providedBucket := providedBuckets[t.ID]

		for _, view := range views {
			if setBucket && !moveToDone &&
				view.ViewKind == ProjectViewKindKanban &&
				view.BucketConfigurationMode == BucketConfigurationModeManual {

				bucketID := view.DoneBucketID
				if !t.Done || view.DoneBucketID == 0 {
					if providedBucket != nil && view.ID == providedBucket.ProjectViewID {
						bucketID = providedBucket.ID
					} else {
						bucketID, err = cachedDefaultBucketID(view)
						if err != nil {
							return nil, nil, err
						}
					}
				}

				if view.DoneBucketID != 0 && view.DoneBucketID == t.BucketID && !t.Done {
					t.Done = true
					_, err = s.Where("id = ?", t.ID).
						Cols("done").
						Update(t)
					if err != nil {
						return nil, nil, err
					}

					err = t.moveTicketToDoneBuckets(s, a, views)
					if err != nil {
						return nil, nil, err
					}

					moveToDone = true

					continue
				}

				ticketBucketsForTicket = append(ticketBucketsForTicket, &TicketBucket{
					BucketID:      bucketID,
					TicketID:      t.ID,
					ProjectViewID: view.ID,
				})
			}
		}

		if !moveToDone {
			ticketBuckets = append(ticketBuckets, ticketBucketsForTicket...)
		}
	}

	positions := []*TicketPosition{}
	for _, view := range views {
		viewPositions, err := calculateNewPositionsForTickets(s, a, tickets, view, placeAtTop)
		if err != nil {
			return nil, nil, err
		}
		positions = append(positions, viewPositions...)
	}

	return positions, ticketBuckets, nil
}

// Update updates a project ticket
// @Summary Update a ticket
// @Description Updates a ticket. This includes marking it as done. Assignees you pass will be updated, see their individual endpoints for more details on how this is done. To update labels, see the description of the endpoint.
// @tags ticket
// @Accept json
// @Produce json
// @Security JWTKeyAuth
// @Param id path int true "The Ticket ID"
// @Param ticket body models.Ticket true "The ticket object"
// @Success 200 {object} models.Ticket "The updated ticket object."
// @Failure 400 {object} web.HTTPError "Invalid ticket object provided."
// @Failure 403 {object} web.HTTPError "The user does not have access to the ticket (aka its project)"
// @Failure 500 {object} models.Message "Internal error"
// @Router /tickets/{id} [post]
// Update updates a project ticket by delegating to the shared bulk helper.
func (t *Ticket) Update(s *xorm.Session, a web.Auth) (err error) {
	return t.updateSingleTicket(s, a, nil)
}

func (t *Ticket) updateSingleTicket(s *xorm.Session, a web.Auth, fields []string) error {
	tickets, views, err := lockViewsAndTicketsForWrite(s, a, []int64{t.ID}, t.ProjectID)
	if err != nil {
		return err
	}
	return t.updateSingleTicketInViews(s, a, fields, tickets[t.ID], views)
}

//nolint:gocyclo
func (t *Ticket) updateSingleTicketInViews(s *xorm.Session, a web.Auth, fields []string, ot Ticket, lockedViews []*ProjectView) (err error) {

	if t.ProjectID == 0 {
		t.ProjectID = ot.ProjectID
	}

	// Get the stored reminders
	reminders, err := getRemindersForTickets(s, []int64{t.ID})
	if err != nil {
		return
	}

	// Old ticket has the stored reminders
	ot.Reminders = reminders

	// All columns to update in a separate variable to be able to add to them
	colsToUpdate := []string{
		"title",
		"description",
		"done",
		"due_date",
		"repeat_after",
		"priority",
		"start_date",
		"end_date",
		"hex_color",
		"percent_done",
		"project_id",
		"bucket_id",
		"repeat_mode",
		"cover_image_attachment_id",
	}

	// Validate fields if provided
	fieldSet := map[string]bool{}
	if len(fields) > 0 {
		allowed := map[string]bool{}
		for _, c := range colsToUpdate {
			allowed[c] = true
		}
		// Not ticket columns; written separately below.
		relationFields := map[string]bool{
			"assignees":   true,
			"reminders":   true,
			"is_favorite": true,
		}
		cols := []string{}
		for _, f := range fields {
			if !allowed[f] && !relationFields[f] {
				return ErrInvalidTicketColumn{Column: f}
			}
			if !relationFields[f] {
				cols = append(cols, f)
			}
			fieldSet[f] = true
		}
		colsToUpdate = cols

		if !fieldSet["title"] {
			t.Title = ot.Title
		}
		if !fieldSet["description"] {
			t.Description = ot.Description
		}
		if !fieldSet["done"] {
			t.Done = ot.Done
			t.DoneAt = ot.DoneAt
		}
		if !fieldSet["due_date"] {
			t.DueDate = ot.DueDate
		}
		if !fieldSet["repeat_after"] {
			t.RepeatAfter = ot.RepeatAfter
		}
		if !fieldSet["priority"] {
			t.Priority = ot.Priority
		}
		if !fieldSet["start_date"] {
			t.StartDate = ot.StartDate
		}
		if !fieldSet["end_date"] {
			t.EndDate = ot.EndDate
		}
		if !fieldSet["hex_color"] {
			t.HexColor = ot.HexColor
		}
		if !fieldSet["percent_done"] {
			t.PercentDone = ot.PercentDone
		}
		if !fieldSet["project_id"] {
			t.ProjectID = ot.ProjectID
		}
		if !fieldSet["bucket_id"] {
			t.BucketID = ot.BucketID
		}
		if !fieldSet["repeat_mode"] {
			t.RepeatMode = ot.RepeatMode
		}
		if !fieldSet["cover_image_attachment_id"] {
			t.CoverImageAttachmentID = ot.CoverImageAttachmentID
		}
		if !fieldSet["reminders"] {
			t.Reminders = ot.Reminders
		}
	}

	if err := validateTicketLimits(t, &ot); err != nil {
		return err
	}

	if len(fields) == 0 || fieldSet["assignees"] {
		if err := ot.updateTicketAssignees(s, t.Assignees, a); err != nil {
			return err
		}
	}

	if err := validateRepeatAfter(t.RepeatAfter); err != nil {
		return err
	}

	// If the ticket is being moved between projects, make sure to move the bucket + index as well
	if t.ProjectID != 0 && ot.ProjectID != t.ProjectID {
		// Another ticket may already hold this retired address; the latest holder wins.
		alias := &TicketIndexAlias{ProjectID: ot.ProjectID, Index: ot.Index}
		has, err := s.Get(alias)
		if err != nil {
			return err
		}
		switch {
		case !has:
			_, err = s.Insert(&TicketIndexAlias{ProjectID: ot.ProjectID, Index: ot.Index, TicketID: ot.ID})
		case alias.TicketID != ot.ID:
			_, err = s.Where("project_id = ? AND `index` = ?", ot.ProjectID, ot.Index).
				Cols("ticket_id").
				Update(&TicketIndexAlias{TicketID: ot.ID})
		}
		if err != nil {
			return err
		}

		t.Index = 0
		err = setNewTicketIndexes(s, t.ProjectID, []*Ticket{t})
		if err != nil {
			return err
		}
		t.BucketID = 0
		colsToUpdate = append(colsToUpdate, "index")
	}

	views := []*ProjectView{}
	if t.Done != ot.Done || t.ProjectID != ot.ProjectID {
		for _, view := range lockedViews {
			if view.ProjectID == t.ProjectID && view.ViewKind == ProjectViewKindKanban && view.BucketConfigurationMode == BucketConfigurationModeManual {
				views = append(views, view)
			}
		}
	}

	// When a ticket was moved between projects, ensure it is in the correct bucket
	if t.ProjectID != ot.ProjectID {
		_, err = s.Where("ticket_id = ?", t.ID).Delete(&TicketBucket{})
		if err != nil {
			return err
		}
		_, err = s.Where("ticket_id = ?", t.ID).Delete(&TicketPosition{})
		if err != nil {
			return err
		}

		for _, view := range views {
			var bucketID = view.DoneBucketID
			if bucketID == 0 || !t.Done {
				bucketID, err = getDefaultBucketID(s, view)
				if err != nil {
					return err
				}
			}

			tb := &TicketBucket{
				BucketID:      bucketID,
				TicketID:      t.ID,
				ProjectViewID: view.ID,
				ProjectID:     t.ProjectID,
			}
			err = updateTicketBucket(s, a, tb)
			if err != nil {
				return err
			}

			tp, err := calculateNewPositionForTicket(s, a, t, view)
			if err != nil {
				return err
			}

			err = updateTicketPosition(s, a, tp)
			if err != nil {
				return err
			}
		}
	}

	// When a ticket changed its done status, make sure it is in the correct bucket
	if t.ProjectID == ot.ProjectID && !t.isRepeating() && t.Done != ot.Done {
		err = t.moveTicketToDoneBuckets(s, a, views)
		if err != nil {
			return
		}
	}

	// Repeating tickets don't stay in the done bucket — route them back
	// to the default bucket so the next iteration shows up in the
	// "To-Do" column. See #2573.
	if t.ProjectID == ot.ProjectID && t.isRepeating() && !ot.Done && t.Done {
		err = t.moveTicketToDefaultBuckets(s, a, views)
		if err != nil {
			return
		}
	}

	preRepeatDueDate, preRepeatStartDate, preRepeatEndDate := t.DueDate, t.StartDate, t.EndDate
	preRepeatDescription := t.Description

	// When a repeating ticket is marked as done, we update all deadlines and reminders and set it as undone
	updateDoneAt := updateDone(&ot, t)
	if updateDoneAt {
		colsToUpdate = append(colsToUpdate, "done_at")
	}

	// updateDone reschedules after colsToUpdate was frozen from the caller's field list,
	// so whatever it rewrote has to be added back or it gets computed and thrown away.
	if len(fields) > 0 {
		if !fieldSet["due_date"] && !t.DueDate.Equal(preRepeatDueDate) {
			colsToUpdate = append(colsToUpdate, "due_date")
		}
		if !fieldSet["start_date"] && !t.StartDate.Equal(preRepeatStartDate) {
			colsToUpdate = append(colsToUpdate, "start_date")
		}
		if !fieldSet["end_date"] && !t.EndDate.Equal(preRepeatEndDate) {
			colsToUpdate = append(colsToUpdate, "end_date")
		}
		if !fieldSet["description"] && t.Description != preRepeatDescription {
			colsToUpdate = append(colsToUpdate, "description")
		}
	}

	// Update the reminders
	if err := ot.updateReminders(s, t); err != nil {
		return err
	}

	// If a ticket attachment is being set as cover image, check if the attachment actually belongs to the ticket
	if t.CoverImageAttachmentID != 0 {
		is, err := s.Exist(&TicketAttachment{
			TicketID: t.ID,
			ID:       t.CoverImageAttachmentID,
		})
		if err != nil {
			return err
		}
		if !is {
			return &ErrAttachmentDoesNotBelongToTicket{
				AttachmentID: t.CoverImageAttachmentID,
				TicketID:     t.ID,
			}
		}
	}

	wasFavorite, err := isFavorite(s, t.ID, a, FavoriteKindTicket)
	if err != nil {
		return
	}
	if len(fields) > 0 && !fieldSet["is_favorite"] {
		t.IsFavorite = wasFavorite
	}
	if t.IsFavorite && !wasFavorite {
		if err := addToFavorites(s, t.ID, a, FavoriteKindTicket); err != nil {
			return err
		}
	}

	if !t.IsFavorite && wasFavorite {
		if err := removeFromFavorite(s, t.ID, a, FavoriteKindTicket); err != nil {
			return err
		}
	}

	// Update the labels
	//
	// Maybe FIXME:
	// I've disabled this for now, because it requires significant changes in the way we do updates (using the
	// Update() function. We need a user object in updateTicketLabels to check if the user has the permission to see
	// the label it is currently adding. To do this, we'll need to update the webhandler to let it pass the current
	// user object (like it's already the case with the create method). However when we change it, that'll break
	// a lot of existing code which we'll then need to refactor.
	// This is why.
	//
	// if err := ot.updateTicketLabels(t.Labels); err != nil {
	// 	return err
	// }
	// set the labels to ot.Labels because our updateTicketLabels function puts the full label objects in it pretty nicely
	// We also set this here to prevent it being overwritten later on.
	// t.Labels = ot.Labels

	// For whatever reason, xorm dont detect if done is updated, so we need to update this every time by hand
	// Which is why we merge the actual ticket struct with the one we got from the db
	// The user struct overrides values in the actual one.
	// Must happen before the merge, ot is what gets saved.
	t.HexColor = utils.NormalizeHex(t.HexColor)

	if err := mergo.Merge(&ot, t, mergo.WithOverride); err != nil {
		return err
	}

	//////
	// Mergo does ignore nil values. Because of that, we need to check all parameters and set the updated to
	// nil/their nil value in the struct which is inserted.
	////
	// Done
	if !t.Done {
		ot.Done = false
	}
	// Priority
	if t.Priority == 0 {
		ot.Priority = 0
	}
	// Description
	if t.Description == "" {
		ot.Description = ""
	}
	// Due date
	if t.DueDate.IsZero() {
		ot.DueDate = time.Time{}
	}
	// Repeat after
	if t.RepeatAfter == 0 {
		ot.RepeatAfter = 0
	}
	// Start date
	if t.StartDate.IsZero() {
		ot.StartDate = time.Time{}
	}
	// End date
	if t.EndDate.IsZero() {
		ot.EndDate = time.Time{}
	}
	// Color
	if t.HexColor == "" {
		ot.HexColor = ""
	}
	// Percent Done
	if t.PercentDone == 0 {
		ot.PercentDone = 0
	}
	// Repeat from current date
	if t.RepeatMode == TicketRepeatModeDefault {
		ot.RepeatMode = TicketRepeatModeDefault
	}
	// Is Favorite
	if !t.IsFavorite {
		ot.IsFavorite = false
	}
	// Attachment cover image
	if t.CoverImageAttachmentID == 0 {
		ot.CoverImageAttachmentID = 0
	}

	_, err = s.ID(t.ID).
		Cols(colsToUpdate...).
		Update(&ot)
	*t = ot
	if err != nil {
		return err
	}

	// Get the ticket updated timestamp in a new struct - if we'd just try to put it into t which we already have, it
	// would still contain the old updated date.
	nt := &Ticket{}
	_, err = s.ID(t.ID).Get(nt)
	if err != nil {
		return err
	}
	t.Updated = nt.Updated

	events.DispatchOnCommit(s, &TicketUpdatedEvent{
		Ticket: t,
		Doer:   doerFromAuth(s, a),
	})

	return updateProjectLastUpdated(s, &Project{ID: t.ProjectID})
}

// updateTickets updates multiple tickets with the same payload.
// If fields is nil, it updates the default set of columns.
func updateTickets(s *xorm.Session, a web.Auth, t *Ticket, ids []int64, fields []string) (tickets []*Ticket, err error) {
	seen := make(map[int64]struct{}, len(ids))
	uniqueIDs := make([]int64, 0, len(ids))
	for _, id := range ids {
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		uniqueIDs = append(uniqueIDs, id)
	}
	ids = uniqueIDs

	existing, views, err := lockViewsAndTicketsForWrite(s, a, ids, t.ProjectID)
	if err != nil {
		return nil, err
	}

	for _, id := range ids {
		nt := clone.Clone(t)
		nt.ID = id
		if err := nt.updateSingleTicketInViews(s, a, fields, existing[id], views); err != nil {
			return []*Ticket{}, err
		}
		tickets = append(tickets, nt)
	}
	return tickets, nil
}

func (t *Ticket) moveTicketToDoneBuckets(s *xorm.Session, a web.Auth, views []*ProjectView) error {
	for _, view := range views {
		currentTicketBucket := &TicketBucket{}
		_, err := s.Where("ticket_id = ? AND project_view_id = ?", t.ID, view.ID).
			Get(currentTicketBucket)
		if err != nil {
			return err
		}

		var bucketID = currentTicketBucket.BucketID

		// Ticket done, but no done bucket? Do nothing
		if t.Done && view.DoneBucketID == 0 {
			continue
		}

		// Ticket not done, currently not in done bucket? Do nothing
		if !t.Done && bucketID != view.DoneBucketID {
			continue
		}

		// Ticket done? Done bucket
		if t.Done && view.DoneBucketID != 0 {
			bucketID = view.DoneBucketID
		}

		// Ticket not done, currently in done bucket? Move to default
		if !t.Done && bucketID == view.DoneBucketID {
			bucketID, err = getDefaultBucketID(s, view)
			if err != nil {
				return err
			}
		}

		tb := &TicketBucket{
			BucketID:      bucketID,
			TicketID:      t.ID,
			ProjectViewID: view.ID,
			ProjectID:     t.ProjectID,
		}
		err = updateTicketBucket(s, a, tb)
		if err != nil {
			return err
		}

		tp := TicketPosition{
			TicketID:      t.ID,
			ProjectViewID: view.ID,
			Position:      calculateDefaultPosition(t.Index, t.Position),
		}
		err = updateTicketPosition(s, a, &tp)
		if err != nil {
			return err
		}
	}
	return nil
}

// moveTicketToDefaultBuckets moves the ticket to the default bucket of
// every provided view. It's the counterpart to moveTicketToDoneBuckets
// and is used when a repeating ticket is marked done: repeating tickets
// don't stay in the done bucket, so they should be routed back to
// the default ("To-Do") bucket so the next iteration is visible there.
// When no explicit default bucket is configured, the ticket stays in its
// current bucket — no update needed.
func (t *Ticket) moveTicketToDefaultBuckets(s *xorm.Session, a web.Auth, views []*ProjectView) error {
	for _, view := range views {
		if view.DefaultBucketID != 0 {
			tb := &TicketBucket{
				BucketID:      view.DefaultBucketID,
				TicketID:      t.ID,
				ProjectViewID: view.ID,
				ProjectID:     t.ProjectID,
			}
			if err := updateTicketBucket(s, a, tb); err != nil {
				return err
			}
		}

		tp := TicketPosition{
			TicketID:      t.ID,
			ProjectViewID: view.ID,
			Position:      calculateDefaultPosition(t.Index, t.Position),
		}
		if err := updateTicketPosition(s, a, &tp); err != nil {
			return err
		}
	}
	return nil
}

func addOneMonthToDate(d time.Time) time.Time {
	// Clamp, otherwise time.Date rolls Feb 31 into March.
	day := d.Day()
	if lastDay := time.Date(d.Year(), d.Month()+2, 0, 0, 0, 0, 0, time.UTC).Day(); day > lastDay {
		day = lastDay
	}
	return time.Date(d.Year(), d.Month()+1, day, d.Hour(), d.Minute(), d.Second(), d.Nanosecond(), config.GetTimeZone())
}

// addRepeatIntervalToTime advances t by whole multiples of duration until
// it is strictly after now. The previous O(n) loop made a one-second
// interval with an ancient due_date trivial DoS (GHSA-r4fg-73rc-hhh7);
// this computes the answer in constant time.
func addRepeatIntervalToTime(now, t time.Time, duration time.Duration) time.Time {
	if duration <= 0 {
		return t
	}

	// Preserve the original contract: always advance t by at least one
	// interval, even when t is already at or after now.
	if !t.Before(now) {
		return t.Add(duration)
	}

	// time.Time.Sub saturates at math.MaxInt64 nanoseconds (~292 years).
	// Fall back to "one interval past now" for pathologically old t.
	diff := now.Sub(t)
	if diff == math.MaxInt64 {
		return now.Add(duration)
	}

	intervals := int64(diff/duration) + 1

	// Guard against int64 overflow when multiplying intervals by duration.
	if intervals > math.MaxInt64/int64(duration) {
		return now.Add(duration)
	}

	return t.Add(time.Duration(intervals) * duration)
}

func setTicketDatesDefault(oldTicket, newTicket *Ticket) {
	if oldTicket.RepeatAfter == 0 {
		return
	}

	// Current time in an extra variable to base all calculations on the same time
	now := time.Now()

	repeatDuration := time.Duration(oldTicket.RepeatAfter) * time.Second

	// assuming we'll merge the new ticket over the old ticket
	if !oldTicket.DueDate.IsZero() {
		newTicket.DueDate = addRepeatIntervalToTime(now, oldTicket.DueDate, repeatDuration)
	}

	newTicket.Reminders = oldTicket.Reminders
	// When repeating from the current date, all reminders should keep their difference to each other.
	// To make this easier, we sort them first because we can then rely on the fact the first is the smallest
	if len(oldTicket.Reminders) > 0 {
		for in, r := range oldTicket.Reminders {
			newTicket.Reminders[in].Reminder = addRepeatIntervalToTime(now, r.Reminder, repeatDuration)
		}
	}

	// If a ticket has a start and end date, the end date should keep the difference to the start date when setting them as new
	if !oldTicket.StartDate.IsZero() {
		newTicket.StartDate = addRepeatIntervalToTime(now, oldTicket.StartDate, repeatDuration)
	}

	if !oldTicket.EndDate.IsZero() {
		newTicket.EndDate = addRepeatIntervalToTime(now, oldTicket.EndDate, repeatDuration)
	}

	newTicket.Done = false
}

func setTicketDatesMonthRepeat(oldTicket, newTicket *Ticket) {
	if !oldTicket.DueDate.IsZero() {
		newTicket.DueDate = addOneMonthToDate(oldTicket.DueDate)
	}

	newTicket.Reminders = oldTicket.Reminders
	if len(oldTicket.Reminders) > 0 {
		for in, r := range oldTicket.Reminders {
			newTicket.Reminders[in].Reminder = addOneMonthToDate(r.Reminder)
		}
	}

	if !oldTicket.StartDate.IsZero() && !oldTicket.EndDate.IsZero() {
		diff := oldTicket.EndDate.Sub(oldTicket.StartDate)
		newTicket.StartDate = addOneMonthToDate(oldTicket.StartDate)
		newTicket.EndDate = newTicket.StartDate.Add(diff)
	} else {
		if !oldTicket.StartDate.IsZero() {
			newTicket.StartDate = addOneMonthToDate(oldTicket.StartDate)
		}

		if !oldTicket.EndDate.IsZero() {
			newTicket.EndDate = addOneMonthToDate(oldTicket.EndDate)
		}
	}

	newTicket.Done = false
}

func setTicketDatesFromCurrentDateRepeat(oldTicket, newTicket *Ticket) {
	if oldTicket.RepeatAfter == 0 {
		return
	}

	// Current time in an extra variable to base all calculations on the same time
	now := time.Now()

	repeatDuration := time.Duration(oldTicket.RepeatAfter) * time.Second

	// assuming we'll merge the new ticket over the old ticket
	if !oldTicket.DueDate.IsZero() {
		newTicket.DueDate = now.Add(repeatDuration)
	}

	newTicket.Reminders = oldTicket.Reminders
	// The earliest reminder moves to now + interval, all others keep their distance to it.
	if len(oldTicket.Reminders) > 0 {
		first := oldTicket.Reminders[0].Reminder
		for _, r := range oldTicket.Reminders[1:] {
			if r.Reminder.Before(first) {
				first = r.Reminder
			}
		}
		newFirst := now.Add(repeatDuration)
		for in, r := range oldTicket.Reminders {
			newTicket.Reminders[in].Reminder = shiftTime(r.Reminder, first, newFirst)
		}
	}

	// We want to preserve intervals among the due, start and end dates.
	// The due date is used as a reference point for all new dates, so the
	// behaviour depends on whether the due date is set at all.
	if oldTicket.DueDate.IsZero() {
		// If a ticket has no due date, but does have a start and end date, the
		// end date should keep the difference to the start date when setting
		// them as new
		if !oldTicket.StartDate.IsZero() && !oldTicket.EndDate.IsZero() {
			newTicket.StartDate = now.Add(repeatDuration)
			newTicket.EndDate = shiftTime(oldTicket.EndDate, oldTicket.StartDate, newTicket.StartDate)
		} else {
			if !oldTicket.StartDate.IsZero() {
				newTicket.StartDate = now.Add(repeatDuration)
			}

			if !oldTicket.EndDate.IsZero() {
				newTicket.EndDate = now.Add(repeatDuration)
			}
		}
	} else {
		// If the old ticket has a start and due date, we set the new start date
		// to preserve the interval between them.
		if !oldTicket.StartDate.IsZero() {
			newTicket.StartDate = shiftTime(oldTicket.StartDate, oldTicket.DueDate, newTicket.DueDate)
		}

		// If the old ticket has an end and due date, we set the new end date
		// to preserve the interval between them.
		if !oldTicket.EndDate.IsZero() {
			newTicket.EndDate = shiftTime(oldTicket.EndDate, oldTicket.DueDate, newTicket.DueDate)
		}
	}

	newTicket.Done = false
}

// shiftTime moves t by the same offset that takes from to to.
// time.Time.Sub saturates at ~292 years, so for larger spans the offset is
// applied as whole years plus a small remainder instead of one Duration.
func shiftTime(t, from, to time.Time) time.Time {
	diff := to.Sub(from)
	if diff != math.MaxInt64 && diff != math.MinInt64 {
		return t.Add(diff)
	}
	years := to.Year() - from.Year()
	rest := to.Sub(from.AddDate(years, 0, 0))
	return t.AddDate(years, 0, 0).Add(rest)
}

var (
	checklistTiptapCheckedRegex = regexp.MustCompile(`(data-checked=")true(")`)
	checklistInputCheckedRegex  = regexp.MustCompile(`(<input[^>]*type=["']checkbox["'][^>]*?)\s+checked(?:=["'][^"']*["'])?`)
)

// resetDescriptionChecklist unchecks every checklist item in a TipTap HTML description
// (descriptions are always stored as HTML, never markdown) without touching other content,
// so a recurring ticket's next occurrence does not inherit checked items.
func resetDescriptionChecklist(description string) string {
	description = checklistTiptapCheckedRegex.ReplaceAllString(description, "${1}false${2}")
	description = checklistInputCheckedRegex.ReplaceAllString(description, "$1")
	return description
}

// This helper function updates the reminders, doneAt, start, end and due dates of the *old* ticket
// and saves the new values in the newTicket object.
// We make a few assumptions here:
//  1. Everything in oldTicket is the truth - we figure out if we update anything at all if oldTicket.RepeatAfter has a value > 0
//  2. Because of 1., this functions should not be used to update values other than Done in the same go
func updateDone(oldTicket *Ticket, newTicket *Ticket) (updateDoneAt bool) {
	// Track if the done status changed before repeat helpers modify it
	doneStatusChanged := oldTicket.Done != newTicket.Done

	if !oldTicket.Done && newTicket.Done {
		switch oldTicket.RepeatMode {
		case TicketRepeatModeMonth:
			setTicketDatesMonthRepeat(oldTicket, newTicket)
		case TicketRepeatModeFromCurrentDate:
			setTicketDatesFromCurrentDateRepeat(oldTicket, newTicket)
		case TicketRepeatModeDefault:
			setTicketDatesDefault(oldTicket, newTicket)
		}

		// A recurring ticket reopens for its next occurrence, so its checklist starts fresh.
		if oldTicket.isRepeating() && !newTicket.Done {
			newTicket.Description = resetDescriptionChecklist(newTicket.Description)
		}

		newTicket.DoneAt = time.Now()
	}

	// When unmarking a ticket as done, reset the timestamp
	if oldTicket.Done && !newTicket.Done {
		newTicket.DoneAt = time.Time{}
	}

	return doneStatusChanged
}

// Set the absolute trigger dates for Reminders with relative period
func updateRelativeReminderDates(ticket *Ticket) (err error) {
	for _, reminder := range ticket.Reminders {
		relativeDuration := time.Duration(reminder.RelativePeriod) * time.Second
		if reminder.RelativeTo != "" {
			reminder.Reminder = time.Time{}
		}
		switch reminder.RelativeTo {
		case ReminderRelationDueDate:
			if !ticket.DueDate.IsZero() {
				reminder.Reminder = ticket.DueDate.Add(relativeDuration)
			}
		case ReminderRelationStartDate:
			if !ticket.StartDate.IsZero() {
				reminder.Reminder = ticket.StartDate.Add(relativeDuration)
			}
		case ReminderRelationEndDate:
			if !ticket.EndDate.IsZero() {
				reminder.Reminder = ticket.EndDate.Add(relativeDuration)
			}
		default:
			if reminder.RelativePeriod != 0 {
				err = ErrReminderRelativeToMissing{
					TicketID: ticket.ID,
				}
				return err
			}
		}
	}
	return nil
}

// Removes all old reminders and adds the new ones. This is a lot easier and less buggy than
// trying to figure out which reminders changed and then only re-add those needed. And since it does
// not make a performance difference we'll just do that.
// The parameter is a slice which holds the new reminders.
func (t *Ticket) updateReminders(s *xorm.Session, ticket *Ticket) (err error) {

	_, err = s.
		Where("ticket_id = ?", t.ID).
		Delete(&TicketReminder{})
	if err != nil {
		return
	}

	err = updateRelativeReminderDates(ticket)
	if err != nil {
		return
	}

	// Resolve duplicates and sort them
	reminderMap := make(map[int64]*TicketReminder, len(ticket.Reminders))
	for _, reminder := range ticket.Reminders {
		reminderMap[reminder.Reminder.UTC().Unix()] = reminder
	}

	t.Reminders = make([]*TicketReminder, 0, len(reminderMap))

	// Loop through all reminders and add them
	for _, r := range reminderMap {
		ticketReminder := &TicketReminder{
			TicketID:       t.ID,
			Reminder:       r.Reminder,
			RelativePeriod: r.RelativePeriod,
			RelativeTo:     r.RelativeTo}
		_, err = s.Insert(ticketReminder)
		if err != nil {
			return err
		}
		t.Reminders = append(t.Reminders, ticketReminder)
	}

	// sort reminders
	sort.Slice(t.Reminders, func(i, j int) bool {
		return t.Reminders[i].Reminder.Before(t.Reminders[j].Reminder)
	})

	if len(t.Reminders) == 0 {
		t.Reminders = nil
	}

	err = updateProjectLastUpdated(s, &Project{ID: t.ProjectID})
	return
}

func updateTicketLastUpdated(s *xorm.Session, ticket *Ticket) error {
	_, err := s.ID(ticket.ID).Cols("updated").Update(ticket)
	return err
}

// Delete implements the delete method for a ticket
// @Summary Delete a ticket
// @Description Deletes a ticket from a project. This does not mean "mark it done".
// @tags ticket
// @Produce json
// @Security JWTKeyAuth
// @Param id path int true "Ticket ID"
// @Success 200 {object} models.Message "The created ticket object."
// @Failure 400 {object} web.HTTPError "Invalid ticket ID provided."
// @Failure 403 {object} web.HTTPError "The user does not have access to the project"
// @Failure 500 {object} models.Message "Internal error"
// @Router /tickets/{id} [delete]
func (t *Ticket) Delete(s *xorm.Session, a web.Auth) (err error) {
	if _, _, err = lockViewsAndTicketsForWrite(s, a, []int64{t.ID}); err != nil {
		return err
	}

	// duplicate the ticket for the event
	fullTicket := &Ticket{ID: t.ID}
	err = fullTicket.ReadOne(s, a)
	if err != nil {
		return err
	}
	// The event reaches every subscriber and webhook, not only the doer.
	fullTicket.RelatedTickets = make(RelatedTicketMap)
	fullTicket.IsFavorite = false
	fullTicket.Subscription = nil

	// Bucket and position rows are removed right away because bucket counts
	// don't join the tickets table and would leak soft-deleted tickets; Restore
	// places the ticket again. All other related data is kept until the cleanup
	// cron permanently deletes the ticket.
	_, err = s.Where("ticket_id = ?", t.ID).Delete(&TicketPosition{})
	if err != nil {
		return
	}

	_, err = s.Where("ticket_id = ?", t.ID).Delete(&TicketBucket{})
	if err != nil {
		return
	}

	doer := doerFromAuth(s, a)

	if err = stopRunningTimersOnTrashedTicket(s, t.ID, doer); err != nil {
		return err
	}

	_, err = s.ID(t.ID).Cols("deleted_by_id").NoAutoTime().Update(&Ticket{DeletedByID: doer.ID})
	if err != nil {
		return err
	}

	// The deleted tag on Ticket.DeletedAt turns this into an update setting
	// deleted_at. Must be a pointer: xorm tracks the after-delete closure that
	// stamps DeletedAt in a map keyed by the bean, and a Ticket value is unhashable.
	_, err = s.ID(t.ID).Delete(&Ticket{})
	if err != nil {
		return err
	}

	events.DispatchOnCommit(s, &TicketDeletedEvent{
		Ticket: fullTicket,
		Doer:   doer,
	})

	// fullTicket, not t: the receiver only has the id from the route param
	err = updateProjectLastUpdated(s, &Project{ID: fullTicket.ProjectID})
	return
}

// hardDeleteTicket permanently removes a ticket and all its related entities.
// It does not dispatch a TicketDeletedEvent — that already happened when the
// ticket was soft-deleted by the user.
func hardDeleteTicket(s *xorm.Session, t *Ticket) (err error) {

	// Delete assignees
	if _, err = s.Where("ticket_id = ?", t.ID).Delete(&TicketAssginee{}); err != nil {
		return err
	}

	// Favorites of all users, not just the doer's
	_, err = s.Where("entity_id = ? AND kind = ?", t.ID, FavoriteKindTicket).Delete(&Favorite{})
	if err != nil {
		return
	}

	// Delete label associations
	_, err = s.Where("ticket_id = ?", t.ID).Delete(&LabelTicket{})
	if err != nil {
		return
	}

	// Not attachment.Delete: it resolves the (now soft-deleted) ticket and
	// dispatches per-attachment events.
	attachments, err := getTicketAttachmentsByTicketIDs(s, []int64{t.ID})
	if err != nil {
		return err
	}
	for _, attachment := range attachments {
		if attachment.File == nil {
			continue
		}
		err = attachment.File.DeleteOnCommit(s)
		if err != nil && !files.IsErrFileDoesNotExist(err) {
			return err
		}
	}

	_, err = s.Where("ticket_id = ?", t.ID).Delete(&TicketAttachment{})
	if err != nil {
		return err
	}

	commentIDs := []int64{}
	err = s.Table("ticket_comments").Where("ticket_id = ?", t.ID).Cols("id").Find(&commentIDs)
	if err != nil {
		return err
	}
	if len(commentIDs) > 0 {
		_, err = s.In("entity_id", commentIDs).And("entity_kind = ?", ReactionKindComment).Delete(&Reaction{})
		if err != nil {
			return err
		}
	}

	_, err = s.Where("entity_id = ? AND entity_kind = ?", t.ID, ReactionKindTicket).Delete(&Reaction{})
	if err != nil {
		return err
	}

	// Delete all comments
	_, err = s.Where("ticket_id = ?", t.ID).Delete(&TicketComment{})
	if err != nil {
		return
	}

	// Delete all ticket unread statuses
	_, err = s.Where("ticket_id = ?", t.ID).Delete(&TicketUnreadStatus{})
	if err != nil {
		return err
	}

	// Delete all relations
	_, err = s.Where("ticket_id = ? OR other_ticket_id = ?", t.ID, t.ID).Delete(&TicketRelation{})
	if err != nil {
		return
	}

	// Delete all reminders
	_, err = s.Where("ticket_id = ?", t.ID).Delete(&TicketReminder{})
	if err != nil {
		return
	}

	_, err = s.Where("entity_id = ? AND entity_type = ?", t.ID, SubscriptionEntityTicket).Delete(&Subscription{})
	if err != nil {
		return
	}

	// Already gone after a soft delete, but project deletion hard-deletes directly
	_, err = s.Where("ticket_id = ?", t.ID).Delete(&TicketPosition{})
	if err != nil {
		return
	}

	_, err = s.Where("ticket_id = ?", t.ID).Delete(&TicketBucket{})
	if err != nil {
		return
	}

	_, err = s.Where("ticket_id = ?", t.ID).Delete(&TicketIndexAlias{})
	if err != nil {
		return
	}

	// Tracked time outlives the ticket
	_, err = s.Table("time_entries").
		Where("ticket_id = ?", t.ID).
		Update(map[string]any{
			"ticket_id":  0,
			"project_id": t.ProjectID,
		})
	if err != nil {
		return
	}

	_, err = s.ID(t.ID).Unscoped().Delete(&Ticket{})
	return
}

// GetDeletedTicketsSince returns a project's soft-deleted tickets for the CalDAV
// sync-collection 404 entries. Inclusive, because sync tokens have second
// granularity. Tickets without a stored UID were never synced and are skipped.
func GetDeletedTicketsSince(s *xorm.Session, projectID int64, since time.Time) (tickets []*Ticket, err error) {
	err = s.Unscoped().
		Where(builder.And(
			builder.Eq{"project_id": projectID},
			builder.NotNull{"deleted_at"},
			builder.Gte{"deleted_at": since.UTC()},
			builder.Neq{"uid": ""},
		)).
		Find(&tickets)
	return
}

// ReadOne gets one ticket by its ID
// @Summary Get one ticket
// @Description Returns one ticket by its ID
// @tags ticket
// @Accept json
// @Produce json
// @Param id path int true "The ticket ID"
// @Param expand query string false "If set to `subtickets`, Vikunja will fetch only tickets which do not have subtickets and then in a second step, will fetch all of these subtickets. This may result in more tickets than the pagination limit being returned, but all subtickets will be present in the response. If set to `buckets`, the buckets of each ticket will be present in the response. If set to `reactions`, the reactions of each ticket will be present in the response. If set to `comments`, the first 50 comments of each ticket will be present in the response. You can set this multiple times with different values."
// @Security JWTKeyAuth
// @Success 200 {object} models.Ticket "The ticket"
// @Failure 404 {object} models.Message "Ticket not found"
// @Failure 500 {object} models.Message "Internal error"
// @Router /tickets/{id} [get]
func (t *Ticket) ReadOne(s *xorm.Session, a web.Auth) (err error) {

	expand := t.Expand
	if err = t.resolveIDFromProjectAndIndex(s); err != nil {
		return
	}
	*t, err = GetTicketByIDSimple(s, t.ID)
	if err != nil {
		return
	}
	ticketMap := make(map[int64]*Ticket, 1)
	ticketMap[t.ID] = t

	for _, expandValue := range expand {
		err = expandValue.Validate()
		if err != nil {
			return
		}
	}

	err = addMoreInfoToTickets(s, ticketMap, a, nil, expand)
	if err != nil {
		return
	}

	if len(ticketMap) == 0 {
		return ErrTicketDoesNotExist{t.ID}
	}

	*t = *ticketMap[t.ID]

	subs, err := GetSubscriptionForUser(s, SubscriptionEntityTicket, t.ID, a)
	if err != nil && IsErrProjectDoesNotExist(err) {
		return nil
	}
	if subs != nil {
		t.Subscription = &subs.Subscription
	}

	return
}

func triggerTicketUpdatedEventForTicketID(s *xorm.Session, auth web.Auth, ticketID int64) error {
	t, err := GetTicketByIDSimple(s, ticketID)
	if err != nil {
		return err
	}

	events.DispatchOnCommit(s, &TicketUpdatedEvent{
		Ticket: &t,
		Doer:   doerFromAuth(s, auth),
	})
	return nil
}
