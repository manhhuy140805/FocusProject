import {computed, toValue, type MaybeRefOrGetter} from 'vue'
import {useQuery} from '@tanstack/vue-query'
import {ticketsQuery} from '@/client/queries/tickets'
import {useAuthStore} from '@/stores/auth'

export const DASHBOARD_METRIC_FILTERS = {
	active: 'done = false',
	completed: 'done = true',
	overdue: 'done = false && due_date < now && due_date != \'0001-01-01T00:00:00Z\'',
	upcoming: 'done = false && due_date >= now && due_date <= now+7d',
} as const

export interface UseDashboardMetricsOptions {
	enabled?: MaybeRefOrGetter<boolean>
}

function useMetricCountQuery(
	filter: string,
	isEnabled: MaybeRefOrGetter<boolean>,
	timezone: MaybeRefOrGetter<string | undefined>,
) {
	return useQuery(computed(() => ({
		...ticketsQuery({
			project: null,
			params: {
				filter,
				filter_include_nulls: false,
				filter_timezone: toValue(timezone) ?? '',
				per_page: 1,
			},
		}),
		enabled: toValue(isEnabled),
		meta: {handlesError: true},
	})))
}

/**
 * Fetches lightweight dashboard ticket counts (`per_page: 1`) from `GET /api/v2/tickets`
 * using `total` in the paginated response without sweeping all pages.
 */
export function useDashboardMetrics(options: UseDashboardMetricsOptions = {}) {
	const authStore = useAuthStore()

	const isEnabled = computed(() =>
		Boolean(authStore.authenticated) && (options.enabled === undefined ? true : toValue(options.enabled)),
	)
	const timezone = computed(() => authStore.settings?.timezone ?? '')

	const activeQuery = useMetricCountQuery(DASHBOARD_METRIC_FILTERS.active, isEnabled, timezone)
	const completedQuery = useMetricCountQuery(DASHBOARD_METRIC_FILTERS.completed, isEnabled, timezone)
	const overdueQuery = useMetricCountQuery(DASHBOARD_METRIC_FILTERS.overdue, isEnabled, timezone)
	const upcomingQuery = useMetricCountQuery(DASHBOARD_METRIC_FILTERS.upcoming, isEnabled, timezone)

	const queries = [activeQuery, completedQuery, overdueQuery, upcomingQuery]

	const activeCount = computed(() => activeQuery.data.value?.total ?? 0)
	const completedCount = computed(() => completedQuery.data.value?.total ?? 0)
	const overdueCount = computed(() => overdueQuery.data.value?.total ?? 0)
	const upcomingCount = computed(() => upcomingQuery.data.value?.total ?? 0)

	const isLoading = computed(() =>
		isEnabled.value && queries.some(q => q.isPending.value),
	)
	const isFetching = computed(() => queries.some(q => q.isFetching.value))
	const isError = computed(() => queries.some(q => q.isError.value))
	const error = computed(() => queries.find(q => q.error.value != null)?.error.value ?? null)

	async function refetch() {
		await Promise.all(queries.map(q => q.refetch()))
	}

	return {
		activeCount,
		completedCount,
		overdueCount,
		upcomingCount,
		isLoading,
		isFetching,
		isError,
		error,
		refetch,
	}
}
