import {enableAutoUnmount, flushPromises, mount} from '@vue/test-utils'
import {afterEach, beforeEach, describe, expect, it, vi} from 'vitest'
import {createMemoryHistory, createRouter} from 'vue-router'
import {createPinia} from 'pinia'
import {QueryClient, VueQueryPlugin} from '@tanstack/vue-query'

const addLabel = vi.hoisted(() => ({mutateAsync: vi.fn(), isPending: {value: false}}))
const updateTask = vi.hoisted(() => ({mutateAsync: vi.fn(), isPending: {value: false}}))
const createLabel = vi.hoisted(() => ({mutateAsync: vi.fn(), isPending: {value: false}}))
const message = vi.hoisted(() => ({error: vi.fn(), success: vi.fn()}))

vi.mock('@/client/queries/taskMutations', async importOriginal => ({
	...await importOriginal<typeof import('@/client/queries/taskMutations')>(),
	useAddTaskLabelMutation: () => addLabel,
	useUpdateTaskMutation: () => updateTask,
}))

vi.mock('@/client/queries/labels', async importOriginal => ({
	...await importOriginal<typeof import('@/client/queries/labels')>(),
	useCreateLabelMutation: () => createLabel,
}))

vi.mock('@/message', () => ({
	error: message.error,
	success: message.success,
}))

vi.mock('vue-i18n', async importOriginal => ({
	...await importOriginal<typeof import('vue-i18n')>(),
	useI18n: () => ({t: (key: string) => key}),
}))

import TaskTypeCombobox from './TaskTypeCombobox.vue'
import type {Task as ITask} from '@/client/generated'

enableAutoUnmount(afterEach)

function makeTask(overrides: Record<string, unknown> = {}): ITask {
	return {
		id: 1,
		title: 'Phase 1 — Foundations',
		labels: [],
		related_tasks: {},
		...overrides,
	} as ITask
}

const epicLabel = {id: 11, title: 'Epic', hex_color: '#2563eb'}
const featureLabel = {id: 12, title: 'Feature', hex_color: '#2563eb'}

async function mountCombobox(taskOverrides: Record<string, unknown> = {}, canWrite = true) {
	const router = createRouter({
		history: createMemoryHistory(),
		routes: [
			{path: '/', component: {render: () => null}},
			{path: '/tasks/:id', name: 'task.detail', component: {render: () => null}},
		],
	})
	await router.push('/')

	const wrapper = mount(TaskTypeCombobox, {
		attachTo: document.body,
		props: {
			task: makeTask(taskOverrides),
			canWrite,
		},
		global: {
			plugins: [router, createPinia(), [VueQueryPlugin, {queryClient: new QueryClient({defaultOptions: {queries: {retry: false}}})}]],
			mocks: {$t: (key: string) => key},
			stubs: {Icon: true},
			directives: {tooltip: () => {}},
		},
	})
	await flushPromises()
	return wrapper
}

describe('TaskTypeCombobox', () => {
	beforeEach(() => {
		addLabel.mutateAsync.mockReset()
		addLabel.mutateAsync.mockImplementation(async ({label}) => label)
		updateTask.mutateAsync.mockReset()
		updateTask.mutateAsync.mockImplementation(async (input: ITask) => input)
		createLabel.mutateAsync.mockReset()
		createLabel.mutateAsync.mockImplementation(async (input: {title: string, hex_color: string}) => ({
			id: 99,
			title: input.title,
			hex_color: input.hex_color,
		}))
		message.error.mockClear()
		message.success.mockClear()
	})

	it('shows the current type label before the title', async () => {
		const wrapper = await mountCombobox({labels: [epicLabel]})
		expect(wrapper.find('.task-type').text()).toBe('Epic')
	})

	it('shows the placeholder when the task has no type label', async () => {
		const wrapper = await mountCombobox()
		expect(wrapper.find('.task-type').text()).toBe('task.detail.type')
		expect(wrapper.find('.task-type').classes()).toContain('is-empty')
	})

	it('selects a type from the predefined list and persists it as the task label', async () => {
		const wrapper = await mountCombobox()
		await wrapper.find('.task-type-trigger').trigger('click')
		await flushPromises()

		const options = wrapper.findAll('.task-type-option')
		expect(options).toHaveLength(7)

		await options.find(option => option.text() === 'Epic')!.trigger('click')
		await flushPromises()

		expect(addLabel.mutateAsync).toHaveBeenCalledTimes(1)
		expect(addLabel.mutateAsync.mock.calls[0][0]).toMatchObject({taskId: 1, label: {title: 'Epic'}})
		expect(message.success).toHaveBeenCalled()
	})

	it('shows the check icon next to the selected option', async () => {
		const wrapper = await mountCombobox({labels: [epicLabel]})
		await wrapper.find('.task-type-trigger').trigger('click')
		await flushPromises()

		const selected = wrapper.find('.task-type-option.is-selected')
		expect(selected.exists()).toBe(true)
		expect(selected.text()).toBe('Epic')
	})

	it('replaces a different type instead of stacking labels', async () => {
		const wrapper = await mountCombobox({labels: [featureLabel]})
		await wrapper.find('.task-type-trigger').trigger('click')
		await flushPromises()

		await wrapper.findAll('.task-type-option').find(option => option.text() === 'Epic')!.trigger('click')
		await flushPromises()

		expect(addLabel.mutateAsync).toHaveBeenCalledTimes(1)
		expect(addLabel.mutateAsync.mock.calls[0][0].label).toMatchObject({title: 'Epic'})
	})

	it('strips the legacy title prefix when the matching type is picked', async () => {
		const wrapper = await mountCombobox({title: '[EPIC] Phase 1 — Foundations'})
		await wrapper.find('.task-type-trigger').trigger('click')
		await flushPromises()

		await wrapper.findAll('.task-type-option').find(option => option.text() === 'Epic')!.trigger('click')
		await flushPromises()

		expect(updateTask.mutateAsync).toHaveBeenCalledTimes(1)
		expect(updateTask.mutateAsync.mock.calls[0][0]).toMatchObject({id: 1, title: 'Phase 1 — Foundations'})
	})

	it('keeps the title untouched when the prefix names another type', async () => {
		const wrapper = await mountCombobox({title: '[EPIC] Phase 1 — Foundations'})
		await wrapper.find('.task-type-trigger').trigger('click')
		await flushPromises()

		await wrapper.findAll('.task-type-option').find(option => option.text() === 'Feature')!.trigger('click')
		await flushPromises()

		expect(updateTask.mutateAsync).not.toHaveBeenCalled()
	})

	it('does nothing for read-only users', async () => {
		const wrapper = await mountCombobox({}, false)
		await wrapper.find('.task-type-trigger').trigger('click')
		await flushPromises()

		expect(wrapper.find('.task-type-options').exists()).toBe(false)
	})

	it('reports errors instead of crashing', async () => {
		addLabel.mutateAsync.mockRejectedValue(new Error('boom'))
		const wrapper = await mountCombobox()
		await wrapper.find('.task-type-trigger').trigger('click')
		await flushPromises()

		await wrapper.findAll('.task-type-option').find(option => option.text() === 'Epic')!.trigger('click')
		await flushPromises()

		expect(message.error).toHaveBeenCalled()
		expect(message.success).not.toHaveBeenCalled()
	})
})
