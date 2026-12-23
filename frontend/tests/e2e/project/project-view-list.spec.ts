import {test, expect} from '../../support/fixtures'
import {UserProjectFactory} from '../../factories/users_project'
import {TicketFactory} from '../../factories/ticket'
import {TicketRelationFactory} from '../../factories/ticket_relation'
import {UserFactory} from '../../factories/user'
import {ProjectFactory} from '../../factories/project'
import {ProjectViewFactory} from '../../factories/project_view'
import {createProjects} from './prepareProjects'
import {BucketFactory} from '../../factories/bucket'
import {createTicketsWithPriorities, createTicketsWithSearch} from '../../support/filterTestHelpers'

test.describe('Project View List', () => {
	test('Should be an empty project', async ({authenticatedPage: page}) => {
		await createProjects(1)
		await page.goto('/projects/1')
		await expect(page).toHaveURL(/\/projects\/1\/1/)
		await expect(page.locator('.project-header__title')).toContainText('First Project')
		await expect(page.locator('.project-header__settings')).toBeVisible()
		await expect(page.locator('.has-text-centered.has-text-grey.is-italic').filter({hasText: 'This project is currently empty.'})).toBeVisible()
	})

	test('Should create a new ticket', async ({authenticatedPage: page}) => {
		await createProjects(1)
		await BucketFactory.create(2, {
			project_view_id: 4,
		})

		const newTicketTitle = 'New ticket'

		await page.goto('/projects/1/1')
		await page.locator('.ticket-add textarea').fill(newTicketTitle)
		await page.locator('.ticket-add textarea').press('Enter')
		await expect(page.locator('.tickets')).toContainText(newTicketTitle)
	})

	test('Should create multiple tickets from multiline input and keep their order', async ({authenticatedPage: page}) => {
		await createProjects(1)
		await BucketFactory.create(2, {
			project_view_id: 4,
		})

		const titles = ['first multi ticket', 'second multi ticket', 'third multi ticket', 'fourth multi ticket']

		await page.goto('/projects/1/1')
		await page.locator('.ticket-add textarea').fill(titles.join('\n'))
		await page.locator('.ticket-add textarea').press('Enter')

		await expect(page.locator('.tickets')).toContainText(titles[3])
		await expect(page.locator('.tickets .ticket .tickettext')).toContainText(titles)

		// The order must survive a reload, not only hold in memory
		await page.reload()
		await expect(page.locator('.tickets .ticket .tickettext')).toContainText(titles)
	})

	test('Should create subtickets from indented multiline input', async ({authenticatedPage: page}) => {
		await createProjects(1)
		await BucketFactory.create(2, {
			project_view_id: 4,
		})

		await page.goto('/projects/1/1')
		await page.locator('.ticket-add textarea').fill('Parent multi ticket\n  Sub multi ticket')
		await page.locator('.ticket-add textarea').press('Enter')

		await expect(page.locator('.tickets')).toContainText('Sub multi ticket')

		await page.reload()
		await expect(page.locator('ul.tickets > div > .single-ticket')).toBeVisible()
		await expect(page.locator('ul.tickets > div > .single-ticket').first()).toContainText('Parent multi ticket')
		await expect(page.locator('ul.tickets > div > .subticket-nested')).toBeVisible()
		await expect(page.locator('.subticket-nested')).toContainText('Sub multi ticket')
	})

	test('Should navigate to the ticket when the title is clicked', async ({authenticatedPage: page}) => {
		await createProjects(1)
		const tickets = await TicketFactory.create(5, {
			id: '{increment}',
			project_id: 1,
		})
		await page.goto('/projects/1/1')

		await page.locator('.tickets .ticket .tickettext').filter({hasText: tickets[0].title}).first().click()

		await expect(page).toHaveURL(new RegExp(`/projects/${tickets[0].project_id}/tickets/${tickets[0].index}`))
	})

	test('Should mark overdue tickets with an icon, not only by color', async ({authenticatedPage: page}) => {
		await createProjects(1)
		const [overdue] = await TicketFactory.create(1, {
			id: 1,
			project_id: 1,
			due_date: new Date(Date.now() - 3 * 86_400_000).toISOString(),
		})
		const [future] = await TicketFactory.create(1, {
			id: 2,
			project_id: 1,
			due_date: new Date(Date.now() + 3 * 86_400_000).toISOString(),
		}, false)
		await page.goto('/projects/1/1')

		const overdueRow = page.locator('.tickets .ticket').filter({hasText: overdue.title})
		await expect(overdueRow.locator('.overdue-indicator svg')).toBeVisible()
		await expect(overdueRow.locator('.overdue-indicator')).toContainText('Overdue')
		await expect(page.locator('.tickets .ticket').filter({hasText: future.title}).locator('.overdue-indicator')).toHaveCount(0)
	})

	test('Should show the last change in the ticket glance tooltip', async ({authenticatedPage: page}) => {
		await createProjects(1)
		const day = 86_400_000
		const created = new Date(Date.now() - 10 * day).toISOString()
		const [changed] = await TicketFactory.create(1, {
			id: 1,
			project_id: 1,
			created,
			updated: new Date(Date.now() - 2 * day).toISOString(),
		})
		const [unchanged] = await TicketFactory.create(1, {
			id: 2,
			project_id: 1,
			created,
			updated: created,
		}, false)
		await page.goto('/projects/1/1')

		await page.locator('.tickets .ticket .ticket-link').filter({hasText: changed.title}).hover()
		const changedTooltip = page.locator('.ticket-glance-tooltip').filter({hasText: changed.title})
		await expect(changedTooltip.locator('.ticket-glance-updated')).toContainText('2 days ago')

		await page.locator('.tickets .ticket .ticket-link').filter({hasText: unchanged.title}).hover()
		const unchangedTooltip = page.locator('.ticket-glance-tooltip').filter({hasText: unchanged.title})
		await expect(unchangedTooltip.locator('.ticket-glance-created')).toBeVisible()
		await expect(unchangedTooltip.locator('.ticket-glance-updated')).toHaveCount(0)
	})

	test('Should not see any elements for a project which is shared read only', async ({authenticatedPage: page}) => {
		await UserFactory.create(2)
		await UserProjectFactory.create(1, {
			project_id: 2,
			user_id: 1,
			permission: 0,
		})
		const projects = await ProjectFactory.create(2, {
			owner_id: '{increment}',
		})
		await page.goto(`/projects/${projects[1].id}/`)

		await expect(page.locator('.project-title-wrapper .icon')).not.toBeVisible()
		await expect(page.locator('input.input[placeholder="Add a ticket…"]')).not.toBeVisible()
	})

	test('Should lazy-load more tickets when scrolling to the end of the list', async ({authenticatedPage: page}) => {
		await createProjects(1)
		const tickets = await TicketFactory.create(100, {
			id: '{increment}',
			title: i => `ticket${i}`,
			project_id: 1,
		})
		await page.goto('/projects/1/1')

		await expect(page.locator('.tickets')).toContainText(tickets[20].title)
		await expect(page.locator('.tickets')).not.toContainText(tickets[99].title)

		// The scroll sentinel sits below the list; scrolling to the bottom loads
		// the next page and the already-loaded tickets stay in place.
		await page.locator('.list-view__load-more').scrollIntoViewIfNeeded()

		await expect(page.locator('.tickets')).toContainText(tickets[99].title)
		await expect(page.locator('.tickets')).toContainText(tickets[20].title)
	})

	test('Should ignore a stale page query from old links', async ({authenticatedPage: page}) => {
		await createProjects(1)
		const tickets = await TicketFactory.create(100, {
			id: '{increment}',
			title: i => `ticket${i}`,
			project_id: 1,
		})
		await page.goto('/projects/1/1?page=1')

		// The list lazy-loads from the first page regardless of a legacy page param.
		await expect(page.locator('.tickets')).toContainText(tickets[20].title)
		await expect(page.locator('.tickets')).not.toContainText(tickets[99].title)
		await expect(page.locator('.global-notification.is-danger, .global-notification.error')).not.toBeVisible()
	})

	test('Should show cross-project subtickets in their own project List view', async ({authenticatedPage: page}) => {
		const projects = await createProjects(2)

		await TicketFactory.create(1, {
			id: 1,
			title: 'Parent Ticket in Project A',
			project_id: projects[0].id,
		}, false)
		await TicketFactory.create(1, {
			id: 2,
			title: 'Subticket in Project B',
			project_id: projects[1].id,
		}, false)

		// Make ticket 2 a subticket of ticket 1
		await TicketRelationFactory.create(1, {
			id: 1,
			ticket_id: 2,
			other_ticket_id: 1,
			relation_kind: 'subticket',
		}, false)
		await TicketRelationFactory.create(1, {
			id: 2,
			ticket_id: 1,
			other_ticket_id: 2,
			relation_kind: 'parentticket',
		}, false)

		await page.goto(`/projects/${projects[1].id}/${projects[1].views[0].id}`)

		await expect(page.locator('.tickets')).toContainText('Subticket in Project B')
	})

	test('Should show same-project subtickets under their parent', async ({authenticatedPage: page}) => {
		const projects = await createProjects(1)

		await TicketFactory.create(1, {
			id: 1,
			title: 'Parent Ticket',
			project_id: projects[0].id,
		}, false)
		await TicketFactory.create(1, {
			id: 2,
			title: 'Subticket Same Project',
			project_id: projects[0].id,
		}, false)

		// Make ticket 2 a subticket of ticket 1
		await TicketRelationFactory.create(1, {
			id: 1,
			ticket_id: 2,
			other_ticket_id: 1,
			relation_kind: 'subticket',
		}, false)
		await TicketRelationFactory.create(1, {
			id: 2,
			ticket_id: 1,
			other_ticket_id: 2,
			relation_kind: 'parentticket',
		}, false)

		await page.goto(`/projects/${projects[0].id}/${projects[0].views[0].id}`)

		await expect(page.locator('.tickets')).toContainText('Parent Ticket')
		await expect(page.locator('.tickets')).toContainText('Subticket Same Project')

		await expect(page.locator('ul.tickets > div > .single-ticket')).toBeVisible()
		await expect(page.locator('ul.tickets > div > .subticket-nested')).toBeVisible()
	})

	test('Should respect filter query parameter from URL', async ({authenticatedPage: page}) => {
		await createProjects(1)
		const {highPriorityTickets, lowPriorityTickets} = await createTicketsWithPriorities()

		await page.goto('/projects/1/1?filter=priority%20>=%204')

		await expect(page).toHaveURL(/filter=priority/)

		// Wait for tickets to load and verify high priority tickets are visible
		await expect(page.locator('.tickets')).toContainText(highPriorityTickets[0].title, {timeout: 10000})
		await expect(page.locator('.tickets')).toContainText(highPriorityTickets[1].title)

		// Verify low priority tickets are NOT visible
		await expect(page.locator('.tickets')).not.toContainText(lowPriorityTickets[0].title)
		await expect(page.locator('.tickets')).not.toContainText(lowPriorityTickets[1].title)
	})

	test('Should respect search query parameter from URL', async ({authenticatedPage: page}) => {
		await createProjects(1)
		const {searchableTicket} = await createTicketsWithSearch()

		await page.goto('/projects/1/1?s=meeting')

		await expect(page).toHaveURL(/s=meeting/)

		// Wait for tickets to load and verify searchable ticket is visible
		await expect(page.locator('.tickets')).toContainText(searchableTicket.title, {timeout: 10000})

		// Only one ticket should be visible (the searchable one)
		await expect(page.locator('.tickets .ticket')).toHaveCount(1)
	})

	test('Should search in a view with a filter when the term contains a filter operator', async ({authenticatedPage: page}) => {
		await ProjectFactory.create(1, {title: 'First Project'})
		await ProjectViewFactory.create(1, {
			id: 1,
			project_id: 1,
			view_kind: 0,
			filter: JSON.stringify({filter: 'done = false'}),
		})
		// "meeting" contains the "in" operator
		const {searchableTicket} = await createTicketsWithSearch()

		await page.goto('/projects/1/1')
		await expect(page.locator('.tickets')).toContainText('Regular ticket 1')

		await page.locator('.filter-container button').filter({hasText: 'Filters'}).click()
		await page.getByRole('tab', {name: 'Advanced', exact: true}).click()
		await page.locator('.filter-popup .filter-input .ProseMirror').fill('meeting')
		await page.locator('.filter-popup button').filter({hasText: 'Show results'}).click()

		await expect(page).toHaveURL(/s=meeting/)
		await expect(page.locator('.tickets .ticket')).toHaveCount(1)
		await expect(page.locator('.tickets')).toContainText(searchableTicket.title)
	})
})
