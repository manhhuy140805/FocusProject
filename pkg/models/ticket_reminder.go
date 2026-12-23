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

// ReminderRelation represents the date attribute of the ticket which a period based reminder relates to
type ReminderRelation string

// All valid ReminderRelations
const (
	ReminderRelationDueDate   ReminderRelation = `due_date`
	ReminderRelationStartDate ReminderRelation = `start_date`
	ReminderRelationEndDate   ReminderRelation = `end_date`
)

// TicketReminder holds a reminder on a ticket.
// If RelativeTo and the assciated date field are defined, then the attribute Reminder will be computed.
// If RelativeTo is missing, than Reminder must be given.
type TicketReminder struct {
	ID       int64 `xorm:"bigint autoincr not null unique pk" json:"-"`
	TicketID int64 `xorm:"bigint not null INDEX" json:"-"`
	// The absolute time when the user wants to be reminded of the ticket.
	Reminder time.Time `xorm:"DATETIME not null INDEX 'reminder'" json:"reminder"`
	Created  time.Time `xorm:"created not null" json:"-"`
	// A period in seconds relative to another date argument. Negative values mean the reminder triggers before the date. Default: 0, tiggers when RelativeTo is due.
	RelativePeriod int64 `xorm:"bigint null" json:"relative_period"`
	// The name of the date field to which the relative period refers to.
	RelativeTo ReminderRelation `xorm:"varchar(50) null" json:"relative_to"`
}

// TableName returns a pretty table name
func (TicketReminder) TableName() string {
	return "ticket_reminders"
}

type ticketUser struct {
	Ticket     *Ticket    `xorm:"extends"`
	User       *user.User `xorm:"extends"`
	IsAssignee bool
}

const dbTimeFormat = `2006-01-02 15:04:05`

func getTicketUsersForTickets(s *xorm.Session, ticketIDs []int64, cond builder.Cond) (ticketUsers []*ticketUser, err error) {
	if len(ticketIDs) == 0 {
		return
	}

	ticketUsers = []*ticketUser{}
	ticketMap := make(map[int64]*Ticket, len(ticketIDs))
	err = s.In("id", ticketIDs).Find(&ticketMap)
	if err != nil {
		return
	}

	notBot := builder.Or(
		builder.IsNull{"users.bot_owner_id"},
		builder.Eq{"users.bot_owner_id": 0},
	)

	subscriptions, err := GetSubscriptionsForEntities(s, SubscriptionEntityTicket, ticketIDs)
	if err != nil {
		return nil, err
	}

	subscriberIDs := []int64{}
	for _, subs := range subscriptions {
		for _, sub := range subs {
			subscriberIDs = append(subscriberIDs, sub.UserID)
		}
	}

	if len(subscriberIDs) == 0 {
		return
	}

	subscriberCond := []builder.Cond{
		builder.In("id", subscriberIDs),
		builder.Eq{"users.status": user.StatusActive},
		notBot,
	}
	if cond != nil {
		subscriberCond = append(subscriberCond, cond)
	}

	subscribers, err := user.GetUsersByCond(s, builder.And(subscriberCond...))
	if err != nil {
		return nil, err
	}

	assigneeRows := []*TicketAssginee{}
	err = s.In("ticket_id", ticketIDs).Find(&assigneeRows)
	if err != nil {
		return nil, err
	}
	assignees := make(map[int64]map[int64]struct{})
	for _, a := range assigneeRows {
		if assignees[a.TicketID] == nil {
			assignees[a.TicketID] = make(map[int64]struct{})
		}
		assignees[a.TicketID][a.UserID] = struct{}{}
	}

	for ticketID, subs := range subscriptions {
		for _, sub := range subs {
			u, has := subscribers[sub.UserID]
			if !has {
				continue
			}
			ticket, has := ticketMap[ticketID]
			if !has {
				continue
			}
			_, isAssignee := assignees[ticketID][sub.UserID]
			ticketUsers = append(ticketUsers, &ticketUser{Ticket: ticket, User: u, IsAssignee: isAssignee})
		}
	}

	return
}

func getTicketsWithRemindersDueAndTheirUsers(s *xorm.Session, now time.Time) (reminderNotifications []*ReminderDueNotification, err error) {
	now = utils.GetTimeWithoutNanoSeconds(now)
	reminderNotifications = []*ReminderDueNotification{}

	nextMinute := now.Add(1 * time.Minute)

	log.Debugf("[Ticket Reminder Cron] Looking for reminders between %s and %s to send...", now, nextMinute)

	reminders := []*TicketReminder{}
	err = s.
		Join("INNER", "tickets", "tickets.id = ticket_reminders.ticket_id").
		Join("INNER", "projects", "projects.id = tickets.project_id AND projects.deleted_at IS NULL").
		// All reminders from -12h to +14h to include all time zones
		Where("reminder >= ? and reminder < ?", now.Add(time.Hour*-12).Format(dbTimeFormat), nextMinute.Add(time.Hour*14).Format(dbTimeFormat)).
		And("tickets.done = false").
		And("tickets.deleted_at IS NULL").
		Find(&reminders)
	if err != nil {
		return
	}

	log.Debugf("[Ticket Reminder Cron] Found %d reminders", len(reminders))

	if len(reminders) == 0 {
		return
	}

	var ticketIDs []int64
	for _, r := range reminders {
		ticketIDs = append(ticketIDs, r.TicketID)
	}

	if len(ticketIDs) == 0 {
		return
	}

	usersWithReminders, err := getTicketUsersForTickets(s, ticketIDs, nil)
	if err != nil {
		return
	}

	usersPerTicket := make(map[int64][]*ticketUser, len(usersWithReminders))
	for _, ur := range usersWithReminders {
		usersPerTicket[ur.Ticket.ID] = append(usersPerTicket[ur.Ticket.ID], ur)
	}

	seen := make(map[int64]map[int64]bool)

	projects, err := GetProjectsMapSimpleByTicketIDs(s, ticketIDs)
	if err != nil {
		return
	}

	// Time zone cache per time zone string to avoid parsing the same time zone over and over again
	tzs := make(map[string]*time.Location)
	// Figure out which reminders are actually due in the time zone of the users
	for _, r := range reminders {

		for _, u := range usersPerTicket[r.TicketID] {

			// This ensures we send each reminder only once to each user
			if seen[r.TicketID] == nil {
				seen[r.TicketID] = make(map[int64]bool)
			}

			if _, exists := seen[r.TicketID][u.User.ID]; exists {
				continue
			}

			if u.User.Timezone == "" {
				u.User.Timezone = config.GetTimeZone().String()
			}

			// I think this will break once there's more reminders than what we can handle in one minute
			tz, exists := tzs[u.User.Timezone]
			if !exists {
				tz, err = time.LoadLocation(u.User.Timezone)
				if err != nil {
					return
				}
				tzs[u.User.Timezone] = tz
			}

			actualReminder := r.Reminder.In(tz)
			if (actualReminder.After(now) && actualReminder.Before(now.Add(time.Minute))) || actualReminder.Equal(now) {
				seen[r.TicketID][u.User.ID] = true

				project := projects[u.Ticket.ProjectID]
				u.Ticket.setIdentifier(project)

				reminderNotifications = append(reminderNotifications, &ReminderDueNotification{
					User:           u.User,
					Ticket:         u.Ticket,
					Project:        project,
					TicketReminder: r,
				})
			}
		}
	}

	return
}

// The in-app notification is always stored; ReminderDueNotification.ToMail decides about mail.
func sendDueReminders(s *xorm.Session, now time.Time, webhookEnabled bool) error {
	reminders, err := getTicketsWithRemindersDueAndTheirUsers(s, now)
	if err != nil {
		return fmt.Errorf("could not get tickets with reminders in the next minute: %w", err)
	}

	if len(reminders) == 0 {
		return nil
	}

	log.Debugf("[Ticket Reminder Cron] Sending %d reminders", len(reminders))

	for _, n := range reminders {
		err = notifications.Notify(n.User, n, s)
		if err != nil {
			return fmt.Errorf("could not notify user %d: %w", n.User.ID, err)
		}

		if webhookEnabled {
			err = events.Dispatch(&TicketReminderFiredEvent{
				Ticket:   n.Ticket,
				User:     n.User,
				Project:  n.Project,
				Reminder: n.TicketReminder,
			})
			if err != nil {
				log.Errorf("[Ticket Reminder Cron] Could not dispatch reminder event for ticket %d: %s", n.Ticket.ID, err)
			}
		}

		log.Debugf("[Ticket Reminder Cron] Sent reminder for ticket %d to user %d", n.Ticket.ID, n.User.ID)
	}

	return nil
}

// RegisterReminderCron registers a cron function which runs every minute to check if any reminders are due the
// next minute to send notifications.
func RegisterReminderCron() {
	webhookEnabled := config.WebhooksEnabled.GetBool()

	if !config.ServiceEnableEmailReminders.GetBool() || !config.MailerEnabled.GetBool() {
		log.Info("Mailer is disabled, not sending reminders per mail")
	}

	tz := config.GetTimeZone()
	log.Debugf("[Ticket Reminder Cron] Timezone is %s", tz)

	err := cron.Schedule("* * * * *", func() {
		s := db.NewSession()
		defer s.Close()

		if err := sendDueReminders(s, time.Now(), webhookEnabled); err != nil {
			log.Errorf("[Ticket Reminder Cron] %s", err)
			_ = s.Rollback()
			return
		}

		if err := s.Commit(); err != nil {
			log.Errorf("[Ticket Reminder Cron] Could not commit: %s", err)
		}
	})
	if err != nil {
		log.Fatalf("Could not register reminder cron: %s", err)
	}
}
