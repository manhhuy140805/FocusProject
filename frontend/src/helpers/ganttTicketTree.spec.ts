import {describe, expect, it} from 'vitest'
import {buildGanttTicketTree} from './ganttTicketTree'
import type {Ticket as ITicket} from '@/client/generated'
import {normalizeTicket, type TicketResponse} from '@/client/queries/tickets'

function makeTicket(id: number, overrides: Partial<ITicket> = {}): TicketResponse {
	return normalizeTicket({
		id,
		title: `Ticket ${id}`,
		start_date: new Date('2026-03-01').toISOString(),
		end_date: new Date('2026-03-10').toISOString(),
		due_date: undefined,
		done: false,
		related_tickets: {},
		...overrides,
	})
}

describe('buildGanttTicketTree', () => {
	it('returns flat list when no relations exist', () => {
		const tickets = new Map<number, TicketResponse>([
			[1, makeTicket(1)],
			[2, makeTicket(2)],
		])

		const result = buildGanttTicketTree(tickets)

		expect(result).toHaveLength(2)
		expect(result[0].ticket.id).toBe(1)
		expect(result[0].indentLevel).toBe(0)
		expect(result[0].isParent).toBe(false)
		expect(result[1].ticket.id).toBe(2)
		expect(result[1].indentLevel).toBe(0)
	})

	it('nests subtickets under parents in depth-first order', () => {
		const child1 = makeTicket(2, {
			related_tickets: {parentticket: [makeTicket(1)]},
		})
		const child2 = makeTicket(3, {
			related_tickets: {parentticket: [makeTicket(1)]},
		})
		const parent = makeTicket(1, {
			related_tickets: {subticket: [makeTicket(2), makeTicket(3)]},
		})

		const tickets = new Map<number, TicketResponse>([
			[1, parent],
			[2, child1],
			[3, child2],
		])

		const result = buildGanttTicketTree(tickets)

		expect(result).toHaveLength(3)
		expect(result[0].ticket.id).toBe(1)
		expect(result[0].indentLevel).toBe(0)
		expect(result[0].isParent).toBe(true)
		expect(result[0].childIds).toEqual([2, 3])
		expect(result[1].ticket.id).toBe(2)
		expect(result[1].indentLevel).toBe(1)
		expect(result[2].ticket.id).toBe(3)
		expect(result[2].indentLevel).toBe(1)
	})

	it('handles multi-level nesting', () => {
		const grandchild = makeTicket(3, {
			related_tickets: {parentticket: [makeTicket(2)]},
		})
		const child = makeTicket(2, {
			related_tickets: {
				parentticket: [makeTicket(1)],
				subticket: [makeTicket(3)],
			},
		})
		const parent = makeTicket(1, {
			related_tickets: {subticket: [makeTicket(2)]},
		})

		const tickets = new Map<number, TicketResponse>([
			[1, parent],
			[2, child],
			[3, grandchild],
		])

		const result = buildGanttTicketTree(tickets)

		expect(result).toHaveLength(3)
		expect(result[0].indentLevel).toBe(0) // parent
		expect(result[1].indentLevel).toBe(1) // child
		expect(result[1].isParent).toBe(true)
		expect(result[2].indentLevel).toBe(2) // grandchild
	})

	it('caps indent level at max depth', () => {
		// Build a chain: 1 -> 2 -> 3 -> 4 -> 5 -> 6
		const tickets = new Map<number, TicketResponse>()
		for (let i = 1; i <= 6; i++) {
			const related_tickets: ITicket['related_tickets'] = {}
			if (i > 1) related_tickets.parentticket = [makeTicket(i - 1)]
			if (i < 6) related_tickets.subticket = [makeTicket(i + 1)]
			tickets.set(i, makeTicket(i, {related_tickets}))
		}

		const result = buildGanttTicketTree(tickets)

		expect(result[4].indentLevel).toBe(4) // level 4 (0-indexed)
		expect(result[5].indentLevel).toBe(4) // capped at 4
	})

	it('calculates derived dates for dateless parents from children', () => {
		const child1 = makeTicket(2, {
			start_date: new Date('2026-03-05').toISOString(),
			end_date: new Date('2026-03-10').toISOString(),
			related_tickets: {parentticket: [makeTicket(1)]},
		})
		const child2 = makeTicket(3, {
			start_date: new Date('2026-03-01').toISOString(),
			end_date: new Date('2026-03-15').toISOString(),
			related_tickets: {parentticket: [makeTicket(1)]},
		})
		const parent = makeTicket(1, {
			start_date: undefined,
			end_date: undefined,
			due_date: undefined,
			related_tickets: {subticket: [makeTicket(2), makeTicket(3)]},
		})

		const tickets = new Map<number, TicketResponse>([
			[1, parent],
			[2, child1],
			[3, child2],
		])

		const result = buildGanttTicketTree(tickets)

		expect(result[0].derivedStartDate?.toISOString()).toContain('2026-03-01')
		expect(result[0].derivedEndDate?.toISOString()).toContain('2026-03-15')
		expect(result[0].hasDerivedDates).toBe(true)
	})

	it('derives dates for diamond-shaped relation graphs in linear time', () => {
		// Every node links to both nodes of the next layer: 2^30 paths without memoization.
		const layers = 30
		const id = (layer: number, i: number) => layer * 2 + i + 1
		const tickets = new Map<number, TicketResponse>()
		tickets.set(0, makeTicket(0, {
			start_date: undefined,
			end_date: undefined,
			related_tickets: {subticket: [makeTicket(id(0, 0)), makeTicket(id(0, 1))]},
		}))
		for (let layer = 0; layer < layers; layer++) {
			for (let i = 0; i < 2; i++) {
				const isLast = layer === layers - 1
				const parents = layer === 0
					? [makeTicket(0)]
					: [makeTicket(id(layer - 1, 0)), makeTicket(id(layer - 1, 1))]
				tickets.set(id(layer, i), makeTicket(id(layer, i), {
					start_date: isLast ? new Date(`2026-03-0${i + 1}`).toISOString() : undefined,
					end_date: isLast ? new Date(`2026-03-1${i + 1}`).toISOString() : undefined,
					related_tickets: {
						parentticket: parents,
						subticket: isLast ? [] : [makeTicket(id(layer + 1, 0)), makeTicket(id(layer + 1, 1))],
					},
				}))
			}
		}

		const start = performance.now()
		const result = buildGanttTicketTree(tickets)
		expect(performance.now() - start).toBeLessThan(1000)

		expect(result).toHaveLength(tickets.size)
		expect(result[0].derivedStartDate?.toISOString()).toContain('2026-03-01')
		expect(result[0].derivedEndDate?.toISOString()).toContain('2026-03-12')
	})

	it('does not loop forever on cyclic subticket relations', () => {
		const tickets = new Map<number, TicketResponse>([
			[1, makeTicket(1, {
				start_date: undefined,
				end_date: undefined,
				related_tickets: {subticket: [makeTicket(2)]},
			})],
			[2, makeTicket(2, {
				start_date: undefined,
				end_date: undefined,
				related_tickets: {parentticket: [makeTicket(1), makeTicket(3)], subticket: [makeTicket(3)]},
			})],
			[3, makeTicket(3, {
				start_date: new Date('2026-03-05').toISOString(),
				end_date: new Date('2026-03-20').toISOString(),
				related_tickets: {parentticket: [makeTicket(2)], subticket: [makeTicket(2)]},
			})],
		])

		const result = buildGanttTicketTree(tickets)

		expect(result).toHaveLength(3)
		expect(result[0].derivedStartDate?.toISOString()).toContain('2026-03-05')
		expect(result[0].derivedEndDate?.toISOString()).toContain('2026-03-20')
	})
})
