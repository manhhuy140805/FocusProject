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

package webtests

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/models"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestTicketDuplicateV2 covers POST /tickets/{ticket}/duplicate. It drives the
// Echo+Huma stack directly (humaRequest/humaTokenFor) because webHandlerTestV2's
// buildURL only models base[/{id}] paths, not action sub-paths.
func TestTicketDuplicateV2(t *testing.T) {
	t.Run("duplicates an accessible ticket", func(t *testing.T) {
		e, err := setupTestEnv()
		require.NoError(t, err)
		token := humaTokenFor(t, &testuser1)

		// Ticket 2 lives in project 1, which testuser1 owns.
		const sourceTicketID int64 = 2
		rec := humaRequest(t, e, http.MethodPost, "/api/v2/tickets/2/duplicate", ``, token, "")
		require.Equal(t, http.StatusCreated, rec.Code, "body: %s", rec.Body.String())
		assert.Contains(t, rec.Body.String(), `"duplicated_ticket"`)
		assert.Contains(t, rec.Body.String(), `"title":"ticket #2 done"`)

		// A returned original ticket would also pass the title check above; assert a new id.
		var resp struct {
			DuplicatedTicket struct {
				ID int64 `json:"id"`
			} `json:"duplicated_ticket"`
		}
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
		assert.NotZero(t, resp.DuplicatedTicket.ID, "duplicated ticket should have an id")
		assert.NotEqual(t, sourceTicketID, resp.DuplicatedTicket.ID, "duplicated ticket must have a new id, not the source ticket's")
	})

	t.Run("returns the stored positions of the duplicate", func(t *testing.T) {
		e, err := setupTestEnv()
		require.NoError(t, err)

		rec := humaRequest(t, e, http.MethodPost, "/api/v2/tickets/2/duplicate", ``, humaTokenFor(t, &testuser1), "")
		require.Equal(t, http.StatusCreated, rec.Code, "body: %s", rec.Body.String())
		resp := &models.TicketDuplicate{}
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), resp))

		s := db.NewSession()
		defer s.Close()
		stored := []*models.TicketPosition{}
		require.NoError(t, s.Where("ticket_id = ?", resp.Ticket.ID).Find(&stored))
		require.NotEmpty(t, stored)
		assertPositionsMatch(t, stored, resp.Ticket.Positions)
	})

	t.Run("nonexistent source ticket", func(t *testing.T) {
		e, err := setupTestEnv()
		require.NoError(t, err)
		token := humaTokenFor(t, &testuser1)

		rec := humaRequest(t, e, http.MethodPost, "/api/v2/tickets/99999/duplicate", `{}`, token, "")
		// Missing source ticket yields ErrTicketDoesNotExist (404), not the 403 of the permission cases below.
		require.Equal(t, http.StatusNotFound, rec.Code, "body: %s", rec.Body.String())

		// v1's TestTicketDuplicate asserts the specific domain error code
		// (ErrCodeTicketDoesNotExist) here. v2 carries that code as the numeric
		// `code` field of the RFC 9457 problem+json body, so assert on it to
		// keep 1:1 parity with v1 rather than only checking the 404 status.
		assert.Contains(t, rec.Body.String(), fmt.Sprintf(`"code":%d`, models.ErrCodeTicketDoesNotExist), "body must surface ErrCodeTicketDoesNotExist; body: %s", rec.Body.String())
	})

	t.Run("no read on source ticket is forbidden", func(t *testing.T) {
		e, err := setupTestEnv()
		require.NoError(t, err)
		// testuser15 cannot read ticket 1 (project 1, owned by testuser1).
		token := humaTokenFor(t, &testuser15)

		rec := humaRequest(t, e, http.MethodPost, "/api/v2/tickets/1/duplicate", `{}`, token, "")
		require.Equal(t, http.StatusForbidden, rec.Code, "body: %s", rec.Body.String())
	})

	t.Run("read but no write on source project is forbidden", func(t *testing.T) {
		e, err := setupTestEnv()
		require.NoError(t, err)
		// Ticket 32 lives in project 3, on which testuser1 has read-only access:
		// CanRead passes, CanUpdate on the project fails, so CanCreate denies.
		token := humaTokenFor(t, &testuser1)

		rec := humaRequest(t, e, http.MethodPost, "/api/v2/tickets/32/duplicate", `{}`, token, "")
		require.Equal(t, http.StatusForbidden, rec.Code, "body: %s", rec.Body.String())
	})
}
