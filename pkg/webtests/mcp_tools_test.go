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
	"fmt"
	"net/http"
	"testing"

	"code.vikunja.io/api/pkg/config"
	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/events"
	"code.vikunja.io/api/pkg/models"
	"code.vikunja.io/api/pkg/modules/auth"
	"code.vikunja.io/api/pkg/user"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMCP_Tools_TicketLifecycle(t *testing.T) {
	c := newMCPClient(t, mcpFullToken)
	var ticket map[string]any
	toolResultJSON(t, c.callTool("tickets_create", map[string]any{
		"project":     1,
		"title":       "mcp ticket",
		"description": "**keep me**",
		"priority":    4,
		"hex_color":   "ff8800",
	}), &ticket)
	id := int64(ticket["id"].(float64))
	assert.Equal(t, "**keep me**", ticket["description"])
	require.NotContains(t, c.callTool("tickets_update", map[string]any{
		"ticket": id,
		"done":   true,
	}), "isError")
	toolResultJSON(t, c.callTool("tickets_read", map[string]any{"ticket": id}), &ticket)
	assert.Equal(t, true, ticket["done"])
	assert.Equal(t, "mcp ticket", ticket["title"])
	assert.Equal(t, "**keep me**", ticket["description"])
	assert.InDelta(t, 4, ticket["priority"], 0.001)
	assert.Equal(t, "ff8800", ticket["hex_color"])
	require.NotContains(t, c.callTool("tickets_update", map[string]any{
		"ticket": id,
		"done":   false,
	}), "isError")
	toolResultJSON(t, c.callTool("tickets_read", map[string]any{"ticket": id}), &ticket)
	assert.Equal(t, false, ticket["done"])
	require.NotContains(t, c.callTool("tickets_delete", map[string]any{"ticket": id}), "isError")
	gone := c.callTool("tickets_read", map[string]any{"ticket": id})
	assert.Equal(t, true, gone["isError"])
	assert.Contains(t, toolResultText(t, gone), "404")
}
func TestMCP_Tools_UpdateExchangesMarkdown(t *testing.T) {
	c := newMCPClient(t, mcpFullToken)
	updated := c.callTool("tickets_update", map[string]any{
		"ticket":      1,
		"format":      "markdown",
		"description": "**bold** text",
	})
	require.NotContains(t, updated, "isError", toolResultText(t, updated))
	var ticket map[string]any
	toolResultJSON(t, c.callTool("tickets_read", map[string]any{
		"ticket": 1,
		"format": "markdown",
	}), &ticket)
	assert.Equal(t, "**bold** text", ticket["description"])
	toolResultJSON(t, c.callTool("tickets_read", map[string]any{"ticket": 1}), &ticket)
	assert.Equal(t, "<p><strong>bold</strong> text</p>", ticket["description"])
}
func TestMCP_Tools_UpdateWithoutFormatStoresHTMLVerbatim(t *testing.T) {
	c := newMCPClient(t, mcpFullToken)
	updated := c.callTool("tickets_update", map[string]any{
		"ticket":      1,
		"description": "<p><em>html</em> only</p>",
	})
	require.NotContains(t, updated, "isError", toolResultText(t, updated))
	var ticket map[string]any
	toolResultJSON(t, c.callTool("tickets_read", map[string]any{"ticket": 1}), &ticket)
	assert.Equal(t, "<p><em>html</em> only</p>", ticket["description"])
}
func TestMCP_Tools_UnchangedUpdateIsNotAnError(t *testing.T) {
	c := newMCPClient(t, mcpFullToken)
	args := map[string]any{
		"ticket": 1,
		"title":  "same title",
	}
	first := c.callTool("tickets_update", args)
	require.NotContains(t, first, "isError", toolResultText(t, first))
	second := c.callTool("tickets_update", args)
	require.NotContains(t, second, "isError", toolResultText(t, second))
	assert.Contains(t, toolResultText(t, second), `"unchanged":true`)
}
func TestMCP_Tools_NullClearsAndUnsets(t *testing.T) {
	c := newMCPClient(t, mcpFullToken)
	var ticket map[string]any
	toolResultJSON(t, c.callTool("tickets_create", map[string]any{
		"project":  1,
		"title":    "mcp due",
		"due_date": "2030-01-01T12:00:00Z",
	}), &ticket)
	id := int64(ticket["id"].(float64))
	cleared := c.callTool("tickets_update", map[string]any{
		"ticket":   id,
		"due_date": nil,
	})
	require.NotContains(t, cleared, "isError", toolResultText(t, cleared))
	toolResultJSON(t, c.callTool("tickets_read", map[string]any{"ticket": id}), &ticket)
	assert.NotContains(t, ticket["due_date"], "2030")
	listed := c.callTool("tickets_list", map[string]any{"filter": nil})
	assert.NotContains(t, listed, "isError", toolResultText(t, listed))
}
func TestMCP_Tools_NullOnAConstrainedFieldIsError(t *testing.T) {
	c := newMCPClient(t, mcpFullToken)
	res := c.callTool("tickets_update", map[string]any{
		"ticket": 1,
		"title":  nil,
	})
	assert.Equal(t, true, res["isError"])
	text := toolResultText(t, res)
	assert.Contains(t, text, "invalid arguments")
	assert.Contains(t, text, "title")
}
func TestMCP_Tools_RecordsTokenUsagePerCall(t *testing.T) {
	config.AuditEnabled.Set(true)
	t.Cleanup(func() { config.AuditEnabled.Set(false) })
	c := newMCPClient(t, mcpFullToken)
	events.ClearDispatchedEvents()
	rec := c.post(fmt.Sprintf(`[%s,%s,%s]`,
		`{"jsonrpc":"2.0","id":200,"method":"tools/call","params":{"name":"projects_read","arguments":{"id":1}}}`,
		`{"jsonrpc":"2.0","id":201,"method":"tools/call","params":{"name":"tickets_read","arguments":{"ticket":1}}}`,
		`{"jsonrpc":"2.0","id":202,"method":"tools/call","params":{"name":"tickets_read","arguments":{"ticket":1,"expand":["reactions"]}}}`,
	))
	require.Equal(t, http.StatusOK, rec.Code, "%s", rec.Body.String())
	// One usage for the MCP request itself plus one per successful tool call; the scope-denied leg records none.
	assert.Equal(t, 3, events.CountDispatchedEvents((&models.APITokenUsedEvent{}).Name()))
}
func TestMCP_Tools_ListEnvelopeAndFilter(t *testing.T) {
	c := newMCPClient(t, mcpFullToken)
	var env map[string]any
	toolResultJSON(t, c.callTool("tickets_list", map[string]any{
		"filter":   "done = false",
		"per_page": 2,
		"page":     1,
	}), &env)
	for _, k := range []string{
		"items",
		"total",
		"page",
		"per_page",
		"total_pages",
	} {
		assert.Contains(t, env, k)
	}
	assert.LessOrEqual(t, len(env["items"].([]any)), 2)
}
func TestMCP_Tools_WordConcatenatorFilterPointsToSyntax(t *testing.T) {
	c := newMCPClient(t, mcpFullToken)
	res := c.callTool("tickets_list", map[string]any{
		"filter": "done = false and due_date >= 2026-01-01",
	})
	assert.Equal(t, true, res["isError"])
	text := toolResultText(t, res)
	assert.Contains(t, text, "&&")
	assert.Contains(t, text, "filter_syntax")
}
func TestMCP_Tools_CommentLifecycle(t *testing.T) {
	c := newMCPClient(t, mcpFullToken)
	var comment map[string]any
	toolResultJSON(t, c.callTool("ticket_comments_create", map[string]any{
		"ticket":  1,
		"comment": "from mcp",
	}), &comment)
	assert.Equal(t, "from mcp", comment["comment"])
	assert.NotContains(t, comment["author"].(map[string]any), "email")
	id := int64(comment["id"].(float64))
	res := c.callTool("ticket_comments_update", map[string]any{
		"ticket":    1,
		"commentid": id,
		"comment":   "edited",
	})
	require.NotContains(t, res, "isError", toolResultText(t, res))
	toolResultJSON(t, c.callTool("ticket_comments_read", map[string]any{
		"ticket":    1,
		"commentid": id,
	}), &comment)
	assert.Equal(t, "edited", comment["comment"])
}
func assigneeIDs(t *testing.T, c *mcpClient) []int64 {
	t.Helper()
	var assignees []struct {
		ID int64 `json:"id"`
	}
	readAllItems(t, c.callTool("ticket_assignees_list", map[string]any{"ticket": 1}), &assignees)
	ids := make([]int64, 0, len(assignees))
	for _, a := range assignees {
		ids = append(ids, a.ID)
	}
	return ids
}
func TestMCP_Tools_AssigneeAddRemove(t *testing.T) {
	c := newMCPClient(t, mcpFullToken)
	require.NotContains(t, c.callTool("ticket_assignees_create", map[string]any{
		"ticket":  1,
		"user_id": 1,
	}), "isError")
	assert.Contains(t, assigneeIDs(t, c), int64(1))
	require.NotContains(t, c.callTool("ticket_assignees_delete", map[string]any{
		"ticket": 1,
		"user":   1,
	}), "isError")
	assert.NotContains(t, assigneeIDs(t, c), int64(1))
}
func TestMCP_Tools_UsersSearchStripsEmail(t *testing.T) {
	c := newMCPClient(t, mcpFullToken)
	var users []map[string]any
	readAllItems(t, c.callTool("users_search", map[string]any{"q": "user2"}), &users)
	require.NotEmpty(t, users)
	for _, u := range users {
		assert.Empty(t, u["email"])
	}
}
func TestMCP_Tools_ForbiddenIsError(t *testing.T) {
	c := newMCPClient(t, mcpFullToken)
	res := c.callTool("projects_read", map[string]any{"id": 20})
	assert.Equal(t, true, res["isError"])
	assert.Contains(t, toolResultText(t, res), "403")
}
func TestMCP_Tools_ScopeDeniedIsError(t *testing.T) {
	c := newMCPClient(t, mcpFullToken)
	// do_action checks scopes per call, so actions outside the token's scopes still fail.
	res := c.callTool("do_action", map[string]any{
		"action": "project_views_update",
		"arguments": map[string]any{
			"project": 1,
			"view":    1,
			"title":   "nope",
		},
	})
	assert.Equal(t, true, res["isError"])
	assert.Contains(t, toolResultText(t, res), "not authorized")
}
func TestMCP_Tools_ValidationIsError(t *testing.T) {
	c := newMCPClient(t, mcpFullToken)
	res := c.callTool("tickets_create", map[string]any{
		"project": 1,
		"title":   "",
	})
	assert.Equal(t, true, res["isError"])
	text := toolResultText(t, res)
	assert.Contains(t, text, "invalid arguments")
	assert.Contains(t, text, "title")
}
func TestMCP_Tools_UnknownArgumentIsError(t *testing.T) {
	c := newMCPClient(t, mcpFullToken)
	res := c.callTool("tickets_read", map[string]any{
		"ticket": 1,
		"bogus":  true,
	})
	assert.Equal(t, true, res["isError"])
	assert.Contains(t, toolResultText(t, res), "bogus")
}
func TestMCP_Tools_CreateSchemaMarksRequired(t *testing.T) {
	c := newMCPClient(t, mcpFullToken)
	resp := c.rpc("tools/list", map[string]any{})
	for _, raw := range resp["result"].(map[string]any)["tools"].([]any) {
		tl := raw.(map[string]any)
		if tl["name"] != "tickets_create" {
			continue
		}
		schema := tl["inputSchema"].(map[string]any)
		assert.ElementsMatch(t, []any{
			"project",
			"title",
		}, schema["required"])
		props := schema["properties"].(map[string]any)
		assert.NotContains(t, props, "created_by")
		assert.NotContains(t, props, "id")
		assert.NotContains(t, props, "project_id")
		assert.Contains(t, props, "due_date")
		return
	}
	t.Fatal("tickets_create not listed")
}

func TestMCP_Tools_RESTValidationIsError(t *testing.T) {
	c := newMCPClient(t, mcpFullToken)
	res := c.callTool("tickets_create", map[string]any{
		"project":      1,
		"title":        "invalid repeat",
		"repeat_after": -1,
	})
	assert.Equal(t, true, res["isError"])
	assert.Contains(t, toolResultText(t, res), "422")
	assert.Contains(t, toolResultText(t, res), "repeat_after")
}
func TestMCP_Tools_ExpandRequiresScopeOnLoopback(t *testing.T) {
	c := newMCPClient(t, mcpFullToken)
	allowed := c.callTool("tickets_read", map[string]any{
		"ticket": 1,
		"expand": []string{"comments"},
	})
	require.NotContains(t, allowed, "isError", toolResultText(t, allowed))
	denied := c.callTool("tickets_read", map[string]any{
		"ticket": 1,
		"expand": []string{"reactions"},
	})
	assert.Equal(t, true, denied["isError"])
	assert.Equal(t, `401 Unauthorized — the API token lacks a scope required by this call (check route and expand scopes)`, toolResultText(t, denied))
}
func TestMCP_Tools_ProjectAndLabelLifecycle(t *testing.T) {
	for _, resource := range []string{
		"projects",
		"labels",
	} {
		t.Run(resource, func(t *testing.T) {
			c := newMCPClient(t, mcpFullToken)
			var item map[string]any
			toolResultJSON(t, c.callTool(resource+"_create", map[string]any{
				"title":     "mcp item",
				"hex_color": "ff8800",
			}), &item)
			id := item["id"]
			updated := c.callTool(resource+"_update", map[string]any{
				"id":    id,
				"title": "edited",
			})
			require.NotContains(t, updated, "isError", toolResultText(t, updated))
			toolResultJSON(t, c.callTool(resource+"_read", map[string]any{"id": id}), &item)
			assert.Equal(t, "edited", item["title"])
			assert.Equal(t, "ff8800", item["hex_color"])
			require.NotContains(t, c.callTool(resource+"_delete", map[string]any{"id": id}), "isError")
		})
	}
}

func TestMCP_Tools_LoopbackUsesTheAuthorisedToken(t *testing.T) {
	c := newMCPClient(t, mcpFullToken)
	s := db.NewSession()
	defer s.Close()
	u, err := user.GetUserByID(s, 1)
	require.NoError(t, err)
	jwt, err := auth.NewUserJWTAuthtoken(u, testSessionID(u))
	require.NoError(t, err)
	c.authorizations = []string{
		"Bearer " + jwt,
		"Bearer " + mcpFullToken,
	}
	denied := c.callTool("tickets_read", map[string]any{
		"ticket": 1,
		"expand": []string{"reactions"},
	})
	assert.Equal(t, true, denied["isError"])
	assert.Equal(t, `401 Unauthorized — the API token lacks a scope required by this call (check route and expand scopes)`, toolResultText(t, denied))
}
func TestMCP_Tools_UserShowReturnsTheTokenOwner(t *testing.T) {
	c := newAllScopesMCPClient(t)
	var me map[string]any
	toolResultJSON(t, c.callTool("user_show", map[string]any{"fields": []string{"username", "settings"}}), &me)
	assert.Equal(t, "user1", me["username"])
	settings, ok := me["settings"].(map[string]any)
	require.True(t, ok, me)
	assert.Contains(t, settings, "timezone")
	assert.NotContains(t, me, "email")
}
