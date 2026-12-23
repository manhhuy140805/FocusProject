import {beforeEach, describe, expect, it, vi} from 'vitest'
import {QueryClient, QueryObserver} from '@tanstack/vue-query'
import {bucketHasMore, bucketKeys, kanbanKeys, normalizeBucket, type BoardData} from './kanban'
import {projectKeys} from './projects'
import {error} from '@/message'
import {
	createBucketMutationOptions,
	deleteBucketMutationOptions,
	loadBucketPageMutationOptions,
	updateBucketMutationOptions,
} from './kanbanMutations'

const sdk = vi.hoisted(() => ({
	bucketsCreate: vi.fn(),
	bucketsDelete: vi.fn(),
	bucketsUpdate: vi.fn(),
	projectViewTicketsList: vi.fn(),
}))
vi.mock('@/client/generated', () => sdk)
vi.mock('@/message', () => ({error: vi.fn(), success: vi.fn()}))
vi.mock('@/client/requestContext', () => ({
	captureClientRequestContext: () => 1,
	assertClientRequestContext: vi.fn(),
	isClientRequestContextCurrent: () => true,
	isRequestContextAbort: () => false,
}))

describe('board mutations', () => {
	beforeEach(() => vi.resetAllMocks())

	it('appends a bucket page and preserves other bucket metadata', async () => {
		const client = new QueryClient()
		const key = kanbanKeys.board(-1, 2)
		client.setQueryData(key, {
			buckets: [
				{id: 3, count: 2, tickets: [{id: 1}]},
				{id: 4, count: 0, tickets: []},
			],
		})
		sdk.projectViewTicketsList.mockResolvedValue({data: {items: [{id: 2}], total_pages: 2}})
		await client.getMutationCache()
			.build(client, loadBucketPageMutationOptions())
			.execute({project: -1, view: 2, params: {}, bucket: 3, page: 2})
		const board = client.getQueryData<BoardData>(key)!
		expect(board).toMatchObject({
			buckets: [{tickets: [{id: 1}, {id: 2}]}, {tickets: []}],
		})
		expect(board.buckets.map(bucketHasMore)).toEqual([false, false])
	})

	it('appends only the unseen tickets of a page overlapping the loaded ones', async () => {
		const client = new QueryClient()
		const key = kanbanKeys.board(-1, 2)
		client.setQueryData(key, {buckets: [{id: 3, count: 3, tickets: [{id: 1}, {id: 2}]}]})
		sdk.projectViewTicketsList.mockResolvedValue({data: {items: [{id: 1}, {id: 2}, {id: 3}]}})
		await client.getMutationCache()
			.build(client, loadBucketPageMutationOptions())
			.execute({project: -1, view: 2, params: {}, bucket: 3, page: 1})
		expect(client.getQueryData<BoardData>(key)!.buckets[0].tickets.map(ticket => ticket.id)).toEqual([1, 2, 3])
	})

	it('keeps the board when a page holds no unseen tickets', async () => {
		const client = new QueryClient()
		const key = kanbanKeys.board(-1, 2)
		const board = {buckets: [{id: 3, count: 5, tickets: [{id: 1}]}]}
		client.setQueryData(key, board)
		sdk.projectViewTicketsList.mockResolvedValue({data: {items: [{id: 1}]}})
		await client.getMutationCache()
			.build(client, loadBucketPageMutationOptions())
			.execute({project: -1, view: 2, params: {}, bucket: 3, page: 1})
		expect(client.getQueryData<BoardData>(key)).toBe(board)
	})

	it('invalidates the cached bucket list after adding a column', async () => {
		const client = new QueryClient()
		client.setQueryData(bucketKeys.list(1, 2), [{id: 3}])
		sdk.bucketsCreate.mockResolvedValue({data: {id: 5, title: 'new'}})
		await client.getMutationCache()
			.build(client, createBucketMutationOptions())
			.execute({project: 1, view: 2, bucket: {title: 'new'}})
		expect(client.getQueryState(bucketKeys.list(1, 2))?.isInvalidated).toBe(true)
	})

	it('refetches the project after a delete, because the backend clears its default and done bucket', async () => {
		const client = new QueryClient()
		client.setQueryData(kanbanKeys.board(1, 2), {buckets: [{id: 3, tickets: []}]})
		const readProject = vi.fn().mockResolvedValue({id: 1})
		const unsubscribe = new QueryObserver(client, {
			queryKey: projectKeys.detail(1),
			queryFn: readProject,
		}).subscribe(() => {})
		await vi.waitFor(() => expect(readProject).toHaveBeenCalledTimes(1))
		sdk.bucketsDelete.mockResolvedValue({})
		await client.getMutationCache()
			.build(client, deleteBucketMutationOptions())
			.execute({project: 1, view: 2, bucket: 3})
		unsubscribe()
		expect(readProject).toHaveBeenCalledTimes(2)
	})

	it('sends limit and position along with a renamed bucket, because the PUT would reset them', async () => {
		const client = new QueryClient()
		client.setQueryData(kanbanKeys.board(1, 2), {
			buckets: [{id: 3, title: 'old', count: 1, tickets: [{id: 1}]}],
		})
		sdk.bucketsUpdate.mockResolvedValue({data: {id: 3, title: 'new', count: 0, tickets: null}})
		await client.getMutationCache()
			.build(client, updateBucketMutationOptions())
			.execute({project: 1, view: 2, bucket: {id: 3, title: 'new', limit: 5, position: 100, hex_color: ''}})
		expect(sdk.bucketsUpdate).toHaveBeenCalledWith({
			path: {project: 1, view: 2, bucket: 3},
			body: {title: 'new', limit: 5, position: 100, hex_color: ''},
		})
	})

	it('reorders cached buckets without refetching the board', async () => {
		const client = new QueryClient()
		const key = kanbanKeys.board(1, 2)
		client.setQueryData(key, {
			buckets: [
				normalizeBucket({id: 3, title: 'a', position: 100, count: 0, tickets: []}),
				normalizeBucket({id: 4, title: 'b', position: 250, count: 0, tickets: []}),
				normalizeBucket({id: 5, title: 'c', position: 300, count: 0, tickets: []}),
			],
		})
		sdk.bucketsUpdate.mockResolvedValue({data: {id: 5, title: 'c', limit: 0, position: 200, hex_color: ''}})
		await client.getMutationCache()
			.build(client, updateBucketMutationOptions())
			.execute({project: 1, view: 2, bucket: {id: 5, title: 'c', limit: 0, position: 200, hex_color: ''}})
		expect(client.getQueryData<BoardData>(key)?.buckets.map(bucket => bucket.id)).toEqual([3, 5, 4])
		expect(client.getQueryState(key)?.isInvalidated).toBe(true)
	})

	it('rolls back a bucket reorder when the update fails', async () => {
		const client = new QueryClient()
		const key = kanbanKeys.board(1, 2)
		const original: BoardData = {
			buckets: [
				normalizeBucket({id: 3, title: 'a', position: 100, count: 0, tickets: []}),
				normalizeBucket({id: 4, title: 'b', position: 250, count: 0, tickets: []}),
				normalizeBucket({id: 5, title: 'c', position: 300, count: 0, tickets: []}),
			],
		}
		client.setQueryData(key, original)
		const failure = new TypeError('Failed to fetch')
		sdk.bucketsUpdate.mockImplementation(() => {
			expect(client.getQueryData<BoardData>(key)?.buckets[2].position).toBe(200)
			throw failure
		})
		await expect(client.getMutationCache()
			.build(client, updateBucketMutationOptions())
			.execute({project: 1, view: 2, bucket: {id: 5, title: 'c', limit: 0, position: 200, hex_color: ''}}))
			.rejects.toThrow('Failed to fetch')
		expect(client.getQueryData(key)).toEqual(original)
		expect(error).toHaveBeenCalledWith(failure)
	})

	it('rolls back a bucket reorder rejected with 412', async () => {
		const client = new QueryClient()
		const key = kanbanKeys.board(1, 2)
		const original: BoardData = {
			buckets: [
				normalizeBucket({id: 3, title: 'a', position: 100, count: 0, tickets: []}),
				normalizeBucket({id: 4, title: 'b', position: 250, count: 0, tickets: []}),
				normalizeBucket({id: 5, title: 'c', position: 300, count: 0, tickets: []}),
			],
		}
		client.setQueryData(key, original)
		const failure = Object.assign(new Error('bucket limit'), {status: 412, code: 10004})
		sdk.bucketsUpdate.mockRejectedValue(failure)
		await expect(client.getMutationCache()
			.build(client, updateBucketMutationOptions())
			.execute({project: 1, view: 2, bucket: {id: 5, title: 'c', limit: 0, position: 200, hex_color: ''}}))
			.rejects.toThrow('bucket limit')
		expect(client.getQueryData(key)).toEqual(original)
		expect(error).toHaveBeenCalledWith(failure)
	})
})
