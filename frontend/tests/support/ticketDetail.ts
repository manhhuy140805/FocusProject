import type {Page} from '@playwright/test'

export async function openTicketActions(page: Page) {
	await page.locator('[data-cy="ticketDetail.moreActions"]').click()
	return page.locator('.ticket-view .ticket-actions-menu .dropdown-menu')
}

export async function clickTicketAction(page: Page, label: string) {
	const menu = await openTicketActions(page)
	await menu.getByRole('button', {name: label, exact: true}).click()
}
