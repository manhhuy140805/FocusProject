import {beforeEach, describe, expect, it, vi} from 'vitest'
import {flushPromises, mount} from '@vue/test-utils'
import {createI18n} from 'vue-i18n'
import {createPinia} from 'pinia'
import {QueryClient, VueQueryPlugin} from '@tanstack/vue-query'

import UserSettingsView from './UserSettingsView.vue'
import en from '@/i18n/lang/en.json'

const state = vi.hoisted(() => ({
	error: null as Error | null,
	pending: false,
}))

vi.mock('@/client/queries/admin', async () => {
	const {queryOptions} = await import('@tanstack/vue-query')
	return {
		adminUserSettingsQuery: () => queryOptions({
			queryKey: ['admin-user-settings-visual-test'],
			queryFn: async () => {
				if (state.pending) return new Promise(() => {})
				if (state.error) throw state.error
				return {settings: {}, user: {id: 2, username: 'sam', auth_provider: ''}}
			},
		}),
		useUpdateAdminUserSettingsMutation: () => ({mutate: vi.fn(), isPending: {value: false}}),
	}
})
vi.mock('@/stores/auth', () => ({useAuthStore: () => ({info: {id: 99}})}))
vi.mock('@/message', () => ({success: vi.fn(), error: vi.fn()}))

const makeI18n = () => createI18n({legacy: false, locale: 'en', messages: {en}})
const Passthrough = {template: '<div><slot /></div>'}

function mountView() {
	return mount(UserSettingsView, {
		props: {userId: 2},
		global: {
			plugins: [
				createPinia(),
				makeI18n(),
				[VueQueryPlugin, {queryClient: new QueryClient({defaultOptions: {queries: {retry: false}}})}],
			],
			stubs: {
				RouterLink: {props: ['to'], template: '<a class="router-link"><slot /></a>'},
				Message: Passthrough,
				GeneralSettingsForm: {template: '<div class="general-settings-stub" />'},
				Icon: true,
			},
		},
	})
}

describe('UserSettingsView', () => {
	beforeEach(() => {
		state.error = null
		state.pending = false
	})

	it('renders the Plane page header and keeps the settings form in a section-card wrapper', async () => {
		const wrapper = mountView()
		await flushPromises()

		expect(wrapper.find('.admin-page-header').exists()).toBe(true)
		expect(wrapper.find('.admin-page-header__title').text()).toContain('Settings of sam')
		expect(wrapper.find('.admin-page-header__back').text()).toContain('Back to users')
		expect(wrapper.find('.admin-user-settings__form .general-settings-stub').exists()).toBe(true)
	})

	it('renders the loading state', async () => {
		state.pending = true
		const wrapper = mountView()
		await flushPromises()

		expect(wrapper.find('.admin-state--loading').exists()).toBe(true)
		expect(wrapper.find('.admin-user-settings__form').exists()).toBe(false)
	})

	it('renders the error state', async () => {
		state.error = new Error('404')
		const wrapper = mountView()
		await flushPromises()

		expect(wrapper.find('.admin-state--error').exists()).toBe(true)
		expect(wrapper.find('.admin-user-settings__form').exists()).toBe(false)
	})
})
