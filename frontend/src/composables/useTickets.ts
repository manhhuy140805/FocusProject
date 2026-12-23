import {computed, toValue, type MaybeRefOrGetter} from 'vue'
import {useInfiniteQuery, useQuery} from '@tanstack/vue-query'
import {ticketsInfiniteQuery, ticketsQuery, type TicketScope} from '@/client/queries/tickets'

export type UseTicketsOptions = {
	enabled?: MaybeRefOrGetter<boolean>
	page?: MaybeRefOrGetter<number>
}

export function useTickets(
	scope: MaybeRefOrGetter<TicketScope>,
	{enabled = true, page = 1}: UseTicketsOptions = {},
) {
	const query = useQuery(computed(() => ({
		...ticketsQuery(toValue(scope), toValue(page)),
		enabled: toValue(enabled),
	})))
	const tickets = computed(() => query.data.value?.items ?? [])
	const total = computed(() => query.data.value?.total ?? 0)
	const totalPages = computed(() => query.data.value?.total_pages ?? 0)
	return {...query, tickets, total, totalPages}
}

// Infinite variant for lazy-loading views: pages accumulate while the user
// scrolls; hasMore + loadNextPage drive the scroll sentinel.
export function useInfiniteTickets(
	scope: MaybeRefOrGetter<TicketScope>,
	{enabled = true}: {enabled?: MaybeRefOrGetter<boolean>} = {},
) {
	const query = useInfiniteQuery(computed(() => ({
		...ticketsInfiniteQuery(toValue(scope)),
		enabled: toValue(enabled),
	})))
	const tickets = computed(() => query.data.value?.pages.flatMap(page => page.items) ?? [])
	const total = computed(() => query.data.value?.pages[0]?.total ?? 0)
	const totalPages = computed(() => query.data.value?.pages[0]?.total_pages ?? 0)
	const hasMore = computed(() => query.hasNextPage.value)
	async function loadNextPage() {
		if (!query.hasNextPage.value || query.isFetchingNextPage.value) return
		await query.fetchNextPage()
	}
	return {...query, tickets, total, totalPages, hasMore, loadNextPage}
}
