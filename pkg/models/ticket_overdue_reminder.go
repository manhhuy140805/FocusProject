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
	"slices"
	"time"

	"code.vikunja.io/api/pkg/config"
	"code.vikunja.io/api/pkg/cron"
	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/events"
	"code.vikunja.io/api/pkg/log"
	"code.vikunja.io/api/pkg/notifications"
	"code.vikunja.io/api/pkg/user"
	"code.vikunja.io/api/pkg/utils"

	"xorm.io/builder"
	"xorm.io/xorm"
)

func getUndoneOverdueTickets(s *xorm.Session, now time.Time, cond builder.Cond) (usersWithTickets map[int64]*userWithTickets, err error) {
	now = utils.GetTimeWithoutSeconds(now)
	nextMinute := now.Add(1 * time.Minute)

	var tickets []*Ticket
	err = s.
		Where(builder.And(
			builder.NotNull{"due_date"},
			builder.Lt{"due_date": nextMinute.Add(time.Hour * 14).Format(dbTimeFormat)},
			builder.Eq{"projects.is_archived": false},
			builder.IsNull{"projects.deleted_at"},
			builder.Eq{"done": false},
		)).
		Join("LEFT", "projects", "projects.id = tickets.project_id").
		Find(&tickets)
	if err != nil {
		return
	}

	if len(tickets) == 0 {
		return
	}

	var ticketIDs []int64
	for _, ticket := range tickets {
		ticketIDs = append(ticketIDs, ticket.ID)
	}

	users, err := getTicketUsersForTickets(s, ticketIDs, cond)
	if err != nil {
		return
	}

	if len(users) == 0 {
		return
	}

	uts := make(map[int64]*userWithTickets)
	tzs := make(map[string]*time.Location)
	for _, t := range users {
		if t.User.Timezone == "" {
			t.User.Timezone = config.GetTimeZone().String()
		}

		tz, exists := tzs[t.User.Timezone]
		if !exists {
			tz, err = time.LoadLocation(t.User.Timezone)
			if err != nil {
				return
			}
			tzs[t.User.Timezone] = tz
		}

		// If it is time for that current user, add the ticket to their project of overdue tickets
		remindersTime := t.User.OverdueTicketsRemindersTime
		if remindersTime == "" {
			remindersTime = config.DefaultSettingsOverdueTicketRemindersTime.GetString()
		}
		if remindersTime == "" {
			remindersTime = "09:00"
		}
		tm, err := time.Parse("15:04", remindersTime)
		if err != nil {
			tm, err = time.Parse("3:04", remindersTime)
			if err != nil {
				log.Errorf("[Undone Overdue Tickets Reminder] Could not parse reminder time %q for user %d: %v", t.User.OverdueTicketsRemindersTime, t.User.ID, err)
				continue
			}
		}
		nowInTz := now.In(tz)
		overdueMailTime := time.Date(nowInTz.Year(), nowInTz.Month(), nowInTz.Day(), tm.Hour(), tm.Minute(), 0, 0, tz)
		isTimeForReminder := overdueMailTime.After(now) || overdueMailTime.Equal(now.In(tz))
		wasTimeForReminder := overdueMailTime.Before(nextMinute)
		ticketIsOverdueInUserTimezone := overdueMailTime.After(t.Ticket.DueDate.In(tz))
		if isTimeForReminder && wasTimeForReminder && ticketIsOverdueInUserTimezone {
			ut, exists := uts[t.User.ID]
			if !exists {
				ut = &userWithTickets{
					user:     t.User,
					assigned: make(map[int64]*Ticket),
					followed: make(map[int64]*Ticket),
				}
				uts[t.User.ID] = ut
			}
			if t.IsAssignee {
				ut.assigned[t.Ticket.ID] = t.Ticket
			} else {
				ut.followed[t.Ticket.ID] = t.Ticket
			}
		}
	}

	return uts, nil
}

type userWithTickets struct {
	user     *user.User
	assigned map[int64]*Ticket
	followed map[int64]*Ticket
}

func (ut *userWithTickets) allTickets() []*Ticket {
	return append(mapToSlice(ut.assigned), mapToSlice(ut.followed)...)
}

// hasNonWebhookListener catches listeners registered by plugins.
func hasNonWebhookListener(eventName string) bool {
	return slices.ContainsFunc(events.ListenersFor(eventName), func(l events.Listener) bool {
		_, isWebhook := l.(*WebhookListener)
		return !isWebhook
	})
}

// overdueEventsWithListeners lets the cron skip dispatching events nobody handles,
// since each dispatched event costs the webhook listener a db session.
func overdueEventsWithListeners(s *xorm.Session) (single, batch bool, err error) {
	singleName := (&TicketOverdueEvent{}).Name()
	batchName := (&TicketsOverdueEvent{}).Name()

	single = hasNonWebhookListener(singleName)
	batch = hasNonWebhookListener(batchName)
	if single && batch {
		return
	}

	webhooks := []*Webhook{}
	err = s.Cols("events").Find(&webhooks)
	if err != nil {
		return
	}

	for _, w := range webhooks {
		single = single || slices.Contains(w.Events, singleName)
		batch = batch || slices.Contains(w.Events, batchName)
	}
	return
}

// RegisterOverdueReminderCron registers a function which checks once a day for tickets that are overdue and not done.
func RegisterOverdueReminderCron() {
	webhookEnabled := config.WebhooksEnabled.GetBool()
	emailEnabled := config.ServiceEnableEmailReminders.GetBool() && config.MailerEnabled.GetBool()

	if !emailEnabled && !webhookEnabled {
		return
	}

	if !emailEnabled {
		log.Info("Mailer is disabled, not sending overdue reminders per mail")
	}

	err := cron.Schedule("* * * * *", func() {
		s := db.NewSession()
		defer s.Close()

		now := time.Now()

		var dispatchSingle, dispatchBatch bool
		if webhookEnabled {
			var err error
			dispatchSingle, dispatchBatch, err = overdueEventsWithListeners(s)
			if err != nil {
				log.Errorf("[Undone Overdue Tickets Reminder] Could not check for overdue event listeners: %s", err)
				return
			}
		}

		if !emailEnabled && !dispatchSingle && !dispatchBatch {
			return
		}

		var cond builder.Cond
		if !dispatchSingle && !dispatchBatch {
			cond = builder.Eq{"users.overdue_tickets_reminders_enabled": true}
		}

		uts, err := getUndoneOverdueTickets(s, now, cond)
		if err != nil {
			log.Errorf("[Undone Overdue Tickets Reminder] Could not get undone overdue tickets in the next minute: %s", err)
			return
		}

		if len(uts) == 0 {
			return
		}

		log.Debugf("[Undone Overdue Tickets Reminder] Sending reminders to %d users", len(uts))

		if err := sendOverdueReminders(s, uts, emailEnabled, dispatchSingle, dispatchBatch); err != nil {
			log.Errorf("[Undone Overdue Tickets Reminder] %s", err)
			return
		}

		if err := s.Commit(); err != nil {
			log.Errorf("[Undone Overdue Tickets Reminder] Could not commit: %s", err)
		}
	})
	if err != nil {
		log.Fatalf("Could not register undone overdue tickets reminder cron: %s", err)
	}
}

func sendOverdueReminders(s *xorm.Session, uts map[int64]*userWithTickets, emailEnabled, dispatchSingle, dispatchBatch bool) error {
	ticketIDs := []int64{}
	for _, ut := range uts {
		for _, t := range ut.allTickets() {
			ticketIDs = append(ticketIDs, t.ID)
		}
	}

	allProjects, err := GetProjectsMapSimpleByTicketIDs(s, ticketIDs)
	if err != nil {
		return fmt.Errorf("could not get projects for tickets: %w", err)
	}

	for _, ut := range uts {
		tickets := ut.allTickets()

		projects := make(map[int64]*Project, len(tickets))
		for _, t := range tickets {
			if p, has := allProjects[t.ProjectID]; has {
				projects[t.ProjectID] = p
			}
		}

		if emailEnabled && ut.user.OverdueTicketsRemindersEnabled {
			var n notifications.Notification = &UndoneTicketsOverdueNotification{
				User:     ut.user,
				Assigned: ut.assigned,
				Followed: ut.followed,
				Projects: projects,
			}

			if len(tickets) == 1 {
				n = &UndoneTicketOverdueNotification{
					User:    ut.user,
					Ticket:  tickets[0],
					Project: projects[tickets[0].ProjectID],
				}
			}

			err = notifications.Notify(ut.user, n, s)
			if err != nil {
				return fmt.Errorf("could not notify user %d: %w", ut.user.ID, err)
			}
		}

		if dispatchSingle {
			for _, t := range tickets {
				err = events.Dispatch(&TicketOverdueEvent{
					Ticket:  t,
					User:    ut.user,
					Project: projects[t.ProjectID],
				})
				if err != nil {
					log.Errorf("[Undone Overdue Tickets Reminder] Could not dispatch overdue event for ticket %d: %s", t.ID, err)
				}
			}
		}

		if dispatchBatch {
			err = events.Dispatch(&TicketsOverdueEvent{
				Tickets:  tickets,
				User:     ut.user,
				Projects: projects,
			})
			if err != nil {
				log.Errorf("[Undone Overdue Tickets Reminder] Could not dispatch batch overdue event for user %d: %s", ut.user.ID, err)
			}
		}

		log.Debugf("[Undone Overdue Tickets Reminder] Sent reminder for %d tickets to user %d", len(tickets), ut.user.ID)
	}
	return nil
}

func mapToSlice(m map[int64]*Ticket) []*Ticket {
	tickets := make([]*Ticket, 0, len(m))
	for _, t := range m {
		tickets = append(tickets, t)
	}
	return tickets
}
