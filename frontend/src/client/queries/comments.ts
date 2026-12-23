import {
	queryOptions,
	useMutation,
	type Query,
	type QueryClient,
	type QueryKey,
} from '@tanstack/vue-query'
import {
	ticketCommentsCreate,
	ticketCommentsDelete,
	ticketCommentsList,
	ticketCommentsUpdate,
} from '@/client/generated'
import type {
	TicketComment,
	TicketCommentsListData,
} from '@/client/generated'
import {contextMutationOptions} from './contextMutation'
import {
	invalidateTicketMembership,
	mapTicketEverywhere,
} from './ticketCache'
import {
	toPaginated,
	totalPagesFor,
	type Paginated,
} from './pagination'
import {i18n} from '@/i18n'

export type CommentOrder = NonNullable<NonNullable<TicketCommentsListData['query']>['order_by']>
export type CommentResponse = Omit<TicketComment, 'id' | 'comment' | 'reactions'> & {
	id: number,
	comment: string,
	reactions: Record<string, NonNullable<NonNullable<TicketComment['reactions']>[string]>>,
}
export type CommentPage = Paginated<CommentResponse>
export const commentKeys = {
	all: ['comments'] as const,
	ticket: (ticketId: number) => ['comments', ticketId] as const,
	page: (ticketId: number, order: CommentOrder, page: number) => ['comments', ticketId, order, page] as const,
	orderOf: (key: QueryKey): CommentOrder | undefined => key[0] === 'comments'
		? key[2] as CommentOrder
		: undefined,
}

export function normalizeComment(comment: TicketComment): CommentResponse {
	return {
		...comment,
		id: comment.id ?? 0,
		comment: comment.comment ?? '',
		reactions: Object.fromEntries(Object.entries(comment.reactions ?? {}).map(([value, users]) => [value, users ?? []])),
	}
}

export function commentsQuery(ticketId: number, order: CommentOrder, page: number) {
	return queryOptions<CommentPage, Error, CommentPage, ReturnType<typeof commentKeys.page>>({
		queryKey: commentKeys.page(ticketId, order, page),
		enabled: ticketId > 0,
		queryFn: async ({signal}): Promise<CommentPage> => {
			const {data} = await ticketCommentsList({
				path: {ticket: ticketId},
				query: {
					order_by: order,
					page,
				},
				signal,
			})
			return toPaginated({
				...data,
				items: data.items?.map(normalizeComment),
			}, page)
		},
		// Not keepPreviousData: it would show the previous ticket's comments.
		placeholderData: (
			previousData: CommentPage | undefined,
			previousQuery: Query<CommentPage, Error, CommentPage, ReturnType<typeof commentKeys.page>> | undefined,
		) => {
			if (!previousQuery) return undefined
			const [, previousTicketId] = previousQuery.queryKey
			return previousTicketId === ticketId ? previousData : undefined
		},
	})
}

export function mapCommentEverywhere(
	client: QueryClient,
	ticketId: number,
	id: number,
	update: (comment: CommentResponse) => CommentResponse,
) {
	client.setQueriesData<CommentPage>({queryKey: commentKeys.ticket(ticketId)}, current => current && ({
		...current,
		items: current.items.map(comment => comment.id === id ? update(comment) : comment),
	}))
}

function settle(client: QueryClient, ticketId: number) {
	return Promise.all([
		client.invalidateQueries({queryKey: commentKeys.ticket(ticketId)}),
		invalidateTicketMembership(client, ticketId),
	])
}

export function createCommentMutationOptions() {
	return contextMutationOptions({
		mutationFn: async ({ticketId, comment}: {
			ticketId: number,
			comment: string,
		}) =>
			(await ticketCommentsCreate({
				path: {ticket: ticketId},
				body: {comment},
			})).data,
		onSuccess: (comment, {ticketId}, client) => {
			for (const [key, current] of client.getQueriesData<CommentPage>({queryKey: commentKeys.ticket(ticketId)})) {
				if (!current) continue
				const total = current.total + 1
				const total_pages = totalPagesFor(current, total)
				const order = commentKeys.orderOf(key)
				let items = current.items
				if (order === 'desc' && current.page === 1) {
					items = [normalizeComment(comment), ...items].slice(0, current.per_page)
				} else if (order === 'asc' && current.page === total_pages) {
					items = [...items, normalizeComment(comment)]
				}
				client.setQueryData(key, {
					...current,
					total,
					total_pages,
					items,
				})
			}
			mapTicketEverywhere(client, ticketId, ticket => ({
				...ticket,
				comment_count: ticket.comment_count === undefined ? undefined : ticket.comment_count + 1,
			}))
		},
		onSettled: ({ticketId}, client) => Promise.all([
			client.invalidateQueries({
				queryKey: commentKeys.ticket(ticketId),
				refetchType: 'none',
			}),
			invalidateTicketMembership(client, ticketId),
		]),
		successMessage: () => i18n.global.t('ticket.comment.addedSuccess'),
	})
}

export function updateCommentMutationOptions() {
	return contextMutationOptions({
		mutationFn: async ({ticketId, id, comment}: {
			ticketId: number,
			id: number,
			comment: string,
		}) =>
			(await ticketCommentsUpdate({
				path: {
					ticket: ticketId,
					commentid: id,
				},
				body: {comment},
			})).data,
		onSuccess: (updated, {ticketId, id}, client) => {
			// The v2 update handler echoes the request body: only the text is real.
			mapCommentEverywhere(client, ticketId, id, comment => normalizeComment({
				...comment,
				comment: updated.comment ?? comment.comment,
			}))
		},
		onSettled: ({ticketId}, client) => client.invalidateQueries({queryKey: commentKeys.ticket(ticketId)}),
	})
}

export function deleteCommentMutationOptions() {
	return contextMutationOptions({
		mutationFn: async ({ticketId, id}: {
			ticketId: number,
			id: number,
		}) =>
			(await ticketCommentsDelete({path: {
				ticket: ticketId,
				commentid: id,
			}})).data,
		onSuccess: (_data, {ticketId, id}, client) => {
			client.setQueriesData<CommentPage>({queryKey: commentKeys.ticket(ticketId)}, current => {
				if (!current) return current
				const total = Math.max(0, current.total - 1)
				return {
					...current,
					items: current.items.filter(c => c.id !== id),
					total,
					total_pages: totalPagesFor(current, total),
				}
			})
			mapTicketEverywhere(client, ticketId, ticket => ({
				...ticket,
				comment_count: ticket.comment_count === undefined ? undefined : Math.max(0, ticket.comment_count - 1),
			}))
		},
		onSettled: ({ticketId}, client) => settle(client, ticketId),
		successMessage: () => i18n.global.t('ticket.comment.deleteSuccess'),
	})
}

export function useCreateCommentMutation() {
	return useMutation(createCommentMutationOptions())
}

export function useUpdateCommentMutation() {
	return useMutation(updateCommentMutationOptions())
}

export function useDeleteCommentMutation() {
	return useMutation(deleteCommentMutationOptions())
}
