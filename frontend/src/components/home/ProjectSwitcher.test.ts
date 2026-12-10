import {describe, it, expect, beforeEach, afterEach, vi} from 'vitest'
import {ref} from 'vue'
import {mount, flushPromises, type VueWrapper} from '@vue/test-utils'
import {setActivePinia, createPinia, type Pinia} from 'pinia'
import {createI18n} from 'vue-i18n'
import {createRouter, createMemoryHistory, type Router} from 'vue-router'

import ProjectSwitcher from '@/components/home/ProjectSwitcher.vue'
import type {ProjectResponse} from '@/client/queries/projects'
import en from '@/i18n/lang/en.json'

const mocks = vi.hoisted(() => ({
	currentProject: null as {value: ProjectResponse | null} | null,
	favorites: [] as ProjectResponse[],
	rootProjects: [] as ProjectResponse[],
}))

vi.mock('@/composables/useCurrentProject', () => {
	const currentProject = ref<ProjectResponse | null>(null)
	mocks.currentProject = currentProject
	return {
		useCurrentProject: () => ({
			currentProject,
		}),
	}
})

vi.mock('@/composables/useProjects', () => ({
	useProjects: () => ({
		favoriteProjects: mocks.favorites,
		notArchivedRootProjects: mocks.rootProjects,
		hasProjects: mocks.rootProjects.length > 0 || mocks.favorites.length > 0,
		isLoading: false,
	}),
}))

const i18n = createI18n({legacy: false, locale: 'en', messages: {en}})

const StubView = {template: '<div>stub</div>'}

let wrapper: VueWrapper | undefined
let pinia: Pinia
let router: Router

async function mountSwitcher() {
	router = createRouter({
		history: createMemoryHistory(),
		routes: [
			{path: '/', name: 'home', component: StubView},
			{path: '/projects', name: 'projects.index', component: StubView},
			{path: '/projects/new', name: 'project.create', component: StubView},
			{path: '/projects/:projectId', name: 'project.index', component: StubView},
			{path: '/user/settings', name: 'user.settings', component: StubView},
		],
	})
	await router.push('/')
	await router.isReady()

	wrapper = mount(ProjectSwitcher, {
		global: {
			plugins: [pinia, i18n, router],
			directives: {tooltip: {}},
			stubs: {
				Icon: true,
				Dropdown: {
					props: ['triggerLabel'],
					template: `<div class="dropdown-stub">
						<slot name="trigger" :toggle-open="() => {}" :open="true" />
						<slot :close="() => {}" />
					</div>`,
				},
				BaseButton: {
					props: ['to'],
					template: '<button type="button" v-bind="$attrs"><slot /></button>',
				},
			},
		},
	})
	await flushPromises()
	return wrapper
}

function project(id: number, title: string, extra: Partial<ProjectResponse> = {}): ProjectResponse {
	return {
		id,
		title,
		position: id,
		parent_project_id: 0,
		is_archived: false,
		is_favorite: false,
		hex_color: '',
		max_permission: 2,
		...extra,
	} as ProjectResponse
}

describe('ProjectSwitcher', () => {
	beforeEach(() => {
		pinia = createPinia()
		setActivePinia(pinia)
		mocks.currentProject!.value = null
		mocks.favorites = []
		mocks.rootProjects = []
	})

	afterEach(() => {
		wrapper?.unmount()
		wrapper = undefined
	})

	it('shows the current project, favorites, projects and settings shortcuts', async () => {
		const favorite = project(2, 'Favorites Project', {is_favorite: true})
		const work = project(1, 'Work')
		const personal = project(3, 'Personal')
		mocks.currentProject!.value = work
		mocks.favorites = [favorite]
		mocks.rootProjects = [work, personal]

		await mountSwitcher()

		expect(wrapper!.get('.project-switcher__trigger').text()).toContain('Work')
		expect(wrapper!.get('.project-switcher__title').text()).toBe('Work')
		expect(wrapper!.find('.project-switcher__current.is-current').exists()).toBe(true)

		const actions = wrapper!.findAll('.project-switcher__action').map(action => action.text())
		expect(actions).toContain(i18n.global.t('project.create.header'))
		expect(actions).toContain(i18n.global.t('user.settings.title'))

		const projectTitles = wrapper!.findAll('.project-switcher__project').map(item => item.text())
		expect(projectTitles).toEqual(['Favorites Project', 'Work', 'Personal'])
		expect(wrapper!.find('.project-switcher__empty').exists()).toBe(false)
	})

	it('falls back to the dashboard context when no project is open', async () => {
		mocks.rootProjects = [project(1, 'Work')]

		await mountSwitcher()

		expect(wrapper!.get('.project-switcher__title').text()).toBe(i18n.global.t('navigation.dashboard'))
		expect(wrapper!.findAll('.project-switcher__project')).toHaveLength(1)
	})

	it('renders an honest empty state when there are no projects', async () => {
		await mountSwitcher()

		expect(wrapper!.find('.project-switcher__empty').exists()).toBe(true)
		expect(wrapper!.find('.project-switcher__project').exists()).toBe(false)
	})
})
