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
	"testing"

	"code.vikunja.io/api/pkg/db"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEnsureDefaultProjectLabels(t *testing.T) {
	x, err := db.CreateTestEngine()
	require.NoError(t, err)
	require.NoError(t, x.Sync2(&Label{}))

	const ownerID = int64(987654)
	t.Cleanup(func() {
		_, err := x.Where("created_by_id = ?", ownerID).Delete(&Label{})
		require.NoError(t, err)
	})
	_, err = x.Where("created_by_id = ?", ownerID).Delete(&Label{})
	require.NoError(t, err)

	// An existing custom label with the same title must not be duplicated or overwritten.
	_, err = x.Insert(&Label{Title: "bug", HexColor: "abcdef", CreatedByID: ownerID})
	require.NoError(t, err)

	s := db.NewSession()
	require.NoError(t, ensureDefaultProjectLabels(s, ownerID))
	require.NoError(t, s.Commit())
	s.Close()

	labels := []*Label{}
	require.NoError(t, x.Where("created_by_id = ?", ownerID).Asc("title").Find(&labels))
	titles := make([]string, 0, len(labels))
	colors := map[string]string{}
	for _, label := range labels {
		titles = append(titles, label.Title)
		colors[label.Title] = label.HexColor
	}
	assert.ElementsMatch(t, []string{"bug", "EPIC", "FEATURE", "MILESTONE", "TASK"}, titles)
	assert.Equal(t, "abcdef", colors["bug"], "existing label color must be kept")
	assert.Equal(t, "7f23ff", colors["EPIC"])
	assert.Equal(t, "0f50b8", colors["FEATURE"])
	assert.Equal(t, "e69f00", colors["MILESTONE"])
	assert.Equal(t, "00664b", colors["TASK"])

	s = db.NewSession()
	require.NoError(t, ensureDefaultProjectLabels(s, ownerID))
	require.NoError(t, s.Commit())
	s.Close()

	var count int64
	count, err = x.Where("created_by_id = ?", ownerID).Count(&Label{})
	require.NoError(t, err)
	assert.Equal(t, int64(5), count, "calling again must not duplicate defaults")
}
