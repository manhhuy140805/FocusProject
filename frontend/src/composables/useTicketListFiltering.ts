import type {TicketResponse} from '@/client/queries/tickets'

/**
 * Determines if a ticket should be displayed in the List view.
 *
 * Subtickets are hidden only when their parent ticket is also in the current view
 * (they are rendered nested under it instead). Cross-project subtickets and
 * subtickets whose parent is not part of the result set stay visible.
 *
 * @param ticket - The ticket to check
 * @param allTicketsInView - All tickets currently visible in the view
 * @returns true if the ticket should be shown, false if it should be hidden
 */
export function shouldShowTicketInListView(
	ticket: TicketResponse,
	allTicketsInView: TicketResponse[],
): boolean {
	// If ticket has no parent, always show it
	const parentTicketsCount = ticket.related_tickets.parentticket?.length ?? 0
	if (parentTicketsCount === 0) {
		return true
	}

	// Ticket has parent(s) - only hide if parent is in the same view
	const parentTickets = ticket.related_tickets.parentticket ?? []
	const parentIds = parentTickets.map(p => p.id)
	const hasParentInView = allTicketsInView.some(t => parentIds.includes(t.id))

	// Show ticket if parent is NOT in the current view (cross-project subticket)
	return !hasParentInView
}
