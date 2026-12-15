import type {Task as ITask} from '@/client/generated'

// The work package types of this FocusProject setup. A type is modelled as
// a task label: every task carries at most one label (adding one replaces
// the previous one), so the type is simply the task's label when its title
// matches one of these names.
export const TASK_TYPE_LABELS = [
	'Task',
	'Milestone',
	'Summary task',
	'Feature',
	'Epic',
	'User story',
	'Bug',
] as const

export type TaskTypeName = (typeof TASK_TYPE_LABELS)[number]

// The accent blue used for the type token everywhere it is displayed.
export const TASK_TYPE_COLOR = '#2563eb'

const TYPE_PREFIX_RE = /^\[([^\]]+)\]\s*/

function normalize(name: string): string {
	return name.trim().toLowerCase()
}

export function isTaskTypeName(name: string): boolean {
	return TASK_TYPE_LABELS.some(type => normalize(type) === normalize(name))
}

// The label of the task that is one of the known work package types.
export function getTaskTypeLabel(task: Pick<ITask, 'labels'> | null | undefined) {
	return (task?.labels ?? []).find(label => isTaskTypeName(label.title ?? ''))
}

// The current work package type name: the task's type label, or — for
// tasks created before the type combobox existed — a leading "[EPIC]"
// style prefix in the title.
export function getTaskTypeTitle(task: Pick<ITask, 'labels' | 'title'> | null | undefined): string | null {
	const typeLabel = getTaskTypeLabel(task)
	if (typeLabel) {
		return typeLabel.title ?? null
	}

	const match = (task?.title ?? '').trim().match(TYPE_PREFIX_RE)
	if (match && isTaskTypeName(match[1])) {
		return match[1]
	}

	return null
}

// The leading "[TYPE] " prefix of a title, if any.
export function getTitleTypePrefix(title: string): string | null {
	return title.trim().match(TYPE_PREFIX_RE)?.[0] ?? null
}

// Removes the "[TYPE] " prefix when it names the given type, so switching
// the type through the combobox does not leave the old marker behind.
export function stripTitleTypePrefix(title: string, typeName: string): string {
	const prefix = getTitleTypePrefix(title)
	if (!prefix) {
		return title
	}

	const prefixName = prefix.trim().slice(1, -1)
	return normalize(prefixName) === normalize(typeName)
		? title.trim().slice(prefix.length)
		: title
}
