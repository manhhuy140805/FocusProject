import {test, expect} from '../../support/fixtures'
import {ProjectFactory} from '../../factories/project'
import {TicketFactory} from '../../factories/ticket'
import {createDefaultViews} from '../project/prepareProjects'

test('comment create, edit and delete persist after reload', async ({authenticatedPage: page, apiContext, userToken}) => {
	const [project] = await ProjectFactory.create(1)
	await createDefaultViews(project.id)
	const [ticket] = await TicketFactory.create(1, {project_id: project.id})
	const headers = {Authorization: `Bearer ${userToken}`}
	await page.goto(`/tickets/${ticket.id}`)
	// The pinned composer sits next to the comments list, not inside it.
	await page.locator('.comments-container .comment-composer .tiptap[contenteditable="true"]').fill('Original comment')
	await page.locator('.comments-container').getByRole('button', {name: 'Comment', exact: true}).click()
	const row = page.locator('.comments .comment[id^="comment-"]')
	await expect(row).toContainText('Original comment')
	await expect(page.locator('.global-notification')).toContainText('Success')
	await page.reload()
	await expect(row).toContainText('Original comment')
	await row.getByRole('button', {name: 'Edit', exact: true}).click()
	await row.locator('.tiptap[contenteditable="true"]').fill('Updated comment')
	await row.getByRole('button', {name: 'Save', exact: true}).click()
	await expect(row).toContainText('Updated comment')
	await page.reload()
	await expect(row).toContainText('Updated comment')
	let stored = await apiContext.get(`tickets/${ticket.id}/comments`, {headers})
	expect(stored.ok()).toBeTruthy()
	expect(await stored.json()).toEqual([expect.objectContaining({comment: '<p>Updated comment</p>'})])
	await row.getByRole('button', {name: 'Delete', exact: true}).click()
	await page.getByRole('dialog').getByRole('button', {name: 'Do it!'}).click()
	await expect(row).toHaveCount(0)
	await page.reload()
	await expect(page.locator('.comments-container').getByRole('button', {name: 'Comment', exact: true})).toBeVisible()
	await expect(row).toHaveCount(0)
	stored = await apiContext.get(`tickets/${ticket.id}/comments`, {headers})
	expect(stored.ok()).toBeTruthy()
	expect(await stored.json()).toEqual([])
})
