import {
	keepPreviousData,
	queryOptions,
	useMutation,
	type QueryClient,
} from '@tanstack/vue-query'
import {
	projectsDelete,
	projectsDeletePermanently,
	projectsRestore,
	projectsTrashCount,
	projectsTrashEmpty,
	projectsTrashList,
	ticketsDeletePermanently,
	ticketsRestore,
	ticketsTrashCount,
	ticketsTrashEmpty,
	ticketsTrashList,
	type TrashCount,
	type TrashedSubProject,
} from '@/client/generated'
import {contextMutationOptions} from './contextMutation'
import {removeFromPages, toPaginated, type Paginated} from './pagination'
import {
	normalizeTicket,
	ticketKeys,
	ticketQuery,
	type TicketResponse,
} from './tickets'
import {insertTicketIntoBoards, invalidateTicketMembership} from './ticketCache'
import {timeEntryKeys} from './timeEntries'
import {
	normalizeProject,
	projectKeys,
	removeProjectSubtree,
	toastError,
	type ProjectResponse,
} from './projects'
import {i18n} from '@/i18n'
import {removeProjectFromHistory} from '@/modules/projectHistory'

export {
	projectInTrashFromError,
	ticketInTrashFromError,
	type ProjectInTrash,
	type TicketInTrash,
} from './trashErrors'

export const trashKeys = {
	all: ['trash'] as const,
	tickets: ['trash', 'tickets'] as const,
	ticketList: (page: number) => ['trash', 'tickets', page] as const,
	projects: ['trash', 'projects'] as const,
	projectList: (page: number) => ['trash', 'projects', page] as const,
	// Not below tickets/projects: removeFromPages expects pages there
	ticketCount: ['trash', 'count', 'tickets'] as const,
	projectCount: ['trash', 'count', 'projects'] as const,
}

export type EmptyTrashInput = {
	includeOthers: boolean
}

export function ticketTrashCountQuery() {
	return queryOptions({
		queryKey: trashKeys.ticketCount,
		queryFn: async ({signal}): Promise<TrashCount> => (await ticketsTrashCount({signal})).data,
		staleTime: 0,
	})
}

export function projectTrashCountQuery() {
	return queryOptions({
		queryKey: trashKeys.projectCount,
		queryFn: async ({signal}): Promise<TrashCount> => (await projectsTrashCount({signal})).data,
		staleTime: 0,
	})
}

// Matches the server's hard-coded retention.
export const TRASH_RETENTION_DAYS = 30

export type TrashedTicketResponse = TicketResponse & {
	can_delete_permanently: boolean
}
export type TrashedTicketPage = Paginated<TrashedTicketResponse>
export type TrashedProjectResponse = ProjectResponse & {
	trashed_sub_projects: TrashedSubProject[]
}
export type TrashedProjectPage = Paginated<TrashedProjectResponse>

export function trashDaysLeft(deletedAt: string | Date, now = new Date()): number {
	const purgeAt = new Date(deletedAt).getTime() + TRASH_RETENTION_DAYS * 24 * 60 * 60 * 1000
	return Math.max(0, Math.ceil((purgeAt - now.getTime()) / (24 * 60 * 60 * 1000)))
}

export function trashedTicketsQuery(page: number) {
	return queryOptions({
		queryKey: trashKeys.ticketList(page),
		queryFn: async ({signal}): Promise<TrashedTicketPage> => {
			const {data} = await ticketsTrashList({query: {page}, signal})
			const paginated = toPaginated(data, page)
			return {
				...paginated,
				items: paginated.items.map(ticket => ({
					...normalizeTicket(ticket),
					can_delete_permanently: ticket.can_delete_permanently ?? false,
				})),
			}
		},
		placeholderData: keepPreviousData,
		staleTime: 0,
	})
}

// Deleting or restoring a ticket stops timers and flips in_trash on its time entries.
function invalidateTrash(client: QueryClient) {
	return Promise.all([
		client.invalidateQueries({queryKey: trashKeys.all}),
		client.invalidateQueries({queryKey: timeEntryKeys.all}),
	])
}

export function invalidateAfterTrashChange(client: QueryClient, ticketId?: number) {
	return Promise.all([
		invalidateTrash(client),
		invalidateTicketMembership(client, ticketId, 'active'),
	])
}

function removeTrashedTicket(client: QueryClient, id: number) {
	removeFromPages<TicketResponse>(client, trashKeys.tickets, ticket => ticket.id === id)
}

export function restoreTicketMutationOptions() {
	return contextMutationOptions({
		mutationFn: async (id: number, {client}) => {
			const {data} = await ticketsRestore({path: {ticket: id}})
			// The restore response lacks labels, assignees and the identifier the card shows.
			try {
				return await client.fetchQuery({
					...ticketQuery(id),
					staleTime: 0,
				})
			} catch {
				return normalizeTicket(data)
			}
		},
		onSuccess: (restored, id, client) => {
			removeTrashedTicket(client, id)
			// The server places restored tickets on top of every view so they show up
			// on the first fetched page; the cached board is patched the same way.
			insertTicketIntoBoards(client, restored, {placeAtTop: true})
		},
		onSettled: (id, client) => invalidateAfterTrashChange(client, id),
		successMessage: () => i18n.global.t('trash.restoreSuccess'),
	})
}

export function deleteTicketPermanentlyMutationOptions() {
	return contextMutationOptions({
		mutationFn: async (id: number) => { await ticketsDeletePermanently({path: {ticket: id}}) },
		onSuccess: (_data, id, client) => removeTrashedTicket(client, id),
		onSettled: (_id, client) => invalidateTrash(client),
		successMessage: () => i18n.global.t('trash.deleteForeverSuccess'),
	})
}

export function emptyTicketTrashMutationOptions() {
	return contextMutationOptions({
		mutationFn: async ({includeOthers}: EmptyTrashInput) => {
			await ticketsTrashEmpty({query: {include_others: includeOthers}})
		},
		onSettled: (_input, client) => invalidateTrash(client),
		successMessage: () => i18n.global.t('trash.emptySuccess'),
	})
}

export function useRestoreTicketMutation() {
	return useMutation(restoreTicketMutationOptions())
}

export function useDeleteTicketPermanentlyMutation() {
	return useMutation(deleteTicketPermanentlyMutationOptions())
}

export function useEmptyTicketTrashMutation() {
	return useMutation(emptyTicketTrashMutationOptions())
}

// The API lists them shallowest first; show each below its parent instead.
function orderTrashedSubProjects(projectId: number, subProjects: TrashedSubProject[]): TrashedSubProject[] {
	const children = new Map<number, TrashedSubProject[]>()
	for (const sub of subProjects) {
		const siblings = children.get(sub.parent_project_id ?? 0) ?? []
		siblings.push(sub)
		children.set(sub.parent_project_id ?? 0, siblings)
	}
	const ordered: TrashedSubProject[] = []
	const visit = (parentId: number) => {
		for (const sub of children.get(parentId) ?? []) {
			ordered.push(sub)
			visit(sub.id ?? 0)
		}
	}
	visit(projectId)
	return ordered
}

export function trashedProjectsQuery(page: number) {
	return queryOptions({
		queryKey: trashKeys.projectList(page),
		queryFn: async ({signal}): Promise<TrashedProjectPage> => {
			const {data} = await projectsTrashList({query: {page}, signal})
			const paginated = toPaginated(data, page)
			return {
				...paginated,
				items: paginated.items.map(raw => {
					const project = normalizeProject(raw)
					return {
						...project,
						trashed_sub_projects: orderTrashedSubProjects(project.id, raw.trashed_sub_projects ?? []),
					}
				}),
			}
		},
		placeholderData: keepPreviousData,
		staleTime: 0,
	})
}

// A project carries its tickets and their time entries with it.
function invalidateProjectTickets(client: QueryClient) {
	return Promise.all([
		client.invalidateQueries({queryKey: ticketKeys.details}),
		invalidateAfterTrashChange(client),
	])
}

function invalidateAfterProjectTrashChange(client: QueryClient) {
	return Promise.all([
		client.invalidateQueries({queryKey: projectKeys.all}),
		invalidateProjectTickets(client),
	])
}

export function deleteProjectMutationOptions() {
	return contextMutationOptions({
		mutationFn: async (id: number) => {
			await projectsDelete({path: {id}})
		},
		optimistic: {
			queryKeys: () => [projectKeys.list()],
			update: (id, client) => removeProjectSubtree(client, id),
		},
		onSuccess: (_data, id, client, ids) => {
			ids.forEach(projectId => client.removeQueries({queryKey: projectKeys.detail(projectId)}))
			removeProjectFromHistory({id})
		},
		onSettled: (_input, client) => Promise.all([
			client.invalidateQueries({queryKey: projectKeys.list(), refetchType: 'none'}),
			invalidateProjectTickets(client),
		]),
		// No successMessage: the view toasts with an undo action.
		toastError,
	})
}

export function restoreProjectMutationOptions() {
	return contextMutationOptions({
		mutationFn: async (id: number) => (await projectsRestore({path: {id}})).data,
		onSuccess: (_project, id, client) => removeFromPages<ProjectResponse>(
			client,
			trashKeys.projects,
			project => project.id === id,
		),
		onSettled: (_id, client) => invalidateAfterProjectTrashChange(client),
		successMessage: () => i18n.global.t('trash.restoreProjectSuccess'),
	})
}

export function deleteProjectPermanentlyMutationOptions() {
	return contextMutationOptions({
		mutationFn: async (id: number) => { await projectsDeletePermanently({path: {id}}) },
		onSuccess: (_data, id, client) => removeFromPages<ProjectResponse>(
			client,
			trashKeys.projects,
			project => project.id === id,
		),
		onSettled: (_id, client) => invalidateTrash(client),
		successMessage: () => i18n.global.t('trash.deleteProjectForeverSuccess'),
	})
}

export function emptyProjectTrashMutationOptions() {
	return contextMutationOptions({
		mutationFn: async ({includeOthers}: EmptyTrashInput) => {
			await projectsTrashEmpty({query: {include_others: includeOthers}})
		},
		onSettled: (_input, client) => invalidateTrash(client),
		successMessage: () => i18n.global.t('trash.emptySuccess'),
	})
}

export function useDeleteProjectMutation() {
	return useMutation(deleteProjectMutationOptions())
}

export function useRestoreProjectMutation() {
	return useMutation(restoreProjectMutationOptions())
}

export function useDeleteProjectPermanentlyMutation() {
	return useMutation(deleteProjectPermanentlyMutationOptions())
}

export function useEmptyProjectTrashMutation() {
	return useMutation(emptyProjectTrashMutationOptions())
}
