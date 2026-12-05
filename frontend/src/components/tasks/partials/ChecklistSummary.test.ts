import {describe, it, expect} from 'vitest'
import {mount} from '@vue/test-utils'
import {createI18n} from 'vue-i18n'

import ChecklistSummary from './ChecklistSummary.vue'
import type {Task as ITask} from '@/client/generated'

const i18n = createI18n({
	legacy: false,
	locale: 'en',
	messages: {
		en: {
			task: {
				checklistTotal: '{checked} of {total} tasks',
				checklistAllDone: '{total} tasks',
				relation: {
					kinds: {
						subtask: 'Subtask | Subtasks',
					},
				},
			},
		},
	},
})

function summaryTask(overrides: Partial<ITask> = {}): ITask {
	return {
		id: 1,
		title: 'A task',
		description: '',
		done: false,
		...overrides,
	} as ITask
}

function mountSummary(task: ITask) {
	return mount(ChecklistSummary, {
		props: {task},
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
	it('renders nothing when the description has no checklist and there are no subtasks', () => {
		const wrapper = mountSummary(summaryTask({description: '<p>Just text</p>'}))

		expect(wrapper.find('.checklist-summary').exists()).toBe(false)
	})

	it('shows the real checklist progress and never invents values', () => {
		const wrapper = mountSummary(summaryTask({description: checklist(1, 3)}))

		expect(wrapper.text()).toContain('1 of 3 tasks')
		expect(wrapper.text()).not.toContain('%')
		expect(wrapper.find('svg').classes()).not.toContain('is-all-done')
	})

	it('marks the summary as done only when every checklist item is checked', () => {
		const wrapper = mountSummary(summaryTask({description: checklist(2, 2)}))

		expect(wrapper.text()).toContain('2 tasks')
		expect(wrapper.find('svg').classes()).toContain('is-all-done')
	})

	it('counts real subtasks when there is no checklist', () => {
		const wrapper = mountSummary(summaryTask({
			related_tasks: {
				subtask: [
					{id: 2, title: 'Done subtask', done: true} as ITask,
					{id: 3, title: 'Open subtask', done: false} as ITask,
				],
			},
		}))

		expect(wrapper.text()).toContain('1/2 Subtasks')
		expect(wrapper.text()).not.toContain('%')
		expect(wrapper.find('svg').classes()).not.toContain('is-all-done')
	})

	it('shows the checklist and real subtask counts together when both exist', () => {
		const wrapper = mountSummary(summaryTask({
			description: checklist(1, 2),
			related_tasks: {
				subtask: [
					{id: 2, title: 'Done subtask', done: true} as ITask,
					{id: 3, title: 'Done subtask', done: true} as ITask,
					{id: 4, title: 'Open subtask', done: false} as ITask,
				],
			},
		}))

		expect(wrapper.text()).toContain('1 of 2 tasks')
		expect(wrapper.find('.checklist-summary__subtasks').text()).toContain('2/3 Subtasks')
	})

	it('does not treat an empty subtask list as progress', () => {
		const wrapper = mountSummary(summaryTask({related_tasks: {subtask: []}}))

		expect(wrapper.find('.checklist-summary').exists()).toBe(false)
	})
})
