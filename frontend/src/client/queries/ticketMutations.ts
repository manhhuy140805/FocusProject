import {useMutation, type QueryClient} from '@tanstack/vue-query'
import {
	ticketsCreate,
	patchTicketsRead,
	ticketsDelete,
	ticketsBulkCreate,
	ticketsDuplicate,
	ticketsMarkRead,
	ticketAssigneesCreate,
	ticketAssigneesDelete,
	ticketLabelsCreate,
	ticketLabelsDelete,
	ticketsRelationsCreate,
	ticketsRelationsDelete,
	ticketsPositionUpdate,
	ticketBucketUpdate,
	type Ticket,
	type TicketWritable,
	type User,
	type Label,
	type TicketRelationWritable,
	type TicketsRelationsDeleteData,
	type TicketPositionWritable,
	type JsonPatchOp,
	type Bucket,
} from '@/client/generated'
import {assertClientRequestContext, captureClientRequestContext} from '@/client/requestContext'
import {contextMutationOptions} from './contextMutation'
import {normalizeTicket, ticketKeys, type PaginatedTicketResponse, type TicketResponse} from './tickets'
import {bucketKeys, kanbanKeys, normalizeBucket, type BoardData} from './kanban'
import {
	insertTicketIntoBoards,
	invalidateTicketMembership,
	mapTicketEverywhere,
	removeTicketEverywhere,
	replaceTicketEverywhere,
	ticketQueryKeys,
} from './ticketCache'
import {getCachedProject, projectKeys} from './projects'
import {invalidateAfterTrashChange} from './trash'
import {colorFromHex} from '@/helpers/color/colorFromHex'
import {getDefaultBucketId, moveTicketToBucket} from '@/helpers/ticket'
import {translatedError} from '@/message'

const API_ZERO_DATE = '0001-01-01T00:00:00Z'

const writableFields = [
	'title',
	'description',
	'done',
	'due_date',
	'start_date',
	'end_date',
	'priority',
	'hex_color',
	'percent_done',
	'repeat_after',
	'repeat_mode',
	'is_favorite',
	'bucket_id',
	'project_id',
	'reminders',
	'cover_image_attachment_id',
] as const satisfies readonly (keyof TicketWritable)[]

export function ticketWriteBody(ticket: Ticket): TicketWritable {
	const body: TicketWritable = Object.fromEntries(
		writableFields
			.filter(field => ticket[field] !== undefined)
			.map(field => [field, ticket[field]]),
	)
	if (body.title !== undefined) body.title = body.title.trim()
	if (body.hex_color !== undefined) body.hex_color = colorFromHex(body.hex_color)
	for (const field of ['due_date', 'start_date', 'end_date'] as const) {
		if (body[field] === '') body[field] = API_ZERO_DATE
	}
	if (body.reminders) body.reminders = body.reminders.map(reminder => ({
		...reminder,
		reminder: reminder.reminder === '' ? API_ZERO_DATE : reminder.reminder,
	}))
	return body
}

function ticketPatchBody(ticket: Ticket): JsonPatchOp[] {
	return Object.entries(ticketWriteBody(ticket)).map(([field, value]) => ({op: 'add', path: `/${field}`, value}))
}

function reconcileDoneBuckets(client: QueryClient, ticket: TicketResponse) {
	const handled = new Set<number>()
	for (const [key, board] of client.getQueriesData<BoardData>({queryKey: kanbanKeys.all})) {
		const project = kanbanKeys.projectOf(key)
		const viewId = kanbanKeys.viewOf(key)
		if (!board || project === undefined || viewId === undefined) continue
		const view = getCachedProject(project, client)?.views?.find(item => item.id === viewId)
		if (!view?.done_bucket_id) continue
		const source = board.buckets.find(bucket => bucket.tickets.some(item => item.id === ticket.id))
		if (!source) continue
		handled.add(viewId)
		const target = ticket.done
			? view.done_bucket_id
			: source.id === view.done_bucket_id
				? getDefaultBucketId(view, board.buckets)
				: source.id
		if (target === undefined) continue
		const buckets = moveTicketToBucket(board.buckets, ticket, target)
		if (buckets === board.buckets) continue
		client.setQueryData(key, {...board, buckets: buckets.map(normalizeBucket)})
		reconcileTicketBuckets(client, {project, view: viewId, bucket: target, ticket: ticket.id})
	}
	reconcileDoneBucketsWithoutBoard(client, ticket, handled)
}

// Without a board holding the card, the detail's own buckets array is the only record of where it sits.
function reconcileDoneBucketsWithoutBoard(client: QueryClient, ticket: TicketResponse, handled: Set<number>) {
	for (const view of getCachedProject(ticket.project_id, client)?.views ?? []) {
		if (view.id === undefined || handled.has(view.id) || !view.done_bucket_id) continue
		const source = cachedTicketBucketId(client, ticket.id, view.id)
		if (source === undefined) continue
		const target = ticket.done
			? view.done_bucket_id
			: source === view.done_bucket_id
				? getDefaultBucketId(view, cachedViewBuckets(client, ticket.project_id, view.id) ?? [])
				: undefined
		if (target === undefined || target === source) continue
		reconcileTicketBuckets(client, {
			project: ticket.project_id,
			view: view.id,
			bucket: target,
			ticket: ticket.id,
		})
	}
}

function cachedTicketBucketId(client: QueryClient, ticket: number, view: number): number | undefined {
	for (const [, detail] of client.getQueriesData<TicketResponse>({queryKey: ticketKeys.details})) {
		if (detail?.id !== ticket) continue
		const bucket = detail.buckets?.find(item => item.project_view_id === view)
		if (bucket?.id !== undefined) return bucket.id
	}
	return undefined
}

function cachedViewBuckets(client: QueryClient, project: number, view: number) {
	const board = client.getQueriesData<BoardData>({queryKey: kanbanKeys.view(project, view)})
		.find(([, data]) => data)?.[1]
	return board?.buckets ?? client.getQueryData<Bucket[]>(bucketKeys.list(project, view))
}

export function createTicketMutationOptions() {
	return contextMutationOptions({
		mutationFn: async (ticket: Ticket & Required<Pick<Ticket, 'project_id'>>) => (await ticketsCreate({
			path: {project: ticket.project_id},
			body: ticketWriteBody(ticket),
		})).data,
		onSuccess: (ticket, _input, client) => insertTicketIntoBoards(client, ticket),
		onSettled: (_ticket, client) => invalidateTicketMembership(client, undefined, 'active'),
	})
}

export function updateTicketMutationOptions(optimistic = false) {
	return contextMutationOptions({
		mutationFn: async (ticket: Ticket & Required<Pick<Ticket, 'id'>>) => (await patchTicketsRead({
			path: {ticket: ticket.id},
			body: ticketPatchBody(ticket),
		})).data,
		optimistic: optimistic ? {
			queryKeys: ({id}, client) => ticketQueryKeys(client, id),
			update: (ticket, client) => replaceTicketEverywhere(client, ticket),
		} : undefined,
		onSuccess: (ticket, input, client) => {
			replaceTicketEverywhere(client, ticket)
			reconcileDoneBuckets(client, normalizeTicket({...ticket, id: input.id}))
		},
		onSettled: ({id}, client) => invalidateTicketMembership(client, id),
	})
}

export function deleteTicketMutationOptions() {
	return contextMutationOptions({
		mutationFn: async (id: number) => { await ticketsDelete({path: {ticket: id}}) },
		onSuccess: (_data, id, client) => removeTicketEverywhere(client, id),
		onSettled: (_id, client) => invalidateAfterTrashChange(client),
	})
}

export function bulkCreateTicketsMutationOptions() {
	return contextMutationOptions({
		mutationFn: async (input: Ticket[]) => {
			const context = captureClientRequestContext()
			const tickets: (Ticket | null)[] = Array(input.length).fill(null)
			let error: unknown = null
			const groups = new Map<number, {ticket: Ticket, index: number}[]>()
			input.forEach((ticket, index) => {
				const project = ticket.project_id ?? 0
				groups.set(project, [...(groups.get(project) ?? []), {ticket, index}])
			})
			for (const [project, entries] of groups) {
				const batches = []
				for (let index = 0; index < entries.length; index += 100) batches.push(entries.slice(index, index + 100))
				// The API appends batches at the bottom, so submit them in input order.
				for (const batch of batches) {
					assertClientRequestContext(context)
					try {
						const {data} = await ticketsBulkCreate({
							path: {project},
							body: {tickets: batch.map(({ticket}) => ticketWriteBody(ticket))},
						})
						if (data.tickets?.length !== batch.length) throw translatedError('ticket.bulkCreateUnexpectedResponse')
						data.tickets!.forEach((ticket, index) => { tickets[batch[index].index] = ticket })
					} catch (cause) {
						error ??= cause
						break
					}
				}
			}
			return {tickets, error}
		},
		// Each card slots in below the previous one (the backend appends at the
		// bottom), so inserting in input order keeps the batch's order.
		onSuccess: ({tickets}, _input, client) => tickets.forEach(ticket => {
			if (ticket) insertTicketIntoBoards(client, ticket)
		}),
		onSettled: (_input, client) => invalidateTicketMembership(client, undefined, 'active'),
	})
}

export function duplicateTicketMutationOptions() {
	return contextMutationOptions({
		mutationFn: async (id: number) => (await ticketsDuplicate({path: {ticket: id}})).data.duplicated_ticket!,
		onSuccess: (ticket, _id, client) => insertTicketIntoBoards(client, ticket),
		onSettled: (_id, client) => invalidateTicketMembership(client, undefined, 'active'),
	})
}

export function favoriteTicketMutationOptions() {
	return contextMutationOptions({
		mutationFn: async (ticket: Ticket & Required<Pick<Ticket, 'id'>>) => (await patchTicketsRead({
			path: {ticket: ticket.id},
			body: ticketPatchBody({is_favorite: !ticket.is_favorite}),
		})).data,
		optimistic: {
			queryKeys: ({id}, client) => ticketQueryKeys(client, id),
			update: (ticket, client) => mapTicketEverywhere(client, ticket.id, current => ({
				...current,
				is_favorite: !ticket.is_favorite,
			})),
		},
		onSuccess: (ticket, _input, client) => replaceTicketEverywhere(client, ticket),
		onSettled: async ({id}, client) => {
			await invalidateTicketMembership(client, id)
			await client.invalidateQueries({queryKey: projectKeys.list()})
		},
	})
}

export function markTicketReadMutationOptions() {
	return contextMutationOptions({
		mutationFn: async (id: number) => { await ticketsMarkRead({path: {ticket: id}}) },
		onSuccess: (_data, id, client) => mapTicketEverywhere(client, id, ticket => ({...ticket, is_unread: false})),
		onSettled: (id, client) => invalidateTicketMembership(client, id),
	})
}

type AssigneeInput = {ticketId: number, user: User & Required<Pick<User, 'id'>>}
export function addTicketAssigneeMutationOptions() {
	return contextMutationOptions({
		mutationFn: async ({ticketId, user}: AssigneeInput) =>
			(await ticketAssigneesCreate({path: {ticket: ticketId}, body: {user_id: user.id}})).data,
		onSuccess: (_data, {ticketId, user}, client) => mapTicketEverywhere(client, ticketId, ticket => ({
			...ticket,
			assignees: [...ticket.assignees.filter(item => item.id !== user.id), user],
		})),
		onSettled: ({ticketId}, client) => invalidateTicketMembership(client, ticketId),
	})
}
export function removeTicketAssigneeMutationOptions() {
	return contextMutationOptions({
		mutationFn: async ({ticketId, user}: AssigneeInput) => {
			await ticketAssigneesDelete({path: {ticket: ticketId, user: user.id}})
		},
		onSuccess: (_data, {ticketId, user}, client) => mapTicketEverywhere(client, ticketId, ticket => ({
			...ticket,
			assignees: ticket.assignees.filter(item => item.id !== user.id),
		})),
		onSettled: ({ticketId}, client) => invalidateTicketMembership(client, ticketId),
	})
}

type LabelInput = {ticketId: number, label: Label & Required<Pick<Label, 'id'>>}
export function addTicketLabelMutationOptions() {
	return contextMutationOptions({
		mutationFn: async ({ticketId, label}: LabelInput) =>
			(await ticketLabelsCreate({path: {ticket: ticketId}, body: {label_id: label.id}})).data,
		onSuccess: (_data, {ticketId, label}, client) => mapTicketEverywhere(client, ticketId, ticket => ({
			...ticket,
			// A ticket carries a single label: adding one replaces the current one,
			// matching the server-side replace in LabelTicket.Create.
			labels: [label],
		})),
		onSettled: ({ticketId}, client) => invalidateTicketMembership(client, ticketId),
	})
}
export function removeTicketLabelMutationOptions() {
	return contextMutationOptions({
		mutationFn: async ({ticketId, label}: LabelInput) => {
			await ticketLabelsDelete({path: {ticket: ticketId, label: label.id}})
		},
		onSuccess: (_data, {ticketId, label}, client) => mapTicketEverywhere(client, ticketId, ticket => ({
			...ticket,
			labels: ticket.labels.filter(item => item.id !== label.id),
		})),
		onSettled: ({ticketId}, client) => invalidateTicketMembership(client, ticketId),
	})
}

export function createTicketRelationMutationOptions() {
	return contextMutationOptions({
		mutationFn: async ({ticketId, ...body}: TicketRelationWritable & {ticketId: number}) =>
			(await ticketsRelationsCreate({path: {ticket: ticketId}, body})).data,
		onSettled: async ({ticketId, other_ticket_id}, client) => {
			await invalidateTicketMembership(client, ticketId, 'active')
			if (other_ticket_id) await invalidateTicketMembership(client, other_ticket_id, 'active')
		},
	})
}
export function deleteTicketRelationMutationOptions() {
	return contextMutationOptions({
		mutationFn: async (path: TicketsRelationsDeleteData['path']) => {
			await ticketsRelationsDelete({path})
		},
		onSettled: async ({ticket, otherTicket}, client) => {
			await invalidateTicketMembership(client, ticket, 'active')
			await invalidateTicketMembership(client, otherTicket, 'active')
		},
	})
}

export function updateTicketPositionMutationOptions() {
	return contextMutationOptions({
		mutationFn: async ({ticketId, ...body}: TicketPositionWritable & {ticketId: number}) =>
			(await ticketsPositionUpdate({path: {ticket: ticketId}, body})).data,
		onSuccess: (data, {ticketId, project_view_id}, client) => {
			for (const [key, list] of client.getQueriesData<PaginatedTicketResponse>({queryKey: ticketKeys.lists})) {
				const params = ticketKeys.paramsOf(key)
				if (!list || !params || ticketKeys.viewOf(key) !== project_view_id) continue
				const direction = params.order_by?.[0] === 'desc' ? -1 : 1
				const items = list.items.map(ticket => ticket.id === ticketId
					? {...ticket, position: data.position ?? ticket.position}
					: ticket)
				client.setQueryData(key, {
					...list,
					items: params.sort_by?.[0] === 'position'
						? items.sort((a, b) => direction * (a.position - b.position))
						: items,
				})
			}
			for (const [key, board] of client.getQueriesData<BoardData>({queryKey: kanbanKeys.all})) {
				if (board && kanbanKeys.viewOf(key) === project_view_id) client.setQueryData(key, {
					...board,
					buckets: board.buckets.map(bucket => ({
						...bucket,
						tickets: bucket.tickets
							.map(ticket => ticket.id === ticketId
								? {...ticket, position: data.position ?? ticket.position}
								: ticket)
							.sort((a, b) => a.position - b.position),
					})),
				})
			}
		},
		onSettled: ({ticketId}, client) => invalidateTicketMembership(client, ticketId),
	})
}

// The detail's buckets array is the only source of the bucket label and nothing refetches it.
function reconcileTicketBuckets(
	client: QueryClient,
	{project, view, bucket, ticket}: {project: number, view: number, bucket: number, ticket: number},
) {
	const target = cachedViewBuckets(client, project, view)?.find(item => item.id === bucket)
	if (!target) {
		void client.invalidateQueries({queryKey: [...ticketKeys.details, ticket], refetchType: 'active'})
		return
	}
	const {tickets: _tickets, ...entry} = target
	mapTicketEverywhere(client, ticket, current => current.buckets
		? {
			...current,
			buckets: current.buckets.map(item => item.project_view_id === view
				? {...entry, project_view_id: view}
				: item),
		}
		: current)
}

export function moveTicketMutationOptions() {
	return contextMutationOptions({
		mutationFn: async ({project, view, bucket, ticket}: {
			project: number,
			view: number,
			bucket: number,
			ticket: Ticket,
		}) => (await ticketBucketUpdate({path: {project, view, bucket}, body: {ticket_id: ticket.id}})).data,
		optimistic: {
			queryKeys: ({project, view}) => [kanbanKeys.view(project, view)],
			update: ({project, view, bucket, ticket}, client) => client.setQueriesData<BoardData>(
				{queryKey: kanbanKeys.view(project, view)},
				current => current ? {
					...current,
					buckets: moveTicketToBucket(current.buckets, ticket, bucket).map(normalizeBucket),
				} : current,
			),
		},
		onSuccess: (data, {project, view, bucket, ticket}, client) => {
			const target = data.bucket_id ?? bucket
			if (data.ticket) replaceTicketEverywhere(client, data.ticket)
			client.setQueriesData<BoardData>(
				{queryKey: kanbanKeys.view(project, view)},
				current => current ? {
					...current,
					buckets: moveTicketToBucket(current.buckets, data.ticket ?? ticket, target).map(normalizeBucket),
				} : current,
			)
			const id = data.ticket?.id ?? ticket.id
			if (id === undefined) return
			// The backend also moves a done ticket into the done bucket of the project's other manual views.
			if (data.ticket) reconcileDoneBuckets(client, normalizeTicket({...data.ticket, id}))
			reconcileTicketBuckets(client, {project, view, bucket: target, ticket: id})
		},
		onSettled: ({ticket}, client) => invalidateTicketMembership(client, ticket.id),
	})
}

export function useCreateTicketMutation() {
	return useMutation(createTicketMutationOptions())
}

export function useUpdateTicketMutation(optimistic = false) {
	return useMutation(updateTicketMutationOptions(optimistic))
}

export function useDeleteTicketMutation() {
	return useMutation(deleteTicketMutationOptions())
}

export function useBulkCreateTicketsMutation() {
	return useMutation(bulkCreateTicketsMutationOptions())
}

export function useDuplicateTicketMutation() {
	return useMutation(duplicateTicketMutationOptions())
}

export function useFavoriteTicketMutation() {
	return useMutation(favoriteTicketMutationOptions())
}

export function useMarkTicketReadMutation() {
	return useMutation(markTicketReadMutationOptions())
}

export function useAddTicketAssigneeMutation() {
	return useMutation(addTicketAssigneeMutationOptions())
}

export function useRemoveTicketAssigneeMutation() {
	return useMutation(removeTicketAssigneeMutationOptions())
}

export function useAddTicketLabelMutation() {
	return useMutation(addTicketLabelMutationOptions())
}

export function useRemoveTicketLabelMutation() {
	return useMutation(removeTicketLabelMutationOptions())
}

export function useCreateTicketRelationMutation() {
	return useMutation(createTicketRelationMutationOptions())
}

export function useDeleteTicketRelationMutation() {
	return useMutation(deleteTicketRelationMutationOptions())
}

export function useUpdateTicketPositionMutation() {
	return useMutation(updateTicketPositionMutationOptions())
}

export function useMoveTicketMutation() {
	return useMutation(moveTicketMutationOptions())
}
