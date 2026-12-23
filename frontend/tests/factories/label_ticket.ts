import {Factory} from '../support/factory'

export class LabelTicketFactory extends Factory {
	static table = 'label_tickets'

	static factory() {
		const now = new Date()

		return {
			id: '{increment}',
			ticket_id: 1,
			label_id: 1,
			created: now.toISOString(),
		}
	}
}
