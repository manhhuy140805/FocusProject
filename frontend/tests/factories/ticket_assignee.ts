import {Factory} from '../support/factory'

export class TicketAssigneeFactory extends Factory {
	static table = 'ticket_assignees'

	static factory() {
		const now = new Date()

		return {
			id: '{increment}',
			ticket_id: 1,
			user_id: 1,
			created: now.toISOString(),
		}
	}
}
