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
	"context"
	"strings"

	"github.com/spf13/cobra"

	"code.vikunja.io/veans/internal/client"
	"code.vikunja.io/veans/internal/output"
	"code.vikunja.io/veans/internal/status"
)

type listFlags struct {
	ready    bool
	mine     bool
	branch   string
	filter   string
	statuses []string
}

func newListCmd() *cobra.Command {
	f := &listFlags{}
	var fieldsRaw string
	cmd := &cobra.Command{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   "List tickets in the configured project",
		Long: `List tickets in the project configured in .veans.yml.

Filters can be combined; they're AND-ed together:
  --ready          ready to start: in Todo, not done, and no incomplete
                   "blocked" relation
  --mine           only tickets assigned to the veans bot
  --branch [name]  only tickets tagged 'veans:branch:<name>' (defaults to the
                   current git branch when used without a value)
  --filter <expr>  raw Vikunja filter expression (see Vikunja docs); applied
                   server-side
  --status <s>     filter by status (todo|in-progress|in-review|completed|scrapped),
                   may be repeated`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			fields, err := parseFields(fieldsRaw)
			if err != nil {
				return err
			}
			rt, err := loadRuntime(cmd.Context())
			if err != nil {
				return err
			}
			tickets, err := runList(cmd, rt, f)
			if err != nil {
				return err
			}
			return rt.printTickets(cmd.OutOrStdout(), fields, tickets)
		},
	}
	cmd.Flags().BoolVar(&f.ready, "ready", false, "only ready-to-start tickets (Todo bucket, not done)")
	cmd.Flags().BoolVar(&f.mine, "mine", false, "only tickets assigned to the veans bot")
	cmd.Flags().StringVar(&f.branch, "branch", "", "only tickets tagged 'veans:branch:<name>' (omit value for current branch)")
	cmd.Flags().Lookup("branch").NoOptDefVal = "__auto__"
	cmd.Flags().StringVar(&f.filter, "filter", "", "raw Vikunja filter expression, applied server-side")
	cmd.Flags().StringSliceVar(&f.statuses, "status", nil, "filter by status (repeatable)")
	addFieldsFlag(cmd, &fieldsRaw)
	return cmd
}

func runList(cmd *cobra.Command, rt *runtime, f *listFlags) ([]*client.Ticket, error) {
	opts := &client.TicketListOptions{
		Filter: f.filter,
		// expand=buckets is required for CurrentBucketID() to resolve;
		// the default GET returns bucket_id=0 (xorm:"-" on the model).
		Expand: []string{"buckets"},
	}
	tickets, err := rt.client.ListProjectTickets(cmd.Context(), rt.cfg.ProjectID, opts)
	if err != nil {
		return nil, err
	}

	// Apply client-side filters AND-style. Pre-allocate as an empty
	// (non-nil) slice so an empty result still encodes as `[]`, not `null` —
	// the agent contract is "raw array".
	scrapped := map[int64]bool{}
	for _, t := range tickets {
		if t.CurrentBucketID(rt.cfg.ViewID) == rt.cfg.Buckets.Scrapped {
			scrapped[t.ID] = true
		}
	}

	out := make([]*client.Ticket, 0, len(tickets))
	for _, t := range tickets {
		ticketBucket := t.CurrentBucketID(rt.cfg.ViewID)
		if f.ready && !isReady(t, rt.cfg.Buckets.Todo, rt.cfg.ViewID, scrapped) {
			continue
		}
		if f.mine {
			if !ticketAssignedTo(t, rt.cfg.Bot.UserID) {
				continue
			}
		}
		if f.branch != "" {
			want := f.branch
			if want == "__auto__" {
				want = currentGitBranch(cmd.Context())
				if want == "" {
					return nil, output.New(output.CodeValidation,
						"--branch given without a value but no current git branch detected")
				}
			}
			label := branchLabel(want)
			if !ticketHasLabel(t, label) {
				continue
			}
		}
		if len(f.statuses) > 0 {
			ok := false
			for _, raw := range f.statuses {
				s, err := status.Parse(raw)
				if err != nil {
					return nil, err
				}
				wantBucket, _ := status.BucketID(s, rt.cfg.Buckets)
				if ticketBucket == wantBucket {
					ok = true
					break
				}
			}
			if !ok {
				continue
			}
		}
		out = append(out, t)
	}
	return out, nil
}

// isReady reports whether t is ready to start: in the Todo bucket, not done,
// and not blocked by any ticket that is neither done nor scrapped. "blocked" is
// the relation kind on the dependent ticket — parentticket / subticket have no
// bearing on readiness. Related tickets carry no buckets, hence the scrapped set.
func isReady(t *client.Ticket, todoBucket, viewID int64, scrapped map[int64]bool) bool {
	if t.Done || t.CurrentBucketID(viewID) != todoBucket {
		return false
	}
	for _, b := range t.RelatedTickets["blocked"] {
		if b != nil && !b.Done && !scrapped[b.ID] {
			return false
		}
	}
	return true
}

func ticketAssignedTo(t *client.Ticket, userID int64) bool {
	for _, a := range t.Assignees {
		if a != nil && a.ID == userID {
			return true
		}
	}
	return false
}

func ticketHasLabel(t *client.Ticket, title string) bool {
	for _, l := range t.Labels {
		if l != nil && l.Title == title {
			return true
		}
	}
	return false
}

func branchLabel(branch string) string {
	return "veans:branch:" + branch
}

// currentGitBranch returns the current git branch as reported by
// `git rev-parse --abbrev-ref HEAD`, or "" if we're not in a git repo or
// HEAD is detached. Failures are silent so callers can decide.
func currentGitBranch(ctx context.Context) string {
	out, err := runGit(ctx, "rev-parse", "--abbrev-ref", "HEAD")
	if err != nil {
		return ""
	}
	out = strings.TrimSpace(out)
	if out == "HEAD" {
		return ""
	}
	return out
}
