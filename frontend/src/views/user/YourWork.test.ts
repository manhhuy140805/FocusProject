import {describe, it, expect, beforeEach, afterEach, vi} from 'vitest'
import {mount, flushPromises, type VueWrapper} from '@vue/test-utils'
import {setActivePinia, createPinia, type Pinia} from 'pinia'
import {createI18n} from 'vue-i18n'
import {createRouter, createMemoryHistory, type Router} from 'vue-router'
import {QueryClient, VueQueryPlugin} from '@tanstack/vue-query'
import YourWork from '@/views/user/YourWork.vue'
import {useAuthStore} from '@/stores/auth'
import {AUTH_TYPES} from '@/constants/auth'
import {queryClient as appQueryClient} from '@/client/queryClient'
import {currentUserQuery} from '@/client/queries/account'
import {i18n as appI18n} from '@/i18n'
import en from '@/i18n/lang/en.json'

const sdk = vi.hoisted(() => ({
	ticketsList: vi.fn(async (_request: {query?: Record<string, unknown>}) => ({
		data: {items: [] as Array<Record<string, unknown>>, total: 0, page: 1, per_page: 1, total_pages: 0},
	})),
}))

vi.mock('@/client/generated', () => sdk)

const i18n = createI18n({
	legacy: false,
	locale: 'en',
	messages: {en},
})

const StubView = {template: '<div>stub</div>'}

const USER_ID = 7
const USERNAME = 'alice'

interface TicketFixture {
	id: number,
	title?: string,
	priority?: number,
	done?: boolean,
}

const COUNTS: Record<string, number> = {
	[`assignees in ${USERNAME}`]: 5,
	[`created_by_id = ${USER_ID}`]: 9,
	[`done = false && due_date < now && due_date != '0001-01-01T00:00:00Z' && assignees in ${USERNAME}`]: 2,
	[`done = true && assignees in ${USERNAME}`]: 3,
}

let wrapper: VueWrapper | undefined
let queryClient: QueryClient | undefined
let pinia: Pinia
let router: Router

function pageOf(items: TicketFixture[], total = items.length, perPage = 100) {
	return {
		data: {
			items: items.map(item => ({
				id: item.id,
				title: item.title ?? `Ticket ${item.id}`,
				identifier: `PRJ-${item.id}`,
				priority: item.priority ?? 0,
				done: item.done ?? false,
				project_id: 1,
				updated: '2026-12-07T08:00:00Z',
			})),
			total,
			page: 1,
			per_page: perPage,
			total_pages: 1,
		},
	}
}

function mockTickets(items: TicketFixture[] = [], total = items.length) {
	sdk.ticketsList.mockImplementation(async request => {
		const perPage = Number(request?.query?.per_page ?? 0)
		if (perPage === 100) {
			return pageOf(items, total)
		}

		return pageOf([], COUNTS[String(request?.query?.filter ?? '')] ?? 0, 1)
	})
}

function seedUser() {
	const authStore = useAuthStore(pinia)
	authStore.setAuthenticated(true)
	authStore.setSession({
		id: USER_ID,
		type: AUTH_TYPES.USER,
		exp: 0,
	})
	appQueryClient.setQueryData(currentUserQuery(USER_ID, AUTH_TYPES.USER).queryKey, {
		id: USER_ID,
		username: USERNAME,
		name: 'Alice',
		created: '2026-01-01T00:00:00Z',
	} as never)
}

async function mountYourWork(path = '/me') {
	router = createRouter({
		history: createMemoryHistory(),
		routes: [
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
				name: 'project.view',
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

	wrapper = mount(YourWork, {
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

describe('YourWork.vue', () => {
	beforeEach(() => {
		pinia = createPinia()
		setActivePinia(pinia)
		appI18n.global.locale.value = 'en'
		appQueryClient.clear()
		sdk.ticketsList.mockReset()
		mockTickets()
	})

	afterEach(() => {
		wrapper?.unmount()
		wrapper = undefined
		queryClient?.clear()
		queryClient = undefined
		appQueryClient.clear()
		vi.restoreAllMocks()
	})

	it('renders counter values from the paginated totals of each exact filter', async () => {
		seedUser()
		await mountYourWork()

		expect(wrapper!.find('[data-counter="assigned"] .your-work__counter-value').text()).toBe('5')
		expect(wrapper!.find('[data-counter="created"] .your-work__counter-value').text()).toBe('9')
		expect(wrapper!.find('[data-counter="overdue"] .your-work__counter-value').text()).toBe('2')
		expect(wrapper!.find('[data-counter="done"] .your-work__counter-value').text()).toBe('3')

		const filters = sdk.ticketsList.mock.calls.map(call => String(call[0]?.query?.filter ?? ''))
		expect(filters).toContain(`assignees in ${USERNAME}`)
		expect(filters).toContain(`created_by_id = ${USER_ID}`)
		expect(filters).toContain(`done = false && due_date < now && due_date != '0001-01-01T00:00:00Z' && assignees in ${USERNAME}`)
		expect(filters).toContain(`done = true && assignees in ${USERNAME}`)
	})

	it('links every counter to the filtered ticket list with the same filter', async () => {
		seedUser()
		await mountYourWork()

		const expected: Record<string, string> = {
			assigned: `assignees in ${USERNAME}`,
			created: `created_by_id = ${USER_ID}`,
			overdue: `done = false && due_date < now && due_date != '0001-01-01T00:00:00Z' && assignees in ${USERNAME}`,
			done: `done = true && assignees in ${USERNAME}`,
		}

		for (const [counter, filter] of Object.entries(expected)) {
			const link = wrapper!.find(`[data-counter="${counter}"]`)
			const href = link.attributes('href') as string
			const url = new URL(href, 'http://localhost')
			expect(url.pathname).toBe('/tickets/by/filter')
			expect(url.searchParams.get('filter')).toBe(filter)
		}
	})

	it('renders the priority bar chart and done/open donut from the bounded page', async () => {
		seedUser()
		mockTickets([
			{id: 1, priority: 5, done: false},
			{id: 2, priority: 5, done: true},
			{id: 3, priority: 4, done: false},
			{id: 4, priority: 3, done: false},
			{id: 5, priority: 2, done: true},
			{id: 6, priority: 1, done: false},
		])

		await mountYourWork()

		expect(wrapper!.find('.priority-bars').exists()).toBe(true)
		expect(wrapper!.find('.priority-bar[data-priority="5"] .priority-bar__count').text()).toBe('2')
		expect(wrapper!.find('.priority-bar[data-priority="4"] .priority-bar__count').text()).toBe('1')
		expect(wrapper!.find('.priority-bar[data-priority="3"] .priority-bar__count').text()).toBe('1')
		expect(wrapper!.find('.priority-bar[data-priority="2"] .priority-bar__count').text()).toBe('1')
		expect(wrapper!.find('.priority-bar[data-priority="1"] .priority-bar__count').text()).toBe('1')
		expect(wrapper!.find('.priority-bar[data-priority="0"] .priority-bar__count').text()).toBe('0')

		const donut = wrapper!.find('.done-donut')
		expect(donut.exists()).toBe(true)
		expect(donut.attributes('data-done')).toBe('2')
		expect(donut.attributes('data-open')).toBe('4')
		expect(wrapper!.find('[data-status="done"] .done-donut__legend-count').text()).toBe('2')
		expect(wrapper!.find('[data-status="open"] .done-donut__legend-count').text()).toBe('4')
	})

	it('labels the charts honestly when the page is truncated', async () => {
		seedUser()
		mockTickets([
			{id: 1, priority: 3, done: false},
			{id: 2, priority: 1, done: true},
		], 130)

		await mountYourWork()

		const note = wrapper!.find('.your-work__truncation')
		expect(note.exists()).toBe(true)
		expect(note.text()).toContain('2')
		expect(note.text()).toContain('130')
	})

	it('does not show a truncation note when the whole result fits the page', async () => {
		seedUser()
		mockTickets([{id: 1, priority: 3, done: false}], 1)

		await mountYourWork()

		expect(wrapper!.find('.your-work__truncation').exists()).toBe(false)
	})

	it('renders the recently updated tickets from the same page', async () => {
		seedUser()
		mockTickets([
			{id: 1, title: 'First ticket'},
			{id: 2, title: 'Second ticket'},
		], 2)

		await mountYourWork()

		const items = wrapper!.findAll('.your-work__recent-item')
		expect(items.length).toBe(2)
		expect(items[0].text()).toContain('First ticket')
		expect(items[0].find('a').attributes('href')).toBe('/tickets/1')
	})

	it('renders skeletons while the counters load', async () => {
		seedUser()
		sdk.ticketsList.mockImplementation(() => new Promise(() => {}))

		await mountYourWork()

		expect(wrapper!.findAll('.your-work__skeleton').length).toBeGreaterThan(0)
		expect(wrapper!.find('[data-counter="assigned"]').exists()).toBe(false)
	})

	it('renders an inline error state with retry when loading fails', async () => {
		seedUser()
		let rejectFirst!: (error: Error) => void
		sdk.ticketsList.mockImplementationOnce(() => new Promise((_resolve, reject) => {
			rejectFirst = reject
		}))

		await mountYourWork()

		rejectFirst(new Error('Your work failed'))
		await flushPromises()

		const errorEl = wrapper!.find('.your-work__error')
		expect(errorEl.exists()).toBe(true)
		expect(errorEl.attributes('role')).toBe('alert')

		mockTickets()
		await errorEl.find('button').trigger('click')
		await flushPromises()

		expect(wrapper!.find('.your-work__error').exists()).toBe(false)
		expect(wrapper!.find('[data-counter="assigned"] .your-work__counter-value').text()).toBe('5')
	})

	it('renders a real empty state when the user has no assigned tickets', async () => {
		seedUser()
		sdk.ticketsList.mockImplementation(async request => {
			const perPage = Number(request?.query?.per_page ?? 0)
			return pageOf([], 0, perPage === 100 ? 100 : 1)
		})

		await mountYourWork()

		expect(wrapper!.find('.your-work__empty').exists()).toBe(true)
		expect(wrapper!.find('.priority-bars').exists()).toBe(false)
		expect(wrapper!.find('.done-donut').exists()).toBe(false)
	})

	it('shows a sign-in required state and does not fetch when unauthenticated', async () => {
		await mountYourWork()

		expect(wrapper!.find('.your-work__sign-in-required').exists()).toBe(true)
		expect(sdk.ticketsList).not.toHaveBeenCalled()
	})
})
