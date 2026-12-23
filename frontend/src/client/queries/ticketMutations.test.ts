import {beforeEach, describe, expect, it, vi} from 'vitest'
import {QueryClient, QueryObserver} from '@tanstack/vue-query'
import {ticketKeys, ticketsQuery} from './tickets'
import {
	bucketKeys,
	kanbanKeys,
	kanbanQuery,
	normalizeBucket,
	type BoardData,
} from './kanban'
import {
	addTicketAssigneeMutationOptions,
	bulkCreateTicketsMutationOptions,
	createTicketMutationOptions,
	deleteTicketMutationOptions,
	duplicateTicketMutationOptions,
	moveTicketMutationOptions,
	ticketWriteBody,
	updateTicketMutationOptions,
	updateTicketPositionMutationOptions,
} from './ticketMutations'
import {trashKeys} from './trash'
import {timeEntryKeys} from './timeEntries'
import type {Ticket, PaginatedTicket} from '@/client/generated'

const sdk = vi.hoisted(() => ({
	bucketsList: vi.fn(),
	patchTicketsRead: vi.fn(),
	projectTicketsList: vi.fn(),
	projectViewBucketsTicketsList: vi.fn(),
	ticketAssigneesCreate: vi.fn(),
	ticketBucketUpdate: vi.fn(),
	ticketsBulkCreate: vi.fn(),
	ticketsCreate: vi.fn(),
	ticketsDelete: vi.fn(),
	ticketsDuplicate: vi.fn(),
	ticketsPositionUpdate: vi.fn(),
}))
vi.mock('@/client/generated', () => sdk)
vi.mock('@/message', () => ({
	error: vi.fn(),
	success: vi.fn(),
	translatedError: (message: string) => new Error(message),
}))
vi.mock('@/client/requestContext', () => ({
	captureClientRequestContext: () => 1,
	assertClientRequestContext: vi.fn(),
	isClientRequestContextCurrent: vi.fn(() => true),
	isRequestContextAbort: () => false,
}))

async function seedScrolledBoard() {
	const {projectKeys} = await import('./projects')
	const client = new QueryClient()
	sdk.projectViewBucketsTicketsList.mockResolvedValue({
		data: {
			items: [{
				id: 3,
				count: 30,
				tickets: Array.from({length: 30}, (_, index) => ({id: index + 1, project_id: 1})),
			}],
		},
	})
	sdk.projectTicketsList.mockResolvedValue({data: {items: [], total: 0}})
	client.setQueryData(projectKeys.detail(1), {
		id: 1,
		views: [{id: 2, bucket_configuration_mode: 'manual', default_bucket_id: 3}],
	})
	const board = kanbanQuery(1, 2)
	const list = ticketsQuery({project: 1})
	const observers = [
		new QueryObserver(client, {queryKey: board.queryKey, queryFn: board.queryFn}),
		new QueryObserver(client, {queryKey: list.queryKey, queryFn: list.queryFn}),
	].map(observer => observer.subscribe(() => {}))
	await vi.waitFor(() => {
		expect(client.getQueryData(board.queryKey)).toBeDefined()
		expect(client.getQueryData(list.queryKey)).toBeDefined()
	})
	return {client, board, list, unsubscribe: () => observers.forEach(stop => stop())}
}

async function seedDefaultBucketBoards() {
	const {projectKeys} = await import('./projects')
	const client = new QueryClient()
	client.setQueryData(projectKeys.detail(1), {
		id: 1,
		views: [
			{id: 2, bucket_configuration_mode: 'manual', default_bucket_id: 4},
			{id: 5, bucket_configuration_mode: 'manual'},
		],
	})
	client.setQueryData(kanbanKeys.board(1, 2), {
		buckets: [
			normalizeBucket({id: 3, count: 0, tickets: []}),
			normalizeBucket({id: 4, count: 0, tickets: []}),
		],
	})
	client.setQueryData(kanbanKeys.board(1, 5), {
		buckets: [normalizeBucket({id: 6, count: 0, tickets: []})],
	})
	return client
}

describe('ticket mutations', () => {
	beforeEach(() => vi.resetAllMocks())

	it('sends only writable fields and reconciles loaded detail', async () => {
		const client = new QueryClient()
		client.setQueryData(ticketKeys.detail(1), {id: 1, title: 'old'})
		sdk.patchTicketsRead.mockResolvedValue({data: {id: 1, title: 'new'}})
		await client.getMutationCache()
			.build(client, updateTicketMutationOptions())
			.execute({id: 1, title: 'new', labels: [{id: 2}], created: '2026-01-01'})
		expect(sdk.patchTicketsRead).toHaveBeenCalledWith({
			path: {ticket: 1},
			body: [{op: 'add', path: '/title', value: 'new'}],
		})
		expect(client.getQueryData<Ticket>(ticketKeys.detail(1))?.title).toBe('new')
	})

	it('addresses the delete endpoint by ticket id', async () => {
		const client = new QueryClient()
		sdk.ticketsDelete.mockResolvedValue({})
		await client.getMutationCache()
			.build(client, deleteTicketMutationOptions())
			.execute(1)
		expect(sdk.ticketsDelete).toHaveBeenCalledWith({path: {ticket: 1}})
	})

	it('patches embedded assignees without creating an assignee cache', async () => {
		const client = new QueryClient()
		client.setQueryData(ticketKeys.detail(1), {id: 1, assignees: []})
		sdk.ticketAssigneesCreate.mockResolvedValue({data: {user_id: 2}})
		await client.getMutationCache()
			.build(client, addTicketAssigneeMutationOptions())
			.execute({ticketId: 1, user: {id: 2, username: 'alice'}})
		expect(client.getQueryData<Ticket>(ticketKeys.detail(1))?.assignees).toEqual([{id: 2, username: 'alice'}])
		expect(client.getQueryCache().getAll()).toHaveLength(1)
	})

	it('rolls back an optimistic bucket move when the request fails', async () => {
		const client = new QueryClient()
		const key = kanbanKeys.board(1, 2)
		const original: BoardData = {
			buckets: [
				normalizeBucket({id: 3, count: 1, tickets: [{id: 1, bucket_id: 3}]}),
				normalizeBucket({id: 4, count: 0, tickets: []}),
			],
		}
		client.setQueryData(key, original)
		sdk.ticketBucketUpdate.mockImplementation(() => {
			expect(client.getQueryData<BoardData>(key)?.buckets[1].tickets).toMatchObject([{id: 1, bucket_id: 4}])
			throw new Error('denied')
		})
		await expect(client.getMutationCache()
			.build(client, moveTicketMutationOptions())
			.execute({project: 1, view: 2, bucket: 4, ticket: {id: 1}})).rejects.toThrow('denied')
		expect(client.getQueryData(key)).toEqual(original)
	})

	it('rolls back only the caches holding the ticket', async () => {
		const client = new QueryClient()
		const key = ticketKeys.list({project: 1})
		const other = ticketKeys.list({project: 2})
		client.setQueryData(key, {items: [{id: 1, title: 'old'}], total: 1})
		client.setQueryData(other, {items: [{id: 9, title: 'other'}], total: 1})
		sdk.patchTicketsRead.mockImplementation(() => {
			client.setQueryData(other, {items: [{id: 9, title: 'meanwhile'}], total: 1})
			throw new Error('denied')
		})
		await expect(client.getMutationCache()
			.build(client, updateTicketMutationOptions(true))
			.execute({id: 1, title: 'new'})).rejects.toThrow('denied')
		expect(client.getQueryData<PaginatedTicket>(other)?.items).toEqual([{id: 9, title: 'meanwhile'}])
		expect(client.getQueryData<PaginatedTicket>(key)?.items).toEqual([{id: 1, title: 'old'}])
	})

	it('leaves fetches of caches without the ticket running', async () => {
		const client = new QueryClient()
		const other = ticketKeys.list({project: 2})
		client.setQueryData(ticketKeys.list({project: 1}), {items: [{id: 1, title: 'old'}], total: 1})
		let release: (page: PaginatedTicket) => void = () => {}
		const pending = client.fetchQuery({
			queryKey: other,
			queryFn: () => new Promise<PaginatedTicket>(resolve => { release = resolve }),
		})
		sdk.patchTicketsRead.mockResolvedValue({data: {id: 1, title: 'new'}})
		await client.getMutationCache()
			.build(client, updateTicketMutationOptions(true))
			.execute({id: 1, title: 'new'})
		release({items: [{id: 9}], total: 1})
		await expect(pending).resolves.toMatchObject({items: [{id: 9}]})
		expect(client.getQueryData<PaginatedTicket>(other)?.items).toEqual([{id: 9}])
	})

	it('retains successful bulk batches and input alignment after partial failure', async () => {
		const client = new QueryClient()
		// Batches are submitted in input order (the backend appends at the bottom),
		// so a failing later batch keeps the earlier successful ones.
		sdk.ticketsBulkCreate.mockImplementation(({body}) => {
			if (body.tickets[0].title === '100') throw new Error('failed batch')
			return {data: {tickets: body.tickets.map((ticket: Ticket) => ({...ticket, id: 7}))}}
		})
		const input = Array.from({length: 101}, (_, index) => ({title: String(index), project_id: 1}))
		const result = await client.getMutationCache()
			.build(client, bulkCreateTicketsMutationOptions())
			.execute(input)
		expect(result.tickets.slice(0, 100)).toEqual(Array(100).fill(null).map((_, index) => ({id: 7, title: String(index), project_id: 1})))
		expect(result.tickets[100]).toBe(null)
		expect(result.error).toBeInstanceOf(Error)
	})

	it('stops a bulk write before the next batch when the identity changes', async () => {
		const {assertClientRequestContext, isClientRequestContextCurrent} = await import('@/client/requestContext')
		const client = new QueryClient()
		sdk.ticketsBulkCreate.mockImplementation(({body}) => {
			vi.mocked(isClientRequestContextCurrent).mockReturnValue(false)
			vi.mocked(assertClientRequestContext).mockImplementation(() => {
				throw new DOMException('Changed identity', 'AbortError')
			})
			return {data: {tickets: body.tickets.map((ticket: Ticket) => ({...ticket, id: 1}))}}
		})
		await expect(client.getMutationCache()
			.build(client, bulkCreateTicketsMutationOptions())
			.execute(Array.from({length: 101}, (_, index) => ({title: String(index), project_id: 1}))))
			.rejects.toThrow('Changed identity')
		expect(sdk.ticketsBulkCreate).toHaveBeenCalledTimes(1)
	})

	it('keeps the cached per-view position when the moved ticket comes back without one', async () => {
		const client = new QueryClient()
		const key = kanbanKeys.board(1, 2)
		client.setQueryData(key, {
			buckets: [
				{id: 3, count: 1, tickets: [{id: 1, position: 42, bucket_id: 3}]},
				{id: 4, count: 0, tickets: []},
			],
		})
		sdk.ticketBucketUpdate.mockResolvedValue({data: {bucket_id: 4, ticket: {id: 1, position: 0}}})
		await client.getMutationCache()
			.build(client, moveTicketMutationOptions())
			.execute({project: 1, view: 2, bucket: 4, ticket: {id: 1}})
		expect(client.getQueryData<BoardData>(key)?.buckets[1].tickets)
			.toMatchObject([{id: 1, position: 42, bucket_id: 4}])
	})

	it('renames the moved view bucket on the cached ticket and leaves other views alone', async () => {
		const client = new QueryClient()
		const detail = ticketKeys.detail(1, ['buckets'])
		client.setQueryData(detail, {
			id: 1,
			buckets: [
				{id: 3, project_view_id: 2, title: 'To-Do'},
				{id: 8, project_view_id: 5, title: 'Backlog'},
			],
		})
		client.setQueryData(kanbanKeys.board(1, 2), {
			buckets: [
				{id: 3, project_view_id: 2, title: 'To-Do', count: 1, tickets: [{id: 1}]},
				{id: 4, project_view_id: 2, title: 'Done', count: 0, tickets: []},
			],
		})
		sdk.ticketBucketUpdate.mockResolvedValue({data: {bucket_id: 4, ticket: {id: 1}}})
		await client.getMutationCache()
			.build(client, moveTicketMutationOptions())
			.execute({project: 1, view: 2, bucket: 4, ticket: {id: 1}})
		expect(client.getQueryData<Ticket>(detail)?.buckets).toMatchObject([
			{id: 4, project_view_id: 2, title: 'Done'},
			{id: 8, project_view_id: 5, title: 'Backlog'},
		])
	})

	it('renames the moved view bucket from the cached bucket list when no board is cached', async () => {
		const client = new QueryClient()
		const detail = ticketKeys.detail(1, ['buckets'])
		const queryFn = vi.fn(() => ({id: 1, buckets: [{id: 3, project_view_id: 2, title: 'To-Do'}]}))
		const unsubscribe = new QueryObserver(client, {queryKey: detail, queryFn}).subscribe(() => {})
		await vi.waitFor(() => expect(queryFn).toHaveBeenCalledTimes(1))
		client.setQueryData(bucketKeys.list(1, 2), [
			{id: 3, project_view_id: 2, title: 'To-Do'},
			{id: 4, project_view_id: 2, title: 'Done'},
		])
		sdk.ticketBucketUpdate.mockResolvedValue({data: {bucket_id: 4, ticket: {id: 1}}})
		await client.getMutationCache()
			.build(client, moveTicketMutationOptions())
			.execute({project: 1, view: 2, bucket: 4, ticket: {id: 1}})
		expect(client.getQueryData<Ticket>(detail)?.buckets).toMatchObject([
			{id: 4, project_view_id: 2, title: 'Done'},
		])
		expect(queryFn).toHaveBeenCalledTimes(1)
		unsubscribe()
	})

	it('refetches the watched ticket detail when neither the board nor the bucket list is cached', async () => {
		const client = new QueryClient()
		const queryFn = vi.fn(() => ({id: 1, buckets: [{id: 3, project_view_id: 2, title: 'To-Do'}]}))
		const observer = new QueryObserver(client, {queryKey: ticketKeys.detail(1, ['buckets']), queryFn})
		const unsubscribe = observer.subscribe(() => {})
		await vi.waitFor(() => expect(queryFn).toHaveBeenCalledTimes(1))
		sdk.ticketBucketUpdate.mockResolvedValue({data: {bucket_id: 4, ticket: {id: 1}}})
		await client.getMutationCache()
			.build(client, moveTicketMutationOptions())
			.execute({project: 1, view: 2, bucket: 4, ticket: {id: 1}})
		await vi.waitFor(() => expect(queryFn).toHaveBeenCalledTimes(2))
		unsubscribe()
	})

	it('reorders only cached lists for the affected view', async () => {
		const client = new QueryClient()
		const key = ticketKeys.list({project: 1, view: 2, params: {sort_by: ['position']}})
		const other = ticketKeys.list({project: 1, view: 3, params: {sort_by: ['position']}})
		const data = {items: [{id: 1, position: 1}, {id: 2, position: 2}], total: 2}
		client.setQueryData(key, data)
		client.setQueryData(other, data)
		sdk.ticketsPositionUpdate.mockResolvedValue({data: {position: 3}})
		await client.getMutationCache()
			.build(client, updateTicketPositionMutationOptions())
			.execute({ticketId: 1, project_view_id: 2, position: 3})
		expect(client.getQueryData<PaginatedTicket>(key)?.items?.map(ticket => ticket.id)).toEqual([2, 1])
		expect(client.getQueryData(other)).toEqual(data)
	})

	it('reorders descending lists in their own direction and leaves unsorted ones alone', async () => {
		const client = new QueryClient()
		const descending = ticketKeys.list({
			project: 1,
			view: 2,
			params: {sort_by: ['position'], order_by: ['desc']},
		})
		const search = ticketKeys.list({project: 1, view: 2, params: {q: 'term'}})
		const data = {items: [{id: 2, position: 2}, {id: 1, position: 1}], total: 2}
		client.setQueryData(descending, data)
		client.setQueryData(search, data)
		sdk.ticketsPositionUpdate.mockResolvedValue({data: {position: 3}})
		await client.getMutationCache()
			.build(client, updateTicketPositionMutationOptions())
			.execute({ticketId: 1, project_view_id: 2, position: 3})
		expect(client.getQueryData<PaginatedTicket>(descending)?.items?.map(ticket => ticket.id)).toEqual([1, 2])
		expect(client.getQueryData<PaginatedTicket>(search)?.items?.map(ticket => ticket.id)).toEqual([2, 1])
	})

	it('serializes clearing a date and relative reminders as valid API dates', () => {
		expect(ticketWriteBody({
			due_date: '',
			reminders: [{relative_to: 'due_date', relative_period: -60, reminder: ''}],
		})).toEqual({
			due_date: '0001-01-01T00:00:00Z',
			reminders: [{
				relative_to: 'due_date',
				relative_period: -60,
				reminder: '0001-01-01T00:00:00Z',
			}],
		})
	})

	it('leaves boards without the completed ticket untouched and unfetched', async () => {
		const {projectKeys} = await import('./projects')
		const client = new QueryClient()
		const otherKey = kanbanKeys.board(1, 5)
		const otherBoard: BoardData = {
			buckets: [
				normalizeBucket({id: 6, count: 0, tickets: []}),
				normalizeBucket({id: 7, count: 0, tickets: []}),
			],
		}
		client.setQueryData(projectKeys.detail(1), {
			id: 1,
			views: [{id: 2, done_bucket_id: 4}, {id: 5, done_bucket_id: 7}],
		})
		client.setQueryData(kanbanKeys.board(1, 2), {
			buckets: [
				{id: 3, count: 1, tickets: [{id: 1, done: false}]},
				{id: 4, count: 0, tickets: []},
			],
		})
		client.setQueryData(otherKey, otherBoard)
		sdk.patchTicketsRead.mockResolvedValue({data: {id: 1, project_id: 1, done: true}})
		await client.getMutationCache()
			.build(client, updateTicketMutationOptions())
			.execute({id: 1, done: true})
		// structural sharing hides no-op rewrites, so count writes instead: 1 = seed only
		expect(client.getQueryState(otherKey)?.dataUpdateCount).toBe(1)
		expect(sdk.projectViewBucketsTicketsList).not.toHaveBeenCalled()
	})

	it('inserts a created card into a scrolled board without refetching it, while lists still refetch', async () => {
		const {client, board, list, unsubscribe} = await seedScrolledBoard()
		sdk.ticketsCreate.mockResolvedValue({data: {id: 99, title: 'new', project_id: 1, bucket_id: 3}})
		await client.getMutationCache()
			.build(client, createTicketMutationOptions())
			.execute({title: 'new', project_id: 1, bucket_id: 3})
		const data = client.getQueryData<BoardData>(board.queryKey)!
		// The server appends created tickets at the bottom of the bucket.
		expect(data.buckets[0].tickets[30]).toMatchObject({id: 99, bucket_id: 3})
		expect(data.buckets[0].tickets).toHaveLength(31)
		expect(data.buckets[0].count).toBe(31)
		expect(sdk.projectViewBucketsTicketsList).toHaveBeenCalledOnce()
		expect(sdk.projectTicketsList).toHaveBeenCalledTimes(2)
		expect(client.getQueryState(board.queryKey)?.isInvalidated).toBe(true)
		expect(client.getQueryState(list.queryKey)?.isInvalidated).toBe(false)
		unsubscribe()
	})

	it('drops a deleted card from a scrolled board without refetching it', async () => {
		const {client, board, unsubscribe} = await seedScrolledBoard()
		sdk.ticketsDelete.mockResolvedValue({})
		await client.getMutationCache()
			.build(client, deleteTicketMutationOptions())
			.execute(1)
		const data = client.getQueryData<BoardData>(board.queryKey)!
		expect(data.buckets[0].tickets.map(ticket => ticket.id)).not.toContain(1)
		expect(data.buckets[0].count).toBe(29)
		expect(sdk.projectViewBucketsTicketsList).toHaveBeenCalledOnce()
		expect(sdk.projectTicketsList).toHaveBeenCalledTimes(2)
		unsubscribe()
	})

	it('marks the trash and time entries stale after deleting a ticket', async () => {
		const client = new QueryClient()
		client.setQueryData(trashKeys.ticketList(1), {
			items: [],
			page: 1,
			per_page: 50,
			total: 0,
			total_pages: 0,
		})
		client.setQueryData(timeEntryKeys.list('', 'UTC', 1), {
			items: [],
			page: 1,
			per_page: 50,
			total: 0,
			total_pages: 0,
		})
		sdk.ticketsDelete.mockResolvedValue({})
		await client.getMutationCache()
			.build(client, deleteTicketMutationOptions())
			.execute(5)
		expect(sdk.ticketsDelete).toHaveBeenCalledWith({path: {ticket: 5}})
		expect(client.getQueryState(trashKeys.ticketList(1))?.isInvalidated).toBe(true)
		expect(client.getQueryState(timeEntryKeys.list('', 'UTC', 1))?.isInvalidated).toBe(true)
	})

	it('inserts a duplicate into the default bucket of every cached view', async () => {
		const client = await seedDefaultBucketBoards()
		sdk.ticketsDuplicate.mockResolvedValue({data: {duplicated_ticket: {id: 9, project_id: 1, bucket_id: 0}}})
		await client.getMutationCache()
			.build(client, duplicateTicketMutationOptions())
			.execute(1)
		expect(client.getQueryData<BoardData>(kanbanKeys.board(1, 2))?.buckets
			.map(bucket => bucket.tickets.map(ticket => ticket.id))).toEqual([[], [9]])
		expect(client.getQueryData<BoardData>(kanbanKeys.board(1, 5))?.buckets[0].tickets
			.map(ticket => ticket.id)).toEqual([9])
	})

	it('inserts a done card into the done bucket even when another bucket was requested', async () => {
		const {projectKeys} = await import('./projects')
		const client = await seedDefaultBucketBoards()
		client.setQueryData(projectKeys.detail(1), {
			id: 1,
			views: [{
				id: 2,
				bucket_configuration_mode: 'manual',
				default_bucket_id: 4,
				done_bucket_id: 3,
			}],
		})
		sdk.ticketsCreate.mockResolvedValue({
			data: {
				id: 9,
				project_id: 1,
				bucket_id: 4,
				done: true,
			},
		})
		await client.getMutationCache()
			.build(client, createTicketMutationOptions())
			.execute({
				title: 'new',
				project_id: 1,
				bucket_id: 4,
				done: true,
			})
		expect(client.getQueryData<BoardData>(kanbanKeys.board(1, 2))?.buckets
			.map(bucket => bucket.tickets.map(ticket => ticket.id))).toEqual([
			[9],
			[],
		])
	})

	it('caches a created card with its stored position in each view', async () => {
		const client = await seedDefaultBucketBoards()
		sdk.ticketsCreate.mockResolvedValue({data: {id: 9, project_id: 1, position: 0, positions: [
			{ticket_id: 9, project_view_id: 2, position: 250},
			{ticket_id: 9, project_view_id: 5, position: 100},
		]}})
		await client.getMutationCache()
			.build(client, createTicketMutationOptions())
			.execute({title: 'new', project_id: 1})
		expect(client.getQueryData<BoardData>(kanbanKeys.board(1, 2))?.buckets[1].tickets[0].position).toBe(250)
		expect(client.getQueryData<BoardData>(kanbanKeys.board(1, 5))?.buckets[0].tickets[0].position).toBe(100)
	})

	it('keeps the input order of a bulk batch by slotting each card below the previous one', async () => {
		const client = await seedDefaultBucketBoards()
		sdk.ticketsBulkCreate.mockImplementation(({body}) => ({
			data: {
				tickets: body.tickets.map((ticket: Ticket, index: number) => ({
					...ticket,
					id: 20 + index,
					project_id: 1,
				})),
			},
		}))
		await client.getMutationCache()
			.build(client, bulkCreateTicketsMutationOptions())
			.execute([
				{title: 'a', project_id: 1},
				{title: 'b', project_id: 1},
			])
		expect(client.getQueryData<BoardData>(kanbanKeys.board(1, 2))?.buckets[1]).toMatchObject({
			count: 2,
			tickets: [{id: 20}, {id: 21}],
		})
	})

	it('leaves a filter-configured board to its stale mark', async () => {
		const {projectKeys} = await import('./projects')
		const client = new QueryClient()
		const filtered = kanbanKeys.board(1, 2)
		const manual = kanbanKeys.board(1, 5)
		const board = {buckets: [normalizeBucket({id: 3, count: 0, tickets: []})]}
		client.setQueryData(projectKeys.detail(1), {
			id: 1,
			views: [
				{id: 2, bucket_configuration_mode: 'filter'},
				{id: 5, bucket_configuration_mode: 'manual'},
			],
		})
		client.setQueryData(filtered, board)
		client.setQueryData(manual, {
			buckets: [normalizeBucket({id: 6, count: 0, tickets: []})],
		})
		sdk.ticketsCreate.mockResolvedValue({data: {id: 99, project_id: 1}})
		await client.getMutationCache()
			.build(client, createTicketMutationOptions())
			.execute({title: 'new', project_id: 1})
		expect(client.getQueryData<BoardData>(filtered)).toEqual(board)
		expect(client.getQueryState(filtered)?.isInvalidated).toBe(true)
		expect(client.getQueryData<BoardData>(manual)?.buckets[0].tickets.map(ticket => ticket.id)).toEqual([99])
	})

	it('refetches the open boards a created card cannot be patched into', async () => {
		const {projectKeys} = await import('./projects')
		const client = new QueryClient()
		client.setQueryData(projectKeys.detail(1), {
			id: 1,
			views: [
				{
					id: 2,
					bucket_configuration_mode: 'filter',
				},
				{
					id: 5,
					bucket_configuration_mode: 'manual',
					default_bucket_id: 6,
				},
			],
		})
		const emptyBoard = () => Promise.resolve({
			buckets: [normalizeBucket({
				id: 6,
				count: 0,
				tickets: [],
			})],
		})
		const readFilterView = vi.fn(emptyBoard)
		const readSearched = vi.fn(emptyBoard)
		const readPlain = vi.fn(emptyBoard)
		const searched = kanbanKeys.board(1, 5, {q: 'milk'})
		const plain = kanbanKeys.board(1, 5)
		const observers = [
			new QueryObserver(client, {
				queryKey: kanbanKeys.board(1, 2),
				queryFn: readFilterView,
			}),
			new QueryObserver(client, {
				queryKey: searched,
				queryFn: readSearched,
			}),
			new QueryObserver(client, {
				queryKey: plain,
				queryFn: readPlain,
			}),
		].map(observer => observer.subscribe(() => {}))
		await vi.waitFor(() => {
			expect(client.getQueryData(kanbanKeys.board(1, 2))).toBeDefined()
			expect(client.getQueryData(searched)).toBeDefined()
			expect(client.getQueryData(plain)).toBeDefined()
		})
		sdk.ticketsCreate.mockResolvedValue({data: {id: 99, project_id: 1}})
		sdk.projectTicketsList.mockResolvedValue({data: {items: [], total: 0}})

		await client.getMutationCache()
			.build(client, createTicketMutationOptions())
			.execute({title: 'new', project_id: 1})
		observers.forEach(stop => stop())

		expect(readFilterView).toHaveBeenCalledTimes(2)
		expect(readSearched).toHaveBeenCalledTimes(2)
		expect(client.getQueryData<BoardData>(searched)?.buckets[0].tickets).toEqual([])
		expect(readPlain).toHaveBeenCalledTimes(1)
		expect(client.getQueryData<BoardData>(plain)?.buckets[0].tickets.map(ticket => ticket.id)).toEqual([99])
	})

	it('renames the cached ticket bucket when toggling done moves the card', async () => {
		const {projectKeys} = await import('./projects')
		const client = new QueryClient()
		const detail = ticketKeys.detail(1, ['buckets'])
		client.setQueryData(projectKeys.detail(1), {
			id: 1,
			views: [{id: 2, done_bucket_id: 4, default_bucket_id: 3}],
		})
		client.setQueryData(kanbanKeys.board(1, 2), {
			buckets: [
				{id: 3, project_view_id: 2, title: 'To-Do', count: 1, tickets: [{id: 1, done: false}]},
				{id: 4, project_view_id: 2, title: 'Done', count: 0, tickets: []},
			],
		})
		client.setQueryData(detail, {
			id: 1,
			done: false,
			buckets: [{id: 3, project_view_id: 2, title: 'To-Do'}],
		})
		sdk.patchTicketsRead.mockResolvedValue({data: {id: 1, project_id: 1, done: true}})
		await client.getMutationCache()
			.build(client, updateTicketMutationOptions())
			.execute({id: 1, done: true})
		expect(client.getQueryData<Ticket>(detail)?.buckets).toMatchObject([
			{id: 4, project_view_id: 2, title: 'Done'},
		])
		sdk.patchTicketsRead.mockResolvedValue({data: {id: 1, project_id: 1, done: false}})
		await client.getMutationCache()
			.build(client, updateTicketMutationOptions())
			.execute({id: 1, done: false})
		expect(client.getQueryData<Ticket>(detail)?.buckets).toMatchObject([
			{id: 3, project_view_id: 2, title: 'To-Do'},
		])
	})

	it('renames the done bucket on a detail opened without a board from the cached bucket list', async () => {
		const {projectKeys} = await import('./projects')
		const client = new QueryClient()
		const detail = ticketKeys.detail(1, ['buckets'])
		const queryFn = vi.fn(() => ({
			id: 1,
			project_id: 1,
			done: false,
			buckets: [{id: 3, project_view_id: 2, title: 'To-Do'}],
		}))
		const unsubscribe = new QueryObserver(client, {queryKey: detail, queryFn}).subscribe(() => {})
		await vi.waitFor(() => expect(queryFn).toHaveBeenCalledTimes(1))
		client.setQueryData(projectKeys.detail(1), {
			id: 1,
			views: [{id: 2, default_bucket_id: 3, done_bucket_id: 4}],
		})
		client.setQueryData(bucketKeys.list(1, 2), [
			{id: 3, project_view_id: 2, title: 'To-Do'},
			{id: 4, project_view_id: 2, title: 'Done'},
		])
		sdk.patchTicketsRead.mockResolvedValue({data: {id: 1, project_id: 1, done: true}})
		await client.getMutationCache()
			.build(client, updateTicketMutationOptions())
			.execute({id: 1, done: true})
		expect(client.getQueryData<Ticket>(detail)?.buckets).toMatchObject([
			{id: 4, project_view_id: 2, title: 'Done'},
		])
		expect(queryFn).toHaveBeenCalledTimes(1)
		expect(sdk.projectViewBucketsTicketsList).not.toHaveBeenCalled()
		expect(sdk.bucketsList).not.toHaveBeenCalled()
		unsubscribe()
	})
})
