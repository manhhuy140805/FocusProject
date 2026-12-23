import {test, expect} from '../../support/fixtures'
import {clickTicketAction} from '../../support/ticketDetail'
import {ProjectFactory} from '../../factories/project'
import {TicketFactory} from '../../factories/ticket'
import {UserFactory} from '../../factories/user'
import {createDefaultViews} from '../project/prepareProjects'
import {login} from '../../support/authenticateUser'

async function openRelatedTicketsForm(page) {
	await clickTicketAction(page, 'Add relation')
	const input = page.locator('.ticket-relations .multiselect input').first()
	await expect(input).toBeVisible()
	return input
}

function relationSearchResults(page) {
	return page.locator('.ticket-relations .multiselect .search-results .search-result-button')
}

function relationTicketSearchResults(page) {
	return page.locator('.ticket-relations .multiselect .search-results .search-result-button:not(.is-create-option)')
}

test.describe('Related tickets quick add magic', () => {
	test('Applies a label parsed via *prefix to the new related ticket', async ({authenticatedPage: page}) => {
		const project = (await ProjectFactory.create(1, {id: 1, title: 'Project A'}))[0]
		await createDefaultViews(project.id)
		const parent = (await TicketFactory.create(1, {id: 1, title: 'Parent ticket', project_id: project.id}, false))[0]

		await page.goto(`/tickets/${parent.id}`)
		const input = await openRelatedTicketsForm(page)
		await input.fill('Subticket one *Urgent')
		await input.press('Enter')

		const relatedTicketLink = page.locator('.ticket-relations .related-tickets .ticket a').filter({hasText: 'Subticket one'})
		await expect(relatedTicketLink).toBeVisible({timeout: 10000})
		// Quick add magic strips the *Urgent prefix from the title
		await expect(relatedTicketLink).not.toContainText('*Urgent')

		await relatedTicketLink.click()
		await expect(page).toHaveURL(/\/projects\/\d+\/tickets\/\d+/)
		// The label doubles as the work package type in the header.
		await expect(page.locator('.ticket-view .ticket-type').filter({hasText: 'Urgent'}))
			.toBeVisible({timeout: 10000})
	})

	test('Applies a priority parsed via !prefix to the new related ticket', async ({authenticatedPage: page}) => {
		const project = (await ProjectFactory.create(1, {id: 1, title: 'Project A'}))[0]
		await createDefaultViews(project.id)
		const parent = (await TicketFactory.create(1, {id: 1, title: 'Parent ticket', project_id: project.id}, false))[0]

		await page.goto(`/tickets/${parent.id}`)
		const input = await openRelatedTicketsForm(page)
		await input.fill('Important work !4')
		const createOption = relationSearchResults(page).and(page.locator('.is-create-option'))
		await expect(createOption.locator('.search-result')).toHaveText('Important work !4')
		await expect(createOption.locator('.hint-text')).toHaveText('Add this as related ticket')
		await input.press('Enter')

		const relatedTicketLink = page.locator('.ticket-relations .related-tickets .ticket a').filter({hasText: 'Important work'})
		await expect(relatedTicketLink).toBeVisible({timeout: 10000})
		await expect(relatedTicketLink).not.toContainText('!4')

		await relatedTicketLink.click()
		// Priority 4 is "Urgent"
		await expect(page.locator('.ticket-view .property-priority select').last()).toHaveValue('4', {timeout: 10000})
	})

	test('Creates the related ticket in another project via +project prefix', async ({authenticatedPage: page}) => {
		const projectA = (await ProjectFactory.create(1, {id: 1, title: 'Source'}))[0]
		await createDefaultViews(projectA.id)
		const projectB = (await ProjectFactory.create(1, {id: 2, title: 'TargetProject'}, false))[0]
		await createDefaultViews(projectB.id, 5)
		const parent = (await TicketFactory.create(1, {id: 1, title: 'Parent ticket', project_id: projectA.id}, false))[0]

		await page.goto(`/tickets/${parent.id}`)
		const input = await openRelatedTicketsForm(page)
		await input.fill('Cross ticket +TargetProject')
		await input.press('Enter')

		const relatedTicketRow = page.locator('.ticket-relations .related-tickets .ticket').filter({hasText: 'Cross ticket'})
		await expect(relatedTicketRow).toBeVisible({timeout: 10000})
		await expect(relatedTicketRow.locator('a').first()).not.toContainText('+TargetProject')
		// Cross-project marker shows the other project name
		await expect(relatedTicketRow.locator('.different-project')).toContainText('TargetProject')
	})

	test('Shows ticket identifiers in relation search results', async ({authenticatedPage: page}) => {
		const project = (await ProjectFactory.create(1, {id: 1, title: 'Project A', identifier: 'PA'}))[0]
		await createDefaultViews(project.id)
		const parent = (await TicketFactory.create(1, {id: 10, title: 'Parent ticket', project_id: project.id}, false))[0]
		await TicketFactory.create(1, {
			id: 11,
			title: 'Identifier search candidate',
			project_id: project.id,
			index: 42,
		}, false)

		await page.goto(`/tickets/${parent.id}`)
		const input = await openRelatedTicketsForm(page)
		await input.pressSequentially('Identifier search candidate')

		const firstResult = relationTicketSearchResults(page).filter({hasText: 'Identifier search candidate'}).first()
		await expect(firstResult).toBeVisible({timeout: 10000})
		await expect(firstResult).toContainText('PA-42')
	})

	test('Prioritizes tickets from the current project in relation search results', async ({authenticatedPage: page}) => {
		const currentProject = (await ProjectFactory.create(1, {id: 1, title: 'Current Project'}))[0]
		await createDefaultViews(currentProject.id)
		const otherProject = (await ProjectFactory.create(1, {id: 2, title: 'Other Project'}, false))[0]
		await createDefaultViews(otherProject.id, 5)

		const currentProjectParent = (await TicketFactory.create(1, {
			id: 30,
			title: 'Parent ticket',
			project_id: currentProject.id,
		}, false))[0]
		await TicketFactory.create(1, {
			id: 5,
			title: 'Queue candidate other',
			project_id: otherProject.id,
		}, false)
		await TicketFactory.create(1, {
			id: 80,
			title: 'Queue candidate current',
			project_id: currentProject.id,
		}, false)

		await page.goto(`/tickets/${currentProjectParent.id}`)
		const input = await openRelatedTicketsForm(page)
		await input.pressSequentially('Queue candidate')

		const results = relationTicketSearchResults(page)
		await expect(results).toHaveCount(2, {timeout: 10000})
		await expect(results.first()).toContainText('Queue candidate current')
		await expect(results.first().locator('.different-project')).toHaveCount(0)
		await expect(results.nth(1)).toContainText('Other Project')
		await expect(results.nth(1)).toContainText('Queue candidate other')
	})

	test('Keeps the title literal when quick add magic is disabled', async ({page, apiContext}) => {
		const user = (await UserFactory.create(1, {
			frontend_settings: JSON.stringify({
				quick_add_magic_mode: 'disabled',
			}),
		}))[0]
		const project = (await ProjectFactory.create(1, {id: 1, title: 'Project A', owner_id: user.id}))[0]
		await createDefaultViews(project.id)
		const parent = (await TicketFactory.create(1, {id: 1, title: 'Parent ticket', project_id: project.id, created_by_id: user.id}, false))[0]

		await login(page, apiContext, user)
		await page.goto(`/tickets/${parent.id}`)

		const input = await openRelatedTicketsForm(page)
		await input.fill('Buy milk *Urgent')
		await input.press('Enter')

		// With magic disabled, the prefix stays in the title verbatim
		await expect(page.locator('.ticket-relations .related-tickets .ticket a').filter({hasText: 'Buy milk *Urgent'}))
			.toBeVisible({timeout: 10000})
	})
})
