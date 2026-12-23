import {readFile} from 'node:fs/promises'
import {test, expect} from '../../support/fixtures'
import {clickTicketAction} from '../../support/ticketDetail'
import {BucketFactory} from '../../factories/bucket'
import {ProjectFactory} from '../../factories/project'
import {TicketFactory} from '../../factories/ticket'
import {ProjectViewFactory} from '../../factories/project_view'
import {TicketBucketFactory} from '../../factories/ticket_buckets'
import {createTicketsWithPriorities, createTicketsWithSearch} from '../../support/filterTestHelpers'
import {updateUserSettings} from '../../support/updateUserSettings'

async function createSingleTicketInBucket(count = 1, attrs = {}) {
	const projects = await ProjectFactory.create(1)
	const views = await ProjectViewFactory.create(1, {
		id: 1,
		project_id: projects[0].id,
		view_kind: 3,
		bucket_configuration_mode: 1,
	})
	const buckets = await BucketFactory.create(2, {
		project_view_id: views[0].id,
	})
	const tickets = await TicketFactory.create(count, {
		project_id: projects[0].id,
		...attrs,
	})
	await TicketBucketFactory.create(1, {
		ticket_id: tickets[0].id,
		bucket_id: buckets[0].id,
		project_view_id: views[0].id,
	})
	return {
		ticket: tickets[0],
		view: views[0],
		project: projects[0],
	}
}

async function createTicketWithBuckets(buckets, count = 1) {
	const data = await TicketFactory.create(count, {
		project_id: 1,
	})
	for (const t of data) {
		await TicketBucketFactory.create(1, {
			ticket_id: t.id,
			bucket_id: buckets[0].id,
			project_view_id: buckets[0].project_view_id,
		}, false)
	}

	return data
}

test.describe('Project View Kanban', () => {
	let buckets

	test.beforeEach(async ({authenticatedPage: page}) => {
		const projects = await ProjectFactory.create(1)
		await ProjectViewFactory.create(1, {
			id: 4,
			project_id: projects[0].id,
			view_kind: 3,
			bucket_configuration_mode: 1,
		})
		buckets = await BucketFactory.create(2, {
			project_view_id: 4,
		})
	})

	test('Loads card covers only once they scroll into view', async ({authenticatedPage: page, apiContext, userToken}) => {
		const tickets = await createTicketWithBuckets(buckets, 20)
		const image = await readFile('tests/fixtures/image-blue.png')
		const coverIds: number[] = []
		for (const ticket of tickets) {
			const upload = await apiContext.put(`tickets/${ticket.id}/attachments`, {
				multipart: {
					files: {
						name: 'cover.png',
						mimeType: 'image/png',
						buffer: image,
					},
				},
				headers: {Authorization: `Bearer ${userToken}`},
			})
			expect(upload.ok()).toBe(true)
			coverIds.push((await upload.json()).success[0].id)
		}
		await TicketFactory.create(tickets.length, {
			cover_image_attachment_id: (i: number) => coverIds[i - 1],
		})

		const coverRequests = new Map<number, number>()
		page.on('request', request => {
			const url = new URL(request.url())
			const ticketId = url.pathname.match(/\/api\/v2\/tickets\/(\d+)\/attachments\/\d+\/preview$/)?.[1]
			if (ticketId && url.searchParams.get('size') === 'lg') {
				coverRequests.set(Number(ticketId), (coverRequests.get(Number(ticketId)) ?? 0) + 1)
			}
		})
		const everyCoverOnce = new Map(tickets.map(ticket => [ticket.id, 1]))

		await page.setViewportSize({
			width: 1280,
			height: 500,
		})
		await page.goto('/projects/1/4')

		const cards = page.locator('.kanban .bucket .tickets .ticket')
		await expect(cards).toHaveCount(tickets.length)
		await expect(cards.first().locator('img')).toBeVisible()
		expect(coverRequests.size).toBeGreaterThan(0)
		expect(coverRequests.size).toBeLessThan(tickets.length)

		// Jumping straight to the bottom would skip the cards in between.
		for (let i = 0; i < tickets.length; i++) {
			await cards.nth(i).scrollIntoViewIfNeeded()
			await expect(cards.nth(i).locator('img')).toBeVisible()
		}
		expect(coverRequests).toEqual(everyCoverOnce)
	})

	test('Shows all buckets with their tickets', async ({authenticatedPage: page}) => {
		const data = await createTicketWithBuckets(buckets, 10)
		await page.goto('/projects/1/4')

		await expect(page.locator('.kanban .bucket .title').filter({hasText: buckets[0].title})).toBeVisible()
		await expect(page.locator('.kanban .bucket .title').filter({hasText: buckets[1].title})).toBeVisible()
		await expect(page.locator('.kanban .bucket').first()).toContainText(data[0].title)
	})

	test('Loads more tickets into a bucket that is too short to scroll', async ({authenticatedPage: page}) => {
		const tickets = await createTicketWithBuckets(buckets, 30)
		await page.setViewportSize({
			width: 1280,
			height: 8000,
		})
		await page.goto('/projects/1/4')

		await expect(page.locator('.kanban .bucket').first().locator('.tickets .ticket')).toHaveCount(tickets.length)
	})

	test('Can add a new ticket to a bucket', async ({authenticatedPage: page}) => {
		await createTicketWithBuckets(buckets, 2)
		await page.goto('/projects/1/4')

		await page.locator('.kanban .bucket').filter({hasText: buckets[0].title}).locator('.bucket-footer .button').filter({hasText: 'Add another ticket'}).click()
		await page.locator('.kanban .bucket').filter({hasText: buckets[0].title}).locator('.bucket-footer .field .control input.input').fill('New Ticket')
		await page.locator('.kanban .bucket').filter({hasText: buckets[0].title}).locator('.bucket-footer .field .control input.input').press('Enter')

		await expect(page.locator('.kanban .bucket').first()).toContainText('New Ticket')
	})

	test('Can create a new bucket', async ({authenticatedPage: page}) => {
		await page.goto('/projects/1/4')

		await page.locator('.kanban .bucket.new-bucket .button').click()
		await page.locator('.kanban .bucket.new-bucket input.input').fill('New Bucket')
		await page.locator('.kanban .bucket.new-bucket input.input').press('Enter')

		await expect(page.locator('.kanban .bucket .title').filter({hasText: 'New Bucket'})).toBeVisible()
	})

	test('Can set a bucket limit', async ({authenticatedPage: page}) => {
		await page.goto('/projects/1/4')

		const bucketDropdown = page.locator('.kanban .bucket .bucket-header .dropdown.options').first()
		await bucketDropdown.locator('.dropdown-trigger').click()
		await bucketDropdown.locator('.dropdown-menu .dropdown-item').filter({hasText: 'Limit: Not Set'}).click()
		await bucketDropdown.locator('.dropdown-menu .field input.input').fill('3')
		await bucketDropdown.locator('.dropdown-menu .field .control .button').click()

		// Wait for the limit to be saved - the dropdown closes and limit is shown
		await expect(page.locator('.global-notification')).toContainText('Success')
		await expect(page.locator('.kanban .bucket .bucket-header span.limit').first()).toBeVisible()
		await expect(page.locator('.kanban .bucket .bucket-header span.limit').first()).toContainText('/3')
	})

	test('Can rename a bucket', async ({authenticatedPage: page}) => {
		await page.goto('/projects/1/4')

		const titleElement = page.locator('.kanban .bucket .bucket-header .title').first()
		await titleElement.click()
		await titleElement.fill('New Bucket Title')
		await titleElement.press('Enter')
		await expect(titleElement).toContainText('New Bucket Title')
	})

	test('Can delete a bucket', async ({authenticatedPage: page}) => {
		await page.goto('/projects/1/4')

		await page.locator('.kanban .bucket .bucket-header .dropdown.options .dropdown-trigger').first().click()
		await page.locator('.kanban .bucket .bucket-header .dropdown.options .dropdown-menu .dropdown-item').filter({hasText: 'Delete'}).click()
		await expect(page.locator('dialog[open] .modal-content .modal-header')).toContainText('Delete the bucket')
		await page.locator('dialog[open] .modal-content .actions .button').filter({hasText: 'Do it!'}).click()

		await expect(page.locator('.kanban .bucket .title').filter({hasText: buckets[0].title})).not.toBeVisible()
		await expect(page.locator('.kanban .bucket .title').filter({hasText: buckets[1].title})).toBeVisible()
	})

	test('Can drag tickets around', async ({authenticatedPage: page}) => {
		const tickets = await createTicketWithBuckets(buckets, 2)
		await page.goto('/projects/1/4')

		await page.waitForLoadState('networkidle')
		const sourceTicket = page.locator('.kanban .bucket .tickets .ticket').filter({hasText: tickets[0].title}).first()
		const targetBucket = page.locator('.kanban .bucket:nth-child(2) .tickets')
		// Sortable starts a native drag only after pointer moves, and a single-step dragTo never begins one.
		const sourceBox = (await sourceTicket.boundingBox())!
		const targetBox = (await targetBucket.boundingBox())!
		await page.mouse.move(sourceBox.x + sourceBox.width / 2, sourceBox.y + sourceBox.height / 2)
		await page.mouse.down()
		await page.mouse.move(sourceBox.x + 10, sourceBox.y + 10, {steps: 5})
		await page.waitForTimeout(300)
		await page.mouse.move(targetBox.x + targetBox.width / 2, targetBox.y + targetBox.height / 2, {steps: 20})
		await page.mouse.up()

		await expect(page.locator('.kanban .bucket:nth-child(2) .tickets')).toContainText(tickets[0].title)
		await expect(page.locator('.kanban .bucket:nth-child(1) .tickets')).not.toContainText(tickets[0].title)
		await page.reload()
		await expect(page.locator('.kanban .bucket:nth-child(2) .tickets')).toContainText(tickets[0].title)
	})

	test('Hides when a card was last changed by default', async ({authenticatedPage: page}) => {
		const [ticket] = await TicketFactory.create(1, {project_id: 1})
		await TicketBucketFactory.create(1, {
			ticket_id: ticket.id,
			bucket_id: buckets[0].id,
			project_view_id: buckets[0].project_view_id,
		}, false)
		await page.goto('/projects/1/4')

		const card = page.locator('.kanban .ticket').filter({hasText: ticket.title})
		await expect(card).toBeVisible()
		await expect(card.locator('.updated')).toHaveCount(0)
	})

	test('Shows when a card was last changed when the setting is enabled', async ({authenticatedPage: page, apiContext, userToken}) => {
		await updateUserSettings(apiContext, userToken, {
			frontend_settings: {
				show_kanban_card_updated: true,
			},
		})
		const day = 86_400_000
		const [ticket] = await TicketFactory.create(1, {
			project_id: 1,
			created: new Date(Date.now() - 10 * day).toISOString(),
			updated: new Date(Date.now() - 2 * day).toISOString(),
		})
		await TicketBucketFactory.create(1, {
			ticket_id: ticket.id,
			bucket_id: buckets[0].id,
			project_view_id: buckets[0].project_view_id,
		}, false)
		await page.goto('/projects/1/4')

		const updated = page.locator('.kanban .ticket').filter({hasText: ticket.title}).locator('.updated')
		await expect(updated).toContainText('2 days ago')

		await updated.hover()
		const tooltip = page.locator('.v-popper__popper.is-multiline')
		await expect(tooltip).toContainText('Updated')
		await expect(tooltip).toContainText('Created')
	})

	test('Expands a collapsed bucket while dragging a ticket over it', async ({authenticatedPage: page}) => {
		const tickets = await createTicketWithBuckets(buckets)
		await page.goto('/projects/1/4')

		const targetBucket = page.locator(`.kanban .bucket[data-bucket-id="${buckets[1].id}"]`)
		await targetBucket.locator('.bucket-header .dropdown.options .dropdown-trigger').click()
		await targetBucket.locator('.bucket-header .dropdown-item').filter({hasText: 'Collapse'}).click()
		await expect(targetBucket).toHaveClass(/is-collapsed/)

		await page.locator('.kanban .bucket .tickets .ticket').filter({hasText: tickets[0].title}).first().hover()
		await page.mouse.down()
		const headerBox = await targetBucket.locator('.bucket-header').boundingBox()
		await page.mouse.move(headerBox!.x + headerBox!.width / 2, headerBox!.y + headerBox!.height / 2, {steps: 10})
		await expect(targetBucket).not.toHaveClass(/is-collapsed/)

		const targetBox = await targetBucket.locator('.tickets').boundingBox()
		await page.mouse.move(targetBox!.x + targetBox!.width / 2, targetBox!.y + 10, {steps: 10})
		await page.mouse.up()

		await expect(targetBucket.locator('.tickets')).toContainText(tickets[0].title)
		await page.reload()
		await expect(page.locator('.kanban .bucket:nth-child(2) .tickets')).toContainText(tickets[0].title)
	})

	test('Scrolls the board while dragging a ticket to a bucket off screen', async ({authenticatedPage: page}) => {
		const moreBuckets = await BucketFactory.create(6, {
			id: (i: number) => buckets.length + i,
			project_view_id: 4,
		}, false)
		const lastBucket = moreBuckets[moreBuckets.length - 1]
		const tickets = await createTicketWithBuckets(buckets)
		await page.goto('/projects/1/4')

		const board = page.locator('.kanban')
		const boardBox = await board.boundingBox()
		const nearRightEdge = {x: boardBox!.x + boardBox!.width - 60, y: boardBox!.y + boardBox!.height / 2}

		await page.locator('.kanban .bucket .tickets .ticket').filter({hasText: tickets[0].title}).first().hover()
		await page.mouse.down()
		await page.mouse.move(nearRightEdge.x, nearRightEdge.y, {steps: 20})
		await expect.poll(async () => {
			// Native drag only fires dragover while the pointer moves.
			await page.mouse.move(nearRightEdge.x + 1, nearRightEdge.y)
			await page.mouse.move(nearRightEdge.x, nearRightEdge.y)
			return board.evaluate(el => el.scrollLeft + el.clientWidth >= el.scrollWidth - 1)
		}, {timeout: 10000}).toBe(true)

		const lastBucketTickets = page.locator(`.kanban .bucket[data-bucket-id="${lastBucket.id}"] .tickets`)
		const targetBox = await lastBucketTickets.boundingBox()
		await page.mouse.move(targetBox!.x + targetBox!.width / 2, targetBox!.y + 10, {steps: 10})
		await page.mouse.up()

		await expect(lastBucketTickets).toContainText(tickets[0].title)
		await page.reload()
		await expect(page.locator(`.kanban .bucket[data-bucket-id="${lastBucket.id}"] .tickets`)).toContainText(tickets[0].title)
	})

	test('Recurring ticket dropped on done bucket moves back to the default bucket', async ({authenticatedPage: page}) => {
		// Reproduces https://github.com/go-vikunja/vikunja/issues/2618
		const projects = await ProjectFactory.create(1)
		await ProjectViewFactory.create(1, {
			id: 10,
			project_id: projects[0].id,
			view_kind: 3,
			bucket_configuration_mode: 1,
			done_bucket_id: 2,
		})
		const localBuckets = await BucketFactory.create(2, {
			id: '{increment}',
			project_view_id: 10,
		})

		const tomorrow = new Date()
		tomorrow.setDate(tomorrow.getDate() + 1)
		const tickets = await TicketFactory.create(1, {
			id: 100,
			project_id: projects[0].id,
			title: 'Recurring Ticket',
			repeat_after: 604800,
			repeat_mode: 2,
			due_date: tomorrow.toISOString(),
		})
		await TicketBucketFactory.create(1, {
			ticket_id: tickets[0].id,
			bucket_id: localBuckets[0].id,
			project_view_id: 10,
		})

		await page.goto(`/projects/${projects[0].id}/10`)

		const sourceTicket = page.locator('.kanban .bucket .tickets .ticket').filter({hasText: tickets[0].title}).first()
		const doneBucket = page.locator('.kanban .bucket:nth-child(2) .tickets')
		await sourceTicket.dragTo(doneBucket)

		// After the drop, the backend's recurrence redirect must be honored in the UI:
		// the card appears back in the first (default/backlog) bucket with no refresh.
		await expect(page.locator('.kanban .bucket:nth-child(1) .tickets')).toContainText(tickets[0].title)
		await expect(page.locator('.kanban .bucket:nth-child(2) .tickets')).not.toContainText(tickets[0].title)
	})

	test('Should navigate to the ticket when the ticket card is clicked', async ({authenticatedPage: page}) => {
		const tickets = await createTicketWithBuckets(buckets, 5)
		await page.goto('/projects/1/4')

		await expect(page.locator('.kanban .bucket .tickets .ticket').filter({hasText: tickets[0].title})).toBeVisible()
		await page.locator('.kanban .bucket .tickets .ticket').filter({hasText: tickets[0].title}).click()

		await expect(page).toHaveURL(new RegExp(`/projects/${tickets[0].project_id}/tickets/${tickets[0].index}`), {timeout: 1000})
	})

	test('Should mark a ticket done when ctrl-clicking its card', async ({authenticatedPage: page, apiContext, userToken}) => {
		const [ticket] = await createTicketWithBuckets(buckets, 1)
		await page.goto('/projects/1/4')

		const card = page.locator('.kanban .bucket .tickets .ticket').filter({hasText: ticket.title}).first()
		await expect(card).toBeVisible()

		const update = page.waitForResponse(r =>
			new URL(r.url()).pathname.endsWith(`/tickets/${ticket.id}`) && r.request().method() === 'PATCH',
		)
		// The title link stops ctrl-click propagation, so click the card body.
		await card.locator('.ticket-id').click({modifiers: ['ControlOrMeta']})
		expect((await update).ok()).toBeTruthy()

		// Done cards keep a subtle state instead of the old done tag.
		await expect(card).toHaveClass(/is-done/)
		await expect(page).toHaveURL(/\/projects\/1\/4/)

		const stored = await apiContext.get(`tickets/${ticket.id}`, {
			headers: {Authorization: `Bearer ${userToken}`},
		})
		expect(stored.ok()).toBe(true)
		expect((await stored.json()).done).toBe(true)
	})

	test('Marks a ticket done and moves its card into the done bucket', async ({authenticatedPage: page, apiContext, userToken}) => {
		const headers = {Authorization: `Bearer ${userToken}`}
		const [project] = await ProjectFactory.create(1)
		const [view] = await ProjectViewFactory.create(1, {
			id: 20,
			project_id: project.id,
			view_kind: 3,
			bucket_configuration_mode: 1,
			done_bucket_id: 2,
		})
		const localBuckets = await BucketFactory.create(2, {
			id: '{increment}',
			project_view_id: view.id,
		})
		const [ticket] = await TicketFactory.create(1, {
			id: 100,
			project_id: project.id,
			title: 'Ctrl click to done',
			done: false,
		})
		await TicketBucketFactory.create(1, {
			ticket_id: ticket.id,
			bucket_id: localBuckets[0].id,
			project_view_id: view.id,
		})

		await page.goto(`/projects/${project.id}/${view.id}`)

		const sourceBucket = page.locator('.kanban .bucket:nth-child(1) .tickets')
		const doneBucket = page.locator('.kanban .bucket:nth-child(2) .tickets')
		const card = page.locator('.kanban .bucket .tickets .ticket').filter({hasText: ticket.title}).first()
		await expect(card).toBeVisible()
		await expect(sourceBucket).toContainText(ticket.title)

		const update = page.waitForResponse(r =>
			new URL(r.url()).pathname.endsWith(`/tickets/${ticket.id}`) && r.request().method() === 'PATCH',
		)
		// The title link stops ctrl-click propagation, so click the card body.
		await card.locator('.ticket-id').click({modifiers: ['ControlOrMeta']})
		expect((await update).ok()).toBeTruthy()

		await expect(doneBucket).toContainText(ticket.title)
		await expect(sourceBucket).not.toContainText(ticket.title)

		await page.reload()
		await expect(doneBucket).toContainText(ticket.title)
		await expect(sourceBucket).not.toContainText(ticket.title)

		const stored = await apiContext.get(`tickets/${ticket.id}`, {headers})
		expect(stored.ok()).toBe(true)
		expect((await stored.json()).done).toBe(true)

		const board = await apiContext.get(`/api/v2/projects/${project.id}/views/${view.id}/buckets/tickets`, {headers})
		expect(board.ok()).toBeTruthy()
		const holdingBucket = (await board.json()).items
			.find(bucket => (bucket.tickets ?? []).some(item => item.id === ticket.id))
		expect(holdingBucket?.id).toBe(localBuckets[1].id)
	})

	test('Should remove a ticket from the kanban board when moving it to another project', async ({authenticatedPage: page}) => {
		const projects = await ProjectFactory.create(2)
		const views = await ProjectViewFactory.create(2, {
			project_id: '{increment}',
			view_kind: 3,
			bucket_configuration_mode: 1,
		})
		await BucketFactory.create(2)
		const tickets = await TicketFactory.create(5, {
			id: '{increment}',
			project_id: 1,
		})
		await TicketBucketFactory.create(5, {
			project_view_id: 1,
		})
		const ticket = tickets[0]
		await page.goto('/projects/1/' + views[0].id)

		await expect(page.locator('.kanban .bucket .tickets .ticket').filter({hasText: ticket.title})).toBeVisible()
		await page.locator('.kanban .bucket .tickets .ticket').filter({hasText: ticket.title}).click()

		await clickTicketAction(page, 'Move')
		const multiselectInput = page.locator('.ticket-view .content.details .field .multiselect.control .input-wrapper input')
		await expect(multiselectInput).toBeVisible({timeout: 5000})
		await multiselectInput.click()
		await multiselectInput.pressSequentially(projects[1].title)
		// Wait for search results to appear before clicking
		const searchResults = page.locator('.ticket-view .content.details .field .multiselect.control .search-results')
		await searchResults.waitFor({state: 'visible'})
		await searchResults.locator('> *').first().click()

		await expect(page.locator('.global-notification')).toContainText('Success', {timeout: 1000})
		await page.goBack()
		const bucketCount = await page.locator('.kanban .bucket').count()
		for (let i = 0; i < bucketCount; i++) {
			await expect(page.locator('.kanban .bucket').nth(i)).not.toContainText(ticket.title)
		}
	})

	test('Shows a button to filter the kanban board', async ({authenticatedPage: page}) => {
		await page.goto('/projects/1/4')

		// The display popup renders its own buttons into the same container.
		await expect(page.locator('.project-kanban .filter-container .filter-pill__button')).toBeVisible()
	})

	test('Should remove a ticket from the board when deleting it', async ({
		authenticatedPage: page,
		apiContext,
		userToken,
	}) => {
		const {ticket, view} = await createSingleTicketInBucket(5)
		await page.goto(`/projects/1/${view.id}`)

		await expect(page.locator('.kanban .bucket .tickets .ticket').filter({hasText: ticket.title})).toBeVisible()
		await page.locator('.kanban .bucket .tickets .ticket').filter({hasText: ticket.title}).click()
		await clickTicketAction(page, 'Delete')

		await expect(page.locator('.global-notification')).toContainText('The ticket has been moved to the trash.')

		await page.goBack()
		const bucketCount = await page.locator('.kanban .bucket').count()
		for (let i = 0; i < bucketCount; i++) {
			await expect(page.locator('.kanban .bucket').nth(i)).not.toContainText(ticket.title)
		}

		const stored = await apiContext.get(`tickets/${ticket.id}`, {headers: {Authorization: `Bearer ${userToken}`}})
		expect(stored.status()).toBe(404)
		expect((await stored.json()).code).toBe(4040)
	})

	test('Undo after deleting a ticket puts its card back on the board', async ({
		authenticatedPage: page,
		apiContext,
		userToken,
	}) => {
		const {ticket, view} = await createSingleTicketInBucket()
		await page.goto(`/projects/1/${view.id}`)

		const card = page.locator('.kanban .bucket .tickets .ticket').filter({hasText: ticket.title})
		await card.click()
		await clickTicketAction(page, 'Delete')
		await expect(page).toHaveURL(new RegExp(`/projects/1/${view.id}$`))
		await expect(page.locator('.kanban .bucket:nth-child(1) .tickets')).toBeVisible()
		await expect(card).toHaveCount(0)

		const toast = page.locator('.global-notification').filter({hasText: 'moved to the trash'})
		await toast.getByRole('button', {name: 'Undo'}).click()

		await expect(page.locator('.kanban .bucket:nth-child(1) .tickets')).toContainText(ticket.title)
		const stored = await apiContext.get(`tickets/${ticket.id}`, {headers: {Authorization: `Bearer ${userToken}`}})
		expect(stored.status()).toBe(200)
	})

	test('Should show a ticket description icon if the ticket has a description', async ({authenticatedPage: page}) => {
		const {ticket, view} = await createSingleTicketInBucket(1, {
			description: 'Lorem Ipsum',
		})
		const loadTicketsPromise = page.waitForResponse(response =>
			response.url().includes('/projects/1/views/') && response.url().includes('/tickets'),
		)

		await page.goto(`/projects/${ticket.project_id}/${view.id}`)
		await loadTicketsPromise

		await expect(page.locator('.bucket .tickets .ticket .footer .icon svg')).toBeVisible()
	})

	test('Should not show a ticket description icon if the ticket has an empty description', async ({authenticatedPage: page}) => {
		const {ticket, view} = await createSingleTicketInBucket(1, {
			description: '',
		})
		const loadTicketsPromise = page.waitForResponse(response =>
			response.url().includes('/projects/1/views/') && response.url().includes('/tickets'),
		)

		await page.goto(`/projects/${ticket.project_id}/${view.id}`)
		await loadTicketsPromise

		await expect(page.locator('.bucket .tickets .ticket .footer .icon svg')).not.toBeVisible()
	})

	test('Should not show a ticket description icon if the ticket has a description containing only an empty p tag', async ({authenticatedPage: page}) => {
		const {ticket, view} = await createSingleTicketInBucket(1, {
			description: '<p></p>',
		})
		const loadTicketsPromise = page.waitForResponse(response =>
			response.url().includes('/projects/1/views/') && response.url().includes('/tickets'),
		)

		await page.goto(`/projects/${ticket.project_id}/${view.id}`)
		await loadTicketsPromise

		await expect(page.locator('.bucket .tickets .ticket .footer .icon svg')).not.toBeVisible()
	})

	test('Should respect filter query parameter from URL', async ({authenticatedPage: page}) => {
		// Create buckets first
		const projects = await ProjectFactory.create(1)
		const views = await ProjectViewFactory.create(1, {
			id: 4,
			project_id: 1,
			view_kind: 3,
			bucket_configuration_mode: 1,
		})
		const buckets = await BucketFactory.create(2, {
			project_view_id: 4,
		})

		const {highPriorityTickets, lowPriorityTickets} = await createTicketsWithPriorities(buckets)

		await page.goto('/projects/1/4?filter=priority%20>=%204')

		await expect(page).toHaveURL(/filter=priority/)

		// Wait for tickets to load and verify high priority tickets are visible
		await expect(page.locator('.kanban')).toContainText(highPriorityTickets[0].title, {timeout: 10000})
		await expect(page.locator('.kanban')).toContainText(highPriorityTickets[1].title)

		// Verify low priority tickets are not visible
		await expect(page.locator('.kanban')).not.toContainText(lowPriorityTickets[0].title)
		await expect(page.locator('.kanban')).not.toContainText(lowPriorityTickets[1].title)
	})

	test('Should respect search query parameter from URL', async ({authenticatedPage: page}) => {
		// Create buckets first
		const projects = await ProjectFactory.create(1)
		const views = await ProjectViewFactory.create(1, {
			id: 4,
			project_id: 1,
			view_kind: 3,
			bucket_configuration_mode: 1,
		})
		const buckets = await BucketFactory.create(2, {
			project_view_id: 4,
		})

		const {searchableTicket} = await createTicketsWithSearch(buckets)

		await page.goto('/projects/1/4?s=meeting')

		await expect(page).toHaveURL(/s=meeting/)

		// Wait for search results to load and verify searchable ticket is visible
		await expect(page.locator('.kanban')).toContainText(searchableTicket.title, {timeout: 10000})

		await expect(page.locator('.kanban .ticket')).toHaveCount(1)
	})

	test('Should not show ticket count by default when bucket has no limit', async ({authenticatedPage: page}) => {
		await createTicketWithBuckets(buckets, 5)
		await page.goto('/projects/1/4')

		// Wait for buckets to load
		await expect(page.locator('.kanban .bucket .title').filter({hasText: buckets[0].title})).toBeVisible()

		// Verify the ticket count span is not visible when no limit is set
		await expect(page.locator('.kanban .bucket .bucket-header span.limit').first()).not.toBeVisible()
	})

	test('Should show ticket count when alwaysShowBucketTicketCount setting is enabled', async ({authenticatedPage: page, apiContext, userToken}) => {
		await createTicketWithBuckets(buckets, 5)

		// Enable the alwaysShowBucketTicketCount setting
		await updateUserSettings(apiContext, userToken, {
			frontend_settings: {
				always_show_bucket_ticket_count: true,
			},
		})

		await page.goto('/projects/1/4')

		// Wait for buckets to load
		await expect(page.locator('.kanban .bucket .title').filter({hasText: buckets[0].title})).toBeVisible()

		// Verify the ticket count is shown (without limit, just the count)
		const limitSpan = page.locator('.kanban .bucket .bucket-header span.limit').first()
		await expect(limitSpan).toBeVisible()
		// Should show just the count (5) without a limit
		await expect(limitSpan).toContainText('5')
		// Should not contain a slash (no limit set)
		await expect(limitSpan).not.toContainText('/')
	})

	test('Should show count/limit format when bucket has a limit set', async ({authenticatedPage: page}) => {
		// Create tickets in the bucket
		await createTicketWithBuckets(buckets, 2)
		await page.goto('/projects/1/4')

		// Set a bucket limit
		const bucketDropdown = page.locator('.kanban .bucket .bucket-header .dropdown.options').first()
		await bucketDropdown.locator('.dropdown-trigger').click()
		await bucketDropdown.locator('.dropdown-menu .dropdown-item').filter({hasText: 'Limit: Not Set'}).click()
		await bucketDropdown.locator('.dropdown-menu .field input.input').fill('10')
		await bucketDropdown.locator('.dropdown-menu .field .control .button').click()

		// Wait for the limit to be saved
		await expect(page.locator('.global-notification')).toContainText('Success')

		// Verify the count/limit format is shown (2/10)
		const limitSpan = page.locator('.kanban .bucket .bucket-header span.limit').first()
		await expect(limitSpan).toBeVisible()
		await expect(limitSpan).toContainText('2/10')
	})

	test('Should mark overdue cards with an icon, not only by color', async ({authenticatedPage: page}) => {
		const [ticket] = await TicketFactory.create(1, {
			project_id: 1,
			due_date: new Date(Date.now() - 3 * 86_400_000).toISOString(),
		})
		await TicketBucketFactory.create(1, {
			ticket_id: ticket.id,
			bucket_id: buckets[0].id,
			project_view_id: buckets[0].project_view_id,
		})
		await page.goto('/projects/1/4')

		const dueDate = page.locator('.kanban .kanban-card').filter({hasText: ticket.title}).locator('.due-date')
		await expect(dueDate.locator('.overdue-indicator svg')).toBeVisible()
		await expect(dueDate.locator('.overdue-indicator')).toContainText('Overdue')
	})

	test('Should mark a full bucket with an icon, not only by color', async ({authenticatedPage: page}) => {
		await createTicketWithBuckets(buckets, 2)
		await page.goto('/projects/1/4')

		const bucketDropdown = page.locator('.kanban .bucket .bucket-header .dropdown.options').first()
		await bucketDropdown.locator('.dropdown-trigger').click()
		await bucketDropdown.locator('.dropdown-menu .dropdown-item').filter({hasText: 'Limit: Not Set'}).click()
		await bucketDropdown.locator('.dropdown-menu .field input.input').fill('2')
		await bucketDropdown.locator('.dropdown-menu .field .control .button').click()
		await expect(page.locator('.global-notification')).toContainText('Success')

		const limitSpan = page.locator('.kanban .bucket .bucket-header span.limit').first()
		await expect(limitSpan).toContainText('2/2')
		await expect(limitSpan.locator('svg')).toBeVisible()
		await expect(limitSpan).toContainText('Limit reached')
	})
})
