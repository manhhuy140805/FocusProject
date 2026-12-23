import type {Bucket, ProjectView, Ticket, TicketReminder, User} from '@/client/generated'
import {REPEAT_TYPES, type IRepeatAfter} from '@/types/IRepeatAfter'
import {TICKET_REPEAT_MODES} from '@/types/IRepeatMode'
import {REMINDER_PERIOD_RELATIVE_TO_TYPES} from '@/types/IReminderPeriodRelativeTo'
import {secondsToPeriod, periodToSeconds} from '@/helpers/time/period'
import {getDateWithTime} from '@/helpers/time/getDateWithTime'
import {cleanupItemText, PREFIXES, type ParsedTicketText, type PrefixMode} from '@/modules/quickAddMagic'

export function createTicketDraft(data: Partial<Ticket> = {}) {
	return {
		...data,
		id: data.id ?? 0,
		description: data.description ?? '',
		done: data.done ?? false,
		priority: data.priority ?? 0,
		labels: data.labels ?? [],
		assignees: data.assignees ?? [],
		reminders: data.reminders ?? [],
		attachments: data.attachments ?? [],
		buckets: data.buckets ?? [],
		related_tickets: data.related_tickets ?? {},
		reactions: data.reactions ?? {},
		comments: data.comments ?? [],
		project_id: data.project_id ?? 0,
		bucket_id: data.bucket_id ?? 0,
		repeat_after: data.repeat_after ?? 0,
		repeat_mode: data.repeat_mode ?? 0,
		percent_done: data.percent_done ?? 0,
		hex_color: data.hex_color ?? '',
		is_favorite: data.is_favorite ?? false,
		cover_image_attachment_id: data.cover_image_attachment_id ?? 0,
		title: (data.title ?? '').trim(),
	}
}

export function createReminderDraft(data: Partial<TicketReminder> = {}): TicketReminder {
	return {
		relative_period: data.relative_period ?? 0,
		relative_to: data.relative_to ?? '',
		reminder: data.reminder ?? '',
	}
}

// A ticket detail address is either a legacy numeric ticket id (`123`) or a
// per-project ticket code (`PROJ-97`, `3-97`). Digits-only always means the
// legacy id; anything ending in `-<digits>` (or the retired `/` separator)
// addresses a ticket by its project and ticket index.
export type TicketCodeAddress = {kind: 'id', id: number} | {kind: 'code', projectKey: string, index: number}
export type TicketAddress = TicketCodeAddress | {kind: 'project', projectKey: string, index: number}

export function parseTicketAddress(address: string): TicketCodeAddress | null {
	if (!address || /[/?#]/.test(address)) {
		return null
	}
	if (/^\d+$/.test(address)) {
		const id = Number(address)
		return id > 0 ? {kind: 'id', id} : null
	}
	const match = /^(.+?)[-/](\d+)$/.exec(address)
	if (!match) {
		return null
	}
	const index = Number(match[2])
	if (index <= 0) {
		return null
	}
	return {kind: 'code', projectKey: match[1], index}
}

// The canonical ticket code for a ticket: its textual identifier ("PROJ-97")
// when the project has one and it really ends in the ticket's index (identifiers
// without a usable index suffix would produce an unparseable address), else
// "<project id>-<index>". Null when the ticket has no usable index, in which
// case the legacy numeric id applies.
export function ticketAddressCode(ticket: Pick<Ticket, 'project_id' | 'index' | 'identifier'>): string | null {
	if ((ticket.index ?? 0) <= 0) {
		return null
	}
	const indexSuffix = `-${ticket.index}`
	if (ticket.identifier && ticket.identifier.endsWith(indexSuffix) && ticket.identifier.length > indexSuffix.length) {
		return ticket.identifier
	}
	if ((ticket.project_id ?? 0) > 0) {
		return `${ticket.project_id}-${ticket.index}`
	}
	return null
}

// The canonical ticket detail address is /projects/<projectId>/tickets/<index>.
// Tickets without a usable index keep the legacy numeric-id address.
export function ticketRoute(ticket: Pick<Ticket, 'id' | 'project_id' | 'index' | 'identifier'> | null | undefined) {
	if (!ticket?.id) {
		return {name: 'home'}
	}
	if ((ticket.project_id ?? 0) > 0 && (ticket.index ?? 0) > 0) {
		return {name: 'ticket.detail.project', params: {projectId: ticket.project_id, index: ticket.index}}
	}
	return {name: 'ticket.detail', params: {id: ticket.id}}
}

export function getTicketIdentifier(ticket: Pick<Ticket, 'identifier' | 'index'> | null | undefined): string {
	if (!ticket) return ''
	return ticket.identifier && ticket.identifier !== `-${ticket.index}`
		? ticket.identifier
		: `#${ticket.index ?? 0}`
}

// Many teams prefix the ticket code in the ticket title ("E7-T1 — Responsive
// Pass"). In tight breadcrumbs only the code is useful; the em/en dash and
// everything after it is dropped. Titles without a separator come back whole.
export function getTicketCodeFromTitle(title: string | null | undefined): string {
	if (!title) return ''
	const [code] = title.split(/\s+[—–]\s+/)
	return code.trim() || title
}

export function getHexColor(color?: string): string | undefined {
	if (!color || color === '#') return undefined
	return color.startsWith('#') ? color : `#${color}`
}

export function parseRepeatAfter(seconds = 0): IRepeatAfter {
	const {unit, amount} = secondsToPeriod(seconds)
	return {type: unit, amount}
}

// Nested related tickets are plain API objects, so repeat arrives as a parsed object, raw seconds, or not at all.
export function repeatAfterToSeconds(repeat?: number | IRepeatAfter | null): number {
	if (typeof repeat === 'number') return repeat
	return repeat?.amount ? periodToSeconds(repeat.amount, repeat.type) : 0
}

export function mergeTicket(ticket: Ticket, updated: Ticket): Ticket {
	return {
		...ticket,
		...updated,
		// Write responses carry no view context, so cached per-view values win.
		position: ticket.position ?? updated.position,
		bucket_id: ticket.bucket_id ?? updated.bucket_id,
		assignees: updated.assignees ?? ticket.assignees,
		labels: updated.labels ?? ticket.labels,
		attachments: updated.attachments ?? ticket.attachments,
		related_tickets: updated.related_tickets ?? ticket.related_tickets,
		reactions: updated.reactions ?? ticket.reactions,
		created_by: updated.created_by ?? ticket.created_by,
	}
}

export function mapTicketsDeep(tickets: readonly Ticket[], id: number, update: (ticket: Ticket) => Ticket): Ticket[] {
	return tickets.map(ticket => {
		// The updater's relations may contain the ticket itself again, so never descend into them.
		if (ticket.id === id) return update(ticket)
		if (!ticket.related_tickets) return ticket
		return {
			...ticket,
			related_tickets: Object.fromEntries(
				Object.entries(ticket.related_tickets)
					.map(([kind, children]) => [kind, mapTicketsDeep(children ?? [], id, update)]),
			),
		}
	})
}

export function removeTicket(tickets: readonly Ticket[], id: number): Ticket[] {
	return tickets
		.filter(ticket => ticket.id !== id)
		.map(ticket => ticket.related_tickets ? {
			...ticket,
			related_tickets: Object.fromEntries(
				Object.entries(ticket.related_tickets)
					.map(([kind, children]) => [kind, removeTicket(children ?? [], id)]),
			),
		} : ticket)
}

export function getDefaultBucketId(
	view: Pick<ProjectView, 'default_bucket_id'>,
	buckets: readonly Bucket[],
): number | undefined {
	return view.default_bucket_id || buckets[0]?.id
}

export function moveTicketToBucket(buckets: Bucket[], ticket: Ticket, bucketId: number): Bucket[] {
	let match: {bucket: Bucket, card: Ticket} | undefined
	for (const bucket of buckets) {
		const card = bucket.tickets?.find(item => item.id === ticket.id)
		if (card) {
			match = {bucket, card}
			break
		}
	}
	if (!match || match.bucket.id === bucketId || !buckets.some(bucket => bucket.id === bucketId)) return buckets
	const {bucket: source, card} = match
	return buckets.map(bucket => {
		if (bucket.id === source.id) return {
			...bucket,
			count: Math.max(0, (bucket.count ?? 0) - 1),
			tickets: (bucket.tickets ?? []).filter(item => item.id !== ticket.id),
		}
		if (bucket.id === bucketId) return {
			...bucket,
			count: (bucket.count ?? 0) + 1,
			tickets: [{...mergeTicket(card, ticket), bucket_id: bucketId}, ...(bucket.tickets ?? [])],
		}
		return bucket
	})
}

export function buildDefaultRemindersForQuickAdd(
	defaults: readonly TicketReminder[] | undefined,
	dueDate?: string | null,
): TicketReminder[] {
	return dueDate
		? (defaults ?? []).map(reminder => ({
			relative_period: reminder.relative_period,
			relative_to: REMINDER_PERIOD_RELATIVE_TO_TYPES.DUEDATE,
		}))
		: []
}

export function buildQuickAddTicket(
	parsed: ParsedTicketText,
	input: Partial<Ticket>,
	prefixes: (typeof PREFIXES)[PrefixMode] | undefined,
	assignees: (User & {match: string})[],
	defaults?: readonly TicketReminder[],
): Ticket {
	if (!parsed.text) return createTicketDraft(input)
	const title = prefixes?.assignee
		? cleanupItemText(parsed.text, assignees.map(user => user.match), prefixes.assignee)
		: parsed.text
	// Without a due date, a repeating ticket never becomes due.
	const dueDate = (parsed.date ?? (parsed.repeats ? getDateWithTime(new Date()) : null))?.toISOString()
	return createTicketDraft({
		...input,
		title,
		due_date: dueDate,
		priority: parsed.priority ?? 0,
		assignees: assignees.map(({match: _match, ...user}) => user),
		repeat_after: repeatAfterToSeconds(parsed.repeats),
		repeat_mode: parsed.repeats?.type === REPEAT_TYPES.Months && parsed.repeats.amount === 1
			? TICKET_REPEAT_MODES.REPEAT_MODE_MONTH
			: TICKET_REPEAT_MODES.REPEAT_MODE_DEFAULT,
		reminders: buildDefaultRemindersForQuickAdd(defaults, dueDate),
	})
}
