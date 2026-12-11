import {beforeEach, describe, expect, it, vi} from 'vitest'
import {flushPromises, mount} from '@vue/test-utils'
import {createI18n} from 'vue-i18n'
import {createPinia} from 'pinia'
import {QueryClient, VueQueryPlugin} from '@tanstack/vue-query'

import InviteLinksView from './InviteLinksView.vue'
import en from '@/i18n/lang/en.json'

const state = vi.hoisted(() => ({
	items: [] as Array<Record<string, unknown>>,
	error: null as Error | null,
	pending: false,
}))

vi.mock('@/client/queries/admin', async () => {
	const {queryOptions} = await import('@tanstack/vue-query')
	const mutation = () => ({mutate: vi.fn(), mutateAsync: vi.fn(), isPending: {value: false}})
	return {
		adminInvitesQuery: () => queryOptions({
			queryKey: ['admin-invites-visual-test'],
			queryFn: async () => {
				if (state.pending) return new Promise(() => {})
				if (state.error) throw state.error
				return {items: state.items, total_pages: 1, total: state.items.length}
			},
		}),
		adminTeamsQuery: () => queryOptions({
			queryKey: ['admin-teams-visual-test'],
			queryFn: async () => ({items: [], total_pages: 0, total: 0}),
		}),
		useCreateAdminInviteMutation: mutation,
		useDeleteAdminInviteMutation: mutation,
	}
})
vi.mock('@/message', () => ({success: vi.fn(), error: vi.fn()}))

const makeI18n = () => createI18n({legacy: false, locale: 'en', messages: {en}})
const Passthrough = {template: '<div><slot /></div>'}

function mountView() {
	return mount(InviteLinksView, {
		global: {
			plugins: [
				createPinia(),
				makeI18n(),
				[VueQueryPlugin, {queryClient: new QueryClient({defaultOptions: {queries: {retry: false}}})}],
			],
			directives: {cy: {}},
			stubs: {
				Card: Passthrough,
				Modal: true,
				Message: Passthrough,
				FormField: Passthrough,
				FormInput: true,
				FormCheckbox: true,
				Multiselect: true,
				TimeDisplay: true,
				User: true,
				PaginationEmit: true,
				XButton: {template: '<button type="button" v-bind="$attrs"><slot /></button>'},
				Icon: true,
			},
		},
	})
}

describe('InviteLinksView', () => {
	beforeEach(() => {
		state.items = []
		state.error = null
		state.pending = false
	})

	it('renders the Plane page header and a real empty state', async () => {
		const wrapper = mountView()
		await flushPromises()

		expect(wrapper.find('.admin-page-header').exists()).toBe(true)
		expect(wrapper.find('.admin-page-header__title').text()).toContain('Invite links')
		expect(wrapper.find('.admin-invite-links__create').exists()).toBe(true)
		expect(wrapper.find('.admin-empty-state').exists()).toBe(true)
		expect(wrapper.find('.admin-empty-state__title').text()).toContain('No invite links yet')
		expect(wrapper.find('.admin-table').exists()).toBe(false)
	})

	it('renders the shared table when invite links exist', async () => {
		state.items = [{id: 1, name: 'Welcome', uses: 0, max_uses: null, teams: [], created: '2026-01-02T00:00:00Z'}]
		const wrapper = mountView()
		await flushPromises()

		expect(wrapper.find('.admin-table').exists()).toBe(true)
		expect(wrapper.findAll('tbody tr')).toHaveLength(1)
		expect(wrapper.text()).toContain('Welcome')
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
		expect(wrapper.find('.admin-empty-state').exists()).toBe(false)
	})
})
