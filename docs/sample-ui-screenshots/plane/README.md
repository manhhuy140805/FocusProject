# Plane UI reference screenshots

Reference captures of the [Plane](https://github.com/makeplane/plane) project-management UI, used as a visual benchmark for FocusProject.

## Source and license

- Upstream project: [makeplane/plane](https://github.com/makeplane/plane)
- License: **AGPL-3.0** (see the upstream `LICENSE` file)
- Captured from commit `3ad2c27f1c52160af396d7dfca207bdbdef37d1b` (`stable` Docker image `makeplane/plane-aio-community`)
- Captured on 2026-12-07 at a 1440×900 viewport, light theme
- 54 screenshots across 8 categories

These images are reference material only. The UI, branding and assets belong to Plane Software, Inc. and contributors and remain subject to the AGPL-3.0 license. All workspace content (`Focus Reference` workspace, projects, work items, users) is synthetic demo data created for these captures.

## Category checklist

| # | Category | Screens | Files |
| --- | --- | --- | --- |
| 1 | Entry, workspace overview & global navigation | 11 | `01`–`05`, `21`–`23`, `27`–`29` |
| 2 | Projects | 5 | `06`, `07`, `24`, `30`, `31` |
| 3 | Work items & intake | 13 | `08`–`11`, `20`, `26`, `32`–`38` |
| 4 | Views, layouts, spreadsheet, Gantt & filters | 6 | `16`, `17`, `39`–`41`, `53` |
| 5 | Cycles, modules & milestones | 7 | `12`–`15`, `42`–`44` |
| 6 | Wiki / documents | 4 | `18`, `19`, `45`, `46` |
| 7 | Account, workspace settings, integrations & API | 6 | `25`, `47`–`51` |
| 8 | Archives & time tracking | 2 | `52`, `54` |
| | **Total** | **54** | |

## Index

### 1. Entry, workspace overview & global navigation

| # | File | Page / route | Key UI elements |
| --- | --- | --- | --- |
| 01 | `01-signin.png` | `/sign-in/` | Split marketing/auth layout, email-first sign-in form, social proof logos, sign-up link |
| 02 | `02-sign-up.png` | `/sign-up/` | Account creation form, email/password fields, terms notice, sign-in link |
| 03 | `03-forgot-password.png` | `/accounts/forgot-password/` | Password reset request form and back-to-sign-in link |
| 04 | `04-create-workspace.png` | `/create-workspace/` | Workspace name/slug form, company size selector, create action |
| 05 | `05-workspace-home.png` | `/:workspaceSlug/` | Home dashboard, greeting header, quick links, recents list, stickies widget |
| 21 | `21-your-work.png` | `/:workspaceSlug/profile/:userId/` | Personal summary: created/assigned/subscribed counters, workload, priority bar chart, state donut and recent activity |
| 22 | `22-notifications-inbox.png` | `/:workspaceSlug/notifications/` | Inbox list with unread dots, actor avatars, activity text and work item links, plus selected work item peek |
| 23 | `23-analytics.png` | `/:workspaceSlug/analytics/overview/` | Workspace analytics: user/project/work item counters, radar chart, project summary table and active projects |
| 27 | `27-workspace-switcher.png` | Header → workspace name | Workspace switcher popover: current workspace, member avatars, workspace list, create-workspace and settings actions |
| 28 | `28-command-palette.png` | `Ctrl/Cmd + K` | Command palette: **Create** group (work item, page, view, cycle, module, project, workspace) with keyboard shortcuts, **Navigate** group and workspace-level toggle |
| 29 | `29-global-search.png` | `Ctrl/Cmd + K` → type a query | Search results grouped by work items, cycles and modules, with project scope and workspace-level toggle |

### 2. Projects

| # | File | Page / route | Key UI elements |
| --- | --- | --- | --- |
| 06 | `06-projects-list.png` | `/:workspaceSlug/projects/` | Project cards with emoji, identifier, lead, member avatars and completion percentage |
| 07 | `07-mobile-project-work-items.png` | `/:workspaceSlug/projects/:projectId/issues/` | Second project context (`MOB`), work item rows, priority/state/label chips |
| 24 | `24-project-settings.png` | `/:workspaceSlug/settings/projects/:projectId/` | Project settings shell: feature navigation, cover, name/slug/network/timezone fields and archive section |
| 30 | `30-project-members.png` | `/:workspaceSlug/settings/projects/:projectId/members/` | Project lead / default assignee selectors, guest-access toggle, member table with roles and joining dates |
| 31 | `31-create-project-dialog.png` | Projects → **Add Project** | Create-project modal: cover image, emoji, name, project ID, description, public/lead pickers, cancel/create actions |

### 3. Work items & intake

| # | File | Page / route | Key UI elements |
| --- | --- | --- | --- |
| 08 | `08-work-items-list.png` | `/:workspaceSlug/projects/:projectId/issues/` | Dense work item list: group headers, identifier, inline state/priority/assignee/labels, cycles and modules |
| 09 | `09-work-items-board.png` | same route, board layout | Kanban columns by state, work item cards with properties, per-column counts and add actions |
| 10 | `10-work-items-calendar.png` | same route, calendar layout | Month grid, work items placed by target date, today/week navigation and options |
| 11 | `11-work-item-detail.png` | `/:workspaceSlug/projects/:projectId/issues/:issueId/` | Full work item page: properties bar, description, sub-work items, activity/comments tabs, right-hand properties panel |
| 20 | `20-intake.png` | `/:workspaceSlug/projects/:projectId/intake/` | Intake queue: open requests, pending status filter, request list and detail pane with accept/decline |
| 26 | `26-create-issue-modal.png` | Work items page → **New work item** | Quick-create modal: project selector, title, rich description, state/priority/assignee/label/date/cycle/module pickers |
| 32 | `32-work-item-side-peek.png` | Work items list → click a row | Right-hand side peek: full work item detail over the list, expand/close controls, properties and sub-work items |
| 33 | `33-work-item-edit.png` | Work item detail → click title/description | Inline edit state: editable title, expanded description with drag handle and formatting toolbar, "Show less" toggle |
| 34 | `34-sub-work-items.png` | Work item detail → **Sub-work items** | Sub-work item list with identifier, state, priority, dates, assignee, add-sub-work-item and layout controls |
| 35 | `35-work-item-comments.png` | Work item detail → **Comments** tab | Comment thread with avatars, timestamps, reactions/overflow actions and the add-comment editor with formatting toolbar |
| 36 | `36-work-item-activity.png` | Work item detail → **Activity** tab | Chronological activity feed: created, cycle/module added, assignee change, state change and relation events |
| 37 | `37-work-item-attachments.png` | Work item detail → **Attachments** | Attachment row with file icon, name, size and overflow actions; add-attachment control |
| 38 | `38-work-item-relations.png` | Work item detail → **Relations** (expanded) | Relation groups (blocking / blocked by / relates to / duplicate) with linked work item rows |

### 4. Views, layouts, spreadsheet, Gantt & filters

| # | File | Page / route | Key UI elements |
| --- | --- | --- | --- |
| 16 | `16-views-list.png` | `/:workspaceSlug/projects/:projectId/views/` | Saved project views list with visibility, owner, favorite and overflow actions |
| 17 | `17-saved-view.png` | `/:workspaceSlug/projects/:projectId/views/:viewId/` | Filtered work item view (`High Priority Bugs`), filter chips, list layout and display controls |
| 39 | `39-spreadsheet-view.png` | Work items → **Table Layout** | Spreadsheet/table layout: work item rows with inline State, Priority, Assignees, Labels and Module columns, add-work-item row |
| 40 | `40-gantt-view.png` | Work items → **Timeline Layout** | Gantt-style timeline: work item rows with duration bars, week/month/quarter zoom, today marker and date headers |
| 41 | `41-filters-panel.png` | Work items → **Filters** | Filter popover: property/condition rows, add-filter controls and applied-filter chips |
| 53 | `53-display-options.png` | Work items → **Display** | Display popover: property visibility toggles, group by, order by, show sub-work-items and show empty groups |

### 5. Cycles, modules & milestones

| # | File | Page / route | Key UI elements |
| --- | --- | --- | --- |
| 12 | `12-cycles-list.png` | `/:workspaceSlug/projects/:projectId/cycles/` | Active/upcoming/completed cycle grouping, progress bars, date ranges, issue counts |
| 13 | `13-cycle-detail.png` | `/:workspaceSlug/projects/:projectId/cycles/:cycleId/` | Cycle header with progress, burn-down chart, work item breakdown and activity feed |
| 14 | `14-modules-list.png` | `/:workspaceSlug/projects/:projectId/modules/` | Module rows grouped by status, lead avatars, progress and target dates |
| 15 | `15-module-detail.png` | `/:workspaceSlug/projects/:projectId/modules/:moduleId/` | Module summary, progress metrics, member list, linked work items with states |
| 42 | `42-create-cycle-dialog.png` | Cycles → **Add cycle** | Create-cycle modal: name, start/end dates, timezone and create action |
| 43 | `43-cycle-analytics.png` | Cycle detail → **Analytics** | Cycle analytics overlay: total/started/backlog/unstarted/completed counters, created-vs-resolved chart and customized insights |
| 44 | `44-milestones-gate.png` | `/:workspaceSlug/settings/projects/:projectId/features/cycles/` | Project **Features** settings (Cycles, Modules, Views, Pages, Intake) and **Work structure** nav (States, Labels, Estimates). Milestones is not exposed in Plane Community — see [Feature availability](#feature-availability) |

### 6. Wiki / documents

| # | File | Page / route | Key UI elements |
| --- | --- | --- | --- |
| 18 | `18-pages-list.png` | `/:workspaceSlug/projects/:projectId/pages/` | Page library with public/private/archived tabs, owner avatars, favorite and overflow actions |
| 19 | `19-page-detail.png` | `/:workspaceSlug/projects/:projectId/pages/:pageId/` | Document page with headings, lists, blockquote, editor toolbar and page actions |
| 45 | `45-wiki-navigation.png` | Page detail → **Outline** pane | Document navigation pane with Outline / Info / Assets tabs and heading outline for jumping within the document |
| 46 | `46-page-editor-actions.png` | Page detail → **…** menu | Page actions menu: full width, sticky toolbar, copy markdown, version history, make a copy, archive, make private, export |

### 7. Account, workspace settings, integrations & API

| # | File | Page / route | Key UI elements |
| --- | --- | --- | --- |
| 25 | `25-workspace-settings-members.png` | `/:workspaceSlug/settings/members/` | Workspace member table with roles, pending invites and invite action |
| 47 | `47-account-profile.png` | `/settings/profile/general/` | Account profile: cover, first/last/display name, email, save action and deactivate section |
| 48 | `48-appearance-settings.png` | `/settings/profile/preferences/` | Appearance/preferences: theme (System Preference), timezone, language and first day of week |
| 49 | `49-workspace-settings-general.png` | `/:workspaceSlug/settings/` | Workspace settings shell: general info, logo upload, name, company size, URL, timezone, update and delete |
| 50 | `50-integrations-webhooks.png` | `/:workspaceSlug/settings/webhooks/` | Developer → Webhooks integration surface: add-webhook action and empty state. GitHub/Slack app integrations are paid-plan features — see [Feature availability](#feature-availability) |
| 51 | `51-api-tokens.png` | `/settings/profile/api-tokens/` | Personal Access Tokens: add-access-token action and empty state |

### 8. Archives & time tracking

| # | File | Page / route | Key UI elements |
| --- | --- | --- | --- |
| 52 | `52-archives-issues.png` | `/:workspaceSlug/projects/:projectId/archives/issues/` | Archives shell with Work items / Cycles / Modules tabs; archived work item rows with state, priority and dates |
| 54 | `54-time-tracking-enterprise.png` | `/:workspaceSlug/settings/billing/` | Billing & Plans: Community plan, Pro/Business/Enterprise tiers and highlights. **Full Time Tracking** is a paid-plan highlight; see [Feature availability](#feature-availability) |

## Feature availability

Plane Community (the `makeplane/plane-aio-community` image captured here) does not ship every feature shown in the paid plans. Where a requested feature is gated, the capture records the nearest reachable nav/feature-gate state and is documented below.

| Feature | Community availability | Capture |
| --- | --- | --- |
| Workspace overview, home, analytics, your work | Available | `05`, `21`, `23` |
| Global search & command palette | Available | `28`, `29` |
| Project overview tab | Not available in this build (`/projects/:id/overview/` returns 404); project landing is **Work items** | `07`, `08`, `24` |
| Work item side peek, edit, sub-work items, comments, activity, attachments, relations | Available | `32`–`38` |
| Table (spreadsheet) & timeline (Gantt) layouts | Available | `39`, `40` |
| Filters & display options | Available | `41`, `53` |
| Cycles, cycle analytics, modules | Available | `12`–`15`, `42`, `43` |
| Milestones | Not exposed in Community; the project **Features** settings list only Cycles/Modules/Views/Pages/Intake | `44` |
| Wiki / pages, document outline & page actions | Available | `18`, `19`, `45`, `46` |
| Workspace settings, members, profile, appearance | Available | `25`, `47`, `48`, `49` |
| Integrations (GitHub/Slack) | Paid-plan feature; Community exposes Developer → Webhooks | `50` |
| Personal access tokens (API) | Available | `51` |
| Archives | Work-item archive available; archived **Cycles**/**Modules** tabs render a permanent loading skeleton in this build | `52` |
| Time tracking | Paid-plan feature (`Full Time Tracking` highlight) | `54` |

## Notes for reuse

- Routes use the demo workspace slug `focus-ref`; replace it with the target workspace slug.
- `08`–`10` share one route and differ only by the layout tab (list, board, calendar); `39` and `40` use the same route with the table and timeline tabs.
- `32`–`38` are all states of a single work item (`FOC-10`): side peek, inline edit, sub-work items, comments, activity, attachments and relations.
- The saved view in `17` is filtered to `urgent` + `high` priority bugs, which is why only three rows render.
- The intake detail in `20` opens the first pending request by default.
- `44`, `50` and `54` are feature-gate captures rather than live feature screens; they are intentional and documented in [Feature availability](#feature-availability).
