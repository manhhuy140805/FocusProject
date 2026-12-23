import {enableAutoUnmount, mount} from '@vue/test-utils'
import {afterEach, describe, expect, it, vi} from 'vitest'

vi.mock('vue-i18n', async importOriginal => ({
	...await importOriginal<typeof import('vue-i18n')>(),
	useI18n: () => ({t: (key: string) => key}),
}))
vi.mock('@/helpers/time/formatDate', () => ({
	formatDisplayDate: (value: string) => `day:${value}`,
	formatDateLong: (value: string) => value,
	formatISO: (value: string) => value,
}))

import TicketPropertyChips from './TicketPropertyChips.vue'
import type {Ticket as ITicket} from '@/client/generated'

enableAutoUnmount(afterEach)

const ticket = {
	id: 42,
	index: 7,
	identifier: 'TEST',
	title: 'A ticket',
	description: '',
	done: false,
	project_id: 7,
	priority: 3,
	due_date: '2024-05-01T10:00:00Z',
	start_date: '2024-04-01T10:00:00Z',
	assignees: [{id: 1, username: 'u', name: 'User One'}],
	related_tickets: {},
} as unknown as ITicket

const stubs = {
	Icon: true,
	BaseButton: {template: '<button v-bind="$attrs"><slot /></button>'},
	PriorityLabel: {template: '<span class="priority-stub">priority</span>'},
	AssigneeList: {template: '<span class="assignees-stub">assignee</span>'},
}

function mountChips(canWrite = true, overrides: Partial<ITicket> = {}) {
	return mount(TicketPropertyChips, {
		props: {ticket: {...ticket, ...overrides}, canWrite},
		global: {
			mocks: {$t: (key: string) => key},
			stubs,
			directives: {tooltip: () => {}},
		},
	})
}

describe('TicketPropertyChips', () => {
	it('summarizes priority, assignees and dates of the ticket', () => {
		const wrapper = mountChips()

		expect(wrapper.find('.ticket-property-chip--priority .priority-stub').exists()).toBe(true)
		expect(wrapper.find('.ticket-property-chip--assignees .assignees-stub').exists()).toBe(true)
		expect(wrapper.get('.ticket-property-chip--due-date').text()).toContain('day:2024-05-01T10:00:00Z')
		expect(wrapper.get('.ticket-property-chip--start-date').text()).toContain('day:2024-04-01T10:00:00Z')
	})

	it('activates the matching property editor when a chip is clicked', async () => {
		const wrapper = mountChips()

		await wrapper.get('.ticket-property-chip--priority').trigger('click')
		await wrapper.get('.ticket-property-chip--assignees').trigger('click')
		await wrapper.get('.ticket-property-chip--due-date').trigger('click')

		expect(wrapper.emitted('activate')).toEqual([['priority'], ['assignees'], ['dueDate']])
	})

	it('shows the current values as plain chips to read-only users', () => {
		const wrapper = mountChips(false)

		expect(wrapper.get('.ticket-property-chips').classes()).toContain('is-readonly')
		expect(wrapper.find('.ticket-property-chip--priority button').exists()).toBe(false)
		expect(wrapper.get('.ticket-property-chip--due-date').element.tagName).toBe('SPAN')
	})

	it('does not invent values that are not set', () => {
		const wrapper = mountChips(false, {due_date: '', start_date: '', assignees: [], priority: 0})

		expect(wrapper.find('.ticket-property-chip--due-date').exists()).toBe(false)
		expect(wrapper.find('.ticket-property-chip--start-date').exists()).toBe(false)
		expect(wrapper.find('.ticket-property-chip--assignees').exists()).toBe(false)
	})

	it('offers writers an empty state instead of hiding the missing property', () => {
		const wrapper = mountChips(true, {due_date: '', start_date: '', assignees: []})

		expect(wrapper.get('.ticket-property-chip--due-date').text()).toBe('ticket.detail.properties.dueDate')
		expect(wrapper.get('.ticket-property-chip--start-date').text()).toBe('ticket.detail.properties.startDate')
		expect(wrapper.get('.ticket-property-chip--assignees').text()).toBe('ticket.attributes.assignees')
	})
})
