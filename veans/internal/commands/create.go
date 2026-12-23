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
	"code.vikunja.io/veans/internal/status"
)

type createFlags struct {
	description string
	statusName  string
	priority    int64
	labels      []string
	parent      string
	blockedBy   []string
	attach      []string
}

func newCreateCmd() *cobra.Command {
	f := &createFlags{}
	var fieldsRaw string
	cmd := &cobra.Command{
		Use:     "create <title>",
		Aliases: []string{"c"},
		Short:   "Create a new ticket",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			fields, err := parseFields(fieldsRaw)
			if err != nil {
				return err
			}
			rt, err := loadRuntime(cmd.Context())
			if err != nil {
				return err
			}
			ticket, err := runCreate(cmd.Context(), rt, args[0], f)
			if err != nil {
				return err
			}
			return rt.printTicket(cmd.OutOrStdout(), fields, ticket)
		},
	}
	cmd.Flags().StringVarP(&f.description, "description", "d", "", "ticket description (HTML; see `veans prime` for canonical TipTap shapes)")
	cmd.Flags().StringVarP(&f.statusName, "status", "s", "todo", "initial status (defaults to todo)")
	cmd.Flags().Int64Var(&f.priority, "priority", 0, "priority (0=unset, 1=low, 5=DO_NOW)")
	cmd.Flags().StringSliceVar(&f.labels, "label", nil, "labels to attach (repeatable; veans: prefix added if missing)")
	cmd.Flags().StringVar(&f.parent, "parent", "", "parent ticket ID (creates parentticket relation)")
	cmd.Flags().StringSliceVar(&f.blockedBy, "blocked-by", nil, "ticket IDs that block this one (repeatable)")
	addAttachFlag(cmd, &f.attach)
	addFieldsFlag(cmd, &fieldsRaw)
	return cmd
}

func runCreate(ctx context.Context, rt *runtime, title string, f *createFlags) (*client.Ticket, error) {
	st, err := status.Parse(f.statusName)
	if err != nil {
		return nil, err
	}
	bucketID, err := status.BucketID(st, rt.cfg.Buckets)
	if err != nil {
		return nil, err
	}

	// Resolve refs first so a typo fails before anything is created.
	var parentID int64
	if f.parent != "" {
		if parentID, err = rt.resolveTicketID(ctx, f.parent); err != nil {
			return nil, err
		}
	}
	blockerIDs, err := resolveRefs(ctx, rt, f.blockedBy)
	if err != nil {
		return nil, err
	}
	if err := checkAttachPaths(f.attach); err != nil {
		return nil, err
	}

	created, err := rt.client.CreateTicket(ctx, rt.cfg.ProjectID, &client.Ticket{
		Title:       strings.TrimSpace(title),
		Description: f.description,
		Priority:    f.priority,
		ProjectID:   rt.cfg.ProjectID,
		BucketID:    bucketID,
		Done:        st.Done(),
	})
	if err != nil {
		return nil, err
	}

	progress := &steps{ticket: rt.cfg.FormatTicketID(created.Index), completed: []string{"create"}}

	// Recent servers honor bucket_id on create; older ones put the ticket in
	// the default bucket, so move explicitly.
	if st != status.Todo {
		if err := rt.client.MoveTicketToBucket(ctx,
			rt.cfg.ProjectID, rt.cfg.ViewID, bucketID, created.ID); err != nil {
			return nil, progress.fail("set bucket", err)
		}
		progress.done("set bucket")
	}

	for _, raw := range f.labels {
		title := normalizeLabelTitle(raw)
		step := "label " + title
		l, err := getOrCreateLabelByTitle(ctx, rt.client, title)
		if err != nil {
			return nil, progress.fail(step, err)
		}
		if err := rt.client.AddLabelToTicket(ctx, created.ID, l.ID); err != nil {
			return nil, progress.fail(step, err)
		}
		progress.done(step)
	}

	if f.parent != "" {
		step := "parent " + f.parent
		if _, err := rt.client.CreateRelation(ctx, created.ID, parentID, "parentticket"); err != nil {
			return nil, progress.fail(step, err)
		}
		progress.done(step)
	}

	for i, ref := range f.blockedBy {
		step := "blocked-by " + ref
		if _, err := rt.client.CreateRelation(ctx, created.ID, blockerIDs[i], "blocked"); err != nil {
			return nil, progress.fail(step, err)
		}
		progress.done(step)
	}

	if err := attachFiles(ctx, rt, created.ID, f.attach, progress); err != nil {
		return nil, err
	}

	// Re-fetch so the response reflects the labels and any post-create state.
	// The refetch is best-effort: if it fails (token expired mid-operation,
	// transient network blip), we still return the create result so callers
	// see the new ticket ID rather than a confusing error.
	final, err := rt.client.GetTicket(ctx, created.ID)
	if err != nil {
		return created, nil //nolint:nilerr // intentional best-effort refetch
	}
	return final, nil
}
