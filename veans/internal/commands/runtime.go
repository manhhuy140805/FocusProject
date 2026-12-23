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
	"cmp"
	"context"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"golang.org/x/term"

	"code.vikunja.io/veans/internal/auth"
	"code.vikunja.io/veans/internal/client"
	"code.vikunja.io/veans/internal/config"
	"code.vikunja.io/veans/internal/credentials"
	"code.vikunja.io/veans/internal/output"
	"code.vikunja.io/veans/internal/trust"
)

// runtime bundles the artifacts every non-init command needs: parsed config,
// credential store, and an authed HTTP client. Loaded lazily by loadRuntime
// at command start.
type runtime struct {
	cfg    *config.Config
	store  credentials.Store
	client *client.Client
}

func loadRuntime(ctx context.Context) (*runtime, error) {
	path, err := config.Find("")
	if err != nil {
		if errors.Is(err, config.ErrNotFound) {
			return nil, output.Wrap(output.CodeNotConfigured, err,
				"no .veans.yml found — run `veans init` in your repo first")
		}
		return nil, err
	}
	cfg, err := config.Load(path)
	if err != nil {
		return nil, err
	}
	return newRuntime(ctx, cfg, defaultGate(auth.NewStdPrompter()), credentials.Default())
}

func newRuntime(ctx context.Context, cfg *config.Config, gate *trust.Gate, store credentials.Store) (*runtime, error) {
	// Before store.Get: VEANS_TOKEN matches any server.
	if err := gate.Check(cfg.Server); err != nil {
		return nil, err
	}
	tok, err := store.Get(cfg.Server, cfg.Bot.Username)
	if err != nil {
		return nil, output.Wrap(output.CodeAuth, err,
			"no token for %s on %s — run `veans login` to mint a fresh one",
			cfg.Bot.Username, cfg.Server)
	}
	c := client.New(cfg.Server, tok)
	if cfg.HTTPTimeout > 0 {
		c.HTTPClient.Timeout = cfg.HTTPTimeout
	}
	rt := &runtime{
		cfg:    cfg,
		store:  store,
		client: c,
	}
	if cfg.FrontendURL == "" {
		rt.backfillFrontendURL(ctx)
	}
	return rt, nil
}

// nil without a terminal, so the trust gate fails closed for hooks, agents and CI.
func interactive(p *auth.StdPrompter) trust.Prompter {
	if term.IsTerminal(int(os.Stdin.Fd())) && term.IsTerminal(int(os.Stderr.Fd())) {
		return p
	}
	return nil
}

func defaultGate(p *auth.StdPrompter) *trust.Gate {
	return trust.Default(interactive(p))
}

// backfillFrontendURL migrates configs written before frontend_url existed.
// Best-effort: on failure TicketURL falls back to Server and the next run retries.
func (r *runtime) backfillFrontendURL(ctx context.Context) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	info, err := r.client.Info(ctx)
	if err != nil {
		return
	}
	r.cfg.FrontendURL = cmp.Or(info.FrontendURL, r.cfg.Server)
	_ = r.cfg.Save()
}

// addTicketIDFlag registers --id and returns the Args validator that requires
// exactly one of the positional ref and --id.
func addTicketIDFlag(cmd *cobra.Command, id *int64) cobra.PositionalArgs {
	cmd.Flags().Int64Var(id, "id", 0,
		"numeric ticket id (as in veans api paths and relations) instead of PROJ-NN / #NN / NN")
	return func(cmd *cobra.Command, args []string) error {
		hasID := cmd.Flags().Changed("id")
		switch {
		case hasID && len(args) > 0:
			return output.New(output.CodeValidation, "pass a ticket reference or --id, not both")
		case !hasID && len(args) != 1:
			return output.New(output.CodeValidation, "expected one ticket reference (PROJ-NN, #NN, NN) or --id <ticket id>")
		case hasID && *id <= 0:
			return output.New(output.CodeValidation, "--id must be a positive ticket id")
		}
		return nil
	}
}

// ticketID resolves the command's ticket from its positional ref or --id. A ticket
// from another project is rejected, like a PROJ-NN with the wrong prefix.
func (r *runtime) ticketID(ctx context.Context, args []string, id int64) (int64, error) {
	if len(args) > 0 {
		return r.resolveTicketID(ctx, args[0])
	}
	t, err := r.client.GetTicket(ctx, id)
	if err != nil {
		return 0, err
	}
	if t.ProjectID != r.cfg.ProjectID {
		return 0, output.New(output.CodeValidation,
			"ticket %d belongs to project %d, but this repo's .veans.yml uses project %d",
			id, t.ProjectID, r.cfg.ProjectID)
	}
	return id, nil
}

// resolveTicketID accepts PROJ-NN, #NN, or a bare integer and returns the
// numeric ticket ID. The project identifier from .veans.yml is used to verify
// the prefix matches; mismatches error out so an agent can't accidentally
// poke a ticket in the wrong project.
func (r *runtime) resolveTicketID(ctx context.Context, raw string) (int64, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0, output.New(output.CodeValidation, "empty ticket ID")
	}

	// #NN form
	if strings.HasPrefix(raw, "#") {
		n, err := strconv.ParseInt(raw[1:], 10, 64)
		if err != nil {
			return 0, output.Wrap(output.CodeValidation, err, "invalid ticket ID %q", raw)
		}
		return r.lookupByIndex(ctx, n)
	}

	// Bare integer — treat as ticket index in the configured project.
	if n, err := strconv.ParseInt(raw, 10, 64); err == nil {
		id, err := r.lookupByIndex(ctx, n)
		var oe *output.Error
		if errors.As(err, &oe) && oe.Code == output.CodeNotFound {
			return 0, output.Wrap(output.CodeNotFound, err,
				"%s (a bare number is read as the project index, not the numeric ticket id; show, update and claim take the ticket id via --id %d)",
				oe.Message, n)
		}
		return id, err
	}

	// PROJ-NN form
	idx := strings.LastIndex(raw, "-")
	if idx > 0 && idx < len(raw)-1 {
		prefix := raw[:idx]
		num := raw[idx+1:]
		if r.cfg.ProjectIdentifier != "" && !strings.EqualFold(prefix, r.cfg.ProjectIdentifier) {
			return 0, output.New(output.CodeValidation,
				"ticket %q has identifier %q, but this repo's .veans.yml uses %q",
				raw, prefix, r.cfg.ProjectIdentifier)
		}
		n, err := strconv.ParseInt(num, 10, 64)
		if err != nil {
			return 0, output.Wrap(output.CodeValidation, err, "invalid ticket ID %q", raw)
		}
		return r.lookupByIndex(ctx, n)
	}

	return 0, output.New(output.CodeValidation, "invalid ticket ID %q (expected PROJ-NN, #NN, or NN)", raw)
}

// lookupByIndex resolves a 1-based per-project ticket index (the NN in
// PROJ-NN / #NN) to a numeric ticket ID by listing the project's tickets and
// matching on Index. The cost is one paged GET; we tolerate it because
// resolving by index without a dedicated endpoint is the only stable path.
func (r *runtime) lookupByIndex(ctx context.Context, index int64) (int64, error) {
	tickets, err := r.client.ListProjectTickets(ctx, r.cfg.ProjectID, &client.TicketListOptions{
		Filter: fmt.Sprintf("index = %d", index),
	})
	if err != nil {
		return 0, err
	}
	for _, t := range tickets {
		if t.Index == index {
			return t.ID, nil
		}
	}
	return 0, output.New(output.CodeNotFound, "ticket %s not found in project %d",
		r.cfg.FormatTicketID(index), r.cfg.ProjectID)
}
