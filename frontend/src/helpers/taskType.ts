import type {Task as ITask} from '@/client/generated'

// The work package type of a task is modelled as the task's label: every
// task carries at most one label (adding one replaces the previous one),
// so the type is simply the task's label. The dropdown offers the labels
// that already exist in the account — no labels are created for typing.

const TYPE_PREFIX_RE = /^\[([^\]]+)\]\s*/

// The label of the task that doubles as its work package type.
export function getTaskTypeLabel(task: Pick<ITask, 'labels'> | null | undefined) {
	return task?.labels?.[0] ?? null
}

// The current work package type name: the task's label, or — for tasks
// created before the type combobox existed — a leading "[EPIC]" style
// prefix in the title.
export function getTaskTypeTitle(task: Pick<ITask, 'labels' | 'title'> | null | undefined): string | null {
	const typeLabel = getTaskTypeLabel(task)
	if (typeLabel) {
		return typeLabel.title ?? null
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
	return prefixName.trim().toLowerCase() === typeName.trim().toLowerCase()
		? title.trim().slice(prefix.length)
		: title
}
