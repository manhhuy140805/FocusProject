import {createPinia} from 'pinia'
import {QueryClient, VueQueryPlugin} from '@tanstack/vue-query'
import {createI18n} from 'vue-i18n'
import {enableAutoUnmount, flushPromises, mount} from '@vue/test-utils'
import {afterEach, beforeEach, describe, expect, it, vi} from 'vitest'
import {defineComponent, h, nextTick, ref} from 'vue'

import en from '@/i18n/lang/en.json'

const sdk = vi.hoisted(() => ({
	tasksRelationsCreate: vi.fn(),
	tasksRelationsDelete: vi.fn(),
	patchTasksRead: vi.fn(),
	tasksList: vi.fn(),
	projectTasksList: vi.fn(),
}))
vi.mock('@/client/generated', () => sdk)

const quickAdd = vi.hoisted(() => ({createNewTask: vi.fn()}))
vi.mock('@/composables/useQuickAddTask', () => ({
	useQuickAddTask: () => ({createNewTask: quickAdd.createNewTask}),
}))

const projectList = vi.hoisted(() => ({projects: {} as Record<number, {id: number, title: string}>}))
vi.mock('@/composables/useProjects', () => ({
	useProjects: () => projectList,
}))

const message = vi.hoisted(() => ({error: vi.fn(), success: vi.fn()}))
vi.mock('@/message', () => ({
	...message,
	translatedError: (key: string) => new Error(key),
}))

vi.mock('@/stores/auth', () => ({
	useAuthStore: () => ({
		settings: {
			frontend_settings: {
				default_task_relation_type: 'related',
				date_display: 'relative',
				time_format: '24h',
				play_sound_when_done: false,
				quick_add_magic_mode: 'vikunja',
			},
		},
	}),
}))

vi.mock('@/helpers/playPop', () => ({playPopSound: vi.fn()}))

vi.mock('vue-router', async importOriginal => ({
	...await importOriginal<typeof import('vue-router')>(),
	useRoute: () => ({name: 'task.detail', fullPath: '/tasks/1'}),
}))

import RelatedTasks from './RelatedTasks.vue'

enableAutoUnmount(afterEach)

const i18n = createI18n({legacy: false, locale: 'en', messages: {en}})

const server = vi.hoisted(() => ({
	suggestions: [] as Record<string, unknown>[],
	search: [] as Record<string, unknown>[],
}))

function task(overrides: Record<string, unknown> = {}) {
	return {
		id: 1,
		title: 'Task',
		identifier: '',
		index: 1,
		done: false,
		priority: 0,
		project_id: 7,
		due_date: '',
		assignees: [],
		related_tasks: {},
		...overrides,
	}
}

function taskPage(items: Record<string, unknown>[]) {
	return {
		items,
		total: items.length,
		page: 1,
		per_page: 50,
		total_pages: 1,
	}
}

const XButton = defineComponent({
	name: 'XButton',
	emits: ['click'],
	template: '<button class="x-button" @click="$emit(\'click\')"><slot /></button>',
})

const FancyCheckbox = defineComponent({
	name: 'FancyCheckbox',
	props: {
		modelValue: {type: Boolean, default: false},
		disabled: {type: Boolean, default: false},
	},
	emits: ['update:modelValue'],
	template: '<input type="checkbox" class="fancy-checkbox-stub" :checked="modelValue" :disabled="disabled" @change="$emit(\'update:modelValue\', $event.target.checked)" />',
})

const ConfirmationDialog = defineComponent({
	name: 'ConfirmationDialog',
	props: {
		enabled: {type: Boolean, default: false},
		title: {type: String, default: ''},
		message: {type: String, default: ''},
		loading: {type: Boolean, default: false},
	},
	emits: ['confirm', 'cancel'],
	template: `<div v-show="enabled" class="confirmation-dialog-stub" :data-enabled="String(enabled)">
		<button class="confirmation-confirm" @click="$emit('confirm')">confirm</button>
		<button class="confirmation-cancel" @click="$emit('cancel')">cancel</button>
	</div>`,
})

const RouterLink = defineComponent({
	name: 'RouterLink',
	props: {
		to: {type: Object, required: true},
	},
	template: '<a class="router-link-stub"><slot /></a>',
})

const Multiselect = defineComponent({
	name: 'Multiselect',
	props: {
		modelValue: {type: Object, default: null},
		searchResults: {type: Array, default: () => []},
		placeholder: {type: String, default: ''},
		loading: {type: Boolean, default: false},
		createPlaceholder: {type: String, default: 'create'},
	},
	emits: ['update:modelValue', 'search', 'create'],
	setup(props, {emit, slots}) {
		const query = ref('')
		function onInput(event: Event) {
			const target = event.target as HTMLInputElement
			query.value = target.value
			emit('search', query.value)
		}
		return () => h('div', {class: 'multiselect-stub'}, [
			h('span', {class: 'selected-value'}, (props.modelValue as {title?: string} | null)?.title ?? ''),
			h('input', {class: 'multiselect-input', value: query.value, onInput}),
			h('button', {
				class: 'create-option',
				onClick: () => emit('create', query.value),
			}, props.createPlaceholder),
			...(props.searchResults as Record<string, unknown>[]).map(item => h('button', {
				class: 'search-result-button',
				onClick: () => emit('update:modelValue', item),
			}, slots.searchResult ? slots.searchResult({option: item}) : String(item.title ?? ''))),
		])
	},
})

const stubs = {
	Icon: {template: '<span class="icon-stub" />'},
	BaseButton: {template: '<button><slot /></button>'},
	CustomTransition: {template: '<span><slot /></span>'},
	ConfirmationDialog,
	FancyCheckbox,
	Multiselect,
	QuickAddMagic: {template: '<span class="quick-add-magic-stub" />'},
	PriorityLabel: {
		props: ['priority', 'done'],
		template: '<span class="priority-label-stub">{{ priority }}</span>',
	},
	AssigneeList: {
		props: ['assignees'],
		template: '<span class="assignee-list-stub">{{ assignees.length }}</span>',
	},
}

const directives = {
	tooltip: {},
	focus: {mounted(el: HTMLElement) { el.focus?.() }},
}

function mountRelatedTasks(props: Record<string, unknown> = {}) {
	const queryClient = new QueryClient({
		defaultOptions: {
			queries: {retry: false},
			mutations: {retry: false},
		},
	})

	return mount(RelatedTasks, {
		attachTo: document.body,
		props: {
			taskId: 1,
			projectId: 7,
			editEnabled: true,
			...props,
		},
		global: {
			plugins: [createPinia(), i18n, [VueQueryPlugin, {queryClient}]],
			components: {XButton, RouterLink},
			stubs,
			directives,
		},
	})
}

function findButton(wrapper: ReturnType<typeof mountRelatedTasks>, text: string) {
	const button = wrapper.findAll('button').find(candidate => candidate.text() === text)
	if (!button) throw new Error(`Could not find button "${text}"`)
	return button
}

beforeEach(() => {
	vi.clearAllMocks()
	server.suggestions = []
	server.search = []
	projectList.projects = {}
	projectList.projects[7] = {id: 7, title: 'Current Project'}
	projectList.projects[8] = {id: 8, title: 'Other Project'}

	sdk.tasksRelationsCreate.mockResolvedValue({data: {}})
	sdk.tasksRelationsDelete.mockResolvedValue({data: undefined})
	sdk.patchTasksRead.mockImplementation(async ({path}: {path: {task: number}}) => ({
		data: task({id: path.task}),
	}))
	sdk.projectTasksList.mockImplementation(async () => ({data: taskPage(server.suggestions)}))
	sdk.tasksList.mockImplementation(async ({query}: {query: {q?: string}}) => ({
		data: taskPage(query.q ? server.search : server.suggestions),
	}))
})

afterEach(() => {
	document.body.innerHTML = ''
})

describe('RelatedTasks', () => {
	it('renders subtask progress and indicators, and toggles completion', async () => {
		const openSubtask = task({
			id: 2,
			title: 'Open subtask',
			priority: 4,
			due_date: '2026-01-02T10:00:00Z',
			assignees: [{id: 3, username: 'assignee'}],
		})
		const doneSubtask = task({id: 3, title: 'Done subtask', done: true})
		const wrapper = mountRelatedTasks({
			mode: 'subtasks',
			initialRelatedTasks: {subtask: [openSubtask, doneSubtask]},
		})

		expect(wrapper.find('.subtask-progress').text()).toBe('1 / 2')
		// Each card has its title link plus a status chip link to the task.
		expect(wrapper.findAll('.related-tasks .task .task-main a')).toHaveLength(2)
		expect(wrapper.findAll('.related-tasks .task .task-main a')[0]!.text()).toContain('Open subtask')
		// Each card shows the shared kanban state chip; no bucket data means
		// no extra status tag here.
		const chips = wrapper.findAllComponents({name: 'TaskStateChip'})
		expect(chips).toHaveLength(2)
		expect(chips[0]!.props('done')).toBe(false)
		expect(chips[1]!.props('done')).toBe(true)
		// Every state chip links to its task's detail page.
		const chipLinks = wrapper.findAll('.state-chip-link').map(chip => chip.findComponent({name: 'RouterLink'}))
		expect(chipLinks).toHaveLength(2)
		expect(chipLinks[0]!.props('to')).toMatchObject({name: 'task.detail.byIndex', params: {project: '7', index: '1'}})
		expect(chipLinks[1]!.props('to')).toMatchObject({name: 'task.detail.byIndex', params: {project: '7', index: '1'}})
		expect(wrapper.find('.priority-label-stub').text()).toBe('4')
		expect(wrapper.find('.assignee-list-stub').text()).toBe('1')
		expect(wrapper.find('.subtask-due').exists()).toBe(true)
		expect(wrapper.find('.task-relations-toolbar #showSubtaskFormButton').exists()).toBe(true)

		await wrapper.findAll('.fancy-checkbox-stub')[0]!.setValue(true)
		await flushPromises()

		expect(sdk.patchTasksRead).toHaveBeenCalledOnce()
		const request = sdk.patchTasksRead.mock.calls[0]![0] as {
			path: {task: number},
			body: {path: string, value: unknown}[],
		}
		expect(request.path).toEqual({task: 2})
		expect(request.body).toContainEqual({op: 'add', path: '/done', value: true})
		expect(message.success).toHaveBeenCalledOnce()
	})

	it('creates a new task and links it as an inline subtask', async () => {
		quickAdd.createNewTask.mockResolvedValue(task({id: 50, title: 'Plan launch'}))
		const wrapper = mountRelatedTasks({
			mode: 'subtasks',
			initialRelatedTasks: {},
		})

		await wrapper.find('#showSubtaskFormButton').trigger('click')
		await nextTick()
		expect(wrapper.find('.task-relation-search-field').exists()).toBe(true)
		expect(wrapper.find('select').exists()).toBe(false)

		await wrapper.find('.multiselect-input').setValue('Plan launch')
		await wrapper.find('.create-option').trigger('click')
		await flushPromises()

		expect(quickAdd.createNewTask).toHaveBeenCalledWith({title: 'Plan launch', project_id: 7})
		expect(sdk.tasksRelationsCreate).toHaveBeenCalledWith({
			path: {task: 1},
			body: {other_task_id: 50, relation_kind: 'subtask'},
		})
	})

	it('links an existing task as a subtask from the suggestions', async () => {
		server.suggestions = [task({id: 5, title: 'Existing subtask'})]
		const wrapper = mountRelatedTasks({
			mode: 'subtasks',
			initialRelatedTasks: {},
		})

		await wrapper.find('#showSubtaskFormButton').trigger('click')
		await nextTick()
		await wrapper.find('.multiselect-stub').trigger('focusin')
		await flushPromises()

		await wrapper.find('.search-result-button').trigger('click')
		await findButton(wrapper, 'Create').trigger('click')
		await flushPromises()

		expect(sdk.tasksRelationsCreate).toHaveBeenCalledWith({
			path: {task: 1},
			body: {other_task_id: 5, relation_kind: 'subtask'},
		})
		expect(wrapper.find('.task-relation-search-field').exists()).toBe(false)
	})

	it('shows ten recent suggestions and searches across projects', async () => {
		server.suggestions = [
			task({id: 1, title: 'Current task'}),
			...Array.from({length: 12}, (_, index) => task({
				id: 100 + index,
				title: `Suggestion ${index}`,
			})),
		]
		server.search = [
			task({id: 30, title: 'Queue candidate other', project_id: 8}),
			task({id: 20, title: 'Queue candidate current', project_id: 7}),
		]
		const wrapper = mountRelatedTasks({
			mode: 'relations',
			initialRelatedTasks: {},
		})

		await wrapper.find('.multiselect-stub').trigger('focusin')
		await flushPromises()

		const suggestionButtons = wrapper.findAll('.search-result-button')
		expect(suggestionButtons).toHaveLength(10)
		expect(suggestionButtons.map(button => button.text()).join(' ')).not.toContain('Current task')
		expect(wrapper.find('.quick-add-magic-stub').exists()).toBe(true)

		const suggestionRequest = sdk.projectTasksList.mock.calls[0]![0] as {
			path: {project: number},
			query: {sort_by: string[], order_by: string[], per_page: number},
		}
		expect(suggestionRequest.path).toEqual({project: 7})
		expect(suggestionRequest.query.sort_by).toEqual(['updated'])
		expect(suggestionRequest.query.order_by).toEqual(['desc'])
		expect(suggestionRequest.query.per_page).toBe(11)

		await wrapper.find('.multiselect-input').setValue('Queue candidate')
		await flushPromises()

		const searchRequest = sdk.tasksList.mock.calls[0]![0] as {query: {q: string}}
		expect(searchRequest.query.q).toBe('Queue candidate')

		const searchButtons = wrapper.findAll('.search-result-button')
		expect(searchButtons).toHaveLength(2)
		expect(searchButtons[0]!.text()).toContain('Queue candidate current')
		expect(searchButtons[0]!.find('.different-project').exists()).toBe(false)
		expect(searchButtons[1]!.text()).toContain('Other Project')
		expect(searchButtons[1]!.text()).toContain('Queue candidate other')
	})

	it.each(['blocking', 'subtask'])('creates a %s relation from the kind selector', async kind => {
		server.suggestions = [task({id: 3, title: 'Related candidate'})]
		const wrapper = mountRelatedTasks({
			mode: 'relations',
			initialRelatedTasks: {},
		})

		await wrapper.find('.multiselect-stub').trigger('focusin')
		await flushPromises()
		await wrapper.find('.search-result-button').trigger('click')
		await wrapper.find('select').setValue(kind)
		await findButton(wrapper, 'Add a New Task Relation').trigger('click')
		await flushPromises()

		expect(sdk.tasksRelationsCreate).toHaveBeenCalledWith({
			path: {task: 1},
			body: {other_task_id: 3, relation_kind: kind},
		})
	})

	it('shows parent, subtask and other relations grouped in the Related Tasks tab', async () => {
		const wrapper = mountRelatedTasks({
			mode: 'relations',
			initialRelatedTasks: {
				subtask: [task({id: 2, title: 'A subtask'})],
				parenttask: [task({id: 3, title: 'The parent'})],
				blocking: [task({id: 4, title: 'A blocker'})],
				related: [task({id: 5, title: 'A related task'})],
			},
		})

		const titles = wrapper.findAll('.related-tasks .title').map(title => title.text())
		expect(titles).toEqual(['Parent Task', 'Blocking', 'Related Task', 'Subtask'])
		expect(wrapper.text()).toContain('The parent')
		expect(wrapper.text()).toContain('A subtask')

		const link = wrapper.find('.related-tasks .task a')
		expect(link.exists()).toBe(true)
	})

	it('asks for confirmation before unlinking a relation', async () => {
		const wrapper = mountRelatedTasks({
			mode: 'relations',
			initialRelatedTasks: {blocking: [task({id: 9, title: 'Blocker'})]},
		})

		await wrapper.find('.task .remove').trigger('click')
		expect(wrapper.find('.confirmation-dialog-stub').attributes('data-enabled')).toBe('true')
		expect(sdk.tasksRelationsDelete).not.toHaveBeenCalled()

		await wrapper.find('.confirmation-confirm').trigger('click')
		await flushPromises()

		expect(sdk.tasksRelationsDelete).toHaveBeenCalledWith({
			path: {task: 1, relationKind: 'blocking', otherTask: 9},
		})
	})

	it('keeps the form state when the backend rejects a cycle', async () => {
		server.suggestions = [task({id: 3, title: 'Cycle candidate'})]
		sdk.tasksRelationsCreate.mockRejectedValueOnce({code: 4023, message: 'cycle'})
		const wrapper = mountRelatedTasks({
			mode: 'relations',
			initialRelatedTasks: {},
		})

		await wrapper.find('.multiselect-stub').trigger('focusin')
		await flushPromises()
		await wrapper.find('.search-result-button').trigger('click')
		await wrapper.find('select').setValue('subtask')
		await findButton(wrapper, 'Add a New Task Relation').trigger('click')
		await flushPromises()

		expect(message.error).toHaveBeenCalledWith({code: 4023, message: 'cycle'})
		expect(wrapper.find('.task-relation-search-field').exists()).toBe(true)
		expect(wrapper.find('.selected-value').text()).toBe('Cycle candidate')
	})

	it('renders every relation kind present as its own group with a count', async () => {
		const wrapper = mountRelatedTasks({
			mode: 'relations',
			initialRelatedTasks: {
				subtask: [task({id: 2, title: 'A subtask'})],
				parenttask: [task({id: 3, title: 'The parent'})],
				blocking: [task({id: 4, title: 'A blocker'})],
				blocked: [task({id: 5, title: 'A blocked task'})],
				related: [task({id: 6, title: 'A related task'})],
				precedes: [task({id: 7, title: 'A preceding task'})],
				follows: [task({id: 8, title: 'A following task'})],
				duplicateof: [task({id: 9, title: 'A duplicate of task'})],
				duplicates: [task({id: 10, title: 'A duplicate task'})],
				copiedfrom: [task({id: 11, title: 'A copied from task'})],
				copiedto: [task({id: 12, title: 'A copied to task'})],
			},
		})

		const groups = wrapper.findAll('.related-tasks')
		expect(groups).toHaveLength(11)
		expect(groups.map(group => group.find('.title').text())).toEqual([
			'Parent Task',
			'Blocking',
			'Blocked By',
			'Related Task',
			'Precedes',
			'Follows',
			'Duplicate Of',
			'Duplicates',
			'Copied From',
			'Copied To',
			'Subtask',
		])
		expect(groups.every(group => group.find('.related-tasks__count').text() === '1')).toBe(true)
	})

	it('shows a subtask header with the total and completed count', () => {
		const wrapper = mountRelatedTasks({
			mode: 'subtasks',
			initialRelatedTasks: {
				subtask: [
					task({id: 2, title: 'Open', done: false}),
					task({id: 3, title: 'Done', done: true}),
				],
			},
		})

		expect(wrapper.find('.task-relations__heading').text()).toContain('Subtasks')
		expect(wrapper.find('.subtask-progress').text()).toBe('1 / 2')
	})

	it('renders relations as grouped cards with help text and an add dropdown', () => {
		const wrapper = mountRelatedTasks({
			mode: 'relations',
			initialRelatedTasks: {blocking: [task({id: 4, title: 'A blocker'})]},
		})

		expect(wrapper.find('.task-relations__intro').exists()).toBe(true)
		expect(wrapper.find('#showRelatedTasksFormButton').classes()).toContain('task-relation-add')
		expect(wrapper.find('.related-tasks').classes()).toContain('relation-group-card')
		expect(wrapper.find('.related-tasks__count').text()).toBe('1')
	})

	it('hides write controls without permission', async () => {
		const wrapper = mountRelatedTasks({
			mode: 'subtasks',
			editEnabled: false,
			initialRelatedTasks: {subtask: [task({id: 2, title: 'Read only subtask'})]},
		})

		expect(wrapper.find('#showSubtaskFormButton').exists()).toBe(false)
		expect(wrapper.find('.task .remove').exists()).toBe(false)

		const checkbox = wrapper.find('.fancy-checkbox-stub')
		expect(checkbox.attributes('disabled')).toBeDefined()
		await checkbox.setValue(true)
		await flushPromises()
		expect(sdk.patchTasksRead).not.toHaveBeenCalled()

		const relationsWrapper = mountRelatedTasks({
			mode: 'relations',
			editEnabled: false,
			initialRelatedTasks: {related: [task({id: 4, title: 'Read only relation'})]},
		})
		expect(relationsWrapper.find('#showRelatedTasksFormButton').exists()).toBe(false)
		expect(relationsWrapper.find('.multiselect-stub').exists()).toBe(false)
		expect(relationsWrapper.find('select').exists()).toBe(false)
	})
})
