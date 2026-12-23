import {describe, it, expect, beforeEach, afterEach, vi} from 'vitest'
import {reactive} from 'vue'
import {mount, flushPromises, type VueWrapper} from '@vue/test-utils'
import {setActivePinia, createPinia, type Pinia} from 'pinia'
import {createI18n} from 'vue-i18n'
import {createRouter, createMemoryHistory, type Router} from 'vue-router'
import {QueryClient, VueQueryPlugin} from '@tanstack/vue-query'
import dayjs from 'dayjs'
import Home from '@/views/Home.vue'
import {useAuthStore} from '@/stores/auth'
import {useBaseStore} from '@/stores/base'
import {AUTH_TYPES} from '@/constants/auth'
import {PERMISSIONS} from '@/constants/permissions'
import {queryClient as appQueryClient} from '@/client/queryClient'
import {currentUserQuery} from '@/client/queries/account'
import {i18n as appI18n} from '@/i18n'
import en from '@/i18n/lang/en.json'

const sdk = vi.hoisted(() => ({
	ticketsList: vi.fn(async (_request: {query?: Record<string, unknown>}) => ({
		data: {items: [], total: 0, page: 1, per_page: 1, total_pages: 0},
	})),
	notificationsList: vi.fn(async (_request?: {query?: Record<string, unknown>}) => ({
		data: {items: [] as Array<Record<string, unknown>>, total: 0, page: 1, per_page: 20, total_pages: 0},
	})),
	notificationsMarkRead: vi.fn(async () => ({
		data: {id: 1, read_at: '2026-12-05T10:00:00Z'},
	})),
}))

vi.mock('@/client/generated', () => sdk)

const mocks = vi.hoisted(() => ({
	projectsArray: [] as Array<{id: number, title?: string, max_permission?: number}>,
	projects: {} as Record<number, {id: number, title?: string, max_permission?: number}>,
	history: [] as Array<{id: number}>,
	hasProjects: false,
	isLoading: false,
}))

vi.mock('@/composables/useProjects', () => ({
	useProjects: () => reactive({
		projectsArray: mocks.projectsArray,
		projects: mocks.projects,
		hasProjects: mocks.hasProjects,
		isLoading: mocks.isLoading,
	}),
}))

vi.mock('@/modules/projectHistory', () => ({
	getHistory: () => mocks.history,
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
let router: Router

async function mountHome(path = '/') {
	router = createRouter({
		history: createMemoryHistory(),
		routes: [
			{
				path: '/',
				name: 'home',
				component: StubView,
			},
			{
				path: '/user/settings/deletion',
				name: 'user.settings.deletion',
				component: StubView,
			},
			{
				path: '/tickets/by/upcoming',
				name: 'tickets.range',
				component: StubView,
			},
			{
				path: '/projects',
				name: 'projects.index',
				component: StubView,
			},
			{
				path: '/tickets/:id',
				name: 'ticket.detail',
				component: StubView,
			},
			{
				path: '/tickets/:project/:index',
				name: 'ticket.detail.byIndex',
				component: StubView,
			},
			{
				path: '/projects/:projectId',
				name: 'ticket.index',
				component: StubView,
			},
			{
				path: '/projects/:projectId',
				name: 'project.index',
				component: StubView,
			},
			{
				path: '/projects/:projectId/:viewId',
				name: 'project.view',
				component: StubView,
			},
			{
				path: '/me',
				name: 'yourWork',
				component: StubView,
			},
			{
				path: '/tickets/by/filter',
				name: 'tickets.filtered',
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

	wrapper = mount(Home, {
		global: {
			plugins: [
				pinia,
				i18n,
				router,
				[VueQueryPlugin, {queryClient}],
			],
			directives: {
				cy: {},
			},
			stubs: {
				AddTicket: {
					template: '<div class="add-ticket-stub" />',
				},
				ImportHint: {
					template: '<div class="import-hint-stub" />',
				},
				ShowTickets: {
					template: '<div class="show-tickets-stub" />',
				},
				Message: {
					props: ['variant'],
					template: '<div class="message-stub" :data-variant="variant"><slot /></div>',
				},
				Icon: {
					props: ['icon'],
					template: '<span class="icon-stub" />',
				},
				XButton: {
					props: ['variant', 'size', 'loading'],
					emits: ['click'],
					template: '<button type="button" @click="$emit(\'click\')"><slot /></button>',
				},
			},
		},
	})

	await flushPromises()
	return wrapper
}

function seedUserAccount(overrides: Record<string, unknown> = {}) {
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
		name: 'Alice',
		created: '2026-01-01T00:00:00Z',
		deletion_scheduled_at: null,
		...overrides,
	} as never)
}

describe('Home.vue', () => {
	beforeEach(() => {
		pinia = createPinia()
		setActivePinia(pinia)
		appI18n.global.locale.value = 'en'
		appQueryClient.clear()
		mocks.projectsArray = [
			{
				id: 1,
				title: 'Project One',
				max_permission: PERMISSIONS.ADMIN,
			},
		]
		mocks.projects = {
			1: {
				id: 1,
				title: 'Project One',
				max_permission: PERMISSIONS.ADMIN,
			},
		}
		mocks.history = []
		mocks.hasProjects = true
		mocks.isLoading = false
		sdk.ticketsList.mockReset()
		sdk.ticketsList.mockResolvedValue({
			data: {items: [], total: 0, page: 1, per_page: 1, total_pages: 0},
		})
		sdk.notificationsList.mockReset()
		sdk.notificationsList.mockResolvedValue({
			data: {items: [], total: 0, page: 1, per_page: 20, total_pages: 0},
		})
		sdk.notificationsMarkRead.mockReset()
		sdk.notificationsMarkRead.mockResolvedValue({
			data: {id: 1, read_at: '2026-12-05T10:00:00Z'},
		})
	})

	afterEach(() => {
		wrapper?.unmount()
		wrapper = undefined
		queryClient?.clear()
		queryClient = undefined
		appQueryClient.clear()
		vi.restoreAllMocks()
	})

	it('renders daytime salutation and localized current date', async () => {
		seedUserAccount()

		await mountHome('/')

		const greeting = wrapper!.find('.dashboard-greeting')
		expect(greeting.exists()).toBe(true)
		expect(greeting.text()).toContain('Alice')

		const dateEl = wrapper!.find('.dashboard-date')
		expect(dateEl.exists()).toBe(true)
		expect(dateEl.text()).toBe(dayjs().format('dddd, LL'))
	})

	it('shows account deletion warning banner only when deletion_scheduled_at is set', async () => {
		seedUserAccount({deletion_scheduled_at: null})
		await mountHome('/')
		expect(wrapper!.find('.dashboard-banner').exists()).toBe(false)

		wrapper!.unmount()
		seedUserAccount({deletion_scheduled_at: '2026-12-31T12:00:00Z'})
		await mountHome('/')

		const banner = wrapper!.find('.dashboard-banner')
		expect(banner.exists()).toBe(true)
		expect(banner.attributes('data-variant')).toBe('danger')
		const link = banner.find('a')
		expect(link.exists()).toBe(true)
		expect(link.attributes('href')).toBe('/user/settings/deletion')
	})

	it('triggers QuickActions and strips QUICK_ADD_PREFILL_PARAMS from route query', async () => {
		seedUserAccount()

		await mountHome('/?title=Read%20article&url=https%3A%2F%2Fexample.com&keep=1')

		const baseStore = useBaseStore(pinia)
		expect(baseStore.quickActionsActive).toBe(true)
		expect(baseStore.quickAddPrefill).toEqual(
			expect.objectContaining({
				title: 'Read article',
			}),
		)
		expect(router.currentRoute.value.query).toEqual({keep: '1'})
	})

	it('renders AddTicket only when user can write to at least one project', async () => {
		seedUserAccount()
		mocks.projectsArray = [
			{
				id: 1,
				max_permission: PERMISSIONS.READ,
			},
		]
		await mountHome('/')
		expect(wrapper!.find('.dashboard-quick-create').exists()).toBe(false)
		expect(wrapper!.find('.add-ticket-stub').exists()).toBe(false)

		wrapper!.unmount()
		mocks.projectsArray = [
			{
				id: 1,
				max_permission: PERMISSIONS.READ_WRITE,
			},
		]
		await mountHome('/')
		expect(wrapper!.find('.dashboard-quick-create').exists()).toBe(true)
		expect(wrapper!.find('.add-ticket-stub').exists()).toBe(true)
	})

	it('renders metric cards with API totals and links to upcoming tickets', async () => {
		seedUserAccount()
		const counts: Record<string, number> = {
			'done = false': 9,
			'done = true': 21,
			"done = false && due_date < now && due_date != '0001-01-01T00:00:00Z'": 2,
			'done = false && due_date >= now && due_date <= now+7d': 4,
		}
		sdk.ticketsList.mockImplementation(async req => ({
			data: {
				items: [],
				total: counts[String(req?.query?.filter ?? '')] ?? 0,
				page: 1,
				per_page: 1,
				total_pages: 1,
			},
		}))

		await mountHome('/')

		expect(wrapper!.find('[data-metric="active"] .metric-card__value').text()).toBe('9')
		expect(wrapper!.find('[data-metric="completed"] .metric-card__value').text()).toBe('21')
		expect(wrapper!.find('[data-metric="overdue"] .metric-card__value').text()).toBe('2')
		expect(wrapper!.find('[data-metric="upcoming"] .metric-card__value').text()).toBe('4')

		const overdueLink = wrapper!.find('[data-metric="overdue"]')
		expect(overdueLink.attributes('href')).toContain('/tickets/by/upcoming')
		expect(overdueLink.attributes('href')).toContain('showOverdue=true')

		const upcomingLink = wrapper!.find('[data-metric="upcoming"]')
		expect(upcomingLink.attributes('href')).toContain('/tickets/by/upcoming')
		expect(upcomingLink.attributes('href')).toContain('showOverdue=false')
	})

	it('renders Skeleton while metrics are loading and inline ErrorState on failure with retry', async () => {
		seedUserAccount()
		let rejectFirst!: (err: Error) => void
		sdk.ticketsList.mockImplementationOnce(() => new Promise((_resolve, reject) => {
			rejectFirst = reject
		}))

		await mountHome('/')
		expect(wrapper!.findAll('.metric-card--skeleton').length).toBe(4)

		rejectFirst(new Error('Metrics failed'))
		await flushPromises()

		const errorEl = wrapper!.find('.dashboard-metrics-error')
		expect(errorEl.exists()).toBe(true)
		expect(errorEl.attributes('role')).toBe('alert')

		sdk.ticketsList.mockResolvedValue({
			data: {items: [], total: 3, page: 1, per_page: 1, total_pages: 1},
		})
		await errorEl.find('button').trigger('click')
		await flushPromises()

		expect(wrapper!.find('.dashboard-metrics-error').exists()).toBe(false)
		expect(wrapper!.find('[data-metric="active"] .metric-card__value').text()).toBe('3')
	})

	it('renders EmptyState when user has no projects', async () => {
		seedUserAccount()
		mocks.projectsArray = []
		mocks.projects = {}
		mocks.hasProjects = false
		mocks.isLoading = false

		await mountHome('/')

		expect(wrapper!.find('.dashboard-metrics-section').exists()).toBe(false)
		expect(wrapper!.find('.dashboard-empty').exists()).toBe(true)
	})

	it('renders Recent Activity from notificationsQuery and shows EmptyState when empty', async () => {
		seedUserAccount()
		await mountHome('/')

		const activityCard = wrapper!.find('.recent-activity-card')
		expect(activityCard.exists()).toBe(true)
		expect(activityCard.find('.recent-activity-card__empty').exists()).toBe(true)

		wrapper!.unmount()
		sdk.notificationsList.mockResolvedValue({
			data: {
				items: [
					{
						id: 101,
						name: 'ticket.comment',
						created: '2026-12-05T09:00:00Z',
						read_at: null,
						notification: {
							doer: {id: 2, username: 'bob', name: 'Bob'},
							ticket: {id: 42, title: 'Ship dashboard', identifier: 'PRJ-42'},
						},
					},
				],
				total: 1,
				page: 1,
				per_page: 20,
				total_pages: 1,
			},
		})

		await mountHome('/')

		const items = wrapper!.findAll('.activity-item')
		expect(items.length).toBe(1)
		expect(items[0].classes()).toContain('activity-item--unread')
		expect(items[0].text()).toContain('Bob')
		expect(items[0].text()).toContain('commented on')
		expect(items[0].find('a').attributes('href')).toBe('/tickets/42')
	})

	it('renders Recent Activity loading skeleton and ErrorState on failure with retry', async () => {
		seedUserAccount()
		let rejectFirst!: (err: Error) => void
		sdk.notificationsList.mockImplementationOnce(() => new Promise((_resolve, reject) => {
			rejectFirst = reject
		}))

		await mountHome('/')
		expect(wrapper!.findAll('.activity-item--skeleton').length).toBe(4)

		rejectFirst(new Error('Activity failed'))
		await flushPromises()

		const errorEl = wrapper!.find('.recent-activity-card__error')
		expect(errorEl.exists()).toBe(true)
		expect(errorEl.attributes('role')).toBe('alert')

		sdk.notificationsList.mockResolvedValue({
			data: {
				items: [
					{
						id: 102,
						name: 'ticket.created',
						created: '2026-12-05T09:05:00Z',
						read_at: null,
						notification: {
							doer: {id: 2, username: 'bob', name: 'Bob'},
							ticket: {id: 43, title: 'Verify retry', identifier: 'PRJ-43'},
						},
					},
				],
				total: 1,
				page: 1,
				per_page: 20,
				total_pages: 1,
			},
		})
		await errorEl.find('button').trigger('click')
		await flushPromises()

		expect(wrapper!.find('.recent-activity-card__error').exists()).toBe(false)
		expect(wrapper!.findAll('.activity-item').length).toBe(1)
	})

	it('hides Recent Activity and skips notifications fetch in link-share sessions', async () => {
		const authStore = useAuthStore(pinia)
		authStore.setAuthenticated(true)
		authStore.setSession({
			id: 1,
			type: AUTH_TYPES.LINK_SHARE,
			exp: 0,
		})

		await mountHome('/')

		expect(wrapper!.find('.recent-activity-card').exists()).toBe(false)
		expect(sdk.notificationsList).not.toHaveBeenCalled()
	})

	it('renders Recents rows from project history and hides them when show_last_viewed is false', async () => {
		seedUserAccount()
		mocks.history = [{id: 1}]

		await mountHome('/')

		const recents = wrapper!.find('.dashboard-recents')
		expect(recents.exists()).toBe(true)
		expect(recents.find('.recents__link').attributes('href')).toBe('/projects')

		const rows = recents.findAll('.recents__row')
		expect(rows.length).toBe(1)
		expect(rows[0].text()).toContain('Project One')
		expect(rows[0].attributes('href')).toBe('/projects/1')

		wrapper!.unmount()
		seedUserAccount({
			settings: {
				frontend_settings: {
					show_last_viewed: false,
				},
			},
		})

		await mountHome('/')

		expect(wrapper!.find('.dashboard-recents').exists()).toBe(false)
	})

	it('renders quick links to real destinations and opens quick add for a new ticket', async () => {
		seedUserAccount()

		await mountHome('/')

		expect(wrapper!.find('.quicklink[data-quicklink="projects"]').attributes('href')).toBe('/projects')
		expect(wrapper!.find('.quicklink[data-quicklink="your-work"]').attributes('href')).toBe('/me')
		expect(wrapper!.find('.quicklink[data-quicklink="upcoming"]').attributes('href')).toBe('/tickets/by/upcoming')

		const baseStore = useBaseStore(pinia)
		expect(baseStore.quickActionsActive).toBe(false)

		await wrapper!.find('.quicklink[data-quicklink="new-ticket"]').trigger('click')

		expect(baseStore.quickActionsActive).toBe(true)
	})
})
