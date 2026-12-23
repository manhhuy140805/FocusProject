import {defineComponent, ref} from 'vue'
import {afterEach, beforeEach, describe, expect, it, vi} from 'vitest'
import {enableAutoUnmount, flushPromises, mount} from '@vue/test-utils'
import {QueryClient, VueQueryPlugin} from '@tanstack/vue-query'
import {createPinia, setActivePinia} from 'pinia'

const sdk = vi.hoisted(() => ({
	ticketsList: vi.fn(async (_request: {query?: Record<string, unknown>}) => ({
		data: {items: [], total: 0, page: 1, per_page: 1, total_pages: 0},
	})),
}))

vi.mock('@/client/generated', () => sdk)

import {useAuthStore} from '@/stores/auth'
import {AUTH_TYPES} from '@/constants/auth'
import {queryClient as appQueryClient} from '@/client/queryClient'
import {currentUserQuery} from '@/client/queries/account'
import {DASHBOARD_METRIC_FILTERS, useDashboardMetrics} from './useDashboardMetrics'

enableAutoUnmount(afterEach)

function mountMetrics(enabled?: () => boolean) {
	let result!: ReturnType<typeof useDashboardMetrics>
	const queryClient = new QueryClient({
		defaultOptions: {
			queries: {retry: false},
		},
	})

	const Comp = defineComponent({
		setup() {
			result = useDashboardMetrics(enabled ? {enabled} : {})
			return () => null
		},
	})

	const wrapper = mount(Comp, {
		global: {
			plugins: [[VueQueryPlugin, {queryClient}]],
		},
	})

	return {wrapper, result, queryClient}
}

describe('useDashboardMetrics', () => {
	beforeEach(() => {
		setActivePinia(createPinia())
		appQueryClient.clear()
		const authStore = useAuthStore()
		authStore.setAuthenticated(true)
		authStore.setSession({
			id: 1,
			type: AUTH_TYPES.USER,
			exp: 0,
		})
		appQueryClient.setQueryData(currentUserQuery(1, AUTH_TYPES.USER).queryKey, {
			id: 1,
			username: 'alice',
			settings: {timezone: 'Asia/Ho_Chi_Minh'},
		} as never)
		sdk.ticketsList.mockClear()
	})

	it('queries all four metric counts with per_page: 1 and exact filters', async () => {
		const countsByFilter: Record<string, number> = {
			[DASHBOARD_METRIC_FILTERS.active]: 12,
			[DASHBOARD_METRIC_FILTERS.completed]: 34,
			[DASHBOARD_METRIC_FILTERS.overdue]: 3,
			[DASHBOARD_METRIC_FILTERS.upcoming]: 5,
		}

		sdk.ticketsList.mockImplementation(async request => {
			const filter = String(request?.query?.filter ?? '')
			return {
				data: {
					items: [],
					total: countsByFilter[filter] ?? 0,
					page: 1,
					per_page: 1,
					total_pages: 1,
				},
			}
		})

		const {result} = mountMetrics()
		expect(result.isLoading.value).toBe(true)

		await flushPromises()

		expect(sdk.ticketsList).toHaveBeenCalledTimes(4)
		for (const call of sdk.ticketsList.mock.calls) {
			expect(call[0].query).toEqual(
				expect.objectContaining({
					per_page: 1,
					page: 1,
					filter_include_nulls: false,
					filter_timezone: 'Asia/Ho_Chi_Minh',
				}),
			)
		}

		const calledFilters = sdk.ticketsList.mock.calls.map(c => c[0].query?.filter)
		expect(calledFilters).toEqual(
			expect.arrayContaining([
				DASHBOARD_METRIC_FILTERS.active,
				DASHBOARD_METRIC_FILTERS.completed,
				DASHBOARD_METRIC_FILTERS.overdue,
				DASHBOARD_METRIC_FILTERS.upcoming,
			]),
		)

		expect(result.activeCount.value).toBe(12)
		expect(result.completedCount.value).toBe(34)
		expect(result.overdueCount.value).toBe(3)
		expect(result.upcomingCount.value).toBe(5)
		expect(result.isLoading.value).toBe(false)
		expect(result.isError.value).toBe(false)
	})

	it('does not fetch when disabled or unauthenticated', async () => {
		const authStore = useAuthStore()
		authStore.setAuthenticated(false)
		const enabledFlag = ref(true)

		const {result} = mountMetrics(() => enabledFlag.value)
		await flushPromises()

		expect(sdk.ticketsList).not.toHaveBeenCalled()
		expect(result.isLoading.value).toBe(false)

		authStore.setAuthenticated(true)
		enabledFlag.value = false
		await flushPromises()
		expect(sdk.ticketsList).not.toHaveBeenCalled()
	})

	it('exposes error state and refetches on retry', async () => {
		const boom = new Error('Network failure')
		sdk.ticketsList.mockRejectedValueOnce(boom)

		const {result} = mountMetrics()
		await flushPromises()

		expect(result.isError.value).toBe(true)
		expect(result.error.value).toBe(boom)

		sdk.ticketsList.mockResolvedValue({
			data: {items: [], total: 7, page: 1, per_page: 1, total_pages: 1},
		})
		await result.refetch()
		await flushPromises()

		expect(result.isError.value).toBe(false)
		expect(result.error.value).toBeNull()
		expect(result.activeCount.value).toBe(7)
	})
})
