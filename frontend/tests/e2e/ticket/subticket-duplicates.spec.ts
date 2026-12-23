import {test, expect} from '../../support/fixtures'
import {ProjectFactory} from '../../factories/project'
import {TicketFactory} from '../../factories/ticket'
import {ProjectViewFactory} from '../../factories/project_view'

async function createViews(projectId: number, projectViewId: number) {
	return (await ProjectViewFactory.create(1, {
		id: projectViewId,
		project_id: projectId,
		view_kind: 0,
	}, false))[0]
}

test.describe('Subticket duplicate handling', () => {
	let projectA
	let projectB
	let viewA
	let viewB
	let parentA
	let parentB
	let subticket

	test.beforeEach(async ({apiContext, userToken}) => {
		projectA = (await ProjectFactory.create(1, {id: 1, title: 'Project A'}))[0]
		viewA = await createViews(projectA.id, 1)
		projectB = (await ProjectFactory.create(1, {id: 2, title: 'Project B'}, false))[0]
		viewB = await createViews(projectB.id, 2)

		parentA = (await TicketFactory.create(1, {id: 10, title: 'Parent A', project_id: projectA.id}, false))[0]
		parentB = (await TicketFactory.create(1, {id: 11, title: 'Parent B', project_id: projectB.id}, false))[0]
		subticket = (await TicketFactory.create(1, {id: 12, title: 'Shared subticket', project_id: projectA.id}, false))[0]

		for (const parent of [parentA, parentB]) {
			const response = await apiContext.post(`/api/v2/tickets/${parent.id}/relations`, {
				headers: {Authorization: `Bearer ${userToken}`},
				data: {other_ticket_id: subticket.id, relation_kind: 'subticket'},
			})
			expect(response.ok(), await response.text()).toBeTruthy()
		}

	})

	test('shows subticket only once in each project list', async ({authenticatedPage: page}) => {
		await page.goto(`/projects/${projectA.id}/${viewA.id}`)
		await expect(page.locator('.subticket-nested .ticket-link').filter({hasText: subticket.title})).toBeVisible()
		await expect(page.locator('.tickets .ticket-link').filter({hasText: subticket.title})).toHaveCount(1)

		await page.goto(`/projects/${projectB.id}/${viewB.id}`)
		await expect(page.locator('.subticket-nested .ticket-link').filter({hasText: subticket.title})).toBeVisible()
		await expect(page.locator('.tickets .ticket-link').filter({hasText: subticket.title})).toHaveCount(1)
	})
})
