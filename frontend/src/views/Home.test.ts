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
	tasksList: vi.fn(async (_request: {query?: Record<string, unknown>}) => ({
		data: {items: [], total: 0, page: 1, per_page: 1, total_pages: 0},
	})),
}))

vi.mock('@/client/generated', () => sdk)

const mocks = vi.hoisted(() => ({
	projectsArray: [] as Array<{id: number, max_permission?: number}>,
	hasProjects: false,
	isLoading: false,
}))

vi.mock('@/composables/useProjects', () => ({
	useProjects: () => reactive({
		projectsArray: mocks.projectsArray,
		projects: {},
		hasProjects: mocks.hasProjects,
		isLoading: mocks.isLoading,
	}),
}))

vi.mock('@/modules/projectHistory', () => ({
	getHistory: () => [],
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
				path: '/tasks/by/upcoming',
				name: 'tasks.range',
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
				AddTask: {
					template: '<div class="add-task-stub" />',
				},
				ImportHint: {
					template: '<div class="import-hint-stub" />',
				},
				ProjectCardGrid: true,
				ShowTasks: {
					template: '<div class="show-tasks-stub" />',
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
				max_permission: PERMISSIONS.ADMIN,
			},
		]
		mocks.hasProjects = true
		mocks.isLoading = false
		sdk.tasksList.mockReset()
		sdk.tasksList.mockResolvedValue({
			data: {items: [], total: 0, page: 1, per_page: 1, total_pages: 0},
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

	it('renders AddTask only when user can write to at least one project', async () => {
		seedUserAccount()
		mocks.projectsArray = [
			{
				id: 1,
				max_permission: PERMISSIONS.READ,
			},
		]
		await mountHome('/')
		expect(wrapper!.find('.dashboard-quick-create').exists()).toBe(false)
		expect(wrapper!.find('.add-task-stub').exists()).toBe(false)

		wrapper!.unmount()
		mocks.projectsArray = [
			{
				id: 1,
				max_permission: PERMISSIONS.READ_WRITE,
			},
		]
		await mountHome('/')
		expect(wrapper!.find('.dashboard-quick-create').exists()).toBe(true)
		expect(wrapper!.find('.add-task-stub').exists()).toBe(true)
	})

	it('renders metric cards with API totals and links to upcoming tasks', async () => {
		seedUserAccount()
		const counts: Record<string, number> = {
			'done = false': 9,
			'done = true': 21,
			"done = false && due_date < now && due_date != '0001-01-01T00:00:00Z'": 2,
			'done = false && due_date >= now && due_date <= now+7d': 4,
		}
		sdk.tasksList.mockImplementation(async req => ({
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
		expect(overdueLink.attributes('href')).toContain('/tasks/by/upcoming')
		expect(overdueLink.attributes('href')).toContain('showOverdue=true')

		const upcomingLink = wrapper!.find('[data-metric="upcoming"]')
		expect(upcomingLink.attributes('href')).toContain('/tasks/by/upcoming')
		expect(upcomingLink.attributes('href')).toContain('showOverdue=false')
	})

	it('renders Skeleton while metrics are loading and inline ErrorState on failure with retry', async () => {
		seedUserAccount()
		let rejectFirst!: (err: Error) => void
		sdk.tasksList.mockImplementationOnce(() => new Promise((_resolve, reject) => {
			rejectFirst = reject
		}))

		await mountHome('/')
		expect(wrapper!.findAll('.metric-card--skeleton').length).toBe(4)

		rejectFirst(new Error('Metrics failed'))
		await flushPromises()

		const errorEl = wrapper!.find('.dashboard-metrics-error')
		expect(errorEl.exists()).toBe(true)
		expect(errorEl.attributes('role')).toBe('alert')

		sdk.tasksList.mockResolvedValue({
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
		mocks.hasProjects = false
		mocks.isLoading = false

		await mountHome('/')

		expect(wrapper!.find('.dashboard-metrics-section').exists()).toBe(false)
		expect(wrapper!.find('.dashboard-empty').exists()).toBe(true)
	})
})
