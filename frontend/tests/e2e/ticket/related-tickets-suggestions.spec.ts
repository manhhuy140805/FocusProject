import {test, expect} from '../../support/fixtures'
import {clickTicketAction} from '../../support/ticketDetail'
import {ProjectFactory} from '../../factories/project'
import {TicketFactory} from '../../factories/ticket'
import {createDefaultViews} from '../project/prepareProjects'

const BASE_TIME = Date.parse('2026-01-01T00:00:00Z')

function minutesAfterBase(minutes: number) {
	return new Date(BASE_TIME + minutes * 60_000).toISOString()
}

async function seedProjectsWithTickets() {
	const currentProject = (await ProjectFactory.create(1, {id: 1, title: 'Current Project'}))[0]
	await createDefaultViews(currentProject.id)
	const otherProject = (await ProjectFactory.create(1, {id: 2, title: 'Other Project'}, false))[0]
	await createDefaultViews(otherProject.id, 5)

	// The parent is the most recently updated ticket, so excluding it must not shrink the list.
	const parent = (await TicketFactory.create(1, {
		id: 1,
		title: 'Parent ticket',
		project_id: currentProject.id,
		updated: minutesAfterBase(1000),
	}, false))[0]
	await TicketFactory.create(12, {
		id: (i: number) => 100 + i,
		index: (i: number) => 100 + i,
		title: (i: number) => `Suggestion ${i}`,
		project_id: currentProject.id,
		done: (i: number) => i === 10,
		updated: (i: number) => minutesAfterBase(i),
	}, false)
	await TicketFactory.create(1, {
		id: 200,
		title: 'Recent ticket elsewhere',
		project_id: otherProject.id,
		updated: minutesAfterBase(900),
	}, false)

	return parent
}

async function openRelatedTicketsForm(page) {
	await clickTicketAction(page, 'Add relation')
	const input = page.locator('.ticket-relations .multiselect input').first()
	await expect(input).toBeVisible()
	return input
}

function relationTicketSearchResults(page) {
	return page.locator('.ticket-relations .multiselect .search-results .search-result-button:not(.is-create-option)')
}

test.describe('Related tickets suggestions', () => {
	test('Shows the 10 most recently updated tickets of the current project before typing', async ({authenticatedPage: page}) => {
		const parent = await seedProjectsWithTickets()

		await page.goto(`/tickets/${parent.id}`)
		await openRelatedTicketsForm(page)

		const results = relationTicketSearchResults(page)
		await expect(results).toHaveCount(10, {timeout: 10000})
		// Done tickets keep their place: the order is purely by last update.
		const expectedTitles = [12, 11, 10, 9, 8, 7, 6, 5, 4, 3].map(i => `Suggestion ${i}`)
		for (const [index, title] of expectedTitles.entries()) {
			await expect(results.nth(index)).toContainText(title)
		}
		await expect(results.filter({hasText: 'Parent ticket'})).toHaveCount(0)
		await expect(results.filter({hasText: 'Recent ticket elsewhere'})).toHaveCount(0)
	})

	test('Searches across all projects once the user types', async ({authenticatedPage: page}) => {
		const parent = await seedProjectsWithTickets()

		await page.goto(`/tickets/${parent.id}`)
		const input = await openRelatedTicketsForm(page)
		await expect(relationTicketSearchResults(page)).toHaveCount(10, {timeout: 10000})

		await input.pressSequentially('Recent ticket elsewhere')

		const results = relationTicketSearchResults(page)
		await expect(results).toHaveCount(1, {timeout: 10000})
		await expect(results.first()).toContainText('Other Project')
		await expect(results.first()).toContainText('Recent ticket elsewhere')
	})

	test('Relates a suggested ticket without typing', async ({authenticatedPage: page}) => {
		const parent = await seedProjectsWithTickets()

		await page.goto(`/tickets/${parent.id}`)
		await openRelatedTicketsForm(page)
		await relationTicketSearchResults(page).filter({hasText: 'Suggestion 12'}).click()
		await page.locator('.ticket-relations select').selectOption('related')
		await page.locator('.ticket-relations .field.has-addons').getByRole('button', {name: 'Add a New Ticket Relation'}).click()

		await expect(page.locator('.ticket-relations .related-tickets .ticket a').filter({hasText: 'Suggestion 12'}))
			.toBeVisible({timeout: 10000})
		await page.reload()
		// The panel opens on the activity tab after a reload; the relations list lives behind its tab.
		await page.locator('#activity-tab-relations').click()
		await expect(page.locator('.ticket-relations .related-tickets .ticket a').filter({hasText: 'Suggestion 12'}))
			.toBeVisible({timeout: 10000})
	})
})
