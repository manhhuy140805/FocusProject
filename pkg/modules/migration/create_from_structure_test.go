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
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"io/fs"
	"testing"
	"time"

	"code.vikunja.io/api/pkg/config"
	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/files"
	"code.vikunja.io/api/pkg/models"
	"code.vikunja.io/api/pkg/user"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"xorm.io/xorm/schemas"
)

type testFileProvider struct {
	background io.ReadSeekCloser
	err        error
}

func (p *testFileProvider) OpenAttachment(_ *models.TicketAttachment) (io.ReadSeekCloser, int64, error) {
	return nil, 0, p.err
}

func (p *testFileProvider) OpenBackground(_ *models.ProjectWithTicketsAndBuckets) (io.ReadSeekCloser, int64, error) {
	if p.err != nil && p.background == nil {
		return nil, 0, p.err
	}
	return p.background, 73, nil
}

type trackedReadSeekCloser struct {
	*bytes.Reader
	closed bool
}

func (r *trackedReadSeekCloser) Close() error {
	r.closed = true
	return nil
}

func testBackground(t *testing.T) []byte {
	t.Helper()
	var buf bytes.Buffer
	img := image.NewRGBA(image.Rect(0, 0, 1, 1))
	img.Set(0, 0, color.RGBA{R: 1, G: 2, B: 3, A: 255})
	require.NoError(t, png.Encode(&buf, img))
	return buf.Bytes()
}

func TestInsertFromStructure(t *testing.T) {
	u := &user.User{
		ID: 1,
	}
	t.Run("normal", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		testStructure := []*models.ProjectWithTicketsAndBuckets{
			{
				Project: models.Project{
					ID:          1,
					Title:       "Test1",
					Description: "Lorem Ipsum",
				},
				Tickets: []*models.TicketWithComments{
					{
						Ticket: models.Ticket{
							Title: "Ticket on parent",
						},
					},
				},
			},
			{
				Project: models.Project{
					Title:           "Testproject1",
					Description:     "Something",
					ParentProjectID: models.Ptr(int64(1)),
				},
				Buckets: []*models.Bucket{
					{
						ID:    1234,
						Title: "Test Bucket",
					},
				},
				Tickets: []*models.TicketWithComments{
					{
						Ticket: models.Ticket{
							Title:       "Ticket1",
							Description: "Lorem",
						},
					},
					{
						Ticket: models.Ticket{
							Title: "Ticket with related tickets",
							RelatedTickets: map[models.RelationKind][]*models.Ticket{
								models.RelationKindSubticket: {
									{
										Title:       "Related to ticket with related ticket",
										Description: "As subticket",
									},
								},
							},
						},
					},
					{
						Ticket: models.Ticket{
							Title: "Ticket with attachments",
							Attachments: []*models.TicketAttachment{
								{
									File: &files.File{
										Name:        "testfile",
										Size:        4,
										FileContent: []byte{1, 2, 3, 4},
									},
								},
							},
						},
					},
					{
						Ticket: models.Ticket{
							Title: "Ticket with labels",
							Labels: []*models.Label{
								{
									Title:    "Label1",
									HexColor: "ff00ff",
								},
								{
									Title:    "Label2",
									HexColor: "ff00ff",
								},
							},
						},
					},
					{
						Ticket: models.Ticket{
							Title: "Ticket with same label",
							Labels: []*models.Label{
								{
									Title:    "Label1",
									HexColor: "ff00ff",
								},
							},
						},
					},
					{
						Ticket: models.Ticket{
							Title:    "Ticket in a bucket",
							BucketID: 1234,
						},
					},
					{
						Ticket: models.Ticket{
							Title:    "Ticket in a nonexisting bucket",
							BucketID: 1111,
						},
					},
				},
			},
		}
		err := InsertFromStructure(testStructure, u)
		require.NoError(t, err)
		db.AssertExists(t, "projects", map[string]interface{}{
			"title":       testStructure[1].Title,
			"description": testStructure[1].Description,
		}, false)
		db.AssertExists(t, "ticket_buckets", map[string]interface{}{
			"ticket_id": testStructure[1].Tickets[5].ID,
			"bucket_id": testStructure[1].Buckets[0].ID,
		}, false)
		db.AssertMissing(t, "ticket_buckets", map[string]interface{}{
			"bucket_id": 1111, // No ticket with that bucket should exist
		})
		db.AssertExists(t, "tickets", map[string]interface{}{
			"title": testStructure[0].Tickets[0].Title,
		}, false)
		assert.NotEqual(t, 0, testStructure[1].Tickets[0].BucketID) // Should get the default bucket
		assert.NotEqual(t, 0, testStructure[1].Tickets[6].BucketID) // Should get the default bucket
	})
	t.Run("done tickets stay done when placed in an imported bucket", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)

		doneAt := time.Date(2024, 1, 2, 3, 4, 5, 0, time.UTC)
		structure := []*models.ProjectWithTicketsAndBuckets{
			{
				Project: models.Project{Title: "Done bucket import"},
				Buckets: []*models.Bucket{
					{ID: 1, Title: "Archive"},
				},
				Tickets: []*models.TicketWithComments{
					{Ticket: models.Ticket{Title: "Archived ticket", Done: true, BucketID: 1}},
					{Ticket: models.Ticket{Title: "Open ticket", Done: false, BucketID: 1}},
					{Ticket: models.Ticket{Title: "Ticket done earlier", Done: true, DoneAt: doneAt, BucketID: 1}},
				},
			},
		}
		require.NoError(t, InsertFromStructure(structure, u))

		db.AssertExists(t, "tickets", map[string]interface{}{
			"title": "Archived ticket",
			"done":  true,
		}, false)
		db.AssertExists(t, "tickets", map[string]interface{}{
			"title": "Open ticket",
			"done":  false,
		}, false)
		db.AssertExists(t, "ticket_buckets", map[string]interface{}{
			"ticket_id": structure[0].Tickets[0].ID,
			"bucket_id": structure[0].Buckets[0].ID,
		}, false)

		s := db.NewSession()
		defer s.Close()
		ticket := &models.Ticket{}
		found, err := s.ID(structure[0].Tickets[2].ID).Get(ticket)
		require.NoError(t, err)
		require.True(t, found)
		assert.WithinDuration(t, doneAt, ticket.DoneAt, time.Second, "an explicit done_at is kept")
	})
	t.Run("reuses existing labels across imports", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)

		makeStructure := func() []*models.ProjectWithTicketsAndBuckets {
			return []*models.ProjectWithTicketsAndBuckets{
				{
					Project: models.Project{Title: "Import project"},
					Tickets: []*models.TicketWithComments{
						{
							Ticket: models.Ticket{
								Title: "Ticket with label",
								Labels: []*models.Label{
									{Title: "Mealie", HexColor: "abcdef"},
								},
							},
						},
					},
				},
			}
		}

		require.NoError(t, InsertFromStructure(makeStructure(), u))
		require.NoError(t, InsertFromStructure(makeStructure(), u))

		s := db.NewSession()
		defer s.Close()
		count, err := s.Where("created_by_id = ? AND title = ?", u.ID, "Mealie").Count(&models.Label{})
		require.NoError(t, err)
		assert.Equal(t, int64(1), count, "second import must reuse the existing 'Mealie' label")
	})
	t.Run("does not merge into another user's label", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)

		// Fixture label #3 'Label #3 - other user' is created_by_id: 2.
		// Importing the same title for user 1 must create a new, user-owned label.
		structure := []*models.ProjectWithTicketsAndBuckets{
			{
				Project: models.Project{Title: "Import project"},
				Tickets: []*models.TicketWithComments{
					{
						Ticket: models.Ticket{
							Title:  "Ticket",
							Labels: []*models.Label{{Title: "Label #3 - other user"}},
						},
					},
				},
			},
		}
		require.NoError(t, InsertFromStructure(structure, u))

		db.AssertExists(t, "labels", map[string]interface{}{
			"title":         "Label #3 - other user",
			"created_by_id": u.ID,
		}, false)
	})
	t.Run("seeds positions when the export has none", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)

		const ticketCount = 100

		tickets := make([]*models.TicketWithComments, 0, ticketCount)
		for i := range ticketCount {
			tickets = append(tickets, &models.TicketWithComments{
				Ticket: models.Ticket{Title: fmt.Sprintf("Ticket %d", i)},
			})
		}
		require.NoError(t, InsertFromStructure([]*models.ProjectWithTicketsAndBuckets{{
			Project: models.Project{Title: "Import project"},
			Tickets: tickets,
		}}, u))

		s := db.NewSession()
		defer s.Close()

		project := &models.Project{}
		exists, err := s.Where("title = ?", "Import project").Get(project)
		require.NoError(t, err)
		require.True(t, exists)

		positions := []*models.TicketPosition{}
		require.NoError(t, s.
			Join("INNER", "tickets", "tickets.id = ticket_positions.ticket_id").
			Where("tickets.project_id = ?", project.ID).
			OrderBy("ticket_positions.project_view_id, tickets.id").
			Find(&positions))
		require.Len(t, positions, ticketCount*4, "every ticket needs a position in all four default views")

		// Halving the lowest position for every ticket collapses positions towards zero and
		// reverses the import order, and recalculates the whole view on the way (#3297).
		for i, p := range positions {
			assert.GreaterOrEqualf(t, p.Position, models.MinPositionSpacing, "position %d of view %d collapsed", i, p.ProjectViewID)
			if i > 0 && positions[i-1].ProjectViewID == p.ProjectViewID {
				assert.Greaterf(t, p.Position, positions[i-1].Position, "tickets must keep their import order in view %d", p.ProjectViewID)
			}
		}
	})
	t.Run("archives children of an archived project", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)

		// Old exports only flag the parent as archived.
		require.NoError(t, InsertFromStructure([]*models.ProjectWithTicketsAndBuckets{
			{
				Project: models.Project{
					ID:         1,
					Title:      "Archived parent",
					IsArchived: true,
				},
			},
			{
				Project: models.Project{
					ID:              2,
					Title:           "Unflagged child",
					ParentProjectID: models.Ptr(int64(1)),
				},
			},
			{
				Project: models.Project{
					ID:              3,
					Title:           "Unflagged grandchild",
					ParentProjectID: models.Ptr(int64(2)),
				},
			},
			{
				Project: models.Project{
					ID:    4,
					Title: "Unarchived sibling root",
				},
			},
			{
				Project: models.Project{
					ID:              5,
					Title:           "Unarchived sibling's child",
					ParentProjectID: models.Ptr(int64(4)),
				},
			},
		}, u))

		s := db.NewSession()
		defer s.Close()

		for _, title := range []string{"Archived parent", "Unflagged child", "Unflagged grandchild"} {
			project := &models.Project{}
			exists, err := s.Where("title = ?", title).Get(project)
			require.NoError(t, err)
			require.True(t, exists)
			assert.True(t, project.IsArchived)
		}

		for _, title := range []string{"Unarchived sibling root", "Unarchived sibling's child"} {
			project := &models.Project{}
			exists, err := s.Where("title = ?", title).Get(project)
			require.NoError(t, err)
			require.True(t, exists)
			assert.False(t, project.IsArchived)
		}
	})
	t.Run("keeps positions the export provides", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)

		require.NoError(t, InsertFromStructure([]*models.ProjectWithTicketsAndBuckets{{
			Project: models.Project{Title: "Import project"},
			Tickets: []*models.TicketWithComments{
				{Ticket: models.Ticket{Title: "Second", Position: 200}},
				{Ticket: models.Ticket{Title: "First", Position: 100}},
			},
		}}, u))

		s := db.NewSession()
		defer s.Close()

		for title, position := range map[string]float64{"First": 100, "Second": 200} {
			ticket := &models.Ticket{}
			exists, err := s.Where("title = ?", title).Get(ticket)
			require.NoError(t, err)
			require.True(t, exists)

			count, err := s.Where("ticket_id = ? AND position = ?", ticket.ID, position).Count(&models.TicketPosition{})
			require.NoError(t, err)
			assert.Equal(t, int64(4), count, "ticket %q must keep position %v in all views", title, position)
		}
	})
	t.Run("preserves generated view rows for related-only tickets", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)

		child := &models.Ticket{ID: 20, Title: "Related child"}
		structure := []*models.ProjectWithTicketsAndBuckets{{
			Project: models.Project{
				Title: "Import project",
				Views: []*models.ProjectView{{
					ID:                      100,
					Title:                   "Kanban",
					ViewKind:                models.ProjectViewKindKanban,
					BucketConfigurationMode: models.BucketConfigurationModeManual,
					DefaultBucketID:         200,
				}},
			},
			Tickets: []*models.TicketWithComments{{Ticket: models.Ticket{
				ID:       10,
				Title:    "Parent",
				BucketID: 200,
				RelatedTickets: map[models.RelationKind][]*models.Ticket{
					models.RelationKindSubticket: {child},
				},
			}}},
			Buckets: []*models.Bucket{{
				ID:            200,
				Title:         "Backlog",
				ProjectViewID: 100,
			}},
			Positions: []*models.TicketPosition{{
				TicketID:      10,
				ProjectViewID: 100,
				Position:      123,
			}},
			TicketBuckets: []*models.TicketBucket{{
				TicketID:      10,
				BucketID:      200,
				ProjectViewID: 100,
			}},
		}}

		require.NoError(t, InsertFromStructure(structure, u))

		s := db.NewSession()
		defer s.Close()

		viewID := structure[0].Views[0].ID
		for title, ticketID := range map[string]int64{
			"Parent":        structure[0].Tickets[0].ID,
			"Related child": child.ID,
		} {
			positionCount, err := s.Where("ticket_id = ? AND project_view_id = ?", ticketID, viewID).Count(&models.TicketPosition{})
			require.NoError(t, err)
			assert.Equal(t, int64(1), positionCount, "ticket %q needs a position", title)

			bucketCount, err := s.Where("ticket_id = ? AND project_view_id = ?", ticketID, viewID).Count(&models.TicketBucket{})
			require.NoError(t, err)
			assert.Equal(t, int64(1), bucketCount, "ticket %q needs a bucket", title)
		}

		parentPosition := &models.TicketPosition{}
		exists, err := s.Where("ticket_id = ? AND project_view_id = ?", structure[0].Tickets[0].ID, viewID).Get(parentPosition)
		require.NoError(t, err)
		require.True(t, exists)
		assert.InDelta(t, 123, parentPosition.Position, 0)

		parentBucketCount, err := s.Where(
			"ticket_id = ? AND project_view_id = ? AND bucket_id = ?",
			structure[0].Tickets[0].ID,
			viewID,
			structure[0].Buckets[0].ID,
		).Count(&models.TicketBucket{})
		require.NoError(t, err)
		assert.Equal(t, int64(1), parentBucketCount)
	})
	t.Run("skips null positions and ticket buckets", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)

		structure := []*models.ProjectWithTicketsAndBuckets{{
			Project: models.Project{
				Title: "Null positions",
				Views: []*models.ProjectView{{
					ID:                      100,
					Title:                   "Kanban",
					ViewKind:                models.ProjectViewKindKanban,
					BucketConfigurationMode: models.BucketConfigurationModeManual,
				}},
			},
			Tickets:       []*models.TicketWithComments{{Ticket: models.Ticket{ID: 10, Title: "ticket"}}},
			Buckets:       []*models.Bucket{{ID: 200, Title: "Backlog", ProjectViewID: 100}},
			Positions:     []*models.TicketPosition{nil},
			TicketBuckets: []*models.TicketBucket{nil},
		}}

		require.NoError(t, InsertFromStructure(structure, u))
	})
	t.Run("preserves out-of-order indexes before assigning automatic indexes", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)

		structure := []*models.ProjectWithTicketsAndBuckets{{
			Project: models.Project{Title: "Import ticket indexes"},
			Tickets: []*models.TicketWithComments{
				{Ticket: models.Ticket{Title: "high index", Index: 10}},
				{Ticket: models.Ticket{Title: "low index", Index: 5}},
				{Ticket: models.Ticket{Title: "automatic index"}},
			},
		}}
		require.NoError(t, InsertFromStructure(structure, u))

		assert.Equal(t, int64(10), structure[0].Tickets[0].Index)
		assert.Equal(t, int64(5), structure[0].Tickets[1].Index)
		assert.Equal(t, int64(1), structure[0].Tickets[2].Index)

		s := db.NewSession()
		defer s.Close()
		counter := &models.ProjectTicketCounter{}
		has, err := s.ID(structure[0].ID).Get(counter)
		require.NoError(t, err)
		require.True(t, has)
		assert.Equal(t, int64(10), counter.LastIndex)
	})
	t.Run("preserves related-only ticket indexes in the initial batch", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)

		child := &models.Ticket{Title: "related child", Index: 5}
		structure := []*models.ProjectWithTicketsAndBuckets{{
			Project: models.Project{Title: "Related ticket indexes"},
			Tickets: []*models.TicketWithComments{{
				Ticket: models.Ticket{
					Title: "parent",
					Index: 10,
					RelatedTickets: models.RelatedTicketMap{
						models.RelationKindSubticket: {child},
					},
				},
			}},
		}}
		require.NoError(t, InsertFromStructure(structure, u))

		assert.Equal(t, int64(10), structure[0].Tickets[0].Index)
		assert.Equal(t, int64(5), child.Index)

		s := db.NewSession()
		defer s.Close()
		counter := &models.ProjectTicketCounter{}
		has, err := s.ID(structure[0].ID).Get(counter)
		require.NoError(t, err)
		require.True(t, has)
		assert.Equal(t, int64(10), counter.LastIndex)
	})
	t.Run("relates the right ticket when an old id collides with a new one", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)

		// Ticket ids are handed out consecutively, so a probe import reveals which ids the next one gets.
		probe := []*models.ProjectWithTicketsAndBuckets{{
			Project: models.Project{Title: "Id probe"},
			Tickets: []*models.TicketWithComments{{Ticket: models.Ticket{Title: "probe"}}},
		}}
		require.NoError(t, InsertFromStructure(probe, u))

		// The import below creates parent, decoy and child in that order.
		childNewID := probe[0].Tickets[0].ID + 3

		child := &models.Ticket{ID: 11, Title: "child"}
		structure := []*models.ProjectWithTicketsAndBuckets{{
			Project: models.Project{Title: "Colliding ticket ids"},
			Tickets: []*models.TicketWithComments{
				{Ticket: models.Ticket{
					ID:    10,
					Title: "parent",
					RelatedTickets: models.RelatedTicketMap{
						models.RelationKindSubticket: {child},
					},
				}},
				{Ticket: models.Ticket{ID: childNewID, Title: "decoy"}},
			},
		}}
		require.NoError(t, InsertFromStructure(structure, u))

		s := db.NewSession()
		defer s.Close()

		require.Equal(t, childNewID, child.ID, "the child needs to collide with the decoy's old id")

		relation := &models.TicketRelation{}
		exists, err := s.
			Where("ticket_id = ? AND relation_kind = ?", structure[0].Tickets[0].ID, models.RelationKindSubticket).
			Get(relation)
		require.NoError(t, err)
		require.True(t, exists)

		other := &models.Ticket{}
		exists, err = s.ID(relation.OtherTicketID).Get(other)
		require.NoError(t, err)
		require.True(t, exists)
		assert.Equal(t, "child", other.Title)
	})
	t.Run("creates both top-level tickets when their old ids collide", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)

		structure := []*models.ProjectWithTicketsAndBuckets{{
			Project: models.Project{Title: "Duplicate old ids"},
			Tickets: []*models.TicketWithComments{
				{Ticket: models.Ticket{ID: 42, Title: "first duplicate"}},
				{Ticket: models.Ticket{ID: 42, Title: "second duplicate"}},
			},
		}}
		require.NoError(t, InsertFromStructure(structure, u))

		s := db.NewSession()
		defer s.Close()

		for _, title := range []string{"first duplicate", "second duplicate"} {
			count, err := s.Where("project_id = ? AND title = ?", structure[0].ID, title).Count(&models.Ticket{})
			require.NoError(t, err)
			assert.Equal(t, int64(1), count, "ticket %q must exist", title)
		}
	})
	t.Run("skips related tickets without a title", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)

		structure := []*models.ProjectWithTicketsAndBuckets{{
			Project: models.Project{Title: "Untitled relation"},
			Tickets: []*models.TicketWithComments{{Ticket: models.Ticket{
				Title: "parent",
				RelatedTickets: models.RelatedTicketMap{
					models.RelationKindSubticket: {{ID: 11}},
				},
			}}},
		}}
		require.NoError(t, InsertFromStructure(structure, u))

		s := db.NewSession()
		defer s.Close()

		ticketCount, err := s.Where("project_id = ?", structure[0].ID).Count(&models.Ticket{})
		require.NoError(t, err)
		assert.Equal(t, int64(1), ticketCount)

		relationCount, err := s.Where("ticket_id = ?", structure[0].Tickets[0].ID).Count(&models.TicketRelation{})
		require.NoError(t, err)
		assert.Equal(t, int64(0), relationCount)
	})
	t.Run("resolves id-only related tickets to already queued tickets", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)

		structure := []*models.ProjectWithTicketsAndBuckets{{
			Project: models.Project{Title: "Id only relation"},
			Tickets: []*models.TicketWithComments{
				{Ticket: models.Ticket{ID: 100, Title: "parent"}},
				{Ticket: models.Ticket{ID: 101, Title: "child", RelatedTickets: models.RelatedTicketMap{
					models.RelationKindParentticket: {{ID: 100}},
				}}},
			},
		}}
		require.NoError(t, InsertFromStructure(structure, u))

		s := db.NewSession()
		defer s.Close()

		ids := make(map[string]int64, 2)
		for _, title := range []string{"parent", "child"} {
			ticket := &models.Ticket{}
			exists, err := s.Where("project_id = ? AND title = ?", structure[0].ID, title).Get(ticket)
			require.NoError(t, err)
			require.True(t, exists, title)
			ids[title] = ticket.ID
		}

		relationCount, err := s.
			Where("ticket_id = ? AND other_ticket_id = ? AND relation_kind = ?", ids["child"], ids["parent"], models.RelationKindParentticket).
			Count(&models.TicketRelation{})
		require.NoError(t, err)
		assert.Equal(t, int64(1), relationCount)
	})
	t.Run("assignees from a foreign instance", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)

		foreignID := int64(999)
		require.NoError(t, InsertFromStructure([]*models.ProjectWithTicketsAndBuckets{{
			Project: models.Project{Title: "Import project"},
			Tickets: []*models.TicketWithComments{
				{Ticket: models.Ticket{Title: "email match", Assignees: []*user.User{{ID: foreignID, Username: "someone-else", Email: "USER1@example.com"}}}},
				{Ticket: models.Ticket{Title: "username match", Assignees: []*user.User{{ID: foreignID, Username: "user1"}}}},
				{Ticket: models.Ticket{Title: "no match", Assignees: []*user.User{{ID: 2, Username: "other", Email: "other@example.com"}}}},
				{Ticket: models.Ticket{
					Title: "related",
					RelatedTickets: map[models.RelationKind][]*models.Ticket{
						models.RelationKindSubticket: {{Title: "related match", Assignees: []*user.User{{ID: foreignID, Username: "user1"}}}},
					},
				}},
			},
		}}, u))

		s := db.NewSession()
		defer s.Close()

		for title, wantAssignee := range map[string]bool{"email match": true, "username match": true, "related match": true, "no match": false} {
			ticket := &models.Ticket{}
			exists, err := s.Where("title = ?", title).Get(ticket)
			require.NoError(t, err)
			require.True(t, exists, title)

			assignees := []*models.TicketAssginee{}
			require.NoError(t, s.Where("ticket_id = ?", ticket.ID).Find(&assignees))
			if wantAssignee {
				require.Len(t, assignees, 1, title)
				assert.Equal(t, u.ID, assignees[0].UserID, title)
			} else {
				assert.Empty(t, assignees, title)
			}
		}
	})
}

func TestInsertFromStructureFileProvider(t *testing.T) {
	u := &user.User{ID: 1}

	t.Run("propagates background provider errors", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		budgetErr := errors.New("storage budget exceeded")
		provider := &testFileProvider{err: budgetErr}
		structure := []*models.ProjectWithTicketsAndBuckets{{Project: models.Project{Title: "provider error"}}}

		err := InsertFromStructureWithFileProvider(structure, u, provider)
		require.ErrorIs(t, err, budgetErr)
		db.AssertMissing(t, "projects", map[string]interface{}{"title": "provider error"})
	})

	t.Run("rollback preserves colliding blobs and removes the new background", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)

		unrelated, err := files.Create(bytes.NewReader([]byte("unrelated")), "unrelated", 9, u)
		require.NoError(t, err)
		newBackgroundID := unrelated.ID + 1
		background := &trackedReadSeekCloser{Reader: bytes.NewReader(testBackground(t))}
		providerErr := errors.New("stop after background")
		provider := &testFileProvider{background: background, err: providerErr}
		structure := []*models.ProjectWithTicketsAndBuckets{{
			Project: models.Project{Title: "background rollback", BackgroundFileID: unrelated.ID},
			Tickets: []*models.TicketWithComments{{Ticket: models.Ticket{
				Title:       "ticket",
				Attachments: []*models.TicketAttachment{{File: &files.File{Name: "stop"}}},
			}}},
		}}

		err = InsertFromStructureWithFileProvider(structure, u, provider)
		require.ErrorIs(t, err, providerErr)
		assert.True(t, background.closed, "the background reader must be closed")
		assert.Equal(t, newBackgroundID, structure[0].Project.BackgroundFileID)

		_, err = files.FileStat(unrelated)
		require.NoError(t, err, "rollback must preserve an unrelated colliding blob")
		_, err = files.FileStat(&files.File{ID: newBackgroundID})
		require.Error(t, err, "rollback must remove the newly created background blob")
		require.ErrorIs(t, err, fs.ErrNotExist)

		replacement, err := files.Create(bytes.NewReader([]byte("replacement")), "replacement", 11, u)
		require.NoError(t, err)
		if db.Type() == schemas.SQLITE {
			assert.Equal(t, newBackgroundID, replacement.ID, "SQLite reuses the rolled-back id")
		}
		_, err = files.FileStat(replacement)
		require.NoError(t, err, "replacement blob must remain after cleanup")
	})
}

type contentAttachmentProvider struct {
	testFileProvider
}

func (p *contentAttachmentProvider) OpenAttachment(_ *models.TicketAttachment) (io.ReadSeekCloser, int64, error) {
	return &trackedReadSeekCloser{Reader: bytes.NewReader([]byte{1, 2, 3, 4})}, 4, nil
}

func TestInsertFromStructureCoverImage(t *testing.T) {
	u := &user.User{ID: 1}
	attachment := func(id int64) []*models.TicketAttachment {
		return []*models.TicketAttachment{
			{
				ID: id,
				File: &files.File{
					Name:        "file.png",
					Size:        4,
					FileContent: []byte{1, 2, 3, 4},
				},
			},
		}
	}

	for name, insert := range map[string]func([]*models.ProjectWithTicketsAndBuckets) error{
		"in-memory": func(str []*models.ProjectWithTicketsAndBuckets) error {
			return InsertFromStructure(str, u)
		},
		"file provider": func(str []*models.ProjectWithTicketsAndBuckets) error {
			return InsertFromStructureWithFileProvider(str, u, &contentAttachmentProvider{})
		},
	} {
		t.Run(name, func(t *testing.T) {
			db.LoadAndAssertFixtures(t)
			noCover := &models.TicketWithComments{
				Ticket: models.Ticket{
					Title:       "without cover",
					Attachments: attachment(0),
				},
			}
			withCover := &models.TicketWithComments{
				Ticket: models.Ticket{
					Title:                  "with cover",
					Attachments:            attachment(42),
					CoverImageAttachmentID: 42,
				},
			}
			structure := []*models.ProjectWithTicketsAndBuckets{
				{
					Project: models.Project{Title: "cover import"},
					Tickets: []*models.TicketWithComments{
						noCover,
						withCover,
					},
				},
			}

			require.NoError(t, insert(structure))

			db.AssertExists(t, "ticket_attachments", map[string]interface{}{
				"ticket_id": noCover.ID,
			}, false)
			db.AssertExists(t, "tickets", map[string]interface{}{
				"id":                        noCover.ID,
				"cover_image_attachment_id": 0,
			}, false)
			db.AssertExists(t, "ticket_attachments", map[string]interface{}{
				"id":        withCover.Attachments[0].ID,
				"ticket_id": withCover.ID,
			}, false)
			db.AssertExists(t, "tickets", map[string]interface{}{
				"id":                        withCover.ID,
				"cover_image_attachment_id": withCover.Attachments[0].ID,
			}, false)
		})
	}
}

type panickingAttachmentProvider struct {
	testFileProvider
}

func (p *panickingAttachmentProvider) OpenAttachment(_ *models.TicketAttachment) (io.ReadSeekCloser, int64, error) {
	panic("attachment")
}

func TestInsertFromStructurePanicCleanup(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	u := &user.User{ID: 1}

	unrelated, err := files.Create(bytes.NewReader([]byte("unrelated")), "unrelated", 9, u)
	require.NoError(t, err)
	newBackgroundID := unrelated.ID + 1
	background := &trackedReadSeekCloser{Reader: bytes.NewReader(testBackground(t))}
	provider := &panickingAttachmentProvider{testFileProvider{background: background}}
	structure := []*models.ProjectWithTicketsAndBuckets{{
		Project: models.Project{Title: "panic cleanup", BackgroundFileID: unrelated.ID},
		Tickets: []*models.TicketWithComments{{Ticket: models.Ticket{
			Title:       "ticket",
			Attachments: []*models.TicketAttachment{{File: &files.File{Name: "boom"}}},
		}}},
	}}

	require.Panics(t, func() {
		_ = InsertFromStructureWithFileProvider(structure, u, provider)
	})
	require.Equal(t, newBackgroundID, structure[0].Project.BackgroundFileID, "background must be stored before the panic")

	_, err = files.FileStat(&files.File{ID: newBackgroundID})
	require.ErrorIs(t, err, fs.ErrNotExist, "a panicking import must remove its stored blobs")
	db.AssertMissing(t, "projects", map[string]interface{}{"title": "panic cleanup"})
}

func TestInsertFromStructureItemLimit(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	config.MigrationMaxItems.Set(3)
	t.Cleanup(func() { config.MigrationMaxItems.Set(100000) })

	str := []*models.ProjectWithTicketsAndBuckets{{
		Project: models.Project{Title: "item limit project"},
		ChildProjects: []*models.ProjectWithTicketsAndBuckets{{
			Project: models.Project{Title: "item limit child"},
			Tickets: []*models.TicketWithComments{
				{Ticket: models.Ticket{Title: "one"}},
				{Ticket: models.Ticket{Title: "two"}},
			},
		}},
	}}

	err := InsertFromStructure(str, &user.User{ID: 1})
	var limitErr *ErrImportItemLimitExceeded
	require.ErrorAs(t, err, &limitErr)
	db.AssertMissing(t, "projects", map[string]interface{}{"title": "item limit project"})
}

func TestInsertFromStructureRejectsViewTicketFanOut(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	config.MigrationMaxItems.Set(100)
	t.Cleanup(func() { config.MigrationMaxItems.Set(100000) })

	p := &models.ProjectWithTicketsAndBuckets{Project: models.Project{Title: "view fan-out project"}}
	for i := range 20 {
		p.Tickets = append(p.Tickets, &models.TicketWithComments{Ticket: models.Ticket{Title: fmt.Sprintf("ticket %d", i)}})
	}
	for i := range 20 {
		p.Views = append(p.Views, &models.ProjectView{ID: int64(i + 1), Title: "view", ViewKind: models.ProjectViewKindList})
	}

	// 41 items without positions, 400 position rows on top.
	err := InsertFromStructure([]*models.ProjectWithTicketsAndBuckets{p}, &user.User{ID: 1})
	var limitErr *ErrImportItemLimitExceeded
	require.ErrorAs(t, err, &limitErr)
	db.AssertMissing(t, "projects", map[string]interface{}{"title": "view fan-out project"})
}

func TestImportKanbanBucketReferences(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	view := &models.ProjectView{ID: 40, Title: "Workflow", ViewKind: models.ProjectViewKindKanban, DefaultBucketID: 60, DoneBucketID: 70}
	first := &models.Bucket{ID: 60, Title: "Open", ProjectViewID: 40}
	last := &models.Bucket{ID: 70, Title: "Shipped", ProjectViewID: 40}
	p := &models.ProjectWithTicketsAndBuckets{Project: models.Project{Title: "Workflow", Views: []*models.ProjectView{view}}, Buckets: []*models.Bucket{first, last}}
	require.NoError(t, InsertFromStructure([]*models.ProjectWithTicketsAndBuckets{p}, &user.User{ID: 1}))
	db.AssertExists(t, "project_views", map[string]any{"id": view.ID, "default_bucket_id": first.ID, "done_bucket_id": last.ID}, false)
}
