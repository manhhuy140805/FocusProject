import {enableAutoUnmount, flushPromises, mount} from '@vue/test-utils'
import {afterEach, beforeEach, describe, expect, it, vi} from 'vitest'
import {createMemoryHistory, createRouter} from 'vue-router'
import {createPinia} from 'pinia'
import {QueryClient, VueQueryPlugin} from '@tanstack/vue-query'

const addLabel = vi.hoisted(() => ({mutateAsync: vi.fn(), isPending: {value: false}}))
const updateTask = vi.hoisted(() => ({mutateAsync: vi.fn(), isPending: {value: false}}))
const message = vi.hoisted(() => ({error: vi.fn(), success: vi.fn()}))
const labelsData = vi.hoisted(() => ({data: [] as Array<{id: number, title: string, hex_color: string}>}))

vi.mock('@/client/queries/taskMutations', async importOriginal => ({
	...await importOriginal<typeof import('@/client/queries/taskMutations')>(),
	useAddTaskLabelMutation: () => addLabel,
	useUpdateTaskMutation: () => updateTask,
}))

vi.mock('@/client/queries/labels', async importOriginal => ({
	...await importOriginal<typeof import('@/client/queries/labels')>(),
	labelsQuery: () => ({queryKey: ['labels'], queryFn: async () => labelsData.data}),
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

const epicLabel = {id: 11, title: 'Epic', hex_color: '#7f23ff'}
const featureLabel = {id: 12, title: 'Feature', hex_color: ''}

function makeTask(overrides: Record<string, unknown> = {}): ITask {
	return {
		id: 1,
		title: 'Phase 1 — Foundations',
		labels: [],
		related_tasks: {},
		...overrides,
	} as ITask
}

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
		labelsData.data = [epicLabel, featureLabel]
		addLabel.mutateAsync.mockReset()
		addLabel.mutateAsync.mockImplementation(async ({label}) => label)
		updateTask.mutateAsync.mockReset()
		updateTask.mutateAsync.mockImplementation(async (input: ITask) => input)
		message.error.mockClear()
		message.success.mockClear()
	})

	it('shows the task\'s current label as the type', async () => {
		const wrapper = await mountCombobox({labels: [epicLabel]})
		expect(wrapper.find('.task-type').text()).toBe('Epic')
	})

	it('shows the placeholder when the task has no label', async () => {
		const wrapper = await mountCombobox()
		expect(wrapper.find('.task-type').text()).toBe('task.detail.type')
		expect(wrapper.find('.task-type').classes()).toContain('is-empty')
	})

	it('offers the existing labels — and only them — as options', async () => {
		const wrapper = await mountCombobox()
		await wrapper.find('.task-type-trigger').trigger('click')
		await flushPromises()

		const options = wrapper.findAll('.task-type-option')
		expect(options).toHaveLength(2)
		expect(options.map(option => option.text())).toEqual(['Epic', 'Feature'])
	})

	it('shows a hint instead of a create action when no labels exist', async () => {
		labelsData.data = []
		const wrapper = await mountCombobox()
		await wrapper.find('.task-type-trigger').trigger('click')
		await flushPromises()

		expect(wrapper.findAll('.task-type-option')).toHaveLength(0)
		expect(wrapper.find('.task-type-options__empty').exists()).toBe(true)
	})

	it('shows the check icon next to the selected label', async () => {
		const wrapper = await mountCombobox({labels: [epicLabel]})
		await wrapper.find('.task-type-trigger').trigger('click')
		await flushPromises()

		const selected = wrapper.find('.task-type-option.is-selected')
		expect(selected.exists()).toBe(true)
		expect(selected.text()).toBe('Epic')
		expect(selected.find('svg').exists()).toBe(true)
	})

	it('persists the picked label through the existing mutation', async () => {
		const wrapper = await mountCombobox()
		await wrapper.find('.task-type-trigger').trigger('click')
		await flushPromises()

		await wrapper.findAll('.task-type-option').find(option => option.text() === 'Epic')!.trigger('click')
		await flushPromises()

		expect(addLabel.mutateAsync).toHaveBeenCalledTimes(1)
		expect(addLabel.mutateAsync.mock.calls[0][0]).toMatchObject({taskId: 1, label: {id: 11, title: 'Epic'}})
		expect(message.success).toHaveBeenCalled()
	})

	it('replaces a different label instead of stacking labels', async () => {
		const wrapper = await mountCombobox({labels: [featureLabel]})
		await wrapper.find('.task-type-trigger').trigger('click')
		await flushPromises()

		await wrapper.findAll('.task-type-option').find(option => option.text() === 'Epic')!.trigger('click')
		await flushPromises()

		expect(addLabel.mutateAsync).toHaveBeenCalledTimes(1)
		expect(addLabel.mutateAsync.mock.calls[0][0].label).toMatchObject({id: 11, title: 'Epic'})
	})

	it('strips the legacy title prefix when the picked label matches it', async () => {
		const wrapper = await mountCombobox({title: '[Epic] Phase 1 — Foundations'})
		await wrapper.find('.task-type-trigger').trigger('click')
		await flushPromises()

		await wrapper.findAll('.task-type-option').find(option => option.text() === 'Epic')!.trigger('click')
		await flushPromises()

		expect(updateTask.mutateAsync).toHaveBeenCalledTimes(1)
		expect(updateTask.mutateAsync.mock.calls[0][0]).toMatchObject({id: 1, title: 'Phase 1 — Foundations'})
	})

	it('keeps the title untouched when the prefix names another label', async () => {
		const wrapper = await mountCombobox({title: '[Epic] Phase 1 — Foundations'})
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
