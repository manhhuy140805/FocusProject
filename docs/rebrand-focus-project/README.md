# FocusProject Rebrand — Epic & Task Specifications

Epic for migrating permitted user-facing branding from upstream **Vikunja** to **FocusProject**, using the split brand assets in `frontend/public/images/logo-focus-project/`, while strictly preserving AGPLv3 license obligations, upstream copyright headers, and technical/API/DB compatibility.

> **Scope note:** This directory defines the task specifications and legal/technical boundaries. Implementation is executed per-task in subsequent PRs.

## Legal & License Guardrails (Permitted vs. Must Preserve)

### Permitted to Rebrand to FocusProject

- **User-facing product name:** `"Vikunja"` → `"FocusProject"` in UI copy, page `<title>`, PWA manifest, and user-facing notifications.
- **Logos, favicons & PWA icons:** Replace Vikunja logo/mascot marks in UI shell, auth/loading screens, favicons, PWA icons, and email header `cid:logo.png` using the split assets in `frontend/public/images/logo-focus-project/`.
- **HTML & PWA metadata:** `frontend/index.html` (`<title>`, `<meta name="description">`, `<meta name="theme-color">`, `<noscript>`), `frontend/vite.config.ts` (`manifest.name`, `manifest.short_name`, icon paths).
- **UI branding & i18n:** `frontend/src/helpers/setTitle.ts`, `frontend/src/components/home/Logo.vue` (`alt`), `frontend/src/i18n/lang/en.json` user-facing product strings (excluding import/export format names for Vikunja `.zip` data portability).
- **Email display branding:** `pkg/mail/send_mail.go` (`From` display name, `User-Agent`), `pkg/notifications/mail_render.go` (`alt` text and embedded `pkg/notifications/logo.png`).
- **README & project framing:** `README.md` top-level project presentation for FocusProject, retaining an explicit upstream credit/link to Vikunja and AGPLv3 license badge.

### Must Preserve Verbatim (Do NOT Strip or Falsely Claim)

- **License files & headers:** `LICENSE` (GNU AGPLv3), `code-header-template.txt`, and all existing `// Copyright 2018-present Vikunja and contributors. All rights reserved.` source headers across Go/TS/Vue files.
- **Upstream origin & attribution:** Upstream Vikunja attribution in `README.md`, `CONTRIBUTING.md`, `SECURITY.md`, `publiccode.yml`, and `About.vue` (if About displays license/origin info, it must accurately credit Vikunja under AGPLv3).
- **Technical & API/DB compatibility:**
  - Go module path `code.vikunja.io/api` in `go.mod` and imports.
  - Database names, SQLite default path (`vikunja.db`), env var prefix (`VIKUNJA_*`), `VIKUNJA_MCP_TOKEN`, `BroadcastChannel('vikunja-task-updates')`, `localStorage` keys (`vikunja-sidebar-collapsed`, `vikunja-task-panel-collapsed`), and `VikunjaErrorModel` generated types.
  - Vikunja data export/import migrator (`'vikunja-file'` in `frontend/src/views/migrate/migrators.ts` and error codes `14009`/`14013` referring to Vikunja export files).
  - External upstream URLs that point to real Vikunja services/docs when no FocusProject equivalent exists (e.g., `pkg/license/` checks — never bypass or strip `pkg/license/`).

## Task Breakdown & Ordering

| Task | Title | Dependencies | Status | Spec |
| :--- | :--- | :--- | :---: | :--- |
| `RB-T1` | Integrate Split FocusProject Logos, Favicons & PWA Icons | None | `TODO` | [RB-T1.md](./specs/RB-T1.md) |
| `RB-T2` | Rebrand Frontend Metadata, Document Titles & UI/i18n Copy | `RB-T1` | `TODO` | [RB-T2.md](./specs/RB-T2.md) |
| `RB-T3` | Rebrand Backend Email Templates, Embedded Logo & Mailer Display Name | `RB-T1` | `TODO` | [RB-T3.md](./specs/RB-T3.md) |
| `RB-T4` | Update Documentation Framing, Upstream Attribution & Test Suites | `RB-T1`, `RB-T2`, `RB-T3` | `TODO` | [RB-T4.md](./specs/RB-T4.md) |

## Available Split Brand Assets

Source bundle: `frontend/public/images/logo-focus-project/Focus Project Brand Showcase.png`

| File | Variant | Intended Use |
| :--- | :--- | :--- |
| `focus-project-icon.png` | Colored icon mark (transparent) | Compact sidebar logo, loading indicator, email `cid:logo.png` |
| `focus-project-logo-light.png` | Horizontal lockup for light backgrounds (transparent) | Light-mode navbar/auth header |
| `focus-project-logo-dark.png` | Horizontal lockup for dark backgrounds (transparent) | Dark-mode navbar/auth header |
| `focus-project-logo-mono.png` | Monochrome dark horizontal lockup (transparent) | Print, monochrome/low-contrast surfaces |
| `focus-project-logo-tagline.png` | Full lockup with `"Plan. Organize. Get Things Done."` | Hero/welcome/README banner |
| `focus-project-app-icon-gradient.png` | Gradient rounded-square app icon | Primary PWA/app icon source |
| `focus-project-app-icon-light.png` | White rounded-square app icon | Light-theme app/desktop icon |
| `focus-project-app-icon-dark.png` | Dark navy rounded-square app icon | Dark-theme app/desktop icon |
