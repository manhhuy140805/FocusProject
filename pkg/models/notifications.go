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
	"context"
	"fmt"
	"sort"
	"strconv"
	"time"

	"code.vikunja.io/api/pkg/config"
	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/i18n"
	"code.vikunja.io/api/pkg/mail"
	"code.vikunja.io/api/pkg/modules/avatar"
	"code.vikunja.io/api/pkg/notifications"
	"code.vikunja.io/api/pkg/user"
	"code.vikunja.io/api/pkg/utils"
)

func init() {
	notifications.Register(func() notifications.PersistedNotification { return &ReminderDueNotification{} })
	notifications.Register(func() notifications.PersistedNotification { return &TicketCommentNotification{} })
	notifications.Register(func() notifications.PersistedNotification { return &TicketAssignedNotification{} })
	notifications.Register(func() notifications.PersistedNotification { return &TicketDeletedNotification{} })
	notifications.Register(func() notifications.PersistedNotification { return &TicketCreatedNotification{} })
	notifications.Register(func() notifications.PersistedNotification { return &ProjectCreatedNotification{} })
	notifications.Register(func() notifications.PersistedNotification { return &TeamMemberAddedNotification{} })
	notifications.Register(func() notifications.PersistedNotification { return &UserMentionedInTicketNotification{} })
}

// getDoerAvatarDataURI returns the avatar data URI for a user, for use in email headers.
func getDoerAvatarDataURI(doer *user.User) string {
	provider := avatar.GetProvider(doer)
	dataURI, err := provider.AsDataURI(context.Background(), doer, 20)
	if err != nil {
		return ""
	}
	return dataURI
}

// getThreadID generates a Message-ID format thread ID for a ticket
func getThreadID(ticketID int64) string {
	return fmt.Sprintf("<ticket-%d@%s>", ticketID, mail.GetMailDomain())
}

// ReminderDueNotification represents a ReminderDueNotification notification
type ReminderDueNotification struct {
	User           *user.User      `json:"user,omitempty"`
	Ticket         *Ticket         `json:"ticket"`
	Project        *Project        `json:"project"`
	TicketReminder *TicketReminder `json:"reminder"`
}

// ToTitle returns the translated one-line title for ReminderDueNotification
func (n *ReminderDueNotification) ToTitle(lang string) string {
	return i18n.T(lang, "notifications.ticket.reminder.subject", n.Ticket.Title, n.Project.Title)
}

// ToMail returns the mail notification for ReminderDueNotification
func (n *ReminderDueNotification) ToMail(lang string) *notifications.Mail {
	if !config.ServiceEnableEmailReminders.GetBool() || n.User == nil || !n.User.EmailRemindersEnabled {
		return nil
	}

	return notifications.NewMail().
		IncludeLinkToSettings(lang).
		To(n.User.Email).
		Greeting(i18n.T(lang, "notifications.greeting", n.User.GetName())).
		Line(i18n.T(lang, "notifications.ticket.reminder.message", notifications.EscapeMarkdown(n.Ticket.Title), notifications.EscapeMarkdown(n.Project.Title))).
		Action(i18n.T(lang, "notifications.common.actions.open_ticket"), config.ServicePublicURL.GetString()+"tickets/"+strconv.FormatInt(n.Ticket.ID, 10)).
		Line(i18n.T(lang, "notifications.common.have_nice_day"))
}

// ToDB returns the ReminderDueNotification notification in a format which can be saved in the db
func (n *ReminderDueNotification) ToDB() interface{} {
	return &ReminderDueNotification{
		Ticket:  n.Ticket,
		Project: n.Project,
	}
}

// Name returns the name of the notification
func (n *ReminderDueNotification) Name() string {
	return "ticket.reminder"
}

// ThreadID returns the thread ID for email threading
func (n *ReminderDueNotification) ThreadID() string {
	return getThreadID(n.Ticket.ID)
}

// TicketCommentNotification represents a TicketCommentNotification notification
type TicketCommentNotification struct {
	Doer      *user.User     `json:"doer"`
	Ticket    *Ticket        `json:"ticket"`
	Comment   *TicketComment `json:"comment"`
	Mentioned bool           `json:"mentioned"`
	Project   *Project       `json:"project"`
}

func (n *TicketCommentNotification) SubjectID() int64 {
	return n.Comment.ID
}

// ToTitle returns the translated one-line title for TicketCommentNotification
func (n *TicketCommentNotification) ToTitle(lang string) string {
	if n.Mentioned {
		return i18n.T(lang, "notifications.ticket.comment.mentioned_subject", n.Doer.GetName(), n.Ticket.Title, n.Ticket.GetFullIdentifier())
	}
	return i18n.T(lang, "notifications.ticket.comment.subject", n.Ticket.Title, n.Ticket.GetFullIdentifier())
}

// ToMail returns the mail notification for TicketCommentNotification
func (n *TicketCommentNotification) ToMail(lang string) *notifications.Mail {
	s := db.NewSession()
	defer s.Close()
	formattedComment := formatMentionsForEmail(s, n.Comment.Comment)

	mail := notifications.NewMail().
		Conversational().
		From(n.Doer.GetNameAndFromEmail())

	// Add header line
	action := i18n.T(lang, "notifications.common.actions.left_comment", n.Doer.GetName())
	if n.Mentioned {
		action = i18n.T(lang, "notifications.common.actions.mentioned_you_comment", n.Doer.GetName())
	}

	headerLine := notifications.CreateConversationalHeader(
		getDoerAvatarDataURI(n.Doer),
		action,
		n.Ticket.GetFrontendURL(),
		n.Project.Title,
		n.Ticket.GetFullIdentifier(),
		n.Ticket.Title,
	)
	mail.HeaderLine(headerLine)

	// Add the actual comment content wrapped in a div for consistent spacing
	mail.HTML(formattedComment)

	return mail.
		Action(i18n.T(lang, "notifications.common.actions.open_ticket"), n.Ticket.GetFrontendURL()).
		IncludeLinkToSettings(lang)
}

// ToDB returns the TicketCommentNotification notification in a format which can be saved in the db
func (n *TicketCommentNotification) ToDB() interface{} {
	return n
}

// Name returns the name of the notification
func (n *TicketCommentNotification) Name() string {
	return "ticket.comment"
}

// ThreadID returns the thread ID for email threading
func (n *TicketCommentNotification) ThreadID() string {
	return getThreadID(n.Ticket.ID)
}

// TicketAssignedNotification represents a TicketAssignedNotification notification
type TicketAssignedNotification struct {
	Doer     *user.User `json:"doer"`
	Ticket   *Ticket    `json:"ticket"`
	Assignee *user.User `json:"assignee"`
	Target   *user.User `json:"-"`
	Project  *Project   `json:"project"`
}

// ToTitle returns the translated one-line title for TicketAssignedNotification
func (n *TicketAssignedNotification) ToTitle(lang string) string {
	if n.Target.ID == n.Assignee.ID {
		return i18n.T(lang, "notifications.ticket.assigned.subject_to_assignee", n.Ticket.Title, n.Ticket.GetFullIdentifier())
	}
	if n.Doer.ID == n.Assignee.ID {
		return i18n.T(lang, "notifications.ticket.assigned.subject_to_others_self", n.Ticket.Title, n.Ticket.GetFullIdentifier(), n.Doer.GetName())
	}
	return i18n.T(lang, "notifications.ticket.assigned.subject_to_others", n.Ticket.Title, n.Ticket.GetFullIdentifier(), n.Assignee.GetName())
}

// ToMail returns the mail notification for TicketAssignedNotification
func (n *TicketAssignedNotification) ToMail(lang string) *notifications.Mail {
	if n.Target.ID == n.Assignee.ID {
		// Notification to the assignee
		return notifications.NewMail().
			From(n.Doer.GetNameAndFromEmail()).
			Greeting(i18n.T(lang, "notifications.greeting", n.Target.GetName())).
			Line(i18n.T(lang, "notifications.ticket.assigned.message_to_assignee", notifications.EscapeMarkdown(n.Doer.GetName()), notifications.EscapeMarkdown(n.Ticket.Title))).
			Action(i18n.T(lang, "notifications.common.actions.open_ticket"), n.Ticket.GetFrontendURL()).
			IncludeLinkToSettings(lang)
	}

	// Check if the doer assigned the ticket to themselves
	if n.Doer.ID == n.Assignee.ID {
		return notifications.NewMail().
			From(n.Doer.GetNameAndFromEmail()).
			Greeting(i18n.T(lang, "notifications.greeting", n.Target.GetName())).
			Line(i18n.T(lang, "notifications.ticket.assigned.message_to_others_self", notifications.EscapeMarkdown(n.Doer.GetName()))).
			Action(i18n.T(lang, "notifications.common.actions.open_ticket"), n.Ticket.GetFrontendURL()).
			IncludeLinkToSettings(lang)
	}

	// Notification to others about assignment
	return notifications.NewMail().
		From(n.Doer.GetNameAndFromEmail()).
		Greeting(i18n.T(lang, "notifications.greeting", n.Target.GetName())).
		Line(i18n.T(lang, "notifications.ticket.assigned.message_to_others", notifications.EscapeMarkdown(n.Doer.GetName()), notifications.EscapeMarkdown(n.Assignee.GetName()))).
		Action(i18n.T(lang, "notifications.common.actions.open_ticket"), n.Ticket.GetFrontendURL()).
		IncludeLinkToSettings(lang)
}

// ToDB returns the TicketAssignedNotification notification in a format which can be saved in the db
func (n *TicketAssignedNotification) ToDB() interface{} {
	return n
}

// Name returns the name of the notification
func (n *TicketAssignedNotification) Name() string {
	return "ticket.assigned"
}

// ThreadID returns the thread ID for email threading
func (n *TicketAssignedNotification) ThreadID() string {
	return getThreadID(n.Ticket.ID)
}

// TicketDeletedNotification represents a TicketDeletedNotification notification
type TicketDeletedNotification struct {
	Doer   *user.User `json:"doer"`
	Ticket *Ticket    `json:"ticket"`
}

// ToTitle returns the translated one-line title for TicketDeletedNotification
func (n *TicketDeletedNotification) ToTitle(lang string) string {
	return i18n.T(lang, "notifications.ticket.deleted.subject", n.Ticket.Title, n.Ticket.GetFullIdentifier())
}

// ToMail returns the mail notification for TicketDeletedNotification
func (n *TicketDeletedNotification) ToMail(lang string) *notifications.Mail {
	return notifications.NewMail().
		Line(i18n.T(lang, "notifications.ticket.deleted.message", notifications.EscapeMarkdown(n.Doer.GetName()), notifications.EscapeMarkdown(n.Ticket.Title), notifications.EscapeMarkdown(n.Ticket.GetFullIdentifier())))
}

// ToDB returns the TicketDeletedNotification notification in a format which can be saved in the db
func (n *TicketDeletedNotification) ToDB() interface{} {
	return n
}

// Name returns the name of the notification
func (n *TicketDeletedNotification) Name() string {
	return "ticket.deleted"
}

// ThreadID returns the thread ID for email threading
func (n *TicketDeletedNotification) ThreadID() string {
	return getThreadID(n.Ticket.ID)
}

// TicketCreatedNotification represents a TicketCreatedNotification notification
type TicketCreatedNotification struct {
	Doer    *user.User `json:"doer"`
	Ticket  *Ticket    `json:"ticket"`
	Project *Project   `json:"project"`
}

// ToTitle returns the translated one-line title for TicketCreatedNotification
func (n *TicketCreatedNotification) ToTitle(lang string) string {
	return i18n.T(lang, "notifications.ticket.created.subject", n.Ticket.Title, n.Ticket.GetFullIdentifier())
}

// ToMail returns the mail notification for TicketCreatedNotification
func (n *TicketCreatedNotification) ToMail(lang string) *notifications.Mail {
	return notifications.NewMail().
		From(n.Doer.GetNameAndFromEmail()).
		Line(i18n.T(lang, "notifications.ticket.created.message", notifications.EscapeMarkdown(n.Doer.GetName()), notifications.EscapeMarkdown(n.Ticket.Title), notifications.EscapeMarkdown(n.Ticket.GetFullIdentifier()))).
		Action(i18n.T(lang, "notifications.common.actions.open_ticket"), n.Ticket.GetFrontendURL()).
		IncludeLinkToSettings(lang)
}

// ToDB returns the TicketCreatedNotification notification in a format which can be saved in the db
func (n *TicketCreatedNotification) ToDB() interface{} {
	return n
}

// Name returns the name of the notification
func (n *TicketCreatedNotification) Name() string {
	return "ticket.created"
}

// ThreadID returns the thread ID for email threading
func (n *TicketCreatedNotification) ThreadID() string {
	return getThreadID(n.Ticket.ID)
}

// ProjectCreatedNotification represents a ProjectCreatedNotification notification
type ProjectCreatedNotification struct {
	Doer    *user.User `json:"doer"`
	Project *Project   `json:"project"`
}

// ToTitle returns the translated one-line title for ProjectCreatedNotification
func (n *ProjectCreatedNotification) ToTitle(lang string) string {
	return i18n.T(lang, "notifications.project.created", n.Doer.GetName(), n.Project.Title)
}

// ToMail returns the mail notification for ProjectCreatedNotification
func (n *ProjectCreatedNotification) ToMail(lang string) *notifications.Mail {
	return notifications.NewMail().
		Line(i18n.T(lang, "notifications.project.created", notifications.EscapeMarkdown(n.Doer.GetName()), notifications.EscapeMarkdown(n.Project.Title))).
		Action(i18n.T(lang, "notifications.common.actions.open_project"), config.ServicePublicURL.GetString()+"projects/")
}

// ToDB returns the ProjectCreatedNotification notification in a format which can be saved in the db
func (n *ProjectCreatedNotification) ToDB() interface{} {
	return n
}

// Name returns the name of the notification
func (n *ProjectCreatedNotification) Name() string {
	return "project.created"
}

// TeamMemberAddedNotification represents a TeamMemberAddedNotification notification
type TeamMemberAddedNotification struct {
	Member *user.User `json:"member"`
	Doer   *user.User `json:"doer"`
	Team   *Team      `json:"team"`
}

// ToTitle returns the translated one-line title for TeamMemberAddedNotification
func (n *TeamMemberAddedNotification) ToTitle(lang string) string {
	return i18n.T(lang, "notifications.team.member_added.subject", n.Doer.GetName(), n.Team.Name)
}

// ToMail returns the mail notification for TeamMemberAddedNotification
func (n *TeamMemberAddedNotification) ToMail(lang string) *notifications.Mail {
	return notifications.NewMail().
		From(n.Doer.GetNameAndFromEmail()).
		Greeting(i18n.T(lang, "notifications.greeting", n.Member.GetName())).
		Line(i18n.T(lang, "notifications.team.member_added.message", notifications.EscapeMarkdown(n.Doer.GetName()), notifications.EscapeMarkdown(n.Team.Name))).
		Action(i18n.T(lang, "notifications.common.actions.open_team"), config.ServicePublicURL.GetString()+"teams/"+strconv.FormatInt(n.Team.ID, 10)+"/edit")
}

// ToDB returns the TeamMemberAddedNotification notification in a format which can be saved in the db
func (n *TeamMemberAddedNotification) ToDB() interface{} {
	return n
}

// Name returns the name of the notification
func (n *TeamMemberAddedNotification) Name() string {
	return "team.member.added"
}

func getOverdueSinceString(until time.Duration, language string) (overdueSince string) {
	if until == 0 {
		return i18n.T(language, "notifications.ticket.overdue.overdue_now")
	}

	return i18n.T(language, "notifications.ticket.overdue.overdue_since", utils.HumanizeDuration(until, language))
}

// UndoneTicketOverdueNotification represents a UndoneTicketOverdueNotification notification
type UndoneTicketOverdueNotification struct {
	User    *user.User
	Ticket  *Ticket
	Project *Project
}

// ToMail returns the mail notification for UndoneTicketOverdueNotification
func (n *UndoneTicketOverdueNotification) ToMail(lang string) *notifications.Mail {
	until := time.Until(n.Ticket.DueDate).Round(1*time.Hour) * -1
	return notifications.NewMail().
		IncludeLinkToSettings(lang).
		Subject(i18n.T(lang, "notifications.ticket.overdue.subject", n.Ticket.Title, n.Project.Title)).
		Greeting(i18n.T(lang, "notifications.greeting", n.User.GetName())).
		Line(i18n.T(lang, "notifications.ticket.overdue.message", notifications.EscapeMarkdown(n.Ticket.Title), notifications.EscapeMarkdown(n.Project.Title), getOverdueSinceString(until, n.User.Language))).
		Action(i18n.T(lang, "notifications.common.actions.open_ticket"), config.ServicePublicURL.GetString()+"tickets/"+strconv.FormatInt(n.Ticket.ID, 10)).
		Line(i18n.T(lang, "notifications.common.have_nice_day"))
}

// ToDB returns the UndoneTicketOverdueNotification notification in a format which can be saved in the db
func (n *UndoneTicketOverdueNotification) ToDB() interface{} {
	return nil
}

// Name returns the name of the notification
func (n *UndoneTicketOverdueNotification) Name() string {
	return "ticket.undone.overdue"
}

// ThreadID returns the thread ID for email threading
func (n *UndoneTicketOverdueNotification) ThreadID() string {
	return getThreadID(n.Ticket.ID)
}

// UndoneTicketsOverdueNotification represents a UndoneTicketsOverdueNotification notification
type UndoneTicketsOverdueNotification struct {
	User     *user.User
	Assigned map[int64]*Ticket
	Followed map[int64]*Ticket
	Projects map[int64]*Project
}

func (n *UndoneTicketsOverdueNotification) overdueSection(lang, heading string, tickets map[int64]*Ticket) string {
	if len(tickets) == 0 {
		return ""
	}

	sortedTickets := make([]*Ticket, 0, len(tickets))
	for _, ticket := range tickets {
		sortedTickets = append(sortedTickets, ticket)
	}

	sort.Slice(sortedTickets, func(i, j int) bool {
		return sortedTickets[i].DueDate.Before(sortedTickets[j].DueDate)
	})

	section := "**" + i18n.T(lang, heading) + "**\n"
	for _, ticket := range sortedTickets {
		until := time.Until(ticket.DueDate).Round(1*time.Hour) * -1
		section += `* [` + notifications.EscapeMarkdown(ticket.Title) + `](` + config.ServicePublicURL.GetString() + "tickets/" + strconv.FormatInt(ticket.ID, 10) + `) (` + notifications.EscapeMarkdown(n.Projects[ticket.ProjectID].Title) + `), ` + i18n.T(lang, "notifications.ticket.overdue.overdue", getOverdueSinceString(until, n.User.Language)) + "\n"
	}

	return section
}

// ToMail returns the mail notification for UndoneTicketsOverdueNotification
func (n *UndoneTicketsOverdueNotification) ToMail(lang string) *notifications.Mail {
	m := notifications.NewMail().
		IncludeLinkToSettings(lang).
		Subject(i18n.T(lang, "notifications.ticket.overdue.multiple_subject")).
		Greeting(i18n.T(lang, "notifications.greeting", n.User.GetName())).
		Line(i18n.T(lang, "notifications.ticket.overdue.multiple_message"))

	for _, section := range []string{
		n.overdueSection(lang, "notifications.ticket.overdue.assigned_heading", n.Assigned),
		n.overdueSection(lang, "notifications.ticket.overdue.followed_heading", n.Followed),
	} {
		if section != "" {
			m.Line(section)
		}
	}

	return m.
		Action(i18n.T(lang, "notifications.common.actions.open_vikunja"), config.ServicePublicURL.GetString()).
		Line(i18n.T(lang, "notifications.common.have_nice_day"))
}

// ToDB returns the UndoneTicketsOverdueNotification notification in a format which can be saved in the db
func (n *UndoneTicketsOverdueNotification) ToDB() interface{} {
	return nil
}

// Name returns the name of the notification
func (n *UndoneTicketsOverdueNotification) Name() string {
	return "ticket.undone.overdue"
}

// UserMentionedInTicketNotification represents a UserMentionedInTicketNotification notification
type UserMentionedInTicketNotification struct {
	Doer    *user.User `json:"doer"`
	Ticket  *Ticket    `json:"ticket"`
	IsNew   bool       `json:"is_new"`
	Project *Project   `json:"project"`
}

func (n *UserMentionedInTicketNotification) SubjectID() int64 {
	return n.Ticket.ID
}

// ToTitle returns the translated one-line title for UserMentionedInTicketNotification
func (n *UserMentionedInTicketNotification) ToTitle(lang string) string {
	if n.IsNew {
		return i18n.T(lang, "notifications.ticket.mentioned.subject_new", n.Doer.GetName(), n.Ticket.Title, n.Ticket.GetFullIdentifier())
	}
	return i18n.T(lang, "notifications.ticket.mentioned.subject", n.Doer.GetName(), n.Ticket.Title, n.Ticket.GetFullIdentifier())
}

// ToMail returns the mail notification for UserMentionedInTicketNotification
func (n *UserMentionedInTicketNotification) ToMail(lang string) *notifications.Mail {
	s := db.NewSession()
	defer s.Close()
	formattedDescription := formatMentionsForEmail(s, n.Ticket.Description)

	mail := notifications.NewMail().
		Conversational().
		From(n.Doer.GetNameAndFromEmail())

	// Add header line
	action := i18n.T(lang, "notifications.common.actions.mentioned_you", n.Doer.GetName())
	if n.IsNew {
		action = i18n.T(lang, "notifications.common.actions.mentioned_you_new_ticket", n.Doer.GetName())
	}

	headerLine := notifications.CreateConversationalHeader(
		getDoerAvatarDataURI(n.Doer),
		action,
		n.Ticket.GetFrontendURL(),
		n.Project.Title,
		n.Ticket.GetFullIdentifier(),
		n.Ticket.Title,
	)
	mail.HeaderLine(headerLine)

	if formattedDescription != "" {
		mail.HTML(formattedDescription)
	}

	return mail.
		Action(i18n.T(lang, "notifications.common.actions.open_ticket"), n.Ticket.GetFrontendURL()).
		IncludeLinkToSettings(lang)
}

// ToDB returns the UserMentionedInTicketNotification notification in a format which can be saved in the db
func (n *UserMentionedInTicketNotification) ToDB() interface{} {
	return n
}

// Name returns the name of the notification
func (n *UserMentionedInTicketNotification) Name() string {
	return "ticket.mentioned"
}

// ThreadID returns the thread ID for email threading
func (n *UserMentionedInTicketNotification) ThreadID() string {
	return getThreadID(n.Ticket.ID)
}

// DataExportReadyNotification represents a DataExportReadyNotification notification
type DataExportReadyNotification struct {
	User *user.User `json:"user"`
}

// ToMail returns the mail notification for DataExportReadyNotification
func (n *DataExportReadyNotification) ToMail(lang string) *notifications.Mail {
	return notifications.NewMail().
		Subject(i18n.T(lang, "notifications.data_export.ready.subject")).
		Greeting(i18n.T(lang, "notifications.greeting", n.User.GetName())).
		Line(i18n.T(lang, "notifications.data_export.ready.message")).
		Action(i18n.T(lang, "notifications.common.actions.download"), config.ServicePublicURL.GetString()+"user/export/download").
		Line(i18n.T(lang, "notifications.data_export.ready.availability")).
		Line(i18n.T(lang, "notifications.common.have_nice_day"))
}

// ToDB returns the DataExportReadyNotification notification in a format which can be saved in the db
func (n *DataExportReadyNotification) ToDB() interface{} {
	return nil
}

// Name returns the name of the notification
func (n *DataExportReadyNotification) Name() string {
	return "data.export.ready"
}
