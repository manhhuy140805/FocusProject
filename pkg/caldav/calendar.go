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

package caldav

import (
	"fmt"
	"time"

	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/models"
	"code.vikunja.io/api/pkg/user"
	"code.vikunja.io/api/pkg/web"

	"xorm.io/xorm"
)

// Calendar is a project, a saved filter or the favorites pseudo project.
type Calendar interface {
	Project() *models.Project
	CanRead(s *xorm.Session, a web.Auth) (bool, error)
	CanCreate(s *xorm.Session, a web.Auth) (bool, error)
	// CanWrite tells whether object writes can succeed at all; the ticket's own project decides the rest.
	CanWrite(s *xorm.Session, a web.Auth) (bool, error)
	// CanUpdate covers the calendar's own properties, i.e. its colour.
	CanUpdate(s *xorm.Session, a web.Auth) (bool, error)
	// TicketsByUIDs is the only membership check (GHSA-48ch-p4gq-x46x).
	TicketsByUIDs(s *xorm.Session, a web.Auth, uids []string) ([]*models.Ticket, error)
	Tickets(s *xorm.Session, a web.Auth) ([]*models.Ticket, error)
	// TicketsUpdated loads no tickets; zero without any.
	TicketsUpdated(s *xorm.Session, a web.Auth) (time.Time, error)
	// Owner is nil when the owning user no longer exists.
	Owner(s *xorm.Session, a web.Auth) (*user.User, error)
	// DeletedSince answers ErrInvalidSyncToken when the calendar does not track deletions.
	DeletedSince(s *xorm.Session, since time.Time) ([]*models.Ticket, error)
}

// LoadCalendar does not check permissions; callers must ask CanRead.
// Missing answers ErrNotFound like unreadable, so responses cannot tell them apart.
func LoadCalendar(id int64) (Calendar, error) {
	s := db.NewReadSession()
	defer s.Close()

	if id == models.FavoritesPseudoProjectID {
		favorites := models.FavoritesPseudoProject
		return calendarOf(&favorites), nil
	}

	if filterID := models.GetSavedFilterIDFromProjectID(id); filterID > 0 {
		filter, err := models.GetSavedFilterSimpleByID(s, filterID)
		if models.IsErrSavedFilterDoesNotExist(err) {
			return nil, ErrNotFound
		}
		if err != nil {
			return nil, err
		}
		return calendarOf(filter.ToProject()), nil
	}

	project, err := models.GetProjectSimpleByID(s, id)
	if models.IsErrProjectDoesNotExist(err) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return calendarOf(project), nil
}

func calendarOf(p *models.Project) Calendar {
	if p.ID == models.FavoritesPseudoProjectID {
		return &favoritesCalendar{project: p}
	}
	if filterID := models.GetSavedFilterIDFromProjectID(p.ID); filterID > 0 {
		return &savedFilterCalendar{
			filterID: filterID,
			project:  p,
		}
	}
	return &projectCalendar{project: p}
}

// The models report archival as an error next to false; to CalDAV it is a plain refusal.
func refuseArchived(can bool, err error) (bool, error) {
	if models.IsErrProjectIsArchived(err) {
		return false, nil
	}
	return can, err
}

// projectsTicketsUpdated is TicketsUpdated of every project calendar among cals, from one query.
func projectsTicketsUpdated(s *xorm.Session, cals []Calendar) (map[Calendar]time.Time, error) {
	var ids []int64
	for _, cal := range cals {
		if _, isProject := cal.(*projectCalendar); isProject {
			ids = append(ids, cal.Project().ID)
		}
	}
	latest, err := models.TicketsLastUpdatedByProject(s, ids)
	if err != nil {
		return nil, err
	}
	updated := make(map[Calendar]time.Time, len(ids))
	for _, cal := range cals {
		if _, isProject := cal.(*projectCalendar); isProject {
			updated[cal] = latest[cal.Project().ID]
		}
	}
	return updated, nil
}

type projectCalendar struct {
	project *models.Project
}

func (c *projectCalendar) Project() *models.Project { return c.project }

func (c *projectCalendar) CanRead(s *xorm.Session, a web.Auth) (bool, error) {
	can, _, err := (&models.Project{ID: c.project.ID}).CanRead(s, a)
	return can, err
}

func (c *projectCalendar) CanCreate(s *xorm.Session, a web.Auth) (bool, error) {
	return refuseArchived((&models.Ticket{ProjectID: c.project.ID}).CanCreate(s, a))
}

func (c *projectCalendar) CanWrite(s *xorm.Session, a web.Auth) (bool, error) {
	return c.CanCreate(s, a)
}

func (c *projectCalendar) CanUpdate(s *xorm.Session, a web.Auth) (bool, error) {
	return refuseArchived(c.project.CanUpdate(s, a))
}

func (c *projectCalendar) TicketsByUIDs(s *xorm.Session, a web.Auth, uids []string) ([]*models.Ticket, error) {
	return (&models.TicketCollection{ProjectID: c.project.ID}).TicketsByUIDs(s, a, uids)
}

func (c *projectCalendar) Tickets(s *xorm.Session, a web.Auth) ([]*models.Ticket, error) {
	return collectionTickets(s, a, c.project.ID)
}

func (c *projectCalendar) TicketsUpdated(s *xorm.Session, a web.Auth) (time.Time, error) {
	return (&models.TicketCollection{ProjectID: c.project.ID}).TicketsLastUpdated(s, a)
}

func (c *projectCalendar) Owner(s *xorm.Session, _ web.Auth) (*user.User, error) {
	if c.project.Owner != nil {
		return c.project.Owner, nil
	}
	owner, err := user.GetUserByID(s, c.project.OwnerID)
	if user.IsErrUserDoesNotExist(err) {
		return nil, nil
	}
	return owner, err
}

func (c *projectCalendar) DeletedSince(s *xorm.Session, since time.Time) ([]*models.Ticket, error) {
	return models.GetDeletedTicketsSince(s, c.project.ID, since)
}

// Its tickets live in other projects, which decide every write to them.
type savedFilterCalendar struct {
	filterID int64
	project  *models.Project
}

func (c *savedFilterCalendar) Project() *models.Project { return c.project }

func (c *savedFilterCalendar) CanRead(s *xorm.Session, a web.Auth) (bool, error) {
	can, _, err := (&models.SavedFilter{ID: c.filterID}).CanRead(s, a)
	return can, err
}

func (c *savedFilterCalendar) CanCreate(*xorm.Session, web.Auth) (bool, error) {
	return false, nil
}

func (c *savedFilterCalendar) CanWrite(*xorm.Session, web.Auth) (bool, error) {
	return true, nil
}

// Its owner can update the filter, but it has no colour to store.
func (c *savedFilterCalendar) CanUpdate(*xorm.Session, web.Auth) (bool, error) {
	return false, nil
}

func (c *savedFilterCalendar) TicketsByUIDs(s *xorm.Session, a web.Auth, uids []string) ([]*models.Ticket, error) {
	return (&models.TicketCollection{ProjectID: c.project.ID}).TicketsByUIDs(s, a, uids)
}

func (c *savedFilterCalendar) Tickets(s *xorm.Session, a web.Auth) ([]*models.Ticket, error) {
	return collectionTickets(s, a, c.project.ID)
}

func (c *savedFilterCalendar) TicketsUpdated(s *xorm.Session, a web.Auth) (time.Time, error) {
	return (&models.TicketCollection{ProjectID: c.project.ID}).TicketsLastUpdated(s, a)
}

// Only its owner can read it.
func (c *savedFilterCalendar) Owner(_ *xorm.Session, a web.Auth) (*user.User, error) {
	return user.GetFromAuth(a)
}

// Deletions are recorded per project; a ticket leaving the filter leaves no trace.
func (c *savedFilterCalendar) DeletedSince(*xorm.Session, time.Time) ([]*models.Ticket, error) {
	return nil, fmt.Errorf("%w: saved filter %d does not track deletions", ErrInvalidSyncToken, c.filterID)
}

// Like a saved filter, its tickets live in other projects.
type favoritesCalendar struct {
	project *models.Project
}

func (c *favoritesCalendar) Project() *models.Project { return c.project }

func (c *favoritesCalendar) CanRead(s *xorm.Session, a web.Auth) (bool, error) {
	can, _, err := (&models.Project{ID: models.FavoritesPseudoProjectID}).CanRead(s, a)
	return can, err
}

func (c *favoritesCalendar) CanCreate(*xorm.Session, web.Auth) (bool, error) {
	return false, nil
}

func (c *favoritesCalendar) CanWrite(*xorm.Session, web.Auth) (bool, error) {
	return true, nil
}

func (c *favoritesCalendar) CanUpdate(*xorm.Session, web.Auth) (bool, error) {
	return false, nil
}

func (c *favoritesCalendar) TicketsByUIDs(s *xorm.Session, a web.Auth, uids []string) ([]*models.Ticket, error) {
	return (&models.TicketCollection{ProjectID: models.FavoritesPseudoProjectID}).TicketsByUIDs(s, a, uids)
}

func (c *favoritesCalendar) Tickets(s *xorm.Session, a web.Auth) ([]*models.Ticket, error) {
	return collectionTickets(s, a, models.FavoritesPseudoProjectID)
}

func (c *favoritesCalendar) TicketsUpdated(s *xorm.Session, a web.Auth) (time.Time, error) {
	return (&models.TicketCollection{ProjectID: models.FavoritesPseudoProjectID}).TicketsLastUpdated(s, a)
}

// Everyone has their own favorites.
func (c *favoritesCalendar) Owner(_ *xorm.Session, a web.Auth) (*user.User, error) {
	return user.GetFromAuth(a)
}

// Like a saved filter's, its deletions leave no trace.
func (c *favoritesCalendar) DeletedSince(*xorm.Session, time.Time) ([]*models.Ticket, error) {
	return nil, fmt.Errorf("%w: favorites do not track deletions", ErrInvalidSyncToken)
}

func collectionTickets(s *xorm.Session, a web.Auth, projectID int64) ([]*models.Ticket, error) {
	tc := &models.TicketCollection{ProjectID: projectID}
	tc.SetForceFlatTickets()
	result, _, _, err := tc.ReadAll(s, a, "", 0, -1)
	if err != nil {
		return nil, err
	}
	tickets, ok := result.([]*models.Ticket)
	if !ok {
		return nil, fmt.Errorf("unexpected ticket collection result type %T", result)
	}
	return tickets, nil
}
