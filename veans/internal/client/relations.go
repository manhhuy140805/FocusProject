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

// CreateRelation links two tickets. relationKind is "subticket", "parentticket",
// "blocking", "blocked", "related", etc.
func (c *Client) CreateRelation(ctx context.Context, ticketID int64, otherTicketID int64, relationKind string) (*TicketRelation, error) {
	var out TicketRelation
	body := &TicketRelation{OtherTicketID: otherTicketID, RelationKind: relationKind}
	if err := c.Do(ctx, "POST", fmt.Sprintf("/tickets/%d/relations", ticketID), nil, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DeleteRelation removes the relationKind link from ticketID to otherTicketID.
func (c *Client) DeleteRelation(ctx context.Context, ticketID int64, otherTicketID int64, relationKind string) error {
	return c.Do(ctx, "DELETE", fmt.Sprintf("/tickets/%d/relations/%s/%d", ticketID, relationKind, otherTicketID), nil, nil, nil)
}
