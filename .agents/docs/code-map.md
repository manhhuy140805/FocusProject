# Code Map

Read this map and your task spec before searching files. Do not scan directories broadly with `find`/`ls` or read `CHANGELOG.md`, `config-raw.json`, `frontend/src/client/generated/`, or `pkg/swagger/`.

## Frontend (`frontend/src/`)

- **App & Router:** `App.vue`, `router/index.ts`, `router/loadUserInfo.ts`
- **Views (`views/`):**
  - Top-level: `Home.vue`, `About.vue`, `404.vue`
  - Auth & User: `user/Login.vue`, `user/PasswordReset.vue`, `user/RequestPasswordReset.vue`, `user/settings/`
  - Core domains: `project/`, `tasks/`, `filters/`, `labels/`, `teams/`, `time-tracking/`, `trash/`, `sharing/`, `admin/`, `migrate/`
- **Shared Components (`components/`):**
  - Primitives & Layout: `base/`, `input/`, `misc/` (`Card.vue`, `Modal.vue`, `NoAuthWrapper.vue`, `SideNavShell.vue`, `EmptyState.vue`, `ErrorState.vue`, `ConfirmationDialog.vue`, `Dropdown.vue`)
  - Domain UI: `tasks/`, `project/`, `quick-actions/`, `sharing/`, `teams/`, `time-tracking/`, `token/`, `trash/`, `user/`, `notifications/`, `home/`, `gantt/`, `date/`
- **Data & State:**
  - `client/queries/`: TanStack Vue Query hooks & cache keys (`projects.ts`, `tasks.ts`, `taskMutations.ts`, `kanban.ts`, `projectViews.ts`, `labels.ts`, `teams.ts`, `timeEntries.ts`, `trash.ts`, `userSettings.ts`, `apiTokens.ts`, `admin.ts`)
  - `client/generated/`: auto-generated OpenAPI SDK (read-only; use `client/queries/` wrappers)
  - `stores/`: Pinia (`auth.ts`, `base.ts`, `config.ts`, `migration.ts`, `viewFilters.ts`)
  - `composables/`: shared logic (`useProject.ts`, `useTask.ts`, `useQuickAddTask.ts`, `useTitle.ts`, `useColorScheme.ts`, `useRouteFilters.ts`)
- **Styles & i18n:**
  - `styles/`: `common-imports.scss`, `global.scss`, `tailwind.css`, `custom-properties/`, `theme/`, `components/` (pages use full-width `padding-inline: var(--space-6)`)
  - `i18n/lang/en.json`: English translation keys (verify changes with `go tool mage check:translations`)
- **Brand Assets:** `frontend/public/images/logo-focus-project/`

## Backend (`pkg/`)

- **Entry:** `main.go` -> `pkg/cmd/`
- **API v2 (active):** `pkg/routes/api/v2/` (`projects.go`, `tasks.go`, `auth_login.go`, `user_settings.go`, `info.go`, `huma.go`)
- **API v1 (frozen):** `pkg/routes/api/v1/`
- **Domain & DB:** `pkg/models/`, `pkg/migration/`, `pkg/db/fixtures/`
- **Notifications & Mail:** `pkg/notifications/`, `pkg/mail/`
- **Generated / Docs:** `pkg/swagger/` (do not hand-edit)

## Tests & Planning

- **Frontend unit tests:** colocated `*.test.ts` in `frontend/src/` (`pnpm vitest run <file>`)
- **Frontend E2E:** `frontend/tests/e2e/` (run via `run-e2e-tests` skill / `mage test:e2e`, never `pnpm test:e2e`)
- **Rebrand specs:** `docs/rebrand-focus-project/` (`README.md`, `specs/RB-T1.md`..`RB-T4.md`)

## Token-Saving Verification Pattern

Batch checks into one shell call and capture logs instead of re-running commands:

```sh
cd frontend && (pnpm vitest run <target> && pnpm lint && pnpm lint:styles && pnpm build) > /tmp/verify.log 2>&1 || { tail -n 50 /tmp/verify.log; exit 1; }
```

If `pnpm` dirties `frontend/pnpm-lock.yaml` without dependency changes, restore it: `git checkout -- frontend/pnpm-lock.yaml`.
