# Plane UI reference screenshots

Reference captures of the [Plane](https://github.com/makeplane/plane) project-management UI, used as a visual benchmark for FocusProject.

## Source and license

- Upstream project: [makeplane/plane](https://github.com/makeplane/plane)
- License: **AGPL-3.0** (see the upstream `LICENSE` file)
- Captured from commit `3ad2c27f1c52160af396d7dfca207bdbdef37d1b` (`stable` Docker image `makeplane/plane-aio-community`)
- Captured on 2026-12-07 at a 1440×900 viewport, light theme

These images are reference material only. The UI, branding and assets belong to Plane Software, Inc. and contributors and remain subject to the AGPL-3.0 license. All workspace content (`Focus Reference` workspace, projects, work items, users) is synthetic demo data created for these captures.

## Index

| File | Page / route | Key UI elements |
| --- | --- | --- |
| `01-signin.png` | `/sign-in/` | Split marketing/auth layout, email-first sign-in form, social proof logos, sign-up link |
| `02-sign-up.png` | `/sign-up/` | Account creation form, email/password fields, terms notice, sign-in link |
| `03-forgot-password.png` | `/accounts/forgot-password/` | Password reset request form and back-to-sign-in link |
| `04-create-workspace.png` | `/create-workspace/` | Workspace name/slug form, company size selector, create action |
| `05-workspace-home.png` | `/:workspaceSlug/` | Home dashboard, greeting header, quick links, recents list, stickies widget |
| `06-projects-list.png` | `/:workspaceSlug/projects/` | Project cards with emoji, identifier, lead, member avatars and completion percentage |
| `07-mobile-project-work-items.png` | `/:workspaceSlug/projects/:projectId/issues/` | Second project context (`MOB`), work item rows, priority/state/label chips |
| `08-work-items-list.png` | `/:workspaceSlug/projects/:projectId/issues/` | Dense work item list: group headers, identifier, inline state/priority/assignee/labels, cycles and modules |
| `09-work-items-board.png` | same route, board layout | Kanban columns by state, work item cards with properties, per-column counts and add actions |
| `10-work-items-calendar.png` | same route, calendar layout | Month grid, work items placed by target date, today/week navigation and options |
| `11-work-item-detail.png` | `/:workspaceSlug/projects/:projectId/issues/:issueId/` | Full work item page: properties bar, description, sub-work items, activity/comments tabs, right-hand properties panel |
| `12-cycles-list.png` | `/:workspaceSlug/projects/:projectId/cycles/` | Active/upcoming/completed cycle grouping, progress bars, date ranges, issue counts |
| `13-cycle-detail.png` | `/:workspaceSlug/projects/:projectId/cycles/:cycleId/` | Cycle header with progress, burn-down chart, work item breakdown and activity feed |
| `14-modules-list.png` | `/:workspaceSlug/projects/:projectId/modules/` | Module rows grouped by status, lead avatars, progress and target dates |
| `15-module-detail.png` | `/:workspaceSlug/projects/:projectId/modules/:moduleId/` | Module summary, progress metrics, member list, linked work items with states |
| `16-views-list.png` | `/:workspaceSlug/projects/:projectId/views/` | Saved project views list with visibility, owner, favorite and overflow actions |
| `17-saved-view.png` | `/:workspaceSlug/projects/:projectId/views/:viewId/` | Filtered work item view (`High Priority Bugs`), filter chips, list layout and display controls |
| `18-pages-list.png` | `/:workspaceSlug/projects/:projectId/pages/` | Page library with public/private/archived tabs, owner avatars, favorite and overflow actions |
| `19-page-detail.png` | `/:workspaceSlug/projects/:projectId/pages/:pageId/` | Document page with headings, lists, blockquote, editor toolbar and page actions |
| `20-intake.png` | `/:workspaceSlug/projects/:projectId/intake/` | Intake queue: open requests, pending status filter, request list and detail pane with accept/decline |
| `21-your-work.png` | `/:workspaceSlug/profile/:userId/` | Personal summary: created/assigned/subscribed counters, workload, priority bar chart, state donut and recent activity |
| `22-notifications-inbox.png` | `/:workspaceSlug/notifications/` | Inbox list with unread dots, actor avatars, activity text and work item links, plus selected work item peek |
| `23-analytics.png` | `/:workspaceSlug/analytics/overview/` | Workspace analytics: user/project/work item counters, radar chart, project summary table and active projects |
| `24-project-settings.png` | `/:workspaceSlug/settings/projects/:projectId/` | Project settings shell: feature navigation, cover, name/slug/network/timezone fields and archive section |
| `25-workspace-settings-members.png` | `/:workspaceSlug/settings/members/` | Workspace member table with roles, pending invites and invite action |
| `26-create-issue-modal.png` | Work items page → **New work item** | Quick-create modal: project selector, title, rich description, state/priority/assignee/label/date/cycle/module pickers |

## Notes for reuse

- Routes use the demo workspace slug `focus-ref`; replace it with the target workspace slug.
- `08`–`10` share one route and differ only by the layout tab (list, board, calendar).
- The saved view in `17` is filtered to `urgent` + `high` priority bugs, which is why only three rows render.
- The intake detail in `20` opens the first pending request by default.
