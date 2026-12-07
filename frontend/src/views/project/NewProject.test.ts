import {describe, it, expect, beforeEach, afterEach, vi} from 'vitest'
import {mount, flushPromises, type VueWrapper} from '@vue/test-utils'
import {createPinia, setActivePinia} from 'pinia'
import {createI18n} from 'vue-i18n'
import {createRouter, createMemoryHistory, type Router} from 'vue-router'
import {QueryClient, VueQueryPlugin} from '@tanstack/vue-query'

import NewProject from '@/views/project/NewProject.vue'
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
	projectsCreate: vi.fn(async ({body}: {body: Record<string, unknown>}) => ({
		data: {
			id: 42,
			title: body.title,
			identifier: body.identifier ?? '',
			description: body.description ?? '',
			hex_color: body.hex_color ?? '',
			is_archived: false,
			is_favorite: false,
			parent_project_id: body.parent_project_id ?? 0,
			position: 0,
			updated: '2026-12-07T10:00:00Z',
			views: [],
		},
	})),
	usersAvatarGet: vi.fn(async () => ({data: ''})),
}))

vi.mock('@/client/generated', () => sdk)

vi.mock('@/components/input/AsyncEditor', () => ({
	default: {
		name: 'Editor',
		props: ['modelValue', 'id', 'placeholder', 'disabled'],
		emits: ['update:modelValue'],
		template: '<textarea class="editor-stub" :value="modelValue" @input="$emit(\'update:modelValue\', $event.target.value)" />',
	},
}))

const i18n = createI18n({
	legacy: false,
	locale: 'en',
	messages: {en},
})

const StubView = {template: '<div>stub</div>'}

let wrapper: VueWrapper | undefined
let queryClient: QueryClient | undefined
let router: Router | undefined

function makeRawProject(overrides: Partial<Project> = {}): Project {
	return {
		id: 100,
		title: 'Parent Project',
		description: '',
		hex_color: '#3b82f6',
		identifier: 'PARENT',
		is_archived: false,
		is_favorite: false,
		parent_project_id: 0,
		position: 0,
		updated: '2026-12-05T10:00:00Z',
		views: [],
		max_permission: PERMISSIONS.ADMIN,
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
	await queryClient?.resetQueries({queryKey: projectKeys.list()})
}

async function mountNewProject(props: {parentProjectId?: number} = {}) {
	setActivePinia(createPinia())
	queryClient = new QueryClient({
		defaultOptions: {
			queries: {retry: false},
			mutations: {retry: false},
		},
	})

	router = createRouter({
		history: createMemoryHistory(),
		routes: [
			{path: '/projects', name: 'projects.index', component: StubView},
			{path: '/projects/new', name: 'project.create', component: StubView},
			{path: '/projects/:parentProjectId/new', name: 'project.createFromParent', component: StubView},
			{path: '/projects/:projectId(\\d+)', name: 'project.index', component: StubView},
		],
	})
	await router.push(props.parentProjectId ? `/projects/${props.parentProjectId}/new` : '/projects/new')
	await router.isReady()

	wrapper = mount(NewProject, {
		props,
		global: {
			plugins: [
				i18n,
				router,
				[VueQueryPlugin, {queryClient}],
			],
			directives: {
				focus: {},
				tooltip: {},
			},
			// CreateEdit resolves Card/Modal/XButton through the app-level
			// component registry, so the test provides lightweight stand-ins.
			components: {
				Modal: {
					props: ['ariaLabel'],
					template: '<div class="modal-stub"><slot /></div>',
				},
				Card: {
					props: ['title'],
					template: '<div class="card-stub"><p class="card-header-title">{{ title }}</p><slot /><footer class="card-footer"><slot name="footer" /></footer></div>',
				},
				XButton: {
					props: ['variant', 'disabled', 'icon', 'loading'],
					emits: ['click'],
					template: '<button class="button" type="button" @click="$emit(\'click\', $event)"><slot /></button>',
				},
			},
			stubs: {
				Icon: {
					props: ['icon'],
					template: '<span class="icon-stub" :data-icon="String(icon)" />',
				},
				ProjectSearch: {
					props: ['modelValue'],
					template: '<div class="project-search-stub" />',
				},
			},
		},
	})

	await flushPromises()
	return wrapper
}

function submitButton(view: VueWrapper) {
	return view.findAll('button').find(button => button.text().includes('Create project'))
}

describe('NewProject', () => {
	beforeEach(() => {
		vi.clearAllMocks()
	})

	afterEach(() => {
		wrapper?.unmount()
		wrapper = undefined
		queryClient?.clear()
		queryClient = undefined
		router = undefined
	})

	it('renders the create-project dialog with title, identifier, description, color and parent fields', async () => {
		await seedProjects([makeRawProject()])
		const view = await mountNewProject()

		expect(view.find('.project-create__cover').exists()).toBe(true)
		expect(view.find('input[name="projectTitle"]').exists()).toBe(true)
		expect(view.find('input[name="projectIdentifier"]').exists()).toBe(true)
		expect(view.find('.editor-stub').exists()).toBe(true)
		expect(view.find('input[type="color"]').exists()).toBe(true)
		expect(view.find('.project-search-stub').exists()).toBe(true)
		expect(view.text()).toContain('New project')
		expect(submitButton(view)?.exists()).toBe(true)
	})

	it('shows an inline error for an empty title and does not submit', async () => {
		await seedProjects([])
		const view = await mountNewProject()

		await submitButton(view)!.trigger('click')
		await flushPromises()

		expect(view.text()).toContain('Please specify a title.')
		expect(sdk.projectsCreate).not.toHaveBeenCalled()

		await view.find('input[name="projectTitle"]').setValue('Recovered Project')
		await submitButton(view)!.trigger('click')
		await flushPromises()
		expect(sdk.projectsCreate).toHaveBeenCalledTimes(1)
	})

	it('shows an inline error when the title is longer than 250 characters and does not submit', async () => {
		await seedProjects([])
		const view = await mountNewProject()

		await view.find('input[name="projectTitle"]').setValue('a'.repeat(251))
		await submitButton(view)!.trigger('click')
		await flushPromises()

		expect(view.text()).toContain('250 characters or less')
		expect(sdk.projectsCreate).not.toHaveBeenCalled()
	})

	it('shows an inline error when the identifier is longer than 10 characters and does not submit', async () => {
		await seedProjects([])
		const view = await mountNewProject()

		await view.find('input[name="projectTitle"]').setValue('Gamma')
		await view.find('input[name="projectIdentifier"]').setValue('TOO-LONG-ID')
		await submitButton(view)!.trigger('click')
		await flushPromises()

		expect(view.text()).toContain('10 characters or less')
		expect(sdk.projectsCreate).not.toHaveBeenCalled()
	})

	it('creates a project with title, identifier, color and description', async () => {
		await seedProjects([])
		const view = await mountNewProject()

		await view.find('input[name="projectTitle"]').setValue('Gamma Project')
		await view.find('input[name="projectIdentifier"]').setValue('GAMMA')
		await view.find('input[type="color"]').setValue('#ff0055')
		await view.find('.editor-stub').setValue('<p>Ship the gamma release</p>')
		await submitButton(view)!.trigger('click')
		await flushPromises()

		expect(sdk.projectsCreate).toHaveBeenCalledTimes(1)
		expect(sdk.projectsCreate).toHaveBeenCalledWith({
			body: expect.objectContaining({
				title: 'Gamma Project',
				identifier: 'GAMMA',
				hex_color: 'ff0055',
				description: '<p>Ship the gamma release</p>',
			}),
		})
		expect(router?.currentRoute.value.name).toBe('project.index')
		expect(router?.currentRoute.value.params.projectId).toBe('42')
	})

	it('creates the project under the parent project from /projects/:parentProjectId/new', async () => {
		await seedProjects([makeRawProject({id: 100})])
		const view = await mountNewProject({parentProjectId: 100})

		await view.find('input[name="projectTitle"]').setValue('Child Project')
		await submitButton(view)!.trigger('click')
		await flushPromises()

		expect(sdk.projectsCreate).toHaveBeenCalledTimes(1)
		expect(sdk.projectsCreate).toHaveBeenCalledWith({
			body: expect.objectContaining({
				title: 'Child Project',
				parent_project_id: 100,
			}),
		})
	})
})
