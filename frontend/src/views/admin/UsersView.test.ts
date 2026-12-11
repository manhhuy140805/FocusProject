import {beforeEach, describe, expect, it, vi} from 'vitest'
import {flushPromises, mount} from '@vue/test-utils'
import {createI18n} from 'vue-i18n'
import {createPinia} from 'pinia'
import {QueryClient, VueQueryPlugin} from '@tanstack/vue-query'

import UsersView from './UsersView.vue'
import en from '@/i18n/lang/en.json'

const users = [
	{id: 1, username: 'sam', name: 'Sam Smith', email: 'sam@example.com', status: 0, is_admin: true, created: '2026-01-02T00:00:00Z'},
	{id: 2, username: 'alex', name: 'Alex Doe', email: 'alex@example.com', status: 2, is_admin: false, created: '2026-01-03T00:00:00Z'},
]

const state = vi.hoisted(() => ({
	items: [] as Array<Record<string, unknown>>,
	error: null as Error | null,
	pending: false,
}))

vi.mock('@/client/queries/admin', async () => {
	const {queryOptions} = await import('@tanstack/vue-query')
	const mutation = () => ({mutate: vi.fn(), mutateAsync: vi.fn(), isPending: {value: false}})
	return {
		adminUsersQuery: () => queryOptions({
			queryKey: ['admin-users-test'],
			queryFn: async () => {
				if (state.pending) return new Promise(() => {})
				if (state.error) throw state.error
				return {items: state.items, total_pages: 1, total: state.items.length}
			},
		}),
		useCreateAdminUserMutation: mutation,
		useUpdateAdminUserMutation: mutation,
		useSetAdminUserPasswordMutation: mutation,
		useResetAdminUserPasswordMutation: mutation,
		useDeleteAdminUserMutation: mutation,
	}
})
vi.mock('@/stores/auth', () => ({useAuthStore: () => ({info: {id: 99}})}))
vi.mock('@/message', () => ({success: vi.fn(), error: vi.fn()}))

const i18n = createI18n({legacy: false, locale: 'en', messages: {en}})
const Passthrough = {template: '<div><slot /></div>'}

function mountView() {
	return mount(UsersView, {
		global: {
			plugins: [
				createPinia(),
				i18n,
				[VueQueryPlugin, {queryClient: new QueryClient({defaultOptions: {queries: {retry: false}}})}],
			],
			directives: {cy: {}},
			stubs: {
				Card: Passthrough,
				Modal: true,
				User: {props: ['user'], template: '<span class="user">{{ user.name }}</span>'},
				TimeDisplay: {props: ['date'], template: '<time>{{ date }}</time>'},
				BreakableText: {props: ['text'], template: '<span>{{ text }}</span>'},
				XButton: {template: '<button type="button" v-bind="$attrs"><slot /></button>'},
				Icon: true,
				FormField: Passthrough,
				FormInput: true,
				FormSelect: true,
				FormCheckbox: true,
				PaginationEmit: true,
			},
		},
	})
}

describe('UsersView', () => {
	beforeEach(() => {
		state.items = users
		state.error = null
		state.pending = false
	})

	it('renders the admin member table with the shared table pattern', async () => {
		const wrapper = mountView()
		await flushPromises()

		expect(wrapper.findAll('thead th').map(th => th.text())).toEqual([
			'Name',
			'Username',
			'Email address',
			'Status',
			'Joined',
			'Actions',
		])
		expect(wrapper.findAll('tbody tr')).toHaveLength(2)
		expect(wrapper.text()).toContain('Sam Smith')
		expect(wrapper.text()).toContain('sam@example.com')
		expect(wrapper.findAll('tbody tr')[1].text()).toContain('Disabled')
		expect(wrapper.find('.admin-users__search').exists()).toBe(true)
		expect(wrapper.find('.admin-users__add').exists()).toBe(true)
	})

	it('renders the Plane page header with a count and the shared admin table', async () => {
		const wrapper = mountView()
		await flushPromises()

		expect(wrapper.find('.admin-page-header').exists()).toBe(true)
		expect(wrapper.find('.admin-page-header__title').text()).toContain('Users')
		expect(wrapper.find('.admin-page-header__count').text()).toBe('2')
		expect(wrapper.find('.admin-table').exists()).toBe(true)
	})

	it('renders status chips and an admin badge in the member rows', async () => {
		const wrapper = mountView()
		await flushPromises()

		const rows = wrapper.findAll('tbody tr')
		expect(rows[0].find('.admin-users__admin-badge').exists()).toBe(true)
		expect(rows[0].find('.admin-users__status').text()).toBe('Active')
		expect(rows[0].find('.admin-users__status').classes()).toContain('is-active')
		expect(rows[1].find('.admin-users__admin-badge').exists()).toBe(false)
		expect(rows[1].find('.admin-users__status').text()).toBe('Disabled')
		expect(rows[1].find('.admin-users__status').classes()).toContain('is-disabled')
	})

	it('renders a real empty state instead of an empty table', async () => {
		state.items = []
		const wrapper = mountView()
		await flushPromises()

		expect(wrapper.find('.admin-empty-state').exists()).toBe(true)
		expect(wrapper.find('.admin-empty-state__title').exists()).toBe(true)
		expect(wrapper.find('.admin-empty-state__icon').exists()).toBe(true)
		expect(wrapper.find('.admin-table').exists()).toBe(false)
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
