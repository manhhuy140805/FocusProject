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
	"sort"
	"strconv"
	"testing"
	"time"

	"code.vikunja.io/api/pkg/config"
	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/files"
	"code.vikunja.io/api/pkg/user"
	"code.vikunja.io/api/pkg/web"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"gopkg.in/d4l3k/messagediff.v1"
	"xorm.io/builder"
	"xorm.io/xorm"
)

// To only run a selected tests: ^\QTestTicketCollection_ReadAll\E$/^\QReadAll_Tickets_with_range\E$

func TestTicketCollection_ReadAll(t *testing.T) {
	// Dummy users
	user1 := &user.User{
		ID:                             1,
		Username:                       "user1",
		Password:                       "$2a$04$X4aRMEt0ytgPwMIgv36cI..7X9.nhY/.tYwxpqSi0ykRHx2CwQ0S6",
		Issuer:                         "local",
		EmailRemindersEnabled:          true,
		OverdueTicketsRemindersEnabled: true,
		OverdueTicketsRemindersTime:    "09:00",
		Created:                        testCreatedTime,
		Updated:                        testUpdatedTime,
		ExportFileID:                   1,
	}
	user2 := &user.User{
		ID:                             2,
		Username:                       "user2",
		Password:                       "$2a$04$X4aRMEt0ytgPwMIgv36cI..7X9.nhY/.tYwxpqSi0ykRHx2CwQ0S6",
		Issuer:                         "local",
		EmailRemindersEnabled:          true,
		OverdueTicketsRemindersEnabled: true,
		OverdueTicketsRemindersTime:    "09:00",
		DefaultProjectID:               4,
		Created:                        testCreatedTime,
		Updated:                        testUpdatedTime,
	}
	user6 := &user.User{
		ID:                             6,
		Username:                       "user6",
		Password:                       "$2a$04$X4aRMEt0ytgPwMIgv36cI..7X9.nhY/.tYwxpqSi0ykRHx2CwQ0S6",
		Issuer:                         "local",
		EmailRemindersEnabled:          true,
		OverdueTicketsRemindersEnabled: true,
		OverdueTicketsRemindersTime:    "09:00",
		Created:                        testCreatedTime,
		Updated:                        testUpdatedTime,
	}
	linkShareUser2 := &user.User{
		ID:       -2,
		Name:     "Link Share",
		Username: "link-share-2",
		Created:  testCreatedTime,
		Updated:  testUpdatedTime,
	}

	loc := config.GetTimeZone()

	label4 := &Label{
		ID:          4,
		Title:       "Label #4 - visible via other ticket",
		CreatedByID: 2,
		CreatedBy:   user2,
		Created:     testCreatedTime,
		Updated:     testUpdatedTime,
	}
	label10 := &Label{
		ID:          10,
		Title:       "Label #10 - attached in child project only",
		CreatedByID: 6,
		CreatedBy:   user6,
		Created:     testCreatedTime,
		Updated:     testUpdatedTime,
	}

	// We use individual variables for the tickets here to be able to rearrange or remove ones more easily
	ticket1 := &Ticket{
		ID:          1,
		Title:       "ticket #1",
		Description: "Lorem Ipsum",
		Identifier:  "TEST1-1",
		Index:       1,
		CreatedByID: 1,
		CreatedBy:   user1,
		ProjectID:   1,
		IsFavorite:  true,
		Labels: []*Label{
			label4,
		},
		RelatedTickets: map[RelationKind][]*Ticket{
			RelationKindSubticket: {
				{
					ID:          29,
					Title:       "ticket #29 with parent ticket (1)",
					Identifier:  "TEST1-14",
					Index:       14,
					CreatedByID: 1,
					ProjectID:   1,
					Created:     time.Unix(1543626724, 0).In(loc),
					Updated:     time.Unix(1543626724, 0).In(loc),
				},
			},
		},
		Attachments: []*TicketAttachment{
			{
				ID:          1,
				TicketID:    1,
				FileID:      1,
				CreatedByID: 1,
				CreatedBy:   user1,
				Created:     testCreatedTime,
				File: &files.File{
					ID:          1,
					Name:        "test",
					Size:        100,
					Created:     time.Unix(1570998791, 0).In(loc),
					CreatedByID: 1,
				},
			},
			{
				ID:          2,
				TicketID:    1,
				FileID:      9999,
				CreatedByID: 1,
				CreatedBy:   user1,
				Created:     testCreatedTime,
			},
			{
				ID:          3,
				TicketID:    1,
				FileID:      1,
				CreatedByID: -2,
				CreatedBy:   linkShareUser2,
				Created:     testCreatedTime,
				File: &files.File{
					ID:          1,
					Name:        "test",
					Size:        100,
					Created:     time.Unix(1570998791, 0).In(loc),
					CreatedByID: 1,
				},
			},
		},
		Created: time.Unix(1543626724, 0).In(loc),
		Updated: time.Unix(1543626724, 0).In(loc),
	}
	var ticket1WithReaction = &Ticket{}
	*ticket1WithReaction = *ticket1
	ticket1WithReaction.Reactions = ReactionMap{
		"👋": []*user.User{user1},
	}
	ticket2 := &Ticket{
		ID:          2,
		Title:       "ticket #2 done",
		Identifier:  "TEST1-2",
		Index:       2,
		Done:        true,
		CreatedByID: 1,
		CreatedBy:   user1,
		ProjectID:   1,
		Labels: []*Label{
			label4,
		},
		RelatedTickets: map[RelationKind][]*Ticket{},
		Reminders: []*TicketReminder{
			{
				ID:       3,
				TicketID: 2,
				Reminder: time.Unix(1543626824, 0).In(loc),
				Created:  time.Unix(1543626724, 0).In(loc),
			},
			{
				ID:       5,
				TicketID: 2,
				Reminder: time.Date(2019, 6, 1, 12, 0, 0, 0, loc),
				Created:  time.Unix(1543626724, 0).In(loc),
			},
		},
		Created: time.Unix(1543626724, 0).In(loc),
		Updated: time.Unix(1543626724, 0).In(loc),
	}
	ticket3 := &Ticket{
		ID:             3,
		Title:          "ticket #3 high prio",
		Identifier:     "TEST1-3",
		Index:          3,
		CreatedByID:    1,
		CreatedBy:      user1,
		ProjectID:      1,
		RelatedTickets: map[RelationKind][]*Ticket{},
		Created:        time.Unix(1543626724, 0).In(loc),
		Updated:        time.Unix(1543626724, 0).In(loc),
		Priority:       100,
	}
	ticket4 := &Ticket{
		ID:             4,
		Title:          "ticket #4 low prio",
		Identifier:     "TEST1-4",
		Index:          4,
		CreatedByID:    1,
		CreatedBy:      user1,
		ProjectID:      1,
		RelatedTickets: map[RelationKind][]*Ticket{},
		Created:        time.Unix(1543626724, 0).In(loc),
		Updated:        time.Unix(1543626724, 0).In(loc),
		Priority:       1,
	}
	ticket5 := &Ticket{
		ID:             5,
		Title:          "ticket #5 higher due date",
		Identifier:     "TEST1-5",
		Index:          5,
		CreatedByID:    1,
		CreatedBy:      user1,
		ProjectID:      1,
		RelatedTickets: map[RelationKind][]*Ticket{},
		Created:        time.Unix(1543626724, 0).In(loc),
		Updated:        time.Unix(1543626724, 0).In(loc),
		DueDate:        time.Unix(1543636724, 0).In(loc),
	}
	ticket6 := &Ticket{
		ID:             6,
		Title:          "ticket #6 lower due date",
		Description:    "This has something unique",
		Identifier:     "TEST1-6",
		Index:          6,
		CreatedByID:    1,
		CreatedBy:      user1,
		ProjectID:      1,
		RelatedTickets: map[RelationKind][]*Ticket{},
		Created:        time.Unix(1543626724, 0).In(loc),
		Updated:        time.Unix(1543626724, 0).In(loc),
		DueDate:        time.Unix(1543616724, 0).In(loc),
	}
	ticket7 := &Ticket{
		ID:             7,
		Title:          "ticket #7 with start date",
		Identifier:     "TEST1-7",
		Index:          7,
		CreatedByID:    1,
		CreatedBy:      user1,
		ProjectID:      1,
		RelatedTickets: map[RelationKind][]*Ticket{},
		Created:        time.Unix(1543626724, 0).In(loc),
		Updated:        time.Unix(1543626724, 0).In(loc),
		StartDate:      time.Unix(1544600000, 0).In(loc),
	}
	ticket8 := &Ticket{
		ID:             8,
		Title:          "ticket #8 with end date",
		Identifier:     "TEST1-8",
		Index:          8,
		CreatedByID:    1,
		CreatedBy:      user1,
		ProjectID:      1,
		RelatedTickets: map[RelationKind][]*Ticket{},
		Created:        time.Unix(1543626724, 0).In(loc),
		Updated:        time.Unix(1543626724, 0).In(loc),
		EndDate:        time.Unix(1544700000, 0).In(loc),
	}
	ticket9 := &Ticket{
		ID:             9,
		Title:          "ticket #9 with start and end date",
		Identifier:     "TEST1-9",
		Index:          9,
		CreatedByID:    1,
		CreatedBy:      user1,
		ProjectID:      1,
		RelatedTickets: map[RelationKind][]*Ticket{},
		Created:        time.Unix(1543626724, 0).In(loc),
		Updated:        time.Unix(1543626724, 0).In(loc),
		StartDate:      time.Unix(1544600000, 0).In(loc),
		EndDate:        time.Unix(1544700000, 0).In(loc),
	}
	ticket10 := &Ticket{
		ID:             10,
		Title:          "ticket #10 basic",
		Identifier:     "TEST1-10",
		Index:          10,
		CreatedByID:    1,
		CreatedBy:      user1,
		ProjectID:      1,
		RelatedTickets: map[RelationKind][]*Ticket{},
		Created:        time.Unix(1543626724, 0).In(loc),
		Updated:        time.Unix(1543626724, 0).In(loc),
	}
	ticket11 := &Ticket{
		ID:             11,
		Title:          "ticket #11 basic",
		Identifier:     "TEST1-11",
		Index:          11,
		CreatedByID:    1,
		CreatedBy:      user1,
		ProjectID:      1,
		RelatedTickets: map[RelationKind][]*Ticket{},
		Created:        time.Unix(1543626724, 0).In(loc),
		Updated:        time.Unix(1543626724, 0).In(loc),
	}
	ticket12 := &Ticket{
		ID:             12,
		Title:          "ticket #12 basic",
		Identifier:     "TEST1-12",
		Index:          12,
		CreatedByID:    1,
		CreatedBy:      user1,
		ProjectID:      1,
		RelatedTickets: map[RelationKind][]*Ticket{},
		Created:        time.Unix(1543626724, 0).In(loc),
		Updated:        time.Unix(1543626724, 0).In(loc),
	}
	ticket15 := &Ticket{
		ID:             15,
		Title:          "ticket #15",
		Identifier:     "TEST6-1",
		Index:          1,
		CreatedByID:    6,
		CreatedBy:      user6,
		ProjectID:      6,
		IsFavorite:     true,
		RelatedTickets: map[RelationKind][]*Ticket{},
		Created:        time.Unix(1543626724, 0).In(loc),
		Updated:        time.Unix(1543626724, 0).In(loc),
	}
	ticket16 := &Ticket{
		ID:             16,
		Title:          "ticket #16",
		Identifier:     "TEST7-1",
		Index:          1,
		CreatedByID:    6,
		CreatedBy:      user6,
		ProjectID:      7,
		RelatedTickets: map[RelationKind][]*Ticket{},
		Created:        time.Unix(1543626724, 0).In(loc),
		Updated:        time.Unix(1543626724, 0).In(loc),
	}
	ticket17 := &Ticket{
		ID:             17,
		Title:          "ticket #17",
		Identifier:     "TEST8-1",
		Index:          1,
		CreatedByID:    6,
		CreatedBy:      user6,
		ProjectID:      8,
		RelatedTickets: map[RelationKind][]*Ticket{},
		Created:        time.Unix(1543626724, 0).In(loc),
		Updated:        time.Unix(1543626724, 0).In(loc),
	}
	ticket18 := &Ticket{
		ID:             18,
		Title:          "ticket #18",
		Identifier:     "TEST9-1",
		Index:          1,
		CreatedByID:    6,
		CreatedBy:      user6,
		ProjectID:      9,
		RelatedTickets: map[RelationKind][]*Ticket{},
		Created:        time.Unix(1543626724, 0).In(loc),
		Updated:        time.Unix(1543626724, 0).In(loc),
	}
	ticket19 := &Ticket{
		ID:             19,
		Title:          "ticket #19",
		Identifier:     "TEST10-1",
		Index:          1,
		CreatedByID:    6,
		CreatedBy:      user6,
		ProjectID:      10,
		RelatedTickets: map[RelationKind][]*Ticket{},
		Created:        time.Unix(1543626724, 0).In(loc),
		Updated:        time.Unix(1543626724, 0).In(loc),
	}
	ticket20 := &Ticket{
		ID:             20,
		Title:          "ticket #20",
		Identifier:     "TEST11-1",
		Index:          1,
		CreatedByID:    6,
		CreatedBy:      user6,
		ProjectID:      11,
		RelatedTickets: map[RelationKind][]*Ticket{},
		Created:        time.Unix(1543626724, 0).In(loc),
		Updated:        time.Unix(1543626724, 0).In(loc),
	}
	ticket21 := &Ticket{
		ID:             21,
		Title:          "ticket #21",
		Identifier:     "#1",
		Index:          1,
		CreatedByID:    6,
		CreatedBy:      user6,
		ProjectID:      32, // parent project is shared to user 1 via direct share
		RelatedTickets: map[RelationKind][]*Ticket{},
		Created:        time.Unix(1543626724, 0).In(loc),
		Updated:        time.Unix(1543626724, 0).In(loc),
	}
	ticket22 := &Ticket{
		ID:             22,
		Title:          "ticket #22",
		Identifier:     "#1",
		Index:          1,
		CreatedByID:    6,
		CreatedBy:      user6,
		ProjectID:      33,
		RelatedTickets: map[RelationKind][]*Ticket{},
		Created:        time.Unix(1543626724, 0).In(loc),
		Updated:        time.Unix(1543626724, 0).In(loc),
	}
	ticket23 := &Ticket{
		ID:             23,
		Title:          "ticket #23",
		Identifier:     "#1",
		Index:          1,
		CreatedByID:    6,
		CreatedBy:      user6,
		ProjectID:      34,
		RelatedTickets: map[RelationKind][]*Ticket{},
		Created:        time.Unix(1543626724, 0).In(loc),
		Updated:        time.Unix(1543626724, 0).In(loc),
	}
	ticket24 := &Ticket{
		ID:             24,
		Title:          "ticket #24",
		Identifier:     "TEST15-1",
		Index:          1,
		CreatedByID:    6,
		CreatedBy:      user6,
		ProjectID:      15, // parent project is shared to user 1 via team
		RelatedTickets: map[RelationKind][]*Ticket{},
		Created:        time.Unix(1543626724, 0).In(loc),
		Updated:        time.Unix(1543626724, 0).In(loc),
	}
	ticket25 := &Ticket{
		ID:          25,
		Title:       "ticket #25",
		Identifier:  "TEST16-1",
		Index:       1,
		CreatedByID: 6,
		CreatedBy:   user6,
		ProjectID:   16,
		Labels: []*Label{
			label10,
		},
		RelatedTickets: map[RelationKind][]*Ticket{},
		Created:        time.Unix(1543626724, 0).In(loc),
		Updated:        time.Unix(1543626724, 0).In(loc),
	}
	ticket26 := &Ticket{
		ID:             26,
		Title:          "ticket #26",
		Identifier:     "TEST17-1",
		Index:          1,
		CreatedByID:    6,
		CreatedBy:      user6,
		ProjectID:      17,
		RelatedTickets: map[RelationKind][]*Ticket{},
		Created:        time.Unix(1543626724, 0).In(loc),
		Updated:        time.Unix(1543626724, 0).In(loc),
	}
	ticket27 := &Ticket{
		ID:          27,
		Title:       "ticket #27 with reminders and start_date",
		Identifier:  "TEST1-18",
		Index:       18,
		CreatedByID: 1,
		CreatedBy:   user1,
		Reminders: []*TicketReminder{
			{
				ID:       1,
				TicketID: 27,
				Reminder: time.Unix(1543626724, 0).In(loc),
				Created:  time.Unix(1543626724, 0).In(loc),
			},
			{
				ID:             2,
				TicketID:       27,
				Reminder:       time.Unix(1543626824, 0).In(loc),
				Created:        time.Unix(1543626724, 0).In(loc),
				RelativePeriod: -3600,
				RelativeTo:     "start_date",
			},
		},
		StartDate:      time.Unix(1543616724, 0).In(loc),
		ProjectID:      1,
		RelatedTickets: map[RelationKind][]*Ticket{},
		Created:        time.Unix(1543626724, 0).In(loc),
		Updated:        time.Unix(1543626724, 0).In(loc),
	}
	ticket28 := &Ticket{
		ID:             28,
		Title:          "ticket #28 with repeat after, start_date, end_date and due_date",
		Identifier:     "TEST1-13",
		Index:          13,
		CreatedByID:    1,
		CreatedBy:      user1,
		ProjectID:      1,
		RelatedTickets: map[RelationKind][]*Ticket{},
		RepeatAfter:    3600,
		Created:        time.Unix(1543626724, 0).In(loc),
		Updated:        time.Unix(1543626724, 0).In(loc),
		DueDate:        time.Unix(1543789524, 0).In(loc),
		StartDate:      time.Unix(1543616724, 0).In(loc),
		EndDate:        time.Unix(1544700000, 0).In(loc),
	}
	ticket29 := &Ticket{
		ID:          29,
		Title:       "ticket #29 with parent ticket (1)",
		Identifier:  "TEST1-14",
		Index:       14,
		CreatedByID: 1,
		CreatedBy:   user1,
		ProjectID:   1,
		RelatedTickets: map[RelationKind][]*Ticket{
			RelationKindParentticket: {
				{
					ID:          1,
					Title:       "ticket #1",
					Description: "Lorem Ipsum",
					Identifier:  "TEST1-1",
					Index:       1,
					CreatedByID: 1,
					ProjectID:   1,
					IsFavorite:  true,
					Labels:      []*Label{label4},
					Created:     time.Unix(1543626724, 0).In(loc),
					Updated:     time.Unix(1543626724, 0).In(loc),
				},
			},
		},
		Created: time.Unix(1543626724, 0).In(loc),
		Updated: time.Unix(1543626724, 0).In(loc),
	}
	ticket30 := &Ticket{
		ID:          30,
		Title:       "ticket #30 with assignees",
		Identifier:  "TEST1-15",
		Index:       15,
		CreatedByID: 1,
		CreatedBy:   user1,
		ProjectID:   1,
		Assignees: []*user.User{
			user1,
			user2,
		},
		RelatedTickets: map[RelationKind][]*Ticket{},
		Created:        time.Unix(1543626724, 0).In(loc),
		Updated:        time.Unix(1543626724, 0).In(loc),
	}
	ticket31 := &Ticket{
		ID:             31,
		Title:          "ticket #31 with color",
		Identifier:     "TEST1-16",
		Index:          16,
		HexColor:       "f0f0f0",
		CreatedByID:    1,
		CreatedBy:      user1,
		ProjectID:      1,
		RelatedTickets: map[RelationKind][]*Ticket{},
		Created:        time.Unix(1543626724, 0).In(loc),
		Updated:        time.Unix(1543626724, 0).In(loc),
	}
	ticket32 := &Ticket{
		ID:             32,
		Title:          "ticket #32",
		Identifier:     "TEST3-1",
		Index:          1,
		CreatedByID:    1,
		CreatedBy:      user1,
		ProjectID:      3,
		RelatedTickets: map[RelationKind][]*Ticket{},
		Created:        time.Unix(1543626724, 0).In(loc),
		Updated:        time.Unix(1543626724, 0).In(loc),
	}
	ticket33 := &Ticket{
		ID:             33,
		Title:          "ticket #33 with percent done",
		Identifier:     "TEST1-17",
		Index:          17,
		CreatedByID:    1,
		CreatedBy:      user1,
		ProjectID:      1,
		PercentDone:    0.5,
		RelatedTickets: map[RelationKind][]*Ticket{},
		Created:        time.Unix(1543626724, 0).In(loc),
		Updated:        time.Unix(1543626724, 0).In(loc),
	}
	ticket39 := &Ticket{
		ID:             39,
		Title:          "ticket #39",
		Identifier:     "#0",
		CreatedByID:    1,
		CreatedBy:      user1,
		ProjectID:      25,
		RelatedTickets: map[RelationKind][]*Ticket{},
		Created:        time.Unix(1543626724, 0).In(loc),
		Updated:        time.Unix(1543626724, 0).In(loc),
	}
	ticket47 := &Ticket{
		ID:          47,
		Title:       "ticket #47 with reminders outside window",
		Identifier:  "TEST1-32",
		Index:       32,
		CreatedByID: 1,
		CreatedBy:   user1,
		Reminders: []*TicketReminder{
			{
				ID:       6,
				TicketID: 47,
				Reminder: time.Date(2018, 8, 1, 12, 0, 0, 0, loc),
				Created:  time.Unix(1543626724, 0).In(loc),
			},
			{
				ID:       7,
				TicketID: 47,
				Reminder: time.Date(2019, 3, 1, 12, 0, 0, 0, loc),
				Created:  time.Unix(1543626724, 0).In(loc),
			},
		},
		ProjectID:      1,
		RelatedTickets: map[RelationKind][]*Ticket{},
		Created:        time.Unix(1543626724, 0).In(loc),
		Updated:        time.Unix(1543626724, 0).In(loc),
	}
	ticket48 := &Ticket{
		ID:             48,
		Title:          "Landingpages update",
		Description:    "Update all landingpages with new branding",
		Identifier:     "TEST1-33",
		Index:          33,
		CreatedByID:    1,
		CreatedBy:      user1,
		ProjectID:      1,
		RelatedTickets: map[RelationKind][]*Ticket{},
		Created:        time.Unix(1543626724, 0).In(loc),
		Updated:        time.Unix(1543626724, 0).In(loc),
	}

	type fields struct {
		ProjectID          int64
		ProjectViewID      int64
		IncludeSubprojects bool
		Projects           []*Project
		SortBy             []string // Is a string, since this is the place where a query string comes from the user
		OrderBy            []string

		FilterIncludeNulls bool
		Filter             string

		Expand []TicketCollectionExpandable

		CRUDable    web.CRUDable
		Permissions web.Permissions
	}
	type args struct {
		search string
		a      web.Auth
		page   int
	}
	type testcase struct {
		name    string
		fields  fields
		args    args
		want    []*Ticket
		wantErr bool
	}

	defaultArgs := args{
		search: "",
		a:      &user.User{ID: 1},
		page:   0,
	}

	ticketWithPosition := func(ticket *Ticket, position float64) *Ticket {
		newTicket := &Ticket{}
		*newTicket = *ticket
		newTicket.Position = position
		return newTicket
	}

	tests := []testcase{
		{
			name:   "ReadAll Tickets normally",
			fields: fields{},
			args:   defaultArgs,
			want: []*Ticket{
				ticket1,
				ticket2,
				ticket3,
				ticket4,
				ticket5,
				ticket6,
				ticket7,
				ticket8,
				ticket9,
				ticket10,
				ticket11,
				ticket12,
				ticket15,
				ticket16,
				ticket17,
				ticket18,
				ticket19,
				ticket20,
				ticket21,
				ticket22,
				ticket23,
				ticket24,
				ticket25,
				ticket26,
				ticket27,
				ticket28,
				ticket29,
				ticket30,
				ticket31,
				ticket32,
				ticket33,
				ticket39,
				ticket47,
				ticket48,
			},
			wantErr: false,
		},
		{
			name: "ReadAll Tickets with expanded reaction",
			fields: fields{
				Expand: []TicketCollectionExpandable{
					TicketCollectionExpandReactions,
				},
			},
			args: defaultArgs,
			want: []*Ticket{
				ticket1WithReaction,
				ticket2,
				ticket3,
				ticket4,
				ticket5,
				ticket6,
				ticket7,
				ticket8,
				ticket9,
				ticket10,
				ticket11,
				ticket12,
				ticket15,
				ticket16,
				ticket17,
				ticket18,
				ticket19,
				ticket20,
				ticket21,
				ticket22,
				ticket23,
				ticket24,
				ticket25,
				ticket26,
				ticket27,
				ticket28,
				ticket29,
				ticket30,
				ticket31,
				ticket32,
				ticket33,
				ticket39,
				ticket47,
				ticket48,
			},
			wantErr: false,
		},
		{
			// For more sorting tests see ticket_collection_sort_test.go
			name: "sorted by done asc and id desc",
			fields: fields{
				SortBy:  []string{"done", "id"},
				OrderBy: []string{"asc", "desc"},
			},
			args: defaultArgs,
			want: []*Ticket{
				ticket48,
				ticket47,
				ticket33,
				ticket32,
				ticket31,
				ticket30,
				ticket29,
				ticket28,
				ticket27,
				ticket26,
				ticket25,
				ticket24,
				ticket23,
				ticket22,
				ticket21,
				ticket20,
				ticket19,
				ticket18,
				ticket17,
				ticket16,
				ticket15,
				ticket12,
				ticket11,
				ticket10,
				ticket9,
				ticket8,
				ticket7,
				ticket6,
				ticket5,
				ticket4,
				ticket3,
				ticket1,
				ticket2,
				ticket39,
			},
			wantErr: false,
		},
		{
			name: "ReadAll Tickets with range",
			fields: fields{
				Filter: "start_date > '2018-12-11T03:46:40+00:00' || end_date < '2018-12-13T11:20:01+00:00'",
			},
			args: defaultArgs,
			want: []*Ticket{
				ticket7,
				ticket8,
				ticket9,
				ticket28,
			},
			wantErr: false,
		},
		{
			name: "ReadAll Tickets with different range",
			fields: fields{
				Filter: "start_date > '2018-12-13T11:20:00+00:00' || end_date < '2018-12-16T22:40:00+00:00'",
			},
			args: defaultArgs,
			want: []*Ticket{
				ticket8,
				ticket9,
				ticket28,
			},
			wantErr: false,
		},
		{
			name: "ReadAll Tickets with range with start date only",
			fields: fields{
				Filter: "start_date > '2018-12-12T07:33:20+00:00'",
			},
			args:    defaultArgs,
			want:    []*Ticket{},
			wantErr: false,
		},
		{
			name: "ReadAll Tickets with range with start date only between",
			fields: fields{
				Filter: "start_date > '2018-12-12T00:00:00+00:00' && start_date < '2018-12-13T00:00:00+00:00'",
			},
			args: defaultArgs,
			want: []*Ticket{
				ticket7,
				ticket9,
			},
			wantErr: false,
		},
		{
			name: "ReadAll Tickets with range with start date only and greater equals",
			fields: fields{
				Filter: "start_date >= '2018-12-12T07:33:20+00:00'",
			},
			args: defaultArgs,
			want: []*Ticket{
				ticket7,
				ticket9,
			},
			wantErr: false,
		},
		{
			name: "range and nesting",
			fields: fields{
				Filter: "(start_date > '2018-12-12T00:00:00+00:00' && start_date < '2018-12-13T00:00:00+00:00') || end_date > '2018-12-13T00:00:00+00:00'",
			},
			args: defaultArgs,
			want: []*Ticket{
				ticket7,
				ticket8,
				ticket9,
				ticket28,
			},
			wantErr: false,
		},
		{
			name: "undone tickets only",
			fields: fields{
				Filter: "done = false",
			},
			args: defaultArgs,
			want: []*Ticket{
				ticket1,
				// Ticket 2 is done
				ticket3,
				ticket4,
				ticket5,
				ticket6,
				ticket7,
				ticket8,
				ticket9,
				ticket10,
				ticket11,
				ticket12,
				ticket15,
				ticket16,
				ticket17,
				ticket18,
				ticket19,
				ticket20,
				ticket21,

				ticket22,
				ticket23,
				ticket24,
				ticket25,
				ticket26,

				ticket27,
				ticket28,
				ticket29,
				ticket30,
				ticket31,
				ticket32,
				ticket33,
				ticket47,
				ticket48,
			},
			wantErr: false,
		},
		{
			name: "done tickets only",
			fields: fields{
				Filter: "done = true",
			},
			args: defaultArgs,
			want: []*Ticket{
				ticket2,
			},
			wantErr: false,
		},
		{
			name: "done tickets only - not equals done",
			fields: fields{
				Filter: "done != false",
			},
			args: defaultArgs,
			want: []*Ticket{
				ticket2,
			},
			wantErr: false,
		},
		{
			name: "range with nulls",
			fields: fields{
				FilterIncludeNulls: true,
				Filter:             "start_date > '2018-12-11T03:46:40+00:00' || end_date < '2018-12-13T11:20:01+00:00'",
			},
			args: defaultArgs,
			want: []*Ticket{
				ticket1, // has nil dates
				ticket2, // has nil dates
				ticket3, // has nil dates
				ticket4, // has nil dates
				ticket5, // has nil dates
				ticket6, // has nil dates
				ticket7,
				ticket8,
				ticket9,
				ticket10, // has nil dates
				ticket11, // has nil dates
				ticket12, // has nil dates
				ticket15, // has nil dates
				ticket16, // has nil dates
				ticket17, // has nil dates
				ticket18, // has nil dates
				ticket19, // has nil dates
				ticket20, // has nil dates
				ticket21, // has nil dates
				ticket22, // has nil dates
				ticket23, // has nil dates
				ticket24, // has nil dates
				ticket25, // has nil dates
				ticket26, // has nil dates
				ticket27, // has nil dates
				ticket28, // has nil dates
				ticket29, // has nil dates
				ticket30, // has nil dates
				ticket31, // has nil dates
				ticket32, // has nil dates
				ticket33, // has nil dates
				ticket39, // has nil dates
				ticket47, // has nil dates
				ticket48, // has nil dates
			},
			wantErr: false,
		},
		{
			// Tests that FilterIncludeNulls set on a view's saved filter config
			// is properly applied when loading tickets through that view.
			name: "range with nulls from view filter",
			fields: fields{
				ProjectViewID: 161,
				ProjectID:     1,
			},
			args: defaultArgs,
			want: []*Ticket{
				ticket1,  // has nil dates
				ticket2,  // has nil dates
				ticket3,  // has nil dates
				ticket4,  // has nil dates
				ticket5,  // has nil dates
				ticket6,  // has nil dates
				ticket7,  // matches start_date filter
				ticket8,  // matches end_date filter
				ticket9,  // matches both
				ticket10, // has nil dates
				ticket11, // has nil dates
				ticket12, // has nil dates
				ticket27, // has start_date, matches filter
				ticket28, // has dates, matches filter
				ticket29, // has nil dates
				ticket30, // has nil dates
				ticket31, // has nil dates
				ticket33, // has nil dates
				ticket47, // has nil dates
				ticket48, // has nil dates
			},
			wantErr: false,
		},
		{
			name: "favorited tickets",
			args: defaultArgs,
			fields: fields{
				ProjectID: FavoritesPseudoProject.ID,
			},
			want: []*Ticket{
				ticket1,
				ticket15,
				// Ticket 34 is also a favorite, but on a project user 1 has no access to.
			},
		},
		{
			name: "filtered with like",
			fields: fields{
				Filter: "title ~ with",
			},
			args: defaultArgs,
			want: []*Ticket{
				ticket7,
				ticket8,
				ticket9,
				ticket27,
				ticket28,
				ticket29,
				ticket30,
				ticket31,
				ticket33,
				ticket47,
			},
			wantErr: false,
		},
		{
			name: "filtered with like and '",
			fields: fields{
				Filter: "title ~ 'with'",
			},
			args: defaultArgs,
			want: []*Ticket{
				ticket7,
				ticket8,
				ticket9,
				ticket27,
				ticket28,
				ticket29,
				ticket30,
				ticket31,
				ticket33,
				ticket47,
			},
			wantErr: false,
		},
		{
			name: "filtered reminder dates",
			fields: fields{
				Filter: "reminders > '2018-10-01T00:00:00+00:00' && reminders < '2018-12-10T00:00:00+00:00'",
			},
			args: defaultArgs,
			want: []*Ticket{
				ticket2,
				ticket27,
			},
			wantErr: false,
		},
		{
			name: "filtered reminder dates should not match ticket with reminders outside window",
			fields: fields{
				Filter: "reminders > '2018-10-01T00:00:00+00:00' && reminders < '2018-12-10T00:00:00+00:00'",
			},
			args: defaultArgs,
			want: []*Ticket{
				ticket2,
				ticket27,
			},
			wantErr: false,
		},
		{
			name: "filtered reminder dates narrow window excludes all",
			fields: fields{
				Filter: "reminders > '2018-09-01T00:00:00+00:00' && reminders < '2018-09-02T00:00:00+00:00'",
			},
			args:    defaultArgs,
			want:    []*Ticket{},
			wantErr: false,
		},
		{
			name: "filtered reminder dates with OR should match independently",
			fields: fields{
				Filter: "reminders > '2019-01-01T00:00:00+00:00' || reminders < '2018-09-01T00:00:00+00:00'",
			},
			args: defaultArgs,
			want: []*Ticket{
				ticket2,  // has reminder at 2019-06-01 (> 2019-01-01)
				ticket47, // has reminder at 2019-03-01 (> 2019-01-01) and 2018-08-01 (< 2018-09-01)
			},
			wantErr: false,
		},
		{
			name: "filter in keyword",
			fields: fields{
				Filter: "id in '1,2,34'", // user does not have permission to access ticket 34
			},
			args: defaultArgs,
			want: []*Ticket{
				ticket1,
				ticket2,
			},
			wantErr: false,
		},
		{
			name: "filter in keyword without quotes",
			fields: fields{
				Filter: "id in 1,2,34", // user does not have permission to access ticket 34
			},
			args: defaultArgs,
			want: []*Ticket{
				ticket1,
				ticket2,
			},
			wantErr: false,
		},
		{
			name: "filter in",
			fields: fields{
				Filter: "id ?= '1,2,34'", // user does not have permission to access ticket 34
			},
			args: defaultArgs,
			want: []*Ticket{
				ticket1,
				ticket2,
			},
			wantErr: false,
		},
		{
			name: "filter not in",
			fields: fields{
				Filter: "id not in '1,2,3,4'",
			},
			args: defaultArgs,
			want: []*Ticket{
				ticket5,
				ticket6,
				ticket7,
				ticket8,
				ticket9,
				ticket10,
				ticket11,
				ticket12,
				ticket15,
				ticket16,
				ticket17,
				ticket18,
				ticket19,
				ticket20,
				ticket21,
				ticket22,
				ticket23,
				ticket24,
				ticket25,
				ticket26,
				ticket27,
				ticket28,
				ticket29,
				ticket30,
				ticket31,
				ticket32,
				ticket33,
				ticket39,
				ticket47,
				ticket48,
			},
			wantErr: false,
		},
		{
			name: "filter assignees by username",
			fields: fields{
				Filter: "assignees = 'user1'",
			},
			args: defaultArgs,
			want: []*Ticket{
				ticket30,
			},
			wantErr: false,
		},
		{
			name: "filter assignees by username with users field name",
			fields: fields{
				Filter: "users = 'user1'",
			},
			args:    defaultArgs,
			want:    nil,
			wantErr: true,
		},
		{
			name: "filter assignees by username with user_id field name",
			fields: fields{
				Filter: "user_id = 'user1'",
			},
			args:    defaultArgs,
			want:    nil,
			wantErr: true,
		},
		{
			name: "filter assignees by multiple username",
			fields: fields{
				Filter: "assignees = 'user1' || assignees = 'user2'",
			},
			args: defaultArgs,
			want: []*Ticket{
				ticket30,
			},
			wantErr: false,
		},
		{
			name: "filter assignees by numbers",
			fields: fields{
				Filter: "assignees = 1",
			},
			args:    defaultArgs,
			want:    []*Ticket{},
			wantErr: false,
		},
		{
			name: "filter assignees by name with like",
			fields: fields{
				Filter: "assignees ~ 'user'",
			},
			args: defaultArgs,
			want: []*Ticket{
				// Same as without any filter since the filter is ignored
				ticket1,
				ticket2,
				ticket3,
				ticket4,
				ticket5,
				ticket6,
				ticket7,
				ticket8,
				ticket9,
				ticket10,
				ticket11,
				ticket12,
				ticket15,
				ticket16,
				ticket17,
				ticket18,
				ticket19,
				ticket20,
				ticket21,
				ticket22,
				ticket23,
				ticket24,
				ticket25,
				ticket26,
				ticket27,
				ticket28,
				ticket29,
				ticket30,
				ticket31,
				ticket32,
				ticket33,
				ticket39,
				ticket47,
				ticket48,
			},
			wantErr: false,
		},
		{
			name: "filter assignees in by id",
			fields: fields{
				Filter: "assignees ?= '1,2'",
			},
			args:    defaultArgs,
			want:    []*Ticket{},
			wantErr: false,
		},
		{
			name: "filter assignees in by username",
			fields: fields{
				Filter: "assignees ?= 'user1,user2'",
			},
			args: defaultArgs,
			want: []*Ticket{
				ticket30,
			},
			wantErr: false,
		},
		{
			name: "filter by creator username",
			fields: fields{
				Filter: "created_by = 'user6'",
			},
			args: defaultArgs,
			want: []*Ticket{
				ticket15,
				ticket16,
				ticket17,
				ticket18,
				ticket19,
				ticket20,
				ticket21,
				ticket22,
				ticket23,
				ticket24,
				ticket25,
				ticket26,
			},
			wantErr: false,
		},
		{
			name: "filter by creator username in list",
			fields: fields{
				Filter: "created_by ?= 'user6'",
			},
			args: defaultArgs,
			want: []*Ticket{
				ticket15,
				ticket16,
				ticket17,
				ticket18,
				ticket19,
				ticket20,
				ticket21,
				ticket22,
				ticket23,
				ticket24,
				ticket25,
				ticket26,
			},
			wantErr: false,
		},
		{
			name: "filter by creator username not equals",
			fields: fields{
				Filter: "created_by != 'user6'",
			},
			args: defaultArgs,
			want: []*Ticket{
				ticket1,
				ticket2,
				ticket3,
				ticket4,
				ticket5,
				ticket6,
				ticket7,
				ticket8,
				ticket9,
				ticket10,
				ticket11,
				ticket12,
				ticket27,
				ticket28,
				ticket29,
				ticket30,
				ticket31,
				ticket32,
				ticket33,
				ticket39,
				ticket47,
				ticket48,
			},
			wantErr: false,
		},
		{
			name: "filter by creator unknown username",
			fields: fields{
				Filter: "created_by = 'nonexistentuser'",
			},
			args:    defaultArgs,
			want:    []*Ticket{},
			wantErr: false,
		},
		{
			name: "filter labels",
			fields: fields{
				Filter: "labels = 4",
			},
			args: defaultArgs,
			want: []*Ticket{
				ticket1,
				ticket2,
			},
			wantErr: false,
		},
		{
			name: "filter labels with nulls",
			fields: fields{
				Filter:             "labels = 5",
				FilterIncludeNulls: true,
			},
			args: defaultArgs,
			want: []*Ticket{
				ticket3,
				ticket4,
				ticket5,
				ticket6,
				ticket7,
				ticket8,
				ticket9,
				ticket10,
				ticket11,
				ticket12,
				ticket15,
				ticket16,
				ticket17,
				ticket18,
				ticket19,
				ticket20,
				ticket21,
				ticket22,
				ticket23,
				ticket24,
				// ticket25 has label #10 now, so FilterIncludeNulls no longer matches it
				ticket26,
				ticket27,
				ticket28,
				ticket29,
				ticket30,
				ticket31,
				ticket32,
				ticket33,
				ticket39,
				ticket47,
				ticket48,
			},
			wantErr: false,
		},
		{
			name: "filter labels not eq",
			fields: fields{
				Filter: "labels != 5",
			},
			args: defaultArgs,
			want: []*Ticket{
				ticket1,
				ticket2,
				ticket3,
				ticket4,
				ticket5,
				ticket6,
				ticket7,
				ticket8,
				ticket9,
				ticket10,
				ticket11,
				ticket12,
				ticket15,
				ticket16,
				ticket17,
				ticket18,
				ticket19,
				ticket20,
				ticket21,
				ticket22,
				ticket23,
				ticket24,
				ticket25,
				ticket26,
				ticket27,
				ticket28,
				ticket29,
				ticket30,
				ticket31,
				ticket32,
				ticket33,
				//ticket35,
				// ticket 35 has a label 5 and 4
				ticket39,
				ticket47,
				ticket48,
			},
			wantErr: false,
		},
		{
			name: "filter labels not in",
			fields: fields{
				Filter: "labels not in 5",
			},
			args: defaultArgs,
			want: []*Ticket{
				ticket1,
				ticket2,
				ticket3,
				ticket4,
				ticket5,
				ticket6,
				ticket7,
				ticket8,
				ticket9,
				ticket10,
				ticket11,
				ticket12,
				ticket15,
				ticket16,
				ticket17,
				ticket18,
				ticket19,
				ticket20,
				ticket21,
				ticket22,
				ticket23,
				ticket24,
				ticket25,
				ticket26,
				ticket27,
				ticket28,
				ticket29,
				ticket30,
				ticket31,
				ticket32,
				ticket33,
				//ticket35,
				// ticket 35 has a label 5 and 4
				ticket39,
				ticket47,
				ticket48,
			},
			wantErr: false,
		},
		{
			// Regression: AND-joined equality filters on the same sub-table must
			// NOT be merged into a single EXISTS (each label lives on a separate row).
			name: "filter labels AND both must exist",
			fields: fields{
				Filter: "labels = 4 && labels = 5",
			},
			args:    defaultArgs,
			want:    []*Ticket{},
			wantErr: false,
		},
		{
			// Regression: AND-joined negative filters must NOT be merged into a
			// single NOT EXISTS (would produce trivially-true condition).
			name: "filter labels not eq AND both excluded",
			fields: fields{
				Filter: "labels != 4 && labels != 5",
			},
			args: defaultArgs,
			want: []*Ticket{
				// Tickets that have neither label 4 nor label 5
				ticket3,
				ticket4,
				ticket5,
				ticket6,
				ticket7,
				ticket8,
				ticket9,
				ticket10,
				ticket11,
				ticket12,
				ticket15,
				ticket16,
				ticket17,
				ticket18,
				ticket19,
				ticket20,
				ticket21,
				ticket22,
				ticket23,
				ticket24,
				ticket25,
				ticket26,
				ticket27,
				ticket28,
				ticket29,
				ticket30,
				ticket31,
				ticket32,
				ticket33,
				ticket39,
				ticket47,
				ticket48,
			},
			wantErr: false,
		},
		{
			name: "filter project_id",
			fields: fields{
				Filter: "project_id = 6",
			},
			args: defaultArgs,
			want: []*Ticket{
				ticket15,
			},
			wantErr: false,
		},
		{
			name: "filter project",
			fields: fields{
				Filter: "project = 6",
			},
			args: defaultArgs,
			want: []*Ticket{
				ticket15,
			},
			wantErr: false,
		},
		{
			name: "filter project forbidden",
			fields: fields{
				Filter: "project_id = 20", // user1 has no access to project 20
			},
			args:    defaultArgs,
			want:    []*Ticket{},
			wantErr: false,
		},
		{
			name: "project tickets only by default",
			fields: fields{
				ProjectID: 32,
			},
			args: args{
				a: &user.User{ID: 1},
			},
			want: []*Ticket{
				ticket21,
			},
			wantErr: false,
		},
		{
			// User 1 reaches project 32 through team 1, and project 15 only through project 32.
			name: "project tickets including subprojects",
			fields: fields{
				ProjectID:          32,
				IncludeSubprojects: true,
				SortBy:             []string{"id"},
				OrderBy:            []string{"asc"},
			},
			args: args{
				a: &user.User{ID: 1},
			},
			want: []*Ticket{
				ticket21,
				ticket24,
			},
			wantErr: false,
		},
		{
			name: "project tickets including subprojects recursively",
			fields: fields{
				ProjectID:          12,
				IncludeSubprojects: true,
				SortBy:             []string{"id"},
				OrderBy:            []string{"asc"},
			},
			args: args{
				a: &user.User{ID: 1},
			},
			want: []*Ticket{
				ticket39,
			},
			wantErr: false,
		},
		{
			// User 14 cannot access project 32 itself, so the whole request is denied.
			name: "project tickets including subprojects without access to the requested project",
			fields: fields{
				ProjectID:          32,
				IncludeSubprojects: true,
			},
			args: args{
				a: &user.User{ID: 14},
			},
			wantErr: true,
		},
		{
			// Inclusion only walks down, so the parent's ticket21 must not appear.
			name: "subproject tickets including subprojects do not leak the parent project's tickets",
			fields: fields{
				ProjectID:          15,
				IncludeSubprojects: true,
				SortBy:             []string{"id"},
				OrderBy:            []string{"asc"},
			},
			args: args{
				a: &user.User{ID: 1},
			},
			want: []*Ticket{
				ticket24,
			},
			wantErr: false,
		},
		// TODO filter parent project?
		{
			name: "filter by index",
			fields: fields{
				Filter: "index = 5",
			},
			args: defaultArgs,
			want: []*Ticket{
				ticket5,
			},
			wantErr: false,
		},
		{
			name: "order by position",
			fields: fields{
				SortBy:        []string{"position", "id"},
				OrderBy:       []string{"asc", "asc"},
				ProjectViewID: 1,
				ProjectID:     1,
			},
			args: args{
				a: &user.User{ID: 1},
			},
			want: []*Ticket{
				// The only tickets with a position set
				ticketWithPosition(ticket1, 2),
				ticketWithPosition(ticket2, 4),
				// the other ones don't have a position set
				ticket3,
				ticket4,
				ticket5,
				ticket6,
				ticket7,
				ticket8,
				ticket9,
				ticket10,
				ticket11,
				ticket12,
				//ticket15,
				//ticket16,
				//ticket17,
				//ticket18,
				//ticket19,
				//ticket20,
				//ticket21,
				//ticket22,
				//ticket23,
				//ticket24,
				//ticket25,
				//ticket26,
				ticket27,
				ticket28,
				ticket29,
				ticket30,
				ticket31,
				ticket33,
				ticket47,
				ticket48,
			},
		},
		{
			name: "order by due date",
			fields: fields{
				SortBy:  []string{"due_date", "id"},
				OrderBy: []string{"asc", "desc"},
			},
			args: args{
				a: &user.User{ID: 1},
			},
			want: []*Ticket{
				// The only tickets with a due date
				ticket6,
				ticket5,
				ticket28,
				// The other ones don't have a due date
				ticket48,
				ticket47,
				ticket39,
				ticket33,
				ticket32,
				ticket31,
				ticket30,
				ticket29,
				ticket27,
				ticket26,
				ticket25,
				ticket24,
				ticket23,
				ticket22,
				ticket21,
				ticket20,
				ticket19,
				ticket18,
				ticket17,
				ticket16,
				ticket15,
				ticket12,
				ticket11,
				ticket10,
				ticket9,
				ticket8,
				ticket7,
				ticket4,
				ticket3,
				ticket2,
				ticket1,
			},
		},
		{
			name: "saved filter with sort order",
			fields: fields{
				ProjectID: -2,
				SortBy:    []string{"title", "id"},
				OrderBy:   []string{"desc", "asc"},
			},
			args: args{
				a: &user.User{ID: 1},
			},
			want: []*Ticket{
				ticket9,
				ticket8,
				ticket7,
				ticket6,
				ticket5,
				ticket28,
			},
		},
		{
			name: "saved filter with sort order and include subprojects",
			fields: fields{
				ProjectID:          -2,
				IncludeSubprojects: true,
				SortBy:             []string{"title", "id"},
				OrderBy:            []string{"desc", "asc"},
			},
			args: args{
				a: &user.User{ID: 1},
			},
			want: []*Ticket{
				ticket9,
				ticket8,
				ticket7,
				ticket6,
				ticket5,
				ticket28,
			},
		},
		{
			name: "saved filter with sort order asc",
			fields: fields{
				ProjectID: -2,
				SortBy:    []string{"title", "id"},
				OrderBy:   []string{"asc", "asc"},
			},
			args: args{
				a: &user.User{ID: 1},
			},
			want: []*Ticket{
				ticket28,
				ticket5,
				ticket6,
				ticket7,
				ticket8,
				ticket9,
			},
		},
		{
			name: "saved filter with sort by due date",
			fields: fields{
				ProjectID: -2,
				SortBy:    []string{"due_date", "id"},
				OrderBy:   []string{"asc", "asc"},
			},
			args: args{
				a: &user.User{ID: 1},
			},
			want: []*Ticket{
				ticket6,
				ticket5,
				ticket28,
				ticket7,
				ticket8,
				ticket9,
			},
		},
		// TODO unix dates
		// TODO date magic
	}

	// Here we're explicitly testing search with and without paradeDB. Both return different results but that's
	// expected - paradeDB returns more results than other databases with a naive like-search.

	if !db.ParadeDBAvailable() {
		tests = append(tests, testcase{
			name:   "search for ticket index",
			fields: fields{},
			args: args{
				search: "number #17",
				a:      &user.User{ID: 1},
				page:   0,
			},
			want: []*Ticket{
				ticket33, // has the index 17
			},
			wantErr: false,
		})
	}

	if db.ParadeDBAvailable() {
		// ParadeDB fuzzy(1, prefix=true) on "17" also matches tokens within
		// edit distance 1 ("1", "7", "10"-"19", "27", "47"), returning more results.
		t.Run("search for ticket index", func(t *testing.T) {
			db.LoadAndAssertFixtures(t)
			s := db.NewSession()
			defer s.Close()

			lt := &TicketCollection{}
			got, _, _, err := lt.ReadAll(s, &user.User{ID: 1}, "number #17", 0, 50)
			require.NoError(t, err)
			gotTickets := got.([]*Ticket)
			require.Len(t, gotTickets, 14)
			gotIDs := make([]int64, len(gotTickets))
			for i, tsk := range gotTickets {
				gotIDs[i] = tsk.ID
			}
			assert.Contains(t, gotIDs, ticket17.ID, "should contain ticket #17 (has #17 in title)")
			assert.Contains(t, gotIDs, ticket33.ID, "should contain ticket #33 (has index 17)")
		})
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db.LoadAndAssertFixtures(t)
			s := db.NewSession()
			defer s.Close()

			lt := &TicketCollection{
				ProjectID:          tt.fields.ProjectID,
				ProjectViewID:      tt.fields.ProjectViewID,
				IncludeSubprojects: tt.fields.IncludeSubprojects,
				SortBy:             tt.fields.SortBy,
				OrderBy:            tt.fields.OrderBy,

				FilterIncludeNulls: tt.fields.FilterIncludeNulls,

				Filter: tt.fields.Filter,

				Expand: tt.fields.Expand,

				CRUDable:    tt.fields.CRUDable,
				Permissions: tt.fields.Permissions,
			}
			got, _, _, err := lt.ReadAll(s, tt.args.a, tt.args.search, tt.args.page, 50)
			if (err != nil) != tt.wantErr {
				t.Errorf("Test %s, Ticket.ReadAll() error = %v, wantErr %v", tt.name, err, tt.wantErr)
				return
			}
			if gotTickets, is := got.([]*Ticket); is {
				for _, ticket := range gotTickets {
					assert.NotEqual(t, int64(51), ticket.ID, "the soft-deleted ticket 51 must never appear in any result")
				}
			}
			if diff, equal := messagediff.PrettyDiff(tt.want, got); !equal {
				var is bool
				var gotTickets []*Ticket
				gotTickets, is = got.([]*Ticket)
				if !is {
					gotTickets = []*Ticket{}
				}
				if len(gotTickets) == 0 && len(tt.want) == 0 {
					return
				}

				gotIDs := []int64{}
				for _, t := range got.([]*Ticket) {
					gotIDs = append(gotIDs, t.ID)
				}

				wantIDs := []int64{}
				for _, t := range tt.want {
					wantIDs = append(wantIDs, t.ID)
				}
				sort.Slice(wantIDs, func(i, j int) bool {
					return wantIDs[i] < wantIDs[j]
				})
				sort.Slice(gotIDs, func(i, j int) bool {
					return gotIDs[i] < gotIDs[j]
				})

				diffIDs, _ := messagediff.PrettyDiff(wantIDs, gotIDs)

				t.Errorf("Test %s, Ticket.ReadAll() = %v, \nwant %v, \ndiff: %v \n\n diffIDs: %v", tt.name, got, tt.want, diff, diffIDs)
			}
		})
	}
}

func TestTicketCollection_SubticketRemainsAfterMove(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	s := db.NewSession()
	defer s.Close()

	u := &user.User{ID: 1}

	c := &TicketCollection{
		ProjectID: 1,
		Expand:    []TicketCollectionExpandable{TicketCollectionExpandSubtickets},
	}

	res, _, _, err := c.ReadAll(s, u, "", 0, 50)
	require.NoError(t, err)
	tickets, ok := res.([]*Ticket)
	require.True(t, ok)

	found := false
	for _, tsk := range tickets {
		if tsk.ID == 29 {
			found = true
			break
		}
	}
	assert.True(t, found, "subticket should be returned before moving")

	subticket := &Ticket{ID: 29, ProjectID: 7}
	err = subticket.Update(s, u)
	require.NoError(t, err)
	require.NoError(t, s.Commit())

	s2 := db.NewSession()
	defer s2.Close()
	c = &TicketCollection{
		ProjectID: 7,
		Expand:    []TicketCollectionExpandable{TicketCollectionExpandSubtickets},
	}

	res, _, _, err = c.ReadAll(s2, u, "", 0, 50)
	require.NoError(t, err)
	tickets, ok = res.([]*Ticket)
	require.True(t, ok)

	found = false
	for _, tsk := range tickets {
		if tsk.ID == 29 {
			found = true
			break
		}
	}
	assert.True(t, found, "subticket should be returned after moving to another project")
}

func TestTicketSearchWithExpandSubtickets(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	s := db.NewSession()
	defer s.Close()

	project, err := GetProjectSimpleByID(s, 36)
	require.NoError(t, err)

	opts := &ticketSearchOptions{
		search: "Caldav",
		expand: []TicketCollectionExpandable{TicketCollectionExpandSubtickets},
	}

	tickets, _, _, err := getRawTicketsForProjects(s, []*Project{project}, &user.User{ID: 15}, opts)
	require.NoError(t, err)
	require.NotEmpty(t, tickets)
}

func TestTicketCollection_SubticketWithMultipleParentsNoDuplicates(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	s := db.NewSession()
	defer s.Close()

	u := &user.User{ID: 15}

	// Use existing tickets from fixtures:
	// - Ticket 41: Parent ticket in project 36 (already exists)
	// - Ticket 42: Another parent ticket in project 36 (already exists)
	// - Ticket 43: Subticket in project 36 (already a subticket of ticket 41)

	// Add a second parent relationship: ticket 43 -> ticket 42
	// This will make ticket 43 have multiple parents (ticket 41 and ticket 42)
	relation := &TicketRelation{
		TicketID:      43, // subticket
		OtherTicketID: 42, // second parent
		RelationKind:  RelationKindParentticket,
		CreatedByID:   15,
	}
	_, err := s.Insert(relation)
	require.NoError(t, err)

	// Create inverse relation: ticket 42 -> ticket 43
	inverseRelation := &TicketRelation{
		TicketID:      42, // second parent
		OtherTicketID: 43, // subticket
		RelationKind:  RelationKindSubticket,
		CreatedByID:   15,
	}
	_, err = s.Insert(inverseRelation)
	require.NoError(t, err)

	// Test Project 36 - should include tickets 41, 42, and 43, but ticket 43 should only appear once
	c := &TicketCollection{
		ProjectID: 36,
		Expand:    []TicketCollectionExpandable{TicketCollectionExpandSubtickets},
	}

	res, _, _, err := c.ReadAll(s, u, "", 0, 50)
	require.NoError(t, err)
	tickets, ok := res.([]*Ticket)
	require.True(t, ok)

	// Count how many times ticket 43 (the subticket) appears
	subticketCount := 0
	for _, ticket := range tickets {
		if ticket.ID == 43 {
			subticketCount++
		}
	}

	// The subticket should appear exactly once (as a subticket, not as a standalone ticket)
	assert.Equal(t, 1, subticketCount, "Subticket should appear exactly once in Project 36")

	// Verify that both parent tickets are present
	foundParent1 := false
	foundParent2 := false
	for _, ticket := range tickets {
		if ticket.ID == 41 {
			foundParent1 = true
		}
		if ticket.ID == 42 {
			foundParent2 = true
		}
	}
	assert.True(t, foundParent1, "Parent ticket 41 should be present")
	assert.True(t, foundParent2, "Parent ticket 42 should be present")
}

// TestTicketCollection_ExpandSubticketsPaginatesRoots verifies the maintainer's exact
// pagination scenario: with expand=subtickets the LIMIT must slice ROOTS (top-level
// tickets), and subtickets ride along beyond the limit without consuming it. totalCount
// equals the number of roots, not the flat ticket count. Guards #2345.
func TestTicketCollection_ExpandSubticketsPaginatesRoots(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	s := db.NewSession()
	defer s.Close()

	u := &user.User{ID: 1}

	project := &Project{Title: "pagination-roots", OwnerID: u.ID}
	insertTestProject(t, s, project)

	// 40 top-level tickets
	topLevel := make([]*Ticket, 0, 40)
	for i := 1; i <= 40; i++ {
		ticket := &Ticket{
			Title:       "root",
			ProjectID:   project.ID,
			CreatedByID: u.ID,
			Index:       int64(i),
		}
		_, err := s.Insert(ticket)
		require.NoError(t, err)
		topLevel = append(topLevel, ticket)
	}

	// 10 subtickets, each scattered as a child of some top-level ticket
	parentIdx := []int{0, 4, 9, 12, 18, 22, 27, 31, 35, 39}
	for i, idx := range parentIdx {
		sub := &Ticket{
			Title:       "sub",
			ProjectID:   project.ID,
			CreatedByID: u.ID,
			Index:       int64(41 + i),
		}
		_, err := s.Insert(sub)
		require.NoError(t, err)

		rel := &TicketRelation{
			TicketID:      topLevel[idx].ID,
			OtherTicketID: sub.ID,
			RelationKind:  RelationKindSubticket,
		}
		require.NoError(t, rel.Create(s, u))
	}
	require.NoError(t, s.Commit())

	s2 := db.NewSession()
	defer s2.Close()

	expand := []TicketCollectionExpandable{TicketCollectionExpandSubtickets}

	// Page 1: 25 roots + their subtickets; totalCount = 40 roots
	page1, _, total1, err := getRawTicketsForProjects(s2, []*Project{project}, u, &ticketSearchOptions{
		expand:  expand,
		page:    1,
		perPage: 25,
	})
	require.NoError(t, err)
	assert.Equal(t, int64(40), total1, "totalCount must count roots only (40), not the flat 50")

	roots1, subs1 := countRootsAndSubs(page1)
	assert.Equal(t, 25, roots1, "page 1 must contain exactly 25 root tickets")
	assert.GreaterOrEqual(t, subs1, 1, "page 1 must also carry the subtickets of its roots")

	// Page 2: 15 roots (26-40) + their subtickets
	page2, _, total2, err := getRawTicketsForProjects(s2, []*Project{project}, u, &ticketSearchOptions{
		expand:  expand,
		page:    2,
		perPage: 25,
	})
	require.NoError(t, err)
	assert.Equal(t, int64(40), total2)

	roots2, _ := countRootsAndSubs(page2)
	assert.Equal(t, 15, roots2, "page 2 must contain the remaining 15 root tickets")
}

// countRootsAndSubs splits the pagination result set into top-level tickets and
// subtickets using the titles assigned by the test ("root" vs "sub").
func countRootsAndSubs(tickets []*Ticket) (roots, subs int) {
	for _, tsk := range tickets {
		if tsk.Title == "sub" {
			subs++
		} else {
			roots++
		}
	}
	return roots, subs
}

// TestTicketCollection_ExpandSubticketsFilterMatchesSubticketOnly covers #2646 case A:
// a filter that matches only a subticket (whose same-project parent is filtered out)
// must return that subticket as a root. The old same-project proxy returned [].
func TestTicketCollection_ExpandSubticketsFilterMatchesSubticketOnly(t *testing.T) {
	u := &user.User{ID: 1}

	project, _, sub := setupSubticketExpansionFixture(t, u, "filter-matches-subticket", func(parent, sub *Ticket) {
		parent.Priority = 1
		sub.Title = "matching subticket"
		sub.Priority = 5
	})

	s2 := db.NewSession()
	defer s2.Close()

	filters, err := getTicketFiltersFromFilterString("priority = 5", "")
	require.NoError(t, err)

	tickets, _, _, err := getRawTicketsForProjects(s2, []*Project{project}, u, &ticketSearchOptions{
		expand:        []TicketCollectionExpandable{TicketCollectionExpandSubtickets},
		parsedFilters: filters,
	})
	require.NoError(t, err)

	require.Len(t, tickets, 1, "the matching subticket must be returned even though its parent is filtered out")
	assert.Equal(t, sub.ID, tickets[0].ID)
}

// TestTicketCollection_ExpandSubticketsFilterMatchesParentOnly covers #2646 case B:
// a filter matching only the parent returns the parent plus its (non-matching)
// subticket, nested, with no duplication.
func TestTicketCollection_ExpandSubticketsFilterMatchesParentOnly(t *testing.T) {
	u := &user.User{ID: 1}

	project, parent, sub := setupSubticketExpansionFixture(t, u, "filter-matches-parent", func(parent, sub *Ticket) {
		parent.Title = "matching parent"
		parent.Priority = 5
		sub.Title = "subticket"
		sub.Priority = 1
	})

	s2 := db.NewSession()
	defer s2.Close()

	filters, err := getTicketFiltersFromFilterString("priority = 5", "")
	require.NoError(t, err)

	tickets, _, total, err := getRawTicketsForProjects(s2, []*Project{project}, u, &ticketSearchOptions{
		expand:        []TicketCollectionExpandable{TicketCollectionExpandSubtickets},
		parsedFilters: filters,
	})
	require.NoError(t, err)

	assert.Equal(t, int64(1), total, "only the parent is a root, so the count is 1")

	ids := map[int64]int{}
	for _, tsk := range tickets {
		ids[tsk.ID]++
	}
	assert.Equal(t, 1, ids[parent.ID], "parent present exactly once")
	assert.Equal(t, 1, ids[sub.ID], "subticket rides along exactly once, no duplication")
	assert.Len(t, tickets, 2)
}

// setupSubticketExpansionFixture creates a project with a parent ticket, a subticket and
// the relation linking them, for tests of the subticket-expansion root condition.
// apply, if non-nil, mutates parent and sub before they're inserted.
func setupSubticketExpansionFixture(t *testing.T, u *user.User, title string, apply func(parent, sub *Ticket)) (project *Project, parent, sub *Ticket) {
	t.Helper()
	db.LoadAndAssertFixtures(t)
	s := db.NewSession()
	defer s.Close()

	project = &Project{Title: title, OwnerID: u.ID}
	insertTestProject(t, s, project)

	parent = &Ticket{Title: "parent", ProjectID: project.ID, CreatedByID: u.ID, Index: 1}
	sub = &Ticket{Title: "sub", ProjectID: project.ID, CreatedByID: u.ID, Index: 2}
	if apply != nil {
		apply(parent, sub)
	}

	_, err := s.Insert(parent)
	require.NoError(t, err)
	_, err = s.Insert(sub)
	require.NoError(t, err)

	rel := &TicketRelation{TicketID: parent.ID, OtherTicketID: sub.ID, RelationKind: RelationKindSubticket}
	require.NoError(t, rel.Create(s, u))
	require.NoError(t, s.Commit())
	return
}

// TestTicketCollection_ExpandSubticketsSoftDeleted covers the two soft-delete gaps
// the xorm deleted tag can't reach in the subticket expansion: the raw recursive
// CTE fetching subtickets, and the "tickets parent_tickets" self-join alias in the
// root condition.
func TestTicketCollection_ExpandSubticketsSoftDeleted(t *testing.T) {
	u := &user.User{ID: 1}

	expand := []TicketCollectionExpandable{TicketCollectionExpandSubtickets}

	t.Run("soft-deleted subticket is omitted", func(t *testing.T) {
		project, parent, sub := setupSubticketExpansionFixture(t, u, "deleted-subticket", nil)

		s := db.NewSession()
		defer s.Close()

		// Soft delete the subticket; its relation rows are kept, so only the
		// deleted_at filter in the CTE keeps it out of the expansion
		_, err := s.ID(sub.ID).Delete(&Ticket{})
		require.NoError(t, err)
		require.NoError(t, s.Commit())

		s2 := db.NewSession()
		defer s2.Close()

		tickets, _, _, err := getRawTicketsForProjects(s2, []*Project{project}, u, &ticketSearchOptions{expand: expand})
		require.NoError(t, err)

		require.Len(t, tickets, 1, "the soft-deleted subticket must not ride along")
		assert.Equal(t, parent.ID, tickets[0].ID)
	})

	t.Run("children of a soft-deleted parent become roots", func(t *testing.T) {
		project, parent, sub := setupSubticketExpansionFixture(t, u, "deleted-parent", nil)

		s := db.NewSession()
		defer s.Close()

		_, err := s.ID(parent.ID).Delete(&Ticket{})
		require.NoError(t, err)
		require.NoError(t, s.Commit())

		s2 := db.NewSession()
		defer s2.Close()

		tickets, _, total, err := getRawTicketsForProjects(s2, []*Project{project}, u, &ticketSearchOptions{expand: expand})
		require.NoError(t, err)

		assert.Equal(t, int64(1), total, "the orphaned subticket is the only root")
		require.Len(t, tickets, 1)
		assert.Equal(t, sub.ID, tickets[0].ID)
	})
}

// TestTicketCollection_ExpandSubticketsNullableFilterParent guards #3163: a filter on a
// nullable column must not drop a matching child just because its parent's value is
// NULL. The old NOT-over-LEFT-JOIN condition let the NULL predicate make NOT(...)
// evaluate to NULL, silently excluding the child from the WHERE.
func TestTicketCollection_ExpandSubticketsNullableFilterParent(t *testing.T) {
	u := &user.User{ID: 1}

	expand := []TicketCollectionExpandable{TicketCollectionExpandSubtickets}

	t.Run("due_date <= filter, parent has NULL due_date", func(t *testing.T) {
		project, _, sub := setupSubticketExpansionFixture(t, u, "null-due-parent", func(parent, sub *Ticket) {
			parent.Title = "dateless parent"
			sub.Title = "dated child"
			sub.DueDate = time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
		})

		s2 := db.NewSession()
		defer s2.Close()

		filters, err := getTicketFiltersFromFilterString("due_date <= '2021-01-01T00:00:00'", "UTC")
		require.NoError(t, err)

		tickets, _, total, err := getRawTicketsForProjects(s2, []*Project{project}, u, &ticketSearchOptions{
			expand:             expand,
			parsedFilters:      filters,
			filterIncludeNulls: false,
		})
		require.NoError(t, err)

		assert.Equal(t, int64(1), total, "the child with a matching due date is the only root")
		require.Len(t, tickets, 1, "the child must not be dropped by the parent's NULL due_date")
		assert.Equal(t, sub.ID, tickets[0].ID)
	})

	t.Run("gantt-shaped OR date window, dateless parent", func(t *testing.T) {
		project, _, sub := setupSubticketExpansionFixture(t, u, "null-dates-parent", func(parent, sub *Ticket) {
			parent.Title = "dateless parent"
			sub.Title = "dated child"
			sub.StartDate = time.Date(2020, 6, 1, 0, 0, 0, 0, time.UTC)
			sub.EndDate = time.Date(2020, 6, 10, 0, 0, 0, 0, time.UTC)
			sub.DueDate = time.Date(2020, 6, 5, 0, 0, 0, 0, time.UTC)
		})

		s2 := db.NewSession()
		defer s2.Close()

		filter := "(start_date >= '2020-01-01T00:00:00' && start_date <= '2020-12-31T00:00:00') || " +
			"(end_date >= '2020-01-01T00:00:00' && end_date <= '2020-12-31T00:00:00') || " +
			"(due_date >= '2020-01-01T00:00:00' && due_date <= '2020-12-31T00:00:00')"
		filters, err := getTicketFiltersFromFilterString(filter, "UTC")
		require.NoError(t, err)

		tickets, _, total, err := getRawTicketsForProjects(s2, []*Project{project}, u, &ticketSearchOptions{
			expand:             expand,
			parsedFilters:      filters,
			filterIncludeNulls: false,
		})
		require.NoError(t, err)

		assert.Equal(t, int64(1), total, "the child inside the date window is the only root")
		require.Len(t, tickets, 1, "the child must not be dropped by the parent's NULL dates")
		assert.Equal(t, sub.ID, tickets[0].ID)
	})
}

// TestTicketCollection_ExpandSubticketsSearchMirror guards the second #3163 bug: the
// search was never mirrored into the parent root predicate. A search matching only
// the child must still return the child as a root; a search matching only the
// parent keeps the parent as the sole root with the child nested below it.
func TestTicketCollection_ExpandSubticketsSearchMirror(t *testing.T) {
	u := &user.User{ID: 1}

	titles := func(parent, sub *Ticket) {
		parent.Title = "alphaparent"
		sub.Title = "betachild"
	}

	expand := []TicketCollectionExpandable{TicketCollectionExpandSubtickets}

	t.Run("search matches child only", func(t *testing.T) {
		project, _, sub := setupSubticketExpansionFixture(t, u, "search-child", titles)

		s2 := db.NewSession()
		defer s2.Close()

		tickets, _, total, err := getRawTicketsForProjects(s2, []*Project{project}, u, &ticketSearchOptions{
			expand: expand,
			search: "betachild",
		})
		require.NoError(t, err)

		assert.Equal(t, int64(1), total, "the child matching the search is the only root")
		require.Len(t, tickets, 1, "the child must not be dropped because the parent misses the search")
		assert.Equal(t, sub.ID, tickets[0].ID)
	})

	t.Run("search matches parent only keeps child nested", func(t *testing.T) {
		project, parent, sub := setupSubticketExpansionFixture(t, u, "search-parent", titles)

		s2 := db.NewSession()
		defer s2.Close()

		tickets, _, total, err := getRawTicketsForProjects(s2, []*Project{project}, u, &ticketSearchOptions{
			expand: expand,
			search: "alphaparent",
		})
		require.NoError(t, err)

		assert.Equal(t, int64(1), total, "only the parent is a root")
		ids := map[int64]int{}
		for _, tsk := range tickets {
			ids[tsk.ID]++
		}
		assert.Equal(t, 1, ids[parent.ID], "parent present exactly once as the root")
		assert.Equal(t, 1, ids[sub.ID], "child rides along nested, not as a second root")
		assert.Len(t, tickets, 2)
	})
}

// TestTicketCollection_ExpandSubticketsSearchMirrorFuzzy guards #2954: on ParadeDB the
// parent search mirror must use the same BM25 matching as the result set. A parent
// matching the search only via fuzzy matching (no substring match) must still demote
// its child from the roots; the old ILIKE mirror missed it and returned the child as
// a duplicate root.
func TestTicketCollection_ExpandSubticketsSearchMirrorFuzzy(t *testing.T) {
	if !db.ParadeDBAvailable() {
		t.Skip("requires ParadeDB")
	}

	u := &user.User{ID: 1}

	project, parent, sub := setupSubticketExpansionFixture(t, u, "search-fuzzy-parent", func(parent, sub *Ticket) {
		parent.Title = "wombatize errands"
		sub.Title = "wombatise subticket"
	})

	s2 := db.NewSession()
	defer s2.Close()

	tickets, _, total, err := getRawTicketsForProjects(s2, []*Project{project}, u, &ticketSearchOptions{
		expand: []TicketCollectionExpandable{TicketCollectionExpandSubtickets},
		search: "wombatise",
	})
	require.NoError(t, err)

	assert.Equal(t, int64(1), total, "the fuzzy-matched parent is the only root")
	ids := map[int64]int{}
	for _, tsk := range tickets {
		ids[tsk.ID]++
	}
	assert.Equal(t, 1, ids[parent.ID], "parent present exactly once as the root")
	assert.Equal(t, 1, ids[sub.ID], "child nests under the fuzzy-matched parent, not as a second root")
	assert.Len(t, tickets, 2)
}

// TestTicketCollection_ExpandSubticketsMultiParentCrossScope guards the multi-parent case
// from #2954: a ticket with one parent inside the queried scope and another parent
// outside it must nest under the in-scope parent. The old per-row LEFT JOIN root check
// let the out-of-scope parent's row promote the child to a root.
func TestTicketCollection_ExpandSubticketsMultiParentCrossScope(t *testing.T) {
	u := &user.User{ID: 1}

	project, parent, sub := setupSubticketExpansionFixture(t, u, "multi-parent-in-scope", nil)

	s := db.NewSession()
	defer s.Close()

	otherProject := &Project{Title: "multi-parent-out-of-scope", OwnerID: u.ID}
	insertTestProject(t, s, otherProject)

	otherParent := &Ticket{Title: "out of scope parent", ProjectID: otherProject.ID, CreatedByID: u.ID, Index: 1}
	_, err := s.Insert(otherParent)
	require.NoError(t, err)

	rel := &TicketRelation{TicketID: otherParent.ID, OtherTicketID: sub.ID, RelationKind: RelationKindSubticket}
	require.NoError(t, rel.Create(s, u))
	require.NoError(t, s.Commit())

	s2 := db.NewSession()
	defer s2.Close()

	tickets, _, total, err := getRawTicketsForProjects(s2, []*Project{project}, u, &ticketSearchOptions{
		expand: []TicketCollectionExpandable{TicketCollectionExpandSubtickets},
	})
	require.NoError(t, err)

	assert.Equal(t, int64(1), total, "the in-scope parent is the only root")
	ids := map[int64]int{}
	for _, tsk := range tickets {
		ids[tsk.ID]++
	}
	assert.Equal(t, 1, ids[parent.ID], "in-scope parent present exactly once as the root")
	assert.Equal(t, 1, ids[sub.ID], "child nests under the in-scope parent despite the out-of-scope one")
	assert.Len(t, tickets, 2)
}

// Reproduces https://github.com/go-vikunja/vikunja/issues/3181: with a non-UTC
// service timezone, a ticket due in the last hours of the local day must still
// match "due_date < now/d+1d" when filter_timezone matches that timezone.
func TestTicketCollection_DateFilterTimezoneBoundary(t *testing.T) {
	la, err := time.LoadLocation("America/Los_Angeles")
	require.NoError(t, err)

	orig := config.ServiceTimeZone.GetString()
	config.ServiceTimeZone.Set("America/Los_Angeles")
	defer config.ServiceTimeZone.Set(orig)

	db.LoadAndAssertFixtures(t)
	s := db.NewSession()
	defer s.Close()

	u := &user.User{ID: 1}

	// One hour before the next local midnight — inside the window the boundary
	// shift dropped (up to the UTC offset, 7h/8h for America/Los_Angeles).
	now := time.Now().In(la)
	nextLocalMidnight := time.Date(now.Year(), now.Month(), now.Day()+1, 0, 0, 0, 0, la)
	ticket := &Ticket{
		Title:     "due late in the local day",
		ProjectID: 1,
		DueDate:   nextLocalMidnight.Add(-time.Hour).UTC(),
	}
	require.NoError(t, ticket.Create(s, u))
	require.NoError(t, s.Commit())

	s2 := db.NewSession()
	defer s2.Close()

	c := &TicketCollection{
		Filter:         "done = false && due_date < now/d+1d",
		FilterTimezone: "America/Los_Angeles",
	}
	res, _, _, err := c.ReadAll(s2, u, "", 0, 250)
	require.NoError(t, err)
	tickets, ok := res.([]*Ticket)
	require.True(t, ok)

	found := false
	for _, tsk := range tickets {
		if tsk.ID == ticket.ID {
			found = true
			break
		}
	}
	assert.Truef(t, found, "ticket due %s (one hour before local midnight) should match", ticket.DueDate)
}

// TestTicketCollection_SavedFilterIncludeNulls guards #4009: the gantt view of a saved
// filter sends filter_include_nulls to show dateless tickets. It must apply to the gantt's
// date filter, but not leak into the saved filter's own conditions.
func TestTicketCollection_SavedFilterIncludeNulls(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	u := &user.User{ID: 1}

	s := db.NewSession()
	defer s.Close()

	project := &Project{Title: "gantt saved filter", OwnerID: u.ID}
	insertTestProject(t, s, project)

	dated := &Ticket{Title: "dated", ProjectID: project.ID, CreatedByID: u.ID, Index: 1,
		StartDate: time.Date(2020, 6, 1, 0, 0, 0, 0, time.UTC),
		EndDate:   time.Date(2020, 6, 10, 0, 0, 0, 0, time.UTC)}
	dateless := &Ticket{Title: "dateless", ProjectID: project.ID, CreatedByID: u.ID, Index: 2}
	unassigned := &Ticket{Title: "dateless unassigned", ProjectID: project.ID, CreatedByID: u.ID, Index: 3}
	for _, ticket := range []*Ticket{dated, dateless, unassigned} {
		_, err := s.Insert(ticket)
		require.NoError(t, err)
	}
	for _, ticket := range []*Ticket{dated, dateless} {
		_, err := s.Insert(&TicketAssginee{TicketID: ticket.ID, UserID: u.ID})
		require.NoError(t, err)
	}

	sf := &SavedFilter{
		Title: "assigned to me",
		Filters: &TicketCollection{
			Filter: "done = false && project = " + strconv.FormatInt(project.ID, 10) + " && assignees in user1",
		},
	}
	require.NoError(t, sf.Create(s, u))
	require.NoError(t, s.Commit())

	s2 := db.NewSession()
	defer s2.Close()

	tc := &TicketCollection{
		ProjectID:          getProjectIDFromSavedFilterID(sf.ID),
		Filter:             "(start_date >= '2020-01-01T00:00:00' && start_date <= '2020-12-31T00:00:00') || (end_date >= '2020-01-01T00:00:00' && end_date <= '2020-12-31T00:00:00')",
		FilterIncludeNulls: true,
	}
	result, _, _, err := tc.ReadAll(s2, u, "", 1, 50)
	require.NoError(t, err)

	ids := []int64{}
	for _, ticket := range result.([]*Ticket) {
		ids = append(ids, ticket.ID)
	}
	assert.ElementsMatch(t, []int64{dated.ID, dateless.ID}, ids)
}

func TestTicketCollection_SavedFilterSearch(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	u := &user.User{ID: 1}

	s := db.NewSession()
	defer s.Close()

	sf := &SavedFilter{
		Title: "prio tickets",
		Filters: &TicketCollection{
			Filter: "project = 1",
			Search: "prio",
		},
	}
	require.NoError(t, sf.Create(s, u))
	require.NoError(t, s.Commit())

	readIDs := func(search string) []int64 {
		s := db.NewSession()
		defer s.Close()

		tc := &TicketCollection{ProjectID: getProjectIDFromSavedFilterID(sf.ID)}
		result, _, _, err := tc.ReadAll(s, u, search, 1, 50)
		require.NoError(t, err)

		ids := []int64{}
		for _, ticket := range result.([]*Ticket) {
			ids = append(ids, ticket.ID)
		}
		return ids
	}

	assert.ElementsMatch(t, []int64{3, 4}, readIDs(""))
	// Stored search wins over the request, like a view filter's search.
	assert.ElementsMatch(t, []int64{3, 4}, readIDs("basic"))
}

// Read permissions are inherited downwards, so only an archived descendant drops out.
func TestTicketCollection_ReadAll_IncludeSubprojectsPartialAccess(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	s := db.NewSession()
	defer s.Close()

	// Project 22 is archived and owned by user 1, project 21 is its archived child.
	u := &user.User{ID: 1}
	c := &TicketCollection{
		ProjectID:          22,
		IncludeSubprojects: true,
	}

	res, _, _, err := c.ReadAll(s, u, "", 0, 50)
	require.NoError(t, err, "an unreachable subproject must not fail the whole request")

	tickets, ok := res.([]*Ticket)
	require.True(t, ok)

	returnedIDs := make([]int64, 0, len(tickets))
	for _, ticket := range tickets {
		returnedIDs = append(returnedIDs, ticket.ID)
	}

	assert.Contains(t, returnedIDs, int64(36), "tickets of the requested project are returned")
	assert.NotContains(t, returnedIDs, int64(35), "tickets of the archived subproject 21 are skipped")
}

// A subproject's ticket has no bucket in this view, so the flag is dropped for kanban.
func TestTicketCollection_ReadAll_IncludeSubprojectsIgnoredInKanban(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	s := db.NewSession()
	defer s.Close()

	u := &user.User{ID: 1}
	c := &TicketCollection{
		ProjectID:          32,
		ProjectViewID:      128, // kanban view of project 32
		IncludeSubprojects: true,
	}

	_, _, _, err := c.ReadAll(s, u, "", 0, 50)
	require.NoError(t, err)

	assert.False(t, c.IncludeSubprojects, "the flag must be cleared for a kanban view")
}

func TestTicketCollection_ReadAll_IncludeSubprojectsPositions(t *testing.T) {
	readIDs := func(t *testing.T, s *xorm.Session, c *TicketCollection) []int64 {
		res, _, _, err := c.ReadAll(s, &user.User{ID: 6}, "", 0, 50)
		require.NoError(t, err)
		tickets, ok := res.([]*Ticket)
		require.True(t, ok)
		ids := make([]int64, 0, len(tickets))
		for _, ticket := range tickets {
			ids = append(ids, ticket.ID)
		}
		return ids
	}

	t.Run("heals a row in the parent's view only", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		_, err := s.Insert(&TicketPosition{TicketID: 24, ProjectViewID: 57, Position: 777})
		require.NoError(t, err)

		readIDs(t, s, &TicketCollection{ProjectID: 32, ProjectViewID: 125, IncludeSubprojects: true})
		require.NoError(t, s.Commit())

		db.AssertCount(t, "ticket_positions", builder.Eq{"ticket_id": 24, "project_view_id": 125}, 1)
		db.AssertExists(t, "ticket_positions", map[string]interface{}{"ticket_id": 24, "project_view_id": 57, "position": 777}, false)
		db.AssertCount(t, "ticket_positions", builder.Eq{"ticket_id": 24, "project_view_id": 58}, 0)
	})

	t.Run("sorts by the parent view's positions", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		_, err := s.Insert([]*TicketPosition{
			{TicketID: 21, ProjectViewID: 125, Position: 300},
			{TicketID: 24, ProjectViewID: 125, Position: 100},
		})
		require.NoError(t, err)

		assert.Equal(t, []int64{24, 21}, readIDs(t, s, &TicketCollection{
			ProjectID:          32,
			ProjectViewID:      125,
			IncludeSubprojects: true,
			SortBy:             []string{"position"},
		}), "explicit position sort")
		assert.Equal(t, []int64{24, 21}, readIDs(t, s, &TicketCollection{
			ProjectID:          32,
			ProjectViewID:      125,
			IncludeSubprojects: true,
		}), "default position sort")
	})
}
