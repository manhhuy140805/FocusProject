import type {Ticket, Bucket} from '../../../src/client/generated'
import {test, expect} from '../../support/fixtures'
import {clickTicketAction} from '../../support/ticketDetail'
import {ProjectFactory} from '../../factories/project'
import {ProjectViewFactory} from '../../factories/project_view'
import {TicketFactory} from '../../factories/ticket'
import {BucketFactory} from '../../factories/bucket'
import {TicketBucketFactory} from '../../factories/ticket_buckets'

for (const scope of ['favorites', 'saved filter']) {
	test(`persists ${scope} ticket edits in its board response`, async ({authenticatedPage: page, apiContext, userToken}) => {
		const headers = {Authorization: `Bearer ${userToken}`}
		const [project] = await ProjectFactory.create(1)
		const [ticket] = await TicketFactory.create(1, {project_id: project.id, title: 'Before edit', done: false})
		let projectId = -1
		if (scope === 'favorites') {
			const favorite = await apiContext.put(`/api/v2/tickets/${ticket.id}`, {headers, data: {title: ticket.title, is_favorite: true}})
			expect(favorite.ok()).toBeTruthy()
		} else {
			const response = await apiContext.post('/api/v2/filters', {headers, data: {title: 'Open tickets', filters: {filter: 'done = false'}}})
			expect(response.ok()).toBeTruthy()
			projectId = -(await response.json()).id - 1
		}
		// Favorites normally has only list/table/Gantt; seed a stored Kanban view to exercise the pseudo-project board endpoint.
		const [view] = await ProjectViewFactory.create(1, {id: 80, project_id: projectId, view_kind: 3, bucket_configuration_mode: 1})
		const [bucket] = await BucketFactory.create(1, {project_view_id: view.id})
		await TicketBucketFactory.create(1, {ticket_id: ticket.id, bucket_id: bucket.id, project_view_id: view.id})
		const route = `/projects/${projectId}/${scope === 'favorites' ? -1 : view.id}`
		const ticketSelector = scope === 'favorites' ? '.tickets .ticket' : '.kanban .ticket'
		await page.goto(route)
		await expect(page.locator(ticketSelector).filter({hasText: ticket.title})).toBeVisible()
		await page.locator(ticketSelector).filter({hasText: ticket.title}).getByText(ticket.title, {exact: true}).click()
		const heading = page.locator('.ticket-view h1.title')
		await heading.click()
		await heading.fill('After edit')
		await heading.press('Enter')
		await expect.poll(async () => {
			const response = await apiContext.get(`/api/v2/tickets/${ticket.id}`, {headers})
			return (await response.json()).title
		}).toBe('After edit')
		const board = await apiContext.get(`/api/v2/projects/${projectId}/views/${view.id}/buckets/tickets`, {headers})
		expect(board.ok()).toBeTruthy()
		expect((await board.json()).items.flatMap((bucket: Bucket) => bucket.tickets ?? []).find((item: Ticket) => item.id === ticket.id)?.title).toBe('After edit')
		await page.goto(route)
		await page.reload()
		await expect(page.locator(ticketSelector).filter({hasText: 'After edit'})).toBeVisible()
		await expect(page.locator(ticketSelector).filter({hasText: 'Before edit'})).toHaveCount(0)
	})
}

test('moving a favourite ticket to another project keeps it in Favorites and drops it from the source board', async ({authenticatedPage: page, apiContext, userToken}) => {
	const headers = {Authorization: `Bearer ${userToken}`}
	const [source, target] = await ProjectFactory.create(2, {
		title: (i: number) => i === 0 ? 'Source Project' : 'Target Project',
	})
	const [sourceKanban] = await ProjectViewFactory.create(1, {
		id: 1,
		project_id: source.id,
		view_kind: 3,
		bucket_configuration_mode: 1,
	})
	await ProjectViewFactory.create(1, {
		id: 2,
		project_id: target.id,
		view_kind: 0,
	}, false)
	const [bucket] = await BucketFactory.create(1, {project_view_id: sourceKanban.id})
	const [ticket] = await TicketFactory.create(1, {
		id: 1,
		project_id: source.id,
		title: 'Favourite ticket',
	})
	await TicketBucketFactory.create(1, {ticket_id: ticket.id, bucket_id: bucket.id, project_view_id: sourceKanban.id})
	const favorite = await apiContext.put(`/api/v2/tickets/${ticket.id}`, {headers, data: {title: ticket.title, is_favorite: true}})
	expect(favorite.ok()).toBeTruthy()

	const boardRoute = `/projects/${source.id}/${sourceKanban.id}`
	await page.goto(boardRoute)
	const card = page.locator('.kanban .bucket .tickets .ticket').filter({hasText: ticket.title})
	await expect(card).toBeVisible()
	await card.click()

	await clickTicketAction(page, 'Move')
	const projectInput = page.locator('.ticket-view .content.details .field .multiselect.control .input-wrapper input')
	await expect(projectInput).toBeVisible({timeout: 5000})
	await projectInput.click()
	await projectInput.pressSequentially(target.title, {delay: 20})
	const searchResults = page.locator('.ticket-view .content.details .field .multiselect.control .search-results')
	await searchResults.waitFor({state: 'visible'})
	await searchResults.locator('> *').first().click()
	await expect(page.locator('.global-notification')).toContainText('Success')

	// Back to the source board client-side: the card must be gone without a refetch.
	await page.goBack()
	await expect(page.locator('.kanban .bucket').first()).toBeVisible()
	await expect(page.locator('.kanban .bucket .tickets .ticket').filter({hasText: ticket.title})).toHaveCount(0)

	await page.goto('/projects/-1')
	await expect(page).toHaveURL(/\/projects\/-1\//)
	await expect(page.locator('.tickets .ticket').filter({hasText: ticket.title})).toBeVisible()

	await page.reload()
	await expect(page.locator('.tickets .ticket').filter({hasText: ticket.title})).toBeVisible()

	await page.goto(boardRoute)
	await expect(page.locator('.kanban .bucket').first()).toBeVisible()
	await expect(page.locator('.kanban .bucket .tickets .ticket').filter({hasText: ticket.title})).toHaveCount(0)

	const stored = await apiContext.get(`tickets/${ticket.id}`, {headers})
	expect(stored.ok()).toBeTruthy()
	const storedTicket = await stored.json()
	expect(storedTicket.project_id).toBe(target.id)
	expect(storedTicket.is_favorite).toBe(true)
})
