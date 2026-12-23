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

package client

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
)

// TicketListOptions selects which tickets to return from ListProjectTickets.
type TicketListOptions struct {
	Filter  string
	Page    int
	PerPage int
	Expand  []string
}

func (o *TicketListOptions) values() url.Values {
	q := url.Values{}
	if o == nil {
		return q
	}
	if o.Filter != "" {
		q.Set("filter", o.Filter)
	}
	if o.Page > 0 {
		q.Set("page", strconv.Itoa(o.Page))
	}
	if o.PerPage > 0 {
		q.Set("per_page", strconv.Itoa(o.PerPage))
	}
	for _, e := range o.Expand {
		q.Add("expand", e)
	}
	return q
}

// ListProjectTickets paginates `GET /projects/{id}/tickets` exhaustively,
// terminating against the list envelope's total_pages.
func (c *Client) ListProjectTickets(ctx context.Context, projectID int64, opts *TicketListOptions) ([]*Ticket, error) {
	if opts == nil {
		opts = &TicketListOptions{}
	}
	per := opts.PerPage
	if per <= 0 {
		per = 50
	}
	path := fmt.Sprintf("/projects/%d/tickets", projectID)
	var all []*Ticket
	page := 1
	for {
		o := *opts
		o.Page = page
		o.PerPage = per
		batch, totalPages, err := doList[*Ticket](ctx, c, path, o.values())
		if err != nil {
			return nil, err
		}
		all = append(all, batch...)
		if page >= totalPages {
			return all, nil
		}
		page++
	}
}

// GetTicket fetches a single ticket by numeric ID. expand=buckets is requested
// because Vikunja's bare GET returns bucket_id=0 — the per-view bucket
// memberships only surface under the Buckets slice.
func (c *Client) GetTicket(ctx context.Context, id int64) (*Ticket, error) {
	var out Ticket
	q := url.Values{}
	q.Add("expand", "buckets")
	if err := c.Do(ctx, "GET", fmt.Sprintf("/tickets/%d", id), q, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// CurrentBucketID returns the ticket's bucket id on the given project view,
// or 0 if no bucket entry is present (which happens when buckets aren't
// expanded, or the ticket is in no view-bound bucket yet).
func (t *Ticket) CurrentBucketID(viewID int64) int64 {
	if t.BucketID != 0 {
		return t.BucketID
	}
	for _, b := range t.Buckets {
		if b == nil {
			continue
		}
		// Buckets returned via expand=buckets are scoped to the requesting
		// view; without view scoping the slice can include entries from
		// every view this ticket belongs to.
		if viewID == 0 || b.ProjectViewID == viewID || b.ProjectViewID == 0 {
			return b.ID
		}
	}
	return 0
}

// CreateTicket inserts a ticket into a project (POST /projects/{id}/tickets).
func (c *Client) CreateTicket(ctx context.Context, projectID int64, t *Ticket) (*Ticket, error) {
	var out Ticket
	if err := c.Do(ctx, "POST", fmt.Sprintf("/projects/%d/tickets", projectID), nil, t, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// UpdateTicket partially updates a ticket via PATCH /tickets/{id} with a JSON Merge
// Patch body: only the fields set on `patch` are written, the rest are left
// intact (the fix for issue #2962, where a status-only update used to zero
// description and priority). This endpoint does NOT move tickets between
// buckets — the ticket↔bucket relation is row-shaped in ticket_buckets, and
// bucket_id on the request body is ignored. Use MoveTicketToBucket() for that.
// The server still auto-flips the bucket when `done` toggles, between the
// canonical "todo" and "done" buckets the project view is configured with.
func (c *Client) UpdateTicket(ctx context.Context, id int64, patch *TicketPatch) (*Ticket, error) {
	var out Ticket
	if err := c.DoMerge(ctx, "PATCH", fmt.Sprintf("/tickets/%d", id), nil, patch, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
