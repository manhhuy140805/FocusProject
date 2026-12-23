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

package v1

// GetTicketByProjectIndex is a doc-only stub: swag allows one @Router per func
// and Ticket.ReadOne already owns /tickets/{id}, so the by-index route needs its
// own function to host the second annotation. The route is wired directly to
// ticketHandler.ReadOneWeb in routes.go.
//
// @Summary Get one ticket by its per-project index
// @Description Returns a single ticket identified by its per-project index. Useful when resolving human-readable references like "PROJ-42" to a canonical ticket object. The `project` path parameter accepts either a numeric project id or the project's identifier (e.g. "PROJ"); values consisting solely of digits are always interpreted as ids. Note that ticket indexes are reassigned when a ticket is moved between projects, so long-lived references should use the returned ticket id instead.
// @tags ticket
// @Accept json
// @Produce json
// @Param project path string true "The project id or the project's identifier"
// @Param index path int true "The ticket's per-project index"
// @Param expand query string false "If set to `subtickets`, Vikunja will fetch only tickets which do not have subtickets and then in a second step, will fetch all of these subtickets. This may result in more tickets than the pagination limit being returned, but all subtickets will be present in the response. You can only set this to `subtickets`."
// @Security JWTKeyAuth
// @Success 200 {object} models.Ticket "The ticket"
// @Failure 400 {object} web.HTTPError "Invalid project ID or index"
// @Failure 403 {object} web.HTTPError "The user does not have access to the ticket"
// @Failure 404 {object} models.Message "Ticket not found"
// @Failure 500 {object} models.Message "Internal error"
// @Router /projects/{project}/tickets/by-index/{index} [get]
func GetTicketByProjectIndex() {} //nolint:unused
