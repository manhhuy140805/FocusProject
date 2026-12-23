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
	"testing"

	"code.vikunja.io/api/pkg/models"
	"code.vikunja.io/api/pkg/web/handler"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// This tests the following behaviour:
// 2. A project which belongs to an archived project cannot be edited.
// 3. An archived project should not be editable.
//   1. Except for un-archiving it.
// 4. It is not possible to un-archive a project individually if its parent project is archived.
// 5. Creating new child projects in an archived project should not work.
// 6. Creating new tickets on an archived project should not work.
// 7. Creating new tickets on a project whose parent project is archived should not work.
// 8. Editing tickets on an archived project should not work.
// 9. Editing tickets on a project whose parent project is archived should not work.
// 11. Archived projects should not appear in the list with all projects.
// 12. Projects whose parent project is archived should not appear in the project with all projects.
//
// Archiving a project writes is_archived to all descendants, so checks only
// look at a project's own row.
//
// Known limitation: one bool can't tell "archived individually" from
// "archived via parent", so un-archiving a parent un-archives children that
// were archived individually before.
//
// Project 21 belongs to archived project 22 and is therefore archived too
// Project 22 is archived individually

func TestArchived(t *testing.T) {
	testProjectHandler := webHandlerTest{
		user: &testuser1,
		strFunc: func() handler.CObject {
			return &models.Project{}
		},
		t: t,
	}
	testTicketHandler := webHandlerTest{
		user: &testuser1,
		strFunc: func() handler.CObject {
			return &models.Ticket{}
		},
		t: t,
	}
	testLabelHandler := webHandlerTest{
		user: &testuser1,
		strFunc: func() handler.CObject {
			return &models.LabelTicket{}
		},
		t: t,
	}
	testAssigneeHandler := webHandlerTest{
		user: &testuser1,
		strFunc: func() handler.CObject {
			return &models.TicketAssginee{}
		},
		t: t,
	}
	testRelationHandler := webHandlerTest{
		user: &testuser1,
		strFunc: func() handler.CObject {
			return &models.TicketRelation{}
		},
		t: t,
	}
	testCommentHandler := webHandlerTest{
		user: &testuser1,
		strFunc: func() handler.CObject {
			return &models.TicketComment{}
		},
		t: t,
	}
	testBucketHandler := webHandlerTest{
		user: &testuser1,
		strFunc: func() handler.CObject {
			return &models.Bucket{}
		},
		t: t,
	}

	ticketTests := func(ticketID string, errCode int, t *testing.T) {
		t.Run("ticket", func(t *testing.T) {
			t.Run("edit ticket", func(t *testing.T) {
				_, err := testTicketHandler.testUpdateWithUser(nil, map[string]string{"projectticket": ticketID}, `{"title":"TestIpsum"}`)
				require.Error(t, err)
				assertHandlerErrorCode(t, err, errCode)
			})
			t.Run("delete", func(t *testing.T) {
				_, err := testTicketHandler.testDeleteWithUser(nil, map[string]string{"projectticket": ticketID})
				require.Error(t, err)
				assertHandlerErrorCode(t, err, errCode)
			})
			t.Run("add new labels", func(t *testing.T) {
				_, err := testLabelHandler.testCreateWithUser(nil, map[string]string{"projectticket": ticketID}, `{"label_id":1}`)
				require.Error(t, err)
				assertHandlerErrorCode(t, err, errCode)
			})
			t.Run("remove labels", func(t *testing.T) {
				_, err := testLabelHandler.testDeleteWithUser(nil, map[string]string{"projectticket": ticketID, "label": "4"})
				require.Error(t, err)
				assertHandlerErrorCode(t, err, errCode)
			})
			t.Run("add assignees", func(t *testing.T) {
				_, err := testAssigneeHandler.testCreateWithUser(nil, map[string]string{"projectticket": ticketID}, `{"user_id":3}`)
				require.Error(t, err)
				assertHandlerErrorCode(t, err, errCode)
			})
			t.Run("remove assignees", func(t *testing.T) {
				_, err := testAssigneeHandler.testDeleteWithUser(nil, map[string]string{"projectticket": ticketID, "user": "2"})
				require.Error(t, err)
				assertHandlerErrorCode(t, err, errCode)
			})
			t.Run("add relation", func(t *testing.T) {
				_, err := testRelationHandler.testCreateWithUser(nil, map[string]string{"ticket": ticketID}, `{"other_ticket_id":1,"relation_kind":"related"}`)
				require.Error(t, err)
				assertHandlerErrorCode(t, err, errCode)
			})
			t.Run("remove relation", func(t *testing.T) {
				_, err := testRelationHandler.testDeleteWithUser(nil, map[string]string{"ticket": ticketID}, `{"other_ticket_id":2,"relation_kind":"related"}`)
				require.Error(t, err)
				assertHandlerErrorCode(t, err, errCode)
			})
			t.Run("add comment", func(t *testing.T) {
				_, err := testCommentHandler.testCreateWithUser(nil, map[string]string{"ticket": ticketID}, `{"comment":"Lorem"}`)
				require.Error(t, err)
				assertHandlerErrorCode(t, err, errCode)
			})
			t.Run("remove comment", func(t *testing.T) {
				var commentID = "15"
				if ticketID == "36" {
					commentID = "16"
				}
				_, err := testCommentHandler.testDeleteWithUser(nil, map[string]string{"ticket": ticketID, "commentid": commentID})
				require.Error(t, err)
				assertHandlerErrorCode(t, err, errCode)
			})
		})
	}

	// The project belongs to an archived parent project
	t.Run("archived parent project", func(t *testing.T) {
		t.Run("not editable", func(t *testing.T) {
			_, err := testProjectHandler.testUpdateWithUser(nil, map[string]string{"project": "21"}, `{"title":"TestIpsum","is_archived":true}`)
			require.Error(t, err)
			assertHandlerErrorCode(t, err, models.ErrCodeProjectIsArchived)
		})
		t.Run("no new tickets", func(t *testing.T) {
			_, err := testTicketHandler.testCreateWithUser(nil, map[string]string{"project": "21"}, `{"title":"Lorem"}`)
			require.Error(t, err)
			assertHandlerErrorCode(t, err, models.ErrCodeProjectIsArchived)
		})
		t.Run("not unarchivable", func(t *testing.T) {
			_, err := testProjectHandler.testUpdateWithUser(nil, map[string]string{"project": "21"}, `{"title":"LoremIpsum","is_archived":false}`)
			require.Error(t, err)
			assertHandlerErrorCode(t, err, models.ErrCodeParentProjectIsArchived)
		})

		t.Run("no new buckets", func(t *testing.T) {
			_, err := testBucketHandler.testCreateWithUser(nil, map[string]string{"project": "21", "view": "84"}, `{"title":"Lorem"}`)
			require.Error(t, err)
			assertHandlerErrorCode(t, err, models.ErrCodeProjectIsArchived)
		})

		ticketTests("35", models.ErrCodeProjectIsArchived, t)
	})
	// The project itself is archived
	t.Run("archived individually", func(t *testing.T) {
		t.Run("not editable", func(t *testing.T) {
			_, err := testProjectHandler.testUpdateWithUser(nil, map[string]string{"project": "22"}, `{"title":"TestIpsum","is_archived":true}`)
			require.Error(t, err)
			assertHandlerErrorCode(t, err, models.ErrCodeProjectIsArchived)
		})
		t.Run("no new tickets", func(t *testing.T) {
			_, err := testTicketHandler.testCreateWithUser(nil, map[string]string{"project": "22"}, `{"title":"Lorem"}`)
			require.Error(t, err)
			assertHandlerErrorCode(t, err, models.ErrCodeProjectIsArchived)
		})
		t.Run("no new buckets", func(t *testing.T) {
			_, err := testBucketHandler.testCreateWithUser(nil, map[string]string{"project": "22", "view": "88"}, `{"title":"Lorem"}`)
			require.Error(t, err)
			assertHandlerErrorCode(t, err, models.ErrCodeProjectIsArchived)
		})
		t.Run("unarchivable", func(t *testing.T) {
			rec, err := testProjectHandler.testUpdateWithUser(nil, map[string]string{"project": "22"}, `{"title":"LoremIpsum","is_archived":false}`)
			require.NoError(t, err)
			assert.Contains(t, rec.Body.String(), `"is_archived":false`)
		})

		ticketTests("36", models.ErrCodeProjectIsArchived, t)
	})
	// Archiving a non-archived project should work
	t.Run("archive non-archived project", func(t *testing.T) {
		rec, err := testProjectHandler.testUpdateWithUser(nil, map[string]string{"project": "1"}, `{"title":"Test1","is_archived":true}`)
		require.NoError(t, err)
		assert.Contains(t, rec.Body.String(), `"is_archived":true`)
	})
}
