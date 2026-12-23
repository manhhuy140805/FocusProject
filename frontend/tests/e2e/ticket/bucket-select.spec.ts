import {test, expect} from '../../support/fixtures'
import {BucketFactory} from '../../factories/bucket'
import {ProjectFactory} from '../../factories/project'
import {TicketFactory} from '../../factories/ticket'
import {ProjectViewFactory} from '../../factories/project_view'
import {TicketBucketFactory} from '../../factories/ticket_buckets'
import {TicketRelationFactory} from '../../factories/ticket_relation'
import {TicketAssigneeFactory} from '../../factories/ticket_assignee'
import {UserFactory} from '../../factories/user'

async function createKanbanTicketInBucket(bucketCount = 2) {
	const projects = await ProjectFactory.create(1)
	const views = await ProjectViewFactory.create(1, {
		id: 1,
		project_id: projects[0].id,
		view_kind: 3,
		bucket_configuration_mode: 1,
	})
	const buckets = await BucketFactory.create(bucketCount, {
		project_view_id: views[0].id,
	})
	const tickets = await TicketFactory.create(1, {
		project_id: projects[0].id,
	})
	await TicketBucketFactory.create(1, {
		ticket_id: tickets[0].id,
		bucket_id: buckets[0].id,
		project_view_id: views[0].id,
	})
	return {
		project: projects[0],
		view: views[0],
		buckets,
		ticket: tickets[0],
	}
}

test.describe('Ticket Bucket Select', () => {
	test('Shows the current bucket name when opening a ticket from a kanban view', async ({authenticatedPage: page}) => {
		const {project, view, buckets, ticket} = await createKanbanTicketInBucket()

		await page.goto(`/projects/${project.id}/${view.id}`)
		await expect(page.locator('.kanban .bucket .tickets .ticket').filter({hasText: ticket.title})).toBeVisible()
		await page.locator('.kanban .bucket .tickets .ticket').filter({hasText: ticket.title}).click()
		await expect(page).toHaveURL(new RegExp(`/projects/${ticket.project_id}/tickets/${ticket.index}`))

		await expect(page.locator('.ticket-view .subtitle')).toContainText(buckets[0].title)
	})

	test('Can change the bucket from the ticket detail view', async ({authenticatedPage: page}) => {
		const {project, view, buckets, ticket} = await createKanbanTicketInBucket()

		await page.goto(`/projects/${project.id}/${view.id}`)
		await expect(page.locator('.kanban .bucket .tickets .ticket').filter({hasText: ticket.title})).toBeVisible()
		await page.locator('.kanban .bucket .tickets .ticket').filter({hasText: ticket.title}).click()
		await expect(page).toHaveURL(new RegExp(`/projects/${ticket.project_id}/tickets/${ticket.index}`))

		// Click the bucket name to open the dropdown
		await page.locator('.ticket-view .subtitle .bucket-name').click()
		// Select the other bucket
		await page.locator('.ticket-view .subtitle .dropdown-item').filter({hasText: buckets[1].title}).click()

		await expect(page.locator('.global-notification')).toContainText('Success')
		await expect(page.locator('.ticket-view .subtitle')).toContainText(buckets[1].title)
	})

	test('Does not show the bucket selector when project has no kanban view', async ({authenticatedPage: page}) => {
		// Truncate leftover data from previous tests
		await BucketFactory.truncate()
		await TicketBucketFactory.truncate()
		await TicketRelationFactory.truncate()

		const projects = await ProjectFactory.create(1)
		// Only create a list view, no kanban view
		const views = await ProjectViewFactory.create(1, {
			id: 1,
			project_id: projects[0].id,
			view_kind: 0,
		})
		const tickets = await TicketFactory.create(1, {
			project_id: projects[0].id,
		})

		await page.goto(`/projects/${projects[0].id}/${views[0].id}`)
		await page.locator('.tickets .ticket').filter({hasText: tickets[0].title}).click()
		await expect(page).toHaveURL(new RegExp(`/projects/${tickets[0].project_id}/tickets/${tickets[0].index}`))

		await expect(page.locator('.ticket-view .subtitle .bucket-name')).not.toBeVisible()
	})

	test.describe('Multiple kanban views', () => {
		async function createTicketWithMultipleKanbanViews() {
			// Truncate leftover ticket relations from previous tests
			await TicketRelationFactory.truncate()

			const projects = await ProjectFactory.create(1)
			const listView = (await ProjectViewFactory.create(1, {
				id: 1,
				project_id: projects[0].id,
				view_kind: 0,
			}))[0]
			const kanbanView1 = (await ProjectViewFactory.create(1, {
				id: 2,
				project_id: projects[0].id,
				view_kind: 3,
				bucket_configuration_mode: 1,
			}, false))[0]
			const kanbanView2 = (await ProjectViewFactory.create(1, {
				id: 3,
				project_id: projects[0].id,
				view_kind: 3,
				bucket_configuration_mode: 1,
			}, false))[0]
			const bucketsView1 = await BucketFactory.create(2, {
				project_view_id: kanbanView1.id,
			})
			const bucketsView2 = await BucketFactory.create(2, {
				id: (i: number) => i + 2,
				project_view_id: kanbanView2.id,
			}, false)
			const tickets = await TicketFactory.create(1, {
				project_id: projects[0].id,
			})
			await TicketBucketFactory.create(1, {
				ticket_id: tickets[0].id,
				bucket_id: bucketsView1[0].id,
				project_view_id: kanbanView1.id,
			})
			await TicketBucketFactory.create(1, {
				ticket_id: tickets[0].id,
				bucket_id: bucketsView2[0].id,
				project_view_id: kanbanView2.id,
			}, false)
			return {
				project: projects[0],
				listView,
				kanbanView1,
				kanbanView2,
				bucketsView1,
				bucketsView2,
				ticket: tickets[0],
			}
		}

		test('Does not show the bucket selector when opening a ticket from the list view', async ({authenticatedPage: page}) => {
			const {project, listView, ticket} = await createTicketWithMultipleKanbanViews()

			await page.goto(`/projects/${project.id}/${listView.id}`)
			await page.locator('.tickets .ticket').filter({hasText: ticket.title}).click()
			await expect(page).toHaveURL(new RegExp(`/projects/${ticket.project_id}/tickets/${ticket.index}`))

			await expect(page.locator('.ticket-view .subtitle .bucket-name')).not.toBeVisible()
		})

		test('Shows the correct buckets when opening a ticket from the first kanban view', async ({authenticatedPage: page}) => {
			const {project, kanbanView1, bucketsView1, ticket} = await createTicketWithMultipleKanbanViews()

			await page.goto(`/projects/${project.id}/${kanbanView1.id}`)
			await expect(page.locator('.kanban .bucket .tickets .ticket').filter({hasText: ticket.title})).toBeVisible()
			await page.locator('.kanban .bucket .tickets .ticket').filter({hasText: ticket.title}).click()
			await expect(page).toHaveURL(new RegExp(`/projects/${ticket.project_id}/tickets/${ticket.index}`))

			await expect(page.locator('.ticket-view .subtitle')).toContainText(bucketsView1[0].title)
			await page.locator('.ticket-view .subtitle .bucket-name').click()
			await expect(page.locator('.ticket-view .subtitle .dropdown-item')).toHaveCount(bucketsView1.length)
			for (const bucket of bucketsView1) {
				await expect(page.locator('.ticket-view .subtitle .dropdown-item').filter({hasText: bucket.title})).toBeVisible()
			}
		})

		test('Shows the correct buckets when opening a ticket from the second kanban view', async ({authenticatedPage: page}) => {
			const {project, kanbanView2, bucketsView2, ticket} = await createTicketWithMultipleKanbanViews()

			await page.goto(`/projects/${project.id}/${kanbanView2.id}`)
			await expect(page.locator('.kanban .bucket .tickets .ticket').filter({hasText: ticket.title})).toBeVisible()
			await page.locator('.kanban .bucket .tickets .ticket').filter({hasText: ticket.title}).click()
			await expect(page).toHaveURL(new RegExp(`/projects/${ticket.project_id}/tickets/${ticket.index}`))

			await expect(page.locator('.ticket-view .subtitle')).toContainText(bucketsView2[0].title)
			await page.locator('.ticket-view .subtitle .bucket-name').click()
			await expect(page.locator('.ticket-view .subtitle .dropdown-item')).toHaveCount(bucketsView2.length)
			for (const bucket of bucketsView2) {
				await expect(page.locator('.ticket-view .subtitle .dropdown-item').filter({hasText: bucket.title})).toBeVisible()
			}
		})
	})

	test('Closes the dropdown after changing the bucket', async ({authenticatedPage: page}) => {
		const {project, view, buckets, ticket} = await createKanbanTicketInBucket()

		await page.goto(`/projects/${project.id}/${view.id}`)
		await expect(page.locator('.kanban .bucket .tickets .ticket').filter({hasText: ticket.title})).toBeVisible()
		await page.locator('.kanban .bucket .tickets .ticket').filter({hasText: ticket.title}).click()
		await expect(page).toHaveURL(new RegExp(`/projects/${ticket.project_id}/tickets/${ticket.index}`))

		await page.locator('.ticket-view .subtitle .bucket-name').click()
		const dropdownMenu = page.locator('.ticket-view .subtitle .dropdown-menu')
		await expect(dropdownMenu).toBeVisible()

		await page.locator('.ticket-view .subtitle .dropdown-item').filter({hasText: buckets[1].title}).click()

		await expect(dropdownMenu).toBeHidden()
	})

	test('Renders the bucket dropdown above the remove assignee buttons', async ({authenticatedPage: page}) => {
		// On mobile the assignees row sits below the ticket content, past the dropdown's
		// natural height for a few buckets. Enough buckets cap the menu to the remaining
		// viewport height so it reaches over the row.
		await page.setViewportSize({width: 390, height: 1400})
		const {project, view, ticket} = await createKanbanTicketInBucket(40)
		// Start at 100 to keep the fixture's logged-in user (ID 1).
		const users = await UserFactory.create(12, {
			id: (i: number) => 100 + i,
		}, false)
		await TicketAssigneeFactory.create(users.length, {
			ticket_id: ticket.id,
			user_id: (i: number) => users[i - 1].id,
		})

		await page.goto(`/projects/${project.id}/${view.id}`)
		await expect(page.locator('.kanban .bucket .tickets .ticket').filter({hasText: ticket.title})).toBeVisible()
		await page.locator('.kanban .bucket .tickets .ticket').filter({hasText: ticket.title}).click()
		await expect(page).toHaveURL(new RegExp(`/projects/${ticket.project_id}/tickets/${ticket.index}`))

		const removeButtons = page.locator('.ticket-view .property-assignees .remove-assignee')
		await expect(removeButtons).toHaveCount(users.length)

		await page.locator('.ticket-view .subtitle .bucket-name').click()
		const dropdownMenu = page.locator('.ticket-view .subtitle .dropdown-menu')
		await expect(dropdownMenu).toBeVisible()

		const menuBox = (await dropdownMenu.boundingBox())!
		const covered: {x: number, y: number}[] = []
		for (const button of await removeButtons.all()) {
			const box = (await button.boundingBox())!
			const x = box.x + box.width / 2
			const y = box.y + box.height / 2
			if (x > menuBox.x && x < menuBox.x + menuBox.width
				&& y > menuBox.y && y < menuBox.y + menuBox.height) {
				covered.push({x, y})
			}
		}

		// Guard the assumption above: without an overlap the stacking check below
		// would pass without testing anything.
		expect(covered.length).toBeGreaterThan(0)

		for (const point of covered) {
			const dropdownIsOnTop = await page.evaluate(
				({x, y}) => document.elementFromPoint(x, y)?.closest('.dropdown-menu') !== null,
				point,
			)
			expect(dropdownIsOnTop).toBe(true)
		}
	})

	test('Keeps action buttons visible after changing the bucket', async ({authenticatedPage: page}) => {
		const {project, view, buckets, ticket} = await createKanbanTicketInBucket()

		await page.goto(`/projects/${project.id}/${view.id}`)
		await expect(page.locator('.kanban .bucket .tickets .ticket').filter({hasText: ticket.title})).toBeVisible()
		await page.locator('.kanban .bucket .tickets .ticket').filter({hasText: ticket.title}).click()
		await expect(page).toHaveURL(new RegExp(`/projects/${ticket.project_id}/tickets/${ticket.index}`))

		// Change the bucket
		await page.locator('.ticket-view .subtitle .bucket-name').click()
		await page.locator('.ticket-view .subtitle .dropdown-item').filter({hasText: buckets[1].title}).click()
		await expect(page.locator('.global-notification')).toContainText('Success')

		// The status control should still be visible
		await expect(page.locator('[data-cy="ticketDetail.statusControl"]')).toBeVisible()
	})
})
