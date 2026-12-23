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
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"time"

	"code.vikunja.io/api/pkg/audit"
	"code.vikunja.io/api/pkg/config"
	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/events"
	"code.vikunja.io/api/pkg/log"
	"code.vikunja.io/api/pkg/notifications"
	"code.vikunja.io/api/pkg/user"

	"github.com/ThreeDotsLabs/watermill/message"
	"xorm.io/builder"
	"xorm.io/xorm"
)

// RegisterListeners registers all event listeners
func RegisterListeners() {
	events.RegisterListener((&TicketCommentCreatedEvent{}).Name(), &SendTicketCommentNotification{})
	events.RegisterListener((&TicketAssigneeCreatedEvent{}).Name(), &SendTicketAssignedNotification{})
	events.RegisterListener((&TicketCreatedEvent{}).Name(), &SendTicketCreatedNotification{})
	events.RegisterListener((&TicketDeletedEvent{}).Name(), &SendTicketDeletedNotification{})
	events.RegisterListener((&ProjectCreatedEvent{}).Name(), &SendProjectCreatedNotification{})
	events.RegisterListener((&TeamMemberAddedEvent{}).Name(), &SendTeamMemberAddedNotification{})
	events.RegisterListener((&TicketCommentUpdatedEvent{}).Name(), &HandleTicketCommentEditMentions{})
	events.RegisterListener((&TicketCreatedEvent{}).Name(), &HandleTicketCreateMentions{})
	events.RegisterListener((&TicketUpdatedEvent{}).Name(), &HandleTicketUpdatedMentions{})
	events.RegisterListener((&UserDataExportRequestedEvent{}).Name(), &HandleUserDataExport{})
	events.RegisterListener((&TicketCommentCreatedEvent{}).Name(), &HandleTicketUpdateLastUpdated{})
	events.RegisterListener((&TicketCommentUpdatedEvent{}).Name(), &HandleTicketUpdateLastUpdated{})
	events.RegisterListener((&TicketCommentDeletedEvent{}).Name(), &HandleTicketUpdateLastUpdated{})
	events.RegisterListener((&TicketAssigneeCreatedEvent{}).Name(), &HandleTicketUpdateLastUpdated{})
	events.RegisterListener((&TicketAssigneeDeletedEvent{}).Name(), &HandleTicketUpdateLastUpdated{})
	events.RegisterListener((&TicketAttachmentCreatedEvent{}).Name(), &HandleTicketUpdateLastUpdated{})
	events.RegisterListener((&TicketAttachmentDeletedEvent{}).Name(), &HandleTicketUpdateLastUpdated{})
	events.RegisterListener((&TicketRelationCreatedEvent{}).Name(), &HandleTicketUpdateLastUpdated{})
	events.RegisterListener((&TicketRelationDeletedEvent{}).Name(), &HandleTicketUpdateLastUpdated{})
	events.RegisterListener((&TicketsBatchCreatedEvent{}).Name(), &UpdateTicketsBatchInSavedFilterViews{})
	events.RegisterListener((&TicketUpdatedEvent{}).Name(), &UpdateTicketInSavedFilterViews{})
	// Same payload shape as TicketUpdatedEvent
	events.RegisterListener((&TicketRestoredEvent{}).Name(), &UpdateTicketInSavedFilterViews{})
	events.RegisterListener((&TicketCommentCreatedEvent{}).Name(), &MarkTicketUnreadOnComment{})
	events.RegisterListener((&user.AccountLockedEvent{}).Name(), &RevokeSessionsOnAccountLock{})
	if config.WebhooksEnabled.GetBool() {
		RegisterEventForWebhook(&TicketCreatedEvent{})
		RegisterEventForWebhook(&TicketUpdatedEvent{})
		RegisterEventForWebhook(&TicketDeletedEvent{})
		RegisterEventForWebhook(&TicketRestoredEvent{})
		RegisterEventForWebhook(&TicketPurgedEvent{})
		RegisterEventForWebhook(&TicketAssigneeCreatedEvent{})
		RegisterEventForWebhook(&TicketAssigneeDeletedEvent{})
		RegisterEventForWebhook(&TicketCommentCreatedEvent{})
		RegisterEventForWebhook(&TicketCommentUpdatedEvent{})
		RegisterEventForWebhook(&TicketCommentDeletedEvent{})
		RegisterEventForWebhook(&TicketAttachmentCreatedEvent{})
		RegisterEventForWebhook(&TicketAttachmentDeletedEvent{})
		RegisterEventForWebhook(&TicketRelationCreatedEvent{})
		RegisterEventForWebhook(&TicketRelationDeletedEvent{})
		RegisterEventForWebhook(&ProjectUpdatedEvent{})
		RegisterEventForWebhook(&ProjectDeletedEvent{})
		RegisterEventForWebhook(&ProjectRestoredEvent{})
		RegisterEventForWebhook(&ProjectPurgedEvent{})
		RegisterEventForWebhook(&ProjectSharedWithUserEvent{})
		RegisterEventForWebhook(&ProjectSharedWithTeamEvent{})
		RegisterUserDirectedEventForWebhook(&TicketReminderFiredEvent{})
		RegisterUserDirectedEventForWebhook(&TicketOverdueEvent{})
		RegisterUserDirectedEventForWebhook(&TicketsOverdueEvent{})

		// Internal delivery listener — one message per webhook with its own retry lifecycle
		events.RegisterListener((&WebhookDeliveryEvent{}).Name(), &WebhookDeliveryListener{})
	}
	if config.AuditEnabled.GetBool() {
		registerEventsForAuditLogging()
	}
}

func auditActorFromUser(u *user.User) audit.Actor {
	if u == nil {
		return audit.SystemActor()
	}
	return audit.ActorFromDoerID(u.ID)
}

// registerEventsForAuditLogging opts events into audit logging. This block is
// the catalog of the entire audited surface — an event without a registration
// here is not audited.
func registerEventsForAuditLogging() {
	// Auth boundary
	audit.RegisterEventForAudit(func(e *user.LoginSucceededEvent) *audit.Entry {
		return &audit.Entry{
			Action: audit.ActionLoginSucceeded,
			Actor:  audit.UserActor(e.User.ID),
			Target: audit.UserTarget(e.User.ID),
		}
	})
	audit.RegisterEventForAudit(func(e *user.LoginFailedEvent) *audit.Entry {
		return &audit.Entry{
			Action:  audit.ActionLoginFailed,
			Actor:   audit.UserActor(e.User.ID),
			Target:  audit.UserTarget(e.User.ID),
			Outcome: audit.OutcomeFailure,
			Reason:  "wrong password",
		}
	})
	audit.RegisterEventForAudit(func(e *user.LogoutEvent) *audit.Entry {
		return &audit.Entry{
			Action: audit.ActionLogout,
			Actor:  audit.UserActor(e.UserID),
			Target: audit.UserTarget(e.UserID),
		}
	})
	audit.RegisterEventForAudit(func(e *APITokenIssuedEvent) *audit.Entry {
		return &audit.Entry{
			Action:   audit.ActionAPITokenIssued,
			Actor:    audit.UserActor(e.DoerID),
			Target:   audit.APITokenTarget(e.TokenID),
			Metadata: map[string]any{"owner_id": e.OwnerID},
		}
	})
	audit.RegisterEventForAudit(func(e *APITokenRevokedEvent) *audit.Entry {
		return &audit.Entry{
			Action: audit.ActionAPITokenRevoked,
			Actor:  audit.UserActor(e.DoerID),
			Target: audit.APITokenTarget(e.TokenID),
		}
	})
	audit.RegisterEventForAudit(func(e *APITokenUsedEvent) *audit.Entry {
		return &audit.Entry{
			Action: audit.ActionAPITokenUsed,
			Actor:  audit.UserActor(e.OwnerID),
			Target: audit.APITokenTarget(e.TokenID),
		}
	})

	// Users
	audit.RegisterEventForAudit(func(e *user.CreatedEvent) *audit.Entry {
		return &audit.Entry{
			Action: audit.ActionUserCreated,
			Actor:  audit.UserActor(e.User.ID),
			Target: audit.UserTarget(e.User.ID),
		}
	})
	audit.RegisterEventForAudit(func(e *UserDataExportRequestedEvent) *audit.Entry {
		return &audit.Entry{
			Action: audit.ActionUserDataExportRequested,
			Actor:  audit.UserActor(e.User.ID),
			Target: audit.UserTarget(e.User.ID),
		}
	})

	// Tickets
	audit.RegisterEventForAudit(func(e *TicketCreatedEvent) *audit.Entry {
		return &audit.Entry{
			Action: audit.ActionTicketCreated,
			Actor:  auditActorFromUser(e.Doer),
			Target: audit.TicketTarget(e.Ticket.ID),
		}
	})
	audit.RegisterEventForAudit(func(e *TicketUpdatedEvent) *audit.Entry {
		return &audit.Entry{
			Action: audit.ActionTicketUpdated,
			Actor:  auditActorFromUser(e.Doer),
			Target: audit.TicketTarget(e.Ticket.ID),
		}
	})
	audit.RegisterEventForAudit(func(e *TicketDeletedEvent) *audit.Entry {
		return &audit.Entry{
			Action: audit.ActionTicketDeleted,
			Actor:  auditActorFromUser(e.Doer),
			Target: audit.TicketTarget(e.Ticket.ID),
		}
	})
	audit.RegisterEventForAudit(func(e *TicketRestoredEvent) *audit.Entry {
		return &audit.Entry{
			Action: audit.ActionTicketRestored,
			Actor:  auditActorFromUser(e.Doer),
			Target: audit.TicketTarget(e.Ticket.ID),
		}
	})
	audit.RegisterEventForAudit(func(e *TicketPurgedEvent) *audit.Entry {
		return &audit.Entry{
			Action:   audit.ActionTicketPurged,
			Actor:    auditActorFromUser(e.Doer),
			Target:   audit.TicketTarget(e.Ticket.ID),
			Metadata: map[string]any{"project_id": e.Ticket.ProjectID},
		}
	})
	audit.RegisterEventForAudit(func(e *TicketAssigneeCreatedEvent) *audit.Entry {
		return &audit.Entry{
			Action:   audit.ActionTicketAssigneeAdded,
			Actor:    auditActorFromUser(e.Doer),
			Target:   audit.TicketTarget(e.Ticket.ID),
			Metadata: map[string]any{"assignee_id": e.Assignee.ID},
		}
	})
	audit.RegisterEventForAudit(func(e *TicketAssigneeDeletedEvent) *audit.Entry {
		return &audit.Entry{
			Action:   audit.ActionTicketAssigneeRemoved,
			Actor:    auditActorFromUser(e.Doer),
			Target:   audit.TicketTarget(e.Ticket.ID),
			Metadata: map[string]any{"assignee_id": e.Assignee.ID},
		}
	})
	audit.RegisterEventForAudit(func(e *TicketCommentCreatedEvent) *audit.Entry {
		return &audit.Entry{
			Action:   audit.ActionTicketCommentCreated,
			Actor:    auditActorFromUser(e.Doer),
			Target:   audit.TicketTarget(e.Ticket.ID),
			Metadata: map[string]any{"comment_id": e.Comment.ID},
		}
	})
	audit.RegisterEventForAudit(func(e *TicketCommentUpdatedEvent) *audit.Entry {
		return &audit.Entry{
			Action:   audit.ActionTicketCommentUpdated,
			Actor:    auditActorFromUser(e.Doer),
			Target:   audit.TicketTarget(e.Ticket.ID),
			Metadata: map[string]any{"comment_id": e.Comment.ID},
		}
	})
	audit.RegisterEventForAudit(func(e *TicketCommentDeletedEvent) *audit.Entry {
		return &audit.Entry{
			Action:   audit.ActionTicketCommentDeleted,
			Actor:    auditActorFromUser(e.Doer),
			Target:   audit.TicketTarget(e.Ticket.ID),
			Metadata: map[string]any{"comment_id": e.Comment.ID},
		}
	})
	audit.RegisterEventForAudit(func(e *TicketAttachmentCreatedEvent) *audit.Entry {
		return &audit.Entry{
			Action:   audit.ActionTicketAttachmentCreated,
			Actor:    auditActorFromUser(e.Doer),
			Target:   audit.TicketTarget(e.Ticket.ID),
			Metadata: map[string]any{"attachment_id": e.Attachment.ID},
		}
	})
	audit.RegisterEventForAudit(func(e *TicketAttachmentDeletedEvent) *audit.Entry {
		return &audit.Entry{
			Action:   audit.ActionTicketAttachmentDeleted,
			Actor:    auditActorFromUser(e.Doer),
			Target:   audit.TicketTarget(e.Ticket.ID),
			Metadata: map[string]any{"attachment_id": e.Attachment.ID},
		}
	})
	audit.RegisterEventForAudit(func(e *TicketRelationCreatedEvent) *audit.Entry {
		return &audit.Entry{
			Action: audit.ActionTicketRelationCreated,
			Actor:  auditActorFromUser(e.Doer),
			Target: audit.TicketTarget(e.Ticket.ID),
			Metadata: map[string]any{
				"other_ticket_id": e.Relation.OtherTicketID,
				"relation_kind":   e.Relation.RelationKind,
			},
		}
	})
	audit.RegisterEventForAudit(func(e *TicketRelationDeletedEvent) *audit.Entry {
		return &audit.Entry{
			Action: audit.ActionTicketRelationDeleted,
			Actor:  auditActorFromUser(e.Doer),
			Target: audit.TicketTarget(e.Ticket.ID),
			Metadata: map[string]any{
				"other_ticket_id": e.Relation.OtherTicketID,
				"relation_kind":   e.Relation.RelationKind,
			},
		}
	})

	// Projects
	audit.RegisterEventForAudit(func(e *ProjectCreatedEvent) *audit.Entry {
		return &audit.Entry{
			Action: audit.ActionProjectCreated,
			Actor:  auditActorFromUser(e.Doer),
			Target: audit.ProjectTarget(e.Project.ID),
		}
	})
	audit.RegisterEventForAudit(func(e *ProjectUpdatedEvent) *audit.Entry {
		return &audit.Entry{
			Action: audit.ActionProjectUpdated,
			Actor:  auditActorFromUser(e.Doer),
			Target: audit.ProjectTarget(e.Project.ID),
		}
	})
	audit.RegisterEventForAudit(func(e *ProjectDeletedEvent) *audit.Entry {
		return &audit.Entry{
			Action: audit.ActionProjectDeleted,
			Actor:  auditActorFromUser(e.Doer),
			Target: audit.ProjectTarget(e.Project.ID),
		}
	})
	audit.RegisterEventForAudit(func(e *ProjectRestoredEvent) *audit.Entry {
		return &audit.Entry{
			Action: audit.ActionProjectRestored,
			Actor:  auditActorFromUser(e.Doer),
			Target: audit.ProjectTarget(e.Project.ID),
		}
	})
	audit.RegisterEventForAudit(func(e *ProjectPurgedEvent) *audit.Entry {
		return &audit.Entry{
			Action: audit.ActionProjectPurged,
			Actor:  auditActorFromUser(e.Doer),
			Target: audit.ProjectTarget(e.Project.ID),
		}
	})
	audit.RegisterEventForAudit(func(e *ProjectSharedWithUserEvent) *audit.Entry {
		return &audit.Entry{
			Action:   audit.ActionProjectSharedWithUser,
			Actor:    auditActorFromUser(e.Doer),
			Target:   audit.ProjectTarget(e.Project.ID),
			Metadata: map[string]any{"user_id": e.User.ID},
		}
	})
	audit.RegisterEventForAudit(func(e *ProjectSharedWithTeamEvent) *audit.Entry {
		return &audit.Entry{
			Action:   audit.ActionProjectSharedWithTeam,
			Actor:    auditActorFromUser(e.Doer),
			Target:   audit.ProjectTarget(e.Project.ID),
			Metadata: map[string]any{"team_id": e.Team.ID},
		}
	})

	// Teams
	audit.RegisterEventForAudit(func(e *TeamCreatedEvent) *audit.Entry {
		return &audit.Entry{
			Action: audit.ActionTeamCreated,
			Actor:  auditActorFromUser(e.Doer),
			Target: audit.TeamTarget(e.Team.ID),
		}
	})
	audit.RegisterEventForAudit(func(e *TeamDeletedEvent) *audit.Entry {
		return &audit.Entry{
			Action: audit.ActionTeamDeleted,
			Actor:  auditActorFromUser(e.Doer),
			Target: audit.TeamTarget(e.Team.ID),
		}
	})
	audit.RegisterEventForAudit(func(e *TeamMemberAddedEvent) *audit.Entry {
		return &audit.Entry{
			Action:   audit.ActionTeamMemberAdded,
			Actor:    auditActorFromUser(e.Doer),
			Target:   audit.TeamTarget(e.Team.ID),
			Metadata: map[string]any{"member_id": e.Member.ID},
		}
	})
	audit.RegisterEventForAudit(func(e *TeamMemberRemovedEvent) *audit.Entry {
		return &audit.Entry{
			Action:   audit.ActionTeamMemberRemoved,
			Actor:    auditActorFromUser(e.Doer),
			Target:   audit.TeamTarget(e.Team.ID),
			Metadata: map[string]any{"member_id": e.Member.ID},
		}
	})

	// Admin actions
	audit.RegisterEventForAudit(func(e *AdminInviteLinkCreatedEvent) *audit.Entry {
		return &audit.Entry{Action: audit.ActionAdminInviteLinkCreated, Actor: auditActorFromUser(e.Doer), Target: audit.Target{Type: "user_invite_link", ID: e.Link.ID}}
	})
	audit.RegisterEventForAudit(func(e *AdminInviteLinkDeletedEvent) *audit.Entry {
		return &audit.Entry{Action: audit.ActionAdminInviteLinkDeleted, Actor: auditActorFromUser(e.Doer), Target: audit.Target{Type: "user_invite_link", ID: e.Link.ID}}
	})

	audit.RegisterEventForAudit(func(e *AdminUserCreatedEvent) *audit.Entry {
		return &audit.Entry{
			Action: audit.ActionAdminUserCreated,
			Actor:  auditActorFromUser(e.Doer),
			Target: audit.UserTarget(e.User.ID),
		}
	})
	audit.RegisterEventForAudit(func(e *AdminUserAdminGrantedEvent) *audit.Entry {
		return &audit.Entry{
			Action: audit.ActionAdminUserAdminGranted,
			Actor:  auditActorFromUser(e.Doer),
			Target: audit.UserTarget(e.User.ID),
		}
	})
	audit.RegisterEventForAudit(func(e *AdminUserAdminRevokedEvent) *audit.Entry {
		return &audit.Entry{
			Action: audit.ActionAdminUserAdminRevoked,
			Actor:  auditActorFromUser(e.Doer),
			Target: audit.UserTarget(e.User.ID),
		}
	})
	audit.RegisterEventForAudit(func(e *AdminUserStatusChangedEvent) *audit.Entry {
		return &audit.Entry{
			Action: audit.ActionAdminUserStatusChanged,
			Actor:  auditActorFromUser(e.Doer),
			Target: audit.UserTarget(e.User.ID),
			Metadata: map[string]any{
				"old_status": e.OldStatus,
				"new_status": e.NewStatus,
			},
		}
	})
	audit.RegisterEventForAudit(func(e *BotStatusChangedEvent) *audit.Entry {
		return &audit.Entry{
			Action: audit.ActionBotStatusChanged,
			Actor:  auditActorFromUser(e.Doer),
			Target: audit.UserTarget(e.Bot.ID),
			Metadata: map[string]any{
				"old_status": e.OldStatus,
				"new_status": e.NewStatus,
			},
		}
	})
	audit.RegisterEventForAudit(func(e *AdminUserPasswordSetEvent) *audit.Entry {
		return &audit.Entry{
			Action: audit.ActionAdminUserPasswordSet,
			Actor:  auditActorFromUser(e.Doer),
			Target: audit.UserTarget(e.User.ID),
		}
	})
	audit.RegisterEventForAudit(func(e *AdminUserSettingsUpdatedEvent) *audit.Entry {
		return &audit.Entry{
			Action:   audit.ActionAdminUserSettingsUpdated,
			Actor:    auditActorFromUser(e.Doer),
			Target:   audit.UserTarget(e.User.ID),
			Metadata: map[string]any{"changed_fields": e.ChangedFields},
		}
	})
	audit.RegisterEventForAudit(func(e *AdminUserPasswordResetSentEvent) *audit.Entry {
		return &audit.Entry{
			Action: audit.ActionAdminUserPasswordResetSent,
			Actor:  auditActorFromUser(e.Doer),
			Target: audit.UserTarget(e.User.ID),
		}
	})
	audit.RegisterEventForAudit(func(e *AdminUserDeletedEvent) *audit.Entry {
		return &audit.Entry{
			Action:   audit.ActionAdminUserDeleted,
			Actor:    auditActorFromUser(e.Doer),
			Target:   audit.UserTarget(e.User.ID),
			Metadata: map[string]any{"mode": e.Mode},
		}
	})
	audit.RegisterEventForAudit(func(e *AdminProjectOwnerChangedEvent) *audit.Entry {
		return &audit.Entry{
			Action: audit.ActionAdminProjectOwnerChanged,
			Actor:  auditActorFromUser(e.Doer),
			Target: audit.ProjectTarget(e.Project.ID),
			Metadata: map[string]any{
				"old_owner_id": e.OldOwnerID,
				"new_owner_id": e.NewOwnerID,
			},
		}
	})
	audit.RegisterEventForAudit(func(e *AdminUsersListedEvent) *audit.Entry {
		return &audit.Entry{
			Action: audit.ActionAdminUsersListed,
			Actor:  auditActorFromUser(e.Doer),
		}
	})
	audit.RegisterEventForAudit(func(e *AdminAccessDeniedEvent) *audit.Entry {
		return &audit.Entry{
			Action:  audit.ActionAdminAccessDenied,
			Actor:   auditActorFromUser(e.Doer),
			Outcome: audit.OutcomeFailure,
			Reason:  "not an instance admin",
			Metadata: map[string]any{
				"method": e.Method,
				"path":   e.Path,
			},
		}
	})
}

//////
// Ticket Events

// ensureTicketIdentifier fills in the identifier the simple ticket getters behind
// event payloads leave empty.
func ensureTicketIdentifier(s *xorm.Session, ticket *Ticket) error {
	if ticket == nil || ticket.Identifier != "" {
		return nil
	}

	project, err := GetProjectSimpleByID(s, ticket.ProjectID)
	if err != nil {
		return err
	}

	ticket.setIdentifier(project)
	return nil
}

func notifyMentionedUsers(sess *xorm.Session, ticket *Ticket, text string, n notifications.NotificationWithSubject) (users map[int64]*user.User, err error) {
	users, err = FindMentionedUsersInText(sess, text)
	if err != nil {
		return
	}

	if len(users) == 0 {
		return
	}

	log.Debugf("Processing %d mentioned users for text %d", len(users), n.SubjectID())

	var notified int
	for _, u := range users {
		can, _, err := (&Ticket{ID: ticket.ID}).CanRead(sess, u)
		if err != nil {
			return users, err
		}

		if !can {
			continue
		}

		// Don't notify a user if they were already notified
		dbn, err := notifications.GetNotificationsForNameAndUser(sess, u.ID, n.Name(), n.SubjectID())
		if err != nil {
			return users, err
		}

		if len(dbn) > 0 {
			continue
		}

		err = notifications.Notify(u, n, sess)
		if err != nil {
			return users, err
		}
		notified++
	}

	log.Debugf("Notified %d mentioned users for text %d", notified, n.SubjectID())

	return
}

// SendTicketCommentNotification  represents a listener
type SendTicketCommentNotification struct {
}

// Name defines the name for the SendTicketCommentNotification listener
func (s *SendTicketCommentNotification) Name() string {
	return "ticket.comment.notification.send"
}

// Handle is executed when the event SendTicketCommentNotification listens on is fired
func (s *SendTicketCommentNotification) Handle(msg *message.Message) (err error) {
	event := &TicketCommentCreatedEvent{}
	err = json.Unmarshal(msg.Payload, event)
	if err != nil {
		return err
	}

	sess := db.NewSession()
	defer sess.Close()

	project, err := GetProjectSimpleByID(sess, event.Ticket.ProjectID)
	if err != nil {
		return err
	}

	event.Ticket.setIdentifier(project)

	n := &TicketCommentNotification{
		Doer:      event.Doer,
		Ticket:    event.Ticket,
		Comment:   event.Comment,
		Mentioned: true,
		Project:   project,
	}
	mentionedUsers, err := notifyMentionedUsers(sess, event.Ticket, event.Comment.Comment, n)
	if err != nil {
		return err
	}

	// Authors of comments quoted via <blockquote data-comment-id="…"> are
	// treated as implicit mentions, sharing the same notification, dedup,
	// permission and subscription logic.
	quotedAuthors, err := findQuotedCommentAuthors(sess, event.Ticket.ID, event.Doer.ID, event.Comment.Comment)
	if err != nil {
		return err
	}
	for _, u := range quotedAuthors {
		if _, has := mentionedUsers[u.ID]; has {
			continue
		}

		can, _, err := (&Ticket{ID: event.Ticket.ID}).CanRead(sess, u)
		if err != nil {
			return err
		}
		if !can {
			continue
		}

		dbn, err := notifications.GetNotificationsForNameAndUser(sess, u.ID, n.Name(), n.SubjectID())
		if err != nil {
			return err
		}
		if len(dbn) > 0 {
			continue
		}

		err = notifications.Notify(u, n, sess)
		if err != nil {
			return err
		}

		if mentionedUsers == nil {
			mentionedUsers = make(map[int64]*user.User)
		}
		mentionedUsers[u.ID] = u
	}

	subscribers, err := GetSubscriptionsForEntity(sess, SubscriptionEntityTicket, event.Ticket.ID)
	if err != nil {
		return err
	}

	log.Debugf("Sending ticket comment notifications to %d subscribers for ticket %d", len(subscribers), event.Ticket.ID)

	for _, subscriber := range subscribers {
		if subscriber.UserID == event.Doer.ID {
			continue
		}

		if _, has := mentionedUsers[subscriber.UserID]; has {
			continue
		}

		n := &TicketCommentNotification{
			Doer:    event.Doer,
			Ticket:  event.Ticket,
			Comment: event.Comment,
			Project: project,
		}
		err = notifications.Notify(subscriber.User, n, sess)
		if err != nil {
			// Return so the event is retried: on SQLite the insert can hit
			// SQLITE_BUSY_SNAPSHOT when a sibling listener wrote first.
			_ = sess.Rollback()
			return err
		}
	}

	return sess.Commit()
}

// HandleTicketCommentEditMentions  represents a listener
type HandleTicketCommentEditMentions struct {
}

// Name defines the name for the HandleTicketCommentEditMentions listener
func (s *HandleTicketCommentEditMentions) Name() string {
	return "handle.ticket.comment.edit.mentions"
}

// Handle is executed when the event HandleTicketCommentEditMentions listens on is fired
func (s *HandleTicketCommentEditMentions) Handle(msg *message.Message) (err error) {
	event := &TicketCommentUpdatedEvent{}
	err = json.Unmarshal(msg.Payload, event)
	if err != nil {
		return err
	}

	if event.Ticket == nil || event.Comment == nil {
		return nil
	}

	sess := db.NewSession()
	defer sess.Close()

	project, err := GetProjectSimpleByID(sess, event.Ticket.ProjectID)
	if err != nil {
		return err
	}

	event.Ticket.setIdentifier(project)

	n := &TicketCommentNotification{
		Doer:      event.Doer,
		Ticket:    event.Ticket,
		Comment:   event.Comment,
		Mentioned: true,
		Project:   project,
	}
	_, err = notifyMentionedUsers(sess, event.Ticket, event.Comment.Comment, n)
	if err != nil {
		return err
	}
	return sess.Commit()
}

// SendTicketAssignedNotification  represents a listener
type SendTicketAssignedNotification struct {
}

// Name defines the name for the SendTicketAssignedNotification listener
func (s *SendTicketAssignedNotification) Name() string {
	return "ticket.assigned.notification.send"
}

// Handle is executed when the event SendTicketAssignedNotification listens on is fired
func (s *SendTicketAssignedNotification) Handle(msg *message.Message) (err error) {
	event := &TicketAssigneeCreatedEvent{}
	err = json.Unmarshal(msg.Payload, event)
	if err != nil {
		return err
	}

	sess := db.NewSession()
	defer sess.Close()

	subscribers, err := GetSubscriptionsForEntity(sess, SubscriptionEntityTicket, event.Ticket.ID)
	if err != nil {
		return err
	}

	log.Debugf("Sending ticket assigned notifications to %d subscribers for ticket %d", len(subscribers), event.Ticket.ID)

	ticket, err := GetTicketByIDSimple(sess, event.Ticket.ID)
	if err != nil {
		return err
	}

	project, err := GetProjectSimpleByID(sess, ticket.ProjectID)
	if err != nil {
		return err
	}

	ticket.setIdentifier(project)

	notifiedUsers := make(map[int64]bool)

	for _, subscriber := range subscribers {
		if subscriber.UserID == event.Doer.ID {
			continue
		}

		if notifiedUsers[subscriber.UserID] {
			// Users may be subscribed to the ticket and the project itself, which leads to double notifications
			continue
		}

		n := &TicketAssignedNotification{
			Doer:     event.Doer,
			Ticket:   &ticket,
			Assignee: event.Assignee,
			Target:   subscriber.User,
			Project:  project,
		}
		err = notifications.Notify(subscriber.User, n, sess)
		if err != nil {
			_ = sess.Rollback()
			return err
		}

		notifiedUsers[subscriber.UserID] = true
	}

	return sess.Commit()
}

// SendTicketCreatedNotification  represents a listener
type SendTicketCreatedNotification struct {
}

// Name defines the name for the SendTicketCreatedNotification listener
func (s *SendTicketCreatedNotification) Name() string {
	return "ticket.created.notification.send"
}

// Handle is executed when the event SendTicketCreatedNotification listens on is fired
func (s *SendTicketCreatedNotification) Handle(msg *message.Message) (err error) {
	event := &TicketCreatedEvent{}
	err = json.Unmarshal(msg.Payload, event)
	if err != nil {
		return err
	}

	if event.Ticket == nil {
		return nil
	}

	sess := db.NewSession()
	defer sess.Close()

	project, err := GetProjectSimpleByID(sess, event.Ticket.ProjectID)
	if err != nil {
		return err
	}

	event.Ticket.setIdentifier(project)

	// A ticket can only be subscribed to through its project at this point, but going
	// through the ticket resolves the whole project hierarchy for us.
	subscribers, err := GetSubscriptionsForEntity(sess, SubscriptionEntityTicket, event.Ticket.ID)
	if err != nil {
		return err
	}

	log.Debugf("Sending ticket created notifications to %d subscribers for ticket %d", len(subscribers), event.Ticket.ID)

	// HandleTicketCreateMentions notifies these separately for the same event
	mentioned, err := FindMentionedUsersInText(sess, event.Ticket.Description)
	if err != nil {
		return err
	}

	notifiedUsers := make(map[int64]bool)

	for _, subscriber := range subscribers {
		if subscriber.UserID == event.Doer.ID {
			continue
		}

		if notifiedUsers[subscriber.UserID] {
			continue
		}

		if _, has := mentioned[subscriber.UserID]; has {
			continue
		}

		n := &TicketCreatedNotification{
			Doer:    event.Doer,
			Ticket:  event.Ticket,
			Project: project,
		}
		err = notifications.Notify(subscriber.User, n, sess)
		if err != nil {
			// Return so the event is retried: on SQLite the insert can hit
			// SQLITE_BUSY_SNAPSHOT when a sibling listener wrote first.
			_ = sess.Rollback()
			return err
		}

		notifiedUsers[subscriber.UserID] = true
	}

	return sess.Commit()
}

// SendTicketDeletedNotification  represents a listener
type SendTicketDeletedNotification struct {
}

// Name defines the name for the SendTicketDeletedNotification listener
func (s *SendTicketDeletedNotification) Name() string {
	return "ticket.deleted.notification.send"
}

// Handle is executed when the event SendTicketDeletedNotification listens on is fired
func (s *SendTicketDeletedNotification) Handle(msg *message.Message) (err error) {
	event := &TicketDeletedEvent{}
	err = json.Unmarshal(msg.Payload, event)
	if err != nil {
		return err
	}

	sess := db.NewSession()
	defer sess.Close()

	subscribers, err := GetSubscriptionsForDeletedTicket(sess, event.Ticket)
	if err != nil {
		return err
	}

	if err := ensureTicketIdentifier(sess, event.Ticket); err != nil {
		return err
	}

	log.Debugf("Sending ticket deleted notifications to %d subscribers for ticket %d", len(subscribers), event.Ticket.ID)

	for _, subscriber := range subscribers {
		if subscriber.UserID == event.Doer.ID {
			continue
		}

		n := &TicketDeletedNotification{
			Doer:   event.Doer,
			Ticket: event.Ticket,
		}
		err = notifications.Notify(subscriber.User, n, sess)
		if err != nil {
			_ = sess.Rollback()
			return err
		}
	}

	return sess.Commit()
}

// HandleTicketCreateMentions  represents a listener
type HandleTicketCreateMentions struct {
}

// Name defines the name for the HandleTicketCreateMentions listener
func (s *HandleTicketCreateMentions) Name() string {
	return "ticket.created.mentions"
}

// Handle is executed when the event HandleTicketCreateMentions listens on is fired
func (s *HandleTicketCreateMentions) Handle(msg *message.Message) (err error) {
	event := &TicketCreatedEvent{}
	err = json.Unmarshal(msg.Payload, event)
	if err != nil {
		return err
	}

	if event.Ticket == nil {
		return nil
	}

	sess := db.NewSession()
	defer sess.Close()

	project, err := GetProjectSimpleByID(sess, event.Ticket.ProjectID)
	if err != nil {
		return err
	}

	event.Ticket.setIdentifier(project)

	n := &UserMentionedInTicketNotification{
		Ticket:  event.Ticket,
		Doer:    event.Doer,
		IsNew:   true,
		Project: project,
	}
	_, err = notifyMentionedUsers(sess, event.Ticket, event.Ticket.Description, n)
	if err != nil {
		return err
	}
	return sess.Commit()
}

// HandleTicketUpdatedMentions  represents a listener
type HandleTicketUpdatedMentions struct {
}

// Name defines the name for the HandleTicketUpdatedMentions listener
func (s *HandleTicketUpdatedMentions) Name() string {
	return "ticket.updated.mentions"
}

// Handle is executed when the event HandleTicketUpdatedMentions listens on is fired
func (s *HandleTicketUpdatedMentions) Handle(msg *message.Message) (err error) {
	event := &TicketUpdatedEvent{}
	err = json.Unmarshal(msg.Payload, event)
	if err != nil {
		return err
	}

	if event.Ticket == nil {
		return nil
	}

	sess := db.NewSession()
	defer sess.Close()

	project, err := GetProjectSimpleByID(sess, event.Ticket.ProjectID)
	if err != nil {
		return err
	}

	event.Ticket.setIdentifier(project)

	n := &UserMentionedInTicketNotification{
		Ticket:  event.Ticket,
		Doer:    event.Doer,
		IsNew:   false,
		Project: project,
	}

	_, err = notifyMentionedUsers(sess, event.Ticket, event.Ticket.Description, n)
	if err != nil {
		return err
	}
	return sess.Commit()
}

// HandleTicketUpdateLastUpdated  represents a listener
type HandleTicketUpdateLastUpdated struct {
}

// Name defines the name for the HandleTicketUpdateLastUpdated listener
func (s *HandleTicketUpdateLastUpdated) Name() string {
	return "handle.ticket.update.last.updated"
}

// Handle is executed when the event HandleTicketUpdateLastUpdated listens on is fired
func (s *HandleTicketUpdateLastUpdated) Handle(msg *message.Message) (err error) {
	// Using a map here allows us to plug this listener to all kinds of ticket events
	event := map[string]interface{}{}
	err = json.Unmarshal(msg.Payload, &event)
	if err != nil {
		return err
	}

	ticket, is := event["ticket"].(map[string]interface{})
	if !is {
		log.Errorf("Event payload does not contain ticket")
		return
	}

	ticketID, is := ticket["id"]
	if !is {
		log.Errorf("Event payload does not contain a valid ticket ID")
		return
	}

	var ticketIDInt int64
	switch v := ticketID.(type) {
	case int64:
		ticketIDInt = v
	case int:
		ticketIDInt = int64(v)
	case int32:
		ticketIDInt = int64(v)
	case float64:
		ticketIDInt = int64(v)
	case float32:
		ticketIDInt = int64(v)
	default:
		log.Errorf("Event payload does not contain a valid ticket ID")
		return
	}

	sess := db.NewSession()
	defer sess.Close()

	err = updateTicketLastUpdated(sess, &Ticket{ID: ticketIDInt})
	if err != nil {
		return err
	}

	// Also bump the project so the CalDAV ctag advances on changes to
	// ticket sub-entities (relations, comments, attachments, assignees).
	fullTicket, err := GetTicketByIDSimple(sess, ticketIDInt)
	if err != nil {
		if IsErrTicketDoesNotExist(err) {
			return sess.Commit()
		}
		return err
	}
	err = updateProjectLastUpdated(sess, &Project{ID: fullTicket.ProjectID})
	if err != nil {
		return err
	}

	return sess.Commit()
}

// UpdateTicketInSavedFilterViews  represents a listener
type UpdateTicketInSavedFilterViews struct {
}

// Name defines the name for the UpdateTicketInSavedFilterViews listener
func (l *UpdateTicketInSavedFilterViews) Name() string {
	return "ticket.set.saved.filter.views"
}

// Handle is executed when the event UpdateTicketInSavedFilterViews listens on is fired
func (l *UpdateTicketInSavedFilterViews) Handle(msg *message.Message) (err error) {
	event := &TicketUpdatedEvent{}
	err = json.Unmarshal(msg.Payload, event)
	if err != nil {
		return err
	}

	if event.Ticket == nil {
		return nil
	}

	return updateTicketsInSavedFilterViews([]*Ticket{event.Ticket})
}

// UpdateTicketsBatchInSavedFilterViews handles a whole creation batch in one pass, loading the saved filters only once.
type UpdateTicketsBatchInSavedFilterViews struct {
}

// Name defines the name for the UpdateTicketsBatchInSavedFilterViews listener
func (l *UpdateTicketsBatchInSavedFilterViews) Name() string {
	return "tickets.batch.set.saved.filter.views"
}

// Handle is executed when the event UpdateTicketsBatchInSavedFilterViews listens on is fired
func (l *UpdateTicketsBatchInSavedFilterViews) Handle(msg *message.Message) (err error) {
	event := &TicketsBatchCreatedEvent{}
	err = json.Unmarshal(msg.Payload, event)
	if err != nil {
		return err
	}

	if len(event.Tickets) == 0 {
		return nil
	}

	return updateTicketsInSavedFilterViews(event.Tickets)
}

// Only filters of users who can see the ticket's project can contain it; evaluating the rest is the O(users) cost this avoids.
func updateTicketsInSavedFilterViews(tickets []*Ticket) (err error) {
	s := db.NewSession()
	defer s.Close()

	var ticketsMissingProjectID []int64
	for _, ticket := range tickets {
		if ticket.ProjectID == 0 {
			ticketsMissingProjectID = append(ticketsMissingProjectID, ticket.ID)
		}
	}
	if len(ticketsMissingProjectID) > 0 {
		loaded := []*Ticket{}
		err = s.In("id", ticketsMissingProjectID).Cols("id", "project_id").Find(&loaded)
		if err != nil {
			return err
		}
		projectIDByTicketID := make(map[int64]int64, len(loaded))
		for _, t := range loaded {
			projectIDByTicketID[t.ID] = t.ProjectID
		}
		for _, ticket := range tickets {
			if pid, has := projectIDByTicketID[ticket.ID]; has {
				ticket.ProjectID = pid
			}
		}
	}

	accessByProject, userIDs, err := getProjectAccessForTickets(s, tickets)
	if err != nil || len(userIDs) == 0 {
		return err
	}

	filters, timezoneByOwner, err := getActiveSavedFiltersOwnedBy(s, userIDs)
	if err != nil || len(filters) == 0 {
		return err
	}

	kanbanFilterViews, err := getKanbanFilterViewsForFilters(s, filters)
	if err != nil || len(kanbanFilterViews) == 0 {
		return err
	}

	viewsByTicket, err := matchTicketsToFilterViews(s, tickets, filters, kanbanFilterViews, accessByProject, timezoneByOwner)
	if err != nil {
		return err
	}

	state, err := preloadFilterViewState(s, viewsByTicket)
	if err != nil {
		return err
	}

	// Locked once here: per-ticket locking inside the loop gives no global order.
	err = lockViewsForPositionUpdate(s, kanbanFilterViews)
	if err != nil {
		return fmt.Errorf("could not lock kanban filter views: %w", err)
	}

	for _, ticket := range tickets {
		err = addTicketToFilterViews(s, ticket, viewsByTicket[ticket.ID], state)
		if err != nil {
			return err
		}
	}

	return s.Commit()
}

///////
// Project Event Listeners

// SendProjectCreatedNotification  represents a listener
type SendProjectCreatedNotification struct {
}

// Name defines the name for the SendProjectCreatedNotification listener
func (s *SendProjectCreatedNotification) Name() string {
	return "send.project.created.notification"
}

// Handle is executed when the event SendProjectCreatedNotification listens on is fired
func (s *SendProjectCreatedNotification) Handle(msg *message.Message) (err error) {
	event := &ProjectCreatedEvent{}
	err = json.Unmarshal(msg.Payload, event)
	if err != nil {
		return err
	}

	sess := db.NewSession()
	defer sess.Close()

	subscribers, err := GetSubscriptionsForEntity(sess, SubscriptionEntityProject, event.Project.ID)
	if err != nil {
		return err
	}

	log.Debugf("Sending project created notifications to %d subscribers for project %d", len(subscribers), event.Project.ID)

	for _, subscriber := range subscribers {
		if subscriber.UserID == event.Doer.ID {
			continue
		}

		n := &ProjectCreatedNotification{
			Doer:    event.Doer,
			Project: event.Project,
		}
		err = notifications.Notify(subscriber.User, n, sess)
		if err != nil {
			_ = sess.Rollback()
			return err
		}
	}

	return sess.Commit()
}

// WebhookListener represents a listener
type WebhookListener struct {
	EventName string
}

// Name defines the name for the WebhookListener listener
func (wl *WebhookListener) Name() string {
	return "webhook.listener"
}

type WebhookPayload struct {
	EventName string      `json:"event_name"`
	Time      time.Time   `json:"time"`
	Data      interface{} `json:"data"`
}

// WebhookDeliveryListener delivers one webhook per message. It is the
// consumer for WebhookDeliveryEvent and owns the retry semantics: any
// error returned from Handle triggers the watermill retry middleware
// independently for this single delivery, with no effect on other
// webhooks on the same parent event.
type WebhookDeliveryListener struct{}

// Name defines the name for the WebhookDeliveryListener listener
func (wdl *WebhookDeliveryListener) Name() string {
	return "webhook.delivery.listener"
}

// Handle is executed when a WebhookDeliveryEvent is fired. It reloads the
// webhook from the database by id (so secrets, target_url, and basic auth
// credentials are always current) and performs the HTTP delivery.
//
// Special cases:
//   - If the webhook row no longer exists (deleted between fan-out and
//     delivery), Handle returns nil so the message is not retried.
//   - A nil payload is treated as data corruption / version skew and
//     returned as an error so the message is retried and eventually
//     parked in the poison queue rather than silently dropped.
//   - Any other error is returned so the watermill retry middleware
//     retries this delivery with exponential backoff, and eventually
//     parks it in the poison queue if all retries fail.
func (wdl *WebhookDeliveryListener) Handle(msg *message.Message) error {
	evt := &WebhookDeliveryEvent{}
	if err := json.Unmarshal(msg.Payload, evt); err != nil {
		return err
	}

	if evt.Payload == nil {
		return fmt.Errorf("webhook delivery event for webhook %d has no payload", evt.WebhookID)
	}

	s := db.NewSession()
	defer s.Close()

	webhook := &Webhook{}
	has, err := s.Where("id = ?", evt.WebhookID).Get(webhook)
	if err != nil {
		return err
	}
	if !has {
		log.Debugf("webhook %d no longer exists, skipping delivery of %s", evt.WebhookID, evt.Payload.EventName)
		return nil
	}

	if err := webhook.sendWebhookPayload(evt.Payload); err != nil {
		// A target that is down or rejects the payload is the user's to fix, so
		// don't report it — but still retry and eventually poison the message.
		msg.Metadata.Set(events.MetadaticketipErrorReporting, "true")
		return err
	}

	return nil
}

func getIDAsInt64(id interface{}) int64 {
	if id == nil {
		return 0
	}

	switch v := id.(type) {
	case int64:
		return v
	case float64:
		return int64(v)
	case float32:
		return int64(v)
	case int:
		return int64(v)
	case int32:
		return int64(v)
	case json.Number:
		if i, err := v.Int64(); err == nil {
			return i
		}
		if f, err := v.Float64(); err == nil {
			return int64(f)
		}
		return 0
	case string:
		if i, err := strconv.ParseInt(v, 10, 64); err == nil {
			return i
		}
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			return int64(f)
		}
		return 0
	default:
		return 0
	}
}

func getProjectIDFromAnyEvent(eventPayload map[string]interface{}) int64 {
	if ticket, has := eventPayload["ticket"]; has {
		t := ticket.(map[string]interface{})
		if projectID, has := t["project_id"]; has {
			return getIDAsInt64(projectID)
		}
	}

	if project, has := eventPayload["project"]; has {
		t := project.(map[string]interface{})
		if projectID, has := t["id"]; has {
			return getIDAsInt64(projectID)
		}
	}

	return 0
}

func getUserIDFromAnyEvent(eventPayload map[string]interface{}) int64 {
	if u, has := eventPayload["user"]; has {
		userMap, ok := u.(map[string]interface{})
		if !ok {
			return 0
		}
		if userID, has := userMap["id"]; has {
			return getIDAsInt64(userID)
		}
	}

	return 0
}

func reloadDoerInEvent(s *xorm.Session, event map[string]interface{}) (doerID int64, err error) {
	doer, has := event["doer"]
	if !has || doer == nil {
		return 0, nil
	}

	// doer can be null in incoming payloads, so guard the type assertion
	d, ok := doer.(map[string]interface{})
	if !ok {
		return 0, nil
	}

	rawDoerID, has := d["id"]
	if !has || rawDoerID == nil {
		return 0, nil
	}

	doerID = getIDAsInt64(rawDoerID)
	if doerID <= 0 {
		return 0, nil
	}

	fullDoer, err := user.GetUserByID(s, doerID)
	if err != nil && !user.IsErrUserDoesNotExist(err) {
		return 0, err
	}
	if err == nil {
		event["doer"] = fullDoer
	}

	return doerID, nil
}

func getTicketIDFromEvent(event map[string]interface{}) int64 {
	t, ok := event["ticket"].(map[string]interface{})
	if !ok {
		return 0
	}
	return getIDAsInt64(t["id"])
}

// The payload's project_id is not trusted for routing; a stored ticket's project wins.
func getProjectIDForEvent(s *xorm.Session, event map[string]interface{}) (int64, error) {
	if id := getTicketIDFromEvent(event); id > 0 {
		t, err := GetTicketByIDSimple(s, id)
		if err == nil {
			return t.ProjectID, nil
		}
		if !IsErrTicketDoesNotExist(err) {
			return 0, err
		}
	}
	return getProjectIDFromAnyEvent(event), nil
}

// Loads as the webhook creator since ReadOne never checks what relations, buckets and the subscription expose.
func reloadTicketInEvent(s *xorm.Session, event map[string]interface{}, creatorID int64) (canRead bool, err error) {
	id := getTicketIDFromEvent(event)
	if id <= 0 {
		return true, nil
	}

	creator := &user.User{ID: creatorID}
	fullTicket := Ticket{
		ID: id,
		Expand: []TicketCollectionExpandable{
			TicketCollectionExpandBuckets,
		},
	}
	canRead, _, err = fullTicket.CanRead(s, creator)
	if IsErrTicketDoesNotExist(err) || IsErrTicketIsInTrash(err) {
		// Already gone (ticket.deleted), keep the event's copy.
		return true, nil
	}
	if err != nil || !canRead {
		return false, err
	}

	err = fullTicket.ReadOne(s, creator)
	if err != nil {
		return false, err
	}
	event["ticket"] = fullTicket
	return true, nil
}

func reloadProjectInEvent(s *xorm.Session, event map[string]interface{}, projectID, doerID int64) error {
	_, has := event["project"]
	if !has || doerID == 0 {
		return nil
	}

	project, err := GetProjectSimpleByID(s, projectID)
	if err != nil {
		if IsErrProjectDoesNotExist(err) {
			return nil
		}
		return err
	}

	err = project.ReadOne(s, &user.User{ID: doerID})
	if err != nil && !IsErrProjectDoesNotExist(err) {
		return err
	}

	if err == nil {
		event["project"] = project
	}

	return nil
}

func reloadAssigneeInEvent(s *xorm.Session, event map[string]interface{}) error {
	assignee, has := event["assignee"]
	if !has || assignee == nil {
		return nil
	}

	a, ok := assignee.(map[string]interface{})
	if !ok {
		return nil
	}

	assigneeID := getIDAsInt64(a["id"])
	if assigneeID <= 0 {
		return nil
	}

	fullAssignee, err := user.GetUserByID(s, assigneeID)
	if err != nil && !user.IsErrUserDoesNotExist(err) {
		return err
	}
	if err == nil {
		event["assignee"] = fullAssignee
	}

	return nil
}

func reloadUserInEvent(s *xorm.Session, event map[string]interface{}) error {
	u, has := event["user"]
	if !has || u == nil {
		return nil
	}

	userMap, ok := u.(map[string]interface{})
	if !ok {
		return nil
	}

	userID := getIDAsInt64(userMap["id"])
	if userID <= 0 {
		return nil
	}

	fullUser, err := user.GetUserByID(s, userID)
	if err != nil && !user.IsErrUserDoesNotExist(err) {
		return err
	}
	if err == nil {
		event["user"] = fullUser
	}

	return nil
}

func reloadEventData(s *xorm.Session, event map[string]interface{}, projectID int64) (eventWithData map[string]interface{}, doerID int64, err error) {
	// Load event data again so that it is always populated in the webhook payload

	doerID, err = reloadDoerInEvent(s, event)
	if err != nil {
		return nil, 0, err
	}

	err = reloadProjectInEvent(s, event, projectID, doerID)
	if err != nil {
		return nil, doerID, err
	}

	err = reloadAssigneeInEvent(s, event)
	if err != nil {
		return nil, doerID, err
	}

	err = reloadUserInEvent(s, event)
	if err != nil {
		return nil, doerID, err
	}

	return event, doerID, nil
}

// Uses the closure table, not the parent walk, so a trashed tree's ancestors see project.deleted.
func webhookProjectIDs(s *xorm.Session, projectID int64) ([]int64, error) {
	ancestorIDs := []int64{}
	err := s.Table(&ProjectAncestor{}).
		Where(builder.Eq{"project_id": projectID}).
		Cols("ancestor_id").
		Find(&ancestorIDs)
	if err != nil {
		return nil, err
	}
	return append([]int64{projectID}, ancestorIDs...), nil
}

// popEventAncestorIDs removes the routing-only ancestor_ids of a purge event so it never reaches a payload.
func popEventAncestorIDs(event map[string]interface{}) []int64 {
	raw, _ := event["ancestor_ids"].([]interface{})
	delete(event, "ancestor_ids")
	ids := make([]int64, 0, len(raw))
	for _, id := range raw {
		ids = append(ids, getIDAsInt64(id))
	}
	return ids
}

// Nil once purged.
func getProjectIncludingTrash(s *xorm.Session, projectID int64) (*Project, error) {
	project, err := GetProjectSimpleByID(s, projectID)
	if IsErrProjectDoesNotExist(err) {
		project, err = getTrashedProject(s, projectID)
	}
	if IsErrProjectDoesNotExist(err) {
		return nil, nil
	}
	return project, err
}

// Skips webhooks whose creator is inactive or can no longer read the project.
// purgedAncestorIDs stands in for the closure rows a purge already deleted.
func projectWebhooksForEvent(s *xorm.Session, projectID int64, eventName string, purgedAncestorIDs []int64) ([]*Webhook, error) {
	matchingWebhooks := []*Webhook{}
	if projectID <= 0 {
		return matchingWebhooks, nil
	}

	projectIDs, err := webhookProjectIDs(s, projectID)
	if err != nil {
		return nil, err
	}
	projectIDs = append(projectIDs, purgedAncestorIDs...)

	ws := []*Webhook{}
	err = s.In("project_id", projectIDs).
		OrderBy("id ASC").
		Find(&ws)
	if err != nil {
		return nil, err
	}

	candidates := []*Webhook{}
	creatorIDs := []int64{}
	for _, w := range ws {
		if slices.Contains(w.Events, eventName) {
			candidates = append(candidates, w)
			creatorIDs = append(creatorIDs, w.CreatedByID)
		}
	}
	if len(candidates) == 0 {
		return matchingWebhooks, nil
	}
	creators, err := user.GetUsersByIDs(s, creatorIDs)
	if err != nil {
		return nil, err
	}

	project, err := getProjectIncludingTrash(s, projectID)
	if err != nil {
		return nil, err
	}

	for _, w := range candidates {
		creator, exists := creators[w.CreatedByID]
		if !exists || creator.Status != user.StatusActive {
			continue
		}
		checked := project
		if checked == nil {
			// Purged: check the ancestor the webhook is on instead.
			checked, err = getProjectIncludingTrash(s, w.ProjectID)
			if err != nil {
				return nil, err
			}
		}
		// Nil when the webhook's own project went in the same purge: nothing left to check against.
		if checked != nil {
			// Backstop for access lost without an explicit removal, e.g. by moving the project.
			canRead, err := webhookCreatorCanRead(s, checked, &user.User{ID: w.CreatedByID})
			if err != nil {
				return nil, err
			}
			if !canRead {
				continue
			}
		}
		matchingWebhooks = append(matchingWebhooks, w)
	}
	return matchingWebhooks, nil
}

func webhookCreatorCanRead(s *xorm.Session, project *Project, creator *user.User) (bool, error) {
	if !project.DeletedAt.IsZero() {
		_, _, err := getReadableTrashedProject(s, creator, project.ID)
		if IsErrProjectDoesNotExist(err) {
			return false, nil
		}
		return err == nil, err
	}
	canRead, _, err := project.CanRead(s, creator)
	return canRead, err
}

// Handle is executed when the event WebhookListener listens on is fired
func (wl *WebhookListener) Handle(msg *message.Message) (err error) {
	var event map[string]interface{}
	err = json.Unmarshal(msg.Payload, &event)
	if err != nil {
		return err
	}

	s := db.NewSession()
	defer s.Close()

	projectID, err := getProjectIDForEvent(s, event)
	if err != nil {
		return err
	}
	isUserDirected := IsUserDirectedEvent(wl.EventName)

	// For non-user-directed events, we need a project ID
	if projectID == 0 && !isUserDirected {
		log.Debugf("event %s does not contain a project id, not handling webhook", wl.EventName)
		return nil
	}

	matchingWebhooks, err := projectWebhooksForEvent(s, projectID, wl.EventName, popEventAncestorIDs(event))
	if err != nil {
		return err
	}

	// Look up user-level webhooks for user-directed events
	if isUserDirected {
		userID := getUserIDFromAnyEvent(event)
		if userID > 0 {
			userWebhooks := []*Webhook{}
			err = s.Where("user_id = ? AND (project_id IS NULL OR project_id = 0)", userID).
				OrderBy("id ASC").
				Find(&userWebhooks)
			if err != nil {
				return err
			}

			for _, w := range userWebhooks {
				for _, e := range w.Events {
					if e == wl.EventName {
						matchingWebhooks = append(matchingWebhooks, w)
						break
					}
				}
			}
		}
	}

	if len(matchingWebhooks) == 0 {
		log.Debugf("Did not find any webhook for the %s event, not sending", wl.EventName)
		return nil
	}

	var doerID int64
	event, doerID, err = reloadEventData(s, event, projectID)
	if err != nil {
		return err
	}

	now := time.Now()
	for _, webhook := range matchingWebhooks {
		// Clone the event map so each webhook gets its own, isolated payload.
		// Otherwise adding event["project"] for one webhook would leak into
		// payloads dispatched for later webhooks.
		perWebhookEvent := make(map[string]interface{}, len(event)+1)
		for k, v := range event {
			perWebhookEvent[k] = v
		}

		// Doer-less events (reminders, overdue) carry a server-built ticket and were never reloaded.
		if doerID != 0 {
			canRead, err := reloadTicketInEvent(s, perWebhookEvent, webhook.CreatedByID)
			if err != nil {
				log.Errorf("Could not load ticket for webhook %d: %s", webhook.ID, err)
				continue
			}
			if !canRead {
				continue
			}
		}

		if _, has := perWebhookEvent["project"]; !has && webhook.ProjectID > 0 {
			project, err := GetProjectSimpleByID(s, webhook.ProjectID)
			if err != nil && !IsErrProjectDoesNotExist(err) {
				log.Errorf("Could not load project for webhook %d: %s", webhook.ID, err)
			}
			if project != nil {
				err = project.ReadOne(s, &user.User{ID: doerID})
				if err != nil && !IsErrProjectDoesNotExist(err) {
					log.Errorf("Could not load project for webhook %d: %s", webhook.ID, err)
				}
				if err == nil {
					perWebhookEvent["project"] = project
				}
			}
		}

		dispatchErr := events.Dispatch(&WebhookDeliveryEvent{
			WebhookID: webhook.ID,
			Payload: &WebhookPayload{
				EventName: wl.EventName,
				Time:      now,
				Data:      perWebhookEvent,
			},
		})
		if dispatchErr != nil {
			// A dispatch failure here means the in-process event bus is broken —
			// there is nothing useful to retry per-webhook and we do not want
			// to fail the parent message (which would re-fan-out and duplicate
			// any deliveries that did succeed). Log and move on.
			log.Errorf("Could not dispatch webhook.delivery for webhook %d: %s", webhook.ID, dispatchErr)
		}
	}

	return nil
}

///////
// Team Events

// SendTeamMemberAddedNotification  represents a listener
type SendTeamMemberAddedNotification struct {
}

// Name defines the name for the SendTeamMemberAddedNotification listener
func (s *SendTeamMemberAddedNotification) Name() string {
	return "team.member.added.notification"
}

// Handle is executed when the event SendTeamMemberAddedNotification listens on is fired
func (s *SendTeamMemberAddedNotification) Handle(msg *message.Message) (err error) {
	event := &TeamMemberAddedEvent{}
	err = json.Unmarshal(msg.Payload, event)
	if err != nil {
		return err
	}

	// Don't notify the user themselves
	if event.Doer.ID == event.Member.ID {
		return nil
	}

	return notifications.Notify(event.Member, &TeamMemberAddedNotification{
		Member: event.Member,
		Doer:   event.Doer,
		Team:   event.Team,
	})
}

// HandleUserDataExport  represents a listener
type HandleUserDataExport struct {
}

// Name defines the name for the HandleUserDataExport listener
func (s *HandleUserDataExport) Name() string {
	return "handle.user.data.export"
}

// Handle is executed when the event HandleUserDataExport listens on is fired
func (s *HandleUserDataExport) Handle(msg *message.Message) (err error) {
	event := &UserDataExportRequestedEvent{}
	err = json.Unmarshal(msg.Payload, event)
	if err != nil {
		return err
	}

	log.Debugf("Starting to export user data for user %d...", event.User.ID)

	sess := db.NewSession()
	defer sess.Close()

	previousExportFileID, err := ExportUserData(sess, event.User)
	if err != nil {
		_ = sess.Rollback()
		return
	}

	log.Debugf("Done exporting user data for user %d...", event.User.ID)

	err = sess.Commit()
	if err != nil {
		return err
	}

	deleteFileInNewSession(previousExportFileID)
	return nil
}

type MarkTicketUnreadOnComment struct {
}

func (s *MarkTicketUnreadOnComment) Name() string {
	return "ticket.comment.mark.unread"
}

func (s *MarkTicketUnreadOnComment) Handle(msg *message.Message) (err error) {
	event := &TicketCommentCreatedEvent{}
	err = json.Unmarshal(msg.Payload, event)
	if err != nil {
		return err
	}

	sess := db.NewSession()
	defer sess.Close()

	project, err := GetProjectSimpleByID(sess, event.Ticket.ProjectID)
	if err != nil {
		_ = sess.Rollback()
		return err
	}

	users, err := ListUsersFromProject(sess, project, event.Doer, "")
	if err != nil {
		_ = sess.Rollback()
		return err
	}

	// Get existing unread statuses for this ticket
	existingUnreadStatuses := []*TicketUnreadStatus{}
	err = sess.
		Where("ticket_id = ?", event.Ticket.ID).
		Find(&existingUnreadStatuses)
	if err != nil {
		_ = sess.Rollback()
		return err
	}

	// Create a set of existing user IDs for quick lookup
	existingUserIDs := make(map[int64]bool)
	for _, status := range existingUnreadStatuses {
		existingUserIDs[status.UserID] = true
	}

	// Build list of new unread statuses
	unreadStatuses := []*TicketUnreadStatus{}
	for _, u := range users {
		// Skip the comment author and users who already have unread status
		if u.ID == event.Doer.ID || existingUserIDs[u.ID] {
			continue
		}
		unreadStatuses = append(unreadStatuses, &TicketUnreadStatus{
			TicketID: event.Ticket.ID,
			UserID:   u.ID,
		})
	}

	// Bulk insert new unread statuses
	if len(unreadStatuses) > 0 {
		_, err = sess.Insert(&unreadStatuses)
		if err != nil {
			_ = sess.Rollback()
			return err
		}
	}

	return sess.Commit()
}

// RevokeSessionsOnAccountLock deletes all sessions of a locked account.
type RevokeSessionsOnAccountLock struct {
}

// Name defines the name for the RevokeSessionsOnAccountLock listener
func (s *RevokeSessionsOnAccountLock) Name() string {
	return "user.account.locked.revoke.sessions"
}

// Handle is executed when the event RevokeSessionsOnAccountLock listens on is fired
func (s *RevokeSessionsOnAccountLock) Handle(msg *message.Message) (err error) {
	event := &user.AccountLockedEvent{}
	err = json.Unmarshal(msg.Payload, event)
	if err != nil {
		return err
	}

	sess := db.NewSession()
	defer sess.Close()
	defer events.CleanupPending(sess)

	if err := DeleteAllUserSessions(sess, event.UserID); err != nil {
		_ = sess.Rollback()
		return err
	}
	if err := sess.Commit(); err != nil {
		return err
	}
	events.DispatchPending(msg.Context(), sess)
	return nil
}
