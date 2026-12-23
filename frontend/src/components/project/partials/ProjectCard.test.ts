import {describe, it, expect, beforeEach, afterEach, vi} from 'vitest'
import {mount, flushPromises, type VueWrapper} from '@vue/test-utils'
import {createPinia, setActivePinia} from 'pinia'
import {createI18n} from 'vue-i18n'
import {createRouter, createMemoryHistory} from 'vue-router'
import {QueryClient, VueQueryPlugin} from '@tanstack/vue-query'

import ProjectCard from '@/components/project/partials/ProjectCard.vue'
import type {ProjectResponse} from '@/client/queries/projects'
import {PERMISSIONS} from '@/constants/permissions'
import en from '@/i18n/lang/en.json'

const sdk = vi.hoisted(() => ({
	patchProjectsRead: vi.fn(async () => ({
		data: {
			id: 1,
			title: 'Alpha Project',
			is_favorite: true,
		},
	})),
	projectsUpdate: vi.fn(async () => ({data: {}})),
	ticketsList: vi.fn(),
	projectTicketsList: vi.fn(),
	projectUsersList: vi.fn(),
	usersAvatarGet: vi.fn(async () => ({data: ''})),
}))

vi.mock('@/client/generated', () => sdk)

const i18n = createI18n({
	legacy: false,
	locale: 'en',
	messages: {en},
})

const StubView = {template: '<div>stub</div>'}

let wrapper: VueWrapper | undefined
let queryClient: QueryClient | undefined

function makeProject(overrides: Partial<ProjectResponse> = {}): ProjectResponse {
	return {
		id: 1,
		title: 'Alpha Project',
		description: '<p>Build <strong>core</strong> features</p>',
		hex_color: '#3b82f6',
		identifier: 'ALPHA',
		is_archived: false,
		is_favorite: false,
		is_shared: false,
		parent_project_id: 0,
		position: 0,
		updated: '2026-12-05T10:00:00Z',
		owner: {
			id: 1,
			username: 'alice',
			name: 'Alice',
		},
		views: [
			{id: 10, title: 'List', view_kind: 'list', position: 0},
			{id: 11, title: 'Kanban', view_kind: 'kanban', position: 1},
		],
		max_permission: PERMISSIONS.ADMIN,
		...overrides,
	}
}

async function mountCard(project: ProjectResponse, parentProject: ProjectResponse | null = null) {
	setActivePinia(createPinia())
	const router = createRouter({
		history: createMemoryHistory(),
		routes: [
			{path: '/', name: 'home', component: StubView},
			{path: '/projects/:projectId', name: 'project.index', component: StubView},
		],
	})
	await router.push('/')
	await router.isReady()

	queryClient = new QueryClient({
		defaultOptions: {
			queries: {retry: false},
		},
	})

	wrapper = mount(ProjectCard, {
		props: {project, parentProject},
		global: {
			plugins: [
				i18n,
				router,
				[VueQueryPlugin, {queryClient}],
			],
			directives: {
				tooltip: {},
			},
			stubs: {
				Icon: {
					props: ['icon'],
					template: '<span class="icon-stub" :data-icon="String(icon)" />',
				},
				ProjectSettingsDropdown: {
					props: ['project'],
					template: '<div class="settings-dropdown-stub" />',
				},
				UserAvatar: {
					props: ['user', 'size', 'alt'],
					template: '<span class="user-avatar-stub" :data-username="user?.username" :data-alt="alt" />',
				},
			},
		},
	})

	await flushPromises()
	return wrapper
}

describe('ProjectCard', () => {
	beforeEach(() => {
		vi.clearAllMocks()
	})

	afterEach(() => {
		wrapper?.unmount()
		wrapper = undefined
		queryClient?.clear()
		queryClient = undefined
	})

	it('renders title, identifier, plain-text description, owner avatar, owner name, updated time, and view pills without extra API calls', async () => {
		const card = await mountCard(makeProject())

		expect(card.text()).toContain('Alpha Project')
		expect(card.text()).toContain('ALPHA')
		expect(card.find('.project-description').text()).toBe('Build core features')
		expect(card.find('.project-description').html()).not.toContain('<strong>')
		expect(card.find('.user-avatar-stub').attributes('data-username')).toBe('alice')
		expect(card.find('.project-owner-name').text()).toBe('Alice')
		expect(card.find('time.project-updated').attributes('datetime')).toBe('2026-12-05T10:00:00Z')
		expect(card.findAll('.project-view-pill')).toHaveLength(2)
		expect(card.find('.project-card__cover').attributes('style')).toContain('#3b82f6')
		expect(card.find('.project-card__badge').attributes('style')).toContain('#3b82f6')
		expect(sdk.ticketsList).not.toHaveBeenCalled()
		expect(sdk.projectTicketsList).not.toHaveBeenCalled()
		expect(sdk.projectUsersList).not.toHaveBeenCalled()
	})

	it('renders a parent breadcrumb from the resolved parent project', async () => {
		const parent = makeProject({id: 9, title: 'Platform', identifier: 'PLAT'})
		const card = await mountCard(makeProject({parent_project_id: 9}), parent)

		expect(card.find('.project-parent').exists()).toBe(true)
		expect(card.find('.project-parent').text()).toContain('Platform')
	})

	it('does not render a parent breadcrumb for a top-level project', async () => {
		const card = await mountCard(makeProject({parent_project_id: 0}))

		expect(card.find('.project-parent').exists()).toBe(false)
	})

	it('toggles favorite on normal non-archived projects and hides favorite on archived or pseudo-projects', async () => {
		const normalCard = await mountCard(makeProject({id: 5, is_favorite: false}))
		const favButton = normalCard.find('button.favorite')
		expect(favButton.exists()).toBe(true)
		await favButton.trigger('click')
		await flushPromises()
		expect(sdk.patchProjectsRead).toHaveBeenCalledTimes(1)

		normalCard.unmount()

		const archivedCard = await mountCard(makeProject({id: 6, is_archived: true}))
		expect(archivedCard.find('button.favorite').exists()).toBe(false)
		expect(archivedCard.find('.is-archived').exists()).toBe(true)

		archivedCard.unmount()

		const favoritesPseudo = await mountCard(makeProject({id: -1, title: 'Favorites'}))
		expect(favoritesPseudo.find('button.favorite').exists()).toBe(false)

		favoritesPseudo.unmount()

		const savedFilterPseudo = await mountCard(makeProject({id: -2, title: 'My Filter'}))
		expect(savedFilterPseudo.find('button.favorite').exists()).toBe(false)
	})

	it('hides ProjectSettingsDropdown when max_permission is READ or missing', async () => {
		const writableCard = await mountCard(makeProject({max_permission: PERMISSIONS.READ_WRITE}))
		expect(writableCard.find('.settings-dropdown-stub').exists()).toBe(true)
		writableCard.unmount()

		const readOnlyCard = await mountCard(makeProject({max_permission: PERMISSIONS.READ}))
		expect(readOnlyCard.find('.settings-dropdown-stub').exists()).toBe(false)
		readOnlyCard.unmount()

		const noPermCard = await mountCard(makeProject({max_permission: undefined}))
		expect(noPermCard.find('.settings-dropdown-stub').exists()).toBe(false)
	})
})
