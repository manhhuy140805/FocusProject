import {test, expect} from '../../support/fixtures'
import type {Locator, Page} from '@playwright/test'
import {createProjects} from '../project/prepareProjects'

const DESKTOP = {width: 1440, height: 900}
const PHONE = {width: 390, height: 844}

async function availableContentWidth(page: Page) {
	return page.evaluate(() => {
		const main = document.querySelector<HTMLElement>('#main-content')
		if (!main) throw new Error('Main content area is missing')
		const style = getComputedStyle(main)
		return main.clientWidth - parseFloat(style.paddingLeft) - parseFloat(style.paddingRight)
	})
}

async function expectFillsAvailableWidth(page: Page, content: Locator) {
	const available = await availableContentWidth(page)
	const box = await content.boundingBox()
	expect(box, 'The page content should be rendered').not.toBeNull()
	expect(Math.abs(box!.width - available)).toBeLessThanOrEqual(1)
}

test.describe('Main page layout', () => {
	test('upcoming tickets page fills the content area on desktop', async ({authenticatedPage: page}) => {
		await page.setViewportSize(DESKTOP)
		await page.goto('/tickets/by/upcoming')

		const content = page.locator('[data-cy="showTickets"]')
		await expect(content).toBeVisible()
		await expectFillsAvailableWidth(page, content)
	})

	test('project list view fills the content area on desktop', async ({authenticatedPage: page}) => {
		await page.setViewportSize(DESKTOP)
		await createProjects(1)
		await page.goto('/projects/1')

		const content = page.locator('.list-view')
		await expect(content).toBeVisible()
		await expectFillsAvailableWidth(page, content)
	})

	test('upcoming tickets page keeps a 16px phone gutter without horizontal scroll', async ({authenticatedPage: page}) => {
		await page.setViewportSize(PHONE)
		await page.goto('/tickets/by/upcoming')

		const content = page.locator('[data-cy="showTickets"]')
		await expect(content).toBeVisible()

		const gutter = await page.evaluate(() => {
			const main = document.querySelector<HTMLElement>('#main-content')
			if (!main) throw new Error('Main content area is missing')
			const style = getComputedStyle(main)
			return {left: parseFloat(style.paddingLeft), right: parseFloat(style.paddingRight)}
		})
		expect(gutter.left).toBe(16)
		expect(gutter.right).toBe(16)

		const overflow = await page.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth)
		expect(overflow).toBeLessThanOrEqual(1)

		await expectFillsAvailableWidth(page, content)
	})
})
