import {defineComponent, nextTick} from 'vue'
import {shallowMount} from '@vue/test-utils'
import {beforeEach, describe, expect, it, vi} from 'vitest'

import {PERMISSIONS} from '@/constants/permissions'
import type {ProjectResponse} from '@/client/queries/projects'

const {currentProject, getViewQueryMock, resizeCallbacks} = vi.hoisted(() => ({
	currentProject: {value: null as ProjectResponse | null},
	getViewQueryMock: vi.fn((_viewId: number) => ({})),
	resizeCallbacks: [] as Array<() => void>,
}))

vi.mock('@/composables/useCurrentProject', () => ({
	useCurrentProject: () => ({currentProject}),
}))

vi.mock('@/stores/viewFilters', () => ({
	useViewFiltersStore: () => ({
		getViewQuery: getViewQueryMock,
	}),
}))

vi.mock('vue-i18n', async importOriginal => ({
	...await importOriginal<typeof import('vue-i18n')>(),
	useI18n: () => ({t: (key: string) => key}),
}))

vi.mock('@/composables/useTitle', () => ({useTitle: () => {}}))

vi.mock('@vueuse/core', async importOriginal => {
	const actual = await importOriginal<typeof import('@vueuse/core')>()
	return {
		...actual,
		useResizeObserver: (_target: unknown, cb: () => void) => {
			resizeCallbacks.push(cb)
			return {stop: () => {}}
		},
	}
})

import ProjectWrapper from './ProjectWrapper.vue'

const BaseButtonStub = defineComponent({
	name: 'BaseButton',
	props: {
		to: {
			type: [String, Object],
			default: undefined,
		},
	},
	template: '<a class="base-button-stub" :data-to="JSON.stringify(to)"><slot /></a>',
})

const IconStub = defineComponent({
	name: 'Icon',
	props: {
		icon: {
			type: [String, Array, Object],
			required: true,
		},
	},
	template: '<span class="icon-stub" :data-icon="String(icon)" />',
})

const DropdownStub = defineComponent({
	name: 'Dropdown',
	template: '<div class="dropdown-stub"><slot name="trigger" :toggleOpen="() => {}" :open="false" /><slot :close="() => {}" /></div>',
})

const DropdownItemStub = defineComponent({
	name: 'DropdownItem',
	props: {
		to: {
			type: [String, Object],
			default: undefined,
		},
		icon: {
			type: [String, Array, Object],
			default: undefined,
		},
	},
	template: '<div class="dropdown-item-stub" :data-icon="icon" :data-to="JSON.stringify(to)"><slot /></div>',
})

const MessageStub = defineComponent({
	name: 'Message',
	props: {
		variant: {
			type: String,
			default: undefined,
		},
	},
	template: '<div class="message-stub" :data-variant="variant"><slot /></div>',
})

function mountWrapper(projectId: number, viewId = 10) {
	return shallowMount(ProjectWrapper, {
		props: {
			isLoadingProject: false,
			projectId,
			viewId,
		},
		global: {
			mocks: {$t: (key: string) => key},
			directives: {
				tooltip: () => {},
			},
			stubs: {
				RouterLink: true,
				SwitchView: false,
				BaseButton: BaseButtonStub,
				Icon: IconStub,
				FontAwesomeIcon: IconStub,
				Dropdown: DropdownStub,
				DropdownItem: DropdownItemStub,
				Message: MessageStub,
				CustomTransition: false,
			},
		},
	})
}

function makeProject(overrides: Partial<ProjectResponse> = {}): ProjectResponse {
	return {
		id: 1,
		title: 'Test Project',
		identifier: 'TP',
		description: '<p>Project details</p>',
		hex_color: '#3366ff',
		is_archived: false,
		max_permission: PERMISSIONS.ADMIN,
		views: [
			{id: 10, title: 'List', view_kind: 'list'},
			{id: 11, title: 'Kanban', view_kind: 'kanban'},
		],
		...overrides,
	} as ProjectResponse
}

describe('ProjectWrapper', () => {
	beforeEach(() => {
		currentProject.value = null
		getViewQueryMock.mockReset()
		getViewQueryMock.mockReturnValue({})
		resizeCallbacks.length = 0
	})

	// The ticket detail modal renders a project view as its backdrop, where the project id can
	// resolve to NaN – the query then has no project to hand out.
	it('renders when the project is not loaded', () => {
		currentProject.value = null

		const wrapper = mountWrapper(NaN)

		expect(wrapper.find('.project-header').exists()).toBe(false)
		expect(wrapper.find('.switch-view-container').exists()).toBe(true)
		expect(wrapper.find('.switch-view').exists()).toBe(false)
	})

	it('renders the view switcher with view-kind icons for each view in project.views', () => {
		currentProject.value = makeProject({
			views: [
				{id: 10, title: 'List', view_kind: 'list'},
				{id: 11, title: 'Gantt', view_kind: 'gantt'},
				{id: 12, title: 'Table', view_kind: 'table'},
				{id: 13, title: 'Kanban', view_kind: 'kanban'},
			],
		})

		const wrapper = mountWrapper(1, 13)
		const buttons = wrapper.findAll('.switch-view-button')

		expect(buttons).toHaveLength(4)
		expect(buttons.map(btn => btn.find('.icon-stub').attributes('data-icon'))).toEqual([
			'list',
			'align-left',
			'table',
			'th',
		])
		expect(buttons[3].classes()).toContain('is-active')
		expect(buttons[0].classes()).not.toContain('is-active')
	})

	it('never fabricates a Kanban tab on Favorites pseudo-project (-1)', () => {
		currentProject.value = makeProject({
			id: -1,
			title: 'Favorites',
			identifier: '',
			description: '',
			max_permission: PERMISSIONS.READ,
			views: [
				{id: -1, title: 'List', view_kind: 'list'},
				{id: -2, title: 'Gantt', view_kind: 'gantt'},
				{id: -3, title: 'Table', view_kind: 'table'},
			],
		})

		const wrapper = mountWrapper(-1, -1)
		const buttons = wrapper.findAll('.switch-view-button')

		expect(buttons).toHaveLength(3)
		expect(buttons.map(btn => btn.find('.icon-stub').attributes('data-icon'))).toEqual([
			'list',
			'align-left',
			'table',
		])
		expect(wrapper.find('.project-header__badge.is-favorites-pseudo').exists()).toBe(true)
		expect(wrapper.find('.project-header__settings').exists()).toBe(false)
		expect(wrapper.find('.project-header__add-view-button').exists()).toBe(false)
	})

	it('preserves per-view query filters from useViewFiltersStore in view routes', () => {
		getViewQueryMock.mockImplementation((viewId: number) => {
			if (viewId === 11) {
				return {filter: 'done = true', sort: 'due_date:asc'}
			}
			return {}
		})

		currentProject.value = makeProject()
		const wrapper = mountWrapper(1, 10)
		const buttons = wrapper.findAll('.switch-view-button')

		expect(getViewQueryMock).toHaveBeenCalledWith(10)
		expect(getViewQueryMock).toHaveBeenCalledWith(11)
		expect(JSON.parse(buttons[1].attributes('data-to') ?? '{}')).toEqual({
			name: 'project.view',
			params: {projectId: 1, viewId: 11},
			query: {filter: 'done = true', sort: 'due_date:asc'},
		})
	})

	it('renders project identity, info button, add-view link, and settings dropdown by permission', () => {
		currentProject.value = makeProject({
			max_permission: PERMISSIONS.ADMIN,
		})
		const adminWrapper = mountWrapper(1, 10)

		expect(adminWrapper.find('.project-header__title').text()).toBe('Test Project')
		expect(adminWrapper.find('.project-header__identifier').text()).toBe('TP')
		expect(adminWrapper.find('.project-info-button').exists()).toBe(true)
		expect(adminWrapper.find('.project-header__add-view-button').exists()).toBe(true)
		expect(adminWrapper.find('.project-header__settings').exists()).toBe(true)

		currentProject.value = makeProject({
			description: '',
			max_permission: PERMISSIONS.READ,
		})
		const readWrapper = mountWrapper(1, 10)

		expect(readWrapper.find('.project-info-button').exists()).toBe(false)
		expect(readWrapper.find('.project-header__add-view-button').exists()).toBe(false)
		expect(readWrapper.find('.project-header__settings').exists()).toBe(false)
	})

	it('renders archived banner only when project.is_archived is true', () => {
		currentProject.value = makeProject({is_archived: true})
		const archivedWrapper = mountWrapper(1, 10)

		const banner = archivedWrapper.find('.project-archived-banner')
		expect(banner.exists()).toBe(true)
		expect(banner.attributes('data-variant')).toBe('warning')
		expect(banner.text()).toContain('project.archivedMessage')

		currentProject.value = makeProject({is_archived: false})
		const activeWrapper = mountWrapper(1, 10)
		expect(activeWrapper.find('.project-archived-banner').exists()).toBe(false)
	})

	it('switches to overflow dropdown when inline view buttons exceed container width', async () => {
		currentProject.value = makeProject({
			views: [
				{id: 10, title: 'List', view_kind: 'list'},
				{id: 11, title: 'Kanban', view_kind: 'kanban'},
			],
		})

		const rafSpy = vi.spyOn(window, 'requestAnimationFrame').mockImplementation(cb => {
			cb(0)
			return 0
		})

		const wrapper = mountWrapper(1, 10)
		const container = wrapper.find('.switch-view-container').element as HTMLElement
		const switchViewEl = wrapper.find('.switch-view').element as HTMLElement

		Object.defineProperty(container, 'clientWidth', {value: 150, configurable: true})
		Object.defineProperty(switchViewEl, 'scrollWidth', {value: 320, configurable: true})

		for (const cb of resizeCallbacks) {
			cb()
		}
		await nextTick()

		expect(wrapper.find('.switch-view-dropdown').exists()).toBe(true)
		expect(wrapper.find('div.switch-view').classes()).toContain('switch-view--hidden')
		const items = wrapper.findAll('.dropdown-item-stub')
		expect(items).toHaveLength(2)
		expect(items[0].attributes('data-icon')).toBe('list')
		expect(items[1].attributes('data-icon')).toBe('th')

		rafSpy.mockRestore()
	})
})
