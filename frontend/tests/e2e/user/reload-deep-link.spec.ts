import {test, expect} from '../../support/fixtures'
import {UserFactory} from '../../factories/user'
import {TEST_PASSWORD} from '../../support/constants'
import {createProjects} from '../project/prepareProjects'

async function loginViaBrowser(page, username: string) {
	await page.goto('/login')
	await page.locator('input[id=username]').fill(username)
	await page.locator('input[id=password]').fill(TEST_PASSWORD)
	await page.locator('.button').filter({hasText: 'Login'}).click()
	await expect(page).toHaveURL('/')
	await expect(page.locator('main h1')).toContainText(username)

	// Wait for the proactive refresh (from useRenewTokenOnFocus) to complete
	// so it doesn't race with our test assertions.
	await page.waitForTimeout(1500)
}

test.describe('Reload keeps the current route', () => {
	let username: string

	test.beforeEach(async ({apiContext}) => {
		const [user] = await UserFactory.create(1)
		username = user.username
	})

	test('reloading a project view with an expired JWT stays on the project view', async ({page}) => {
		await loginViaBrowser(page, username)

		// Expire the stored JWT on every subsequent load. This is the state a real
		// user is in after the short JWT TTL: the SPA boots with an expired token,
		// the refresh-token cookie is still valid, and checkAuth() has to go
		// through the token refresh path before the route can resolve.
		await page.addInitScript(() => {
			const token = window.localStorage.getItem('token')
			if (!token) return
			const [head, payload, signature] = token.split('.')
			const claims = JSON.parse(atob(payload.replace(/-/g, '+').replace(/_/g, '/')))
			claims.exp = Math.floor(Date.now() / 1000) - 60
			const b64 = btoa(JSON.stringify(claims))
				.replace(/\+/g, '-')
				.replace(/\//g, '_')
				.replace(/=+$/, '')
			window.localStorage.setItem('token', `${head}.${b64}.${signature}`)
		})

		await createProjects()
		await page.goto('/projects/1/1')
		await expect(page).toHaveURL(/\/projects\/1\/1$/)

		await page.reload()
		// The reload must not bounce through /login to home; it has to restore
		// the exact deep link the user was on.
		await expect(page).toHaveURL(/\/projects\/1\/1$/)
	})
})
