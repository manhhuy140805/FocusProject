import {enableAutoUnmount, flushPromises, mount} from '@vue/test-utils'
import {afterEach, beforeEach, describe, expect, it, vi} from 'vitest'
import {createMemoryHistory, createRouter} from 'vue-router'

const copy = vi.hoisted(() => vi.fn(async (_text: string) => {}))
vi.mock('@/composables/useCopyToClipboard', () => ({useCopyToClipboard: () => copy}))

const message = vi.hoisted(() => ({success: vi.fn(), error: vi.fn()}))
vi.mock('@/message', () => message)

const projects = vi.hoisted(() => ({} as Record<number, {id: number, title: string}>))
const getAncestors = vi.hoisted(() => vi.fn())
vi.mock('@/composables/useProjects', () => ({
	useProjects: () => ({projects, getAncestors}),
}))
vi.mock('@/helpers/getProjectTitle', () => ({
	getProjectTitle: (project: {title: string}) => project.title,
}))
vi.mock('vue-i18n', async importOriginal => ({
	...await importOriginal<typeof import('vue-i18n')>(),
	useI18n: () => ({t: (key: string) => key}),
}))

import TaskHeader from './TaskHeader.vue'
import type {Task as ITask} from '@/client/generated'

enableAutoUnmount(afterEach)

const task: ITask = {
	id: 42,
	index: 7,
	identifier: 'TEST',
	title: 'A task',
	description: '',
	done: false,
	is_favorite: false,
	project_id: 7,
}

const stubs = {
	BaseButton: {template: '<button><slot /></button>'},
	Heading: {
		props: ['task', 'canWrite', 'hasClose'],
		template: '<div class="heading" :data-can-write="String(canWrite)" :data-has-close="String(hasClose)"><span class="title task-id">{{ task.id }}</span></div>',
	},
	BucketSelect: {
		props: ['task', 'canWrite'],
		template: '<span class="bucket-select" :data-can-write="String(canWrite)" />',
	},
	ChecklistSummary: {template: '<span class="checklist-summary" />'},
	TaskSubscription: {
		emits: ['toggle'],
		template: '<button class="subscription" @click="$emit(\'toggle\', true)">subscribe</button>',
	},
	Dropdown: {
		template: '<div class="dropdown"><slot name="trigger" :toggleOpen="() => {}" :open="false" /><slot :close="() => {}" /></div>',
	},
	DropdownItem: {
		emits: ['click'],
		template: '<button class="dropdown-item" @click="$emit(\'click\')"><slot /></button>',
	},
	Icon: true,
}

const directives = {
	tooltip: () => {},
	shortcut: () => {},
	cy: (el: HTMLElement, binding: {value: string}) => el.setAttribute('data-cy', binding.value),
}

async function mountHeader(overrides: Record<string, unknown> = {}) {
	const router = createRouter({
		history: createMemoryHistory(),
		routes: [
			{path: '/', component: {render: () => null}},
			{path: '/tasks/:id', name: 'task.detail', component: {render: () => null}},
			{path: '/projects/:projectId', name: 'project.index', component: {render: () => null}},
		],
	})
	await router.push('/')

	return mount(TaskHeader, {
		props: {
			task: {...task, ...(overrides.task as Record<string, unknown> ?? {})},
			canWrite: true,
			isModal: false,
			panelCollapsed: false,
			timeTrackingEnabled: true,
			...(overrides.props as Record<string, unknown> ?? {}),
		},
		global: {
			plugins: [router],
			stubs,
			directives,
			mocks: {$t: (key: string) => key},
		},
	})
}

describe('TaskHeader', () => {
	beforeEach(() => {
		copy.mockClear()
		message.success.mockClear()
		projects[5] = {id: 5, title: 'Parent'}
		projects[7] = {id: 7, title: 'Child'}
		getAncestors.mockReturnValue([projects[5], projects[7]])
	})

	it('renders back navigation, breadcrumbs, title, copy link, and quick actions', async () => {
		const wrapper = await mountHeader()

		expect(wrapper.find('.back-button').exists()).toBe(true)
		expect(wrapper.find('nav.subtitle').text()).toContain('Parent')
		expect(wrapper.find('nav.subtitle').text()).toContain('Child')
		expect(wrapper.find('.bucket-select').attributes('data-can-write')).toBe('true')
		expect(wrapper.find('.heading').attributes('data-can-write')).toBe('true')
		expect(wrapper.find('.heading').attributes('data-has-close')).toBe('false')
		expect(wrapper.find('[data-cy="taskDetail.copyLink"]').exists()).toBe(true)
		expect(wrapper.find('.panel-toggle').exists()).toBe(true)
		expect(wrapper.find('.button--mark-done').exists()).toBe(true)
		expect(wrapper.find('.favorite-button').exists()).toBe(true)
		expect(wrapper.find('.task-actions-menu').exists()).toBe(true)
		expect(wrapper.find('[data-cy="taskDetail.moreActions"]').exists()).toBe(true)
		expect(wrapper.find('[data-cy="taskTrackTimeAction"]').exists()).toBe(true)
		expect(wrapper.find('.checklist-summary').exists()).toBe(true)
	})

	it('hides back and panel controls in modal mode', async () => {
		const wrapper = await mountHeader({props: {isModal: true}})

		expect(wrapper.find('.back-button').exists()).toBe(false)
		expect(wrapper.find('.panel-toggle').exists()).toBe(false)
		expect(wrapper.find('.heading').attributes('data-has-close')).toBe('true')
	})

	it('copies the canonical task URL and confirms it', async () => {
		const wrapper = await mountHeader()

		await wrapper.find('[data-cy="taskDetail.copyLink"]').trigger('click')
		await flushPromises()

		expect(copy).toHaveBeenCalledOnce()
		expect(copy.mock.calls[0]![0]).toBe(new URL('/tasks/42', window.location.origin).href)
		expect(message.success).toHaveBeenCalledWith({message: 'task.detail.linkCopied'})
	})

	it('emits navigation and primary quick actions', async () => {
		const wrapper = await mountHeader()

		await wrapper.find('.back-button').trigger('click')
		await wrapper.find('.button--mark-done').trigger('click')
		await wrapper.find('.favorite-button').trigger('click')
		await wrapper.find('.panel-toggle').trigger('click')

		expect(wrapper.emitted('back')).toHaveLength(1)
		expect(wrapper.emitted('toggleDone')).toHaveLength(1)
		expect(wrapper.emitted('toggleFavorite')).toHaveLength(1)
		expect(wrapper.emitted('togglePanel')).toHaveLength(1)
	})

	it('hides write controls when canWrite is false without hiding navigation', async () => {
		const wrapper = await mountHeader({props: {canWrite: false}})

		expect(wrapper.find('.button--mark-done').exists()).toBe(false)
		expect(wrapper.find('.favorite-button').exists()).toBe(false)
		expect(wrapper.find('.task-actions-menu').exists()).toBe(false)
		expect(wrapper.find('.heading').attributes('data-can-write')).toBe('false')
		expect(wrapper.find('.bucket-select').attributes('data-can-write')).toBe('false')
		expect(wrapper.find('.back-button').exists()).toBe(true)
		expect(wrapper.find('[data-cy="taskDetail.copyLink"]').exists()).toBe(true)
		expect(wrapper.find('.panel-toggle').exists()).toBe(true)
	})

	it('emits every more-actions command', async () => {
		const wrapper = await mountHeader()
		const clickItem = async (label: string) => {
			const item = wrapper.findAll('.dropdown-item').find(candidate => candidate.text() === label)
			expect(item, `missing dropdown item ${label}`).toBeDefined()
			await item!.trigger('click')
		}

		await clickItem('task.detail.actions.attachments')
		await clickItem('task.detail.actions.relatedTasks')
		await clickItem('task.detail.actions.timeTracking')
		await clickItem('task.detail.actions.moveProject')
		await clickItem('task.detail.actions.duplicate')
		await clickItem('task.detail.actions.delete')
		await wrapper.find('.subscription').trigger('click')

		expect(wrapper.emitted('openAttachments')).toHaveLength(1)
		expect(wrapper.emitted('openRelatedTasks')).toHaveLength(1)
		expect(wrapper.emitted('openTimeTracking')).toHaveLength(1)
		expect(wrapper.emitted('openMoveProject')).toHaveLength(1)
		expect(wrapper.emitted('duplicate')).toHaveLength(1)
		expect(wrapper.emitted('delete')).toHaveLength(1)
		expect(wrapper.emitted('toggleSubscription')).toEqual([[true]])
	})

	it('hides the time tracking action when the feature is disabled', async () => {
		const wrapper = await mountHeader({props: {timeTrackingEnabled: false}})

		expect(wrapper.find('[data-cy="taskTrackTimeAction"]').exists()).toBe(false)
	})

	it('renders the OpenProject title block, meta line and parent breadcrumb', async () => {
		const wrapper = await mountHeader({
			task: {
				created: '2024-01-01T10:00:00Z',
				created_by: {id: 3, username: 'alice', name: 'Alice'},
				related_tasks: {parenttask: [{id: 9, title: 'Parent work item', project_id: 7}]},
			},
		})

		expect(wrapper.find('.task-header__breadcrumb').exists()).toBe(true)
		expect(wrapper.find('nav.subtitle').text()).toContain('Parent work item')
		expect(wrapper.find('.task-title-block').exists()).toBe(true)
		expect(wrapper.find('.task-title-block .heading').exists()).toBe(true)
		expect(wrapper.find('.task-meta').text()).toContain('#42')
		expect(wrapper.find('.task-meta').text()).toContain('task.detail.created')
		expect(wrapper.find('.task-header__actions [data-cy="taskDetail.copyLink"]').exists()).toBe(true)
	})
})
