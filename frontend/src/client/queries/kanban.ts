import {queryOptions, type QueryKey} from '@tanstack/vue-query'
import {bucketsList, projectViewBucketsTicketsList, type Bucket} from '@/client/generated'
import {normalizeTicket, type TicketFilterParams, type TicketResponse} from './tickets'

export const TICKETS_PER_BUCKET = 25
export const BUCKET_TICKET_PARAMS = {
	per_page: TICKETS_PER_BUCKET,
	expand: ['comment_count', 'is_unread'],
} satisfies TicketFilterParams

export type BucketResponse = Omit<Bucket,
	'id' |
	'title' |
	'count' |
	'limit' |
	'position' |
	'tickets'
> & {
	id: number
	title: string
	count: number
	limit: number
	position: number
	tickets: TicketResponse[]
}

export type BoardData = {buckets: BucketResponse[]}

export function normalizeBucket(bucket: Bucket): BucketResponse {
	if (typeof bucket.id !== 'number') {
		throw new Error('Bucket response is missing an id')
	}

	return {
		...bucket,
		id: bucket.id,
		title: bucket.title ?? '',
		count: bucket.count ?? 0,
		limit: bucket.limit ?? 0,
		position: bucket.position ?? 0,
		tickets: (bucket.tickets ?? []).map(normalizeTicket),
	}
}

export function bucketHasMore(bucket: BucketResponse): boolean {
	return bucket.tickets.length < bucket.count
}

// Derived from the loaded tickets: moving tickets out of a bucket shifts the server's page offsets.
export function nextBucketPage(bucket: BucketResponse): number {
	return Math.floor(bucket.tickets.length / TICKETS_PER_BUCKET) + 1
}

export const kanbanKeys = {
	all: ['kanban'] as const,
	view: (project: number, view: number) => [...kanbanKeys.all, project, view] as const,
	board: (project: number, view: number, params: TicketFilterParams = {}) =>
		[...kanbanKeys.view(project, view), params] as const,
	projectOf: (key: QueryKey): number | undefined => key[1] as number | undefined,
	viewOf: (key: QueryKey): number | undefined => key[2] as number | undefined,
	paramsOf: (key: QueryKey): TicketFilterParams | undefined => key[3] as TicketFilterParams | undefined,
}

// Own key root: everything under kanbanKeys holds BoardData.
export const bucketKeys = {
	all: ['buckets'] as const,
	list: (project: number, view: number) => [...bucketKeys.all, project, view] as const,
}

export function bucketsQuery(project: number, view: number) {
	return queryOptions({
		queryKey: bucketKeys.list(project, view),
		queryFn: async ({signal}): Promise<Bucket[]> =>
			(await bucketsList({path: {project, view}, signal})).data.items ?? [],
		enabled: project !== 0 && view !== 0,
	})
}

export function kanbanQuery(project: number, view: number, params: TicketFilterParams = {}) {
	return queryOptions({
		queryKey: kanbanKeys.board(project, view, params),
		queryFn: async ({signal}): Promise<BoardData> => {
			const {data} = await projectViewBucketsTicketsList({
				path: {project, view},
				query: {...params, ...BUCKET_TICKET_PARAMS},
				signal,
			})
			return {buckets: (data.items ?? []).map(normalizeBucket)}
		},
		enabled: project !== 0 && view !== 0,
	})
}
