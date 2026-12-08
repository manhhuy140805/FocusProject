import {beforeEach, describe, expect, it, vi} from 'vitest'
import {flushPromises, mount, type VueWrapper} from '@vue/test-utils'
import {createI18n} from 'vue-i18n'
import {createMemoryHistory, createRouter} from 'vue-router'
import {createPinia} from 'pinia'
import {QueryClient, VueQueryPlugin} from '@tanstack/vue-query'

import ProjectSettingsShell from './ProjectSettingsShell.vue'
import {projectKeys} from '@/client/queries/projects'
import en from '@/i18n/lang/en.json'
import {PERMISSIONS} from '@/constants/permissions'

vi.mock('@/composables/useTitle', () => ({useTitle: vi.fn()}))

const i18n = createI18n({legacy: false, locale: 'en', messages: {en}})
const Child = {template: '<div class="settings-child">child</div>'}

function createRouterFor() {
	return createRouter({
		history: createMemoryHistory(),
		routes: [
			{
				path: '/projects/:projectId(\\d+)/settings',
				component: {template: '<div><router-view /></div>'},
				props: route => ({projectId: Number(route.params.projectId)}),
				children: [
					{path: 'edit', name: 'project.settings.edit', component: Child},
					{path: 'share', name: 'project.settings.share', component: Child},
					{path: 'background', name: 'project.settings.background', component: Child},
					{path: 'views', name: 'project.settings.views', component: Child},
					{path: 'webhooks', name: 'project.settings.webhooks', component: Child},
					{path: 'duplicate', name: 'project.settings.duplicate', component: Child},
				],
			},
			{path: '/projects/:projectId', name: 'project.index', component: Child},
			{path: '/projects/:projectId/settings/delete', name: 'project.settings.delete', component: Child},
			{path: '/projects/:projectId/settings/archive', name: 'project.settings.archive', component: Child},
		],
	})
}

async function mountShell(permission: number = PERMISSIONS.ADMIN, path = '/projects/7/settings/edit') {
	const client = new QueryClient({defaultOptions: {queries: {retry: false, staleTime: Infinity}}})
	client.setQueryData(projectKeys.detail(7), {
		id: 7,
		title: 'Focus Platform',
		max_permission: permission,
	})
	const router = createRouterFor()
	await router.push(path)
	await router.isReady()

	const wrapper = mount(ProjectSettingsShell, {
		props: {projectId: 7},
		global: {
			plugins: [createPinia(), i18n, router, [VueQueryPlugin, {queryClient: client}]],
			stubs: {
				Icon: true,
				RouterView: false,
			},
		},
	})
	await flushPromises()
	return {wrapper, router}
}

describe('ProjectSettingsShell', () => {
	let wrapper: VueWrapper | undefined

	beforeEach(() => {
		wrapper = undefined
	})

	it('renders the Plane-style settings shell with project identity and navigation', async () => {
		const mounted = await mountShell()
		wrapper = mounted.wrapper

		expect(wrapper.text()).toContain('Project settings')
		expect(wrapper.text()).toContain('Focus Platform')
		expect(wrapper.text()).toContain('Admin')

		const links = wrapper.findAll('a.settings-nav__link')
		const labels = links.map(link => link.text())
		expect(labels).toEqual(['General', 'Members', 'Background', 'Views', 'Duplicate'])
		expect(links[0].attributes('href')).toBe('/projects/7/settings/edit')
		expect(links[1].attributes('href')).toBe('/projects/7/settings/share')
		expect(links[2].attributes('href')).toBe('/projects/7/settings/background')
		expect(links[3].attributes('href')).toBe('/projects/7/settings/views')
		expect(links[4].attributes('href')).toBe('/projects/7/settings/duplicate')

		expect(wrapper.find('.settings-view__title').text()).toBe('General')
		expect(wrapper.find('.settings-child').exists()).toBe(true)
	})

	it('switches the section heading with the active route', async () => {
		const mounted = await mountShell(PERMISSIONS.ADMIN, '/projects/7/settings/share')
		wrapper = mounted.wrapper

		expect(wrapper.find('.settings-view__title').text()).toBe('Members')
		expect(wrapper.find('a.settings-nav__link.is-active').text()).toBe('Members')
	})

	it('shows the read-only role for members without admin permission', async () => {
		const mounted = await mountShell(PERMISSIONS.READ)
		wrapper = mounted.wrapper

		expect(wrapper.text()).toContain('Read only')
		expect(wrapper.text()).not.toContain('Danger zone')
	})

	it('adds the back link to the project and hides webhooks when disabled', async () => {
		const mounted = await mountShell()
		wrapper = mounted.wrapper

		expect(wrapper.find('.project-settings-shell__back').attributes('href')).toBe('/projects/7')
		expect(wrapper.text()).not.toContain('Webhooks')
	})
})
