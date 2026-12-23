<img src="frontend/public/images/logo-focus-project/focus-project-logo-tagline.png" alt="FocusProject" style="display: block;width: 50%;margin: 0 auto;" width="50%"/>

[![License: AGPL-3.0-or-later](https://img.shields.io/badge/License-AGPL--3.0--or--later-blue.svg)](LICENSE)
[![Based on Vikunja](https://img.shields.io/badge/based%20on-Vikunja-blue.svg)](https://vikunja.io/)

# FocusProject

> Plan. Organize. Get Things Done.

FocusProject is a self-hosted ticket and project management app: projects, kanban boards, Gantt
charts, calendars, teams, reminders and integrations, all running on your own server. It is a
downstream fork of [Vikunja](#upstream-attribution).

FocusProject does not sell hosting, support plans or donations. Any commercial or donation
links you may find in older documentation belong to the upstream Vikunja project, not to
FocusProject.

## Table of contents

- [Security Reports](#security-reports)
- [Features](#features)
- [Docs](#docs)
- [Contributing](#contributing)
- [License](#license)
- [Upstream Attribution](#upstream-attribution)
	- [Unsplash Images](#unsplash-images)

## Security Reports

If you find a security-related issue in FocusProject, please report it privately as described in
[SECURITY.md](SECURITY.md). Please do not open a public issue for undisclosed vulnerabilities.

## Features

- Projects with list, kanban, gantt, table and calendar views
- Tickets with labels, assignees, priorities, due dates, attachments, comments and relations
- Teams, sharing and granular permissions
- Reminders, webhooks and CalDAV integration
- Importers for Todoist, Trello, Microsoft To Do, Vikunja and more
- Single binary, SQLite/MySQL/PostgreSQL support and a Vue 3 web client

## Docs

FocusProject keeps the upstream Vikunja API and configuration model, so most of the upstream
documentation applies as-is:

- [Installing](https://vikunja.io/docs/installing/)
- [Build from source](https://vikunja.io/docs/build-from-sources/)
- [Development setup](https://vikunja.io/docs/development/)
- [Magefile](https://vikunja.io/docs/magefile/)
- [Testing](https://vikunja.io/docs/testing/)

All of these docs are hosted by the upstream Vikunja project at
[vikunja.io/docs](https://vikunja.io/docs/).

## Contributing

Please read [CONTRIBUTING.md](CONTRIBUTING.md) before opening a pull request.

## License

Most of this repository is licensed under [AGPL‑3.0‑or‑later](LICENSE).
The contents of [`desktop/`](desktop/) are licensed under
[GPL‑3.0‑or‑later](desktop/LICENSE).

Because FocusProject is distributed under the GNU AGPLv3, any modified version you run as a
network service must also make its corresponding source available under the same license.

## Upstream Attribution

**FocusProject is based on [Vikunja](https://vikunja.io/), the open-source ticket manager created
by the Vikunja contributors.**

- Upstream project: <https://vikunja.io/>
- Upstream source code: <https://github.com/go-vikunja/vikunja>
- Upstream license: [GNU AGPLv3](https://github.com/go-vikunja/vikunja/blob/main/LICENSE)

FocusProject would not exist without Vikunja and its community. The API, database schema,
importers, tests and large parts of the frontend and backend originate from the upstream
project. Upstream names such as `Vikunja`, `vikunja-file` import/export formats, `VikunjaErrorModel`
or the `vikunja` desktop bridge are retained where they are part of the public API, file formats
or license notices.

If you want to support the original project, see the upstream
[support page](https://vikunja.io/support/). Donations and paid offerings linked there go to
the Vikunja maintainers, not to FocusProject. The names and logos of Vikunja remain the
property of their respective owners; the FocusProject branding is not affiliated with or
endorsed by the upstream project.

### Unsplash Images

Background images from Unsplash are distributed under the [Unsplash License](https://unsplash.com/license). The license requires giving credit to the photographer and Unsplash. See [Unsplash’s terms](https://unsplash.com/terms) for more information.
