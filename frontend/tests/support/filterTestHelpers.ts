import {TicketFactory} from '../factories/ticket'
import {TicketBucketFactory} from '../factories/ticket_buckets'

export async function createTicketsWithPriorities(buckets?: any[]) {
	const highPriorityTicket1 = (await TicketFactory.create(1, {
		id: 1,
		project_id: 1,
		priority: 4,
		title: 'High Priority Ticket 1',
	}, false))[0]

	const highPriorityTicket2 = (await TicketFactory.create(1, {
		id: 2,
		project_id: 1,
		priority: 4,
		title: 'High Priority Ticket 2',
	}, false))[0]

	const lowPriorityTicket1 = (await TicketFactory.create(1, {
		id: 3,
		project_id: 1,
		priority: 1,
		title: 'Low Priority Ticket 1',
	}, false))[0]

	const lowPriorityTicket2 = (await TicketFactory.create(1, {
		id: 4,
		project_id: 1,
		priority: 1,
		title: 'Low Priority Ticket 2',
	}, false))[0]

	// If buckets are provided (for Kanban), add tickets to buckets
	if (buckets && buckets.length > 0) {
		await TicketBucketFactory.create(1, {
			ticket_id: highPriorityTicket1.id,
			bucket_id: buckets[0].id,
			project_view_id: buckets[0].project_view_id,
		}, false)
		await TicketBucketFactory.create(1, {
			ticket_id: highPriorityTicket2.id,
			bucket_id: buckets[0].id,
			project_view_id: buckets[0].project_view_id,
		}, false)
		await TicketBucketFactory.create(1, {
			ticket_id: lowPriorityTicket1.id,
			bucket_id: buckets[0].id,
			project_view_id: buckets[0].project_view_id,
		}, false)
		await TicketBucketFactory.create(1, {
			ticket_id: lowPriorityTicket2.id,
			bucket_id: buckets[0].id,
			project_view_id: buckets[0].project_view_id,
		}, false)
	}

	return {
		highPriorityTickets: [highPriorityTicket1, highPriorityTicket2],
		lowPriorityTickets: [lowPriorityTicket1, lowPriorityTicket2],
	}
}

export async function createTicketsWithSearch(buckets?: any[]) {
	const ticket1 = (await TicketFactory.create(1, {
		id: 1,
		project_id: 1,
		title: 'Regular ticket 1',
	}, false))[0]

	const ticket2 = (await TicketFactory.create(1, {
		id: 2,
		project_id: 1,
		title: 'Regular ticket 2',
	}, false))[0]

	const ticket3 = (await TicketFactory.create(1, {
		id: 3,
		project_id: 1,
		title: 'Regular ticket 3',
	}, false))[0]

	const searchableTicket = (await TicketFactory.create(1, {
		id: 4,
		project_id: 1,
		title: 'Meeting notes for project',
	}, false))[0]

	// If buckets are provided (for Kanban), add tickets to buckets
	if (buckets && buckets.length > 0) {
		await TicketBucketFactory.create(1, {
			ticket_id: ticket1.id,
			bucket_id: buckets[0].id,
			project_view_id: buckets[0].project_view_id,
		}, false)
		await TicketBucketFactory.create(1, {
			ticket_id: ticket2.id,
			bucket_id: buckets[0].id,
			project_view_id: buckets[0].project_view_id,
		}, false)
		await TicketBucketFactory.create(1, {
			ticket_id: ticket3.id,
			bucket_id: buckets[0].id,
			project_view_id: buckets[0].project_view_id,
		}, false)
		await TicketBucketFactory.create(1, {
			ticket_id: searchableTicket.id,
			bucket_id: buckets[0].id,
			project_view_id: buckets[0].project_view_id,
		}, false)
	}

	return { searchableTicket }
}
