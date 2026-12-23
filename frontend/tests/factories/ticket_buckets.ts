import {Factory} from '../support/factory'

export class TicketBucketFactory extends Factory {
	static table = 'ticket_buckets'

	static factory() {
		return {
			ticket_id: '{increment}',
			bucket_id: '{increment}',
			project_view_id: '{increment}',
		}
	}
}
