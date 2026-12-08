import {enableAutoUnmount, mount} from '@vue/test-utils'
import {afterEach, describe, expect, it, vi} from 'vitest'
import {nextTick} from 'vue'

vi.mock('vue-i18n', async importOriginal => ({
	...await importOriginal<typeof import('vue-i18n')>(),
	useI18n: () => ({t: (key: string) => key}),
}))

import TaskSidePeek from './TaskSidePeek.vue'

enableAutoUnmount(afterEach)

const stubs = {
	BaseButton: {template: '<button v-bind="$attrs"><slot /></button>'},
	Icon: true,
}

function mountPeek(props: Record<string, unknown> = {}) {
	return mount(TaskSidePeek, {
		attachTo: document.body,
		props: {label: 'Task detail', taskId: 7, ...props},
		global: {
			mocks: {$t: (key: string) => key},
			stubs,
		},
		slots: {default: '<p class="peek-content">detail</p>'},
	})
}

describe('TaskSidePeek', () => {
	it('renders the detail content in a labelled drawer', () => {
		const wrapper = mountPeek()

		expect(wrapper.find('.peek-content').exists()).toBe(true)
		const panel = wrapper.get('.task-side-peek__panel')
		expect(panel.attributes('role')).toBe('dialog')
		expect(panel.attributes('aria-label')).toBe('Task detail')
	})

	it('focuses the drawer when it opens and returns focus to the trigger on close', async () => {
		const trigger = document.createElement('button')
		trigger.className = 'row-trigger'
		document.body.append(trigger)
		trigger.focus()

		const wrapper = mountPeek()
		await nextTick()

		const panel = wrapper.get('.task-side-peek__panel')
		expect(document.activeElement).toBe(panel.element)

		wrapper.unmount()

		expect(document.activeElement).toBe(trigger)
		trigger.remove()
	})

	it('falls back to the row of the peeked task when the original trigger is gone', async () => {
		const row = document.createElement('div')
		row.dataset.taskId = '7'
		const link = document.createElement('a')
		link.className = 'task-link'
		link.href = '/tasks/7'
		row.append(link)
		document.body.append(row)

		const wrapper = mountPeek()
		await nextTick()

		wrapper.unmount()

		expect(document.activeElement).toBe(link)
		row.remove()
	})

	it('emits close from the close button', async () => {
		const wrapper = mountPeek()

		await wrapper.get('.task-side-peek__close').trigger('click')

		expect(wrapper.emitted('close')).toHaveLength(1)
	})

	it('emits close on Escape', async () => {
		const wrapper = mountPeek()

		document.dispatchEvent(new KeyboardEvent('keydown', {key: 'Escape', bubbles: true}))

		expect(wrapper.emitted('close')).toHaveLength(1)
	})

	it('ignores Escape already handled by an open popup', async () => {
		const wrapper = mountPeek()

		const event = new KeyboardEvent('keydown', {key: 'Escape', bubbles: true, cancelable: true})
		event.preventDefault()
		document.dispatchEvent(event)

		expect(wrapper.emitted('close')).toBeUndefined()
	})

	it('expands to the full width and back', async () => {
		const wrapper = mountPeek()
		const toggle = wrapper.get('.task-side-peek__expand')

		expect(wrapper.get('.task-side-peek').classes()).not.toContain('is-expanded')
		expect(toggle.attributes('aria-expanded')).toBe('false')

		await toggle.trigger('click')

		expect(wrapper.get('.task-side-peek').classes()).toContain('is-expanded')
		expect(toggle.attributes('aria-expanded')).toBe('true')

		await toggle.trigger('click')

		expect(wrapper.get('.task-side-peek').classes()).not.toContain('is-expanded')
	})
})
