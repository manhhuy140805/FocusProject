import {beforeEach, describe, expect, it, vi} from 'vitest'
import {QueryClient, QueryObserver} from '@tanstack/vue-query'
import {
	normalizeTicket,
	ticketKeys,
	ticketQuery,
	ticketsQuery,
	type PaginatedTicketResponse,
	type TicketResponse,
} from './tickets'
import {kanbanKeys, kanbanQuery, normalizeBucket, type BoardData} from './kanban'
import {projectKeys} from './projects'
import {
	insertTicketIntoBoards,
	invalidateTicketMembership,
	mapTicketEverywhere,
	replaceTicketEverywhere,
	removeTicketEverywhere,
	removeTicketFromBoard,
} from './ticketCache'

const sdk = vi.hoisted(() => ({
	ticketsRead: vi.fn(),
	ticketsList: vi.fn(),
	projectTicketsList: vi.fn(),
	projectViewTicketsList: vi.fn(),
	projectViewBucketsTicketsList: vi.fn(),
	bucketsList: vi.fn(),
}))
vi.mock('@/client/generated', () => sdk)

describe('ticket cache reconciliation', () => {
	beforeEach(() => vi.resetAllMocks())
	it('decrements the list total and the bucket count of a deleted ticket', () => {
		const client = new QueryClient()
		const ticket = normalizeTicket({id: 3, title: 'ticket', project_id: 1, bucket_id: 5})
		const list = ticketKeys.list({project: 1})
		const board = kanbanKeys.board(1, 8)
		client.setQueryData(list, {items: [ticket], total: 4, page: 1, per_page: 25, total_pages: 1})
		client.setQueryData(board, {buckets: [normalizeBucket({id: 5, count: 7, tickets: [ticket]})]})
		removeTicketEverywhere(client, 3)
		expect(client.getQueryData<PaginatedTicketResponse>(list)?.total).toBe(3)
		expect(client.getQueryData<BoardData>(board)?.buckets[0].count).toBe(6)
	})
	it('leaves cache entries without the ticket untouched', async () => {
		const client = new QueryClient()
		const other = normalizeTicket({id: 9, title: 'other', related_tickets: {subticket: [{id: 10, title: 'nested'}]}})
		const all = ticketKeys.allList({project: 2})
		const list = ticketKeys.list({project: 2})
		const board = kanbanKeys.board(2, 4)
		const detail = ticketKeys.detail(9)
		const keys = [all, list, board, detail]
		client.setQueryData(all, [other])
		client.setQueryData(list, {items: [other], total: 1})
		client.setQueryData(board, {buckets: [normalizeBucket({id: 3, count: 1, tickets: [other]})]})
		client.setQueryData(detail, other)
		await client.invalidateQueries({queryKey: list, refetchType: 'none'})
		const before = keys.map(key => client.getQueryState(key)?.dataUpdateCount)
		mapTicketEverywhere(client, 2, ticket => ({...ticket, done: true}))
		expect(keys.map(key => client.getQueryState(key)?.dataUpdateCount)).toEqual(before)
		expect(client.getQueryState(list)?.isInvalidated).toBe(true)
		// ticket 10 exists only as a relation of ticket 9, which still makes every entry hold it
		mapTicketEverywhere(client, 10, ticket => ({...ticket, done: true}))
		expect(keys.map(key => client.getQueryState(key)?.dataUpdateCount))
			.toEqual(before.map(count => (count ?? 0) + 1))
	})
	it('rewrites the totals of every cached page of a scope, not just the page holding the ticket', () => {
		const client = new QueryClient()
		const page = (items: TicketResponse[], number: number): PaginatedTicketResponse => ({
			items,
			total: 26,
			page: number,
			per_page: 25,
			total_pages: 2,
		})
		const first = ticketKeys.list({project: 1}, 1)
		const second = ticketKeys.list({project: 1}, 2)
		const otherScope = ticketKeys.list({project: 2}, 1)
		client.setQueryData(first, page([normalizeTicket({id: 3, project_id: 1, title: 'gone'})], 1))
		client.setQueryData(second, page([normalizeTicket({id: 4, project_id: 1, title: 'stays'})], 2))
		client.setQueryData(otherScope, page([normalizeTicket({id: 5, project_id: 2, title: 'elsewhere'})], 1))
		const untouched = client.getQueryState(otherScope)?.dataUpdateCount
		removeTicketEverywhere(client, 3)
		expect(client.getQueryData<PaginatedTicketResponse>(second))
			.toMatchObject({total: 25, total_pages: 1})
		expect(client.getQueryData<PaginatedTicketResponse>(first))
			.toMatchObject({items: [], total: 25, total_pages: 1})
		expect(client.getQueryState(otherScope)?.dataUpdateCount).toBe(untouched)
	})
	it('keeps a moved ticket in the relations of the tickets staying behind', () => {
		const client = new QueryClient()
		const child = normalizeTicket({id: 2, project_id: 1, title: 'child'})
		const parent = normalizeTicket({id: 1, project_id: 1, title: 'parent', related_tickets: {subticket: [child]}})
		const list = ticketKeys.list({project: 1})
		const board = kanbanKeys.board(1, 4)
		client.setQueryData(list, {items: [parent, child], total: 2})
		client.setQueryData(board, {
			buckets: [normalizeBucket({id: 3, count: 2, tickets: [parent, child]})],
		})
		replaceTicketEverywhere(client, {id: 2, project_id: 2})
		const moved = normalizeTicket({id: 2, project_id: 2, title: 'child'})
		const kept = {...parent, related_tickets: {subticket: [moved]}}
		expect(client.getQueryData<PaginatedTicketResponse>(list)).toEqual({items: [kept], total: 1})
		expect(client.getQueryData<BoardData>(board)).toEqual({
			buckets: [normalizeBucket({id: 3, count: 1, tickets: [kept]})],
		})
	})
	it('updates a parent and its subticket one after the other without recursing forever', () => {
		const client = new QueryClient()
		const list = ticketKeys.allList({project: 1})
		client.setQueryData(list, [
			normalizeTicket({id: 1, project_id: 1, related_tickets: {subticket: [{id: 2, project_id: 1}]}}),
			normalizeTicket({id: 2, project_id: 1, related_tickets: {parentticket: [{id: 1, project_id: 1}]}}),
		])
		const cached = (id: number) => client.getQueryData<TicketResponse[]>(list)!.find(ticket => ticket.id === id)!
		replaceTicketEverywhere(client, {...cached(2), title: 'moved child'})
		replaceTicketEverywhere(client, {...cached(1), title: 'moved parent'})
		const [parent, child] = client.getQueryData<TicketResponse[]>(list)!
		expect(parent.related_tickets.subticket).toMatchObject([{id: 2, title: 'moved child', related_tickets: {}}])
		expect(child.related_tickets.parentticket).toMatchObject([{id: 1, title: 'moved parent', related_tickets: {}}])
	})
	it('drops a card from the board it was dragged out of, but not from other boards', () => {
		const client = new QueryClient()
		const dragged = normalizeTicket({id: 2, project_id: 1, title: 'dragged'})
		const parent = normalizeTicket({id: 1, project_id: 1, title: 'parent', related_tickets: {subticket: [dragged]}})
		const source = kanbanKeys.board(1, 4)
		const otherBoard = kanbanKeys.board(1, 5)
		const seed = (): BoardData => ({
			buckets: [normalizeBucket({id: 3, count: 9, tickets: [parent, dragged]})],
		})
		client.setQueryData(source, seed())
		client.setQueryData(otherBoard, seed())
		const untouched = client.getQueryState(otherBoard)?.dataUpdateCount
		removeTicketFromBoard(client, source, 2)
		const bucket = client.getQueryData<BoardData>(source)?.buckets[0]
		expect(bucket?.tickets).toEqual([parent])
		expect(bucket?.count).toBe(8)
		expect(client.getQueryState(otherBoard)?.dataUpdateCount).toBe(untouched)
	})
	it('invalidates an open ticket detail without refetching it unless asked', async () => {
		sdk.ticketsRead.mockResolvedValue({data: {id: 3, title: 'server'}})
		const client = new QueryClient()
		const {queryKey, queryFn} = ticketQuery(3)
		const unsubscribe = new QueryObserver(client, {queryKey, queryFn}).subscribe(() => {})
		await vi.waitFor(() => expect(client.getQueryData(ticketKeys.detail(3))).toBeDefined())
		await invalidateTicketMembership(client, 3)
		expect(sdk.ticketsRead).toHaveBeenCalledOnce()
		expect(client.getQueryState(ticketKeys.detail(3))?.isInvalidated).toBe(true)
		await invalidateTicketMembership(client, 3, 'active')
		expect(sdk.ticketsRead).toHaveBeenCalledTimes(2)
		unsubscribe()
	})
	it('marks an open board stale without refetching it while lists still refetch', async () => {
		sdk.projectViewBucketsTicketsList.mockResolvedValue({data: {items: [{id: 5, tickets: []}]}})
		sdk.projectTicketsList.mockResolvedValue({data: {items: [], total: 0}})
		const client = new QueryClient()
		const board = kanbanQuery(1, 8)
		const list = ticketsQuery({project: 1})
		const unsubscribeBoard = new QueryObserver(client, {
			queryKey: board.queryKey,
			queryFn: board.queryFn,
		}).subscribe(() => {})
		const unsubscribeList = new QueryObserver(client, {
			queryKey: list.queryKey,
			queryFn: list.queryFn,
		}).subscribe(() => {})
		await vi.waitFor(() => {
			expect(client.getQueryData(board.queryKey)).toBeDefined()
			expect(client.getQueryData(list.queryKey)).toBeDefined()
		})
		await invalidateTicketMembership(client, undefined, 'active')
		expect(sdk.projectViewBucketsTicketsList).toHaveBeenCalledOnce()
		expect(sdk.projectTicketsList).toHaveBeenCalledTimes(2)
		expect(client.getQueryState(board.queryKey)?.isInvalidated).toBe(true)
		unsubscribeBoard()
		unsubscribeList()
	})
	it('does not create queries for unmounted resources', () => {
		const client = new QueryClient()
		const list = ticketKeys.list({project: 1})
		client.setQueryData(list, {items: [normalizeTicket({id: 3, project_id: 1, title: 'old'})], total: 1})
		replaceTicketEverywhere(client, {id: 3, project_id: 2, title: 'new'})
		expect(client.getQueryData<PaginatedTicketResponse>(list)).toEqual({items: [], total: 0})
		expect(client.getQueryCache().getAll().map(query => query.queryKey)).toEqual([list])
	})
	it('replaces a stale copy of an inserted card instead of showing it twice', () => {
		const client = new QueryClient()
		const board = kanbanKeys.board(1, 2)
		client.setQueryData(projectKeys.detail(1), {
			id: 1,
			views: [{
				id: 2,
				bucket_configuration_mode: 'manual',
				default_bucket_id: 4,
			}],
		})
		client.setQueryData(board, {
			buckets: [
				normalizeBucket({
					id: 3,
					count: 2,
					tickets: [
						{
							id: 9,
							project_id: 1,
						},
						{
							id: 1,
							project_id: 1,
						},
					],
				}),
				normalizeBucket({
					id: 4,
					count: 0,
					tickets: [],
				}),
			],
		})
		insertTicketIntoBoards(client, {
			id: 9,
			project_id: 1,
		})
		expect(client.getQueryData<BoardData>(board)?.buckets.map(bucket => ({
			count: bucket.count,
			ids: bucket.tickets.map(ticket => ticket.id),
		}))).toEqual([
			{
				count: 1,
				ids: [1],
			},
			{
				count: 1,
				ids: [9],
			},
		])
	})
})
