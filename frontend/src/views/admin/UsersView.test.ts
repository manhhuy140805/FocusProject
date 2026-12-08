import {describe, expect, it, vi} from 'vitest'
import {flushPromises, mount} from '@vue/test-utils'
import {createI18n} from 'vue-i18n'
import {createPinia} from 'pinia'
import {QueryClient, VueQueryPlugin} from '@tanstack/vue-query'

import UsersView from './UsersView.vue'
import en from '@/i18n/lang/en.json'

const users = [
	{id: 1, username: 'sam', name: 'Sam Smith', email: 'sam@example.com', status: 0, created: '2026-01-02T00:00:00Z'},
	{id: 2, username: 'alex', name: 'Alex Doe', email: 'alex@example.com', status: 2, created: '2026-01-03T00:00:00Z'},
]

vi.mock('@/client/queries/admin', async () => {
	const {queryOptions} = await import('@tanstack/vue-query')
	const mutation = () => ({mutate: vi.fn(), mutateAsync: vi.fn(), isPending: {value: false}})
	return {
		adminUsersQuery: () => queryOptions({
			queryKey: ['admin-users-test'],
			queryFn: async () => ({items: users, total_pages: 1}),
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

describe('UsersView', () => {
	it('renders the admin member table with the shared table pattern', async () => {
		const wrapper = mount(UsersView, {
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
})
