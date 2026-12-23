import type {APIRequestContext} from '@playwright/test'
import {test, expect} from '../../support/fixtures'
import {ProjectFactory} from '../../factories/project'
import {ProjectViewFactory} from '../../factories/project_view'
import {TicketFactory} from '../../factories/ticket'

async function setupFilterWithSubticket(apiContext: APIRequestContext, userToken: string, parentPriority: number, subticketPriority: number) {
	const project = (await ProjectFactory.create(1, {id: 1, title: 'Project'}))[0]
	await ProjectViewFactory.create(1, {
		id: 1,
		project_id: project.id,
		view_kind: 0,
	}, false)

	const parent = (await TicketFactory.create(1, {
		id: 10,
		title: 'Parent ticket',
		project_id: project.id,
		priority: parentPriority,
	}, false))[0]
	const subticket = (await TicketFactory.create(1, {
		id: 11,
		title: 'Subticket',
		project_id: project.id,
		priority: subticketPriority,
	}, false))[0]

	const headers = {'Authorization': `Bearer ${userToken}`}

	await apiContext.put(`tickets/${parent.id}/relations`, {
		headers,
		data: {
			other_ticket_id: subticket.id,
			relation_kind: 'subticket',
		},
	})

	const filterResponse = await apiContext.put('filters', {
		headers,
		data: {
			title: 'Priority filter',
			filters: {
				filter: 'done = false && priority = 5',
				filter_include_nulls: false,
				s: '',
			},
		},
	})
	const filter = await filterResponse.json()

	return {parent, subticket, filterProjectId: filter.id * -1 - 1}
}

test.describe('Saved filter subtickets', () => {
	test('shows a non-matching subticket nested only, not as its own top level row', async ({authenticatedPage: page, apiContext, userToken}) => {
		const {parent, subticket, filterProjectId} = await setupFilterWithSubticket(apiContext, userToken, 5, 1)

		await page.goto(`/projects/${filterProjectId}`)

		await expect(page.locator('.tickets .ticket-link').filter({hasText: parent.title})).toHaveCount(1)
		await expect(page.locator('.subticket-nested .ticket-link').filter({hasText: subticket.title})).toBeVisible()
		await expect(page.locator('.tickets .ticket-link').filter({hasText: subticket.title})).toHaveCount(1)
	})

	// #2494: the matching subticket is the only result, its parent must not hide it
	test('shows a matching subticket when its parent does not match the filter', async ({authenticatedPage: page, apiContext, userToken}) => {
		const {parent, subticket, filterProjectId} = await setupFilterWithSubticket(apiContext, userToken, 1, 5)

		await page.goto(`/projects/${filterProjectId}`)

		await expect(page.locator('.tickets .ticket-link').filter({hasText: subticket.title})).toHaveCount(1)
		await expect(page.locator('.tickets .ticket-link').filter({hasText: parent.title})).toHaveCount(0)
	})
})
