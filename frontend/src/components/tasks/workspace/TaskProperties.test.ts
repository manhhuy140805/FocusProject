import {createPinia} from 'pinia'
import {enableAutoUnmount, flushPromises, mount} from '@vue/test-utils'
import {afterEach, beforeEach, describe, expect, it, vi} from 'vitest'

const auth = vi.hoisted(() => ({isLinkShareAuth: false}))
vi.mock('@/stores/auth', () => ({useAuthStore: () => auth}))
vi.mock('vue-i18n', async importOriginal => ({
	...await importOriginal<typeof import('vue-i18n')>(),
	useI18n: () => ({t: (key: string, named?: Record<string, unknown>) => named ? `${key}:${JSON.stringify(named)}` : key}),
}))

import TaskProperties, {withAutoEndDate} from './TaskProperties.vue'
import type {Task as ITask} from '@/client/generated'

enableAutoUnmount(afterEach)

const openDatepicker = vi.fn()

// The children own their own mutations, so only their contract with the panel matters here.
const stubs = {
	Icon: true,
	BaseButton: {name: 'BaseButton', props: ['disabled', 'ariaDisabled'], template: '<button type="button"><slot /></button>'},
	EditAssignees: {name: 'EditAssignees', props: ['modelValue', 'taskId', 'projectId'], emits: ['update:modelValue'], template: '<div class="edit-assignees-stub" />'},
	AssigneeList: {name: 'AssigneeList', props: ['assignees'], template: '<div class="assignee-list-stub" />'},
	EditLabels: {name: 'EditLabels', props: ['modelValue', 'taskId', 'disabled', 'creatable', 'creationDisabledMessage'], emits: ['update:modelValue'], template: '<div class="edit-labels-stub"><input class="labels-input" /></div>'},
	PrioritySelect: {name: 'PrioritySelect', props: ['modelValue', 'disabled'], emits: ['update:modelValue'], template: '<select class="priority-select-stub" />'},
	PercentDoneSelect: {name: 'PercentDoneSelect', props: ['modelValue', 'disabled'], emits: ['update:modelValue'], template: '<select class="percent-done-stub" />'},
	Datepicker: {
		name: 'Datepicker',
		props: ['modelValue', 'disabled', 'chooseDateLabel', 'emptyLabel', 'title'],
		emits: ['update:modelValue', 'closeOnChange'],
		methods: {open: openDatepicker},
		template: '<div class="datepicker-stub" />',
	},
	Reminders: {name: 'Reminders', props: ['modelValue', 'defaultRelativeTo', 'disabled'], emits: ['update:modelValue'], template: '<div class="reminders-stub" />'},
	RepeatAfter: {name: 'RepeatAfter', props: ['modelValue'], emits: ['update:modelValue'], template: '<div class="repeat-after-stub" />'},
	ColorPicker: {name: 'ColorPicker', props: ['modelValue', 'resettable'], emits: ['update:modelValue'], template: '<div class="color-picker-stub" />'},
	ColorBubble: {name: 'ColorBubble', props: ['color'], template: '<span class="color-bubble-stub" />'},
	CreatedUpdated: {name: 'CreatedUpdated', props: ['task'], template: '<div class="created-updated-stub" />'},
	ProjectSearch: {name: 'ProjectSearch', props: ['filter'], emits: ['update:modelValue'], template: '<div class="project-search-stub" />'},
	Subscription: {name: 'Subscription', props: ['entity', 'entityId', 'modelValue'], emits: ['toggle'], template: '<button type="button" class="subscription-stub" @click="$emit(\'toggle\', true)" />'},
}

const directives = {tooltip: () => {}}

function serverTask(overrides: Partial<ITask> = {}): ITask {
	return {
		id: 1,
		title: 'A task',
		description: '',
		done: false,
		project_id: 7,
		priority: 0,
		percent_done: 0,
		due_date: '',
		start_date: '',
		end_date: '',
		labels: [],
		assignees: [],
		reminders: [],
		repeat_after: 0,
		repeat_mode: 0,
		hex_color: '',
		subscription: null,
		...overrides,
	} as ITask
}

function mountProperties({
	task = serverTask(),
	canWrite = true,
	color = task.hex_color ?? '',
	sections = {moveProject: false, timeTracking: false},
}: {
	task?: ITask,
	canWrite?: boolean,
	color?: string,
	sections?: {moveProject: boolean, timeTracking: boolean},
} = {}) {
	return mount(TaskProperties, {
		attachTo: document.body,
		props: {
			modelValue: task,
			canWrite,
			taskBusy: false,
			sections,
			color,
		},
		global: {
			plugins: [createPinia()],
			stubs,
			directives,
			mocks: {$t: (key: string) => key},
		},
	})
}

function lastTask(wrapper: ReturnType<typeof mountProperties>) {
	const events = wrapper.emitted('update:modelValue')
	return events?.at(-1)?.[0] as ITask
}

describe('TaskProperties', () => {
	beforeEach(() => {
		auth.isLinkShareAuth = false
		openDatepicker.mockClear()
	})

	it('renders every property row to users who can write', () => {
		const wrapper = mountProperties({task: serverTask({due_date: '', labels: []})})

		for (const name of [
			'assignees',
			'labels',
			'priority',
			'percent-done',
			'due-date',
			'start-date',
			'end-date',
			'reminders',
			'repeat',
			'color',
		]) {
			expect(wrapper.find(`.property-${name}`).exists(), name).toBe(true)
		}

		expect(wrapper.find('.property-due-date').classes()).not.toContain('is-set')
		expect(wrapper.find('.created-updated-stub').exists()).toBe(true)
		expect(wrapper.find('.subscription-stub').exists()).toBe(true)
	})

	it('only shows populated rows without any editors to read-only users', () => {
		const wrapper = mountProperties({
			canWrite: false,
			task: serverTask({
				due_date: '2024-01-01T10:00:00Z',
				labels: [{id: 1, title: 'First'}],
			}),
		})

		expect(wrapper.find('.property-due-date').classes()).toContain('is-set')
		expect(wrapper.find('.property-labels').exists()).toBe(true)
		expect(wrapper.find('.property-assignees').exists()).toBe(false)
		expect(wrapper.find('.property-priority').exists()).toBe(false)
		expect(wrapper.find('.property-percent-done').exists()).toBe(false)
		expect(wrapper.find('.property-reminders').exists()).toBe(false)
		expect(wrapper.find('.property-repeat').exists()).toBe(false)
		expect(wrapper.find('.property-color').exists()).toBe(false)

		expect(wrapper.findComponent({name: 'EditAssignees'}).exists()).toBe(false)
		expect(wrapper.find('.assignee-list-stub').exists()).toBe(false)
		expect(wrapper.find('.edit-labels-stub').exists()).toBe(true)
		expect(wrapper.findComponent({name: 'EditLabels'}).props('disabled')).toBe(true)
		expect(wrapper.find('.color-picker-stub').exists()).toBe(false)
		expect(wrapper.findComponent({name: 'Subscription'}).exists()).toBe(false)
	})

	it('renders nothing but the timestamps for read-only users without any property', () => {
		const wrapper = mountProperties({canWrite: false})

		expect(wrapper.find('.property-list').exists()).toBe(false)
		expect(wrapper.find('.created-updated-stub').exists()).toBe(true)
	})

	it('disables label creation for link share sessions', () => {
		auth.isLinkShareAuth = true
		const wrapper = mountProperties()

		expect(wrapper.findComponent({name: 'EditLabels'}).props('creatable')).toBe(false)
		expect(wrapper.findComponent({name: 'Subscription'}).exists()).toBe(false)
	})

	it('saves priority, percent done and reminders through the task model', async () => {
		const wrapper = mountProperties()

		wrapper.findComponent({name: 'PrioritySelect'}).vm.$emit('update:modelValue', 3)
		await flushPromises()
		expect(lastTask(wrapper).priority).toBe(3)
		expect(wrapper.emitted('save')).toHaveLength(1)

		wrapper.findComponent({name: 'PercentDoneSelect'}).vm.$emit('update:modelValue', 0.5)
		await flushPromises()
		expect(lastTask(wrapper).percent_done).toBe(0.5)

		wrapper.findComponent({name: 'Reminders'}).vm.$emit('update:modelValue', [{reminder: '2024-01-01T10:00:00Z'}])
		await flushPromises()
		expect(lastTask(wrapper).reminders).toEqual([{reminder: '2024-01-01T10:00:00Z'}])
		expect(wrapper.emitted('save')).toHaveLength(3)
	})

	it('updates the draft of a date on change and saves it when the picker closes', async () => {
		const wrapper = mountProperties()

		const dueDate = wrapper.findAllComponents({name: 'Datepicker'})[0]!
		dueDate.vm.$emit('update:modelValue', new Date('2024-03-04T10:00:00Z'))
		await flushPromises()

		expect(lastTask(wrapper).due_date).toBe('2024-03-04T10:00:00.000Z')
		expect(wrapper.emitted('save')).toBeUndefined()

		dueDate.vm.$emit('closeOnChange')
		await flushPromises()
		expect(wrapper.emitted('save')).toHaveLength(1)
	})

	it('clears a property through its remove button', async () => {
		const wrapper = mountProperties({task: serverTask({due_date: '2024-01-01T10:00:00Z'})})

		await wrapper.find('.property-due-date .remove').trigger('click')
		await flushPromises()

		expect(lastTask(wrapper).due_date).toBe('')
		expect(wrapper.emitted('save')).toHaveLength(1)
	})

	it('persists the picked color and emits it separately', async () => {
		const wrapper = mountProperties()

		wrapper.findComponent({name: 'ColorPicker'}).vm.$emit('update:modelValue', '#ff0000')
		await flushPromises()

		expect(wrapper.emitted('update:color')).toEqual([['#ff0000']])
		expect(wrapper.emitted('save')).toHaveLength(1)
	})

	it('asks the parent to remove the repeat and change the project', async () => {
		const wrapper = mountProperties({
			task: serverTask({repeat_after: 86400}),
			sections: {moveProject: true, timeTracking: false},
		})

		expect(wrapper.find('.property-move-project').exists()).toBe(true)

		await wrapper.find('.property-repeat .remove').trigger('click')
		expect(wrapper.emitted('removeRepeat')).toHaveLength(1)

		wrapper.findComponent({name: 'ProjectSearch'}).vm.$emit('update:modelValue', {id: 9, title: 'Target'})
		await flushPromises()
		expect(wrapper.emitted('changeProject')).toEqual([[{id: 9, title: 'Target'}]])
	})

	it.each([
		[{repeat_after: 0, repeat_mode: 0}, 'misc.notSet'],
		[{repeat_after: 172800, repeat_mode: 0}, 'task.repeat.summary.days:{"count":2}'],
		[{repeat_after: 0, repeat_mode: 1}, 'task.repeat.monthly'],
		[{repeat_after: 604800, repeat_mode: 2}, 'task.repeat.summary.fromCurrentDate:{"interval":"task.repeat.summary.weeks:{\\"count\\":1}"}'],
		[{repeat_after: 0, repeat_mode: 2}, 'task.repeat.fromCurrentDate'],
	])('summarizes repeat settings %o as %s', (repeat, summary) => {
		const wrapper = mountProperties({task: serverTask(repeat as Partial<ITask>)})

		expect(wrapper.find('.property-repeat .property-value-button').text()).toBe(summary)
	})

	it('opens the repeat editor and saves the new repeat settings', async () => {
		const wrapper = mountProperties({task: serverTask({repeat_after: 86400})})
		const updated = serverTask({repeat_after: 172800 as ITask['repeat_after']})

		await wrapper.find('.property-repeat .property-value-button').trigger('click')
		expect(wrapper.find('.property-editor').exists()).toBe(true)

		wrapper.findComponent({name: 'RepeatAfter'}).vm.$emit('update:modelValue', updated)
		await flushPromises()
		expect(wrapper.emitted('save')?.at(-1)).toEqual([updated])
	})

	it('focuses properties when their shortcut is triggered', async () => {
		const wrapper = mountProperties()

		;(wrapper.vm as unknown as {focusField: (name: string) => void}).focusField('dueDate')
		await flushPromises()
		expect(openDatepicker).toHaveBeenCalledOnce()

		;(wrapper.vm as unknown as {focusField: (name: string) => void}).focusField('labels')
		await flushPromises()
		expect(document.activeElement).toBe(wrapper.find('.labels-input').element)
	})

	it('toggles the subscription through the parent mutation', async () => {
		const wrapper = mountProperties()

		await wrapper.find('.subscription-stub').trigger('click')

		expect(wrapper.emitted('toggleSubscription')).toEqual([[true]])
	})
})

describe('withAutoEndDate', () => {
	it('uses the due date as the end date when only start and due dates are set', () => {
		const task = serverTask({
			start_date: '2024-01-01T10:00:00Z',
			due_date: '2024-01-05T10:00:00Z',
		})

		expect(withAutoEndDate(task).end_date).toBe('2024-01-05T10:00:00Z')
	})

	it('keeps an explicit end date', () => {
		const task = serverTask({
			start_date: '2024-01-01T10:00:00Z',
			due_date: '2024-01-05T10:00:00Z',
			end_date: '2024-01-03T10:00:00Z',
		})

		expect(withAutoEndDate(task).end_date).toBe('2024-01-03T10:00:00Z')
	})

	it('does not invent an end date without both other dates', () => {
		expect(withAutoEndDate(serverTask({due_date: '2024-01-05T10:00:00Z'})).end_date).toBe('')
		expect(withAutoEndDate(serverTask()).end_date).toBe('')
	})
})
