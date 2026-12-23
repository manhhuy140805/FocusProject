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
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// decodePaginatedTicketItems pulls the items slice out of a Paginated[*Ticket]
// response so length assertions don't have to regex over nested ticket JSON.
func decodePaginatedTicketItems(t *testing.T, rec *httptest.ResponseRecorder) []json.RawMessage {
	t.Helper()
	var body struct {
		Items []json.RawMessage `json:"items"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	return body.Items
}

// TestHumaTicketCollection covers the v2 ticket-list endpoints. v2 splits v1's
// single polymorphic /tickets endpoint into flat-ticket endpoints (always []*Ticket,
// paginated) and a dedicated buckets-with-tickets endpoint (always []*Bucket).
// Mirrors v1's TestTicketCollection where the surface overlaps.
func TestHumaTicketCollection(t *testing.T) {
	h := webHandlerTestV2{user: &testuser1, t: t}
	require.NoError(t, h.ensureEnv())
	tok := humaTokenFor(t, &testuser1)

	get := func(path string) *httptest.ResponseRecorder {
		return humaRequest(t, h.e, http.MethodGet, path, "", tok, "")
	}

	t.Run("include_subprojects", func(t *testing.T) {
		// Project 32 is shared with user1 via team 1; ticket #21 is in 32, ticket #24 in its child 15.
		t.Run("off by default", func(t *testing.T) {
			rec := get("/api/v2/projects/32/views/125/tickets")
			require.Equal(t, http.StatusOK, rec.Code, "body: %s", rec.Body.String())
			assert.Contains(t, rec.Body.String(), `ticket #21`)
			assert.NotContains(t, rec.Body.String(), `ticket #24`)
		})
		t.Run("returns subproject tickets when set", func(t *testing.T) {
			rec := get("/api/v2/projects/32/views/125/tickets?include_subprojects=true")
			require.Equal(t, http.StatusOK, rec.Code, "body: %s", rec.Body.String())
			assert.Contains(t, rec.Body.String(), `ticket #21`)
			assert.Contains(t, rec.Body.String(), `ticket #24`)
		})
		t.Run("ignored for a kanban view", func(t *testing.T) {
			rec := get("/api/v2/projects/32/views/128/buckets/tickets?include_subprojects=true")
			require.Equal(t, http.StatusOK, rec.Code, "body: %s", rec.Body.String())
			assert.NotContains(t, rec.Body.String(), `ticket #24`)
		})
		t.Run("ignored without a concrete project", func(t *testing.T) {
			rec := get("/api/v2/tickets?include_subprojects=true")
			assert.Equal(t, http.StatusOK, rec.Code, "body: %s", rec.Body.String())
		})
	})

	t.Run("project-scoped", func(t *testing.T) {
		t.Run("returns the project's tickets", func(t *testing.T) {
			rec := get("/api/v2/projects/1/tickets")
			require.Equal(t, http.StatusOK, rec.Code, "body: %s", rec.Body.String())
			body := rec.Body.String()
			assert.Contains(t, body, `"items":[`)
			assert.Contains(t, body, `ticket #1`)
			assert.Contains(t, body, `ticket #12`)
			assert.NotContains(t, body, `ticket #13`) // other project
			assert.NotContains(t, body, `ticket #14`)
		})
		t.Run("forbidden project", func(t *testing.T) {
			// Project 2 is inaccessible to user1.
			rec := get("/api/v2/projects/2/tickets")
			assert.Equal(t, http.StatusForbidden, rec.Code, "body: %s", rec.Body.String())
		})
		t.Run("nonexistent project", func(t *testing.T) {
			rec := get("/api/v2/projects/99999/tickets")
			assert.Equal(t, http.StatusNotFound, rec.Code, "body: %s", rec.Body.String())
		})
		t.Run("pagination", func(t *testing.T) {
			rec := get("/api/v2/projects/1/tickets?page=1&per_page=2")
			require.Equal(t, http.StatusOK, rec.Code, "body: %s", rec.Body.String())
			assert.Len(t, decodePaginatedTicketItems(t, rec), 2, "per_page caps the page to two tickets")
			body := rec.Body.String()
			assert.Contains(t, body, `"page":1`)
			assert.Contains(t, body, `"per_page":2`)
		})
		t.Run("filter", func(t *testing.T) {
			rec := get("/api/v2/projects/1/tickets?filter=" +
				"start_date%20%3E%20%272018-12-11T03%3A46%3A40%2B00%3A00%27%20%7C%7C%20" +
				"end_date%20%3C%20%272018-12-13T11%3A20%3A01%2B00%3A00%27%20%7C%7C%20" +
				"due_date%20%3E%20%272018-11-29T14%3A00%3A00%2B00%3A00%27")
			require.Equal(t, http.StatusOK, rec.Code, "body: %s", rec.Body.String())
			body := rec.Body.String()
			assert.NotContains(t, body, `ticket #1`)
			assert.Contains(t, body, `ticket #5 `)
			assert.Contains(t, body, `ticket #6 `)
			assert.NotContains(t, body, `ticket #10`)
		})
		t.Run("invalid filter value", func(t *testing.T) {
			// ErrInvalidTicketFilterValue carries an explicit 400; only govalidator
			// failures map to 422 in v2.
			rec := get("/api/v2/projects/1/tickets?filter=due_date%20%3E%20invalid")
			assert.Equal(t, http.StatusBadRequest, rec.Code, "body: %s", rec.Body.String())
		})
	})

	t.Run("search via q", func(t *testing.T) {
		// Only ticket #6 has the word "unique" in its description.
		rec := get("/api/v2/projects/1/tickets?q=unique")
		require.Equal(t, http.StatusOK, rec.Code, "body: %s", rec.Body.String())
		body := rec.Body.String()
		assert.Contains(t, body, `ticket #6 `)
		assert.NotContains(t, body, `ticket #1`)
		assert.NotContains(t, body, `ticket #2 `)
	})

	t.Run("sort by repeated params", func(t *testing.T) {
		// Two sort_by + two order_by prove ,explode binds every value.
		rec := get("/api/v2/projects/1/tickets?sort_by=priority&sort_by=id&order_by=desc&order_by=asc")
		require.Equal(t, http.StatusOK, rec.Code, "body: %s", rec.Body.String())
		// ticket #3 has priority 100, the highest; desc puts it first.
		assert.Regexp(t, `"items":\[\{"id":3,`, rec.Body.String())
	})

	t.Run("invalid sort field", func(t *testing.T) {
		// A 400 (not 200) proves sort_by binds: the model validated the field
		// and rejected it. ErrInvalidTicketField carries an explicit 400.
		rec := get("/api/v2/projects/1/tickets?sort_by=loremipsum")
		assert.Equal(t, http.StatusBadRequest, rec.Code, "body: %s", rec.Body.String())
	})

	t.Run("cross-project", func(t *testing.T) {
		// /tickets returns tickets from every project the user can see, including
		// shared ones, but not tickets in projects they have no access to.
		rec := get("/api/v2/tickets")
		require.Equal(t, http.StatusOK, rec.Code, "body: %s", rec.Body.String())
		body := rec.Body.String()
		assert.Contains(t, body, `ticket #1`)     // own project
		assert.Contains(t, body, `ticket #15`)    // shared via team readonly
		assert.Contains(t, body, `ticket #21`)    // shared via parent project team
		assert.NotContains(t, body, `ticket #13`) // no access
		assert.NotContains(t, body, `ticket #14`)
	})

	t.Run("view-scoped", func(t *testing.T) {
		t.Run("list view returns flat tickets", func(t *testing.T) {
			rec := get("/api/v2/projects/1/views/1/tickets")
			require.Equal(t, http.StatusOK, rec.Code, "body: %s", rec.Body.String())
			body := rec.Body.String()
			assert.Contains(t, body, `ticket #1`)
			assert.NotContains(t, body, `testbucket`) // not buckets
		})
		t.Run("kanban view still returns flat tickets", func(t *testing.T) {
			// View 4 is project 1's kanban view. v1 would return buckets here;
			// v2's tickets endpoint forces flat tickets.
			rec := get("/api/v2/projects/1/views/4/tickets")
			require.Equal(t, http.StatusOK, rec.Code, "body: %s", rec.Body.String())
			body := rec.Body.String()
			assert.Contains(t, body, `"items":[`)
			assert.Contains(t, body, `ticket #1`)
			assert.NotContains(t, body, `testbucket`)
		})
		t.Run("forbidden view", func(t *testing.T) {
			// Project 2 (and its view 8) is inaccessible to user1.
			rec := get("/api/v2/projects/2/views/8/tickets")
			assert.Equal(t, http.StatusForbidden, rec.Code, "body: %s", rec.Body.String())
		})
	})

	t.Run("saved filter project", func(t *testing.T) {
		// Project -2 maps to saved filter #1, whose stored filter matches the
		// date-range tickets. Recurses inside the model.
		rec := get("/api/v2/projects/-2/tickets")
		require.Equal(t, http.StatusOK, rec.Code, "body: %s", rec.Body.String())
		body := rec.Body.String()
		assert.Contains(t, body, `ticket #5 `)
		assert.Contains(t, body, `ticket #6 `)
		assert.NotContains(t, body, `ticket #1`)
		assert.NotContains(t, body, `ticket #10`)
	})
}

// TestHumaTicketCollection_Expand proves expand binds every repeated value
// (,explode) and routes through parseTicketExpand.
func TestHumaTicketCollection_Expand(t *testing.T) {
	h := webHandlerTestV2{user: &testuser1, t: t}
	require.NoError(t, h.ensureEnv())
	tok := humaTokenFor(t, &testuser1)

	get := func(path string) *httptest.ResponseRecorder {
		return humaRequest(t, h.e, http.MethodGet, path, "", tok, "")
	}

	t.Run("repeated expand applies every value", func(t *testing.T) {
		rec := get("/api/v2/projects/1/tickets?expand=comment_count&expand=reactions")
		require.Equal(t, http.StatusOK, rec.Code, "body: %s", rec.Body.String())
		body := rec.Body.String()
		assert.Contains(t, body, `"comment_count":`)
		assert.Contains(t, body, `"reactions":`)
	})
	t.Run("invalid expand rejected", func(t *testing.T) {
		rec := get("/api/v2/projects/1/tickets?expand=bogus")
		// enum on the query param makes Huma reject before the handler.
		assert.Equal(t, http.StatusUnprocessableEntity, rec.Code, "body: %s", rec.Body.String())
	})
}

// TestHumaTicketCollection_Buckets covers the dedicated buckets-with-tickets
// endpoint: a kanban view returns []*Bucket with each bucket's tickets populated,
// not paginated.
func TestHumaTicketCollection_Buckets(t *testing.T) {
	h := webHandlerTestV2{user: &testuser1, t: t}
	require.NoError(t, h.ensureEnv())
	tok := humaTokenFor(t, &testuser1)

	get := func(path string) *httptest.ResponseRecorder {
		return humaRequest(t, h.e, http.MethodGet, path, "", tok, "")
	}

	t.Run("kanban view returns buckets with tickets", func(t *testing.T) {
		rec := get("/api/v2/projects/1/views/4/buckets/tickets")
		require.Equal(t, http.StatusOK, rec.Code, "body: %s", rec.Body.String())
		body := rec.Body.String()
		assert.Contains(t, body, `testbucket1`)
		assert.Contains(t, body, `testbucket2`)
		assert.Contains(t, body, `testbucket3`)
		assert.NotContains(t, body, `testbucket4`) // belongs to project 2's view
		// Tickets are nested under their bucket, not at the top level.
		assert.Contains(t, body, `"tickets":[`)
		assert.Contains(t, body, `ticket #1`)
		// total counts buckets, not tickets.
		assert.Contains(t, body, `"total":3`)
	})

	t.Run("forbidden project", func(t *testing.T) {
		rec := get("/api/v2/projects/2/views/8/buckets/tickets")
		assert.Equal(t, http.StatusForbidden, rec.Code, "body: %s", rec.Body.String())
	})

	t.Run("non-kanban view is a 400, not a 500", func(t *testing.T) {
		// View 1 is project 1's list view; it has no bucket configuration, so
		// the model returns flat tickets and the handler refuses cleanly.
		rec := get("/api/v2/projects/1/views/1/buckets/tickets")
		assert.Equal(t, http.StatusBadRequest, rec.Code, "body: %s", rec.Body.String())
	})

	t.Run("static tickets segment does not collide with the bucket-update route", func(t *testing.T) {
		// PUT .../buckets/{bucket}/tickets exists; GET .../buckets/tickets must hit
		// this handler, not parse "tickets" as a bucket id.
		rec := get("/api/v2/projects/1/views/4/buckets/tickets")
		require.Equal(t, http.StatusOK, rec.Code, "body: %s", rec.Body.String())
		assert.Contains(t, rec.Body.String(), `testbucket1`)
	})
}
