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

func TestMigrateRenumberTicketsPerProject20261223190000(t *testing.T) {
	x, err := db.CreateTestEngine()
	require.NoError(t, err)
	if x.Dialect().URI().DBType != schemas.SQLITE {
		t.Skip("creates legacy sqlite tables directly to exercise the upgrade path")
	}

	tables := []string{"projects", "tickets", "ticket_index_aliases", "project_ticket_counters"}
	t.Cleanup(func() {
		for _, table := range tables {
			_, err := x.Exec("DROP TABLE IF EXISTS `" + table + "`")
			require.NoError(t, err)
		}
	})
	for _, table := range tables {
		_, err := x.Exec("DROP TABLE IF EXISTS `" + table + "`")
		require.NoError(t, err)
	}

	statements := []string{
		"CREATE TABLE `projects` (`id` INTEGER PRIMARY KEY AUTOINCREMENT NOT NULL, `title` TEXT NOT NULL)",
		"INSERT INTO `projects` (`id`, `title`) VALUES (1, 'first'), (2, 'empty')",
		"CREATE TABLE `tickets` (`id` INTEGER PRIMARY KEY AUTOINCREMENT NOT NULL, `project_id` INTEGER NOT NULL, `index` INTEGER NOT NULL, `deleted_at` DATETIME NULL)",
		"INSERT INTO `tickets` (`id`, `project_id`, `index`, `deleted_at`) VALUES (1, 1, 1, NULL), (2, 1, 17, NULL), (3, 1, 18, NULL), (4, 1, 5, '2026-12-01 00:00:00'), (5, 1, 30, '2026-12-02 00:00:00'), (6, 1, 6, NULL)",
		"CREATE TABLE `ticket_index_aliases` (`project_id` INTEGER NOT NULL, `index` INTEGER NOT NULL, `ticket_id` INTEGER NOT NULL, PRIMARY KEY (`project_id`, `index`))",
		"INSERT INTO `ticket_index_aliases` (`project_id`, `index`, `ticket_id`) VALUES (1, 99, 2)",
		"CREATE TABLE `project_ticket_counters` (`project_id` INTEGER PRIMARY KEY NOT NULL, `last_index` INTEGER NOT NULL)",
		"INSERT INTO `project_ticket_counters` (`project_id`, `last_index`) VALUES (1, 30), (2, 5)",
	}

	for _, statement := range statements {
		_, err := x.Exec(statement)
		require.NoError(t, err, statement)
	}

	require.NoError(t, migrateRenumberTicketsPerProject20261223190000(x))

	type ticketRow struct {
		ID        int64  `xorm:"id"`
		Index     int64  `xorm:"index"`
		DeletedAt string `xorm:"deleted_at"`
	}
	got := []ticketRow{}
	require.NoError(t, x.SQL("SELECT id, `index`, COALESCE(deleted_at, '') AS deleted_at FROM tickets ORDER BY id").Find(&got))
	require.Len(t, got, 6)
	// Active tickets (1, 2, 3, 6) keep old relative order and become 1..4; trashed tickets become 5..6.
	expected := map[int64]int64{1: 1, 6: 2, 2: 3, 3: 4, 4: 5, 5: 6}
	for _, row := range got {
		assert.Equal(t, expected[row.ID], row.Index, "ticket %d", row.ID)
	}

	aliases := []*ticketIndexAlias20261223190000{}
	require.NoError(t, x.Table("ticket_index_aliases").Asc("project_id", "index").Find(&aliases))
	aliasMap := map[int64]int64{}
	for _, alias := range aliases {
		assert.Equal(t, int64(1), alias.ProjectID)
		aliasMap[alias.Index] = alias.TicketID
	}
	assert.Equal(t, int64(6), aliasMap[6])
	assert.Equal(t, int64(2), aliasMap[17])
	assert.Equal(t, int64(3), aliasMap[18])
	assert.Equal(t, int64(5), aliasMap[30])
	assert.Equal(t, int64(2), aliasMap[99], "existing alias must be preserved")
	assert.Len(t, aliasMap, 5)

	counters := []*projectTicketCounter20261223190000{}
	require.NoError(t, x.Table("project_ticket_counters").Asc("project_id").Find(&counters))
	require.Len(t, counters, 2)
	assert.Equal(t, int64(1), counters[0].ProjectID)
	assert.Equal(t, int64(6), counters[0].LastIndex)
	assert.Equal(t, int64(2), counters[1].ProjectID)
	assert.Equal(t, int64(0), counters[1].LastIndex)

	require.NoError(t, migrateRenumberTicketsPerProject20261223190000(x))
}
