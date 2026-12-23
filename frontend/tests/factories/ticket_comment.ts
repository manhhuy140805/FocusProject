import {faker} from '@faker-js/faker'

import {Factory} from '../support/factory'

export class TicketCommentFactory extends Factory {
	static table = 'ticket_comments'

	static factory() {
		const now = new Date()

		return {
			id: '{increment}',
			comment: faker.lorem.text(3),
			author_id: 1,
			ticket_id: 1,
			created: now.toISOString(),
			updated: now.toISOString()
		}
	}
}
