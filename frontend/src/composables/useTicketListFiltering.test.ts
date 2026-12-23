import {describe, it, expect} from 'vitest'
import {shouldShowTicketInListView} from './useTicketListFiltering'
import {normalizeTicket} from '@/client/queries/tickets'

describe('shouldShowTicketInListView', () => {
	it('should hide subtickets when parent is in the same project', () => {
		const parentTicket = normalizeTicket({
			id: 1,
			title: 'Parent Ticket',
			project_id: 100,
			related_tickets: {},
		})

		const subticket = normalizeTicket({
			id: 2,
			title: 'Subticket',
			project_id: 100,
			related_tickets: {
				parentticket: [{
					id: 1,
					title: 'Parent Ticket',
					project_id: 100,
				}],
			},
		})

		const allTickets = [parentTicket, subticket]

		expect(shouldShowTicketInListView(parentTicket, allTickets)).toBe(true)
		expect(shouldShowTicketInListView(subticket, allTickets)).toBe(false)
	})

	it('should show subtickets when parent is in a different project', () => {
		const parentTicket = normalizeTicket({
			id: 1,
			title: 'Parent Ticket in Project A',
			project_id: 100,
		})

		const subticket = normalizeTicket({
			id: 2,
			title: 'Subticket in Project B',
			project_id: 200,
			related_tickets: {
				parentticket: [{
					id: 1,
					title: 'Parent Ticket in Project A',
					project_id: 100,
				}],
			},
		})

		// In Project B's view, we only see the subticket
		const ticketsInProjectB = [subticket]

		expect(shouldShowTicketInListView(subticket, ticketsInProjectB)).toBe(true)
	})

	it.each([
		['no related tickets', {}],
		['undefined related tickets', undefined],
		['an empty parentticket array', {parentticket: []}],
	])('should show a ticket with %s', (_case, related_tickets) => {
		const ticket = normalizeTicket({
			id: 1,
			title: 'Regular Ticket',
			project_id: 100,
			related_tickets,
		})

		expect(shouldShowTicketInListView(ticket, [ticket])).toBe(true)
	})

	it('should handle multiple levels of nesting within same project', () => {
		const grandparent = normalizeTicket({
			id: 1,
			title: 'Grandparent',
			project_id: 100,
			related_tickets: {},
		})

		const parent = normalizeTicket({
			id: 2,
			title: 'Parent',
			project_id: 100,
			related_tickets: {
				parentticket: [{id: 1, title: 'Grandparent', project_id: 100}],
			},
		})

		const child = normalizeTicket({
			id: 3,
			title: 'Child',
			project_id: 100,
			related_tickets: {
				parentticket: [{id: 2, title: 'Parent', project_id: 100}],
			},
		})

		const allTickets = [grandparent, parent, child]

		expect(shouldShowTicketInListView(grandparent, allTickets)).toBe(true)
		expect(shouldShowTicketInListView(parent, allTickets)).toBe(false)
		expect(shouldShowTicketInListView(child, allTickets)).toBe(false)
	})

	it('should show ticket if it has multiple parents and none are in view', () => {
		const subticket = normalizeTicket({
			id: 3,
			title: 'Subticket with multiple parents',
			project_id: 300,
			related_tickets: {
				parentticket: [
					{id: 1, title: 'Parent 1', project_id: 100},
					{id: 2, title: 'Parent 2', project_id: 200},
				],
			},
		})

		// In Project 300's view, neither parent is present
		const ticketsInProject300 = [subticket]

		expect(shouldShowTicketInListView(subticket, ticketsInProject300)).toBe(true)
	})

	it('should hide ticket if it has multiple parents and at least one is in view', () => {
		const parent1 = normalizeTicket({
			id: 1,
			title: 'Parent 1',
			project_id: 100,
		})

		const parent2 = normalizeTicket({
			id: 2,
			title: 'Parent 2',
			project_id: 100,
		})

		const subticket = normalizeTicket({
			id: 3,
			title: 'Subticket with multiple parents',
			project_id: 100,
			related_tickets: {
				parentticket: [
					{id: 1, title: 'Parent 1', project_id: 100},
					{id: 2, title: 'Parent 2', project_id: 100},
				],
			},
		})

		const allTickets = [parent1, parent2, subticket]

		expect(shouldShowTicketInListView(subticket, allTickets)).toBe(false)
	})

})
