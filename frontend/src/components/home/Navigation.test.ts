import {describe, it, expect, beforeEach, afterEach, vi} from 'vitest'
import {ref} from 'vue'
import {mount, flushPromises, type VueWrapper} from '@vue/test-utils'
import {setActivePinia, createPinia, type Pinia} from 'pinia'
import {createI18n} from 'vue-i18n'
import {createRouter, createMemoryHistory} from 'vue-router'
import {QueryClient, VueQueryPlugin} from '@tanstack/vue-query'
import Navigation from '@/components/home/Navigation.vue'
import {useBaseStore} from '@/stores/base'
import {useAuthStore} from '@/stores/auth'
import {useConfigStore} from '@/stores/config'
import {PRO_FEATURE} from '@/constants/proFeatures'
import {AUTH_TYPES} from '@/constants/auth'
import {queryClient as appQueryClient} from '@/client/queryClient'
import {currentUserQuery} from '@/client/queries/account'
import en from '@/i18n/lang/en.json'

interface MockProjectLists {
	notArchivedRootProjects: unknown[],
	favoriteProjects: unknown[],
	savedFilterProjects: unknown[],
}

const mocks = vi.hoisted(() => ({
	isMobile: null as {value: boolean} | null,
	projectLists: null as MockProjectLists | null,
}))

vi.mock('@/composables/useIsMobile', () => {
	const isMobile = ref(false)
	mocks.isMobile = isMobile
	return {
		useIsMobile: () => isMobile,
	}
})

vi.mock('@/composables/useProjects', () => ({
	useProjects: () => ({
		isLoading: false,
		notArchivedRootProjects: mocks.projectLists?.notArchivedRootProjects ?? [],
		favoriteProjects: mocks.projectLists?.favoriteProjects ?? [],
		savedFilterProjects: mocks.projectLists?.savedFilterProjects ?? [],
	}),
}))

const i18n = createI18n({
	legacy: false,
	locale: 'en',
	messages: {en},
})

const StubView = {template: '<div>stub</div>'}

let wrapper: VueWrapper | undefined
let queryClient: QueryClient | undefined
let pinia: Pinia
const tooltipValues = new Map<Element, unknown>()

async function mountNavigation(path = '/') {
	const router = createRouter({
		history: createMemoryHistory(),
		routes: [
			{path: '/', name: 'home', component: StubView},
			{path: '/tickets/range', name: 'tickets.range', component: StubView},
			{path: '/projects', name: 'projects.index', component: StubView},
			{path: '/labels', name: 'labels.index', component: StubView},
			{path: '/teams', name: 'teams.index', component: StubView},
			{path: '/time-tracking', name: 'time-tracking', component: StubView},
			{path: '/trash', name: 'trash', component: StubView},
			{path: '/trash/tickets', name: 'trash.tickets', component: StubView},
			{path: '/user/settings', name: 'user.settings', component: StubView},
			{path: '/admin', name: 'admin.overview', component: StubView},
		],
	})
	await router.push(path)
	await router.isReady()

	queryClient = new QueryClient({
		defaultOptions: {
			queries: {retry: false},
		},
	})

	wrapper = mount(Navigation, {
		global: {
			plugins: [pinia, i18n, router, [VueQueryPlugin, {queryClient}]],
			directives: {
				shortcut: {},
				tooltip: {
					mounted(el, binding) {
						tooltipValues.set(el, binding.value)
					},
					updated(el, binding) {
						tooltipValues.set(el, binding.value)
					},
				},
			},
			stubs: {
				Logo: {
					props: ['compact'],
					template: '<div class="logo-stub" :data-compact="compact" />',
				},
				ProjectsNavigation: true,
				PoweredByLink: true,
				Loading: true,
				UserAvatar: true,
				Icon: true,
				BaseButton: {
					template: '<button type="button" v-bind="$attrs" @click="$emit(\'click\', $event)"><slot /></button>',
					emits: ['click'],
				},
			},
		},
	})
	await flushPromises()
	return {router}
}

describe('Navigation.vue', () => {
	beforeEach(() => {
		localStorage.clear()
		tooltipValues.clear()
		mocks.projectLists = null
		pinia = createPinia()
		setActivePinia(pinia)
		if (mocks.isMobile) mocks.isMobile.value = false
	})

	afterEach(() => {
		vi.clearAllMocks()
		wrapper?.unmount()
		wrapper = undefined
		queryClient?.clear()
		appQueryClient.clear()
		localStorage.clear()
	})

	it('renders primary nav items and gates time tracking and admin by feature and role', async () => {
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

		await mountNavigation('/')

		expect(wrapper!.find('aside.menu-container').exists()).toBe(true)
		expect(wrapper!.find('nav.top-menu a[href="/tickets/range"]').exists()).toBe(true)
		expect(wrapper!.find('a[href="/tickets/range"]').exists()).toBe(true)
		expect(wrapper!.find('a[href="/projects"]').exists()).toBe(true)
		expect(wrapper!.find('a[href="/labels"]').exists()).toBe(true)
		expect(wrapper!.find('a[href="/teams"]').exists()).toBe(true)
		expect(wrapper!.find('a[href="/trash"]').exists()).toBe(true)
		expect(wrapper!.find('a[href="/user/settings"]').exists()).toBe(true)
		expect(wrapper!.find('a[href="/time-tracking"]').exists()).toBe(false)
		expect(wrapper!.find('a[href="/admin"]').exists()).toBe(false)

		wrapper!.unmount()
		vi.spyOn(configStore, 'isProFeatureEnabled').mockImplementation(
			feature => feature === PRO_FEATURE.TIME_TRACKING || feature === PRO_FEATURE.ADMIN_PANEL,
		)
		appQueryClient.setQueryData(currentUserQuery(1, AUTH_TYPES.USER).queryKey, {
			id: 1,
			username: 'admin',
			is_admin: true,
		} as never)

		await mountNavigation('/')

		expect(wrapper!.find('a[href="/time-tracking"]').exists()).toBe(true)
		expect(wrapper!.find('a[href="/admin"]').exists()).toBe(true)
	})

	it('toggles collapsed icon rail, persists state, updates tooltips, and toggles resize handle', async () => {
		await mountNavigation('/')
		const baseStore = useBaseStore(pinia)
		baseStore.setMenuActive(true)
		await flushPromises()

		const aside = wrapper!.find('aside.menu-container')
		const upcomingLink = wrapper!.find('nav.top-menu a[href="/tickets/range"]')
		const upcomingLabel = i18n.global.t('navigation.upcoming')

		expect(aside.classes()).toContain('is-active')
		expect(aside.classes()).not.toContain('is-collapsed')
		expect(aside.attributes('style')).toContain('--sidebar-width: 280px')
		expect(wrapper!.find('.resize-handle').exists()).toBe(true)
		expect(tooltipValues.get(upcomingLink.element)).toBeUndefined()

		await wrapper!.find('.sidebar-collapse-toggle').trigger('click')
		await flushPromises()

		expect(aside.classes()).toContain('is-collapsed')
		expect(aside.attributes('style')).toContain('--sidebar-width: var(--sidebar-collapsed-width)')
		expect(localStorage.getItem('vikunja-sidebar-collapsed')).toBe('true')
		expect(wrapper!.find('.resize-handle').exists()).toBe(false)
		expect(upcomingLink.attributes('aria-label')).toBe(upcomingLabel)
		expect(tooltipValues.get(upcomingLink.element)).toEqual({
			content: upcomingLabel,
			placement: 'right',
		})
	})

	it('marks active route links with router-link-exact-active including trash subroutes', async () => {
		const {router} = await mountNavigation('/projects')

		expect(wrapper!.find('a[href="/projects"]').classes()).toContain('router-link-exact-active')
		expect(wrapper!.find('a[href="/tickets/range"]').classes()).not.toContain('router-link-exact-active')

		await router.push('/trash/tickets')
		await flushPromises()

		expect(wrapper!.find('a[href="/trash"]').classes()).toContain('router-link-exact-active')
	})

	it('renders the primary rows and compact bottom section', async () => {
		signIn()
		await mountNavigation('/')

		// The logo moved to the app header, so the sidebar must not render it anymore.
		expect(wrapper!.find('.sidebar-header .logo').exists()).toBe(false)
		expect(wrapper!.find('.sidebar-bottom-row .sidebar-collapse-toggle').exists()).toBe(true)
		expect(wrapper!.find('.sidebar-create-ticket').exists()).toBe(false)

		// The create-ticket button was removed from the sidebar; home is the first menu entry.
		expect(wrapper!.find('nav.top-menu a[href="/"]').exists()).toBe(true)
		expect(wrapper!.find('nav.top-menu a[href="/"]').text()).toContain(i18n.global.t('navigation.homePage'))

		expect(wrapper!.find('.sidebar-footer .footer-menu a[href="/user/settings"]').classes()).toContain('menu-item')
		expect(wrapper!.find('.sidebar-footer .sidebar-user-profile').exists()).toBe(true)
		expect(wrapper!.find('.sidebar-footer .sidebar-user-profile .sidebar-user-name').exists()).toBe(true)
	})

	it('renders the projects list and the saved filters section; favorites are not listed in the sidebar', async () => {
		mocks.projectLists = {
			favoriteProjects: [{id: -1, title: 'Favorites', position: 0}],
			savedFilterProjects: [{id: -2, title: 'My filter', position: 0}],
			notArchivedRootProjects: [{id: 1, title: 'A project', position: 0}],
		}

		await mountNavigation('/')

		const headings = wrapper!.findAll('.sidebar-projects .sidebar-section-heading')
		expect(headings.map(heading => heading.text())).toEqual([
			i18n.global.t('project.projects'),
			i18n.global.t('navigation.savedFilters'),
		])
		// ProjectsNavigation itself is stubbed; the section order is what matters here.
		expect(wrapper!.find('.sidebar-add-project-button').exists()).toBe(false)
	})

	it('marks the sidebar as a mobile drawer and keeps it expanded', async () => {
		mocks.isMobile!.value = true

		await mountNavigation('/')

		const aside = wrapper!.find('aside.menu-container')
		expect(aside.classes()).toContain('is-mobile')
		expect(aside.classes()).not.toContain('is-collapsed')
		expect(aside.attributes('style')).toContain('--sidebar-width: 70vw')
	})

	function signIn(isAdmin = false) {
		const authStore = useAuthStore(pinia)
		authStore.setAuthenticated(true)
		authStore.setSession({
			id: 1,
			type: AUTH_TYPES.USER,
			exp: 0,
		})
		appQueryClient.setQueryData(currentUserQuery(1, AUTH_TYPES.USER).queryKey, {
			id: 1,
			username: 'alice',
			is_admin: isAdmin,
		} as never)
	}

	it('collapsed rail keeps the profile as an avatar with a tooltip and drops the name', async () => {
		signIn()
		await mountNavigation('/')

		await wrapper!.find('.sidebar-collapse-toggle').trigger('click')
		await flushPromises()

		const profile = wrapper!.find('.sidebar-footer .sidebar-user-profile')
		expect(wrapper!.find('aside.menu-container').classes()).toContain('is-collapsed')
		expect(profile.exists()).toBe(true)
		expect(profile.find('.sidebar-user-avatar').exists()).toBe(true)
		expect(profile.find('.sidebar-user-name').exists()).toBe(false)
		expect(tooltipValues.get(profile.element)).toEqual({
			content: useAuthStore(pinia).userDisplayName,
			placement: 'right',
		})
	})

	it('marks the active primary row with is-active for the filled background and left accent', async () => {
		await mountNavigation('/projects')

		const active = wrapper!.find('nav.top-menu a[href="/projects"]')
		expect(active.classes()).toContain('router-link-exact-active')
		expect(active.classes()).toContain('is-active')
		expect(wrapper!.find('nav.top-menu a[href="/tickets/range"]').classes()).not.toContain('is-active')
	})

	it('mobile drawer drops the collapse toggle and resize handle but keeps profile and open state', async () => {
		mocks.isMobile!.value = true
		signIn()
		await mountNavigation('/')
		useBaseStore(pinia).setMenuActive(true)
		await flushPromises()

		expect(wrapper!.find('.sidebar-collapse-toggle').exists()).toBe(false)
		expect(wrapper!.find('.resize-handle').exists()).toBe(false)
		expect(wrapper!.find('aside.menu-container').classes()).toContain('is-active')
		expect(wrapper!.find('.sidebar-footer .sidebar-user-profile').exists()).toBe(true)
	})
})
