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
	"code.vikunja.io/api/pkg/user"

	"github.com/stretchr/testify/require"
	"xorm.io/builder"
)

func TestTicket_SetLabelsByTitle(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	s := db.NewSession()
	defer s.Close()
	const foreignTitle = "Label #6 - private, attached only to private ticket"

	require.NoError(t, (&Ticket{ID: 1}).SetLabelsByTitle(s, &user.User{ID: 1}, []string{foreignTitle}))
	require.NoError(t, s.Commit())

	db.AssertMissing(t, "label_tickets", map[string]interface{}{
		"ticket_id": 1,
		"label_id":  6,
	})
	created := &Label{}
	has, err := s.Where(builder.Eq{
		"title":         foreignTitle,
		"created_by_id": 1,
	}).Get(created)
	require.NoError(t, err)
	require.True(t, has)
	db.AssertExists(t, "label_tickets", map[string]interface{}{
		"ticket_id": 1,
		"label_id":  created.ID,
	}, false)
}

func TestTicket_SetLabelsByTitle_OnlyOneLabelPerTicket(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	s := db.NewSession()
	defer s.Close()

	// A ticket can only carry a single label: setting two labels must converge
	// to exactly one row, with the last label in the payload winning.
	require.NoError(t, (&Ticket{ID: 1}).SetLabelsByTitle(s, &user.User{ID: 1},
		[]string{"Label #3 - other user", "Label #4 - visible via other ticket"}))
	require.NoError(t, s.Commit())

	count, err := s.Where(builder.Eq{"ticket_id": 1}).Count(&LabelTicket{})
	require.NoError(t, err)
	require.Equal(t, int64(1), count, "ticket 1 must end up with exactly one label")
	db.AssertExists(t, "label_tickets", map[string]interface{}{
		"ticket_id": 1,
		"label_id":  4,
	}, false)
}
