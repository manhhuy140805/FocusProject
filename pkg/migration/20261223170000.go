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

package migration

import (
	"fmt"
	"strings"

	"code.vikunja.io/api/pkg/config"

	"src.techknowlogick.com/xormigrate"
	"xorm.io/xorm"
)

type ticketTableRename20261223170000 struct {
	old string
	new string
}

func ticketTableRenames20261223170000() []ticketTableRename20261223170000 {
	return []ticketTableRename20261223170000{
		{"label_tasks", "label_tickets"},
		{"project_task_counters", "project_ticket_counters"},
		{"task_assignees", "ticket_assignees"},
		{"task_attachments", "ticket_attachments"},
		{"task_buckets", "ticket_buckets"},
		{"task_comments", "ticket_comments"},
		{"task_index_aliases", "ticket_index_aliases"},
		{"task_positions", "ticket_positions"},
		{"task_relations", "ticket_relations"},
		{"task_reminders", "ticket_reminders"},
		{"task_unread_statuses", "ticket_unread_statuses"},
		{"tasks", "tickets"},
	}
}

type ticketColumnRename20261223170000 struct {
	table string
	old   string
	new   string
}

func ticketColumnRenames20261223170000() []ticketColumnRename20261223170000 {
	return []ticketColumnRename20261223170000{
		{"label_tickets", "task_id", "ticket_id"},
		{"ticket_assignees", "task_id", "ticket_id"},
		{"ticket_attachments", "task_id", "ticket_id"},
		{"ticket_buckets", "task_id", "ticket_id"},
		{"ticket_comments", "task_id", "ticket_id"},
		{"ticket_index_aliases", "task_id", "ticket_id"},
		{"ticket_positions", "task_id", "ticket_id"},
		{"ticket_relations", "task_id", "ticket_id"},
		{"ticket_relations", "other_task_id", "other_ticket_id"},
		{"ticket_reminders", "task_id", "ticket_id"},
		{"ticket_unread_statuses", "task_id", "ticket_id"},
		{"time_entries", "task_id", "ticket_id"},
		{"users", "overdue_tasks_reminders_enabled", "overdue_tickets_reminders_enabled"},
		{"users", "overdue_tasks_reminders_time", "overdue_tickets_reminders_time"},
	}
}

type ticketIndexRename20261223170000 struct {
	table string
	old   string
	new   string
}

func ticketIndexRenames20261223170000() []ticketIndexRename20261223170000 {
	return []ticketIndexRename20261223170000{
		{"label_tickets", "IDX_label_tasks_label_id", "IDX_label_tickets_label_id"},
		{"label_tickets", "IDX_label_tasks_task_id", "IDX_label_tickets_ticket_id"},
		{"ticket_assignees", "IDX_task_assignees_task_id", "IDX_ticket_assignees_ticket_id"},
		{"ticket_assignees", "IDX_task_assignees_user_id", "IDX_ticket_assignees_user_id"},
		{"ticket_attachments", "IDX_task_attachments_file_id", "IDX_ticket_attachments_file_id"},
		{"ticket_buckets", "IDX_task_buckets_bucket_id", "IDX_ticket_buckets_bucket_id"},
		{"ticket_buckets", "IDX_task_buckets_project_view_id", "IDX_ticket_buckets_project_view_id"},
		{"ticket_buckets", "IDX_task_buckets_task_id", "IDX_ticket_buckets_ticket_id"},
		{"ticket_comments", "IDX_task_comments_task_id", "IDX_ticket_comments_ticket_id"},
		{"ticket_index_aliases", "IDX_task_index_aliases_task_id", "IDX_ticket_index_aliases_ticket_id"},
		{"ticket_positions", "IDX_task_positions_project_view_id", "IDX_ticket_positions_project_view_id"},
		{"ticket_positions", "IDX_task_positions_task_id", "IDX_ticket_positions_ticket_id"},
		{"ticket_positions", "IDX_task_positions_view_position", "IDX_ticket_positions_view_position"},
		{"ticket_relations", "IDX_task_relations_other_task_kind", "IDX_ticket_relations_other_ticket_kind"},
		{"ticket_reminders", "IDX_task_reminders_reminder", "IDX_ticket_reminders_reminder"},
		{"ticket_reminders", "IDX_task_reminders_task_id", "IDX_ticket_reminders_ticket_id"},
		{"tickets", "IDX_tasks_deleted_at", "IDX_tickets_deleted_at"},
		{"tickets", "IDX_tasks_done", "IDX_tickets_done"},
		{"tickets", "IDX_tasks_done_at", "IDX_tickets_done_at"},
		{"tickets", "IDX_tasks_due_date", "IDX_tickets_due_date"},
		{"tickets", "IDX_tasks_end_date", "IDX_tickets_end_date"},
		{"tickets", "IDX_tasks_project_done_due_date", "IDX_tickets_project_done_due_date"},
		{"tickets", "IDX_tasks_project_id", "IDX_tickets_project_id"},
		{"tickets", "IDX_tasks_repeat_after", "IDX_tickets_repeat_after"},
		{"tickets", "IDX_tasks_start_date", "IDX_tickets_start_date"},
		{"time_entries", "IDX_time_entries_task_id", "IDX_time_entries_ticket_id"},
		{"users", "IDX_users_overdue_tasks_reminders_enabled", "IDX_users_overdue_tickets_reminders_enabled"},
		{"label_tickets", "UQE_label_tasks_id", "UQE_label_tickets_id"},
		{"ticket_assignees", "UQE_task_assignees_id", "UQE_ticket_assignees_id"},
		{"ticket_attachments", "UQE_task_attachments_id", "UQE_ticket_attachments_id"},
		{"ticket_buckets", "UQE_task_buckets_task_view", "UQE_ticket_buckets_ticket_view"},
		{"ticket_comments", "UQE_task_comments_id", "UQE_ticket_comments_id"},
		{"ticket_index_aliases", "UQE_task_index_aliases_task_index_alias", "UQE_ticket_index_aliases_ticket_index_alias"},
		{"ticket_positions", "UQE_task_positions_task_view", "UQE_ticket_positions_ticket_view"},
		{"ticket_relations", "UQE_task_relations_id", "UQE_ticket_relations_id"},
		{"ticket_reminders", "UQE_task_reminders_id", "UQE_ticket_reminders_id"},
		{"ticket_unread_statuses", "UQE_task_unread_statuses_task_user", "UQE_ticket_unread_statuses_ticket_user"},
		{"tickets", "UQE_tasks_id", "UQE_tickets_id"},
		{"tickets", "UQE_tasks_tasks_project_index", "UQE_tickets_tickets_project_index"},
	}
}

func ticketTableExists20261223170000(x *xorm.Engine, table string) (bool, error) {
	switch config.DatabaseType.GetString() {
	case "sqlite":
		rows, err := x.Query("SELECT name FROM sqlite_master WHERE type = 'table' AND name = ?", table)
		if err != nil {
			return false, err
		}
		return len(rows) > 0, nil
	case "mysql":
		rows, err := x.Query("SELECT TABLE_NAME FROM information_schema.tables WHERE table_schema = DATABASE() AND table_name = ?", table)
		if err != nil {
			return false, err
		}
		return len(rows) > 0, nil
	case "postgres":
		rows, err := x.Query("SELECT table_name FROM information_schema.tables WHERE table_schema = current_schema() AND table_name = ?", table)
		if err != nil {
			return false, err
		}
		return len(rows) > 0, nil
	default:
		return false, fmt.Errorf("unknown database type %q", config.DatabaseType.GetString())
	}
}

func ticketIndexExists20261223170000(x *xorm.Engine, table, index string) (bool, error) {
	switch config.DatabaseType.GetString() {
	case "sqlite":
		rows, err := x.Query("SELECT name FROM sqlite_master WHERE type = 'index' AND name = ?", index)
		if err != nil {
			return false, err
		}
		return len(rows) > 0, nil
	case "mysql":
		rows, err := x.Query("SELECT INDEX_NAME FROM information_schema.statistics WHERE table_schema = DATABASE() AND table_name = ? AND index_name = ?", table, index)
		if err != nil {
			return false, err
		}
		return len(rows) > 0, nil
	case "postgres":
		rows, err := x.Query("SELECT indexname FROM pg_indexes WHERE schemaname = current_schema() AND indexname = ?", index)
		if err != nil {
			return false, err
		}
		return len(rows) > 0, nil
	default:
		return false, fmt.Errorf("unknown database type %q", config.DatabaseType.GetString())
	}
}

func renameTicketTable20261223170000(x *xorm.Engine, oldName, newName string) error {
	oldExists, err := ticketTableExists20261223170000(x, oldName)
	if err != nil {
		return err
	}
	if !oldExists {
		return nil
	}
	newExists, err := ticketTableExists20261223170000(x, newName)
	if err != nil {
		return err
	}
	if newExists {
		return nil
	}
	switch config.DatabaseType.GetString() {
	case "sqlite":
		_, err = x.Exec("ALTER TABLE `" + oldName + "` RENAME TO `" + newName + "`")
	case "mysql":
		_, err = x.Exec("RENAME TABLE `" + oldName + "` TO `" + newName + "`")
	case "postgres":
		_, err = x.Exec("ALTER TABLE \"" + oldName + "\" RENAME TO \"" + newName + "\"")
	default:
		return fmt.Errorf("unknown database type %q", config.DatabaseType.GetString())
	}
	return err
}

func renameTicketColumn20261223170000(x *xorm.Engine, table, oldColumn, newColumn string) error {
	exists, err := columnExists(x, table, oldColumn)
	if err != nil {
		return err
	}
	if !exists {
		return nil
	}
	newExists, err := columnExists(x, table, newColumn)
	if err != nil {
		return err
	}
	if newExists {
		return nil
	}

	switch config.DatabaseType.GetString() {
	case "sqlite", "postgres":
		return renameColumn(x, table, oldColumn, newColumn)
	case "mysql":
		// MySQL 8 supports RENAME COLUMN directly; older MariaDB (10.2) does not,
		// so fall back to CHANGE with the column definition read from information_schema.
		if _, err := x.Exec("ALTER TABLE `" + table + "` RENAME COLUMN `" + oldColumn + "` TO `" + newColumn + "`"); err == nil {
			return nil
		}
		return renameTicketColumnMySQL20261223170000(x, table, oldColumn, newColumn)
	default:
		return fmt.Errorf("unknown database type %q", config.DatabaseType.GetString())
	}
}

func renameTicketColumnMySQL20261223170000(x *xorm.Engine, table, oldColumn, newColumn string) error {
	rows, err := x.Query("SELECT COLUMN_TYPE, IS_NULLABLE, COLUMN_DEFAULT, EXTRA, COLUMN_COMMENT FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = ? AND column_name = ?", table, oldColumn)
	if err != nil {
		return err
	}
	if len(rows) == 0 {
		return nil
	}
	row := rows[0]
	str := func(v interface{}) string {
		if v == nil {
			return ""
		}
		return fmt.Sprintf("%s", v)
	}
	definition := "`" + oldColumn + "` `" + newColumn + "` " + str(row["COLUMN_TYPE"])
	if strings.EqualFold(str(row["IS_NULLABLE"]), "NO") {
		definition += " NOT NULL"
	} else {
		definition += " NULL"
	}
	if def := row["COLUMN_DEFAULT"]; def != nil {
		defaultValue := str(def)
		extra := strings.ToLower(str(row["EXTRA"]))
		if strings.Contains(extra, "default_generated") || strings.EqualFold(defaultValue, "current_timestamp") {
			definition += " DEFAULT " + defaultValue
		} else {
			escaped := strings.ReplaceAll(defaultValue, "\\", "\\\\")
			escaped = strings.ReplaceAll(escaped, "'", "''")
			definition += " DEFAULT '" + escaped + "'"
		}
	}
	if extra := str(row["EXTRA"]); extra != "" {
		definition += " " + extra
	}
	if comment := str(row["COLUMN_COMMENT"]); comment != "" {
		definition += " COMMENT '" + strings.ReplaceAll(comment, "'", "''") + "'"
	}
	_, err = x.Exec("ALTER TABLE `" + table + "` CHANGE " + definition)
	return err
}

func renameTicketIndex20261223170000(x *xorm.Engine, table, oldIndex, newIndex string) error {
	exists, err := ticketIndexExists20261223170000(x, table, oldIndex)
	if err != nil {
		return err
	}
	if !exists {
		return nil
	}
	newExists, err := ticketIndexExists20261223170000(x, table, newIndex)
	if err != nil {
		return err
	}
	if newExists {
		return nil
	}

	switch config.DatabaseType.GetString() {
	case "sqlite":
		rows, err := x.Query("SELECT sql FROM sqlite_master WHERE type = 'index' AND name = ?", oldIndex)
		if err != nil {
			return err
		}
		if len(rows) == 0 || rows[0]["sql"] == nil {
			return nil
		}
		statement := string(rows[0]["sql"])
		if _, err := x.Exec("DROP INDEX `" + oldIndex + "`"); err != nil {
			return err
		}
		renamed := strings.Replace(statement, oldIndex, newIndex, 1)
		_, err = x.Exec(renamed)
		return err
	case "postgres":
		if _, err := x.Exec("ALTER INDEX \"" + oldIndex + "\" RENAME TO \"" + newIndex + "\""); err == nil {
			return nil
		}
		// Unique constraints are backed by an index and must be renamed as a constraint.
		_, err := x.Exec("ALTER TABLE \"" + table + "\" RENAME CONSTRAINT \"" + oldIndex + "\" TO \"" + newIndex + "\"")
		return err
	case "mysql":
		if _, err := x.Exec("ALTER TABLE `" + table + "` RENAME INDEX `" + oldIndex + "` TO `" + newIndex + "`"); err == nil {
			return nil
		}
		return renameTicketIndexMySQL20261223170000(x, table, oldIndex, newIndex)
	default:
		return fmt.Errorf("unknown database type %q", config.DatabaseType.GetString())
	}
}

func renameTicketIndexMySQL20261223170000(x *xorm.Engine, table, oldIndex, newIndex string) error {
	rows, err := x.Query("SHOW INDEX FROM `" + table + "`")
	if err != nil {
		return err
	}
	columns := make([]string, 0, 4)
	unique := false
	for _, row := range rows {
		if string(row["Key_name"]) != oldIndex {
			continue
		}
		col := "`" + string(row["Column_name"]) + "`"
		if subPart := row["Sub_part"]; len(subPart) > 0 {
			col += "(" + string(subPart) + ")"
		}
		columns = append(columns, col)
		if string(row["Non_unique"]) == "0" {
			unique = true
		}
	}
	if len(columns) == 0 {
		return nil
	}
	if _, err := x.Exec("DROP INDEX `" + oldIndex + "` ON `" + table + "`"); err != nil {
		return err
	}
	kind := "INDEX"
	if unique {
		kind = "UNIQUE INDEX"
	}
	_, err = x.Exec("CREATE " + kind + " `" + newIndex + "` ON `" + table + "` (" + strings.Join(columns, ", ") + ")")
	return err
}

type apiTokenPermissions20261223170000 struct {
	ID          int64               `xorm:"pk autoincr"`
	Permissions map[string][]string `xorm:"json not null"`
}

func (apiTokenPermissions20261223170000) TableName() string {
	return "api_tokens"
}

type webhookEvents20261223170000 struct {
	ID     int64    `xorm:"pk autoincr"`
	Events []string `xorm:"json not null"`
}

func (webhookEvents20261223170000) TableName() string {
	return "webhooks"
}

func renameTaskToTicketString20261223170000(s string) string {
	return strings.ReplaceAll(strings.ReplaceAll(s, "task", "ticket"), "Task", "Ticket")
}

func migrateAPITokenPermissions20261223170000(tx *xorm.Engine) error {
	tokens := []*apiTokenPermissions20261223170000{}
	if err := tx.Find(&tokens); err != nil {
		return err
	}
	for _, token := range tokens {
		renamed := make(map[string][]string, len(token.Permissions))
		changed := false
		for group, perms := range token.Permissions {
			newGroup := renameTaskToTicketString20261223170000(group)
			if newGroup != group {
				changed = true
			}
			next := make([]string, 0, len(perms))
			for _, perm := range perms {
				newPerm := renameTaskToTicketString20261223170000(perm)
				if newPerm != perm {
					changed = true
				}
				next = append(next, newPerm)
			}
			renamed[newGroup] = append(renamed[newGroup], next...)
		}
		if !changed {
			continue
		}
		token.Permissions = renamed
		if _, err := tx.ID(token.ID).Cols("permissions").Update(token); err != nil {
			return err
		}
	}
	return nil
}

func migrateWebhookEvents20261223170000(tx *xorm.Engine) error {
	webhooks := []*webhookEvents20261223170000{}
	if err := tx.Find(&webhooks); err != nil {
		return err
	}
	for _, webhook := range webhooks {
		changed := false
		for i, event := range webhook.Events {
			renamed := renameTaskToTicketString20261223170000(event)
			if renamed != event {
				webhook.Events[i] = renamed
				changed = true
			}
		}
		if !changed {
			continue
		}
		if _, err := tx.ID(webhook.ID).Cols("events").Update(webhook); err != nil {
			return err
		}
	}
	return nil
}

func migrateNotificationPayloads20261223170000(tx *xorm.Engine) error {
	if _, err := tx.Exec("UPDATE notifications SET name = REPLACE(name, 'task.', 'ticket.') WHERE name LIKE 'task.%'"); err != nil {
		return err
	}

	const keyOld = "\"task\":"
	const keyNew = "\"ticket\":"
	const likeOld = "%\"task\":%"
	switch config.DatabaseType.GetString() {
	case "sqlite":
		_, err := tx.Exec("UPDATE notifications SET notification = REPLACE(notification, ?, ?) WHERE notification LIKE ?", keyOld, keyNew, likeOld)
		return err
	case "mysql":
		_, err := tx.Exec("UPDATE notifications SET notification = REPLACE(CAST(notification AS CHAR), ?, ?) WHERE CAST(notification AS CHAR) LIKE ?", keyOld, keyNew, likeOld)
		return err
	case "postgres":
		rows, err := tx.Query("SELECT data_type FROM information_schema.columns WHERE table_schema = current_schema() AND table_name = 'notifications' AND column_name = 'notification'")
		if err != nil {
			return err
		}
		dataType := "text"
		if len(rows) > 0 {
			dataType = string(rows[0]["data_type"])
		}
		const cast = "CAST(notification AS TEXT)"
		target := "REPLACE(" + cast + ", ?, ?)"
		switch dataType {
		case "json":
			target = "CAST(REPLACE(" + cast + ", ?, ?) AS JSON)"
		case "jsonb":
			target = "CAST(REPLACE(" + cast + ", ?, ?) AS JSONB)"
		}
		_, err = tx.Exec("UPDATE notifications SET notification = "+target+" WHERE "+cast+" LIKE ?", keyOld, keyNew, likeOld)
		return err
	default:
		return fmt.Errorf("unknown database type %q", config.DatabaseType.GetString())
	}
}
func migrateTaskToTicket20261223170000(tx *xorm.Engine) error {
	for _, rename := range ticketTableRenames20261223170000() {
		if err := renameTicketTable20261223170000(tx, rename.old, rename.new); err != nil {
			return err
		}
	}
	for _, rename := range ticketColumnRenames20261223170000() {
		if err := renameTicketColumn20261223170000(tx, rename.table, rename.old, rename.new); err != nil {
			return err
		}
	}
	for _, rename := range ticketIndexRenames20261223170000() {
		if err := renameTicketIndex20261223170000(tx, rename.table, rename.old, rename.new); err != nil {
			return err
		}
	}

	exists, err := ticketTableExists20261223170000(tx, "ticket_relations")
	if err != nil {
		return err
	}
	if exists {
		if _, err := tx.Exec("UPDATE ticket_relations SET relation_kind = 'subticket' WHERE relation_kind = 'subtask'"); err != nil {
			return err
		}
		if _, err := tx.Exec("UPDATE ticket_relations SET relation_kind = 'parentticket' WHERE relation_kind = 'parenttask'"); err != nil {
			return err
		}
	}

	if err := migrateAPITokenPermissions20261223170000(tx); err != nil {
		return err
	}
	if err := migrateWebhookEvents20261223170000(tx); err != nil {
		return err
	}
	return migrateNotificationPayloads20261223170000(tx)
}

func init() {
	migrations = append(migrations, &xormigrate.Migration{
		ID:          "20261223170000",
		Description: "Rename tasks to tickets (tables, columns, indexes and stored values)",
		Migrate:     migrateTaskToTicket20261223170000,
		Rollback: func(_ *xorm.Engine) error {
			return nil
		},
	})
}
