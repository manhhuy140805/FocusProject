import {Factory} from '../support/factory'

export class TicketPositionFactory extends Factory {
	static table = 'ticket_positions'

	static factory() {
		return {
			ticket_id: '{increment}',
			project_view_id: '{increment}',
			position: '{increment}',
		}
	}
}
