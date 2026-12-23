import {createPinia} from 'pinia'
import {afterEach, beforeEach, describe, expect, it, vi} from 'vitest'
import {QueryClient, VueQueryPlugin} from '@tanstack/vue-query'
import {reactive} from 'vue'
import {enableAutoUnmount, flushPromises, shallowMount} from '@vue/test-utils'
import {createMemoryHistory, createRouter} from 'vue-router'

const sdk = vi.hoisted(() => ({
	ticketsList: vi.fn(async (_request: {query: Record<string, unknown>}) => ({
		data: {items: [], total: 0, total_pages: 1},
	})),
	projectTicketsList: vi.fn(async (_request: {path: {project: number}, query: Record<string, unknown>}) => ({
		data: {items: [], total: 0, total_pages: 1},
	})),
}))

vi.mock('@/client/generated', () => sdk)

const auth = reactive({
	authenticated: true,
	settings: {frontend_settings: {filter_id_used_on_overview: undefined as number | undefined, sidebar_width: 250}},
})

vi.mock('@/stores/auth', () => ({useAuthStore: () => auth}))
vi.mock('@/composables/useProjects', () => ({useProjects: () => ({projects: {42: {id: 42}}})}))
vi.mock('@/composables/useLabels', () => ({useLabels: () => ({getLabelById: vi.fn()})}))
vi.mock('@/helpers/setTitle', () => ({setTitle: vi.fn()}))
vi.mock('vue-i18n', async importOriginal => ({
	...await importOriginal<typeof import('vue-i18n')>(),
	useI18n: () => ({t: (key: string) => key}),
}))

import ShowTickets from './ShowTickets.vue'

enableAutoUnmount(afterEach)

async function mountShowTickets(props: Record<string, unknown> = {}) {
	const router = createRouter({
		history: createMemoryHistory(),
		routes: [{path: '/', component: {render: () => null}}],
	})
	await router.push('/')
	return shallowMount(ShowTickets, {
		props,
		global: {
			plugins: [
				createPinia(),
				router,
				[VueQueryPlugin, {queryClient: new QueryClient({defaultOptions: {queries: {staleTime: 0, retry: false}}})}],
			],
			mocks: {$t: (key: string) => key},
			stubs: {
				Card: {template: '<div class="card"><slot /></div>'},
				XButton: true,
				'i18n-t': true,
				DatepickerWithRange: {render: () => null},
				EmptyState: {props: ['title'], template: '<div class="empty-state-stub">{{ title }}</div>'},
				ErrorState: {
					props: ['error', 'retrying'],
					emits: ['retry'],
					template: '<div class="error-state-stub" role="alert"><button @click="$emit(\'retry\')">retry</button></div>',
				},
				Skeleton: {template: '<span class="skeleton-stub" />'},
			},
			directives: {tooltip: () => {}, cy: () => {}},
		},
	})
}

async function mountUpcoming() {
	return mountShowTickets({
		dateFrom: 'now/d',
		dateTo: 'now/d+1d',
	})
}

function lastQuery(): Record<string, unknown> {
	return sdk.ticketsList.mock.lastCall![0].query
}

describe('Upcoming filters', () => {
	beforeEach(() => {
		sdk.ticketsList.mockClear()
		sdk.projectTicketsList.mockClear()
		auth.settings.frontend_settings.filter_id_used_on_overview = undefined
	})

	it('reloads tickets when overdue tickets are enabled and disabled', async () => {
		const wrapper = await mountUpcoming()
		await flushPromises()
		expect(sdk.ticketsList).toHaveBeenCalledTimes(1)
		expect(lastQuery().filter).toBe("done = false && due_date < 'now/d+1d' && due_date > 'now/d'")

		await wrapper.setProps({showOverdue: true})
		await flushPromises()
		expect(sdk.ticketsList).toHaveBeenCalledTimes(2)
		expect(lastQuery().filter).toBe("done = false && due_date < 'now/d+1d'")

		await wrapper.setProps({showOverdue: false})
		await flushPromises()
		expect(sdk.ticketsList).toHaveBeenCalledTimes(3)
		expect(lastQuery().filter).toBe("done = false && due_date < 'now/d+1d' && due_date > 'now/d'")
	})

	it('reloads tickets when undated tickets are enabled and disabled', async () => {
		const wrapper = await mountUpcoming()
		await flushPromises()

		await wrapper.setProps({showNulls: true})
		await flushPromises()
		expect(sdk.ticketsList).toHaveBeenCalledTimes(2)
		expect(lastQuery().filter_include_nulls).toBe(true)

		await wrapper.setProps({showNulls: false})
		await flushPromises()
		expect(sdk.ticketsList).toHaveBeenCalledTimes(3)
		expect(lastQuery().filter_include_nulls).toBe(false)
	})

	it('sorts by due date, then priority, then newest first', async () => {
		await mountUpcoming()
		await flushPromises()
		expect(lastQuery().sort_by).toEqual(['due_date', 'priority', 'id'])
		expect(lastQuery().order_by).toEqual(['asc', 'desc', 'desc'])
	})

	it('does not reload tickets when sidebar settings change', async () => {
		await mountUpcoming()
		await flushPromises()

		auth.settings = {frontend_settings: {filter_id_used_on_overview: undefined, sidebar_width: 300}}
		await flushPromises()
		expect(sdk.ticketsList).toHaveBeenCalledTimes(1)
	})
})

describe('Overview states and saved filter preservation', () => {
	beforeEach(() => {
		sdk.ticketsList.mockReset()
		sdk.ticketsList.mockResolvedValue({data: {items: [], total: 0, total_pages: 1}})
		sdk.projectTicketsList.mockReset()
		sdk.projectTicketsList.mockResolvedValue({data: {items: [], total: 0, total_pages: 1}})
		auth.settings.frontend_settings.filter_id_used_on_overview = undefined
	})

	it('uses filter_id_used_on_overview on overview when no labelIds are set and bypasses it for label filtering', async () => {
		auth.settings.frontend_settings.filter_id_used_on_overview = 42
		const wrapper = await mountShowTickets()
		await flushPromises()

		expect(sdk.projectTicketsList).toHaveBeenCalledWith(
			expect.objectContaining({path: {project: 42}}),
		)

		await wrapper.setProps({labelIds: ['7']})
		await flushPromises()

		expect(sdk.ticketsList).toHaveBeenCalledTimes(1)
		expect(lastQuery().filter).toBe('done = false && labels in 7')
	})

	it('renders Skeleton while loading, EmptyState when empty, and ErrorState on failure', async () => {
		let rejectFetch!: (err: Error) => void
		sdk.ticketsList.mockImplementationOnce(() => new Promise((_resolve, reject) => {
			rejectFetch = reject
		}))

		const wrapper = await mountShowTickets()
		expect(wrapper.find('.show-tickets-skeleton-card').exists()).toBe(true)

		rejectFetch(new Error('Failed to load'))
		await flushPromises()

		const errorEl = wrapper.find('.error-state-stub')
		expect(errorEl.exists()).toBe(true)

		sdk.ticketsList.mockResolvedValue({data: {items: [], total: 0, total_pages: 1}})
		await errorEl.find('button').trigger('click')
		await flushPromises()

		expect(wrapper.find('.error-state-stub').exists()).toBe(false)
		expect(wrapper.find('.empty-state-stub').exists()).toBe(true)
		expect(wrapper.find('.empty-state-stub').text()).toBe('ticket.show.noTickets')
	})
})
