import {isRequestContextAbort} from '@/client/requestContext'
import {
	projectInTrashFromError,
	ticketInTrashFromError,
	type ProjectInTrash,
	type TicketInTrash,
} from '@/client/queries/trashErrors'

export type TicketLoadErrorAction =
	| {action: 'inTrash', inTrash: TicketInTrash}
	| {action: 'projectInTrash', inTrash: ProjectInTrash}
	| {action: 'ignore' | 'notFound' | 'report'}

export function ticketLoadErrorAction(cause: unknown): TicketLoadErrorAction {
	if (isRequestContextAbort(cause)) return {action: 'ignore'}
	const inTrash = ticketInTrashFromError(cause)
	if (inTrash) return {action: 'inTrash', inTrash}
	const projectInTrash = projectInTrashFromError(cause)
	if (projectInTrash) return {action: 'projectInTrash', inTrash: projectInTrash}
	if ([403, 404].includes((cause as {status?: number} | null)?.status ?? 0)) return {action: 'notFound'}
	return {action: 'report'}
}
