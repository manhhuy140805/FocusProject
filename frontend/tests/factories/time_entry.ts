import {Factory} from '../support/factory'

// UTC "YYYY-MM-DD HH:MM:SS" (the format the DB fixtures use), not ISO-with-Z.
// The API reads these naive timestamps as UTC and the time-tracking list filters
// start_time against datemath day windows compared as instants. Seeding local
// wall-clock made an evening entry land in tomorrow's window on hosts east of
// UTC, so the default "today" filter dropped it.
function sqlDateTime(d: Date): string {
	const pad = (n: number) => String(n).padStart(2, '0')
	return `${d.getUTCFullYear()}-${pad(d.getUTCMonth() + 1)}-${pad(d.getUTCDate())} ${pad(d.getUTCHours())}:${pad(d.getUTCMinutes())}:${pad(d.getUTCSeconds())}`
}

export class TimeEntryFactory extends Factory {
	static table = 'time_entries'

	static factory() {
		const now = sqlDateTime(new Date())

		return {
			id: '{increment}',
			user_id: 1,
			ticket_id: 0,
			project_id: 0,
			// Completed by default (end set), within today so the default filter shows it.
			start_time: now,
			end_time: now,
			comment: '',
			created: now,
			updated: now,
		}
	}
}
