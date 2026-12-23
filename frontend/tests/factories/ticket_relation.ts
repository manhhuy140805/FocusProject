import {Factory} from '../support/factory'

export class TicketRelationFactory extends Factory {
	static table = 'ticket_relations'

	static factory() {
		const now = new Date()

		return {
			id: '{increment}',
			ticket_id: '{increment}',
			other_ticket_id: '{increment}',
			relation_kind: 'related',
			created_by_id: 1,
			created: now.toISOString(),
		}
	}
}
