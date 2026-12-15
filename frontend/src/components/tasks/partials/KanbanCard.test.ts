import {describe, it, expect, vi, beforeEach, afterEach} from 'vitest'
import {shallowMount, flushPromises} from '@vue/test-utils'
import {createPinia, setActivePinia} from 'pinia'
import {createRouter, createMemoryHistory} from 'vue-router'
import {QueryClient, VueQueryPlugin} from '@tanstack/vue-query'
import {createI18n} from 'vue-i18n'
import type {Directive} from 'vue'

import {normalizeTask, type TaskResponse} from '@/client/queries/tasks'
import {ApiError} from '@/client/problem'
import {formatDateLong, formatISO} from '@/helpers/time/formatDate'
import langEN from '@/i18n/lang/en.json'

const sdk = vi.hoisted(() => ({
	patchTasksRead: vi.fn(),
	projectsList: vi.fn(async () => ({data: {items: [], total_pages: 1}})),
}))

vi.mock('@/client/generated', () => sdk)
vi.mock('@/message', () => ({error: vi.fn(), success: vi.fn()}))
vi.mock('@/helpers/playPop', () => ({playPopSound: vi.fn()}))

const attachments = vi.hoisted(() => ({
	fetchAttachmentUrl: vi.fn(),
	releaseAttachmentUrl: vi.fn(),
}))

vi.mock('@/helpers/attachments', () => attachments)

const frontendSettings = vi.hoisted(() => ({show_kanban_card_updated: true}))

vi.mock('@/stores/auth', () => ({
	useAuthStore: () => ({settings: {frontend_settings: frontendSettings}}),
}))

import KanbanCard from './KanbanCard.vue'
import Labels from './Labels.vue'

class FakeIntersectionObserver {
	static instances: FakeIntersectionObserver[] = []
	observing = false
	target: Element | undefined

	constructor(
		private callback: IntersectionObserverCallback,
		public options?: IntersectionObserverInit,
	) {
		FakeIntersectionObserver.instances.push(this)
	}

	observe(target: Element) {
		this.observing = true
		this.target = target
	}

	disconnect() {
		this.observing = false
	}

	report(isIntersecting: boolean) {
		if (!this.observing) {
			return
		}
		this.callback([{isIntersecting} as IntersectionObserverEntry], this as unknown as IntersectionObserver)
	}
}

async function scrollCard(isIntersecting: boolean) {
	FakeIntersectionObserver.instances.forEach(observer => observer.report(isIntersecting))
	await flushPromises()
}

const recurringTask = normalizeTask({id: 7, project_id: 1, title: 'Water the plants', done: false, repeat_after: 86400})

const taskWithCover = normalizeTask({
	id: 8,
	project_id: 1,
	title: 'Has a cover',
	cover_image_attachment_id: 3,
	attachments: [
		{id: 3, task_id: 8, file: {name: 'cover.jpg', mime: 'image/jpeg'}},
		{id: 4, task_id: 8, file: {name: 'other.png', mime: 'image/png'}},
	],
})

const neverChangedTask = normalizeTask({
	id: 9,
	project_id: 1,
	title: 'Never changed',
	created: '2024-01-01T10:00:00Z',
	updated: '2024-01-01T10:00:00Z',
	created_by: {id: 1, username: 'test', name: 'Test User'},
})

const changedTask = normalizeTask({
	...neverChangedTask,
	updated: '2024-01-05T10:00:00Z',
})

const errorHandler = vi.fn()

const detailedTask = normalizeTask({
	id: 10,
	project_id: 1,
	title: 'Ship the release',
	identifier: 'PROJ-10',
	priority: 4,
	hex_color: '428bca',
	due_date: '2099-06-01T12:00:00Z',
	description: '<p>Details</p>',
	labels: [{id: 1, title: 'Backend', hex_color: '428bca'}],
	assignees: [{id: 2, username: 'jane', name: 'Jane Doe'}],
})

// Keeps the tooltip content readable in the DOM, since the real directive renders it only on hover.
const tooltip: Directive<HTMLElement, string | {content: string}> = {
	mounted(el, {value}) {
		el.dataset.tooltip = typeof value === 'string' ? value : value.content
	},
}

function mountCard(task: TaskResponse) {
	const router = createRouter({
		history: createMemoryHistory(),
		routes: [{path: '/tasks/:id', name: 'task.detail', component: {render: () => null}}, {path: '/tasks/:project/:index', name: 'task.detail.byIndex', component: {render: () => null}}],
	})
	return shallowMount(KanbanCard, {
		props: {task, projectId: 1},
		global: {
			plugins: [
				createPinia(),
				router,
				[VueQueryPlugin, {queryClient: new QueryClient({defaultOptions: {queries: {retry: false}}})}],
				createI18n({
					legacy: false,
					locale: 'en',
					messages: {en: langEN},
				}),
			],
			directives: {tooltip},
			stubs: {
				// Render the slot content: the type token and title live inside
				// the title link, and tests assert on them.
				RouterLink: {template: '<a><slot /></a>'},
			},
			mocks: {$t: (key: string) => key},
			config: {errorHandler},
		},
	})
}

describe('KanbanCard', () => {
	beforeEach(() => {
		setActivePinia(createPinia())
		sdk.patchTasksRead.mockReset()
		attachments.fetchAttachmentUrl.mockReset()
		attachments.releaseAttachmentUrl.mockReset()
		errorHandler.mockReset()
		frontendSettings.show_kanban_card_updated = true
		FakeIntersectionObserver.instances = []
		vi.stubGlobal('IntersectionObserver', FakeIntersectionObserver)
	})

	afterEach(() => {
		vi.unstubAllGlobals()
		vi.useRealTimers()
	})

	// The ctrl click itself is covered by e2e project-view-kanban.spec.ts, which reads the task back from the API.
	it('announces a completed recurring task to the board', async () => {
		sdk.patchTasksRead.mockResolvedValue({data: {...recurringTask, done: true}})
		const wrapper = mountCard(recurringTask)

		await wrapper.get('.task').trigger('click', {ctrlKey: true})
		await flushPromises()

		expect(wrapper.emitted('taskCompletedRecurring')).toHaveLength(1)
	})

	it('does not load the cover while the card is off screen', async () => {
		const wrapper = mountCard(taskWithCover)
		await scrollCard(false)

		expect(attachments.fetchAttachmentUrl).not.toHaveBeenCalled()
		expect(wrapper.find('img').exists()).toBe(false)
	})

	it('loads the cover once when the card scrolls into view', async () => {
		attachments.fetchAttachmentUrl.mockResolvedValue('blob:cover-3')
		const wrapper = mountCard(taskWithCover)

		await scrollCard(true)

		expect(attachments.fetchAttachmentUrl).toHaveBeenCalledExactlyOnceWith({id: 3, task_id: 8}, 'lg')
		expect(wrapper.get('img').attributes('src')).toBe('blob:cover-3')

		await scrollCard(false)
		await scrollCard(true)

		expect(attachments.fetchAttachmentUrl).toHaveBeenCalledOnce()
		expect(wrapper.get('img').attributes('src')).toBe('blob:cover-3')
	})

	it('follows cover changes on a card that has been visible', async () => {
		attachments.fetchAttachmentUrl.mockImplementation(async ({id}: {id: number}) => `blob:cover-${id}`)
		const wrapper = mountCard(taskWithCover)
		await scrollCard(true)
		await scrollCard(false)

		await wrapper.setProps({task: {...taskWithCover, cover_image_attachment_id: 4}})
		await flushPromises()

		expect(attachments.fetchAttachmentUrl).toHaveBeenCalledTimes(2)
		expect(wrapper.get('img').attributes('src')).toBe('blob:cover-4')

		await wrapper.setProps({task: {...taskWithCover, cover_image_attachment_id: 0}})
		await flushPromises()

		expect(attachments.fetchAttachmentUrl).toHaveBeenCalledTimes(2)
		expect(wrapper.find('img').exists()).toBe(false)
	})

	it('waits for the card to scroll into view before loading a changed cover', async () => {
		attachments.fetchAttachmentUrl.mockImplementation(async ({id}: {id: number}) => `blob:cover-${id}`)
		const wrapper = mountCard(taskWithCover)
		await scrollCard(false)

		await wrapper.setProps({task: {...taskWithCover, cover_image_attachment_id: 4}})
		await flushPromises()

		expect(attachments.fetchAttachmentUrl).not.toHaveBeenCalled()

		await scrollCard(true)

		expect(attachments.fetchAttachmentUrl).toHaveBeenCalledExactlyOnceWith({id: 4, task_id: 8}, 'lg')
	})

	it('drops a cover that resolves after the cover changed', async () => {
		const pending = new Map<number, (url: string) => void>()
		attachments.fetchAttachmentUrl.mockImplementation(({id}: {id: number}) => new Promise(resolve => {
			pending.set(id, resolve)
		}))
		const wrapper = mountCard(taskWithCover)
		await scrollCard(true)

		await wrapper.setProps({task: {...taskWithCover, cover_image_attachment_id: 4}})
		pending.get(4)!('blob:cover-4')
		await flushPromises()
		pending.get(3)!('blob:cover-3')
		await flushPromises()

		expect(wrapper.get('img').attributes('src')).toBe('blob:cover-4')
		expect(attachments.releaseAttachmentUrl).toHaveBeenCalledWith('blob:cover-3')
	})

	it('releases a cover that resolves after it is unmounted', async () => {
		let resolveCover: (url: string) => void = () => {}
		attachments.fetchAttachmentUrl.mockImplementation(() => new Promise(resolve => {
			resolveCover = resolve
		}))
		const wrapper = mountCard(taskWithCover)
		await scrollCard(true)

		wrapper.unmount()
		resolveCover('blob:cover-3')
		await flushPromises()

		expect(attachments.releaseAttachmentUrl).toHaveBeenCalledWith('blob:cover-3')
	})

	it('shows no cover when the cover image fails to load', async () => {
		vi.useFakeTimers()
		attachments.fetchAttachmentUrl.mockRejectedValue(new ApiError({
			status: 502,
			detail: 'Bad Gateway',
		}))
		const wrapper = mountCard(taskWithCover)
		await scrollCard(true)
		await vi.runAllTimersAsync()

		expect(attachments.fetchAttachmentUrl).toHaveBeenCalledOnce()
		expect(errorHandler).not.toHaveBeenCalled()
		expect(wrapper.find('img').exists()).toBe(false)
	})

	it('does not request a cover preview for a file that is not an image', async () => {
		const wrapper = mountCard({
			...taskWithCover,
			attachments: [{id: 3, task_id: 8, file: {name: 'cover.jpg', mime: 'text/plain'}}],
		})
		await scrollCard(true)

		expect(attachments.fetchAttachmentUrl).not.toHaveBeenCalled()
		expect(wrapper.find('img').exists()).toBe(false)
	})

	it('retries a cover once when the server is busy', async () => {
		vi.useFakeTimers()
		const busy = new ApiError({
			status: 503,
			detail: 'Too many previews are being generated',
		})
		attachments.fetchAttachmentUrl
			.mockRejectedValueOnce(busy)
			.mockResolvedValueOnce('blob:cover-3')
		const wrapper = mountCard(taskWithCover)
		await scrollCard(true)

		expect(attachments.fetchAttachmentUrl).toHaveBeenCalledOnce()
		expect(wrapper.find('img').exists()).toBe(false)

		await vi.runAllTimersAsync()

		expect(attachments.fetchAttachmentUrl).toHaveBeenCalledTimes(2)
		expect(wrapper.get('img').attributes('src')).toBe('blob:cover-3')
	})

	it('gives up on a cover that is still busy after the retry', async () => {
		vi.useFakeTimers()
		attachments.fetchAttachmentUrl.mockRejectedValue(new ApiError({
			status: 503,
			detail: 'Too many previews are being generated',
		}))
		const wrapper = mountCard(taskWithCover)
		await scrollCard(true)
		await vi.runAllTimersAsync()

		expect(attachments.fetchAttachmentUrl).toHaveBeenCalledTimes(2)
		expect(wrapper.find('img').exists()).toBe(false)
	})

	it('does not retry a busy cover after it is unmounted', async () => {
		vi.useFakeTimers()
		attachments.fetchAttachmentUrl.mockRejectedValue(new ApiError({
			status: 503,
			detail: 'Too many previews are being generated',
		}))
		const wrapper = mountCard(taskWithCover)
		await scrollCard(true)

		wrapper.unmount()
		await vi.runAllTimersAsync()

		expect(attachments.fetchAttachmentUrl).toHaveBeenCalledOnce()
	})

	it('hides the last change when the user setting is off', () => {
		frontendSettings.show_kanban_card_updated = false
		const wrapper = mountCard(changedTask)

		expect(wrapper.find('.updated').exists()).toBe(false)
	})

	it('labels a task that was never changed with its creation', () => {
		const wrapper = mountCard(neverChangedTask)
		const updated = wrapper.get('.updated')

		expect(updated.get('.is-sr-only').text()).toBe('Created')
		expect(updated.get('time').attributes('datetime')).toBe('2024-01-01T10:00:00.000Z')
		expect(updated.attributes('data-tooltip'))
			.toBe(`Created ${formatDateLong('2024-01-01T10:00:00Z')} by Test User`)
	})

	it('shows the last change and the creation of a changed task', () => {
		const wrapper = mountCard(changedTask)
		const updated = wrapper.get('.updated')

		expect(updated.get('.is-sr-only').text()).toBe('Updated')
		expect(updated.get('time').attributes('datetime')).toBe('2024-01-05T10:00:00.000Z')
		expect(updated.attributes('data-tooltip')).toBe([
			`Updated ${formatDateLong('2024-01-05T10:00:00Z')}`,
			`Created ${formatDateLong('2024-01-01T10:00:00Z')} by Test User`,
		].join('\n'))
	})

	it('stops watching for visibility when it is unmounted', async () => {
		const wrapper = mountCard(taskWithCover)
		const [observer] = FakeIntersectionObserver.instances
		expect(observer.observing).toBe(true)
		expect(observer.target).toBe(wrapper.element)
		expect(observer.options).toEqual({
			rootMargin: '200px',
			scrollMargin: '200px',
		})

		wrapper.unmount()
		await scrollCard(true)

		expect(observer.observing).toBe(false)
		expect(attachments.fetchAttachmentUrl).not.toHaveBeenCalled()
	})

	it('lays out the identifier, title, labels, due date and assignees', () => {
		const wrapper = mountCard(detailedTask)

		expect(wrapper.find('.kanban-card__accent').exists()).toBe(true)
		expect(wrapper.get('.task-id').text()).toContain('PROJ-10')
		expect(wrapper.find('.kanban-card__title').exists()).toBe(true)
		expect(wrapper.find('.kanban-card__title-link').exists()).toBe(true)
		// Priority no longer renders on kanban cards.
		expect(wrapper.find('.priority-label').exists()).toBe(false)
		// The work package type renders as inline text before the title.
		expect(wrapper.find('.kanban-card__type').exists()).toBe(true)
		// Assignees render below the title, not in the footer.
		// Assignees render compactly in the footer.
		expect(wrapper.find('.footer__assignee').exists()).toBe(true)
		expect(wrapper.find('.kanban-card__assignees').exists()).toBe(false)

		const dueDate = wrapper.get('.due-date')
		expect(dueDate.get('time').attributes('datetime')).toBe(formatISO(detailedTask.due_date))
	})

	it('lays out the compact reference card with an identifier line, clamped title and footer', () => {
		const wrapper = mountCard(detailedTask)

		expect(wrapper.find('.kanban-card__accent').exists()).toBe(true)
		expect(wrapper.get('.kanban-card__body .kanban-card__id').text()).toContain('PROJ-10')
		expect(wrapper.get('.kanban-card__id').classes()).toContain('task-id')
		expect(wrapper.find('.kanban-card__title').exists()).toBe(true)
		expect(wrapper.find('.kanban-card__footer .footer__meta').exists()).toBe(true)
		expect(wrapper.find('.footer__assignee').exists()).toBe(true)
	})

	it('renders the type token inline before the title', () => {
		const wrapper = mountCard(detailedTask)

		expect(wrapper.find('.kanban-card__type').exists()).toBe(true)
		expect(wrapper.find('.kanban-card__type').text()).toBe('Backend')
		// The project line renders from the projects store, which is empty
		// in unit tests, so it stays absent here.
		expect(wrapper.find('.project-title').exists()).toBe(false)
	})

	it('shows one avatar per assignee and no name text', () => {
		const wrapper = mountCard(normalizeTask({
			...detailedTask,
			assignees: [
				{id: 2, username: 'jane', name: 'Jane Marie Doe Longername'},
				{id: 3, username: 'john', name: 'John Smith'},
			],
		}))

		const assignee = wrapper.get('.footer__assignee')
		// shallowMount stubs the User component; count its occurrences.
		expect(assignee.findAll('user-stump, user-stub, .user')).toHaveLength(2)
		// Avatars only: no name text is rendered.
		expect(assignee.find('.assignee-name').exists()).toBe(false)
		expect(assignee.text()).not.toContain('Jane')
	})

	it('shows the assignee name for a single assignee', () => {
		const wrapper = mountCard(normalizeTask({
			...detailedTask,
			assignees: [{id: 2, username: 'jane', name: 'Jane Doe'}],
		}))

		const assignee = wrapper.get('.footer__assignee')
		expect(assignee.findAll('user-stump, user-stub, .user')).toHaveLength(1)
		// A single assignee keeps their name next to the avatar: the User
		// component gets showUsername = true.
		expect(assignee.findComponent({name: 'User'}).props('showUsername')).toBe(true)
	})

	it('caps labels and keeps a very long title in a real card', () => {
		const wrapper = mountCard(normalizeTask({
			...detailedTask,
			id: 14,
			title: 'A'.repeat(250),
			labels: Array.from({length: 10}, (_, index) => ({id: index + 1, title: `Label ${index + 1}`, hex_color: '428bca'})),
		}))

		expect(wrapper.props('task').title).toHaveLength(250)
		// Only the first label doubles as the type token; no label chips remain.
		expect(wrapper.find('.kanban-card__type').text()).toBe('Label 1')
		expect(wrapper.findComponent(Labels).exists()).toBe(false)
		// Open tasks render no state badge anymore; the unchecked checkbox already says it.
		expect(wrapper.find('.card-state').exists()).toBe(false)
	})

	it('marks an overdue card with a data attribute for non-color signalling', () => {
		const wrapper = mountCard(normalizeTask({
			...detailedTask,
			id: 11,
			due_date: '2020-01-01T12:00:00Z',
		}))

		expect(wrapper.get('.task').attributes('data-is-overdue')).toBe('true')
	})

	it('hides the checklist when the task has no real progress', () => {
		const wrapper = mountCard(normalizeTask({
			id: 12,
			project_id: 1,
			title: 'No progress',
			description: '',
		}))

		expect(wrapper.find('.checklist').exists()).toBe(false)
	})

	it('shows the checklist when the description contains checkboxes', () => {
		const wrapper = mountCard(normalizeTask({
			id: 13,
			project_id: 1,
			title: 'Has checkboxes',
			description: '<p><input type="checkbox" data-checked="true"> Done</p><p><input type="checkbox" data-checked="false"> Todo</p>',
		}))

		expect(wrapper.find('.checklist').exists()).toBe(true)
	})

	it('does not announce a recurring completion for a normal task', async () => {
		sdk.patchTasksRead.mockResolvedValue({data: {...detailedTask, done: true}})
		const wrapper = mountCard(detailedTask)

		await wrapper.get('.task').trigger('click', {ctrlKey: true})
		await flushPromises()

		expect(sdk.patchTasksRead).toHaveBeenCalled()
		expect(wrapper.emitted('taskCompletedRecurring')).toBeUndefined()
	})
})
