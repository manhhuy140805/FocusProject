import {describe, it, expect, beforeEach, afterEach, vi} from 'vitest'
import {mount, flushPromises, type VueWrapper} from '@vue/test-utils'
import {createPinia, setActivePinia} from 'pinia'
import {createI18n} from 'vue-i18n'
import {createRouter, createMemoryHistory} from 'vue-router'
import {VueQueryPlugin} from '@tanstack/vue-query'

import ListProjects from '@/views/project/ListProjects.vue'
import {queryClient as appQueryClient} from '@/client/queryClient'
import {projectKeys} from '@/client/queries/projects'
import type {Project} from '@/client/generated'
import {PERMISSIONS} from '@/constants/permissions'
import en from '@/i18n/lang/en.json'

const sdk = vi.hoisted(() => ({
	projectsList: vi.fn(async () => ({
		data: {
			items: [] as Project[],
			total: 0,
			page: 1,
			per_page: 50,
			total_pages: 1,
		},
	})),
	usersAvatarGet: vi.fn(async () => ({data: ''})),
	projectTicketsList: vi.fn(),
	projectUsersList: vi.fn(),
	ticketsList: vi.fn(),
}))

vi.mock('@/client/generated', () => sdk)

const i18n = createI18n({
	legacy: false,
	locale: 'en',
	messages: {en},
})

const StubView = {template: '<div>stub</div>'}

let wrapper: VueWrapper | undefined

function makeRawProject(overrides: Partial<Project> = {}): Project {
	return {
		id: 1,
		title: 'Alpha Project',
		description: 'First project',
		hex_color: '#3b82f6',
		identifier: 'ALPHA',
		is_archived: false,
		is_favorite: false,
		is_shared: false,
		parent_project_id: 0,
		position: 0,
		updated: '2026-12-05T10:00:00Z',
		views: [],
		max_permission: PERMISSIONS.ADMIN,
		owner: {
			id: 1,
			username: 'alice',
			name: 'Alice',
		},
		...overrides,
	}
}

async function seedProjects(items: Project[]) {
	sdk.projectsList.mockResolvedValue({
		data: {
			items,
			total: items.length,
			page: 1,
			per_page: 50,
			total_pages: 1,
		},
	})
	await appQueryClient.resetQueries({queryKey: projectKeys.list()})
}

async function mountListProjects() {
	setActivePinia(createPinia())
	const router = createRouter({
		history: createMemoryHistory(),
		routes: [
			{path: '/projects', name: 'projects.index', component: StubView},
			{path: '/projects/new', name: 'project.create', component: StubView},
			{path: '/filters/new', name: 'filters.create', component: StubView},
			{path: '/projects/:projectId', name: 'project.index', component: StubView},
		],
	})
	await router.push('/projects')
	await router.isReady()

	wrapper = mount(ListProjects, {
		global: {
			plugins: [
				i18n,
				router,
				[VueQueryPlugin, {queryClient: appQueryClient}],
			],
			directives: {
				cy: {},
				tooltip: {},
			},
			stubs: {
				Icon: {
					props: ['icon'],
					template: '<span class="icon-stub" />',
				},
				XButton: {
					props: ['to', 'icon'],
					emits: ['click'],
					template: '<a v-if="to" class="x-button-stub" :href="typeof to === \'string\' ? to : to.name"><slot /></a><button v-else type="button" class="x-button-stub" @click="$emit(\'click\')"><slot /></button>',
				},
				ProjectSettingsDropdown: {
					props: ['project'],
					template: '<div class="settings-dropdown-stub" />',
				},
				UserAvatar: {
					props: ['user', 'size', 'alt'],
					template: '<span class="user-avatar-stub" />',
				},
			},
		},
	})

	await flushPromises()
	return wrapper
}

describe('ListProjects', () => {
	beforeEach(() => {
		localStorage.clear()
		vi.clearAllMocks()
	})

	afterEach(() => {
		wrapper?.unmount()
		wrapper = undefined
		appQueryClient.clear()
	})

	it('renders projects, count badge, and action links', async () => {
		await seedProjects([
			makeRawProject({id: 1, title: 'Alpha Project', identifier: 'ALPHA'}),
			makeRawProject({id: 2, title: 'Beta Project', identifier: 'BETA'}),
		])

		const view = await mountListProjects()

		expect(view.find('.projects-count').text()).toBe('2')
		expect(view.findAll('.project-card')).toHaveLength(2)
		expect(view.text()).toContain('Alpha Project')
		expect(view.text()).toContain('Beta Project')
		expect(view.find('.action-buttons').text()).toContain('New project')
		expect(view.find('.action-buttons').text()).toContain('New Saved Filter')
	})

	it('renders identifier, owner, favorite state, parent breadcrumb and archived badge without per-card requests', async () => {
		await seedProjects([
			makeRawProject({id: 1, title: 'Alpha Project', identifier: 'ALPHA', is_favorite: true}),
			makeRawProject({id: 2, title: 'Child Project', identifier: 'CHILD', parent_project_id: 1}),
			makeRawProject({id: 3, title: 'Old Project', identifier: 'OLD', is_archived: true}),
		])

		const view = await mountListProjects()

		expect(view.text()).toContain('ALPHA')
		expect(view.text()).toContain('CHILD')
		expect(view.text()).toContain('Alice')
		expect(view.find('.favorite.is-favorite').exists()).toBe(true)
		expect(view.find('.project-parent').text()).toContain('Alpha Project')
		expect(view.text()).not.toContain('Old Project')

		await view.find('input[type="checkbox"]').setValue(true)
		await flushPromises()
		expect(view.text()).toContain('Old Project')
		expect(view.find('.is-archived').exists()).toBe(true)

		expect(sdk.projectsList).toHaveBeenCalledTimes(1)
		expect(sdk.projectTicketsList).not.toHaveBeenCalled()
		expect(sdk.projectUsersList).not.toHaveBeenCalled()
		expect(sdk.ticketsList).not.toHaveBeenCalled()
	})

	it('filters projects by title or identifier and shows EmptyState when search has no matches', async () => {
		await seedProjects([
			makeRawProject({id: 1, title: 'Alpha Project', identifier: 'ALPHA'}),
			makeRawProject({id: 2, title: 'Beta Project', identifier: 'BETA'}),
		])

		const view = await mountListProjects()
		const searchInput = view.find('input.projects-search__input')

		await searchInput.setValue('beta')
		expect(view.findAll('.project-card')).toHaveLength(1)
		expect(view.text()).toContain('Beta Project')

		await searchInput.setValue('alpha')
		expect(view.findAll('.project-card')).toHaveLength(1)
		expect(view.text()).toContain('Alpha Project')

		await searchInput.setValue('nonexistent')
		expect(view.findAll('.project-card')).toHaveLength(0)
		expect(view.find('.ui-empty-state').exists()).toBe(true)
		expect(view.text()).toContain('No matching projects')

		await view.find('.ui-empty-state__actions button').trigger('click')
		expect(view.findAll('.project-card')).toHaveLength(2)
	})

	it('toggles showArchived and persists state in localStorage', async () => {
		await seedProjects([
			makeRawProject({id: 1, title: 'Active Project', is_archived: false}),
			makeRawProject({id: 2, title: 'Old Project', is_archived: true}),
		])

		const view = await mountListProjects()
		expect(view.findAll('.project-card')).toHaveLength(1)
		expect(view.text()).not.toContain('Old Project')

		const checkbox = view.find('input[type="checkbox"]')
		await checkbox.setValue(true)
		await flushPromises()

		expect(view.findAll('.project-card')).toHaveLength(2)
		expect(view.text()).toContain('Old Project')
		expect(localStorage.getItem('showArchived')).toBe('true')
	})

	it('renders EmptyState when there are no projects', async () => {
		await seedProjects([])

		const view = await mountListProjects()
		expect(view.findAll('.project-card')).toHaveLength(0)
		expect(view.find('.ui-empty-state').exists()).toBe(true)
		expect(view.text()).toContain('No projects yet')
	})
})
