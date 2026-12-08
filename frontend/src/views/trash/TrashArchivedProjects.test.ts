import {describe, it, expect, beforeEach, afterEach, vi} from 'vitest'
import {mount, flushPromises, type VueWrapper} from '@vue/test-utils'
import {createPinia, setActivePinia} from 'pinia'
import {createI18n} from 'vue-i18n'
import {createRouter, createMemoryHistory} from 'vue-router'
import type {Directive} from 'vue'

import type {ProjectResponse} from '@/client/queries/projects'
import en from '@/i18n/lang/en.json'
import {PERMISSIONS} from '@/constants/permissions'

const state = vi.hoisted(() => ({
	projects: [] as ProjectResponse[],
	isLoading: false,
	unarchive: vi.fn(async (project: ProjectResponse) => project),
}))

vi.mock('@/composables/useProjects', () => ({
	useProjects: () => ({
		projectsArray: state.projects,
		projects: Object.fromEntries(state.projects.map(project => [project.id, project])),
		isLoading: state.isLoading,
		getAncestors: (project: ProjectResponse) => [project],
	}),
}))

vi.mock('@/client/queries/projects', () => ({
	useUpdateProjectMutation: () => ({
		mutateAsync: state.unarchive,
		isPending: {value: false},
	}),
}))

import TrashArchivedProjects from '@/views/trash/TrashArchivedProjects.vue'

const i18n = createI18n({
	legacy: false,
	locale: 'en',
	messages: {en},
})

const cy: Directive<HTMLElement, string> = {
	mounted(el, {value}) {
		el.setAttribute('data-cy', value)
	},
}

let wrapper: VueWrapper | undefined

function makeProject(overrides: Partial<ProjectResponse> = {}): ProjectResponse {
	return {
		id: 1,
		title: 'Old Project',
		description: '',
		hex_color: '#3b82f6',
		identifier: 'OLD',
		is_archived: true,
		is_favorite: false,
		is_shared: false,
		parent_project_id: 0,
		position: 0,
		updated: '2026-12-05T10:00:00Z',
		views: [],
		max_permission: PERMISSIONS.ADMIN,
		owner: {id: 1, username: 'alice', name: 'Alice'},
		...overrides,
	} as ProjectResponse
}

async function mountArchived() {
	const pinia = createPinia()
	setActivePinia(pinia)
	const router = createRouter({
		history: createMemoryHistory(),
		routes: [
			{path: '/trash/archived', name: 'trash.archived', component: TrashArchivedProjects},
			{path: '/projects/:projectId', name: 'project.index', component: {template: '<div />'}},
		],
	})
	await router.push('/trash/archived')
	await router.isReady()

	wrapper = mount(TrashArchivedProjects, {
		global: {
			plugins: [pinia, i18n, router],
			directives: {cy, tooltip: {}},
			stubs: {
				Icon: {props: ['icon'], template: '<span class="icon-stub" />'},
				ColorBubble: {props: ['color'], template: '<span class="color-bubble-stub" />'},
			},
		},
	})
	await flushPromises()
	return wrapper
}

describe('TrashArchivedProjects', () => {
	beforeEach(() => {
		state.projects = []
		state.isLoading = false
		state.unarchive.mockClear()
	})

	afterEach(() => {
		wrapper?.unmount()
		wrapper = undefined
	})

	it('lists only archived projects with identifier, title and updated date', async () => {
		state.projects = [
			makeProject({id: 1, title: 'Old Project', identifier: 'OLD'}),
			makeProject({id: 2, title: 'Active Project', identifier: 'LIVE', is_archived: false}),
		]

		const view = await mountArchived()

		const rows = view.findAll('[data-cy="archivedProject"]')
		expect(rows).toHaveLength(1)
		expect(rows[0].text()).toContain('OLD')
		expect(rows[0].text()).toContain('Old Project')
		expect(rows[0].text()).toContain('Updated')
		expect(view.text()).not.toContain('Active Project')
	})

	it('renders an empty state when no project is archived', async () => {
		const view = await mountArchived()

		expect(view.find('[data-cy="archivedProjectsEmpty"]').exists()).toBe(true)
		expect(view.text()).toContain('There are no archived projects.')
	})

	it('shows a loading placeholder while the project list is loading', async () => {
		state.isLoading = true

		const view = await mountArchived()

		expect(view.find('[data-cy="archivedProjectsLoading"]').exists()).toBe(true)
		expect(view.find('[data-cy="archivedProjectsEmpty"]').exists()).toBe(false)
	})

	it('un-archives a project through the update mutation', async () => {
		state.projects = [makeProject()]

		const view = await mountArchived()
		await view.find('[data-cy="unarchiveProject"]').trigger('click')
		await flushPromises()

		expect(state.unarchive).toHaveBeenCalledOnce()
		expect(state.unarchive.mock.calls[0][0]).toMatchObject({id: 1, is_archived: false})
	})

	it('hides the un-archive control for projects the user cannot edit', async () => {
		state.projects = [makeProject({max_permission: PERMISSIONS.READ})]

		const view = await mountArchived()

		expect(view.find('[data-cy="archivedProject"]').exists()).toBe(true)
		expect(view.find('[data-cy="unarchiveProject"]').exists()).toBe(false)
	})
})
