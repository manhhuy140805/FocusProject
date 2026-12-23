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
	"testing"

	"code.vikunja.io/api/pkg/db"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"xorm.io/xorm/schemas"
)

func TestMigrateTaskToTicket20261223170000(t *testing.T) {
	x, err := db.CreateTestEngine()
	require.NoError(t, err)
	if x.Dialect().URI().DBType != schemas.SQLITE {
		t.Skip("creates legacy sqlite tables directly to exercise the upgrade path")
	}

	cleanupTables := []string{
		"tasks", "tickets", "task_assignees", "ticket_assignees",
		"task_relations", "ticket_relations", "notifications", "api_tokens", "webhooks",
	}
	t.Cleanup(func() {
		for _, table := range cleanupTables {
			_, err := x.Exec("DROP TABLE IF EXISTS `" + table + "`")
			require.NoError(t, err)
		}
	})
	for _, table := range cleanupTables {
		_, err := x.Exec("DROP TABLE IF EXISTS `" + table + "`")
		require.NoError(t, err)
	}

	statements := []string{
		"CREATE TABLE `tasks` (`id` INTEGER PRIMARY KEY AUTOINCREMENT NOT NULL, `title` TEXT NOT NULL)",
		"INSERT INTO `tasks` (`id`, `title`) VALUES (1, 'first ticket')",
		"CREATE TABLE `task_assignees` (`id` INTEGER PRIMARY KEY AUTOINCREMENT NOT NULL, `task_id` INTEGER NOT NULL, `user_id` INTEGER NOT NULL)",
		"CREATE INDEX `IDX_task_assignees_task_id` ON `task_assignees` (`task_id`)",
		"INSERT INTO `task_assignees` (`id`, `task_id`, `user_id`) VALUES (1, 1, 7)",
		"CREATE TABLE `task_relations` (`id` INTEGER PRIMARY KEY AUTOINCREMENT NOT NULL, `task_id` INTEGER NOT NULL, `other_task_id` INTEGER NOT NULL, `relation_kind` TEXT NOT NULL)",
		"INSERT INTO `task_relations` (`id`, `task_id`, `other_task_id`, `relation_kind`) VALUES (1, 1, 2, 'subtask'), (2, 2, 1, 'parenttask'), (3, 1, 3, 'related')",
		"CREATE TABLE `notifications` (`id` INTEGER PRIMARY KEY AUTOINCREMENT NOT NULL, `name` TEXT NOT NULL, `notification` TEXT NOT NULL)",
		"INSERT INTO `notifications` (`id`, `name`, `notification`) VALUES (1, 'task.comment', '{\"task\":{\"id\":1},\"doer\":{\"id\":2}}')",
		"CREATE TABLE `api_tokens` (`id` INTEGER PRIMARY KEY AUTOINCREMENT NOT NULL, `permissions` TEXT NOT NULL)",
		"INSERT INTO `api_tokens` (`id`, `permissions`) VALUES (1, '{\"tasks\":[\"read_all\",\"update\"],\"tasks_labels\":[\"update\"],\"projects\":[\"views_buckets_tasks\"]}')",
		"CREATE TABLE `webhooks` (`id` INTEGER PRIMARY KEY AUTOINCREMENT NOT NULL, `events` TEXT NOT NULL)",
		"INSERT INTO `webhooks` (`id`, `events`) VALUES (1, '[\"task.created\",\"tasks.batch.created\",\"project.created\"]')",
	}
	for _, statement := range statements {
		_, err := x.Exec(statement)
		require.NoError(t, err, statement)
	}

	require.NoError(t, migrateTaskToTicket20261223170000(x))

	// Idempotent: running again on the migrated schema must not fail.
	require.NoError(t, migrateTaskToTicket20261223170000(x))

	tables := []string{}
	require.NoError(t, x.SQL("SELECT name FROM sqlite_master WHERE type = 'table' AND name IN ('tasks', 'tickets')").Find(&tables))
	assert.Equal(t, []string{"tickets"}, tables)

	columns := []string{}
	require.NoError(t, x.SQL("SELECT name FROM pragma_table_info('ticket_assignees')").Find(&columns))
	assert.Contains(t, columns, "ticket_id")
	assert.NotContains(t, columns, "task_id")

	indexes := []string{}
	require.NoError(t, x.SQL("SELECT name FROM sqlite_master WHERE type = 'index' AND name LIKE '%assignees%'").Find(&indexes))
	assert.Equal(t, []string{"IDX_ticket_assignees_ticket_id"}, indexes)

	relations := []struct {
		RelationKind string `xorm:"relation_kind"`
	}{}
	require.NoError(t, x.SQL("SELECT relation_kind FROM ticket_relations ORDER BY id").Find(&relations))
	assert.Equal(t, []string{"subticket", "parentticket", "related"}, []string{relations[0].RelationKind, relations[1].RelationKind, relations[2].RelationKind})

	notification := struct {
		Name         string `xorm:"name"`
		Notification string `xorm:"notification"`
	}{}
	_, err = x.SQL("SELECT name, notification FROM notifications WHERE id = 1").Get(&notification)
	require.NoError(t, err)
	assert.Equal(t, "ticket.comment", notification.Name)
	assert.JSONEq(t, `{"ticket":{"id":1},"doer":{"id":2}}`, notification.Notification)

	token := apiTokenPermissions20261223170000{}
	has, err := x.ID(1).Get(&token)
	require.NoError(t, err)
	require.True(t, has)
	assert.Equal(t, map[string][]string{
		"tickets":        {"read_all", "update"},
		"tickets_labels": {"update"},
		"projects":       {"views_buckets_tickets"},
	}, token.Permissions)

	webhook := webhookEvents20261223170000{}
	has, err = x.ID(1).Get(&webhook)
	require.NoError(t, err)
	require.True(t, has)
	assert.Equal(t, []string{"ticket.created", "tickets.batch.created", "project.created"}, webhook.Events)
}
