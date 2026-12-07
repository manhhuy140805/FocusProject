# RB-T2: Rebrand Frontend Metadata, Document Titles & UI/i18n Copy

## Objective

Update user-facing product name, HTML metadata, dynamic page titles, and English i18n strings from Vikunja to FocusProject without breaking internal storage keys, API types, or Vikunja data-import labels.

## Legal & License Guardrails

- **Permitted:** Rebrand `<title>`, `<meta name="description">`, `<noscript>`, `setTitle()`, and user-facing i18n strings in `frontend/src/i18n/lang/en.json`.
- **Must Preserve:**
  - Do NOT rename `localStorage` keys (`vikunja-sidebar-collapsed` in `Navigation.vue:297`, `vikunja-task-panel-collapsed` in `TaskDetailView.vue:391`) or `BroadcastChannel('vikunja-task-updates')` (`QuickActions.vue`, `ContentAuth.vue`) to avoid breaking existing user state/cross-tab sync.
  - Do NOT rename generated API types (`VikunjaErrorModel` in `frontend/src/client/generated/`).
  - Do NOT rename `VIKUNJA_MCP_TOKEN` or `vikunja` MCP CLI/config identifiers in `McpClientGuide.vue` / `en.json` unless backend MCP server config also changes.
  - Do NOT rename Vikunja export/import format references (`'vikunja-file'` in `migrators.ts`, `i18n` error codes `14009` / `14013` referring to Vikunja export files).
  - In `frontend/src/views/About.vue`, keep version/pro display functional and preserve/add accurate AGPLv3 + upstream Vikunja attribution if an attribution/license line is shown.

## Scope & Target Files

1. **HTML Entry (`frontend/index.html`):**
   - Line 6: `<title>Vikunja</title>` → `<title>FocusProject</title>`
   - Line 7: `<meta name="description" content="Vikunja (/vɪˈkuːnjə/) - The to-do app to organize your life.">` → `<meta name="description" content="FocusProject - Plan. Organize. Get Things Done.">`
   - Line 8: `<meta name="theme-color" content="#1973ff"/>` → align with FocusProject primary brand color (e.g. `#4F46E5` / `#5B3DF5` or design token).
   - Line 16: `<noscript>` message `"We're sorry but Vikunja doesn't work properly..."` → `"We're sorry but FocusProject doesn't work properly..."`.

2. **Dynamic Title Helper (`frontend/src/helpers/setTitle.ts`):**
   - Lines 3-4: replace `'Vikunja'` and `` `${title} | Vikunja` `` with `'FocusProject'` and `` `${title} | FocusProject` ``.

3. **English i18n (`frontend/src/i18n/lang/en.json`):**
   - Rebrand user-facing app strings:
     - `loading` (line 52): `"FocusProject is loading…"`
     - `home` (line 922): `"FocusProject home"`
     - `poweredBy` (line 939): `"Powered by FocusProject"` (or keep/credit upstream separately in About)
     - `available` (line 1575): `"A new version of FocusProject is available."`
     - Account/data/sharing/caldav/feeds/migration action copy (lines 38-39, 243, 250, 252, 265, 305, 405, 413, 421-426, 520, 819-830, 842-843, 862, 1146, 1433, 1438, 1592-1620) where "Vikunja" refers to the running app rather than an external Vikunja export file.
   - Rebrand inline fallback strings in `frontend/src/components/tasks/workspace/ActivityPanel.vue` (lines 74, 133): `"this Vikunja server"` → `"this FocusProject server"`.

4. **Desktop Login (`frontend/src/views/user/DesktopLogin.vue`):**
   - Audit whether `Vikunja Cloud` / `try.vikunja.io` quick-connect buttons (lines 47-55) should be hidden/removed or kept as upstream server presets; do not point `FocusProject` branding at `vikunja.cloud` as if it were FocusProject's own cloud.

## Out of Scope

- Non-English translation files (handled via Crowdin or follow-up translation sync per `.agents/docs/translations.md`).
- Backend config/env vars and Go mail templates (covered in `RB-T3`).

## Dependencies

- Should run after or alongside `RB-T1`.

## Acceptance Criteria & Verification

- Browser tab title defaults to `FocusProject` and `<page> | FocusProject`.
- `index.html` meta tags and `<noscript>` reference `FocusProject`.
- No user-facing "Vikunja" strings remain on primary authenticated/unauthenticated screens (except explicit upstream attribution/license notice and Vikunja file import/export format names).
- Run:
  - `cd frontend && pnpm lint:fix`
  - `cd frontend && pnpm typecheck`
  - `cd frontend && pnpm test:unit`
