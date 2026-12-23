import {beforeEach, describe, expect, it, vi} from 'vitest'
import {QueryClient} from '@tanstack/vue-query'
import {normalizeTicket, ticketKeys, ticketQuery, ticketsQuery, allTicketsQuery} from './tickets'
import {bucketHasMore, bucketKeys, bucketsQuery, kanbanKeys, kanbanQuery, nextBucketPage, normalizeBucket, TICKETS_PER_BUCKET} from './kanban'
const sdk = vi.hoisted(() => ({
	ticketsRead: vi.fn(),
	ticketsList: vi.fn(),
	projectTicketsList: vi.fn(),
	projectViewTicketsList: vi.fn(),
	projectViewBucketsTicketsList: vi.fn(),
	bucketsList: vi.fn(),
}))
vi.mock('@/client/generated', () => sdk)

describe('ticket queries', () => {
	beforeEach(() => vi.resetAllMocks())
	it('reads detail with requested expansions and leaves dates as strings', async () => {
		const ticket = {id: 1, due_date: '2026-09-17T12:00:00Z'}
		sdk.ticketsRead.mockResolvedValue({data: ticket})
		const client = new QueryClient()
		expect(await client.fetchQuery(ticketQuery(1, ['buckets']))).toEqual(normalizeTicket(ticket))
		expect(sdk.ticketsRead).toHaveBeenCalledWith(expect.objectContaining({
			path: {ticket: 1},
			query: {expand: ['buckets']},
		}))
	})
	it('keeps the permission the read-one body adds', async () => {
		sdk.ticketsRead.mockResolvedValue({data: {id: 1, max_permission: 2}})
		expect(await new QueryClient().fetchQuery(ticketQuery(1))).toMatchObject({id: 1, max_permission: 2})
	})
	it('fills every guaranteed field at the read boundary', () => {
		expect(normalizeTicket({id: 1})).toEqual({
			id: 1, title: '', description: '', done: false, priority: 0, percent_done: 0, hex_color: '',
			is_favorite: false, identifier: '', index: 0, position: 0, project_id: 0, bucket_id: 0,
			repeat_after: 0, repeat_mode: 0, cover_image_attachment_id: 0,
			labels: [], assignees: [], reminders: [], attachments: [], related_tickets: {}, reactions: {},
		})
	})
	it('replaces null collections and normalizes related tickets', () => {
		const ticket = normalizeTicket({
			id: 1, labels: null, assignees: null, reminders: null, attachments: null,
			reactions: {'👍': null}, related_tickets: {subticket: [{id: 2, title: 'Child'}], parentticket: null},
		})
		expect(ticket).toMatchObject({
			labels: [],
			assignees: [],
			reminders: [],
			attachments: [],
			reactions: {'👍': []},
			related_tickets: {parentticket: []},
		})
		expect(ticket.related_tickets.subticket[0]).toMatchObject({id: 2, title: 'Child', labels: [], related_tickets: {}})
	})
	it('keeps related tickets one level deep like the API', () => {
		const ticket = normalizeTicket({id: 1, related_tickets: {subticket: [{id: 2, related_tickets: {parentticket: [{id: 1}]}}]}})
		expect(ticket.related_tickets.subticket[0].related_tickets).toEqual({})
	})
	it('leaves expand-only fields absent', () => {
		const ticket = normalizeTicket({id: 1})
		for (const field of [
			'buckets',
			'comments',
			'comment_count',
			'time_entries_count',
			'is_unread',
			'subscription',
		]) {
			expect(ticket).not.toHaveProperty(field)
		}
	})
	it('rejects a ticket without an id', () => {
		expect(() => normalizeTicket({})).toThrow('missing an id')
	})
	it.each([
		{scope: {project: null}, fn: 'ticketsList', path: undefined},
		{scope: {project: 3}, fn: 'projectTicketsList', path: {project: 3}},
		{scope: {project: -1}, fn: 'projectTicketsList', path: {project: -1}},
		{scope: {project: -2}, fn: 'projectTicketsList', path: {project: -2}},
		{scope: {project: 3, view: 4}, fn: 'projectViewTicketsList', path: {project: 3, view: 4}},
	] as const)('routes $scope to $fn', async ({scope, fn, path}) => {
		sdk[fn].mockResolvedValue({data: {items: [{id: 1}], page: 1, total_pages: 2}})
		const client = new QueryClient()
		const data = await client.fetchQuery(ticketsQuery({...scope, params: {q: 'hello'}}))
		expect(data.items).toEqual([normalizeTicket({id: 1})])
		expect(sdk[fn]).toHaveBeenCalledExactlyOnceWith({
			...(path && {path}),
			query: {q: 'hello', page: 1},
			signal: expect.any(AbortSignal),
		})
		for (const [name, mock] of Object.entries(sdk)) {
			if (name !== fn) expect(mock).not.toHaveBeenCalled()
		}
		await client.fetchQuery(ticketsQuery({...scope, params: {q: 'hello'}}, 2))
		expect(sdk[fn]).toHaveBeenLastCalledWith({
			...(path && {path}),
			query: {q: 'hello', page: 2},
			signal: expect.any(AbortSignal),
		})
	})
	it('fills the paging envelope when the response omits it', async () => {
		sdk.ticketsList.mockResolvedValue({data: {items: null}})
		expect(await new QueryClient().fetchQuery(ticketsQuery())).toEqual({
			items: [],
			total: 0,
			page: 1,
			per_page: 0,
			total_pages: 0,
		})
	})
	it.each([NaN, 0])('falls back to the first page for page %s', async page => {
		sdk.ticketsList.mockResolvedValue({data: {items: [], total_pages: 1}})
		const options = ticketsQuery({}, page)
		expect(options.queryKey).toEqual(ticketKeys.list({}, 1))
		await new QueryClient().fetchQuery(options)
		expect(sdk.ticketsList).toHaveBeenCalledWith(expect.objectContaining({query: {page: 1}}))
	})
	it('retains paging metadata separately for each bucket on pseudo projects', async () => {
		sdk.projectViewBucketsTicketsList.mockResolvedValue({
			data: {
				items: [
					{id: 4, count: 30, tickets: [{id: 1}]},
					{id: 5, count: 0, tickets: []},
				],
			},
		})
		const board = await new QueryClient().fetchQuery(kanbanQuery(-1, 2))
		expect(board.buckets.map(bucketHasMore)).toEqual([true, false])
		expect(board.buckets[0].tickets).toEqual([normalizeTicket({id: 1})])
		expect(sdk.projectViewBucketsTicketsList).toHaveBeenCalledExactlyOnceWith({
			path: {project: -1, view: 2},
			query: {per_page: TICKETS_PER_BUCKET, expand: ['comment_count', 'is_unread']},
			signal: expect.any(AbortSignal),
		})
	})
	it('picks the next bucket page from the loaded tickets, which moves can shrink', () => {
		const bucket = (loaded: number) => normalizeBucket({id: 4, count: 60, tickets: Array.from({length: loaded}, (_, id) => ({id}))})
		expect(nextBucketPage(bucket(25))).toBe(2)
		expect(nextBucketPage(bucket(20))).toBe(1)
		expect(nextBucketPage(bucket(0))).toBe(1)
		expect(nextBucketPage(bucket(50))).toBe(3)
	})
	it('defaults the fields board consumers rely on', async () => {
		sdk.projectViewBucketsTicketsList.mockResolvedValue({data: {items: [{id: 4}]}})
		const board = await new QueryClient().fetchQuery(kanbanQuery(1, 2))
		expect(board.buckets[0]).toEqual({id: 4, title: '', count: 0, limit: 0, position: 0, tickets: []})
	})
	it('lists buckets without their tickets under a key of its own', async () => {
		sdk.bucketsList.mockResolvedValue({data: {items: [{id: 4, title: 'Backlog'}]}})
		const buckets = await new QueryClient().fetchQuery(bucketsQuery(1, 2))
		expect(buckets).toEqual([{id: 4, title: 'Backlog'}])
		expect(sdk.bucketsList).toHaveBeenCalledExactlyOnceWith({
			path: {project: 1, view: 2},
			signal: expect.any(AbortSignal),
		})
		expect(sdk.projectViewBucketsTicketsList).not.toHaveBeenCalled()
	})
	it('leaves bucket lists alone when the board key root is written to', () => {
		const client = new QueryClient()
		client.setQueryData(kanbanKeys.board(1, 2), 'board')
		client.setQueryData(bucketKeys.list(1, 2), 'buckets')
		client.setQueriesData({queryKey: kanbanKeys.all}, () => 'touched')
		expect(client.getQueryData(bucketKeys.list(1, 2))).toBe('buckets')
		expect(client.getQueryData(kanbanKeys.board(1, 2))).toBe('touched')
	})
	it('does not list buckets without a project or view', () => {
		expect(bucketsQuery(0, 2).enabled).toBe(false)
		expect(bucketsQuery(1, 0).enabled).toBe(false)
		expect(bucketsQuery(-1, 2).enabled).toBe(true)
	})
	it('does not load a board without a project or view', () => {
		expect(kanbanQuery(0, 2).enabled).toBe(false)
		expect(kanbanQuery(1, 0).enabled).toBe(false)
		expect(kanbanQuery(-1, 2).enabled).toBe(true)
	})
	it('reads the project out of list keys only', () => {
		expect(ticketKeys.projectOf(ticketKeys.list({project: 3, view: 4}, 2))).toBe(3)
		expect(ticketKeys.projectOf(ticketKeys.allList({project: -1}))).toBe(-1)
		expect(ticketKeys.projectOf(ticketKeys.list({}))).toBeNull()
		expect(ticketKeys.projectOf(ticketKeys.detail(7))).toBeUndefined()
		expect(kanbanKeys.projectOf(kanbanKeys.board(5, 2))).toBe(5)
		expect(kanbanKeys.projectOf(kanbanKeys.view(-2, 2))).toBe(-2)
	})
	it('reads the view out of list and board keys', () => {
		expect(ticketKeys.viewOf(ticketKeys.list({project: 3, view: 4}, 2))).toBe(4)
		expect(ticketKeys.viewOf(ticketKeys.allList({project: 3, view: 4}))).toBe(4)
		expect(ticketKeys.viewOf(ticketKeys.list({project: 3}))).toBe(0)
		expect(ticketKeys.viewOf(ticketKeys.detail(7))).toBeUndefined()
		expect(kanbanKeys.viewOf(kanbanKeys.board(5, 2))).toBe(2)
		expect(kanbanKeys.viewOf(kanbanKeys.view(-2, 6))).toBe(6)
	})
	it('reads the filter params out of list keys only', () => {
		expect(
			ticketKeys.paramsOf(ticketKeys.list({project: 3, view: 4, params: {filter: 'done = false'}}, 2)),
		).toEqual({filter: 'done = false'})
		expect(
			ticketKeys.paramsOf(ticketKeys.allList({project: 3, params: {sort_by: ['position']}})),
		).toEqual({sort_by: ['position']})
		expect(ticketKeys.paramsOf(ticketKeys.list({}))).toEqual({})
		expect(ticketKeys.paramsOf(ticketKeys.detail(7))).toBeUndefined()
	})
	it('exhausts all pages for a Gantt scope', async () => {
		sdk.projectViewTicketsList.mockImplementation(({query}) => ({
			data: {items: [{id: query.page}], total_pages: 3},
		}))
		const tickets = await new QueryClient().fetchQuery(allTicketsQuery({project: 1, view: 2}))
		expect(tickets.map(ticket => ticket.id)).toEqual([1, 2, 3])
		expect(tickets[0]).toEqual(normalizeTicket({id: 1}))
		expect(sdk.projectViewTicketsList).toHaveBeenLastCalledWith(expect.objectContaining({
			path: {project: 1, view: 2},
			query: {page: 3},
		}))
	})
})
