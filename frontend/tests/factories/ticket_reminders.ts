import {Factory} from '../support/factory'

export class TicketReminderFactory extends Factory {
	static table = 'ticket_reminders'

	static factory() {
		const now = new Date()

		return {
			id: '{increment}',
			ticket_id: 1,
			reminder: now.toISOString(),
			created: now.toISOString(),
			relative_to: '',
			relative_period: 0,
		}
	}
}
