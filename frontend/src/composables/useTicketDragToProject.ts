import {useI18n} from 'vue-i18n'

import type {TicketResponse} from '@/client/queries/tickets'
import {useUpdateTicketMutation} from '@/client/queries/ticketMutations'
import {useTicketDragState} from '@/composables/useTicketDragState'
import {useProjects} from '@/composables/useProjects'
import {success} from '@/message'

/**
 * Finds a project ID from elements at a given mouse position.
 * Searches through elements under the mouse and their parents for data-project-id attribute.
 */
function findProjectIdAtPosition(mouseX: number, mouseY: number): number | null {
	// Validate coordinates are finite numbers (required by elementsFromPoint)
	// This prevents errors on Firefox mobile where touch events may provide invalid coordinates
	if (!Number.isFinite(mouseX) || !Number.isFinite(mouseY)) {
		return null
	}

	const elementsUnderMouse = document.elementsFromPoint(mouseX, mouseY)

	for (const el of elementsUnderMouse) {
		if (!(el instanceof HTMLElement)) {
			continue
		}

		const withProjectId =
			el.dataset?.projectId != null
				? el
				: el.closest('[data-project-id]') as HTMLElement | null

		const projectId = withProjectId?.dataset.projectId
		if (projectId) {
			const parsed = parseInt(projectId, 10)
			if (!Number.isNaN(parsed)) {
				return parsed
			}
		}
	}

	return null
}

export interface TicketDragToProjectResult {
	moved: boolean
	targetProjectId: number | null
}

/**
 * Composable for handling ticket drag-and-drop to sidebar projects.
 *
 * Provides functionality to:
 * - Detect when a ticket is dropped over a sidebar project
 * - Move the ticket to the target project
 * - Show success/error notifications
 *
 * @returns Functions for handling drag start and checking for project drops
 */
export function useTicketDragToProject() {
	const {t} = useI18n({useScope: 'global'})
	const {draggedTicket, setDraggedTicket} = useTicketDragState()
	const updateTicket = useUpdateTicketMutation()
	const projectList = useProjects()

	/**
	 * Attempts to move a dragged ticket to a project at the given mouse position.
	 * Should be called in the drag end handler.
	 *
	 * @param e - The drag event with originalEvent containing mouse coordinates
	 * @param onSuccess - Optional callback called after successful move (e.g., to update local state)
	 * @returns Result indicating if ticket was moved and to which project
	 */
	async function handleTicketDropToProject(
		e: { originalEvent?: MouseEvent },
		onSuccess?: (ticket: TicketResponse, targetProjectId: number) => void,
	): Promise<TicketDragToProjectResult> {
		const dragged = draggedTicket.value

		if (!dragged || !e.originalEvent) {
			setDraggedTicket(null)
			return {moved: false, targetProjectId: null}
		}

		const mouseX = e.originalEvent.clientX
		const mouseY = e.originalEvent.clientY
		const targetProjectId = findProjectIdAtPosition(mouseX, mouseY)

		if (!targetProjectId || targetProjectId <= 0 || targetProjectId === dragged.project_id) {
			setDraggedTicket(null)
			return {moved: false, targetProjectId}
		}

		const targetProject = projectList.projects[targetProjectId]

		try {
			await updateTicket.mutateAsync({
				...dragged,
				id: dragged.id!,
				project_id: targetProjectId,
			})

			if (onSuccess) {
				onSuccess(dragged, targetProjectId)
			}

			success({message: t('ticket.movedToProject', {project: targetProject?.title || t('project.title')})})

			return {moved: true, targetProjectId}
		} catch {
			return {moved: false, targetProjectId}
		} finally {
			// Always clears drag state - callers should not clear again
			setDraggedTicket(null)
		}
	}

	return {
		handleTicketDropToProject,
	}
}
