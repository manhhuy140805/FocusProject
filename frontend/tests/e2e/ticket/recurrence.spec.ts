import {test, expect} from '../../support/fixtures'
import {ProjectFactory} from '../../factories/project'
import {TicketFactory} from '../../factories/ticket'

test.describe('Ticket recurrence', () => {
	test.beforeEach(async () => {
		await ProjectFactory.create(1, {id: 1})
	})

	test('sets repeat-every-day via preset button', async ({authenticatedPage: page, apiContext, userToken}) => {
		const [ticket] = await TicketFactory.create(1, {
			id: 1,
			project_id: 1,
			due_date: new Date(Date.now() + 86_400_000).toISOString(),
		}, false)
		await page.goto(`/tickets/${ticket.id}`)

		await page.locator('.ticket-view .property-repeat .property-value-button').click()

		const save = page.waitForResponse(r =>
			new URL(r.url()).pathname.endsWith(`/tickets/${ticket.id}`) && r.request().method() === 'PATCH',
		)
		await page.getByRole('button', {name: 'Every Day'}).click()
		expect((await save).ok()).toBeTruthy()
		const response = await apiContext.get(`/api/v2/tickets/${ticket.id}`, {headers: {Authorization: `Bearer ${userToken}`}})
		expect((await response.json()).repeat_after).toBe(86400)
	})

	test('completing a recurring ticket reopens with advanced due date', async ({
		authenticatedPage: page, apiContext, userToken,
	}) => {
		const originalDue = new Date(Date.now() + 86_400_000)
		const [ticket] = await TicketFactory.create(1, {
			id: 1,
			project_id: 1,
			due_date: originalDue.toISOString(),
			repeat_after: 86400,
		}, false)

		await page.goto(`/tickets/${ticket.id}`)

		const completed = page.waitForResponse(r =>
			new URL(r.url()).pathname.endsWith(`/tickets/${ticket.id}`) && r.request().method() === 'PATCH',
		)
		// The done state lives in the header status control.
		await page.locator('[data-cy="ticketDetail.statusControl"]').click()
		await page.locator('.status-control__menu .dropdown-item').filter({hasText: 'Done'}).click()
		await completed

		// Fetch fresh state from the API to verify the backend regenerated the ticket.
		const resp = await apiContext.get(`tickets/${ticket.id}`, {
			headers: {Authorization: `Bearer ${userToken}`},
		})
		expect(resp.ok()).toBe(true)
		const refreshed = await resp.json()
		expect(refreshed.done).toBe(false)
		const newDue = new Date(refreshed.due_date).getTime()
		// addRepeatIntervalToTime: when the original due date is still in the
		// future, the backend advances it by exactly one interval (86400s here).
		// Tolerance of <5s absorbs sub-second timestamp round-tripping between
		// the JS Date → ISO string → backend time.Time → JSON response path.
		expect(newDue - originalDue.getTime()).toBeCloseTo(86_400_000, -4)
	})

	test('monthly repeat mode hides the amount field', async ({authenticatedPage: page}) => {
		const [ticket] = await TicketFactory.create(1, {id: 1, project_id: 1}, false)
		await page.goto(`/tickets/${ticket.id}`)

		await page.locator('.ticket-view .property-repeat .property-value-button').click()

		await expect(page.locator('#repeatMode')).toBeVisible()
		// Amount input is visible in the default repeat mode
		await expect(page.locator('input[placeholder*="amount" i]')).toHaveCount(1)

		await page.locator('#repeatMode').selectOption({label: 'Monthly'})

		await expect(page.locator('input[placeholder*="amount" i]')).toHaveCount(0)
	})
})
