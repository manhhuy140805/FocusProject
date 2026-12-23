import {describe, expect, it} from 'vitest'
import {ticketRemindersFromSettings} from './userSettings'

describe('ticketRemindersFromSettings', () => {
	it('returns no reminders without settings', () => {
		expect(ticketRemindersFromSettings(undefined)).toEqual([])
	})

	it('makes stored periods relative to the due date', () => {
		expect(ticketRemindersFromSettings([{relative_period: -7200}])).toEqual([{
			relative_period: -7200,
			relative_to: 'due_date',
		}])
	})
})
