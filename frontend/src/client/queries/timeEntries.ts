import {
	queryOptions,
	useMutation,
	type QueryClient,
} from '@tanstack/vue-query'
import {
	timeEntriesCreate,
	timeEntriesDelete,
	timeEntriesList,
	timeEntriesTimerStop,
	timeEntriesUpdate,
} from '@/client/generated'
import type {
	TimeEntry,
	TimeEntryWritable,
	User,
} from '@/client/generated'
import {normalizeTicket, type TicketResponse} from './tickets'
import {contextMutationOptions} from './contextMutation'
import {
	toPaginated,
	totalPagesFor,
	type Paginated,
} from './pagination'
import {
	invalidateTicketMembership,
	mapTicketEverywhere,
} from './ticketCache'

export type TimeEntryResponse = Omit<TimeEntry, 'id' | 'user' | 'ticket' | 'ticket_id' | 'project_id' | 'comment'> &
	Required<Pick<TimeEntry, 'id' | 'ticket_id' | 'project_id' | 'comment'>> &
	{user: User & Required<Pick<User, 'id'>>, ticket?: TicketResponse}

export type TimeEntryPage = Paginated<TimeEntryResponse>

export function isPrivateEntry(entry: Pick<TimeEntryResponse, 'ticket_id' | 'project_id'>): boolean {
	return entry.ticket_id === 0 && entry.project_id === 0
}

export function normalizeTimeEntry(entry: TimeEntry): TimeEntryResponse {
	return {
		...entry,
		id: entry.id ?? 0,
		user: {...entry.user, id: entry.user?.id ?? 0},
		ticket: entry.ticket ? normalizeTicket(entry.ticket) : undefined,
		ticket_id: entry.ticket_id ?? 0,
		project_id: entry.project_id ?? 0,
		comment: entry.comment ?? '',
	}
}

export const timeEntryKeys = {
	all: ['time-entries'] as const,
	lists: ['time-entries', 'list'] as const,
	list: (filter: string, timezone: string, page: number) => ['time-entries', 'list', filter, timezone, page] as const,
	activeTimers: ['time-entries', 'active'] as const,
	active: (userId: number) => ['time-entries', 'active', userId] as const,
}

export function timeEntriesQuery(filter: string, timezone: string, page: number) {
	return queryOptions({
		queryKey: timeEntryKeys.list(filter, timezone, page),
		queryFn: async ({signal}): Promise<TimeEntryPage> => {
			const {data} = await timeEntriesList({
				query: {
					filter,
					filter_timezone: timezone,
					page,
				},
				signal,
			})
			return toPaginated({
				...data,
				items: data.items?.map(normalizeTimeEntry),
			}, page)
		},
	})
}

export function activeTimerQuery(userId: number) {
	return queryOptions({
		queryKey: timeEntryKeys.active(userId),
		queryFn: async ({signal}) => {
			if (userId <= 0) return null
			const {data} = await timeEntriesList({
				query: {
					filter: `user_id = ${userId} && end_time = null`,
					per_page: 1,
				},
				signal,
			})
			return data.items?.[0] ? normalizeTimeEntry(data.items[0]) : null
		},
	})
}

export function patchTimeEntry(client: QueryClient, entry: TimeEntry) {
	const normalized = normalizeTimeEntry(entry)
	client.setQueriesData<TimeEntryPage>({queryKey: timeEntryKeys.lists}, current =>
		current?.items.some(item => item.id === entry.id)
			? {
				...current,
				items: current.items.map(item => item.id === entry.id ? normalized : item),
			}
			: undefined,
	)
	client.setQueryData<TimeEntryResponse | null>(timeEntryKeys.active(normalized.user.id), current => {
		if (current === undefined) return current
		if (!entry.end_time) return normalized
		return current?.id === entry.id ? null : current
	})
}

export function removeTimeEntry(client: QueryClient, id: number) {
	client.setQueriesData<TimeEntryPage>({queryKey: timeEntryKeys.lists}, current => {
		if (!current?.items.some(entry => entry.id === id)) return undefined
		const total = Math.max(0, current.total - 1)
		return {
			...current,
			items: current.items.filter(entry => entry.id !== id),
			total,
			total_pages: totalPagesFor(current, total),
		}
	})
	client.setQueriesData<TimeEntryResponse | null>({queryKey: timeEntryKeys.activeTimers}, current =>
		current?.id === id ? null : undefined,
	)
}

function bumpTicketEntryCount(client: QueryClient, ticketId: number, delta: number) {
	if (ticketId <= 0) return
	mapTicketEverywhere(client, ticketId, ticket => ({
		...ticket,
		time_entries_count: ticket.time_entries_count === undefined
			? undefined
			: Math.max(0, ticket.time_entries_count + delta),
	}))
}

function settle(client: QueryClient, ticketId?: number) {
	return Promise.all([
		client.invalidateQueries({queryKey: timeEntryKeys.all}),
		invalidateTicketMembership(client, ticketId === 0 ? undefined : ticketId),
	])
}

export function createTimeEntryMutationOptions() {
	return contextMutationOptions({
		mutationFn: async (body: TimeEntryWritable) => (await timeEntriesCreate({body})).data,
		onSuccess: (entry, _input, client) => {
			patchTimeEntry(client, entry)
			bumpTicketEntryCount(client, entry.ticket_id ?? 0, 1)
		},
		onSettled: (input, client) => settle(client, input.ticket_id),
	})
}

export type UpdateTimeEntryInput = TimeEntryWritable & Required<Pick<TimeEntry, 'id'>>

export function cachedTicketIdOf(client: QueryClient, id: number): number | undefined {
	for (const [, page] of client.getQueriesData<TimeEntryPage>({queryKey: timeEntryKeys.lists})) {
		const cached = page?.items.find(entry => entry.id === id)
		if (cached) return cached.ticket_id
	}
	for (const [, timer] of client.getQueriesData<TimeEntryResponse | null>({queryKey: timeEntryKeys.activeTimers})) {
		if (timer?.id === id) return timer.ticket_id
	}
	return undefined
}

export function updateTimeEntryMutationOptions() {
	return contextMutationOptions({
		mutationFn: async ({
			id,
			...body
		}: UpdateTimeEntryInput) =>
			(await timeEntriesUpdate({
				path: {id},
				body,
			})).data,
		onSuccess: (entry, {id}, client) => {
			const previousTicketId = cachedTicketIdOf(client, id)
			patchTimeEntry(client, entry)
			const ticketId = entry.ticket_id ?? 0
			if (previousTicketId === undefined || previousTicketId === ticketId) return
			bumpTicketEntryCount(client, previousTicketId, -1)
			bumpTicketEntryCount(client, ticketId, 1)
		},
		onSettled: (input, client) => settle(client, input.ticket_id),
	})
}

export function stopTimerMutationOptions() {
	return contextMutationOptions({
		mutationFn: async () => (await timeEntriesTimerStop()).data,
		onSuccess: (entry, _input, client) => patchTimeEntry(client, entry),
		// Stopping changes no ticket-derived data (the entry was already counted at create); settle() would also mark every ticket list/board stale.
		onSettled: (_input, client) => client.invalidateQueries({queryKey: timeEntryKeys.all}),
	})
}

// ticket_id is 0 for entries booked straight onto a project; those have no ticket count to adjust.
export type DeleteTimeEntryInput = {
	id: number
	ticketId: number
}

export function deleteTimeEntryMutationOptions() {
	return contextMutationOptions({
		mutationFn: async ({id}: DeleteTimeEntryInput) => { await timeEntriesDelete({path: {id}}) },
		onSuccess: (_data, {id, ticketId}, client) => {
			removeTimeEntry(client, id)
			bumpTicketEntryCount(client, ticketId, -1)
		},
		onSettled: ({ticketId}, client) => settle(client, ticketId),
	})
}

export function useCreateTimeEntryMutation() {
	return useMutation(createTimeEntryMutationOptions())
}

export function useUpdateTimeEntryMutation() {
	return useMutation(updateTimeEntryMutationOptions())
}

export function useStopTimerMutation() {
	return useMutation(stopTimerMutationOptions())
}

export function useDeleteTimeEntryMutation() {
	return useMutation(deleteTimeEntryMutationOptions())
}
