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

package commands

import (
	"testing"

	"code.vikunja.io/veans/internal/client"
)

func TestIsReady(t *testing.T) {
	const todoBucket int64 = 11
	const viewID int64 = 7

	cases := []struct {
		name   string
		ticket *client.Ticket
		want   bool
	}{
		{
			name: "in todo, no relations -> ready",
			ticket: &client.Ticket{
				ID:      1,
				Buckets: []*client.Bucket{{ID: todoBucket, ProjectViewID: viewID}},
			},
			want: true,
		},
		{
			name: "subticket with only parentticket + blocking -> ready",
			ticket: &client.Ticket{
				ID:      2,
				Buckets: []*client.Bucket{{ID: todoBucket, ProjectViewID: viewID}},
				RelatedTickets: map[string][]*client.Ticket{
					"parentticket": {{ID: 1, Done: false}},
					"blocking":     {{ID: 3, Done: false}},
				},
			},
			want: true,
		},
		{
			name: "blocked by incomplete ticket -> not ready",
			ticket: &client.Ticket{
				ID:      3,
				Buckets: []*client.Bucket{{ID: todoBucket, ProjectViewID: viewID}},
				RelatedTickets: map[string][]*client.Ticket{
					"blocked": {{ID: 2, Done: false}},
				},
			},
			want: false,
		},
		{
			name: "blocked by completed ticket -> ready",
			ticket: &client.Ticket{
				ID:      3,
				Buckets: []*client.Bucket{{ID: todoBucket, ProjectViewID: viewID}},
				RelatedTickets: map[string][]*client.Ticket{
					"blocked": {{ID: 2, Done: true}},
				},
			},
			want: true,
		},
		{
			name: "blocked by scrapped ticket -> ready",
			ticket: &client.Ticket{
				ID:      3,
				Buckets: []*client.Bucket{{ID: todoBucket, ProjectViewID: viewID}},
				RelatedTickets: map[string][]*client.Ticket{
					"blocked": {{ID: 99, Done: false}},
				},
			},
			want: true,
		},
		{
			name: "done ticket -> not ready",
			ticket: &client.Ticket{
				ID:      4,
				Done:    true,
				Buckets: []*client.Bucket{{ID: todoBucket, ProjectViewID: viewID}},
			},
			want: false,
		},
		{
			name: "in another bucket -> not ready",
			ticket: &client.Ticket{
				ID:      5,
				Buckets: []*client.Bucket{{ID: 99, ProjectViewID: viewID}},
			},
			want: false,
		},
		{
			name: "blocked by mix of done and incomplete -> not ready",
			ticket: &client.Ticket{
				ID:      6,
				Buckets: []*client.Bucket{{ID: todoBucket, ProjectViewID: viewID}},
				RelatedTickets: map[string][]*client.Ticket{
					"blocked": {{ID: 7, Done: true}, {ID: 8, Done: false}},
				},
			},
			want: false,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := isReady(tc.ticket, todoBucket, viewID, map[int64]bool{99: true}); got != tc.want {
				t.Fatalf("isReady = %v, want %v", got, tc.want)
			}
		})
	}
}

// TestIsReady_SubticketWithBlockedSibling pins the scenario from the bug
// report: two tickets share a parent; one has no "blocked" entry and is
// ready; the other is blocked by the first and is not ready. Once the
// first completes, the second becomes ready.
func TestIsReady_SubticketWithBlockedSibling(t *testing.T) {
	const todoBucket int64 = 11
	const viewID int64 = 7
	bucket := []*client.Bucket{{ID: todoBucket, ProjectViewID: viewID}}

	// Ticket #2: subticket of #1, blocks #3. No "blocked" relations of its own.
	ticketTwo := &client.Ticket{
		ID: 2, Done: false, Buckets: bucket,
		RelatedTickets: map[string][]*client.Ticket{
			"parentticket": {{ID: 1, Done: false}},
			"blocking":     {{ID: 3, Done: false}},
		},
	}
	// Ticket #3: subticket of #1, blocked by #2.
	ticketThree := &client.Ticket{
		ID: 3, Done: false, Buckets: bucket,
		RelatedTickets: map[string][]*client.Ticket{
			"parentticket": {{ID: 1, Done: false}},
			"blocked":      {{ID: 2, Done: false}},
		},
	}

	if !isReady(ticketTwo, todoBucket, viewID, nil) {
		t.Fatal("ticket #2 should be ready (no incomplete blockers)")
	}
	if isReady(ticketThree, todoBucket, viewID, nil) {
		t.Fatal("ticket #3 should not be ready (blocked by incomplete #2)")
	}

	// Now complete #2 and reflect that in #3's relation snapshot.
	ticketThree.RelatedTickets["blocked"][0].Done = true
	if !isReady(ticketThree, todoBucket, viewID, nil) {
		t.Fatal("ticket #3 should be ready once #2 is done")
	}
}
