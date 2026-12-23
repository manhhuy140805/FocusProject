import {describe, expect, it} from 'vitest'
import {buildRelationArrows, type GanttBarPosition} from './ganttRelationArrows'
import type {Ticket as ITicket} from '@/client/generated'
import {normalizeTicket, type TicketResponse} from '@/client/queries/tickets'

function makeTicket(id: number, overrides: Partial<ITicket> = {}): TicketResponse {
	return normalizeTicket({
		id,
		title: `Ticket ${id}`,
		related_tickets: {},
		...overrides,
	})
}

describe('buildRelationArrows', () => {
	it('returns empty array when no dependency relations exist', () => {
		const tickets = new Map<number, TicketResponse>([
			[1, makeTicket(1)],
			[2, makeTicket(2)],
		])
		const positions = new Map<number, GanttBarPosition>([
			[1, {x: 0, y: 20, width: 100, rowIndex: 0}],
			[2, {x: 50, y: 60, width: 100, rowIndex: 1}],
		])

		const result = buildRelationArrows(tickets, positions, new Map())
		expect(result).toHaveLength(0)
	})

	it('creates arrow for blocking relation', () => {
		const tickets = new Map<number, TicketResponse>([
			[1, makeTicket(1, {related_tickets: {blocking: [makeTicket(2)]}})],
			[2, makeTicket(2, {related_tickets: {blocked: [makeTicket(1)]}})],
		])
		const positions = new Map<number, GanttBarPosition>([
			[1, {x: 0, y: 20, width: 100, rowIndex: 0}],
			[2, {x: 150, y: 60, width: 100, rowIndex: 1}],
		])

		const result = buildRelationArrows(tickets, positions, new Map())

		expect(result).toHaveLength(1)
		expect(result[0].fromTicketId).toBe(1)
		expect(result[0].toTicketId).toBe(2)
		expect(result[0].startX).toBe(100) // x + width
		expect(result[0].endX).toBe(150)   // target x
		expect(result[0].color).toBe('var(--danger)')
		expect(result[0].relationKind).toBe('blocking')
	})

	it('creates arrow for precedes relation', () => {
		const tickets = new Map<number, TicketResponse>([
			[1, makeTicket(1, {related_tickets: {precedes: [makeTicket(2)]}})],
			[2, makeTicket(2, {related_tickets: {follows: [makeTicket(1)]}})],
		])
		const positions = new Map<number, GanttBarPosition>([
			[1, {x: 0, y: 20, width: 100, rowIndex: 0}],
			[2, {x: 150, y: 60, width: 100, rowIndex: 1}],
		])

		const result = buildRelationArrows(tickets, positions, new Map())

		expect(result).toHaveLength(1)
		expect(result[0].relationKind).toBe('precedes')
		expect(result[0].color).toBe('var(--grey-500)')
	})

	it('skips arrows when target ticket is not visible', () => {
		const tickets = new Map<number, TicketResponse>([
			[1, makeTicket(1, {related_tickets: {blocking: [makeTicket(99)]}})],
		])
		const positions = new Map<number, GanttBarPosition>([
			[1, {x: 0, y: 20, width: 100, rowIndex: 0}],
		])

		const result = buildRelationArrows(tickets, positions, new Map())
		expect(result).toHaveLength(0)
	})

	it('re-routes arrows to parent when child is collapsed', () => {
		const tickets = new Map<number, TicketResponse>([
			[1, makeTicket(1, {related_tickets: {blocking: [makeTicket(3)]}})],
			[2, makeTicket(2)], // parent of ticket 3
			[3, makeTicket(3, {related_tickets: {blocked: [makeTicket(1)]}})],
		])
		const positions = new Map<number, GanttBarPosition>([
			[1, {x: 0, y: 20, width: 100, rowIndex: 0}],
			[2, {x: 50, y: 60, width: 200, rowIndex: 1}],
			// ticket 3 has no position (collapsed)
		])
		const hiddenToAncestor = new Map<number, number>([
			[3, 2],
		])

		const result = buildRelationArrows(tickets, positions, hiddenToAncestor)

		expect(result).toHaveLength(1)
		expect(result[0].toTicketId).toBe(2) // re-routed to parent
		expect(result[0].endX).toBe(50)    // parent's x
	})

	it('deduplicates bidirectional relations', () => {
		const tickets = new Map<number, TicketResponse>([
			[1, makeTicket(1, {related_tickets: {blocking: [makeTicket(2)]}})],
			[2, makeTicket(2, {related_tickets: {blocked: [makeTicket(1)]}})],
		])
		const positions = new Map<number, GanttBarPosition>([
			[1, {x: 0, y: 20, width: 100, rowIndex: 0}],
			[2, {x: 150, y: 60, width: 100, rowIndex: 1}],
		])

		const result = buildRelationArrows(tickets, positions, new Map())

		// Only one arrow, not two
		expect(result).toHaveLength(1)
	})
})

