import {describe, it, expect, beforeEach, afterEach, vi} from 'vitest'
import {setActivePinia, createPinia} from 'pinia'

import {useAuthStore} from './auth'
import {accountKeys} from '@/client/queries/account'
import {queryClient} from '@/client/queryClient'
import {AUTH_TYPES} from '@/constants/auth'
import {removeToken, saveToken} from '@/helpers/auth'
import {THEME_PREFERENCE_STORAGE_KEY} from '@/helpers/themePreference'

const {authLogoutMock, routerPushMock} = vi.hoisted(() => ({
	authLogoutMock: vi.fn(),
	routerPushMock: vi.fn(),
}))

vi.mock('@/client/generated', async (importOriginal) => ({
	...await importOriginal<typeof import('@/client/generated')>(),
	authLogout: authLogoutMock,
}))

vi.mock('@/router', () => ({
	default: {push: routerPushMock},
}))

vi.mock('@/client/queryClient', async () => {
	const {QueryClient} = await import('@tanstack/vue-query')
	return {queryClient: new QueryClient({defaultOptions: {queries: {retry: false}}})}
})

vi.mock('@/composables/useWebSocket', () => ({
	useWebSocket: () => ({
		disconnect: vi.fn(),
		connect: vi.fn(),
		closeStaleConnection: vi.fn(),
	}),
}))

vi.mock('@/helpers/redirectToProvider', () => ({
	getRedirectUrlFromCurrentFrontendPath: vi.fn(),
	redirectToProvider: vi.fn(),
	redirectToProviderOnLogout: vi.fn(() => false),
}))

function loginAs(id: number, colorSchema: 'light' | 'dark' | 'auto') {
	const exp = Math.floor(Date.now() / 1000) + 3600
	const payload = btoa(JSON.stringify({id, type: AUTH_TYPES.USER, exp}))
	saveToken(`header.${payload}.signature`, false)
	const authStore = useAuthStore()
	authStore.setSession({id, type: AUTH_TYPES.USER, exp})
	queryClient.setQueryData(accountKeys.user(id, AUTH_TYPES.USER), {
		id,
		username: `user${id}`,
		name: `User ${id}`,
		is_admin: false,
		is_local_user: true,
		settings: {
			name: `User ${id}`,
			frontend_settings: {color_schema: colorSchema},
		},
	})
	authStore.setAuthenticated(true)
	return authStore
}

describe('auth store logout', () => {
	beforeEach(() => {
		setActivePinia(createPinia())
		localStorage.clear()
		sessionStorage.clear()
		queryClient.clear()
		authLogoutMock.mockReset().mockResolvedValue({data: null})
		routerPushMock.mockReset().mockResolvedValue(undefined)
	})

	afterEach(() => {
		removeToken()
		localStorage.clear()
		sessionStorage.clear()
	})

	it('keeps the color scheme the user was using on the login page', async () => {
		loginAs(1, 'light')
		localStorage.setItem('someOtherKey', 'gone-after-logout')

		await useAuthStore().logout()

		expect(localStorage.getItem(THEME_PREFERENCE_STORAGE_KEY)).toBe('light')
		// The wipe itself still happens — only the theme preference survives.
		expect(localStorage.getItem('someOtherKey')).toBeNull()
	})

	it('keeps a dark color scheme across logout', async () => {
		loginAs(1, 'dark')

		await useAuthStore().logout()

		expect(localStorage.getItem(THEME_PREFERENCE_STORAGE_KEY)).toBe('dark')
	})

	it('falls back to auto when the account settings never loaded', async () => {
		loginAs(1, 'light')
		queryClient.removeQueries({queryKey: accountKeys.user(1, AUTH_TYPES.USER)})

		await useAuthStore().logout()

		expect(localStorage.getItem(THEME_PREFERENCE_STORAGE_KEY)).toBe('auto')
	})

	it('keeps a stale local preference for link share sessions', async () => {
		localStorage.setItem(THEME_PREFERENCE_STORAGE_KEY, 'dark')

		await useAuthStore().logout()

		expect(localStorage.getItem(THEME_PREFERENCE_STORAGE_KEY)).toBe('dark')
	})
})
