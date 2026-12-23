import {useMutation} from '@tanstack/vue-query'
import {bucketsCreate, bucketsUpdate, bucketsDelete, projectViewTicketsList, type Bucket} from '@/client/generated'
import {contextMutationOptions} from './contextMutation'
import {BUCKET_TICKET_PARAMS, bucketKeys, kanbanKeys, normalizeBucket, type BoardData} from './kanban'
import {normalizeTicket, type TicketFilterParams} from './tickets'
import {invalidateTicketMembership} from './ticketCache'
import {projectKeys} from './projects'

type BucketDraft = Required<Pick<Bucket, 'title'>>
// The update is a PUT, so a partial body would reset limit and position.
type BucketUpdate = Required<Pick<Bucket, 'id' | 'title' | 'limit' | 'position' | 'hex_color'>>

export function createBucketMutationOptions() {
	return contextMutationOptions({
		mutationFn: async ({project, view, bucket}: {project: number, view: number, bucket: BucketDraft}) =>
			(await bucketsCreate({path: {project, view}, body: {title: bucket.title}})).data,
		onSuccess: (bucket, {project, view}, client) => {
			const created = normalizeBucket(bucket)
			client.setQueriesData<BoardData>(
				{queryKey: kanbanKeys.view(project, view)},
				current => current ? {...current, buckets: [...current.buckets, created]} : current,
			)
		},
		onSettled: ({project, view}, client) => Promise.all([
			invalidateTicketMembership(client),
			client.invalidateQueries({queryKey: bucketKeys.list(project, view)}),
		]),
	})
}

export function updateBucketMutationOptions(successMessage?: string) {
	return contextMutationOptions({
		mutationFn: async ({project, view, bucket}: {project: number, view: number, bucket: BucketUpdate}) =>
			(await bucketsUpdate({
				path: {project, view, bucket: bucket.id},
				body: {title: bucket.title, limit: bucket.limit, position: bucket.position, hex_color: bucket.hex_color},
			})).data,
		optimistic: {
			queryKeys: ({project, view}) => [kanbanKeys.view(project, view)],
			update: ({project, view, bucket}, client) => client.setQueriesData<BoardData>(
				{queryKey: kanbanKeys.view(project, view)},
				current => current ? {
					...current,
					buckets: current.buckets.map(item => item.id === bucket.id ? {...item, ...bucket} : item),
				} : current,
			),
		},
		onSuccess: (bucket, {project, view}, client) => client.setQueriesData<BoardData>(
			{queryKey: kanbanKeys.view(project, view)},
			current => current ? {
				...current,
				buckets: current.buckets
					.map(item => item.id === bucket.id
						? normalizeBucket({...item, ...bucket, tickets: item.tickets, count: item.count})
						: item)
					.sort((a, b) => a.position - b.position),
			} : current,
		),
		onSettled: ({project, view}, client) => Promise.all([
			invalidateTicketMembership(client),
			client.invalidateQueries({queryKey: bucketKeys.list(project, view)}),
		]),
		successMessage: () => successMessage,
	})
}

export function deleteBucketMutationOptions(successMessage?: string) {
	return contextMutationOptions({
		mutationFn: async ({project, view, bucket}: {project: number, view: number, bucket: number}) => {
			await bucketsDelete({path: {project, view, bucket}})
		},
		onSuccess: (_data, {project, view, bucket}, client) => client.setQueriesData<BoardData>(
			{queryKey: kanbanKeys.view(project, view)},
			current => current ? {...current, buckets: current.buckets.filter(item => item.id !== bucket)} : current,
		),
		onSettled: async ({project, view}, client) => {
			await Promise.all([
				client.invalidateQueries({queryKey: kanbanKeys.view(project, view)}),
				// The backend clears the view's default and done bucket ids.
				client.invalidateQueries({queryKey: projectKeys.all}),
				invalidateTicketMembership(client),
				client.invalidateQueries({queryKey: bucketKeys.list(project, view)}),
			])
		},
		successMessage: () => successMessage,
	})
}

export function loadBucketPageMutationOptions() {
	return contextMutationOptions({
		mutationFn: async ({project, view, params, bucket, page}: {
			project: number,
			view: number,
			params: TicketFilterParams,
			bucket: number,
			page: number,
		}) => (await projectViewTicketsList({
			path: {project, view},
			query: {
				...params,
				...BUCKET_TICKET_PARAMS,
				page,
				sort_by: ['position'],
				order_by: ['asc'],
				filter: `${params.filter ? `(${params.filter}) && ` : ''}bucket_id = ${bucket}`,
			},
		})).data,
		onSuccess: (data, {project, view, params, bucket}, client) => client.setQueryData<BoardData>(
			kanbanKeys.board(project, view, params),
			current => {
				const target = current?.buckets.find(item => item.id === bucket)
				if (!current || !target) return current
				// Pages overlap with loaded tickets after moves, so only the unseen ones are appended.
				const added = (data.items ?? [])
					.map(normalizeTicket)
					.filter(ticket => !target.tickets.some(old => old.id === ticket.id))
				if (added.length === 0) return current
				return {
					...current,
					buckets: current.buckets.map(item => item === target
						? {...item, tickets: [...item.tickets, ...added]}
						: item),
				}
			},
		),
	})
}

export function useCreateBucketMutation() {
	return useMutation(createBucketMutationOptions())
}
export function useUpdateBucketMutation(successMessage?: string) {
	return useMutation(updateBucketMutationOptions(successMessage))
}
export function useDeleteBucketMutation(successMessage?: string) {
	return useMutation(deleteBucketMutationOptions(successMessage))
}
export function useLoadBucketPageMutation() {
	return useMutation(loadBucketPageMutationOptions())
}
