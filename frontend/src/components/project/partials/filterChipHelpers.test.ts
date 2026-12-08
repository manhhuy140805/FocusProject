import {describe, expect, it} from 'vitest'

import {chipsToFilter, filterToChips, removeFilterChip} from './filterChipHelpers'

// Canonical strings produced by the existing simple-filter serialiser.
const CANONICAL_FILTERS = [
	'',
	'done = false',
	'labels in 2, 1',
	'assignees in alice, bob',
	'project in 3, 4',
	'priority >= 3',
	'due_date < now',
	'due_date > now/Q && due_date < now/Q+1Q',
	'due_date > "2026-11-01T00:00:00.000Z" && due_date < "2026-11-02T00:00:00.000Z"',
	'done = false && labels in 2, 1 && assignees in alice && project in 4 && priority >= 5',
]

describe('filter chips', () => {
	it.each(CANONICAL_FILTERS)('round trips the filter string %s', (filter) => {
		const chips = filterToChips(filter)
		expect(chips).not.toBeNull()
		expect(chipsToFilter(chips!)).toBe(filter)
	})

	it('returns null for filters the simple grammar cannot represent', () => {
		expect(filterToChips('done = false || priority >= 3')).toBeNull()
		expect(filterToChips('title like "foo%" && (done = false)')).toBeNull()
		// The writer has no way to keep an unbounded lower date bound.
		expect(filterToChips('due_date > now')).toBeNull()
	})

	it('removes a single condition without touching the others', () => {
		expect(removeFilterChip('done = false && priority >= 3', 'priority')).toBe('done = false')
		expect(removeFilterChip('labels in 2, 1', 'label:2')).toBe('labels in 1')
	})

	it('removes every chip down to an empty filter', () => {
		let filter = 'done = false && labels in 2, 1 && assignees in alice && project in 4 && priority >= 5'
		for (const chip of filterToChips(filter)!) {
			filter = removeFilterChip(filter, chip.key)
		}
		expect(filter).toBe('')
	})

	it('leaves advanced filters untouched when asked to remove a chip', () => {
		expect(removeFilterChip('done = false || priority >= 3', 'done')).toBe('done = false || priority >= 3')
	})
})
