import {describe, expect, it} from 'vitest'
import {mount} from '@vue/test-utils'
import {defineComponent} from 'vue'

import type {Ticket as ITicket} from '@/client/generated'
import TicketSubtickets from './TicketSubtickets.vue'

const RelatedTickets = defineComponent({
	name: 'RelatedTickets',
	props: {
		ticketId: {type: Number, default: 0},
		initialRelatedTickets: {type: Object, default: () => ({})},
		projectId: {type: Number, default: 0},
		editEnabled: {type: Boolean, default: false},
		showNoRelationsNotice: {type: Boolean, default: false},
		mode: {type: String, default: 'all'},
	},
	template: '<div class="related-tickets-stub" />',
})

function mountSubtickets(props: Record<string, unknown> = {}) {
	return mount(TicketSubtickets, {
		props: {
			ticketId: 7,
			projectId: 3,
			editEnabled: true,
			...props,
		},
		global: {
			stubs: {RelatedTickets},
		},
	})
}

describe('TicketSubtickets', () => {
	it('renders the subticket view of the relation list', () => {
		const related = {subticket: [{id: 10, title: 'Ship it', done: false}]} as ITicket['related_tickets']
		const wrapper = mountSubtickets({initialRelatedTickets: related})

		const relatedTickets = wrapper.findComponent(RelatedTickets)
		expect(relatedTickets.exists()).toBe(true)
		expect(relatedTickets.props()).toMatchObject({
			ticketId: 7,
			projectId: 3,
			editEnabled: true,
			mode: 'subtickets',
			initialRelatedTickets: related,
			showNoRelationsNotice: false,
		})
	})

	it('defaults to no relation payload and hides the empty notice', () => {
		const wrapper = mountSubtickets()
		const relatedTickets = wrapper.findComponent(RelatedTickets)

		expect(relatedTickets.props('initialRelatedTickets')).toEqual({})
		expect(relatedTickets.props('showNoRelationsNotice')).toBe(false)
	})
})
