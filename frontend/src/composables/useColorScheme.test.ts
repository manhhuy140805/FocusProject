import {VueQueryPlugin} from '@tanstack/vue-query'
import {flushPromises, mount, type VueWrapper} from '@vue/test-utils'
import {createPinia, setActivePinia} from 'pinia'
import {afterEach, beforeEach, describe, expect, it, vi} from 'vitest'
import {defineComponent, h} from 'vue'
import type {BasicColorSchema} from '@vueuse/core'
import {accountKeys} from '@/client/queries/account'
import {queryClient} from '@/client/queryClient'
import {AUTH_TYPES, type AuthType} from '@/constants/auth'
import {removeToken, saveToken} from '@/helpers/auth'
import {useAuthStore} from '@/stores/auth'

const sdk = vi.hoisted(() => ({
	patchUserSettingsRead: vi.fn(),
	userShow: vi.fn(),
	userGetAvatarProvider: vi.fn(),
	authLogout: vi.fn(),
}))
vi.mock('@/client/generated', () => sdk)

vi.mock('@/message', () => ({
	error: vi.fn(),
	success: vi.fn(),
}))

import {error} from '@/message'
import {useColorScheme} from './useColorScheme'

const THEME_PREFERENCE_STORAGE_KEY = 'vikunja-theme-preference'

type SystemColorScheme = 'light' | 'dark' | 'no-preference'

function token(id: number, type: AuthType = AUTH_TYPES.USER): string {
	const payload = btoa(JSON.stringify({
		id,
		type,
		exp: Math.floor(Date.now() / 1000) + 3600,
	}))
	return `header.${payload}.signature`
}

function setupMatchMedia(initial: SystemColorScheme = 'no-preference') {
	let current = initial
	const listeners = new Map<string, Set<(event: MediaQueryListEvent) => void>>()

	const matchesFor = (query: string): boolean => {
		if (query.includes('prefers-color-scheme: dark')) {
			return current === 'dark'
		}
		if (query.includes('prefers-color-scheme: light')) {
			return current === 'light'
		}
		return false
	}

	window.matchMedia = vi.fn((query: string): MediaQueryList => ({
		get matches() {
			return matchesFor(query)
		},
		media: query,
		onchange: null,
		addEventListener(_type: string, listener: EventListenerOrEventListenerObject) {
			if (typeof listener !== 'function') return
			const set = listeners.get(query) ?? new Set()
			set.add(listener as (event: MediaQueryListEvent) => void)
			listeners.set(query, set)
		},
		removeEventListener(_type: string, listener: EventListenerOrEventListenerObject) {
			if (typeof listener !== 'function') return
			listeners.get(query)?.delete(listener as (event: MediaQueryListEvent) => void)
		},
		addListener(listener: (this: MediaQueryList, ev: MediaQueryListEvent) => unknown) {
			const set = listeners.get(query) ?? new Set()
			set.add(listener)
			listeners.set(query, set)
		},
		removeListener(listener: (this: MediaQueryList, ev: MediaQueryListEvent) => unknown) {
			listeners.get(query)?.delete(listener)
		},
		dispatchEvent: () => true,
	}))

	return {
		setPreferred(next: SystemColorScheme) {
			current = next
			for (const [query, callbacks] of listeners.entries()) {
				const event = {
					matches: matchesFor(query),
					media: query,
				} as MediaQueryListEvent
				for (const callback of callbacks) {
					callback(event)
				}
			}
		},
	}
}

function userPayload(id: number, colorSchema: BasicColorSchema) {
	return {
		id,
		username: `user${id}`,
		name: `User ${id}`,
		is_admin: false,
		is_local_user: true,
		settings: {
			name: `User ${id}`,
			frontend_settings: {
				color_schema: colorSchema,
			},
		},
	}
}

function loginAs(id: number, colorSchema: BasicColorSchema, type: AuthType = AUTH_TYPES.USER) {
	saveToken(token(id, type), false)
	const payload = userPayload(id, colorSchema)
	const authStore = useAuthStore()
	authStore.setSession({
		id,
		type,
		exp: Math.floor(Date.now() / 1000) + 3600,
	})
	if (type === AUTH_TYPES.USER) {
		queryClient.setQueryData(accountKeys.user(id, type), payload)
		sdk.userShow.mockResolvedValue({data: payload})
	}
	authStore.setAuthenticated(true)
	return authStore
}

const wrappers: VueWrapper[] = []
const originalMatchMedia = window.matchMedia

function mountColorScheme() {
	let result!: ReturnType<typeof useColorScheme>
	const wrapper = mount(defineComponent({
		setup() {
			result = useColorScheme()
			return () => h('div')
		},
	}), {
		global: {
			plugins: [[VueQueryPlugin, {queryClient}]],
		},
	})
	wrappers.push(wrapper)
	return {
		wrapper,
		...result,
	}
}

describe('useColorScheme', () => {
	beforeEach(() => {
		vi.clearAllMocks()
		localStorage.clear()
		queryClient.clear()
		setActivePinia(createPinia())
		removeToken()
		document.documentElement.className = ''
		document.documentElement.style.colorScheme = ''
		setupMatchMedia('no-preference')
		sdk.patchUserSettingsRead.mockResolvedValue({
			data: {message: 'The settings were updated successfully.'},
			response: {status: 200},
		})
		sdk.userGetAvatarProvider.mockResolvedValue({data: {avatar_provider: 'default'}})
	})

	afterEach(() => {
		while (wrappers.length > 0) {
			wrappers.pop()?.unmount()
		}
		window.matchMedia = originalMatchMedia
		localStorage.clear()
		document.documentElement.className = ''
		document.documentElement.style.colorScheme = ''
	})

	it('applies light fallback when unauthenticated with auto and no-preference', () => {
		const {store, isDark} = mountColorScheme()

		expect(store.value).toBe('auto')
		expect(isDark.value).toBe(false)
		expect(document.documentElement.classList.contains('light')).toBe(true)
		expect(document.documentElement.classList.contains('dark')).toBe(false)
		expect(document.documentElement.style.colorScheme).toBe('light')
	})

	it('tracks system preference changes in auto mode', () => {
		const media = setupMatchMedia('light')
		const {store, isDark} = mountColorScheme()

		expect(store.value).toBe('auto')
		expect(isDark.value).toBe(false)
		expect(document.documentElement.classList.contains('light')).toBe(true)
		expect(document.documentElement.style.colorScheme).toBe('light')

		media.setPreferred('dark')

		expect(isDark.value).toBe(true)
		expect(document.documentElement.classList.contains('dark')).toBe(true)
		expect(document.documentElement.classList.contains('light')).toBe(false)
		expect(document.documentElement.style.colorScheme).toBe('dark')

		media.setPreferred('no-preference')

		expect(isDark.value).toBe(false)
		expect(document.documentElement.classList.contains('light')).toBe(true)
		expect(document.documentElement.style.colorScheme).toBe('light')
	})

	it('applies explicit dark and light server modes on mount and updates', () => {
		loginAs(1, 'dark')
		const {store, isDark} = mountColorScheme()

		expect(store.value).toBe('dark')
		expect(isDark.value).toBe(true)
		expect(document.documentElement.classList.contains('dark')).toBe(true)
		expect(document.documentElement.classList.contains('light')).toBe(false)
		expect(document.documentElement.style.colorScheme).toBe('dark')

		queryClient.setQueryData(accountKeys.user(1, AUTH_TYPES.USER), userPayload(1, 'light'))

		expect(store.value).toBe('light')
		expect(isDark.value).toBe(false)
		expect(document.documentElement.classList.contains('light')).toBe(true)
		expect(document.documentElement.classList.contains('dark')).toBe(false)
		expect(document.documentElement.style.colorScheme).toBe('light')
	})

	it('persists authenticated setColorScheme via PATCH /user/settings/general and updates store', async () => {
		loginAs(1, 'light')
		sdk.userShow.mockResolvedValue({data: userPayload(1, 'dark')})
		const {store, isDark, setColorScheme} = mountColorScheme()

		expect(isDark.value).toBe(false)

		await setColorScheme('dark')

		expect(sdk.patchUserSettingsRead).toHaveBeenCalledTimes(1)
		const [request] = sdk.patchUserSettingsRead.mock.calls[0]
		expect(request.body).toEqual({
			frontend_settings: {color_schema: 'dark'},
		})
		expect(request.headers).toEqual({'Content-Type': 'application/merge-patch+json'})
		expect(store.value).toBe('dark')
		expect(isDark.value).toBe(true)
		expect(useAuthStore().settings.frontend_settings.color_schema).toBe('dark')
		expect(document.documentElement.classList.contains('dark')).toBe(true)
		expect(document.documentElement.style.colorScheme).toBe('dark')
		expect(localStorage.getItem(THEME_PREFERENCE_STORAGE_KEY)).toBeNull()
	})

	it('rolls back authenticated setColorScheme when the server rejects the patch', async () => {
		loginAs(1, 'light')
		sdk.patchUserSettingsRead.mockResolvedValue({
			error: {status: 500},
			response: {status: 500},
		})
		const {store, isDark, setColorScheme} = mountColorScheme()

		await setColorScheme('dark')

		expect(error).toHaveBeenCalledTimes(1)
		expect(store.value).toBe('light')
		expect(isDark.value).toBe(false)
		expect(useAuthStore().settings.frontend_settings.color_schema).toBe('light')
		expect(document.documentElement.classList.contains('light')).toBe(true)
		expect(document.documentElement.style.colorScheme).toBe('light')
	})

	it('stores local preference without calling API when unauthenticated', async () => {
		const {store, isDark, setColorScheme} = mountColorScheme()

		await setColorScheme('dark')

		expect(sdk.patchUserSettingsRead).not.toHaveBeenCalled()
		expect(localStorage.getItem(THEME_PREFERENCE_STORAGE_KEY)).toBe('dark')
		expect(store.value).toBe('dark')
		expect(isDark.value).toBe(true)
		expect(document.documentElement.classList.contains('dark')).toBe(true)
		expect(document.documentElement.style.colorScheme).toBe('dark')
	})

	it('does not call API on link-share sessions', async () => {
		loginAs(5, 'light', AUTH_TYPES.LINK_SHARE)
		const {store, isDark, setColorScheme} = mountColorScheme()

		await setColorScheme('dark')

		expect(sdk.patchUserSettingsRead).not.toHaveBeenCalled()
		expect(localStorage.getItem(THEME_PREFERENCE_STORAGE_KEY)).toBe('dark')
		expect(store.value).toBe('dark')
		expect(isDark.value).toBe(true)
	})

	it('restores valid localStorage preference when unauthenticated and ignores invalid values', () => {
		localStorage.setItem(THEME_PREFERENCE_STORAGE_KEY, 'dark')
		const first = mountColorScheme()

		expect(first.store.value).toBe('dark')
		expect(first.isDark.value).toBe(true)
		expect(document.documentElement.style.colorScheme).toBe('dark')

		wrappers.pop()?.unmount()
		localStorage.setItem(THEME_PREFERENCE_STORAGE_KEY, 'invalid-mode')

		const second = mountColorScheme()
		expect(second.store.value).toBe('auto')
		expect(second.isDark.value).toBe(false)
	})

	it('prioritizes server settings over localStorage preference upon login and identity switch', async () => {
		localStorage.setItem(THEME_PREFERENCE_STORAGE_KEY, 'dark')
		const {store, isDark} = mountColorScheme()

		expect(store.value).toBe('dark')
		expect(isDark.value).toBe(true)
		expect(document.documentElement.classList.contains('dark')).toBe(true)

		loginAs(1, 'light')
		await flushPromises()

		expect(store.value).toBe('light')
		expect(isDark.value).toBe(false)
		expect(document.documentElement.classList.contains('light')).toBe(true)
		expect(document.documentElement.classList.contains('dark')).toBe(false)
		expect(document.documentElement.style.colorScheme).toBe('light')

		loginAs(2, 'dark')
		await flushPromises()

		expect(store.value).toBe('dark')
		expect(isDark.value).toBe(true)
		expect(document.documentElement.classList.contains('dark')).toBe(true)
		expect(document.documentElement.style.colorScheme).toBe('dark')
	})

	it('resets local preference when logout clears localStorage after session clear', async () => {
		localStorage.setItem(THEME_PREFERENCE_STORAGE_KEY, 'dark')
		const {store, isDark} = mountColorScheme()

		expect(store.value).toBe('dark')
		expect(isDark.value).toBe(true)

		const authStore = loginAs(1, 'light')
		await flushPromises()
		expect(store.value).toBe('light')

		authStore.setAuthenticated(false)
		authStore.setSession(null)
		localStorage.clear()
		await flushPromises()

		expect(store.value).toBe('auto')
		expect(isDark.value).toBe(false)
		expect(document.documentElement.classList.contains('light')).toBe(true)
		expect(document.documentElement.style.colorScheme).toBe('light')
	})

	it('shares reactive state across multiple consumers', async () => {
		const first = mountColorScheme()
		const second = mountColorScheme()

		expect(first.store.value).toBe('auto')
		expect(second.store.value).toBe('auto')

		await first.setColorScheme('dark')

		expect(first.isDark.value).toBe(true)
		expect(second.store.value).toBe('dark')
		expect(second.isDark.value).toBe(true)
	})
})
