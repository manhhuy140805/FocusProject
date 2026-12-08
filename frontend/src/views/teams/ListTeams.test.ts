import {describe, expect, it, vi} from 'vitest'
import {mount} from '@vue/test-utils'
import {createI18n} from 'vue-i18n'
import {createMemoryHistory, createRouter} from 'vue-router'
import {createPinia} from 'pinia'

import ListTeams from './ListTeams.vue'
import en from '@/i18n/lang/en.json'

const state = vi.hoisted(() => ({
	teams: [] as Array<{id: number, name: string, description?: string, created?: string, members?: unknown[]}>,
	fetching: false,
}))

vi.mock('@/composables/useTeams', async () => {
	const {computed} = await import('vue')
	return {
		useTeamsPage: () => ({
			teams: computed(() => state.teams),
			totalPages: computed(() => 1),
			isFetching: computed(() => state.fetching),
		}),
	}
})
vi.mock('@/composables/useTitle', () => ({useTitle: vi.fn()}))
vi.mock('@/composables/useClampedPage', () => ({useClampedPage: vi.fn()}))

const i18n = createI18n({legacy: false, locale: 'en', messages: {en}})

async function mountPage() {
	const router = createRouter({
		history: createMemoryHistory(),
		routes: [
			{path: '/teams', name: 'teams.index', component: ListTeams},
			{path: '/teams/new', name: 'teams.create', component: {template: '<div />'}},
			{path: '/teams/:id', name: 'teams.edit', component: {template: '<div />'}},
		],
	})
	await router.push('/teams')
	await router.isReady()

	return mount(ListTeams, {
		global: {
			plugins: [createPinia(), i18n, router],
			stubs: {Icon: true, Pagination: true},
		},
	})
}

describe('ListTeams', () => {
	it('renders teams as a table with a page header and create action', async () => {
		state.teams = [
			{id: 1, name: 'Engineering', description: 'Builders', created: '2026-01-01T00:00:00Z', members: [{}, {}]},
			{id: 2, name: 'Design', description: '', created: '2026-01-02T00:00:00Z', members: []},
		]
		state.fetching = false
		const wrapper = await mountPage()

		expect(wrapper.find('h1').text()).toBe('Teams')
		expect(wrapper.findAll('thead th').map(th => th.text())).toEqual(['Team', 'Description', 'Members', 'Created', 'Actions'])
		expect(wrapper.findAll('tbody tr')).toHaveLength(2)
		expect(wrapper.text()).toContain('Engineering')
		expect(wrapper.text()).toContain('Builders')
		expect(wrapper.find('a[href="/teams/1"]').exists()).toBe(true)
		expect(wrapper.findAll('tbody tr')[0].text()).toContain('2')
	})

	it('shows a real empty state when there are no teams', async () => {
		state.teams = []
		state.fetching = false
		const wrapper = await mountPage()

		expect(wrapper.find('table').exists()).toBe(false)
		expect(wrapper.text()).toContain('You are currently not part of any teams.')
	})
})
