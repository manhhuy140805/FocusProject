import {afterEach, beforeEach, describe, expect, it, vi} from 'vitest'
import {createPinia, setActivePinia} from 'pinia'
import {
	createTicketDraft,
	createReminderDraft,
	getTicketIdentifier,
	getHexColor,
	getTicketCodeFromTitle,
	parseTicketAddress,
	ticketAddressCode,
	ticketRoute,
	parseRepeatAfter,
	repeatAfterToSeconds,
	mergeTicket,
	mapTicketsDeep,
	removeTicket,
	moveTicketToBucket,
	getDefaultBucketId,
	buildDefaultRemindersForQuickAdd,
	buildQuickAddTicket,
} from './ticket'
import {parseTicketText, PREFIXES, PrefixMode, type ParsedTicketText} from '@/modules/quickAddMagic'
import type {Bucket, Ticket} from '@/client/generated'
import type {IRepeatAfter} from '@/types/IRepeatAfter'
import {TICKET_REPEAT_MODES} from '@/types/IRepeatMode'
import {useAuthStore} from '@/stores/auth'
import {queryClient} from '@/client/queryClient'
import {accountKeys} from '@/client/queries/account'

describe('ticket domain helpers', () => {
	beforeEach(() => {
		setActivePinia(createPinia())
	})
	it('fills wire defaults for fields explicitly set to undefined', () => {
		expect(createTicketDraft({title: ' New ticket ', due_date: '2026-09-17T12:00:00Z'})).toMatchObject({
			title: 'New ticket',
			due_date: '2026-09-17T12:00:00Z',
			repeat_after: 0,
		})
		expect(createTicketDraft({labels: undefined}).labels).toEqual([])
	})
	it('fills wire defaults for reminders', () => {
		expect(createReminderDraft()).toEqual({relative_period: 0, relative_to: '', reminder: ''})
		expect(createReminderDraft({relative_period: 60})).toEqual({
			relative_period: 60,
			relative_to: '',
			reminder: '',
		})
		expect(createReminderDraft({reminder: undefined})).toEqual({
			relative_period: 0,
			relative_to: '',
			reminder: '',
		})
	})
	it('formats identifiers and optional colors without changing ticket data', () => {
		expect(getTicketIdentifier({identifier: 'WORK-2', index: 2})).toBe('WORK-2')
		expect(getTicketIdentifier({identifier: '-2', index: 2})).toBe('#2')
		expect(getTicketIdentifier({index: 2})).toBe('#2')
		expect(getTicketIdentifier(null)).toBe('')
		expect(getHexColor('aabbcc')).toBe('#aabbcc')
		expect(getHexColor('#aabbcc')).toBe('#aabbcc')
		expect(getHexColor('#')).toBeUndefined()
	})
	it('converts repeat periods at the form boundary', () => {
		expect(parseRepeatAfter(604800)).toEqual({type: 'weeks', amount: 1})
		expect(repeatAfterToSeconds({type: 'days', amount: 3})).toBe(259200)
		expect(repeatAfterToSeconds({type: 'minutes', amount: 30})).toBe(1800)
		expect(repeatAfterToSeconds(3600)).toBe(3600)
		expect(repeatAfterToSeconds(undefined)).toBe(0)
		expect(repeatAfterToSeconds({type: 'days'} as IRepeatAfter)).toBe(0)
	})
	it('replaces nested tickets without losing view positions or expansions', () => {
		const tickets: Ticket[] = [{
			id: 1,
			title: 'old',
			position: 42,
			labels: [{id: 2}],
			related_tickets: {subticket: [{id: 2, title: 'old child'}]},
		}]
		expect(mapTicketsDeep(tickets, 1, ticket => mergeTicket(ticket, {id: 1, title: 'new', position: 0}))).toMatchObject([{
			title: 'new',
			position: 42,
			labels: [{id: 2}],
		}])
		expect(
			mapTicketsDeep(tickets, 2, ticket => mergeTicket(ticket, {id: 2, title: 'new child'}))[0].related_tickets?.subticket,
		).toEqual([{id: 2, title: 'new child'}])
		const cyclic: Ticket = {id: 1, related_tickets: {subticket: [{id: 2, related_tickets: {parentticket: [{id: 1}]}}]}}
		expect(mapTicketsDeep([cyclic], 1, ticket => mergeTicket(ticket, cyclic))).toEqual([cyclic])
		expect(removeTicket(tickets, 2)[0].related_tickets?.subticket).toEqual([])
		expect(removeTicket(tickets, 1)).toEqual([])
		expect(tickets[0].title).toBe('old')
	})
	it('keeps cached attachments, reactions and creator when a response omits them', () => {
		const cached: Ticket = {id: 1, attachments: [{id: 5}], reactions: {'👍': [{id: 6}]}, created_by: {id: 7}}
		expect(mergeTicket(cached, {id: 1, title: 'new'})).toEqual({...cached, title: 'new'})
		expect(mergeTicket(cached, {id: 1, attachments: [], reactions: {}, created_by: {id: 8}})).toEqual({
			id: 1,
			attachments: [],
			reactions: {},
			created_by: {id: 8},
		})
	})
	it('moves only between loaded buckets and preserves counts', () => {
		const buckets: Bucket[] = [{id: 1, count: 10, tickets: [{id: 4, bucket_id: 1}]}, {id: 2, count: 5, tickets: []}]
		expect(moveTicketToBucket(buckets, {id: 4}, 99)).toBe(buckets)
		expect(moveTicketToBucket(buckets, {id: 7}, 2)).toBe(buckets)
		expect(moveTicketToBucket(buckets, {id: 4}, 1)).toBe(buckets)
		const moved = moveTicketToBucket(buckets, {id: 4, title: 'moved'}, 2)
		expect(moved).toMatchObject([{count: 9, tickets: []}, {count: 6, tickets: [{id: 4, bucket_id: 2}]}])
		expect(buckets[0].count).toBe(10)
		expect(getDefaultBucketId({default_bucket_id: 2}, buckets)).toBe(2)
		expect(getDefaultBucketId({}, buckets)).toBe(1)
	})
	it('keeps cached view data and sibling relations when moving a ticket to another bucket', () => {
		const buckets: Bucket[] = [
			{
				id: 1,
				count: 2,
				tickets: [
					{id: 4, bucket_id: 1, position: 8, labels: [{id: 7}]},
					{id: 5, related_tickets: {subticket: [{id: 4, title: 'child'}]}},
				],
			},
			{id: 2, count: 0, tickets: []},
		]
		const moved = moveTicketToBucket(buckets, {id: 4, position: 0, labels: null}, 2)
		expect(moved[1].tickets).toEqual([{id: 4, bucket_id: 2, position: 8, labels: [{id: 7}]}])
		expect(moved[0].tickets).toEqual([{id: 5, related_tickets: {subticket: [{id: 4, title: 'child'}]}}])
	})
	it('builds relative default reminders only for tickets with a due date', () => {
		const defaults = [{relative_period: -900, relative_to: 'start_date'}]
		expect(buildDefaultRemindersForQuickAdd(defaults, '')).toEqual([])
		expect(buildDefaultRemindersForQuickAdd(defaults, '2026-09-17T12:00:00Z')).toEqual([{
			relative_period: -900,
			relative_to: 'due_date',
		}])
	})
	it('cleans only resolved assignees while preserving quick-add labels', () => {
		const input = {title: 'Ticket @alice @missing *label', project_id: 1}
		const parsed = parseTicketText(input.title, PrefixMode.Default)
		const ticket = buildQuickAddTicket(
			parsed,
			input,
			PREFIXES[PrefixMode.Default],
			[{id: 2, username: 'alice', match: 'alice'}],
		)
		expect(ticket.title).toBe('Ticket @missing')
		expect(ticket.assignees).toEqual([{id: 2, username: 'alice'}])
		expect(parsed.labels).toEqual(['label'])
	})
	it('keeps the raw input title when quick add magic parses no text', () => {
		const parsed: ParsedTicketText = {
			text: '',
			date: null,
			labels: [],
			project: null,
			priority: null,
			assignees: [],
			repeats: null,
		}
		expect(
			buildQuickAddTicket(parsed, {title: ' *label ', project_id: 1}, PREFIXES[PrefixMode.Default], []),
		).toMatchObject({
			title: '*label',
			project_id: 1,
			priority: 0,
			repeat_after: 0,
			repeat_mode: 0,
			labels: [],
		})
	})
	it('marks monthly repeats with the month repeat mode instead of an interval', () => {
		const parsed = parseTicketText('Ticket every month', PrefixMode.Default)
		const ticket = buildQuickAddTicket(
			parsed,
			{title: 'Ticket every month', project_id: 1},
			PREFIXES[PrefixMode.Default],
			[],
		)
		expect(ticket.title).toBe('Ticket')
		expect(ticket.repeat_mode).toBe(TICKET_REPEAT_MODES.REPEAT_MODE_MONTH)
		expect(ticket.repeat_after).toBe(0)
	})
	describe('repeating quick add without a date', () => {
		afterEach(() => {
			vi.useRealTimers()
			queryClient.clear()
		})
		it('sets the first due date to today at the default due time', () => {
			vi.useFakeTimers()
			vi.setSystemTime(new Date(2026, 8, 23, 9, 15))
			const {settings} = useAuthStore()
			queryClient.setQueryData(accountKeys.user(0), {settings: {
				...settings,
				frontend_settings: {
					...settings.frontend_settings,
					default_due_time: '14:30',
				},
			}})
			const defaults = [{relative_period: -900, relative_to: 'due_date'}]
			const parsed = parseTicketText('Call mom every day', PrefixMode.Default)
			const ticket = buildQuickAddTicket(
				parsed,
				{title: 'Call mom every day', project_id: 1},
				PREFIXES[PrefixMode.Default],
				[],
				defaults,
			)
			expect(ticket.due_date).toBe(new Date(2026, 8, 23, 14, 30).toISOString())
			expect(ticket.reminders).toEqual(defaults)
		})
		it('keeps an explicitly parsed date', () => {
			vi.useFakeTimers()
			vi.setSystemTime(new Date(2026, 8, 23, 9, 15))
			const parsed = parseTicketText('Call mom every day at 11:42', PrefixMode.Default)
			const ticket = buildQuickAddTicket(
				parsed,
				{title: 'Call mom every day at 11:42', project_id: 1},
				PREFIXES[PrefixMode.Default],
				[],
			)
			expect(ticket.due_date).toBe(new Date(2026, 8, 23, 11, 42).toISOString())
		})
	})
	it('retains embedded resources omitted from a ticket write response', () => {
		const ticket = {id: 1, labels: [{id: 2}], related_tickets: {subticket: [{id: 3}]}, assignees: [{id: 4}]}
		expect(
			mapTicketsDeep([ticket], 1, current => mergeTicket(current, {
				id: 1,
				title: 'new',
				labels: null,
				assignees: null,
			}))[0],
		).toMatchObject({...ticket, title: 'new'})
	})
})

describe('getTicketCodeFromTitle', () => {
	it('keeps only the leading code before an em dash', () => {
		expect(getTicketCodeFromTitle('E7-T1 — Responsive Pass (Desktop → Mobile)')).toBe('E7-T1')
	})

	it('also splits on an en dash', () => {
		expect(getTicketCodeFromTitle('API-4 – Retry uploads')).toBe('API-4')
	})

	it('returns plain titles unchanged', () => {
		expect(getTicketCodeFromTitle('Fix sidebar')).toBe('Fix sidebar')
	})

	it('returns an empty string for missing titles', () => {
		expect(getTicketCodeFromTitle(null)).toBe('')
		expect(getTicketCodeFromTitle('')).toBe('')
	})
})

describe('ticket detail addresses', () => {
	it('parses the legacy numeric id', () => {
		expect(parseTicketAddress('123')).toEqual({kind: 'id', id: 123})
		expect(parseTicketAddress('0')).toBeNull()
		expect(parseTicketAddress('-5')).toBeNull()
	})

	it('parses the ticket code form', () => {
		expect(parseTicketAddress('PROJ-97')).toEqual({kind: 'code', projectKey: 'PROJ', index: 97})
		expect(parseTicketAddress('3-97')).toEqual({kind: 'code', projectKey: '3', index: 97})
		expect(parseTicketAddress('WEB-APP-97')).toEqual({kind: 'code', projectKey: 'WEB-APP', index: 97})
		expect(parseTicketAddress('PROJ/97')).toBeNull()
		expect(parseTicketAddress('PROJ-0')).toBeNull()
		expect(parseTicketAddress('abc')).toBeNull()
		expect(parseTicketAddress('12abc')).toBeNull()
		expect(parseTicketAddress('')).toBeNull()
	})

	it('builds the canonical code from a usable identifier', () => {
		expect(ticketAddressCode({project_id: 3, index: 97, identifier: 'PROJ-97'})).toBe('PROJ-97')
	})

	it('falls back to the project id when the identifier lacks the index', () => {
		expect(ticketAddressCode({project_id: 3, index: 97, identifier: 'TEST'})).toBe('3-97')
		expect(ticketAddressCode({project_id: 3, index: 97, identifier: ''})).toBe('3-97')
	})

	it('returns null without a usable index', () => {
		expect(ticketAddressCode({project_id: 3, index: 0, identifier: 'PROJ-0'})).toBeNull()
		expect(ticketAddressCode({project_id: 0, index: 0, identifier: ''})).toBeNull()
	})

	it('routes tickets to the project-scoped ticket number address', () => {
		expect(ticketRoute({id: 5, project_id: 3, index: 97, identifier: 'PROJ-97'}))
			.toEqual({name: 'ticket.detail.project', params: {projectId: 3, index: 97}})
		expect(ticketRoute({id: 5, project_id: 3, index: 97, identifier: ''}))
			.toEqual({name: 'ticket.detail.project', params: {projectId: 3, index: 97}})
	})

	it('keeps the legacy numeric address for tickets without an index', () => {
		expect(ticketRoute({id: 5, project_id: 0, index: 0, identifier: ''}))
			.toEqual({name: 'ticket.detail', params: {id: 5}})
		expect(ticketRoute(null)).toEqual({name: 'home'})
	})
})
