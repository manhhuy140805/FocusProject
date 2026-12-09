import {describe, it, expect, vi} from 'vitest'
import {mount} from '@vue/test-utils'
import {defineComponent, h, nextTick, ref, type PropType} from 'vue'
import {createPinia, setActivePinia} from 'pinia'
import {createI18n} from 'vue-i18n'
import {createRouter, createMemoryHistory} from 'vue-router'
import {QueryClient, VueQueryPlugin} from '@tanstack/vue-query'
import draggable from 'zhyswan-vuedraggable'

import ProjectsNavigation from './ProjectsNavigation.vue'
import ProjectsNavigationItemReal from './ProjectsNavigationItem.vue'
import type {ProjectResponse} from '@/client/queries/projects'
import {PERMISSIONS} from '@/constants/permissions'
import en from '@/i18n/lang/en.json'

vi.mock('@/client/queries/projects', async importOriginal => ({
	...await importOriginal<typeof import('@/client/queries/projects')>(),
	useUpdateProjectMutation: () => ({mutateAsync: vi.fn()}),
	usePatchProjectFavoriteMutation: () => ({mutateAsync: vi.fn()}),
}))
vi.mock('@/client/queries/savedFilters', () => ({
	usePatchSavedFilterFavoriteMutation: () => ({mutateAsync: vi.fn()}),
}))
vi.mock('@/composables/useProjects', () => ({
	useProjects: () => ({
		projects: {},
		getChildProjects: () => [],
	}),
}))
vi.mock('@/composables/useCurrentProject', () => ({
	useCurrentProject: () => ({
		currentProject: ref({id: 10}),
	}),
}))

const ProjectsNavigationItem = defineComponent({
	props: {project: {type: Object as PropType<ProjectResponse>, required: true}},
	setup: props => () => h('li', {'data-project-id': props.project.id}),
})

function projects(...ids: number[]) {
	return ids.map(id => ({id, position: id}) as ProjectResponse)
}

function renderedIds(wrapper: ReturnType<typeof mount>) {
	return wrapper.findAll('li').map(li => Number(li.attributes('data-project-id')))
}

describe('ProjectsNavigation', () => {
	it('does not patch the list while Sortable owns its DOM', async () => {
		const errors: unknown[] = []
		const wrapper = mount(ProjectsNavigation, {
			props: {modelValue: projects(1, 2, 3, 4), canEditOrder: true},
			attachTo: document.body,
			global: {
				stubs: {ProjectsNavigationItem},
				config: {errorHandler: error => { errors.push(error) }},
			},
		})
		const list = wrapper.findComponent(draggable)

		list.vm.$emit('start')
		await nextTick()

		// Sortable moves the dragged node while it hovers over another list.
		const dragged = wrapper.find('li[data-project-id="2"]').element
		const originalParent = dragged.parentElement!
		const otherList = document.createElement('menu')
		document.body.appendChild(otherList)
		otherList.appendChild(dragged)

		// A refetch landing mid-drag moves 4 in front of the dragged node.
		await wrapper.setProps({modelValue: projects(1, 4, 2, 3)})

		expect(errors).toEqual([])

		// vuedraggable puts the node back on drop.
		originalParent.insertBefore(dragged, originalParent.children[1] ?? null)
		list.vm.$emit('end', {})
		await nextTick()
		await nextTick()

		expect(errors).toEqual([])
		expect(renderedIds(wrapper)).toEqual([1, 4, 2, 3])

		wrapper.unmount()
		otherList.remove()
	})

	it('marks negative-id pseudo projects as drag-disabled', () => {
		const wrapper = mount(ProjectsNavigation, {
			props: {
				modelValue: projects(-1, -2, 5),
				canEditOrder: false,
			},
			global: {
				stubs: {ProjectsNavigationItem},
			},
		})

		expect(wrapper.find('li[data-project-id="-1"]').classes()).toContain('drag-disabled')
		expect(wrapper.find('li[data-project-id="-2"]').classes()).toContain('drag-disabled')
		expect(wrapper.find('li[data-project-id="5"]').classes()).not.toContain('drag-disabled')

		wrapper.unmount()
	})

	it('renders active indicator, title tooltip attribute for long names, and hides drag handle on pseudo projects', async () => {
		const pinia = createPinia()
		setActivePinia(pinia)
		const i18n = createI18n({legacy: false, locale: 'en', messages: {en}})
		const router = createRouter({
			history: createMemoryHistory(),
			routes: [{path: '/projects/:projectId', name: 'project.index', component: {template: '<div />'}}],
		})
		await router.push('/projects/10')
		await router.isReady()
		const queryClient = new QueryClient({defaultOptions: {queries: {retry: false}}})

		const longTitle = 'A Very Long Project Name That Should Be Truncated With Ellipsis'
		const activeProject = {
			id: 10,
			title: longTitle,
			hex_color: '#7055e8',
			position: 1,
			max_permission: PERMISSIONS.READ_WRITE,
		} as ProjectResponse

		const activeWrapper = mount(ProjectsNavigationItemReal, {
			props: {
				project: activeProject,
				canEditOrder: true,
				canCollapse: true,
			},
			global: {
				plugins: [pinia, i18n, router, [VueQueryPlugin, {queryClient}]],
				directives: {tooltip: {}},
				stubs: {
					ProjectsNavigation: true,
					ProjectSettingsDropdown: true,
					ColorBubble: true,
					Icon: true,
					BaseButton: {
						props: ['to'],
						template: '<a v-bind="$attrs"><slot /></a>',
					},
				},
			},
		})

		expect(activeWrapper.find('.list-menu-link').classes()).toContain('router-link-exact-active')
		expect(activeWrapper.find('.project-menu-title').attributes('title')).toBe(longTitle)
		expect(activeWrapper.find('.drag-handle').exists()).toBe(true)

		const pseudoWrapper = mount(ProjectsNavigationItemReal, {
			props: {
				project: {id: -1, title: 'Favorites', hex_color: '', position: 0} as ProjectResponse,
				canEditOrder: false,
				canCollapse: false,
			},
			global: {
				plugins: [pinia, i18n, router, [VueQueryPlugin, {queryClient}]],
				directives: {tooltip: {}},
				stubs: {
					ProjectsNavigation: true,
					ProjectSettingsDropdown: true,
					ColorBubble: true,
					Icon: true,
					BaseButton: {
						props: ['to'],
						template: '<a v-bind="$attrs"><slot /></a>',
					},
				},
			},
		})

		expect(pseudoWrapper.find('.drag-handle').exists()).toBe(false)

		activeWrapper.unmount()
		pseudoWrapper.unmount()
		queryClient.clear()
	})

	it('renders a compact Plane-style project row with marker, title and hover actions', async () => {
		const pinia = createPinia()
		setActivePinia(pinia)
		const i18n = createI18n({legacy: false, locale: 'en', messages: {en}})
		const router = createRouter({
			history: createMemoryHistory(),
			routes: [{path: '/projects/:projectId', name: 'project.index', component: {template: '<div />'}}],
		})
		await router.push('/projects/10')
		await router.isReady()
		const queryClient = new QueryClient({defaultOptions: {queries: {retry: false}}})

		const wrapper = mount(ProjectsNavigationItemReal, {
			props: {
				project: {
					id: 10,
					title: 'Roadmap',
					hex_color: '#7055e8',
					position: 1,
					max_permission: PERMISSIONS.READ_WRITE,
					is_favorite: false,
				} as ProjectResponse,
				canEditOrder: true,
				canCollapse: true,
			},
			global: {
				plugins: [pinia, i18n, router, [VueQueryPlugin, {queryClient}]],
				directives: {tooltip: {}},
				stubs: {
					ProjectsNavigation: true,
					ProjectSettingsDropdown: {
						setup(_, {slots}) {
							return () => h('div', slots.trigger?.({toggleOpen: () => {}, open: false}))
						},
					},
					ColorBubble: true,
					Icon: true,
					BaseButton: {
						props: ['to'],
						template: '<a v-bind="$attrs"><slot /></a>',
					},
				},
			},
		})

		expect(wrapper.find('.navigation-item').classes()).toContain('project-row')
		expect(wrapper.find('.navigation-item .color-bubble-wrapper').exists()).toBe(true)
		expect(wrapper.find('.navigation-item .list-menu-link .project-menu-title').text()).toBe('Roadmap')
		expect(wrapper.find('.navigation-item .favorite').exists()).toBe(true)
		expect(wrapper.find('.navigation-item .menu-list-dropdown-trigger').exists()).toBe(true)

		wrapper.unmount()
		queryClient.clear()
	})

	describe('Plane-style row states', () => {
		async function mountProjectRow(project: Partial<ProjectResponse>, canEditOrder = true) {
			const pinia = createPinia()
			setActivePinia(pinia)
			const i18n = createI18n({legacy: false, locale: 'en', messages: {en}})
			const router = createRouter({
				history: createMemoryHistory(),
				routes: [{path: '/projects/:projectId', name: 'project.index', component: {template: '<div />'}}],
			})
			await router.push('/projects/10')
			await router.isReady()
			const queryClient = new QueryClient({defaultOptions: {queries: {retry: false}}})

			const wrapper = mount(ProjectsNavigationItemReal, {
				props: {
					project: {max_permission: PERMISSIONS.READ_WRITE, position: 1, ...project} as ProjectResponse,
					canEditOrder,
					canCollapse: true,
				},
				global: {
					plugins: [pinia, i18n, router, [VueQueryPlugin, {queryClient}]],
					directives: {tooltip: {}},
					stubs: {
						ProjectsNavigation: true,
						ProjectSettingsDropdown: true,
						ColorBubble: true,
						Icon: true,
						BaseButton: {
							props: ['to'],
							template: '<a v-bind="$attrs"><slot /></a>',
						},
					},
				},
			})

			return {wrapper, queryClient}
		}

		it('marks the row of the current project with is-active', async () => {
			const {wrapper, queryClient} = await mountProjectRow({id: 10, title: 'Roadmap', hex_color: '#7055e8'})
			expect(wrapper.find('.navigation-item').classes()).toContain('is-active')
			wrapper.unmount()

			const other = await mountProjectRow({id: 11, title: 'Other', hex_color: '#7055e8'})
			expect(other.wrapper.find('.navigation-item').classes()).not.toContain('is-active')

			other.wrapper.unmount()
			queryClient.clear()
			other.queryClient.clear()
		})

		it('groups the favorite toggle and more-menu trigger inside a row-actions container', async () => {
			const {wrapper, queryClient} = await mountProjectRow({id: 10, title: 'Roadmap', hex_color: '#7055e8', is_favorite: true})

			const actions = wrapper.find('.navigation-item .row-actions')
			expect(actions.exists()).toBe(true)
			expect(actions.find('.favorite.is-favorite').exists()).toBe(true)

			wrapper.unmount()
			queryClient.clear()
		})

		it('shows the project identifier badge in place of the color dot when the project has no color', async () => {
			const {wrapper, queryClient} = await mountProjectRow({id: 12, title: 'Backlog', hex_color: '', identifier: 'BKL'})

			expect(wrapper.find('.navigation-item .project-identifier').text()).toBe('BKL')

			wrapper.unmount()
			queryClient.clear()
		})

		it('keeps the drag handle laid out for editable rows (opacity, never display none)', async () => {
			const {wrapper, queryClient} = await mountProjectRow({id: 10, title: 'Roadmap', hex_color: '#7055e8'})

			const handle = wrapper.find('.navigation-item .drag-handle')
			expect(handle.exists()).toBe(true)
			expect(handle.attributes('style') ?? '').not.toMatch(/display:\s*none/)
			expect(handle.attributes('hidden')).toBeUndefined()

			wrapper.unmount()
			queryClient.clear()
		})
	})
})
