import {hashKey, type QueryClient, type QueryKey} from '@tanstack/vue-query'
import type {ProjectView, Ticket} from '@/client/generated'
import {getDefaultBucketId, mapTicketsDeep, mergeTicket, removeTicket} from '@/helpers/ticket'
import {
	normalizeTicket,
	ticketKeys,
	type PaginatedTicketResponse,
	type TicketFilterParams,
	type TicketResponse,
} from './tickets'
import {kanbanKeys, type BoardData} from './kanban'
import {totalPagesFor} from './pagination'
import {getCachedProject} from './projects'

// Applies `update` to every cached copy of ticket `id` (detail, lists, boards, nested relations),
// so a mutation response patches all mounted views without refetching them.
export function mapTicketEverywhere(
	client: QueryClient,
	id: number,
	update: (ticket: TicketResponse) => TicketResponse,
) {
	const map = (tickets: readonly TicketResponse[]) =>
		mapTicketsDeep(tickets, id, ticket => update(normalizeTicket(ticket))).map(normalizeTicket)
	const holds = (tickets: readonly TicketResponse[]) => containsTicket(tickets, id)
	client.setQueriesData<TicketResponse[]>({queryKey: ticketKeys.allLists}, current =>
		current && holds(current) ? map(current) : undefined,
	)
	client.setQueriesData<TicketResponse>({queryKey: ticketKeys.details}, current =>
		current && holds([current]) ? map([current])[0] : undefined,
	)
	client.setQueriesData<PaginatedTicketResponse>({queryKey: ticketKeys.lists}, current => {
		if (!current) return undefined
		const pages = listPagesOf(current)
		if (!pages.some(page => holds(page.items))) return undefined
		const nextPages = pages.map(page => holds(page.items) ? {...page, items: map(page.items)} : page)
		return isInfiniteListData(current) ? {...current, pages: nextPages} : nextPages[0]
	})
	client.setQueriesData<BoardData>({queryKey: kanbanKeys.all}, current => {
		if (!current) return undefined
		const buckets = current.buckets.map(bucket =>
			holds(bucket.tickets) ? {...bucket, tickets: map(bucket.tickets)} : bucket,
		)
		return buckets.some((bucket, index) => bucket !== current.buckets[index])
			? {...current, buckets}
			: undefined
	})
}

// Resolves a /tickets/:project/:index address from the caches alone. Used as a
// fallback when the API cannot resolve the address — notably for tickets in
// trashed projects, whose read endpoints 404 but whose cached copies (from the
// kanban board the user navigated from) still carry the id. `projectKey` may be
// a numeric project id or a project identifier.
export function findCachedTicketIdByKey(client: QueryClient, projectKey: string, index: number): number | undefined {
	const wantedIndex = Number(index)
	if (!Number.isFinite(wantedIndex)) return undefined
	const numericKey = Number(projectKey)
	const keyIsId = projectKey !== '' && Number.isFinite(numericKey) && numericKey > 0

	const matches = (ticket: Ticket): boolean => {
		if ((ticket.index ?? 0) !== wantedIndex) return false
		if (keyIsId) return ticket.project_id === numericKey
		const project = getCachedProject(ticket.project_id ?? 0, client)
		return (project?.identifier ?? '') === projectKey
	}

	// The detail cache is the most precise source: a ticket just opened by its
	// legacy numeric id sits here even when no list or board holds it.
	for (const [, ticket] of client.getQueriesData<TicketResponse>({queryKey: ticketKeys.details})) {
		if (ticket && matches(ticket)) return ticket.id
	}

	const scan = (tickets: readonly TicketResponse[] | undefined): number | undefined => {
		for (const ticket of tickets ?? []) {
			if (matches(ticket)) return ticket.id
		}
		return undefined
	}

	for (const [, data] of client.getQueriesData<TicketResponse[]>({queryKey: ticketKeys.allLists})) {
		const id = scan(data)
		if (id !== undefined) return id
	}
	for (const [, data] of client.getQueriesData<PaginatedTicketResponse>({queryKey: ticketKeys.lists})) {
		for (const page of data ? listPagesOf(data) : []) {
			const id = scan(page.items)
			if (id !== undefined) return id
		}
	}
	for (const [, data] of client.getQueriesData<BoardData>({queryKey: kanbanKeys.all})) {
		for (const bucket of data?.buckets ?? []) {
			const id = scan(bucket.tickets)
			if (id !== undefined) return id
		}
	}
	return undefined
}

// The lazy-loading variant stacks every fetched page under `pages`; the
// plain variant is a single page. Cache rewrites must handle both shapes.
type InfiniteListData = {pages: PaginatedTicketResponse[]}

function isInfiniteListData(list: unknown): list is InfiniteListData {
	return typeof list === 'object' && list !== null && Array.isArray((list as {pages?: unknown}).pages)
}

function listPagesOf(list: PaginatedTicketResponse | InfiniteListData): PaginatedTicketResponse[] {
	return isInfiniteListData(list) ? list.pages : [list]
}

// undefined: ticket absent, entry stays untouched
type TicketRemoval = (tickets: readonly TicketResponse[], id: number) => TicketResponse[] | undefined

// Relations cross projects, so a move only drops top-level membership.
const dropMembership: TicketRemoval = (tickets, id) => tickets.some(ticket => ticket.id === id)
	? tickets.filter(ticket => ticket.id !== id)
	: undefined

const dropEverywhere: TicketRemoval = (tickets, id) => containsTicket(tickets, id)
	? removeTicket(tickets, id).map(normalizeTicket)
	: undefined

// Favorites and saved filters span projects.
const isRealProject = (project: number | null | undefined): project is number =>
	typeof project === 'number' && project > 0

function containsTicket(tickets: readonly Ticket[], id: number): boolean {
	return tickets.some(ticket => ticket.id === id
		|| Object.values(ticket.related_tickets ?? {}).some(children => containsTicket(children ?? [], id)))
}

export function ticketQueryKeys(client: QueryClient, id: number): QueryKey[] {
	return [
		...client.getQueriesData<TicketResponse>({queryKey: ticketKeys.details})
			.filter(([, ticket]) => ticket && containsTicket([ticket], id)),
		...client.getQueriesData<TicketResponse[]>({queryKey: ticketKeys.allLists})
			.filter(([, tickets]) => tickets && containsTicket(tickets, id)),
		...client.getQueriesData<PaginatedTicketResponse>({queryKey: ticketKeys.lists})
			.filter(([, list]) => list && listPagesOf(list).some(page => containsTicket(page.items, id))),
		...client.getQueriesData<BoardData>({queryKey: kanbanKeys.all})
			.filter(([, board]) => board?.buckets.some(bucket => containsTicket(bucket.tickets, id))),
	].map(([key]) => key)
}

type CollectionRemoval = {kind: 'move', project: number} | {kind: 'delete'}

function removeTicketFromCollections(client: QueryClient, id: number, removal: CollectionRemoval) {
	const movedTo = removal.kind === 'move' ? removal.project : undefined
	const remove: TicketRemoval = movedTo === undefined ? dropEverywhere : dropMembership
	const inScope = (project: number | null | undefined) =>
		movedTo === undefined || (isRealProject(project) && project !== movedTo)
	for (const [key, tickets] of client.getQueriesData<TicketResponse[]>({queryKey: ticketKeys.allLists})) {
		if (!tickets || !inScope(ticketKeys.projectOf(key))) continue
		const items = remove(tickets, id)
		if (items) client.setQueryData(key, items)
	}
	// Every cached page of a scope shares total and total_pages, not only the page holding the ticket.
	const removedPerScope = new Map<string, number>()
	const scopeOf = (key: QueryKey) => hashKey(key.slice(0, -1))
	for (const [key, list] of client.getQueriesData<PaginatedTicketResponse>({queryKey: ticketKeys.lists})) {
		if (!list || !inScope(ticketKeys.projectOf(key))) continue
		const pages = listPagesOf(list)
		let removedInList = 0
		const nextPages = pages.map(page => {
			if (!page.items) return page
			const items = remove(page.items, id)
			if (!items) return page
			removedInList += page.items.length - items.length
			return {...page, items}
		})
		if (removedInList === 0) continue
		removedPerScope.set(scopeOf(key), removedInList)
		client.setQueryData(key, isInfiniteListData(list) ? {...list, pages: nextPages} : nextPages[0])
	}
	for (const [key, list] of client.getQueriesData<PaginatedTicketResponse>({queryKey: ticketKeys.lists})) {
		const removed = removedPerScope.get(scopeOf(key))
		if (!list || !removed) continue
		const pages = listPagesOf(list).map(page => {
			const total = Math.max(0, page.total - removed)
			return {...page, total, total_pages: totalPagesFor(page, total)}
		})
		client.setQueryData(key, isInfiniteListData(list) ? {...list, pages} : pages[0])
	}
	for (const [key, board] of client.getQueriesData<BoardData>({queryKey: kanbanKeys.all})) {
		if (!board || !inScope(kanbanKeys.projectOf(key))) continue
		const next = removeFromBoard(board, id, remove)
		if (next) client.setQueryData(key, next)
	}
}

function removeFromBoard(board: BoardData, id: number, remove: TicketRemoval): BoardData | undefined {
	const buckets = board.buckets.map(bucket => {
		const tickets = remove(bucket.tickets, id)
		if (!tickets) return bucket
		return {...bucket, tickets, count: Math.max(0, bucket.count - (bucket.tickets.length - tickets.length))}
	})
	return buckets.some((bucket, index) => bucket !== board.buckets[index]) ? {...board, buckets} : undefined
}

// A move keeps pseudo-project boards (membership is server-decided), so the drag source drops its own card.
export function removeTicketFromBoard(client: QueryClient, key: QueryKey, id: number) {
	client.setQueryData<BoardData>(key, board => board && removeFromBoard(board, id, dropMembership))
}

export function replaceTicketEverywhere(client: QueryClient, updated: Ticket) {
	if (updated.id === undefined) return
	if (updated.project_id) {
		removeTicketFromCollections(client, updated.id, {kind: 'move', project: updated.project_id})
	}
	mapTicketEverywhere(client, updated.id, current => normalizeTicket(mergeTicket(current, updated)))
}

export function removeTicketEverywhere(client: QueryClient, id: number) {
	removeTicketFromCollections(client, id, {kind: 'delete'})
	client.removeQueries({queryKey: [...ticketKeys.details, id]})
	client.setQueriesData<TicketResponse>({queryKey: ticketKeys.details}, current =>
		current ? removeTicket([current], id).map(normalizeTicket)[0] : current,
	)
}

// Mirror the server's placements for tickets without a stored position: created
// tickets go below the view's highest one, restored tickets above the lowest one so
// they show up on the first fetched page.
function positionBelowBoard(board: BoardData, ticket: TicketResponse): number {
	const highest = Math.max(...board.buckets.flatMap(bucket => bucket.tickets.map(item => item.position)))
	return Number.isFinite(highest) && highest > 0 ? highest * 2 : ticket.index * 2 ** 16
}

function positionAboveBoard(board: BoardData, ticket: TicketResponse): number {
	const lowest = Math.min(...board.buckets.flatMap(bucket => bucket.tickets.map(item => item.position)))
	return Number.isFinite(lowest) && lowest > 0 ? lowest / 2 : ticket.index * 2 ** 16
}

// Filter buckets are server-decided and a filtered or searched board may not match the ticket.
function canPatchBoard(view: ProjectView | undefined, params: TicketFilterParams | undefined): view is ProjectView {
	return view !== undefined
		&& view.bucket_configuration_mode !== 'filter'
		&& !params?.filter
		&& !params?.q
}

// Like the server, a done ticket goes to the done bucket even when another bucket was requested.
function targetBucketId(view: ProjectView, board: BoardData, ticket: TicketResponse): number | undefined {
	if (ticket.done && view.done_bucket_id) return view.done_bucket_id
	// The response only echoes the requested bucket, which belongs to the one view it was requested for.
	if (board.buckets.some(bucket => bucket.id === ticket.bucket_id)) return ticket.bucket_id
	return getDefaultBucketId(view, board.buckets)
}

export function insertTicketIntoBoards(client: QueryClient, created: Ticket, {placeAtTop = false} = {}) {
	const ticket = normalizeTicket(created)
	const unpatchable: QueryKey[] = []
	for (const [key, board] of client.getQueriesData<BoardData>({queryKey: kanbanKeys.all})) {
		const project = kanbanKeys.projectOf(key)
		const viewId = kanbanKeys.viewOf(key)
		if (!board || project === undefined || project !== ticket.project_id || viewId === undefined) continue
		const view = getCachedProject(project, client)?.views?.find(item => item.id === viewId)
		if (!canPatchBoard(view, kanbanKeys.paramsOf(key))) {
			unpatchable.push(key)
			continue
		}
		const target = targetBucketId(view, board, ticket)
		if (target === undefined) continue
		// A card left over from another tab would otherwise show twice.
		const deduped = removeFromBoard(board, ticket.id, dropMembership) ?? board
		const fallback = placeAtTop ? positionAboveBoard(deduped, ticket) : positionBelowBoard(deduped, ticket)
		const position = ticket.positions?.find(item => item.project_view_id === viewId)?.position
			?? (ticket.position || fallback)
		client.setQueryData(key, {
			...deduped,
			buckets: deduped.buckets.map(bucket => {
				if (bucket.id !== target) return bucket
				// The server appends new tickets at the bottom, so slot the card in at its
				// position instead of prepending it.
				const cards = [...bucket.tickets]
				const at = cards.findIndex(item => (item.position ?? 0) > position)
				const inserted = {...ticket, bucket_id: target, position}
				const tickets = at === -1 ? [...cards, inserted] : [...cards.slice(0, at), inserted, ...cards.slice(at)]
				return {...bucket, count: bucket.count + 1, tickets}
			}),
		})
	}
	for (const queryKey of unpatchable) {
		void client.invalidateQueries({
			queryKey,
			exact: true,
			refetchType: 'active',
		})
	}
}

export async function invalidateTicketMembership(
	client: QueryClient,
	id?: number,
	refetchType: 'none' | 'active' = 'none',
) {
	await Promise.all([
		client.invalidateQueries({queryKey: ticketKeys.lists, refetchType}),
		client.invalidateQueries({queryKey: ticketKeys.allLists, refetchType}),
		// Refetching a board returns only the first page per bucket, so mutations patch it instead of refetching.
		client.invalidateQueries({queryKey: kanbanKeys.all, refetchType: 'none'}),
		...(id === undefined ? [] : [client.invalidateQueries({queryKey: [...ticketKeys.details, id], refetchType})]),
	])
}
