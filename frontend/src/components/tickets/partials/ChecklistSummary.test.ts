import {describe, it, expect} from 'vitest'
import {mount} from '@vue/test-utils'
import {createI18n} from 'vue-i18n'

import ChecklistSummary from './ChecklistSummary.vue'
import type {Ticket as ITicket} from '@/client/generated'

const i18n = createI18n({
	legacy: false,
	locale: 'en',
	messages: {
		en: {
			ticket: {
				checklistTotal: '{checked} of {total} tickets',
				checklistAllDone: '{total} tickets',
				relation: {
					kinds: {
						subticket: 'Subticket | Subtickets',
					},
				},
			},
		},
	},
})

function summaryTicket(overrides: Partial<ITicket> = {}): ITicket {
	return {
		id: 1,
		title: 'A ticket',
		description: '',
		done: false,
		...overrides,
	} as ITicket
}

function mountSummary(ticket: ITicket) {
	return mount(ChecklistSummary, {
		props: {ticket},
		global: {
			plugins: [i18n],
			stubs: {Icon: true},
		},
	})
}

const checklist = (checked: number, total: number) => {
	const items = Array.from({length: total}, (_, index) => (
		`<li data-checked="${index < checked}" data-type="taskItem"><label><input type="checkbox"><span></span></label><div><p>Item ${index}</p></div></li>`
	)).join('')
	return `<ul data-type="taskList">${items}</ul>`
}

describe('ChecklistSummary', () => {
	it('renders nothing when the description has no checklist and there are no subtickets', () => {
		const wrapper = mountSummary(summaryTicket({description: '<p>Just text</p>'}))

		expect(wrapper.find('.checklist-summary').exists()).toBe(false)
	})

	it('shows the real checklist progress and never invents values', () => {
		const wrapper = mountSummary(summaryTicket({description: checklist(1, 3)}))

		expect(wrapper.text()).toContain('1 of 3 tickets')
		expect(wrapper.text()).not.toContain('%')
		expect(wrapper.find('svg').classes()).not.toContain('is-all-done')
	})

	it('marks the summary as done only when every checklist item is checked', () => {
		const wrapper = mountSummary(summaryTicket({description: checklist(2, 2)}))

		expect(wrapper.text()).toContain('2 tickets')
		expect(wrapper.find('svg').classes()).toContain('is-all-done')
	})

	it('counts real subtickets when there is no checklist', () => {
		const wrapper = mountSummary(summaryTicket({
			related_tickets: {
				subticket: [
					{id: 2, title: 'Done subticket', done: true} as ITicket,
					{id: 3, title: 'Open subticket', done: false} as ITicket,
				],
			},
		}))

		expect(wrapper.text()).toContain('1/2 Subtickets')
		expect(wrapper.text()).not.toContain('%')
		expect(wrapper.find('svg').classes()).not.toContain('is-all-done')
	})

	it('shows the checklist and real subticket counts together when both exist', () => {
		const wrapper = mountSummary(summaryTicket({
			description: checklist(1, 2),
			related_tickets: {
				subticket: [
					{id: 2, title: 'Done subticket', done: true} as ITicket,
					{id: 3, title: 'Done subticket', done: true} as ITicket,
					{id: 4, title: 'Open subticket', done: false} as ITicket,
				],
			},
		}))

		expect(wrapper.text()).toContain('1 of 2 tickets')
		expect(wrapper.find('.checklist-summary__subtickets').text()).toContain('2/3 Subtickets')
	})

	it('does not treat an empty subticket list as progress', () => {
		const wrapper = mountSummary(summaryTicket({related_tickets: {subticket: []}}))

		expect(wrapper.find('.checklist-summary').exists()).toBe(false)
	})
})
