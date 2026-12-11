import {beforeEach, describe, expect, it, vi} from 'vitest'
import {flushPromises, mount} from '@vue/test-utils'
import {createI18n} from 'vue-i18n'
import {createPinia} from 'pinia'
import {QueryClient, VueQueryPlugin} from '@tanstack/vue-query'

import ProjectsView from './ProjectsView.vue'
import en from '@/i18n/lang/en.json'

const state = vi.hoisted(() => ({
	items: [] as Array<Record<string, unknown>>,
}))

const allProjects = [
	{
		id: 1,
		title: 'Alpha project',
		owner: {id: 1, username: 'admin', name: 'Admin'},
		created: '2026-01-02T00:00:00Z',
		updated: '2026-01-02T00:00:00Z',
	},
	{
		id: 2,
		title: 'Beta project',
		owner: {id: 1, username: 'admin', name: 'Admin'},
		created: '2026-01-03T00:00:00Z',
		updated: '2026-01-03T00:00:00Z',
	},
]

vi.mock('@/client/queries/admin', async () => {
	const {queryOptions} = await import('@tanstack/vue-query')
	return {
		adminProjectsQuery: () => queryOptions({
			queryKey: ['admin-projects-visual-test'],
			queryFn: async () => ({items: state.items, total_pages: 1, total: state.items.length}),
		}),
		adminUserSearchQuery: () => queryOptions({
			queryKey: ['admin-user-search-visual-test'],
			queryFn: async () => ({items: [], total_pages: 0, total: 0}),
		}),
		useReassignAdminProjectMutation: () => ({mutate: vi.fn(), mutateAsync: vi.fn(), isPending: {value: false}}),
	}
})

const makeI18n = () => createI18n({legacy: false, locale: 'en', messages: {en}})
const Passthrough = {template: '<div><slot /></div>'}

function mountView() {
	return mount(ProjectsView, {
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
				FormField: Passthrough,
				Multiselect: true,
				FormInput: true,
				FormCheckbox: true,
				Sort: true,
				User: true,
				ProjectSettingsDropdown: Passthrough,
				DropdownItem: true,
				TimeDisplay: true,
				PaginationEmit: true,
				XButton: {template: '<button type="button" v-bind="$attrs"><slot /></button>'},
				Icon: true,
			},
		},
	})
}

describe('ProjectsView', () => {
	beforeEach(() => {
		state.items = allProjects
	})

	it('renders the Plane page header and the shared admin table', async () => {
		const wrapper = mountView()
		await flushPromises()

		expect(wrapper.find('.admin-page-header').exists()).toBe(true)
		expect(wrapper.find('.admin-page-header__title').text()).toContain('Projects')
		expect(wrapper.find('.admin-table').exists()).toBe(true)
		expect(wrapper.findAll('tbody tr')).toHaveLength(2)
		expect(wrapper.findAll('tbody tr')[0].text()).toContain('Alpha project')
	})

	it('renders a real empty state when no project matches', async () => {
		state.items = []
		const wrapper = mountView()
		await flushPromises()

		expect(wrapper.find('.admin-empty-state').exists()).toBe(true)
		expect(wrapper.find('.admin-table').exists()).toBe(false)
	})
})
