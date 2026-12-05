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
})
