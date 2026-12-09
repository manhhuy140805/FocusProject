import {describe, it, expect, beforeEach, afterEach, vi} from 'vitest'
import {ref} from 'vue'
import {mount, flushPromises, type VueWrapper} from '@vue/test-utils'
import {setActivePinia, createPinia, type Pinia} from 'pinia'
import {createI18n} from 'vue-i18n'
import {createRouter, createMemoryHistory} from 'vue-router'
import {QueryClient, VueQueryPlugin} from '@tanstack/vue-query'
import AppHeader from '@/components/home/AppHeader.vue'
import {useBaseStore} from '@/stores/base'
import {useAuthStore} from '@/stores/auth'
import {useConfigStore} from '@/stores/config'
import {PRO_FEATURE} from '@/constants/proFeatures'
import {AUTH_TYPES} from '@/constants/auth'
import {queryClient as appQueryClient} from '@/client/queryClient'
import {currentUserQuery} from '@/client/queries/account'
import type {ProjectResponse} from '@/client/queries/projects'
import en from '@/i18n/lang/en.json'

const mocks = vi.hoisted(() => ({
	currentProject: null as {value: ProjectResponse | null} | null,
	ancestors: [] as ProjectResponse[],
	isDark: null as {value: boolean} | null,
	setColorScheme: vi.fn(),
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
		getAncestors: () => mocks.ancestors,
	}),
}))

vi.mock('@/composables/useColorScheme', () => {
	const isDark = ref(false)
	mocks.isDark = isDark
	return {
		useColorScheme: () => ({
			isDark,
			setColorScheme: mocks.setColorScheme,
		}),
	}
})

const i18n = createI18n({
	legacy: false,
	locale: 'en',
	messages: {en},
})

const StubView = {template: '<div>stub</div>'}

let wrapper: VueWrapper | undefined
let queryClient: QueryClient | undefined
let pinia: Pinia

async function mountAppHeader(path = '/') {
	const router = createRouter({
		history: createMemoryHistory(),
		routes: [
			{
				path: '/',
				name: 'home',
				component: StubView,
			},
			{
				path: '/projects',
				name: 'projects.index',
				component: StubView,
			},
			{
				path: '/projects/:projectId',
				name: 'project.index',
				component: StubView,
			},
			{
				path: '/projects/:projectId/info',
				name: 'project.info',
				component: StubView,
			},
			{
				path: '/projects/new',
				name: 'project.create',
				component: StubView,
			},
			{
				path: '/user/settings',
				name: 'user.settings',
				component: StubView,
				meta: {title: 'user.settings.title'},
			},
			{
				path: '/user/settings/general',
				name: 'user.settings.general',
				component: StubView,
				meta: {title: 'user.settings.general.title'},
			},
			{
				path: '/admin',
				name: 'admin.overview',
				component: StubView,
				meta: {title: 'admin.title'},
			},
			{
				path: '/about',
				name: 'about',
				component: StubView,
			},
		],
	})
	await router.push(path)
	await router.isReady()

	queryClient = new QueryClient({
		defaultOptions: {
			queries: {retry: false},
		},
	})

	wrapper = mount(AppHeader, {
		global: {
			plugins: [pinia, i18n, router, [VueQueryPlugin, {queryClient}]],
			directives: {
				tooltip: {},
				shortcut: {},
			},
			stubs: {
				MenuButton: {template: '<button type="button" class="menu-show-button" aria-label="Show menu" />'},
				ProjectSettingsDropdown: true,
				TimerBadge: true,
				Notifications: {template: '<div class="notifications-stub" />'},
				UserAvatar: true,
				Icon: true,
				Dropdown: {
					template: '<div class="dropdown-stub"><slot name="trigger" :toggle-open="() => {}" :open="false" /><slot /></div>',
				},
				DropdownItem: {
					props: ['to', 'href'],
					template: '<a class="dropdown-item-stub" :data-to="to?.name" @click="$emit(\'click\')"><slot /></a>',
					emits: ['click'],
				},
				BaseButton: {
					props: ['to'],
					template: '<button type="button" v-bind="$attrs" @click="$emit(\'click\', $event)"><slot /></button>',
					emits: ['click'],
				},
			},
		},
	})
	await flushPromises()
	return {router}
}

describe('AppHeader.vue', () => {
	beforeEach(() => {
		pinia = createPinia()
		setActivePinia(pinia)
		if (mocks.currentProject) mocks.currentProject.value = null
		mocks.ancestors = []
		if (mocks.isDark) mocks.isDark.value = false
	})

	afterEach(() => {
		vi.clearAllMocks()
		wrapper?.unmount()
		wrapper = undefined
		queryClient?.clear()
		appQueryClient.clear()
	})

	it('renders dynamic breadcrumbs for home, project ancestor chain, and settings routes', async () => {
		const {router} = await mountAppHeader('/')

		expect(wrapper!.findAll('.breadcrumb-item').map(item => item.text())).toEqual([
			i18n.global.t('navigation.overview'),
		])

		const parent = {id: 1, title: 'Engineering'} as ProjectResponse
		const child = {id: 2, title: 'Frontend'} as ProjectResponse
		mocks.ancestors = [parent, child]
		mocks.currentProject!.value = child
		await router.push('/projects/2')
		await flushPromises()

		expect(wrapper!.findAll('.breadcrumb-link, .breadcrumb-current').map(item => item.text())).toEqual([
			i18n.global.t('project.projects'),
			'Engineering',
			'Frontend',
		])

		mocks.currentProject!.value = null
		mocks.ancestors = []
		await router.push('/user/settings/general')
		await flushPromises()

		expect(wrapper!.findAll('.breadcrumb-link, .breadcrumb-current').map(item => item.text())).toEqual([
			i18n.global.t('user.settings.title'),
			i18n.global.t('user.settings.general.title'),
		])
	})

	it('opens QuickActions from search pill and the create modal from quick create, and toggles theme', async () => {
		await mountAppHeader('/')
		const baseStore = useBaseStore(pinia)
		const spy = vi.spyOn(baseStore, 'setQuickActionsActive')
		const createSpy = vi.spyOn(baseStore, 'setCreateTaskActive')

		const searchBtn = wrapper!.find('.search-pill-button')
		const quickCreateBtn = wrapper!.find('.quick-create-button')
		const themeBtn = wrapper!.find('.theme-toggle-button')

		expect(searchBtn.attributes('aria-label')).toBeTruthy()
		expect(quickCreateBtn.attributes('aria-label')).toBeTruthy()
		expect(themeBtn.attributes('aria-label')).toBeTruthy()

		await searchBtn.trigger('click')
		expect(spy).toHaveBeenCalledWith(true)

		await quickCreateBtn.trigger('click')
		expect(createSpy).toHaveBeenCalledWith(true)

		await themeBtn.trigger('click')
		expect(mocks.setColorScheme).toHaveBeenCalledWith('dark')
	})

	it('gates admin dropdown item on ADMIN_PANEL feature and is_admin', async () => {
		const configStore = useConfigStore(pinia)
		const authStore = useAuthStore(pinia)
		vi.spyOn(configStore, 'isProFeatureEnabled').mockReturnValue(false)
		authStore.setAuthenticated(true)
		authStore.setSession({
			id: 1,
			type: AUTH_TYPES.USER,
			exp: 0,
		})
		appQueryClient.setQueryData(currentUserQuery(1, AUTH_TYPES.USER).queryKey, {
			id: 1,
			username: 'alice',
			is_admin: false,
		} as never)

		await mountAppHeader('/')
		expect(wrapper!.find('[data-to="admin.overview"]').exists()).toBe(false)

		wrapper!.unmount()
		vi.spyOn(configStore, 'isProFeatureEnabled').mockImplementation(
			feature => feature === PRO_FEATURE.ADMIN_PANEL,
		)
		appQueryClient.setQueryData(currentUserQuery(1, AUTH_TYPES.USER).queryKey, {
			id: 1,
			username: 'admin',
			is_admin: true,
		} as never)

		await mountAppHeader('/')
		expect(wrapper!.find('[data-to="admin.overview"]').exists()).toBe(true)
	})
})
