import {
	useMutation,
	type QueryClient,
	type QueryKey,
} from '@tanstack/vue-query'
import type {TimeEntry} from '@/client/generated'
import {contextMutationOptions} from './contextMutation'
import {
	cachedTicketIdOf,
	normalizeTimeEntry,
	patchTimeEntry,
	removeTimeEntry,
	timeEntryKeys,
	type TimeEntryResponse,
} from './timeEntries'
import {notificationKeys} from './notifications'
import {commentKeys} from './comments'
import {ticketKeys} from './tickets'
import {
	invalidateTicketMembership,
	ticketQueryKeys,
} from './ticketCache'

export const CACHE_EVENTS = [
	'timer.created',
	'timer.updated',
	'timer.deleted',
	'notification.created',
] as const

export type ServerCacheEventName = typeof CACHE_EVENTS[number]

type TimerEvent = 'timer.created' | 'timer.updated' | 'timer.deleted'
export type ServerCacheEvent =
	| {
		kind: TimerEvent,
		entry: TimeEntryResponse,
	}
	| {
		kind: 'notifications',
		ticketId?: number,
	}
	| {
		kind: 'subscribed',
		since: number,
	}
	| {kind: 'reconnect'}

function isRecord(value: unknown): value is Record<string, unknown> {
	return typeof value === 'object' && value !== null
}

export function parseServerCacheEvent(
	event: ServerCacheEventName,
	data: unknown,
	currentUserId: number | undefined,
): ServerCacheEvent | null {
	if (!isRecord(data)) return null
	if (event === 'timer.created' || event === 'timer.updated' || event === 'timer.deleted') {
		if (currentUserId === undefined || !isRecord(data.user) || data.user.id !== currentUserId) return null
		if (typeof data.id !== 'number' || data.id <= 0) return null
		if (data.ticket_id !== undefined && data.ticket_id !== null && typeof data.ticket_id !== 'number') return null
		return {
			kind: event,
			entry: normalizeTimeEntry(data as TimeEntry),
		}
	}
	if (event === 'notification.created') {
		const ticket = data.name === 'ticket.comment' && isRecord(data.notification) ? data.notification.ticket : undefined
		const ticketId = isRecord(ticket) && typeof ticket.id === 'number' && ticket.id > 0 ? ticket.id : undefined
		if (ticketId === undefined && !(typeof data.id === 'number' && data.id > 0)) return null
		return {
			kind: 'notifications',
			ticketId,
		}
	}
	return null
}

const startsWith = (key: QueryKey, prefix: readonly unknown[]) => prefix.every((part, index) => key[index] === part)
const isTicketDetailKey = (key: QueryKey) => startsWith(key, ticketKeys.details)

const SUBSCRIBE_SWEEP_KEYS = [
	notificationKeys.all,
	timeEntryKeys.all,
	commentKeys.all,
	ticketKeys.details,
]

// Only collections that already hold the ticket can have gone stale; its own detail key is invalidated anyway.
async function invalidateCachedTicket(client: QueryClient, ticketId: number | undefined): Promise<void> {
	if (!ticketId) return
	const heldByCollection = ticketQueryKeys(client, ticketId).some(key => !isTicketDetailKey(key))
	await Promise.all([
		client.invalidateQueries({queryKey: ticketKeys.detail(ticketId)}),
		...(heldByCollection ? [invalidateTicketMembership(client)] : []),
	])
}

export function serverCacheEventMutationOptions() {
	return contextMutationOptions({
		mutationFn: async (event: ServerCacheEvent) => event,
		onSettled: (event, client) => {
			if ('entry' in event) {
				// The payload carries only the new ticket, so a reassignment would leave the old one's count stale.
				const previousTicketId = event.kind === 'timer.updated' ? cachedTicketIdOf(client, event.entry.id) : undefined
				if (event.kind === 'timer.deleted') removeTimeEntry(client, event.entry.id)
				else patchTimeEntry(client, event.entry)
				return Promise.all([
					// Whether a new entry belongs to a server-filtered list cannot be decided from the payload.
					...(event.kind === 'timer.created' ? [client.invalidateQueries({queryKey: timeEntryKeys.lists})] : []),
					invalidateCachedTicket(client, event.entry.ticket_id),
					...(previousTicketId === event.entry.ticket_id ? [] : [invalidateCachedTicket(client, previousTicketId)]),
				])
			}
			if (event.kind === 'notifications') {
				const ticketId = event.ticketId
				return Promise.all([
					client.invalidateQueries({queryKey: notificationKeys.all}),
					...(ticketId === undefined ? [] : [
						client.invalidateQueries({queryKey: commentKeys.ticket(ticketId)}),
						invalidateCachedTicket(client, ticketId),
					]),
				])
			}
			if (event.kind === 'subscribed') {
				// Data that arrived before the subscribe frames went out may have missed an event nobody saw.
				return client.invalidateQueries({
					predicate: query => query.state.dataUpdatedAt > 0
						&& query.state.dataUpdatedAt < event.since
						&& SUBSCRIBE_SWEEP_KEYS.some(prefix => startsWith(query.queryKey, prefix)),
				})
			}
			return Promise.all([
				client.invalidateQueries({queryKey: timeEntryKeys.all}),
				client.invalidateQueries({queryKey: notificationKeys.all}),
				client.invalidateQueries({queryKey: commentKeys.all}),
				client.invalidateQueries({queryKey: ticketKeys.details}),
				invalidateTicketMembership(client),
			])
		},
		toastError: () => false,
	})
}

export function useServerCacheEventMutation() {
	return useMutation(serverCacheEventMutationOptions())
}
