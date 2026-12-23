import {test, expect} from '../../support/fixtures'
import {clickTicketAction} from '../../support/ticketDetail'

import {ProjectFactory} from '../../factories/project'
import {TicketFactory} from '../../factories/ticket'
import {BucketFactory} from '../../factories/bucket'
import {TicketBucketFactory} from '../../factories/ticket_buckets'
import {TimeEntryFactory} from '../../factories/time_entry'
import {LicenseFactory} from '../../factories/license'
import {UserFactory} from '../../factories/user'
import {UserProjectFactory} from '../../factories/users_project'
import {createDefaultViews} from '../project/prepareProjects'

function trashedTicket(id: number, title: string, deletedBy = 1) {
	return TicketFactory.create(1, {
		id,
		title,
		project_id: 1,
		deleted_at: new Date().toISOString(),
		deleted_by_id: deletedBy,
	}, false)
}

test.describe('Trash', () => {
	test.beforeEach(async () => {
		await ProjectFactory.create(1)
		const views = await createDefaultViews(1)
		await BucketFactory.create(1, {project_view_id: views[3].id})
		await TicketFactory.truncate()
	})

	test('undo after deleting a ticket restores it', async ({authenticatedPage: page, apiContext, userToken}) => {
		await TicketFactory.create(1, {id: 1, project_id: 1, title: 'Undo me'}, false)
		await page.goto('/tickets/1')
		await page.clock.install()

		await clickTicketAction(page, 'Delete')
		const toast = page.locator('.global-notification').filter({hasText: 'moved to the trash'})
		const undo = toast.getByRole('button', {name: 'Undo'})
		await expect(undo).toBeFocused()
		await page.clock.fastForward(11_000)
		await expect(undo).toBeVisible()
		await expect(undo).toBeFocused()
		await undo.click()
		await expect(page.locator('.global-notification')).toContainText('The ticket has been restored.')
		await expect(page.locator('.tickets .ticket').filter({hasText: 'Undo me'})).toBeVisible()

		const stored = await apiContext.get('tickets/1', {headers: {Authorization: `Bearer ${userToken}`}})
		expect(stored.ok()).toBe(true)
	})

	test('lists trashed tickets and restores one', async ({authenticatedPage: page, apiContext, userToken}) => {
		await trashedTicket(1, 'Trashed ticket')
		await page.goto('/trash')

		await expect(page).toHaveURL(/\/trash\/tickets/)
		const row = page.locator('[data-cy="trashedTicket"]').filter({hasText: 'Trashed ticket'})
		await expect(row).toContainText('Deleted by you')
		await expect(row).toContainText('30 days left')

		await row.locator('[data-cy="restoreTicket"]').click()
		await expect(page.locator('[data-cy="trashedTicket"]')).toHaveCount(0)
		await page.reload()
		await expect(page.getByText('There are no tickets in the trash.')).toBeVisible()

		const stored = await apiContext.get('tickets/1', {headers: {Authorization: `Bearer ${userToken}`}})
		expect(stored.ok()).toBe(true)
	})

	test('restoring with the keyboard moves focus to the next row', async ({authenticatedPage: page}) => {
		await trashedTicket(1, 'First trashed')
		await trashedTicket(2, 'Second trashed')
		await page.goto('/trash/tickets')
		const rows = page.locator('[data-cy="trashedTicket"]')
		await expect(rows).toHaveCount(2)
		const remainingTitle = (await rows.nth(1).innerText()).includes('First trashed')
			? 'First trashed'
			: 'Second trashed'

		await rows.first().locator('[data-cy="restoreTicket"]').focus()
		await page.keyboard.press('Enter')

		await expect(rows).toHaveCount(1)
		await expect(rows.first()).toContainText(remainingTitle)
		await expect(rows.first().locator('[data-cy="restoreTicket"]')).toBeFocused()
	})

	test('shows who else deleted a ticket', async ({authenticatedPage: page}) => {
		const [other] = await UserFactory.create(1, {id: 2}, false)
		await trashedTicket(1, 'Trashed by someone else', 2)
		await page.goto('/trash/tickets')

		const row = page.locator('[data-cy="trashedTicket"]').filter({hasText: 'Trashed by someone else'})
		await expect(row).toContainText(`Deleted by ${other.username}`)
	})

	test('deletes a trashed ticket forever', async ({authenticatedPage: page, apiContext, userToken}) => {
		await trashedTicket(1, 'Gone for good')
		await page.goto('/trash/tickets')

		await page.locator('[data-cy="trashedTicket"] [data-cy="deleteTicketForever"]').click()
		const dialog = page.locator('dialog[open]').filter({hasText: 'Delete this ticket forever'})
		await expect(dialog).toContainText('Gone for good')
		await dialog.locator('.actions .button').filter({hasText: 'Do it!'}).click()

		await expect(page.locator('[data-cy="trashedTicket"]')).toHaveCount(0)
		const stored = await apiContext.get('tickets/1', {headers: {Authorization: `Bearer ${userToken}`}})
		expect(stored.status()).toBe(404)
		expect((await stored.json()).code).toBe(4002)
	})

	test('deleting forever with the keyboard moves focus to the next row', async ({authenticatedPage: page}) => {
		await trashedTicket(1, 'First trashed')
		await trashedTicket(2, 'Second trashed')
		await page.goto('/trash/tickets')
		const rows = page.locator('[data-cy="trashedTicket"]')
		await expect(rows).toHaveCount(2)

		await rows.first().locator('[data-cy="deleteTicketForever"]').focus()
		await page.keyboard.press('Enter')
		const dialog = page.getByRole('dialog', {name: 'Delete this ticket forever'})
		await dialog.getByRole('button', {name: 'Do it!'}).focus()
		await page.keyboard.press('Enter')

		await expect(rows).toHaveCount(1)
		await expect(dialog).toHaveCount(0)
		await expect(rows.first().locator('[data-cy="deleteTicketForever"]')).toBeFocused()
	})

	test('empties the trash', async ({authenticatedPage: page, apiContext, userToken}) => {
		await trashedTicket(1, 'First trashed')
		await trashedTicket(2, 'Second trashed')
		await page.goto('/trash/tickets')
		await expect(page.locator('[data-cy="trashedTicket"]')).toHaveCount(2)

		await page.locator('[data-cy="emptyTicketTrash"]').click()
		const dialog = page.locator('dialog[open]').filter({hasText: 'Empty trash'})
		await expect(dialog).toContainText('2 tickets')
		await expect(dialog.locator('[data-cy="emptyTrashOthersWarning"]')).toHaveCount(0)
		await dialog.locator('.actions .button').filter({hasText: 'Do it!'}).click()

		await expect(page.getByText('There are no tickets in the trash.')).toBeVisible()
		await page.reload()
		await expect(page.getByText('There are no tickets in the trash.')).toBeVisible()
		for (const id of [1, 2]) {
			const stored = await apiContext.get(`tickets/${id}`, {headers: {Authorization: `Bearer ${userToken}`}})
			expect((await stored.json()).code).toBe(4002)
		}
	})

	test('emptying warns about tickets other people trashed and can keep them', async ({authenticatedPage: page, apiContext, userToken}) => {
		await UserFactory.create(1, {id: 2}, false)
		await trashedTicket(1, 'Trashed by me')
		await trashedTicket(2, 'Trashed by someone else', 2)
		await page.goto('/trash/tickets')
		await expect(page.locator('[data-cy="trashedTicket"]')).toHaveCount(2)

		await page.locator('[data-cy="emptyTicketTrash"]').click()
		const dialog = page.locator('dialog[open]').filter({hasText: 'Empty trash'})
		await expect(dialog.locator('[data-cy="emptyTrashText"]')).toContainText('2 tickets')
		await expect(dialog.locator('[data-cy="emptyTrashOthersWarning"]')).toContainText('1 of them was moved to the trash by someone else.')
		const includeOthers = dialog.locator('[data-cy="emptyTrashIncludeOthers"]')
		await expect(includeOthers.locator('input')).toBeChecked()

		await includeOthers.click()
		await expect(dialog.locator('[data-cy="emptyTrashText"]')).toContainText('1 ticket.')
		await dialog.locator('.actions .button').filter({hasText: 'Do it!'}).click()

		await expect(page.locator('[data-cy="trashedTicket"]')).toHaveCount(1)
		await expect(page.locator('[data-cy="trashedTicket"]')).toContainText('Trashed by someone else')
		const mine = await apiContext.get('tickets/1', {headers: {Authorization: `Bearer ${userToken}`}})
		expect((await mine.json()).code).toBe(4002)
		const theirs = await apiContext.get('tickets/2', {headers: {Authorization: `Bearer ${userToken}`}})
		expect((await theirs.json()).code).toBe(4040)
	})

	test('opening a trashed ticket shows a notice with restore', async ({authenticatedPage: page}) => {
		await trashedTicket(1, 'Linked trashed ticket')
		await page.goto('/tickets/1')

		const notice = page.locator('[data-cy="ticketInTrashNotice"]')
		await expect(notice).toContainText('This ticket is in the trash.')
		await expect(page).toHaveURL(/\/tickets\/1/)
		await expect(notice.getByRole('link', {name: 'Open trash'})).toBeVisible()

		await notice.locator('[data-cy="restoreTrashed"]').click()
		await expect(page.locator('.ticket-view h1.title')).toContainText('Linked trashed ticket')
		await expect(page.locator('.ticket-view-container')).toBeFocused()
		await page.reload()
		await expect(page.locator('.ticket-view h1.title')).toContainText('Linked trashed ticket')
	})

	test('opening a ticket in a trashed project offers restoring the project', async ({
		authenticatedPage: page,
		apiContext,
		userToken,
	}) => {
		await TicketFactory.create(1, {
			id: 1,
			project_id: 1,
			title: 'Ticket in trashed project',
		}, false)
		const headers = {Authorization: `Bearer ${userToken}`}
		const deleted = await apiContext.delete('projects/1', {headers})
		expect(deleted.ok()).toBe(true)
		await page.goto('/tickets/1')

		const notice = page.locator('[data-cy="projectInTrashNotice"]')
		await expect(notice).toContainText('This project is in the trash.')
		await expect(page.locator('[data-cy="ticketInTrashNotice"]')).toHaveCount(0)
		await expect(page).toHaveURL(/\/tickets\/1/)
		await expect(page).toHaveTitle('Trash | FocusProject')
		await expect(page.locator('.global-notification')).not.toContainText('This project is in the trash')
		await notice.getByRole('button', {name: 'Restore', exact: true}).click()

		await expect(page.locator('.ticket-view h1.title')).toContainText('Ticket in trashed project')
		await expect(page.locator('.ticket-view-container')).toBeFocused()
		await page.reload()
		await expect(page.locator('.ticket-view h1.title')).toContainText('Ticket in trashed project')
		const stored = await apiContext.get('tickets/1', {headers})
		expect(stored.ok()).toBe(true)
	})

	test('a ticket page stays open when its project was trashed and restores it', async ({
		authenticatedPage: page,
		apiContext,
		userToken,
	}) => {
		await TicketFactory.create(1, {
			id: 1,
			project_id: 1,
			title: 'Ticket in trashed project',
		}, false)
		await TicketBucketFactory.create(1, {
			ticket_id: 1,
			bucket_id: 1,
			project_view_id: 4,
		})
		await page.goto('/projects/1/4')
		const card = page.locator('.kanban .ticket').filter({hasText: 'Ticket in trashed project'})
		await expect(card).toBeVisible()
		const headers = {Authorization: `Bearer ${userToken}`}
		const deleted = await apiContext.delete('projects/1', {headers})
		expect(deleted.ok()).toBe(true)
		await card.click()

		const view = page.locator('.ticket-view-container')
		const notice = view.locator('[data-cy="projectInTrashNotice"]')
		await expect(notice).toContainText('This project is in the trash.')
		await notice.getByRole('button', {name: 'Restore', exact: true}).click()

		await expect(view.locator('h1.title')).toContainText('Ticket in trashed project')
		await expect(view).toBeFocused()
		await page.locator('.ticket-view .back-button').click()
		await expect(page).toHaveURL(/\/projects\/1\/4/)
		const stored = await apiContext.get('projects/1', {headers})
		expect(stored.ok()).toBe(true)
	})

	test('a read-only share sees a trashed ticket without restore', async ({authenticatedPage: page, currentUser}) => {
		const [owner] = await UserFactory.create(1, {id: 2}, false)
		await ProjectFactory.create(1, {id: 2, title: 'Shared Project', owner_id: owner.id}, false)
		await createDefaultViews(2, 5)
		await UserProjectFactory.create(1, {project_id: 2, user_id: currentUser.id, permission: 0})
		await TicketFactory.create(1, {
			id: 1,
			title: 'Shared trashed ticket',
			project_id: 2,
			deleted_at: new Date().toISOString(),
			deleted_by_id: owner.id,
		}, false)
		await page.goto('/tickets/1')

		const notice = page.locator('[data-cy="ticketInTrashNotice"]')
		await expect(notice).toContainText('This ticket is in the trash.')
		await expect(notice.locator('[data-cy="restoreTrashed"]')).toHaveCount(0)
		await expect(notice.getByRole('link', {name: 'Open trash'})).toHaveCount(0)
	})

	test.describe('time tracking', () => {
		test.beforeEach(async () => {
			await LicenseFactory.enable(['time_tracking'])
		})

		test.afterEach(async () => {
			await LicenseFactory.disable()
		})

		test('time entries of a trashed ticket are read-only', async ({
			authenticatedPage: page,
			apiContext,
			userToken,
		}) => {
			await trashedTicket(1, 'Tracked then trashed')
			const [entry] = await TimeEntryFactory.create(1, {ticket_id: 1, comment: 'tracked before trash'})
			await page.goto('/time-tracking')

			const row = page.locator('[data-cy="timeEntry"]').filter({hasText: 'tracked before trash'})
			await expect(row.locator('[data-cy="timeEntryInTrash"]')).toBeVisible()
			await expect(row.locator('[data-cy="editTimeEntry"]')).toHaveCount(0)
			await expect(row.locator('[data-cy="deleteTimeEntry"]')).toHaveCount(0)

			const stored = await apiContext.get(`/api/v2/time-entries/${entry.id}`, {
				headers: {Authorization: `Bearer ${userToken}`},
			})
			expect(stored.ok()).toBe(true)
			expect((await stored.json()).in_trash).toBe(true)
		})
	})
})
