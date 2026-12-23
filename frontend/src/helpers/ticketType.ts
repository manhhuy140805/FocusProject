import type {Ticket as ITicket} from '@/client/generated'

// The work package type of a ticket is modelled as the ticket's label: every
// ticket carries at most one label (adding one replaces the previous one),
// so the type is simply the ticket's label. The dropdown offers the labels
// that already exist in the account — no labels are created for typing.

const TYPE_PREFIX_RE = /^\[([^\]]+)\]\s*/

// The label of the ticket that doubles as its work package type.
export function getTicketTypeLabel(ticket: Pick<ITicket, 'labels'> | null | undefined) {
	return ticket?.labels?.[0] ?? null
}

// The current work package type name: the ticket's label, or — for tickets
// created before the type combobox existed — a leading "[EPIC]" style
// prefix in the title.
export function getTicketTypeTitle(ticket: Pick<ITicket, 'labels' | 'title'> | null | undefined): string | null {
	const typeLabel = getTicketTypeLabel(ticket)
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
