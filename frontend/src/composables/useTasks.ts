import {computed, toValue, type MaybeRefOrGetter} from 'vue'
import {useInfiniteQuery, useQuery} from '@tanstack/vue-query'
import {tasksInfiniteQuery, tasksQuery, type TaskScope} from '@/client/queries/tasks'

export type UseTasksOptions = {
	enabled?: MaybeRefOrGetter<boolean>
	page?: MaybeRefOrGetter<number>
}

export function useTasks(
	scope: MaybeRefOrGetter<TaskScope>,
	{enabled = true, page = 1}: UseTasksOptions = {},
) {
	const query = useQuery(computed(() => ({
		...tasksQuery(toValue(scope), toValue(page)),
		enabled: toValue(enabled),
	})))
	const tasks = computed(() => query.data.value?.items ?? [])
	const total = computed(() => query.data.value?.total ?? 0)
	const totalPages = computed(() => query.data.value?.total_pages ?? 0)
	return {...query, tasks, total, totalPages}
}

// Infinite variant for lazy-loading views: pages accumulate while the user
// scrolls; hasMore + loadNextPage drive the scroll sentinel.
export function useInfiniteTasks(
	scope: MaybeRefOrGetter<TaskScope>,
	{enabled = true}: {enabled?: MaybeRefOrGetter<boolean>} = {},
) {
	const query = useInfiniteQuery(computed(() => ({
		...tasksInfiniteQuery(toValue(scope)),
		enabled: toValue(enabled),
	})))
	const tasks = computed(() => query.data.value?.pages.flatMap(page => page.items) ?? [])
	const total = computed(() => query.data.value?.pages[0]?.total ?? 0)
	const totalPages = computed(() => query.data.value?.pages[0]?.total_pages ?? 0)
	const hasMore = computed(() => query.hasNextPage.value)
	async function loadNextPage() {
		if (!query.hasNextPage.value || query.isFetchingNextPage.value) return
		await query.fetchNextPage()
	}
	return {...query, tasks, total, totalPages, hasMore, loadNextPage}
}
