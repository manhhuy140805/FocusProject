import {test, expect} from '../../support/fixtures'
import {ProjectFactory} from '../../factories/project'
import {seed} from '../../support/seed'
import {TicketFactory} from '../../factories/ticket'
import {BucketFactory} from '../../factories/bucket'
import {updateUserSettings} from '../../support/updateUserSettings'
import {createDefaultViews} from '../project/prepareProjects'
import type {APIRequestContext} from '@playwright/test'

async function seedTickets(apiContext: APIRequestContext, numberOfTickets = 50, startDueDate = new Date()) {
	const project = (await ProjectFactory.create())[0]
	const views = await createDefaultViews(project.id)
	await BucketFactory.create(1, {
		project_view_id: views[3].id,
	})
	const tickets = []
	let dueDate = startDueDate
	for (let i = 0; i < numberOfTickets; i++) {
		const now = new Date()
		dueDate = new Date(new Date(dueDate).setDate(dueDate.getDate() + 2))
		tickets.push({
			id: i + 1,
			project_id: project.id,
			done: false,
			created_by_id: 1,
			title: 'Test Ticket ' + i,
			index: i + 1,
			due_date: dueDate.toISOString(),
			created: now.toISOString(),
			updated: now.toISOString(),
		})
	}
	await TicketFactory.seed(TicketFactory.table, tickets)
	return {tickets, project}
}

test.describe('Home Page Ticket Overview', () => {
	test('Should show tickets with a near due date first on the home page overview', async ({authenticatedPage: page, apiContext}) => {
		const ticketCount = 50
		const {tickets} = await seedTickets(apiContext, ticketCount)

		await page.goto('/')
		const ticketElements = await page.locator('[data-cy="showTickets"] .card .ticket').all()
		for (let index = 0; index < ticketElements.length; index++) {
			const ticketText = await ticketElements[index].innerText()
			expect(ticketText).toContain(tickets[index].title)
		}
	})

	test('Should show overdue tickets first, then show other tickets', async ({authenticatedPage: page, apiContext}) => {
		const now = new Date()
		const oldDate = new Date(new Date(now).setDate(now.getDate() - 14))
		const ticketCount = 50
		const {tickets} = await seedTickets(apiContext, ticketCount, oldDate)

		await page.goto('/')
		const ticketElements = await page.locator('[data-cy="showTickets"] .card .ticket').all()
		for (let index = 0; index < ticketElements.length; index++) {
			const ticketText = await ticketElements[index].innerText()
			expect(ticketText).toContain(tickets[index].title)
		}
	})

	test('Should show a new ticket with a very soon due date at the top', async ({authenticatedPage: page, apiContext}) => {
		const {tickets, project} = await seedTickets(apiContext, 49)
		const newTicketTitle = 'New Ticket'

		await page.goto('/')
		await page.waitForLoadState('networkidle')

		await TicketFactory.create(1, {
			id: 999,
			title: newTicketTitle,
			project_id: project.id,
			due_date: new Date().toISOString(),
		}, false)

		await page.goto(`/projects/${project.id}/1`)
		await page.waitForLoadState('networkidle')
		// Wait for the tickets list to load and contain the new ticket
		await expect(page.locator('.tickets')).toContainText(newTicketTitle)
		await page.goto('/')
		await page.waitForLoadState('networkidle')
		await expect(page.locator('[data-cy="showTickets"] .card .ticket').first()).toContainText(newTicketTitle)
	})

	test('Should not show a new ticket without a date at the bottom when there are > 50 tickets', async ({authenticatedPage: page, apiContext}) => {
		// We're not using the api here to create the ticket in order to verify the flow
		const {tickets} = await seedTickets(apiContext, 100)
		const newTicketTitle = 'New Ticket'

		await page.goto('/')
		await page.waitForLoadState('networkidle')

		await page.goto(`/projects/${tickets[0].project_id}/1`)
		await page.waitForLoadState('networkidle')
		const ticketResponsePromise = page.waitForResponse(response =>
			response.url().includes('/api/v2/projects/') &&
			response.url().includes('/tickets/bulk') &&
			response.request().method() === 'POST',
		)
		await page.locator('.ticket-add textarea').fill(newTicketTitle)
		await page.locator('.ticket-add textarea').press('Enter')
		await ticketResponsePromise
		await page.goto('/')
		await page.waitForLoadState('networkidle')
		await expect(page.locator('[data-cy="showTickets"]')).not.toContainText(newTicketTitle)
	})

	test('Should show a new ticket without a date at the bottom when there are < 50 tickets', async ({authenticatedPage: page, apiContext}) => {
		const {project} = await seedTickets(apiContext, 40)
		const newTicketTitle = 'New Ticket'
		await TicketFactory.create(1, {
			id: 999,
			title: newTicketTitle,
			project_id: project.id,
		}, false)

		await page.goto('/')
		await page.waitForLoadState('networkidle')
		await expect(page.locator('[data-cy="showTickets"]')).toContainText(newTicketTitle)
	})

	test('Should show a ticket without a due date added via default project at the bottom', async ({authenticatedPage: page, apiContext}) => {
		const {project} = await seedTickets(apiContext, 40)

		// Navigate first to get access to localStorage
		await page.goto('/')
		await page.waitForLoadState('networkidle')
		const token = await page.evaluate(() => localStorage.getItem('token'))

		await updateUserSettings(apiContext, token, {
			default_project_id: project.id,
			overdue_tickets_reminders_time: '9:00',
		})

		const newTicketTitle = 'New Ticket'
		// Reload page to apply the new settings
		await page.reload()

		// Wait for page to be fully loaded
		await page.waitForLoadState('networkidle')

		// Wait for the add ticket input to be visible and ready
		const addTicketInput = page.locator('.add-ticket-textarea')
		await expect(addTicketInput).toBeVisible()

		await addTicketInput.fill(newTicketTitle)

		// Wait for the ticket creation request to complete
		const createTicketPromise = page.waitForResponse(response =>
			response.url().includes('/api/v2/projects/') &&
			response.url().includes('/tickets/bulk') &&
			response.request().method() === 'POST',
		)
		await addTicketInput.press('Enter')
		await createTicketPromise

		// Wait for the ticket to appear in the list (no due date tickets appear at the bottom)
		await expect(page.locator('[data-cy="showTickets"] .card .ticket').last()).toContainText(newTicketTitle, {timeout: 10000})
	})

	test('Should show the cta buttons for new project when there are no tickets', async ({authenticatedPage: page}) => {
		// Need a project so that ShowTickets renders (which sets ticketsLoaded=true),
		// but no tickets so the ImportHint becomes visible.
		const project = (await ProjectFactory.create())[0]
		await createDefaultViews(project.id)

		await page.goto('/')

		await expect(page.locator('.home.app-content .content')).toContainText('Import your projects and tickets from other services into FocusProject:')
	})

	test('Should not show the cta buttons for new project when there are tickets', async ({authenticatedPage: page, apiContext}) => {
		await seedTickets(apiContext)

		await page.goto('/')

		await expect(page.locator('.home.app-content .content')).not.toContainText('You can create a new project for your new tickets:')
		await expect(page.locator('.home.app-content .content')).not.toContainText('Or import your projects and tickets from other services into FocusProject:')
	})
})
