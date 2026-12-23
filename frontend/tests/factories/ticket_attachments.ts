import {Factory} from '../support/factory'

export class TicketAttachmentFactory extends Factory {
	static table = 'ticket_attachments'
	
	static factory() {
		const now = new Date()

		return {
			id: '{increment}',
			ticket_id: 1,
			file_id: 1,
			created: now.toISOString(),
		}
	}
}
