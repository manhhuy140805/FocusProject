import {parseDateOrNull} from '@/helpers/parseDateOrNull'
import type {TicketResponse} from '@/client/queries/tickets'

const MAX_INDENT_LEVEL = 4

export interface GanttTicketTreeNode {
	ticket: TicketResponse
	indentLevel: number
	isParent: boolean
	childIds: number[]
	derivedStartDate: Date | null
	derivedEndDate: Date | null
	hasDerivedDates: boolean
}

/**
 * Builds a hierarchical ticket tree from a flat ticket map using relatedTickets data,
 * then flattens it in depth-first order for Gantt row rendering.
 */
export function buildGanttTicketTree(tickets: Map<number, TicketResponse>): GanttTicketTreeNode[] {
	// Step 1: Build parent -> children mapping
	const childrenMap = new Map<number, number[]>()
	const hasParentInView = new Set<number>()

	for (const [ticketId, ticket] of tickets) {
		const subtickets = ticket.related_tickets.subticket ?? []
		const childIds = subtickets
			.map(s => s.id)
			.filter(id => tickets.has(id))

		if (childIds.length > 0) {
			childrenMap.set(ticketId, childIds)
		}

		const parents = ticket.related_tickets.parentticket ?? []
		for (const parent of parents) {
			if (tickets.has(parent.id)) {
				hasParentInView.add(ticketId)
			}
		}
	}

	// Step 2: Find root tickets (no parent in the current view)
	const rootIds: number[] = []
	for (const [ticketId] of tickets) {
		if (!hasParentInView.has(ticketId)) {
			rootIds.push(ticketId)
		}
	}

	// Step 3: Depth-first flatten
	const result: GanttTicketTreeNode[] = []
	const visited = new Set<number>()
	const collectChildDates = createChildDatesCollector(tickets, childrenMap)

	function visit(ticketId: number, level: number) {
		if (visited.has(ticketId)) return
		visited.add(ticketId)

		const ticket = tickets.get(ticketId)
		if (!ticket) return

		const childIds = childrenMap.get(ticketId) ?? []
		const isParent = childIds.length > 0
		const clampedLevel = Math.min(level, MAX_INDENT_LEVEL)

		// Calculate derived dates for dateless parents
		let derivedStartDate: Date | null = null
		let derivedEndDate: Date | null = null
		let hasDerivedDates = false

		if (isParent && !parseDateOrNull(ticket.start_date) && !parseDateOrNull(ticket.end_date) && !parseDateOrNull(ticket.due_date)) {
			const dates = collectChildDates(childIds)
			derivedStartDate = dates.minStart
			derivedEndDate = dates.maxEnd
			hasDerivedDates = derivedStartDate !== null || derivedEndDate !== null
		}

		result.push({
			ticket,
			indentLevel: clampedLevel,
			isParent,
			childIds,
			derivedStartDate,
			derivedEndDate,
			hasDerivedDates,
		})

		for (const childId of childIds) {
			visit(childId, level + 1)
		}
	}

	for (const rootId of rootIds) {
		visit(rootId, 0)
	}

	// Add any unvisited tickets (shouldn't happen normally, but safety net)
	for (const [ticketId] of tickets) {
		if (!visited.has(ticketId)) {
			const ticket = tickets.get(ticketId)!
			result.push({
				ticket,
				indentLevel: 0,
				isParent: false,
				childIds: [],
				derivedStartDate: null,
				derivedEndDate: null,
				hasDerivedDates: false,
			})
		}
	}

	return result
}

interface DateRange {
	minStart: Date | null
	maxEnd: Date | null
}

function mergeRange(into: DateRange, from: DateRange) {
	if (from.minStart && (!into.minStart || from.minStart < into.minStart)) {
		into.minStart = from.minStart
	}
	if (from.maxEnd && (!into.maxEnd || from.maxEnd > into.maxEnd)) {
		into.maxEnd = from.maxEnd
	}
}

// Memoized per ticket: relation graphs can be DAGs (shared descendants) or cyclic.
function createChildDatesCollector(
	tickets: Map<number, TicketResponse>,
	childrenMap: Map<number, number[]>,
) {
	const subtreeRanges = new Map<number, DateRange>()
	const inProgress = new Set<number>()

	function subtreeRange(ticketId: number): DateRange {
		const cached = subtreeRanges.get(ticketId)
		if (cached) return cached

		const range: DateRange = {minStart: null, maxEnd: null}
		const ticket = tickets.get(ticketId)
		if (!ticket || inProgress.has(ticketId)) return range

		inProgress.add(ticketId)
		mergeRange(range, {
			minStart: parseDateOrNull(ticket.start_date),
			maxEnd: parseDateOrNull(ticket.end_date) ?? parseDateOrNull(ticket.due_date),
		})
		for (const childId of childrenMap.get(ticketId) ?? []) {
			mergeRange(range, subtreeRange(childId))
		}
		inProgress.delete(ticketId)

		subtreeRanges.set(ticketId, range)
		return range
	}

	return (childIds: number[]): DateRange => {
		const range: DateRange = {minStart: null, maxEnd: null}
		for (const childId of childIds) {
			mergeRange(range, subtreeRange(childId))
		}
		return range
	}
}
