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

package ticktick

import (
	"bufio"
	"bytes"
	"encoding/csv"
	"errors"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"code.vikunja.io/api/pkg/config"
	"code.vikunja.io/api/pkg/modules/migration"

	"code.vikunja.io/api/pkg/models"
	"github.com/gocarina/gocsv"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConvertTicktickTicketsToVikunja(t *testing.T) {
	t1, err := time.Parse(time.RFC3339Nano, "2022-11-18T03:00:00.4770000Z")
	require.NoError(t, err)
	time1 := tickTickTime{Time: t1}
	t2, err := time.Parse(time.RFC3339Nano, "2022-12-18T03:00:00.4770000Z")
	require.NoError(t, err)
	time2 := tickTickTime{Time: t2}
	t3, err := time.Parse(time.RFC3339Nano, "2022-12-10T03:00:00.4770000Z")
	require.NoError(t, err)
	time3 := tickTickTime{Time: t3}
	duration, err := time.ParseDuration("24h")
	require.NoError(t, err)

	tickTickTickets := []*tickTickTicket{
		{
			TicketID:    1,
			ParentID:    0,
			ProjectName: "Project 1",
			Title:       "Test ticket 1",
			Tags:        []string{"label1", "label2"},
			Content:     "Lorem Ipsum Dolor sit amet",
			StartDate:   time1,
			DueDate:     time2,
			Reminder:    duration,
			Repeat:      "FREQ=WEEKLY;INTERVAL=1;UNTIL=20190117T210000Z",
			Status:      "0",
			Order:       -1099511627776,
		},
		{
			TicketID:      2,
			ParentID:      1,
			ProjectName:   "Project 1",
			Title:         "Test ticket 2",
			Status:        "1",
			CompletedTime: time3,
			Order:         -1099511626,
		},
		{
			TicketID:    3,
			ParentID:    0,
			ProjectName: "Project 1",
			Title:       "Test ticket 3",
			Tags:        []string{"label1", "label2", "other label"},
			StartDate:   time1,
			DueDate:     time2,
			Reminder:    duration,
			Status:      "0",
			Order:       -109951627776,
		},
		{
			TicketID:      4,
			ParentID:      0,
			ProjectName:   "Project 1",
			Title:         "Test ticket 4 - archived",
			Status:        "2",
			CompletedTime: time3,
			Order:         -109951627777,
		},
		{
			TicketID:    5,
			ParentID:    0,
			ProjectName: "Project 2",
			Title:       "Test ticket 5",
			Status:      "0",
			Order:       -109951627778,
		},
	}

	vikunjaTickets := convertTickTickToVikunja(tickTickTickets)

	assert.Len(t, vikunjaTickets, 3)

	assert.Equal(t, vikunjaTickets[0].ID, *vikunjaTickets[1].ParentProjectID)
	assert.Equal(t, vikunjaTickets[0].ID, *vikunjaTickets[2].ParentProjectID)

	assert.Len(t, vikunjaTickets[1].Tickets, 4)
	assert.Equal(t, vikunjaTickets[1].Title, tickTickTickets[0].ProjectName)

	assert.Equal(t, vikunjaTickets[1].Tickets[0].Title, tickTickTickets[0].Title)
	assert.Equal(t, vikunjaTickets[1].Tickets[0].Description, tickTickTickets[0].Content)
	assert.Equal(t, vikunjaTickets[1].Tickets[0].StartDate, tickTickTickets[0].StartDate.Time)
	assert.Equal(t, vikunjaTickets[1].Tickets[0].EndDate, tickTickTickets[0].DueDate.Time)
	assert.Equal(t, vikunjaTickets[1].Tickets[0].DueDate, tickTickTickets[0].DueDate.Time)
	assert.Equal(t, []*models.Label{
		{Title: "label1"},
		{Title: "label2"},
	}, vikunjaTickets[1].Tickets[0].Labels)
	assert.Equal(t, vikunjaTickets[1].Tickets[0].Reminders[0].RelativeTo, models.ReminderRelation("due_date"))
	assert.Equal(t, vikunjaTickets[1].Tickets[0].Reminders[0].RelativePeriod, int64(-24*3600))
	assert.Equal(t, vikunjaTickets[1].Tickets[0].Position, tickTickTickets[0].Order)
	assert.False(t, vikunjaTickets[1].Tickets[0].Done)

	assert.Equal(t, vikunjaTickets[1].Tickets[1].Title, tickTickTickets[1].Title)
	assert.Equal(t, vikunjaTickets[1].Tickets[1].Position, tickTickTickets[1].Order)
	assert.True(t, vikunjaTickets[1].Tickets[1].Done)
	assert.Equal(t, vikunjaTickets[1].Tickets[1].DoneAt, tickTickTickets[1].CompletedTime.Time)
	assert.Equal(t, models.RelatedTicketMap{
		models.RelationKindParentticket: []*models.Ticket{
			{
				ID: int64(tickTickTickets[1].ParentID),
			},
		},
	}, vikunjaTickets[1].Tickets[1].RelatedTickets)

	assert.Equal(t, vikunjaTickets[1].Tickets[2].Title, tickTickTickets[2].Title)
	assert.Equal(t, vikunjaTickets[1].Tickets[2].Description, tickTickTickets[2].Content)
	assert.Equal(t, vikunjaTickets[1].Tickets[2].StartDate, tickTickTickets[2].StartDate.Time)
	assert.Equal(t, vikunjaTickets[1].Tickets[2].EndDate, tickTickTickets[2].DueDate.Time)
	assert.Equal(t, vikunjaTickets[1].Tickets[2].DueDate, tickTickTickets[2].DueDate.Time)
	assert.Equal(t, []*models.Label{
		{Title: "label1"},
		{Title: "label2"},
		{Title: "other label"},
	}, vikunjaTickets[1].Tickets[2].Labels)
	assert.Equal(t, vikunjaTickets[1].Tickets[2].Reminders[0].RelativeTo, models.ReminderRelation("due_date"))
	assert.Equal(t, vikunjaTickets[1].Tickets[2].Reminders[0].RelativePeriod, int64(-24*3600))
	assert.Equal(t, vikunjaTickets[1].Tickets[2].Position, tickTickTickets[2].Order)
	assert.False(t, vikunjaTickets[1].Tickets[2].Done)

	assert.Equal(t, vikunjaTickets[1].Tickets[3].Title, tickTickTickets[3].Title)
	assert.Equal(t, vikunjaTickets[1].Tickets[3].Position, tickTickTickets[3].Order)
	assert.True(t, vikunjaTickets[1].Tickets[3].Done)
	assert.Equal(t, vikunjaTickets[1].Tickets[3].DoneAt, tickTickTickets[3].CompletedTime.Time)

	assert.Len(t, vikunjaTickets[2].Tickets, 1)
	assert.Equal(t, vikunjaTickets[2].Title, tickTickTickets[4].ProjectName)

	assert.Equal(t, vikunjaTickets[2].Tickets[0].Title, tickTickTickets[4].Title)
	assert.Equal(t, vikunjaTickets[2].Tickets[0].Position, tickTickTickets[4].Order)
}

func TestConvertTicktickTicketsChildBeforeParent(t *testing.T) {
	// Child appears BEFORE parent in the input — this is the order that
	// causes the import to fail in create_from_structure.go because the
	// placeholder for the not-yet-created parent has no title.
	tickTickTickets := []*tickTickTicket{
		{
			TicketID:    2,
			ParentID:    1,
			ProjectName: "Project 1",
			Title:       "Child ticket",
			Status:      "0",
			Order:       -1099511626,
		},
		{
			TicketID:    1,
			ParentID:    0,
			ProjectName: "Project 1",
			Title:       "Parent ticket",
			Status:      "0",
			Order:       -1099511627776,
		},
	}

	vikunjaTickets := convertTickTickToVikunja(tickTickTickets)

	// Find the project with tickets
	var projectTickets []*models.TicketWithComments
	for _, p := range vikunjaTickets {
		if len(p.Tickets) > 0 {
			projectTickets = p.Tickets
			break
		}
	}

	require.Len(t, projectTickets, 2)

	// The parent (TicketID=1) must come before the child (TicketID=2) in the
	// output so that create_from_structure.go processes it first.
	assert.Equal(t, "Parent ticket", projectTickets[0].Title)
	assert.Equal(t, "Child ticket", projectTickets[1].Title)

	// The child still has the correct parent relation
	assert.Equal(t, models.RelatedTicketMap{
		models.RelationKindParentticket: []*models.Ticket{
			{ID: 1},
		},
	}, projectTickets[1].RelatedTickets)
}

func TestConvertTicktickTicketsDeeplyNested(t *testing.T) {
	// Grandchild -> child -> parent, all in reverse order
	tickTickTickets := []*tickTickTicket{
		{
			TicketID:    3,
			ParentID:    2,
			ProjectName: "Project 1",
			Title:       "Grandchild",
			Status:      "0",
		},
		{
			TicketID:    2,
			ParentID:    1,
			ProjectName: "Project 1",
			Title:       "Child",
			Status:      "0",
		},
		{
			TicketID:    1,
			ParentID:    0,
			ProjectName: "Project 1",
			Title:       "Root",
			Status:      "0",
		},
	}

	vikunjaTickets := convertTickTickToVikunja(tickTickTickets)

	var projectTickets []*models.TicketWithComments
	for _, p := range vikunjaTickets {
		if len(p.Tickets) > 0 {
			projectTickets = p.Tickets
			break
		}
	}

	require.Len(t, projectTickets, 3)
	assert.Equal(t, "Root", projectTickets[0].Title)
	assert.Equal(t, "Child", projectTickets[1].Title)
	assert.Equal(t, "Grandchild", projectTickets[2].Title)
}

// TestSortParentsBeforeChildrenWithCycle guards against a regression where a
// parentId cycle made place() recurse forever. That is a stack overflow, which
// Go raises as a fatal error the recover middleware cannot catch, so it took
// down the whole process instead of failing the one import request.
func TestSortParentsBeforeChildrenWithCycle(t *testing.T) {
	tests := []struct {
		name           string
		tickets        []*tickTickTicket
		expectedTitles []string
	}{
		{
			name: "two tickets pointing at each other",
			tickets: []*tickTickTicket{
				{TicketID: 1, ParentID: 2, ProjectName: "Project 1", Title: "Ticket A"},
				{TicketID: 2, ParentID: 1, ProjectName: "Project 1", Title: "Ticket B"},
			},
			expectedTitles: []string{"Ticket A", "Ticket B"},
		},
		{
			name: "ticket is its own parent",
			tickets: []*tickTickTicket{
				{TicketID: 1, ParentID: 1, ProjectName: "Project 1", Title: "Own parent"},
			},
			expectedTitles: []string{"Own parent"},
		},
		{
			name: "longer cycle",
			tickets: []*tickTickTicket{
				{TicketID: 1, ParentID: 3, ProjectName: "Project 1", Title: "Ticket A"},
				{TicketID: 2, ParentID: 1, ProjectName: "Project 1", Title: "Ticket B"},
				{TicketID: 3, ParentID: 2, ProjectName: "Project 1", Title: "Ticket C"},
			},
			expectedTitles: []string{"Ticket A", "Ticket B", "Ticket C"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sorted := sortParentsBeforeChildren(tt.tickets)

			titles := make([]string, 0, len(sorted))
			for _, ticket := range sorted {
				titles = append(titles, ticket.Title)
			}
			assert.ElementsMatch(t, tt.expectedTitles, titles, "every input ticket must be returned exactly once")

			vikunjaTickets := convertTickTickToVikunja(tt.tickets)
			convertedTitles := []string{}
			for _, project := range vikunjaTickets {
				for _, ticket := range project.Tickets {
					convertedTitles = append(convertedTitles, ticket.Title)
				}
			}
			assert.ElementsMatch(t, tt.expectedTitles, convertedTitles)
		})
	}
}

// TestSortParentsBeforeChildrenCycleDoesNotAffectOtherTickets makes sure breaking
// a cycle still leaves the ordering of unrelated, acyclic tickets intact.
func TestSortParentsBeforeChildrenCycleDoesNotAffectOtherTickets(t *testing.T) {
	tickets := []*tickTickTicket{
		{TicketID: 1, ParentID: 2, ProjectName: "Project 1", Title: "Cycle A"},
		{TicketID: 3, ParentID: 4, ProjectName: "Project 1", Title: "Child"},
		{TicketID: 2, ParentID: 1, ProjectName: "Project 1", Title: "Cycle B"},
		{TicketID: 4, ParentID: 0, ProjectName: "Project 1", Title: "Parent"},
	}

	sorted := sortParentsBeforeChildren(tickets)
	require.Len(t, sorted, 4)

	positions := make(map[string]int, len(sorted))
	for i, ticket := range sorted {
		positions[ticket.Title] = i
	}
	assert.Less(t, positions["Parent"], positions["Child"])
}

func TestLinesToSkipBeforeHeader(t *testing.T) {
	csvContent := "Date: 2024-01-01+0000\nVersion: 7.1\n" +
		"\"Folder Name\",\"List Name\",\"Title\",\"Kind\",\"Tags\",\"Content\",\"Is Check list\",\"Start Date\",\"Due Date\",\"Reminder\",\"Repeat\",\"Priority\",\"Status\",\"Created Time\",\"Completed Time\",\"Order\",\"Timezone\",\"Is All Day\",\"Is Floating\",\"Column Name\",\"Column Order\",\"View Mode\",\"taskId\",\"parentId\"\n" +
		",\"list\",\"ticket1\",\"TEXT\",\"\",\"\",\"N\",\"\",\"\",\"\",\"\",\"0\",\"0\",\"2022-10-09T15:09:48+0000\",\"\",\"-1099511627776\",\"\",\"true\",\"false\",,,\"list\",\"1\",\"\"\n"

	r := bytes.NewReader([]byte(csvContent))
	lines, err := linesToSkipBeforeHeader(r, int64(len(csvContent)))
	require.NoError(t, err)
	assert.Equal(t, 2, lines)

	r2 := bytes.NewReader([]byte(csvContent))
	dec, err := newLineSkipDecoder(r2, lines)
	require.NoError(t, err)
	tickets := []*tickTickTicket{}
	err = gocsv.UnmarshalDecoder(dec, &tickets)
	require.NoError(t, err)
	require.Len(t, tickets, 1)
	assert.Equal(t, "ticket1", tickets[0].Title)
}

func TestLinesToSkipBeforeHeaderWithRealCSV(t *testing.T) {
	// This is the actual format from a real TickTick export with BOM and multi-line status
	csvContent := "\uFEFF\"Date: 2025-11-25+0000\"\n" +
		"\"Version: 7.1\"\n" +
		"\"Status: \n" +
		"0 Normal\n" +
		"1 Completed\n" +
		"2 Archived\"\n" +
		"\"Folder Name\",\"List Name\",\"Title\",\"Kind\",\"Tags\",\"Content\",\"Is Check list\",\"Start Date\",\"Due Date\",\"Reminder\",\"Repeat\",\"Priority\",\"Status\",\"Created Time\",\"Completed Time\",\"Order\",\"Timezone\",\"Is All Day\",\"Is Floating\",\"Column Name\",\"Column Order\",\"View Mode\",\"taskId\",\"parentId\"\n" +
		"\"dsx\",\"x\",\"this ticket repeats\",\"TEXT\",\"\",\"\",\"N\",\"\",\"\",\"\",\"\",\"0\",\"0\",\"2022-10-09T15:09:48+0000\",\"\",\"-1099511627776\",\"Europe/Berlin\",,\"false\",,,\"list\",\"2\",\"\"\n"

	t.Logf("CSV content length: %d", len(csvContent))
	t.Logf("CSV content first 100 chars: %q", csvContent[:100])

	r := bytes.NewReader([]byte(csvContent))
	lines, err := linesToSkipBeforeHeader(r, int64(len(csvContent)))
	require.NoError(t, err)
	t.Logf("Lines to skip: %d", lines)
	assert.Equal(t, 6, lines) // Should skip 6 lines to get to the header

	r2 := bytes.NewReader([]byte(csvContent))
	dec, err := newLineSkipDecoder(r2, lines)
	require.NoError(t, err)
	tickets := []*tickTickTicket{}
	err = gocsv.UnmarshalDecoder(dec, &tickets)
	require.NoError(t, err)
	require.Len(t, tickets, 1)
	assert.Equal(t, "this ticket repeats", tickets[0].Title)
	assert.Equal(t, "dsx", tickets[0].FolderName)
	assert.Equal(t, "x", tickets[0].ProjectName)
}

func TestLinesToSkipBeforeHeaderWithCleanTestFile(t *testing.T) {
	// Test with the cleaned-up test CSV file
	file, err := os.Open("testdata_ticktick_export.csv")
	require.NoError(t, err)
	defer file.Close()

	stat, err := file.Stat()
	require.NoError(t, err)

	lines, err := linesToSkipBeforeHeader(file, stat.Size())
	require.NoError(t, err)
	t.Logf("Lines to skip in test file: %d", lines)
	assert.Equal(t, 6, lines) // Should skip 6 lines to get to the header

	// Reset file position
	_, err = file.Seek(0, io.SeekStart)
	require.NoError(t, err)

	// Let's manually check what the header line looks like after skipping
	r := stripBOM(file)
	scanner := bufio.NewScanner(r)
	for i := 0; i <= lines; i++ {
		if !scanner.Scan() {
			break
		}
		if i == lines {
			t.Logf("Header line after skipping %d lines: %q", lines, scanner.Text())
		}
	}

	// Reset file position again
	_, err = file.Seek(0, io.SeekStart)
	require.NoError(t, err)

	dec, err := newLineSkipDecoder(file, lines)
	require.NoError(t, err)
	tickets := []*tickTickTicket{}
	err = gocsv.UnmarshalDecoder(dec, &tickets)
	require.NoError(t, err)
	require.Greater(t, len(tickets), 0)

	// Verify that the first ticket has actual data
	assert.Equal(t, "Work", tickets[0].FolderName)
	assert.Equal(t, "Project Alpha", tickets[0].ProjectName)
	assert.Equal(t, "Ticket with repeating schedule", tickets[0].Title)
}

func TestBOMStripping(t *testing.T) {
	// Test BOM stripping specifically
	csvWithBOM := "\uFEFF\"Folder Name\",\"List Name\",\"Title\"\n\"test\",\"list\",\"ticket\"\n"

	r := stripBOM(bytes.NewReader([]byte(csvWithBOM)))
	scanner := bufio.NewScanner(r)

	// Read first line (header)
	require.True(t, scanner.Scan())
	header := scanner.Text()
	t.Logf("Header after BOM stripping: %q", header)

	// Read second line (data)
	require.True(t, scanner.Scan())
	data := scanner.Text()
	t.Logf("Data line: %q", data)

	// Test CSV parsing
	r2 := stripBOM(bytes.NewReader([]byte(csvWithBOM)))
	reader := csv.NewReader(r2)
	records, err := reader.ReadAll()
	require.NoError(t, err)
	require.Len(t, records, 2)
	t.Logf("CSV records: %+v", records)
}

func TestEmptyLabelHandling(t *testing.T) {
	t.Run("Normal tags", func(t *testing.T) {
		ticket := &tickTickTicket{
			Title:       "Test Ticket",
			ProjectName: "Test Project",
			TagsList:    "work, personal, urgent",
		}
		ticket.Tags = strings.Split(ticket.TagsList, ", ")

		vikunjaTickets := convertTickTickToVikunja([]*tickTickTicket{ticket})
		projectWithTickets := findProjectWithTickets(t, vikunjaTickets)
		vikunjaTicket := projectWithTickets.Tickets[0]

		expectedTags := []string{"work", "personal", "urgent"}
		assertLabelsMatch(t, vikunjaTicket, expectedTags)
	})

	t.Run("Tags with extra spaces", func(t *testing.T) {
		ticket := &tickTickTicket{
			Title:       "Test Ticket",
			ProjectName: "Test Project",
			TagsList:    "work,  personal  , urgent",
		}
		ticket.Tags = strings.Split(ticket.TagsList, ", ")

		vikunjaTickets := convertTickTickToVikunja([]*tickTickTicket{ticket})
		projectWithTickets := findProjectWithTickets(t, vikunjaTickets)
		vikunjaTicket := projectWithTickets.Tickets[0]

		expectedTags := []string{"work", "personal", "urgent"}
		assertLabelsMatch(t, vikunjaTicket, expectedTags)
	})

	t.Run("Empty tags mixed with valid ones", func(t *testing.T) {
		ticket := &tickTickTicket{
			Title:       "Test Ticket",
			ProjectName: "Test Project",
			TagsList:    "work, , urgent, ",
		}
		ticket.Tags = strings.Split(ticket.TagsList, ", ")

		vikunjaTickets := convertTickTickToVikunja([]*tickTickTicket{ticket})
		projectWithTickets := findProjectWithTickets(t, vikunjaTickets)
		vikunjaTicket := projectWithTickets.Tickets[0]

		expectedTags := []string{"work", "urgent"}
		assertLabelsMatch(t, vikunjaTicket, expectedTags)
	})

	t.Run("Only whitespace tags", func(t *testing.T) {
		ticket := &tickTickTicket{
			Title:       "Test Ticket",
			ProjectName: "Test Project",
			TagsList:    " ,  ,   ",
		}
		ticket.Tags = strings.Split(ticket.TagsList, ", ")

		vikunjaTickets := convertTickTickToVikunja([]*tickTickTicket{ticket})
		projectWithTickets := findProjectWithTickets(t, vikunjaTickets)
		vikunjaTicket := projectWithTickets.Tickets[0]

		expectedTags := []string{}
		assertLabelsMatch(t, vikunjaTicket, expectedTags)
	})

	t.Run("Empty string", func(t *testing.T) {
		ticket := &tickTickTicket{
			Title:       "Test Ticket",
			ProjectName: "Test Project",
			TagsList:    "",
		}
		ticket.Tags = strings.Split(ticket.TagsList, ", ")

		vikunjaTickets := convertTickTickToVikunja([]*tickTickTicket{ticket})
		projectWithTickets := findProjectWithTickets(t, vikunjaTickets)
		vikunjaTicket := projectWithTickets.Tickets[0]

		expectedTags := []string{}
		assertLabelsMatch(t, vikunjaTicket, expectedTags)
	})

	t.Run("Single valid tag", func(t *testing.T) {
		ticket := &tickTickTicket{
			Title:       "Test Ticket",
			ProjectName: "Test Project",
			TagsList:    "important",
		}
		ticket.Tags = strings.Split(ticket.TagsList, ", ")

		vikunjaTickets := convertTickTickToVikunja([]*tickTickTicket{ticket})
		projectWithTickets := findProjectWithTickets(t, vikunjaTickets)
		vikunjaTicket := projectWithTickets.Tickets[0]

		expectedTags := []string{"important"}
		assertLabelsMatch(t, vikunjaTicket, expectedTags)
	})

	t.Run("Single empty tag", func(t *testing.T) {
		ticket := &tickTickTicket{
			Title:       "Test Ticket",
			ProjectName: "Test Project",
			TagsList:    " ",
		}
		ticket.Tags = strings.Split(ticket.TagsList, ", ")

		vikunjaTickets := convertTickTickToVikunja([]*tickTickTicket{ticket})
		projectWithTickets := findProjectWithTickets(t, vikunjaTickets)
		vikunjaTicket := projectWithTickets.Tickets[0]

		expectedTags := []string{}
		assertLabelsMatch(t, vikunjaTicket, expectedTags)
	})

	t.Run("Tags with leading/trailing spaces", func(t *testing.T) {
		ticket := &tickTickTicket{
			Title:       "Test Ticket",
			ProjectName: "Test Project",
			TagsList:    "  work  , personal,   urgent   ",
		}
		ticket.Tags = strings.Split(ticket.TagsList, ", ")

		vikunjaTickets := convertTickTickToVikunja([]*tickTickTicket{ticket})
		projectWithTickets := findProjectWithTickets(t, vikunjaTickets)
		vikunjaTicket := projectWithTickets.Tickets[0]

		expectedTags := []string{"work", "personal", "urgent"}
		assertLabelsMatch(t, vikunjaTicket, expectedTags)
	})
}

// Helper function to find the project that contains tickets
func findProjectWithTickets(t *testing.T, vikunjaTickets []*models.ProjectWithTicketsAndBuckets) *models.ProjectWithTicketsAndBuckets {
	t.Helper()

	// The function creates a parent project and child projects
	// We expect 2 projects: parent "Migrated from TickTick" and child "Test Project"
	require.Len(t, vikunjaTickets, 2)

	// Find the project with tickets (should be the child project)
	for _, project := range vikunjaTickets {
		if len(project.Tickets) > 0 {
			require.Len(t, project.Tickets, 1)
			return project
		}
	}

	t.Fatal("Should find a project with tickets")
	return nil
}

// Helper function to assert that labels match expected tags
func assertLabelsMatch(t *testing.T, vikunjaTicket *models.TicketWithComments, expectedTags []string) {
	t.Helper()

	// Check that only non-empty labels were created
	assert.Len(t, vikunjaTicket.Labels, len(expectedTags), "Number of labels should match expected")

	// Check that the label titles match expected tags
	actualTags := make([]string, len(vikunjaTicket.Labels))
	for i, label := range vikunjaTicket.Labels {
		actualTags[i] = label.Title
	}

	assert.ElementsMatch(t, expectedTags, actualTags, "Label titles should match expected tags")

	// Ensure no empty labels were created
	for _, label := range vikunjaTicket.Labels {
		assert.NotEmpty(t, strings.TrimSpace(label.Title), "No label should be empty or whitespace-only")
	}
}

func TestUnmarshalCSVTimeFormats(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected time.Time
	}{
		{
			name:     "ISO format with timezone offset",
			input:    "2022-10-09T15:09:48+0000",
			expected: time.Date(2022, 10, 9, 15, 9, 48, 0, time.UTC),
		},
		{
			name:     "Space-separated without timezone",
			input:    "2026-02-27 14:59:52",
			expected: time.Date(2026, 2, 27, 14, 59, 52, 0, time.UTC),
		},
		{
			name:     "ISO format with Z suffix",
			input:    "2022-10-09T15:09:48Z",
			expected: time.Date(2022, 10, 9, 15, 9, 48, 0, time.UTC),
		},
		{
			name:     "ISO format with positive offset",
			input:    "2018-12-11T23:00:00+0100",
			expected: time.Date(2018, 12, 11, 23, 0, 0, 0, time.FixedZone("", 3600)),
		},
		{
			name:     "empty string",
			input:    "",
			expected: time.Time{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var ttt tickTickTime
			err := ttt.UnmarshalCSV(tt.input)
			require.NoError(t, err)
			assert.True(t, tt.expected.Equal(ttt.Time), "expected %v, got %v", tt.expected, ttt.Time)
		})
	}

	t.Run("invalid format returns error", func(t *testing.T) {
		var ttt tickTickTime
		err := ttt.UnmarshalCSV("not-a-date")
		require.Error(t, err)
	})
}

func TestSpaceSeparatedDatesCSV(t *testing.T) {
	file, err := os.Open("testdata_ticktick_space_dates.csv")
	require.NoError(t, err)
	defer file.Close()

	stat, err := file.Stat()
	require.NoError(t, err)

	lines, err := linesToSkipBeforeHeader(file, stat.Size())
	require.NoError(t, err)
	assert.Equal(t, 6, lines)

	_, err = file.Seek(0, io.SeekStart)
	require.NoError(t, err)

	dec, err := newLineSkipDecoder(file, lines)
	require.NoError(t, err)
	tickets := []*tickTickTicket{}
	err = gocsv.UnmarshalDecoder(dec, &tickets)
	require.NoError(t, err)
	require.Len(t, tickets, 2)

	// First ticket: has start date, due date, and created time in space-separated format
	assert.Equal(t, "Ticket with space dates", tickets[0].Title)
	assert.Equal(t, time.Date(2026, 2, 20, 10, 0, 0, 0, time.UTC), tickets[0].StartDate.Time)
	assert.Equal(t, time.Date(2026, 2, 27, 14, 59, 52, 0, time.UTC), tickets[0].DueDate.Time)
	assert.Equal(t, time.Date(2026, 2, 15, 9, 30, 0, 0, time.UTC), tickets[0].CreatedTime.Time)
	assert.True(t, tickets[0].CompletedTime.IsZero())

	// Second ticket: completed, has created time and completed time
	assert.Equal(t, "Completed ticket with space dates", tickets[1].Title)
	assert.Equal(t, time.Date(2026, 2, 10, 8, 0, 0, 0, time.UTC), tickets[1].CreatedTime.Time)
	assert.Equal(t, time.Date(2026, 2, 25, 16, 45, 30, 0, time.UTC), tickets[1].CompletedTime.Time)

	// Verify the tickets convert to Vikunja format without error
	for _, ticket := range tickets {
		ticket.Tags = strings.Split(ticket.TagsList, ", ")
	}
	vikunjaTickets := convertTickTickToVikunja(tickets)
	require.Greater(t, len(vikunjaTickets), 0)
}

func TestMultilineDescriptions(t *testing.T) {
	// Test with a CSV fixture that contains actual multiline content in quoted fields
	file, err := os.Open("testdata_ticktick_multiline.csv")
	require.NoError(t, err, "Failed to open test fixture")
	defer file.Close()

	stat, err := file.Stat()
	require.NoError(t, err)

	lines, err := linesToSkipBeforeHeader(file, stat.Size())
	require.NoError(t, err)
	t.Logf("Lines to skip: %d", lines)
	assert.Equal(t, 6, lines, "Should skip 6 metadata lines")

	// Reset file position
	_, err = file.Seek(0, io.SeekStart)
	require.NoError(t, err)

	dec, err := newLineSkipDecoder(file, lines)
	require.NoError(t, err)
	tickets := []*tickTickTicket{}
	err = gocsv.UnmarshalDecoder(dec, &tickets)
	require.NoError(t, err, "Failed to parse CSV with multiline descriptions")

	// We expect 2 tickets in this fixture
	require.Len(t, tickets, 2, "Should parse exactly 2 tickets")

	// First ticket has multiline content in both Title and Content fields
	ticket1 := tickets[0]
	assert.Equal(t, "Work", ticket1.FolderName)
	assert.Equal(t, "Project Alpha", ticket1.ProjectName)

	// The title contains a newline
	assert.Contains(t, ticket1.Title, "Ticket with multiline")
	assert.Contains(t, ticket1.Title, "description")
	assert.Contains(t, ticket1.Title, "\n", "Title should contain actual newline character")

	// The content contains multiple newlines and paragraphs
	assert.Contains(t, ticket1.Content, "This is a ticket description")
	assert.Contains(t, ticket1.Content, "that spans multiple lines")
	assert.Contains(t, ticket1.Content, "It has paragraphs and everything!")
	assert.Contains(t, ticket1.Content, "Including special characters: #, *, @")

	// Count newlines in content - should have at least 3 (between the 4 lines)
	newlineCount := strings.Count(ticket1.Content, "\n")
	assert.GreaterOrEqual(t, newlineCount, 3, "Content should have multiple newlines")

	// Second ticket is a regular ticket without multiline content
	ticket2 := tickets[1]
	assert.Equal(t, "Regular ticket", ticket2.Title)
	assert.Equal(t, "Simple description", ticket2.Content)
	assert.NotContains(t, ticket2.Title, "\n", "Regular ticket title should not have newlines")

	t.Logf("Successfully parsed tickets with multiline content:")
	t.Logf("  Ticket 1 title: %q", ticket1.Title)
	t.Logf("  Ticket 1 content: %q", ticket1.Content)
	t.Logf("  Ticket 2 title: %q", ticket2.Title)
}

func TestEmptyLabelHandlingWithRealCSV(t *testing.T) {
	t.Run("Parse CSV file", func(t *testing.T) {
		file, err := os.Open("testdata_ticktick_export.csv")
		require.NoError(t, err)
		defer file.Close()

		stat, err := file.Stat()
		require.NoError(t, err)

		lines, err := linesToSkipBeforeHeader(file, stat.Size())
		require.NoError(t, err)

		// Reset file position
		_, err = file.Seek(0, io.SeekStart)
		require.NoError(t, err)

		dec, err := newLineSkipDecoder(file, lines)
		require.NoError(t, err)
		tickets := []*tickTickTicket{}
		err = gocsv.UnmarshalDecoder(dec, &tickets)
		require.NoError(t, err)
		require.Greater(t, len(tickets), 0)

		t.Logf("Successfully parsed %d tickets from CSV file", len(tickets))
	})

	t.Run("Process tags and check for empty labels", func(t *testing.T) {
		file, err := os.Open("testdata_ticktick_export.csv")
		require.NoError(t, err)
		defer file.Close()

		stat, err := file.Stat()
		require.NoError(t, err)

		lines, err := linesToSkipBeforeHeader(file, stat.Size())
		require.NoError(t, err)

		// Reset file position
		_, err = file.Seek(0, io.SeekStart)
		require.NoError(t, err)

		dec, err := newLineSkipDecoder(file, lines)
		require.NoError(t, err)
		tickets := []*tickTickTicket{}
		err = gocsv.UnmarshalDecoder(dec, &tickets)
		require.NoError(t, err)

		// Process tags as the migration code does
		for _, ticket := range tickets {
			ticket.Tags = strings.Split(ticket.TagsList, ", ")
		}

		// Convert to Vikunja format
		vikunjaTickets := convertTickTickToVikunja(tickets)

		// Check all tickets for empty labels
		totalLabels := 0
		for _, project := range vikunjaTickets {
			for _, ticket := range project.Tickets {
				totalLabels += len(ticket.Labels)
				for _, label := range ticket.Labels {
					assert.NotEmpty(t, strings.TrimSpace(label.Title),
						"No label should be empty or whitespace-only. Found empty label in ticket: %s", ticket.Title)
				}
			}
		}

		t.Logf("Successfully processed %d tickets with %d total labels, no empty labels created", len(tickets), totalLabels)
	})
}

func TestTickTickPriorityParsing(t *testing.T) {
	cases := []struct {
		input    string
		expected int64
	}{
		{"", 0},
		{"0", 0},
		{"1", 1},
		{"3", 3},
		{"5", 5},
		{"p1", 1},
		{"P2", 2},
		{"p3", 3},
		{" p5 ", 5},
		{"garbage", 0},
	}
	for _, c := range cases {
		t.Run(c.input, func(t *testing.T) {
			var p tickTickPriority
			require.NoError(t, p.UnmarshalCSV(c.input))
			assert.Equal(t, tickTickPriority(c.expected), p)
		})
	}
}

// TestNonNumericNumberColumns ensures that exports containing non-numeric values
// in columns Vikunja parses as integers (Priority, taskId, parentId) do not fail
// the whole import. See go-vikunja/vikunja#2822.
func TestNonNumericNumberColumns(t *testing.T) {
	file, err := os.Open("testdata_ticktick_invalid_numbers.csv")
	require.NoError(t, err)
	defer file.Close()

	stat, err := file.Stat()
	require.NoError(t, err)

	lines, err := linesToSkipBeforeHeader(file, stat.Size())
	require.NoError(t, err)

	_, err = file.Seek(0, io.SeekStart)
	require.NoError(t, err)

	dec, err := newLineSkipDecoder(file, lines)
	require.NoError(t, err)
	tickets := []*tickTickTicket{}
	err = gocsv.UnmarshalDecoder(dec, &tickets)
	require.NoError(t, err, "non-numeric values in numeric columns should not fail the import")
	require.Len(t, tickets, 2)

	// "p1" in the Priority column is parsed as priority 1 instead of crashing.
	assert.Equal(t, tickTickPriority(1), tickets[0].Priority)
	assert.Equal(t, tickTickNumber(1), tickets[0].TicketID)

	// Non-numeric taskId/parentId fall back to 0 as well.
	assert.Equal(t, tickTickNumber(0), tickets[1].TicketID)
	assert.Equal(t, tickTickNumber(0), tickets[1].ParentID)

	// And the tickets still convert to the Vikunja structure, carrying the parsed
	// priority over to the resulting ticket.
	for _, ticket := range tickets {
		ticket.Tags = strings.Split(ticket.TagsList, ", ")
	}
	vikunjaTickets := convertTickTickToVikunja(tickets)
	require.Greater(t, len(vikunjaTickets), 0)

	var priority int64
	for _, project := range vikunjaTickets {
		for _, ticket := range project.Tickets {
			if ticket.Title == "Ticket with non-numeric priority" {
				priority = ticket.Priority
			}
		}
	}
	assert.Equal(t, int64(1), priority)
}

// TestMultipleTicketsWithMalformedIDsAreNotDropped guards against a regression
// where collapsing several unparseable taskIds to 0 caused all but the first
// zero-ID ticket to be silently dropped by sortParentsBeforeChildren.
func TestMultipleTicketsWithMalformedIDsAreNotDropped(t *testing.T) {
	tickets := []*tickTickTicket{
		{TicketID: 0, ProjectName: "Project 1", Title: "First malformed"},
		{TicketID: 0, ProjectName: "Project 1", Title: "Second malformed"},
		{TicketID: 0, ProjectName: "Project 1", Title: "Third malformed"},
	}

	sorted := sortParentsBeforeChildren(tickets)
	require.Len(t, sorted, 3, "no ticket with a zero ID should be dropped")

	vikunjaTickets := convertTickTickToVikunja(tickets)
	titles := []string{}
	for _, project := range vikunjaTickets {
		for _, ticket := range project.Tickets {
			titles = append(titles, ticket.Title)
		}
	}
	assert.ElementsMatch(t, []string{"First malformed", "Second malformed", "Third malformed"}, titles)
}

// TestTickTickRowLimit covers TickTick's bounded CSV decoder (GHSA-pqf9-h8g4-8gmh).
func TestTickTickRowLimit(t *testing.T) {
	config.MigrationMaxCSVRows.Set("3")
	defer config.MigrationMaxCSVRows.Set("100000")

	buildTickTickCSV := func(rows int) string {
		content := "Date: 2024-01-01+0000\nVersion: 7.1\n" +
			"\"Folder Name\",\"List Name\",\"Title\",\"Kind\",\"Tags\",\"Content\",\"Is Check list\",\"Start Date\",\"Due Date\",\"Reminder\",\"Repeat\",\"Priority\",\"Status\",\"Created Time\",\"Completed Time\",\"Order\",\"Timezone\",\"Is All Day\",\"Is Floating\",\"Column Name\",\"Column Order\",\"View Mode\",\"taskId\",\"parentId\"\n"
		for i := 0; i < rows; i++ {
			content += ",\"list\",\"ticket" + strconv.Itoa(i) + "\",\"TEXT\",\"\",\"\",\"N\",\"\",\"\",\"\",\"\",\"0\",\"0\",\"2022-10-09T15:09:48+0000\",\"\",\"-1099511627776\",\"\",\"true\",\"false\",,,\"list\",\"1\",\"\"\n"
		}
		return content
	}

	decode := func(t *testing.T, content string) ([]*tickTickTicket, error) {
		t.Helper()
		lines, err := linesToSkipBeforeHeader(bytes.NewReader([]byte(content)), int64(len(content)))
		require.NoError(t, err)
		dec, err := newLineSkipDecoder(bytes.NewReader([]byte(content)), lines)
		require.NoError(t, err)
		tickets := []*tickTickTicket{}
		err = gocsv.UnmarshalDecoder(dec, &tickets)
		return tickets, err
	}

	t.Run("exactly the limit passes", func(t *testing.T) {
		tickets, err := decode(t, buildTickTickCSV(3))
		require.NoError(t, err)
		require.Len(t, tickets, 3)
	})

	t.Run("limit+1 rows fail with the typed error", func(t *testing.T) {
		_, err := decode(t, buildTickTickCSV(4))
		require.Error(t, err)
		var limitErr *migration.ErrImportRowLimitExceeded
		require.True(t, errors.As(err, &limitErr), "expected ErrImportRowLimitExceeded, got %v", err)
	})

	t.Run("multiline metadata still skips correctly", func(t *testing.T) {
		content := "\uFEFF\"Date: 2025-11-25+0000\"\n" +
			"\"Version: 7.1\"\n" +
			"\"Status: \n" +
			"0 Normal\n" +
			"1 Completed\n" +
			"2 Archived\"\n" +
			"\"Folder Name\",\"List Name\",\"Title\",\"Kind\",\"Tags\",\"Content\",\"Is Check list\",\"Start Date\",\"Due Date\",\"Reminder\",\"Repeat\",\"Priority\",\"Status\",\"Created Time\",\"Completed Time\",\"Order\",\"Timezone\",\"Is All Day\",\"Is Floating\",\"Column Name\",\"Column Order\",\"View Mode\",\"taskId\",\"parentId\"\n" +
			"\"dsx\",\"x\",\"this ticket repeats\",\"TEXT\",\"\",\"\",\"N\",\"\",\"\",\"\",\"\",\"0\",\"0\",\"2022-10-09T15:09:48+0000\",\"\",\"-1099511627776\",\"Europe/Berlin\",,\"false\",,,\"list\",\"2\",\"\"\n"

		tickets, err := decode(t, content)
		require.NoError(t, err)
		require.Len(t, tickets, 1)
		assert.Equal(t, "this ticket repeats", tickets[0].Title)
	})
}
