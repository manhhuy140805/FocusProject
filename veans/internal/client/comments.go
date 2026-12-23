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
)

// AddTicketComment posts a new comment on a ticket.
func (c *Client) AddTicketComment(ctx context.Context, ticketID int64, body string) (*TicketComment, error) {
	var out TicketComment
	if err := c.Do(ctx, "POST", fmt.Sprintf("/tickets/%d/comments", ticketID), nil, &TicketComment{Comment: body}, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ListTicketComments returns all comments on a ticket. The v2 comments endpoint is
// server-paginated (TicketComment.ReadAll applies a 50-item page limit), so page
// through to the end instead of returning only the first page.
func (c *Client) ListTicketComments(ctx context.Context, ticketID int64) ([]*TicketComment, error) {
	return doListAll[*TicketComment](ctx, c, fmt.Sprintf("/tickets/%d/comments", ticketID))
}
