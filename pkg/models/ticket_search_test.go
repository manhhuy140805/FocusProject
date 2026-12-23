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
	"strconv"
	"testing"

	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/user"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"xorm.io/xorm"
)

func TestKanbanViewBucketFiltering(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	s := db.NewSession()
	defer s.Close()

	view, err := GetProjectViewByID(s, 4)
	require.NoError(t, err)

	project, err := GetProjectSimpleByID(s, view.ProjectID)
	require.NoError(t, err)

	buckets, err := GetTicketsInBucketsForView(s, view, []*Project{project}, &ticketSearchOptions{}, &user.User{ID: 1})
	require.NoError(t, err)

	ticketBuckets := map[int64][]int64{}
	for _, b := range buckets {
		for _, tsk := range b.Tickets {
			ticketBuckets[tsk.ID] = append(ticketBuckets[tsk.ID], b.ID)
		}
	}

	for tid, bs := range ticketBuckets {
		assert.Lenf(t, bs, 1, "ticket %d appears in multiple buckets: %v", tid, bs)
	}

	for _, id := range []int64{40, 41, 42, 43, 44, 45, 46} {
		assert.NotContains(t, ticketBuckets, id)
	}
}

// TestTicketSearchRelevanceRanking verifies that a multi-word search ranks the ticket
// matching all words above tickets matching only some. The ranking uses ParadeDB's
// relevance score and is therefore only enforced on ParadeDB; on other databases
// we only assert that the matching tickets are returned (no order guarantee),
// keeping the test green across the whole CI database matrix.
func TestTicketSearchRelevanceRanking(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	s := db.NewSession()
	defer s.Close()

	usr := &user.User{ID: 1}

	allWords := &Ticket{Title: "Backup server migration", ProjectID: 1}
	require.NoError(t, allWords.Create(s, usr))
	oneWordA := &Ticket{Title: "Backup of old files", ProjectID: 1}
	require.NoError(t, oneWordA.Create(s, usr))
	oneWordB := &Ticket{Title: "server room booking", ProjectID: 1}
	require.NoError(t, oneWordB.Create(s, usr))
	// Created last on purpose: it has the highest id, so the default id-asc order
	// would place it after the one-word matches. It ranking above them can only
	// come from relevance scoring, not from the fallback ordering.
	lateAllWords := &Ticket{Title: "server backup checklist", ProjectID: 1}
	require.NoError(t, lateAllWords.Create(s, usr))

	assertRelevanceRanked := func(t *testing.T, tc *TicketCollection) {
		pos := searchTicketPositions(t, s, usr, tc, "backup server")

		require.Contains(t, pos, allWords.ID, "the ticket matching all words should be returned")

		if db.ParadeDBAvailable() {
			// Compare only the tickets created by this test so fixture tickets (present
			// or future) matching the search cannot break the order assertions.
			for _, id := range []int64{oneWordA.ID, oneWordB.ID, lateAllWords.ID} {
				require.Contains(t, pos, id, "all created tickets should match the search")
			}
			for _, allw := range []int64{allWords.ID, lateAllWords.ID} {
				for _, onew := range []int64{oneWordA.ID, oneWordB.ID} {
					assert.Less(t, pos[allw], pos[onew], "tickets matching all query words should rank above one-word matches by relevance")
				}
			}
		}
	}

	// Without a view: plain "tickets.*, pdb.score(tickets.id)" select.
	t.Run("no view", func(t *testing.T) {
		assertRelevanceRanked(t, &TicketCollection{ProjectID: 1})
	})

	// With a view: exercises the ticket_positions LEFT JOIN, which adds
	// ticket_positions.position to the DISTINCT select alongside pdb.score(tickets.id).
	t.Run("list view", func(t *testing.T) {
		assertRelevanceRanked(t, &TicketCollection{ProjectID: 1, ProjectViewID: 1})
	})

	// An explicit sort_by must win over relevance: with `id desc` the lowest-id
	// ticket (allWords) ranks last, the opposite of what relevance ranking would do.
	// This locks the contract that user-provided sorting disables relevance
	// ranking even on ParadeDB. Only ParadeDB's per-token search matches all
	// three tickets, so the ordering contract is only asserted there (other
	// databases ILIKE the whole phrase and match a different subset).
	t.Run("explicit sort disables relevance ranking", func(t *testing.T) {
		if !db.ParadeDBAvailable() {
			t.Skip("relevance ranking only applies on ParadeDB")
		}

		pos := searchTicketPositions(t, s, usr, &TicketCollection{
			ProjectID: 1,
			SortBy:    []string{"id"},
			OrderBy:   []string{"desc"},
		}, "backup server")

		for _, id := range []int64{allWords.ID, oneWordA.ID, oneWordB.ID} {
			require.Contains(t, pos, id, "all created tickets should match the search")
		}
		assert.Less(t, pos[oneWordB.ID], pos[oneWordA.ID], "tickets must follow the explicit id-desc sort, not relevance")
		assert.Less(t, pos[oneWordA.ID], pos[allWords.ID], "the all-words match (lowest id) ranks last under id-desc, proving relevance was not applied")
	})

	// The all-projects scope appends the Favorites pseudo-project whenever the user
	// has any favorited ticket (fixtures give user 1 tickets 1 and 15). Both live in
	// projects the user can access, so the favorites arm is redundant, gets dropped
	// and the global search stays relevance-ranked.
	t.Run("global search with in-scope favorites", func(t *testing.T) {
		assertRelevanceRanked(t, &TicketCollection{})
	})

	// Ticket 13 lives in project 2, which user 1 cannot access: the favorites arm is
	// load-bearing, so the query keeps it and falls back to unranked ordering
	// instead of failing with an unsupported-query-shape error on ParadeDB.
	t.Run("global search with out-of-scope favorite stays unranked", func(t *testing.T) {
		outOfScopeFavorite := &Favorite{EntityID: 13, UserID: usr.ID, Kind: FavoriteKindTicket}
		_, err := s.Insert(outOfScopeFavorite)
		require.NoError(t, err)
		defer func() {
			_, err := s.Delete(outOfScopeFavorite)
			require.NoError(t, err)
		}()

		pos := searchTicketPositions(t, s, usr, &TicketCollection{}, "backup server")
		require.Contains(t, pos, allWords.ID)
	})

	// sort_by=done,relevance keeps undone tickets first and ranks by relevance within
	// each group — the quick-actions search shape. On databases that cannot score,
	// the relevance param is dropped and the done,id ordering remains.
	t.Run("explicit done and relevance sort", func(t *testing.T) {
		doneAllWords := &Ticket{Title: "Backup server runbook", ProjectID: 1, Done: true}
		require.NoError(t, doneAllWords.Create(s, usr))

		pos := searchTicketPositions(t, s, usr, &TicketCollection{
			ProjectID: 1,
			SortBy:    []string{"done", "relevance"},
		}, "backup server")

		require.Contains(t, pos, allWords.ID)
		require.Contains(t, pos, doneAllWords.ID)
		assert.Less(t, pos[allWords.ID], pos[doneAllWords.ID], "undone tickets must come before done tickets")

		if db.ParadeDBAvailable() {
			// doneAllWords matches all query words: only the done sort taking
			// precedence over its high relevance score can place it last.
			for _, undone := range []int64{allWords.ID, oneWordA.ID, oneWordB.ID, lateAllWords.ID} {
				require.Contains(t, pos, undone)
				assert.Less(t, pos[undone], pos[doneAllWords.ID], "undone tickets must come before the done all-words match")
			}
			for _, allw := range []int64{allWords.ID, lateAllWords.ID} {
				for _, onew := range []int64{oneWordA.ID, oneWordB.ID} {
					assert.Less(t, pos[allw], pos[onew], "within the undone group, all-words matches must rank above one-word matches")
				}
			}
		}
	})

	// A numeric search cannot be scored; the relevance param must be dropped
	// instead of producing an unsupported-query-shape error.
	t.Run("relevance sort with numeric search falls back", func(t *testing.T) {
		pos := searchTicketPositions(t, s, usr, &TicketCollection{
			ProjectID: 1,
			SortBy:    []string{"relevance"},
		}, "#1")
		assert.NotEmpty(t, pos)
	})
}

// TestTicketSearchMatching pins ParadeDB's matching contract: per-token matching
// across title and description, word-order independence, and fuzzy matching
// within edit distance 1 against token prefixes (fuzzy(1, t)). Other databases
// fall back to a substring match of the whole search string over each field and
// intentionally match less, so this test is ParadeDB-only.
func TestTicketSearchMatching(t *testing.T) {
	if !db.ParadeDBAvailable() {
		t.Skip("requires ParadeDB")
	}

	db.LoadAndAssertFixtures(t)
	s := db.NewSession()
	defer s.Close()

	usr := &user.User{ID: 1}

	newTicket := func(title, description string) *Ticket {
		tsk := &Ticket{Title: title, Description: description, ProjectID: 1}
		require.NoError(t, tsk.Create(s, usr))
		return tsk
	}

	helloWorld := newTicket("hello world", "")
	greenOrange := newTicket("what is going on with the green orange two", "and some other data")
	orangeTape := newTicket("orange twosided tape and so twoish", "sensible data is here to test")
	meeting := newTicket("weekly meeting notes", "discuss the quarterly budget forecast")
	ficus := newTicket("untitled chore", "watering the ficus plant")
	k8s := newTicket("kubernetes cluster maintenance", "")

	created := []*Ticket{helloWorld, greenOrange, orangeTape, meeting, ficus, k8s}

	tests := []struct {
		name   string
		search string
		want   []*Ticket
	}{
		{"prefix match", "Hell", []*Ticket{helloWorld}},
		// helloWorld matches too: fuzzy and prefix compose, "wo" is one edit
		// from "two" and a prefix of "world".
		{"prefix match across tickets", "two", []*Ticket{greenOrange, orangeTape, helloWorld}},
		{"all words in one field", "Hello World", []*Ticket{helloWorld}},
		{"typo one edit away", "Hello orld", []*Ticket{helloWorld}},
		{"typo in one of two words", "kubernets cluster", []*Ticket{k8s}},
		{"description-only match", "data", []*Ticket{greenOrange, orangeTape}},
		{"description-only single ticket", "ficus", []*Ticket{ficus}},
		{"terms split between title and description", "meeting budget", []*Ticket{meeting}},
		{"terms split across tickets' fields", "data orange", []*Ticket{greenOrange, orangeTape}},
		{"word order reversed", "orange green", []*Ticket{greenOrange, orangeTape}},
		{"word order as written", "green orange", []*Ticket{greenOrange, orangeTape}},
		{"no matching token", "xylophone", nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pos := searchTicketPositions(t, s, usr, &TicketCollection{ProjectID: 1}, tt.search)

			want := map[int64]bool{}
			for _, tsk := range tt.want {
				want[tsk.ID] = true
			}

			// Only the created tickets are asserted on, fixture matches are ignored.
			for _, tsk := range created {
				if want[tsk.ID] {
					assert.Contains(t, pos, tsk.ID, "search %q should match ticket %q", tt.search, tsk.Title)
				} else {
					assert.NotContains(t, pos, tsk.ID, "search %q should not match ticket %q", tt.search, tsk.Title)
				}
			}
		})
	}

	// Regardless of word order, the ticket matching both words must rank above
	// the ticket matching only one.
	for _, query := range []string{"green orange", "orange green"} {
		t.Run("ranking "+query, func(t *testing.T) {
			pos := searchTicketPositions(t, s, usr, &TicketCollection{ProjectID: 1}, query)
			require.Contains(t, pos, greenOrange.ID)
			require.Contains(t, pos, orangeTape.ID)
			assert.Less(t, pos[greenOrange.ID], pos[orangeTape.ID], "the ticket matching both words should rank first")
		})
	}
}

// searchTicketPositions runs a search and returns each returned ticket's position
// in the result order, keyed by ticket id.
func searchTicketPositions(t *testing.T, s *xorm.Session, usr *user.User, tc *TicketCollection, query string) map[int64]int {
	t.Helper()

	got, _, _, err := tc.ReadAll(s, usr, query, 1, 50)
	require.NoError(t, err)

	gotTickets, is := got.([]*Ticket)
	require.True(t, is)

	pos := map[int64]int{}
	for i, tsk := range gotTickets {
		pos[tsk.ID] = i
	}
	return pos
}

// TestTicketSearchTitleBoost pins the 1.5x title boost: a title match ranks above
// a description match, but never above a ticket matching more query words.
func TestTicketSearchTitleBoost(t *testing.T) {
	if !db.ParadeDBAvailable() {
		t.Skip("requires ParadeDB")
	}

	db.LoadAndAssertFixtures(t)
	s := db.NewSession()
	defer s.Close()

	usr := &user.User{ID: 1}

	titleHit := &Ticket{Title: "wombat expedition", ProjectID: 1}
	require.NoError(t, titleHit.Create(s, usr))
	descHit := &Ticket{Title: "some errand", Description: "planning the wombat visit", ProjectID: 1}
	require.NoError(t, descHit.Create(s, usr))
	descBoth := &Ticket{Title: "chores", Description: "wombat capybara sightings", ProjectID: 1}
	require.NoError(t, descBoth.Create(s, usr))

	t.Run("title match ranks above description match", func(t *testing.T) {
		pos := searchTicketPositions(t, s, usr, &TicketCollection{ProjectID: 1}, "wombat")
		require.Contains(t, pos, titleHit.ID)
		require.Contains(t, pos, descHit.ID)
		assert.Less(t, pos[titleHit.ID], pos[descHit.ID], "a boosted title match (1.5) must outrank a description match (1.0)")
	})

	t.Run("more matched words beat the title boost", func(t *testing.T) {
		pos := searchTicketPositions(t, s, usr, &TicketCollection{ProjectID: 1}, "wombat capybara")
		require.Contains(t, pos, descBoth.ID)
		require.Contains(t, pos, titleHit.ID)
		assert.Less(t, pos[descBoth.ID], pos[titleHit.ID], "two description matches (2.0) must outrank one boosted title match (1.5)")
	})
}

func TestDBTicketSearcher_NoScopeReturnsNothing(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	s := db.NewSession()
	defer s.Close()

	total, err := s.Count(&Ticket{})
	require.NoError(t, err)
	require.Positive(t, total)

	searcher := &dbTicketSearcher{s: s, a: &user.User{ID: 1}}
	tickets, count, err := searcher.Search(&ticketSearchOptions{
		page:    1,
		perPage: 50,
		sortby:  []*sortParam{{sortBy: ticketPropertyID, orderBy: orderAscending}},
	})
	require.NoError(t, err)
	assert.Empty(t, tickets)
	assert.Zero(t, count)
}

func TestTicketSearchByNumber(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	s := db.NewSession()
	defer s.Close()

	usr := &user.User{ID: 1}

	tsk := &Ticket{
		Title:     "search me by number",
		ProjectID: 1,
	}
	require.NoError(t, tsk.Create(s, usr))
	require.NotEqual(t, tsk.ID, tsk.Index, "this test needs a ticket whose id and index differ")

	// The number conditions are OR-ed onto the text search, they never replace it.
	idAsText := strconv.FormatInt(tsk.ID, 10)
	textHit := &Ticket{
		Title:       "invoice " + idAsText + " needs review",
		Description: "paid " + idAsText,
		ProjectID:   1,
	}
	require.NoError(t, textHit.Create(s, usr))

	search := func(query string) map[int64]int {
		return searchTicketPositions(t, s, usr, &TicketCollection{ProjectID: 1}, query)
	}

	t.Run("id", func(t *testing.T) {
		assert.Contains(t, search(strconv.FormatInt(tsk.ID, 10)), tsk.ID)
	})
	t.Run("index", func(t *testing.T) {
		assert.Contains(t, search(strconv.FormatInt(tsk.Index, 10)), tsk.ID)
	})
	t.Run("index with prefix", func(t *testing.T) {
		assert.Contains(t, search("#"+strconv.FormatInt(tsk.Index, 10)), tsk.ID)
	})
	t.Run("id with prefix is an index, not an id", func(t *testing.T) {
		assert.NotContains(t, search("#"+strconv.FormatInt(tsk.ID, 10)), tsk.ID)
	})
	t.Run("number in text does not match a number", func(t *testing.T) {
		assert.NotContains(t, search("nonexistent "+strconv.FormatInt(tsk.ID, 10)), tsk.ID)
	})
	t.Run("tickets with the number in their text still match", func(t *testing.T) {
		found := search(idAsText)
		assert.Contains(t, found, tsk.ID, "the ticket with that id")
		assert.Contains(t, found, textHit.ID, "the ticket mentioning that number in its title and description")
	})
	t.Run("index with prefix still matches text", func(t *testing.T) {
		indexHit := &Ticket{
			Title:     "ticket #" + strconv.FormatInt(tsk.Index, 10) + " follow-up",
			ProjectID: 1,
		}
		require.NoError(t, indexHit.Create(s, usr))

		found := search("#" + strconv.FormatInt(tsk.Index, 10))
		assert.Contains(t, found, tsk.ID, "the ticket with that index")
		assert.Contains(t, found, indexHit.ID, "the ticket mentioning that index in its title")
	})
}
