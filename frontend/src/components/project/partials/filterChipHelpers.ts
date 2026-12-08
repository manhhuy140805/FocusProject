import {emptySimpleFilter, fromQuery, toQuery, type SimpleFilter} from '@/helpers/simpleFilter'
import type {Priority} from '@/constants/priorities'

/**
 * A flat, removable view over the simple-filter DSL. The DSL stays the source
 * of truth: every chip is derived from `fromQuery` and written back through
 * `toQuery`, so a chip round trip can never corrupt the filter string.
 */
export type FilterChipField = 'done' | 'dueFrom' | 'dueUntil' | 'label' | 'assignee' | 'project' | 'priority'

export interface FilterChip {
	key: string
	field: FilterChipField
	value: string | number
}

function simpleToChips(filter: SimpleFilter): FilterChip[] {
	const chips: FilterChip[] = []
	if (!filter.showDone) {
		chips.push({key: 'done', field: 'done', value: 'false'})
	}
	if (filter.due.kind === 'between') {
		chips.push({key: 'due-from', field: 'dueFrom', value: filter.due.from})
		chips.push({key: 'due-until', field: 'dueUntil', value: filter.due.to})
	} else if (filter.due.kind === 'before') {
		chips.push({key: 'due-until', field: 'dueUntil', value: filter.due.to})
	}
	for (const id of filter.labelIds) {
		chips.push({key: `label:${id}`, field: 'label', value: id})
	}
	for (const username of filter.assignees) {
		chips.push({key: `assignee:${username}`, field: 'assignee', value: username})
	}
	for (const id of filter.projectIds) {
		chips.push({key: `project:${id}`, field: 'project', value: id})
	}
	if (filter.minPriority !== null) {
		chips.push({key: 'priority', field: 'priority', value: filter.minPriority})
	}
	return chips
}

/** Returns `null` when the filter uses syntax the simple grammar cannot represent. */
export function filterToChips(filter: string): FilterChip[] | null {
	const parsed = fromQuery(filter)
	if (parsed === null) {
		return null
	}
	const chips = simpleToChips(parsed)
	// Guards against parser cases the writer would drop (for example a lone due-date lower bound).
	return chipsToFilter(chips) === filter ? chips : null
}

export function chipsToFilter(chips: FilterChip[]): string {
	const filter = emptySimpleFilter()
	let dueFrom: string | undefined
	let dueUntil: string | undefined

	for (const chip of chips) {
		switch (chip.field) {
			case 'done':
				filter.showDone = false
				break
			case 'dueFrom':
				dueFrom = String(chip.value)
				break
			case 'dueUntil':
				dueUntil = String(chip.value)
				break
			case 'label':
				filter.labelIds.push(Number(chip.value))
				break
			case 'assignee':
				filter.assignees.push(String(chip.value))
				break
			case 'project':
				filter.projectIds.push(Number(chip.value))
				break
			case 'priority':
				filter.minPriority = Number(chip.value) as Priority
				break
		}
	}

	if (dueUntil !== undefined) {
		filter.due = dueFrom !== undefined
			? {kind: 'between', from: dueFrom, to: dueUntil}
			: {kind: 'before', to: dueUntil}
	}

	return toQuery(filter)
}

export function removeFilterChip(filter: string, key: string): string {
	const chips = filterToChips(filter)
	if (chips === null) {
		return filter
	}
	return chipsToFilter(chips.filter(chip => chip.key !== key))
}
