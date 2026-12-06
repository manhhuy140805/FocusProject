# RB-T4: Update Documentation Framing, Upstream Attribution & Test Suites

## Objective

Frame `README.md` for FocusProject with proper upstream Vikunja credit and AGPLv3 compliance, and update unit and E2E tests affected by the brand/title/alt-text changes in `RB-T1`–`RB-T3`.

## Legal & License Guardrails

- **Permitted:** Rebrand `README.md` title, hero banner (referencing `frontend/public/images/logo-focus-project/focus-project-logo-tagline.png`), and project overview to FocusProject.
- **Must Preserve:**
  - `LICENSE` (GNU AGPLv3) must remain untouched.
  - `README.md` must retain the AGPL-3.0-or-later license badge/section and an explicit "Upstream Attribution" section crediting **Vikunja** (`https://vikunja.io/`, `https://github.com/go-vikunja/vikunja`) and its contributors.
  - Preserve `CONTRIBUTING.md`, `SECURITY.md`, and `CHANGELOG.md` historical upstream records.

## Scope & Target Files

1. **Repository README (`README.md`):**
   - Replace the top Vikunja logo `<img>` and `# Vikunja` heading with FocusProject's `focus-project-logo-tagline.png` and `# FocusProject` heading.
   - Keep AGPL-3.0-or-later license notice and add a clear **Based on Vikunja** attribution section linking to upstream.
   - Remove or clearly label upstream-only commercial/donation links (`vikunja.cloud`, `vikunja.io/pro`, `buymeacoffee.com/kolaente`) as upstream Vikunja links so users are not confused about where FocusProject support goes.

2. **Unit & E2E Test Updates:**
   - Audit all frontend unit tests (`frontend/src/**/*.test.ts`) and Playwright E2E specs (`frontend/tests/e2e/**/*.spec.ts`) for assertions on `"Vikunja"` in `document.title`, `img[alt="Vikunja"]`, or `en.json` strings.
   - Update only assertions broken by `RB-T1`/`RB-T2` while leaving backend/API/import fixture tests intact.

## Dependencies

- Depends on `RB-T1`, `RB-T2`, and `RB-T3`.

## Acceptance Criteria & Verification

- `README.md` presents FocusProject cleanly, renders the local `focus-project-logo-tagline.png` asset, and clearly credits upstream Vikunja + AGPLv3.
- Full verification suite passes:
  - `cd frontend && pnpm lint && pnpm lint:styles && pnpm typecheck && pnpm test:unit`
  - `go tool mage lint`
  - `go tool mage test:e2e` (saving output to `/tmp/pw-e2e.log` per project convention)
