import {beforeEach, describe, expect, it, vi} from 'vitest'
import {flushPromises, mount} from '@vue/test-utils'
import {createI18n} from 'vue-i18n'
import {createPinia} from 'pinia'
import {QueryClient, VueQueryPlugin} from '@tanstack/vue-query'

import OverviewView from './OverviewView.vue'
import en from '@/i18n/lang/en.json'

const state = vi.hoisted(() => ({
	error: null as Error | null,
	pending: false,
}))

vi.mock('@/client/queries/admin', async () => {
	const {queryOptions} = await import('@tanstack/vue-query')
	return {
		adminOverviewQuery: () => queryOptions({
			queryKey: ['admin-overview-visual-test'],
			queryFn: async () => {
				if (state.pending) return new Promise(() => {})
				if (state.error) throw state.error
				return {
					users: 6,
					projects: 3,
					tickets: 128,
					teams: 2,
					shares: {link_shares: 3, team_shares: 5, user_shares: 7},
					license: {licensed: true},
				}
			},
		}),
	}
})

const makeI18n = () => createI18n({legacy: false, locale: 'en', messages: {en}})

function mountView() {
	return mount(OverviewView, {
		global: {
			plugins: [
				createPinia(),
				makeI18n(),
				[VueQueryPlugin, {queryClient: new QueryClient({defaultOptions: {queries: {retry: false}}})}],
			],
			stubs: {
				Icon: true,
				TimeDisplay: {props: ['date'], template: '<time>{{ date }}</time>'},
			},
		},
	})
}

describe('OverviewView', () => {
	beforeEach(() => {
		state.error = null
		state.pending = false
	})

	it('renders the Plane page header above the overview cards', async () => {
		const wrapper = mountView()
		await flushPromises()

		expect(wrapper.find('.admin-page-header').exists()).toBe(true)
		expect(wrapper.find('.admin-page-header__title').text()).toContain('Overview')
		expect(wrapper.find('.admin-overview__card').exists()).toBe(true)
	})

	it('renders the loading state', async () => {
		state.pending = true
		const wrapper = mountView()
		await flushPromises()

		expect(wrapper.find('.admin-state--loading').exists()).toBe(true)
	})

	it('renders the error state', async () => {
		state.error = new Error('404')
		const wrapper = mountView()
		await flushPromises()

		expect(wrapper.find('.admin-state--error').exists()).toBe(true)
		expect(wrapper.find('.admin-overview__card').exists()).toBe(false)
	})
})
