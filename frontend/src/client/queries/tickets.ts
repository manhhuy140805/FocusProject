import {infiniteQueryOptions, queryOptions, type QueryKey} from '@tanstack/vue-query'
import {projectTicketsList, projectViewTicketsList, ticketsList, ticketsRead, ticketsReadByIndex} from '@/client/generated'
import type {
	Label,
	PaginatedTicket,
	Ticket,
	TicketAttachment,
	TicketReadOneBody,
	TicketReminder,
	TicketsListData,
	TicketsReadData,
	User,
} from '@/client/generated'
import {fetchAllPages} from './fetchAllPages'
import {normalizePageNumber, type Paginated} from './pagination'
import {queryClient} from '@/client/queryClient'

export type TicketFilterParams = Omit<NonNullable<TicketsListData['query']>, 'format' | 'page'>
export type TicketExpansion = NonNullable<NonNullable<TicketsReadData['query']>['expand']>
export type TicketScope = {
	project?: number | null,
	view?: number,
	params?: TicketFilterParams,
}

// The read-one body is a ticket plus max_permission, which the other ticket endpoints leave out.
export type TicketResponse = Omit<TicketReadOneBody,
	'id' |
	'title' |
	'description' |
	'done' |
	'priority' |
	'percent_done' |
	'hex_color' |
	'is_favorite' |
	'identifier' |
	'index' |
	'position' |
	'project_id' |
	'bucket_id' |
	'repeat_after' |
	'repeat_mode' |
	'cover_image_attachment_id' |
	'labels' |
	'assignees' |
	'reminders' |
	'attachments' |
	'related_tickets' |
	'reactions'
> & {
	id: number
	title: string
	description: string
	done: boolean
	priority: number
	percent_done: number
	hex_color: string
	is_favorite: boolean
	identifier: string
	index: number
	position: number
	project_id: number
	bucket_id: number
	repeat_after: number
	repeat_mode: number
	cover_image_attachment_id: number
	labels: Label[]
	assignees: User[]
	reminders: TicketReminder[]
	attachments: TicketAttachment[]
	related_tickets: Record<string, TicketResponse[]>
	reactions: Record<string, User[]>
}

export type PaginatedTicketResponse = Omit<PaginatedTicket, keyof Paginated<unknown>> & Paginated<TicketResponse>

export function getDefaultTicketFilterParams(): TicketFilterParams {
	return {
		sort_by: ['position', 'id'],
		order_by: ['asc', 'desc'],
		filter: '',
		filter_include_nulls: false,
		filter_timezone: '',
		q: '',
		expand: ['subtickets'],
	}
}

export function normalizeTicket(ticket: Ticket): TicketResponse {
	if (typeof ticket.id !== 'number') {
		throw new Error('Ticket response is missing an id')
	}

	return {
		...ticket,
		id: ticket.id,
		title: ticket.title ?? '',
		description: ticket.description ?? '',
		done: ticket.done ?? false,
		priority: ticket.priority ?? 0,
		percent_done: ticket.percent_done ?? 0,
		hex_color: ticket.hex_color ?? '',
		is_favorite: ticket.is_favorite ?? false,
		identifier: ticket.identifier ?? '',
		index: ticket.index ?? 0,
		position: ticket.position ?? 0,
		project_id: ticket.project_id ?? 0,
		bucket_id: ticket.bucket_id ?? 0,
		repeat_after: ticket.repeat_after ?? 0,
		repeat_mode: ticket.repeat_mode ?? 0,
		cover_image_attachment_id: ticket.cover_image_attachment_id ?? 0,
		labels: ticket.labels ?? [],
		assignees: ticket.assignees ?? [],
		reminders: ticket.reminders ?? [],
		attachments: ticket.attachments ?? [],
		related_tickets: Object.fromEntries(
			Object.entries(ticket.related_tickets ?? {})
				// The API nests relations one level deep; deeper copies can cycle back to the ticket.
				.map(([kind, related]) => [kind, (related ?? []).map(child => normalizeTicket({...child, related_tickets: {}}))]),
		),
		reactions: Object.fromEntries(
			Object.entries(ticket.reactions ?? {})
				.map(([reaction, users]) => [reaction, users ?? []]),
		),
	}
}

function normalizeTicketList(page: PaginatedTicket): PaginatedTicketResponse {
	return {
		...page,
		items: (page.items ?? []).map(normalizeTicket),
		total: page.total ?? 0,
		page: page.page ?? 1,
		per_page: page.per_page ?? 0,
		total_pages: page.total_pages ?? 0,
	}
}

const ticketKeyRoot = ['tickets'] as const

export const ticketKeys = {
	all: ticketKeyRoot,
	details: [...ticketKeyRoot, 'detail'] as const,
	detail: (id: number, expand: TicketExpansion = []) => [...ticketKeys.details, id, expand] as const,
	lists: [...ticketKeyRoot, 'list'] as const,
	allLists: [...ticketKeyRoot, 'all'] as const,
	allList: ({project = null, view = 0, params = {}}: TicketScope) =>
		[...ticketKeys.allLists, project, view, params] as const,
	list: ({project = null, view = 0, params = {}}: TicketScope, page = 1) =>
		[...ticketKeys.lists, project, view, params, normalizePageNumber(page)] as const,
	// The infinite variant holds every loaded page under one key, so the same
	// 'tickets/list' prefix invalidations still cover it.
	infiniteList: ({project = null, view = 0, params = {}}: TicketScope) =>
		[...ticketKeys.lists, project, view, params, 'infinite'] as const,
	projectOf: (key: QueryKey): number | null | undefined => key[1] === 'list' || key[1] === 'all'
		? key[2] as number | null
		: undefined,
	viewOf: (key: QueryKey): number | undefined => key[1] === 'list' || key[1] === 'all'
		? key[3] as number
		: undefined,
	paramsOf: (key: QueryKey): TicketFilterParams | undefined => key[1] === 'list' || key[1] === 'all'
		? key[4] as TicketFilterParams
		: undefined,
}

async function fetchTicketList(
	{project = null, view = 0, params = {}}: TicketScope,
	page: number,
	signal?: AbortSignal,
) {
	const query = {...params, page}
	if (project === null) return (await ticketsList({query, signal})).data
	if (view) return (await projectViewTicketsList({path: {project, view}, query, signal})).data
	return (await projectTicketsList({path: {project}, query, signal})).data
}

export function ticketQuery(id: number, expand: TicketExpansion = []) {
	return queryOptions({
		queryKey: ticketKeys.detail(id, expand),
		queryFn: async ({signal}) => normalizeTicket((await ticketsRead({
			path: {ticket: id},
			query: {expand},
			signal,
		})).data),
		enabled: id > 0,
	})
}

// Resolves the numeric ticket id behind a per-project ticket address
// (/tickets/:project/:index). The server follows up with a redirect when the
// ticket has moved, so the returned ticket is always the current one.
export async function fetchTicketIdByIndex(project: string, index: number): Promise<number> {
	const result = await ticketsReadByIndex({path: {project, index}})
	if (result.data.id == null) {
		throw new Error(`Ticket index ${index} not found in project ${project}`)
	}
	return result.data.id
}

// Resolves an old ticket-code address (/tickets/PROJ-97) after tickets were
// renumbered: historical indexes are looked up through their aliases first.
export async function fetchTicketIdByLegacyIndex(project: string, index: number): Promise<number> {
	const result = await ticketsReadByIndex({path: {project, index}, query: {legacy: true}})
	if (result.data.id == null) {
		throw new Error(`Ticket index ${index} not found in project ${project}`)
	}
	return result.data.id
}

// Resolves a ticket-code address (/tickets/PROJ-97) to the numeric ticket id for
// readers that only take an id, e.g. ticket link pills. Its own query key so
// many pills for the same ticket share one lookup.
export function ticketIdByIndexQuery(project: string, index: number) {
	return queryOptions({
		queryKey: [...ticketKeyRoot, 'id-by-index', project, index] as const,
		queryFn: () => fetchTicketIdByIndex(project, index),
	})
}

// Historical ticket-code lookup: old indexes resolve through the alias table.
export function ticketIdByLegacyIndexQuery(project: string, index: number) {
	return queryOptions({
		queryKey: [...ticketKeyRoot, 'id-by-legacy-index', project, index] as const,
		queryFn: () => fetchTicketIdByLegacyIndex(project, index),
	})
}

// The full ticket behind a ticket-code address (/tickets/CNF-126), e.g. for the
// quick actions' direct ticket-code match.
export function ticketByIndexQuery(project: string, index: number) {
	return queryOptions({
		queryKey: [...ticketKeyRoot, 'by-index', project, index] as const,
		queryFn: async () => normalizeTicket((await ticketsReadByIndex({path: {project, index}})).data),
	})
}

export function ticketsQuery(scope: TicketScope = {}, requestedPage = 1) {
	const page = normalizePageNumber(requestedPage)
	return queryOptions({
		queryKey: ticketKeys.list(scope, page),
		queryFn: async ({signal}) => normalizeTicketList(await fetchTicketList(scope, page, signal)),
	})
}

// Lazy-loading variant: every fetched page accumulates under one key, so the
// list and table views can append pages while scrolling (hasNextPage comes
// from the server's pagination metadata).
export function ticketsInfiniteQuery(scope: TicketScope = {}) {
	return infiniteQueryOptions({
		queryKey: ticketKeys.infiniteList(scope),
		queryFn: async ({signal, pageParam}) =>
			normalizeTicketList(await fetchTicketList(scope, normalizePageNumber(pageParam as number), signal)),
		initialPageParam: 1,
		getNextPageParam: lastPage => (
			lastPage.per_page > 0 && lastPage.page < lastPage.total_pages
				? lastPage.page + 1
				: undefined
		),
	})
}

export function ensureTicket(id: number, expand: TicketExpansion = []) {
	return queryClient.ensureQueryData(ticketQuery(id, expand))
}

export function allTicketsQuery(scope: TicketScope) {
	return queryOptions({
		queryKey: ticketKeys.allList(scope),
		queryFn: ({signal}) => fetchAllPages(
			async page => normalizeTicketList(await fetchTicketList(scope, page, signal)),
		),
	})
}
