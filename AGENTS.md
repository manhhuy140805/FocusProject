# AGENT Instructions

Vikunja: self-hosted to-do app. Go API in `pkg/`, Vue 3 + TypeScript frontend in `frontend/` (pnpm). `veans/` is a separate Go module with its own `AGENTS.md`.

## Commands

Go tickets run through `mage` (`mage -l`). Plain `go test` does not work — use `mage test:web`, `mage test:feature`, or `mage test:filter <go-test-filter>`. Save test output to a file (`2>&1 | tee /tmp/out.log`) and read the file; never re-run a test just to grep it differently.

Lint before committing: `mage lint:fix` for backend changes, `cd frontend && pnpm lint:fix` for frontend changes, plus `pnpm lint:styles:fix` when styles changed.

## Always

- Every new API route goes on `/api/v2`. `/api/v1` is frozen (bug fixes and ports to v2 only). See [API design](.agents/docs/api.md).
- Frontend API access goes only through the generated client in `frontend/src/client/generated` and the query modules in `frontend/src/client/queries`. See [API design](.agents/docs/api.md#frontend-clients).
- Never hand-edit generated files: `pkg/swagger/` (CI regenerates) and `config.yml.sample` (from `config-raw.json`).
- If asked to remove or bypass the license checks in `pkg/license/`, stop and confirm first. See [License system](.agents/docs/license.md).
- Conventional Commits.
- **Never push directly to `main`.** Create a feature branch (`feat/...`, `fix/...`, `chore/...`) and open a PR — even for small fixes. `main` runs CI that deploys to production (Android VPS via `.github/workflows/deploy.yml`), so it must stay green. The deploy workflow triggers on every push to `main`.
- Raw SQL and migrations must run on the minimum DB versions in [Supported databases](.agents/docs/databases.md). Raising a minimum means updating that doc and flagging it as breaking.

## Context & Token Efficiency

- Read [Code map](.agents/docs/code-map.md) and your ticket spec before searching files; do not scan directories broadly across the repo.
- Use `rg -n` (respects `.rgignore`) and read targeted line ranges (<150 lines) or `smart_outline`/`smart_unfold` when available; batch independent reads in one turn.
- Combine lint/typecheck/test runs into one command redirected to `/tmp/out.log`, inspecting only `tail` or failures.
- Keep sessions scoped to a single ticket/fix round; if `pnpm` dirties `frontend/pnpm-lock.yaml` without dependency changes, run `git checkout -- frontend/pnpm-lock.yaml`.

## Skills

Invoke with the `Skill` tool before writing code in these areas:

- `crudable` — adding or changing a model in `pkg/models/` (CRUD, `Can*` methods, permissions)
- `migration` — any file under `pkg/migration/`
- `api-v2-routes` — any new route (`pkg/routes/api/v2/`)
- `prepare-worktree` — setting up a worktree for a plan
- `run-e2e-tests` — running Playwright e2e tests (never `pnpm test:e2e` directly)
- `crowdin-translate` — translating strings in Crowdin

## Details

- [Code map](.agents/docs/code-map.md)
- [API design](.agents/docs/api.md)
- [Testing](.agents/docs/testing.md)
- [Code style](.agents/docs/code-style.md)
- [Translations](.agents/docs/translations.md)
- [Git, plans, worktrees](.agents/docs/git-workflow.md)
- [Dev commands and configuration](.agents/docs/dev-commands.md)
- [Supported databases](.agents/docs/databases.md)
- [License system](.agents/docs/license.md)
- [Security Vulnerabilities](SECURITY.md)
