# RB-T1: Integrate Split FocusProject Logos, Favicons & PWA Icons

## Objective

Replace Vikunja's visual logo marks, favicons, and PWA icons with the split FocusProject brand assets in `frontend/public/images/logo-focus-project/`, while preserving `CUSTOM_LOGO_URL` / `CUSTOM_LOGO_URL_DARK` overrides and existing copyright headers.

## Legal & License Guardrails

- **Permitted:** Replace Vikunja logo SVGs/PNGs, favicon, Apple touch icon, and PWA manifest icons with FocusProject assets.
- **Must Preserve:**
  - Keep existing license/copyright headers in any touched files.
  - Do not remove `window.CUSTOM_LOGO_URL` / `window.CUSTOM_LOGO_URL_DARK` support (tested in `frontend/src/components/home/Logo.test.ts`).
  - Keep Unsplash attribution behavior in `frontend/src/components/project/partials/UnsplashBackgroundThumbnail.vue` intact.

## Scope & Target Files

1. **Logo Component (`frontend/src/components/home/Logo.vue`):**
   - Replace `LogoFull`, `LogoFullPride`, and `LogoMark` (`@/assets/logo-full.svg?component`, `@/assets/logo-full-pride.svg?component`, `@/assets/logo.svg?component`) with FocusProject assets:
     - Compact mode (`compact === true`): `/images/logo-focus-project/focus-project-icon.png`
     - Expanded mode: switch between `/images/logo-focus-project/focus-project-logo-light.png` and `/images/logo-focus-project/focus-project-logo-dark.png` using `isDark` from `useColorScheme()`.
   - Update `alt="Vikunja"` (lines 55, 62) to `alt="FocusProject"`.
   - Keep `CustomLogo` (`window.CUSTOM_LOGO_URL`, `window.CUSTOM_LOGO_URL_DARK`) precedence unchanged.

2. **Loading & Unauthenticated Screens:**
   - `frontend/src/components/misc/Ready.vue`: replace `<Logo class="logo" />` (`@/assets/logo.svg?component`, line 69) and `.vikunja-loading` mascot/background (`@/assets/llama-nightscape.jpg`, line 119) with FocusProject icon/brand visual.
   - `frontend/src/components/misc/NoAuthWrapper.vue`: replace `llama.svg` / `no-auth-image.jpg` (lines 87, 125) or update logo mark usage in auth wrapper as appropriate for FocusProject.
   - `frontend/src/views/migrate/MigrationHandler.vue`: replace `@/assets/logo.svg?component` (lines 80, 156) with FocusProject icon.

3. **Favicons & PWA Icons:**
   - Generate/export standard icon sizes from `focus-project-app-icon-gradient.png` (or `focus-project-icon.png`) into `frontend/public/favicon.ico` and `frontend/public/images/icons/`:
     - `favicon-16x16.png`, `favicon-32x32.png`, `favicon-tracking-32x32.png` (keep red tracking dot convention used by `frontend/src/composables/useTimeTrackingFavicon.ts`)
     - `apple-touch-icon.png`, `apple-touch-icon-180x180.png` (referenced in `frontend/index.html:11`)
     - `android-chrome-192x192.png`, `android-chrome-512x512.png`, `icon-maskable.png` (referenced in `frontend/vite.config.ts:179-184`)
   - Update `frontend/vite.config.ts` `manifest.name` and `manifest.short_name` (lines 174-175) from `'Vikunja'` to `'FocusProject'`.

## Out of Scope

- Document `<title>`, i18n copy, and `About.vue` text (covered in `RB-T2`).
- Backend email `cid:logo.png` (covered in `RB-T3`).
- Deleting `frontend/src/views/migrate/icons/vikunja-file.png` (used for Vikunja export import).

## Dependencies

- Depends on the split PNG assets already committed in `frontend/public/images/logo-focus-project/`.

## Acceptance Criteria & Verification

- `Logo.vue` renders FocusProject icon in compact mode, light/dark lockup in expanded mode, and still respects `window.CUSTOM_LOGO_URL` / `window.CUSTOM_LOGO_URL_DARK`.
- `Ready.vue` and `MigrationHandler.vue` render FocusProject logo without broken image/SVG imports.
- `frontend/public/favicon.ico` and all `frontend/public/images/icons/*` referenced by `index.html`, `vite.config.ts`, and `useTimeTrackingFavicon.ts` exist and load with HTTP 200.
- Run:
  - `cd frontend && pnpm lint:fix && pnpm lint:styles:fix`
  - `cd frontend && pnpm test:unit` (including `Logo.test.ts`, `Navigation.test.ts`)
  - `cd frontend && pnpm build`
