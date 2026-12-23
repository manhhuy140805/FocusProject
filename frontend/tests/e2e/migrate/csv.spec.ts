import {test, expect} from '../../support/fixtures'

test('CSV detection, preview and import persist after reload', async ({authenticatedPage: page, apiContext, userToken}) => {
	await page.goto('/migrate/csv')
	await page.locator('input[type=file]').setInputFiles({name: 'tickets.csv', mimeType: 'text/csv', buffer: Buffer.from('title,description,project\nImported CSV ticket,Stored description,CSV project\n')})
	await expect(page.locator('.preview-tickets')).toContainText('Imported CSV ticket')
	await page.getByRole('button', {name: 'Import Tickets', exact: true}).click()
	await expect(page.locator('.success-step [role=status]')).toContainText('The import from CSV has finished', {timeout: 20000})
	await expect(page.locator('.success-step .message.danger')).toHaveCount(0)
	await page.goto('/')
	await page.reload()
	await expect(page.locator('.tickets')).toContainText('Imported CSV ticket')
	const stored = await apiContext.get('/api/v2/tickets', {headers: {Authorization: `Bearer ${userToken}`}})
	expect(stored.ok()).toBe(true)
	expect((await stored.json()).items).toContainEqual(expect.objectContaining({title: 'Imported CSV ticket', description: 'Stored description'}))
})
