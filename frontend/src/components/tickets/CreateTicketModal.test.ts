import {readFileSync} from 'node:fs'
import {resolve} from 'node:path'

import {createI18n} from 'vue-i18n'
import {enableAutoUnmount, flushPromises, mount} from '@vue/test-utils'
import {computed, defineComponent, ref, type Component} from 'vue'
import {afterEach, beforeEach, describe, expect, it, vi} from 'vitest'

import type enMessages from '@/i18n/lang/en.json'

const quickAdd = vi.hoisted(() => ({
	createNewTicket: vi.fn(),
}))

vi.mock('@/composables/useQuickAddTicket', async () => {
	const {ref: createRef} = await import('vue')
	return {
		reportSkippedLabels: vi.fn(),
		useQuickAddTicket: () => ({
			isLoading: createRef(false),
			createNewTicket: quickAdd.createNewTicket,
			createNewTicketsBulk: vi.fn(),
			findProjectId: vi.fn(),
			ensureLabelsExist: vi.fn(),
		}),
	}
})

const projectState = vi.hoisted(() => ({
	projects: [] as unknown[],
	isLoading: false,
	buckets: [] as unknown[],
	currentProjectId: 1,
	currentProjectViewId: 2,
}))

vi.mock('@/composables/useProjects', () => ({
	useProjects: () => ({
		get projectsArray() {
			return projectState.projects
		},
		get projects() {
			return Object.fromEntries(
				(projectState.projects as {id: number}[]).map(project => [project.id, project]),
			)
		},
	}),
}))

vi.mock('@/stores/base', () => ({
	useBaseStore: () => ({
		get currentProjectId() {
			return projectState.currentProjectId
		},
		get currentProjectViewId() {
			return projectState.currentProjectViewId
		},
	}),
}))

vi.mock('@/stores/auth', () => ({
	useAuthStore: () => ({
		settings: {
			default_project_id: 1,
			frontend_settings: {
				quick_add_magic_mode: 'vikunita',
			},
		},
	}),
}))

vi.mock('@tanstack/vue-query', async importOriginal => {
	const {ref: createRef} = await import('vue')
	return {
		...(await importOriginal<typeof import('@tanstack/vue-query')>()),
		useQuery: () => ({data: createRef(projectState.buckets)}),
	}
})

vi.mock('@/client/queries/kanban', () => ({
	bucketsQuery: () => ({}),
}))

vi.mock('@/message', () => ({
	error: vi.fn(),
	success: vi.fn(),
	getErrorText: (e: unknown) => (e instanceof Error ? e.message : String(e)),
}))

vi.mock('@/components/input/AsyncEditor', () => ({
	default: {
		name: 'Editor',
		props: ['modelValue'],
		emits: ['update:modelValue'],
		template: '<textarea class="description-stub" :value="modelValue" @input="$emit(\'update:modelValue\', $event.target.value)" />',
	},
}))

import CreateTicketModal from './CreateTicketModal.vue'

enableAutoUnmount(afterEach)

// Read the raw JSON instead of importing it: the i18n plugin hands out
// precompiled ASTs whose interpretation depends on process-wide vue-i18n flags,
// which makes translated output flaky when suites share a worker.
const messages = {
	en: JSON.parse(readFileSync(resolve('src/i18n/lang/en.json'), 'utf8')) as typeof enMessages,
}

const ModalStub = defineComponent({
	name: 'Modal',
	props: ['enabled'],
	template: '<div v-if="enabled" class="modal-stub"><slot /></div>',
})

const EditorStub = defineComponent({
	name: 'Editor',
	props: ['modelValue'],
	emits: ['update:modelValue'],
	template: '<textarea class="description-stub" :value="modelValue" @input="$emit(\'update:modelValue\', $event.target.value)" />',
})

const PrioritySelectStub = defineComponent({
	name: 'PrioritySelect',
	props: ['modelValue'],
	emits: ['update:modelValue'],
	template: `<select class="priority-stub" :value="modelValue" @change="$emit('update:modelValue', Number($event.target.value))">
		<option value="0">Unset</option>
		<option value="3">High</option>
	</select>`,
})

const EditAssigneesStub = defineComponent({
	name: 'EditAssignees',
	props: ['modelValue', 'projectId'],
	emits: ['update:modelValue'],
	template: '<button type="button" class="assignees-stub" @click="$emit(\'update:modelValue\', [{id: 3, username: \'jane\', name: \'Jane\'}])">assignees</button>',
})

const EditLabelsStub = defineComponent({
	name: 'EditLabels',
	props: ['modelValue'],
	emits: ['update:modelValue'],
	template: '<button type="button" class="labels-stub" @click="$emit(\'update:modelValue\', [{id: 9, title: \'Bug\'}])">labels</button>',
})

const DatepickerStub = defineComponent({
	name: 'Datepicker',
	props: ['modelValue'],
	emits: ['update:modelValue'],
	template: '<input class="datepicker-stub" type="date" :value="modelValue ? modelValue.toISOString().slice(0, 10) : \'\'" @change="$emit(\'update:modelValue\', $event.target.value ? new Date($event.target.value + \'T00:00:00Z\') : null)" />',
})

function project(overrides: Record<string, unknown> = {}) {
	return {
		id: 1,
		title: 'Focus Platform',
		description: '',
		hex_color: '0077cc',
		identifier: 'FOC',
		is_archived: false,
		is_favorite: false,
		parent_project_id: 0,
		position: 1,
		max_permission: 2,
		views: [
			{
				id: 2,
				title: 'Board',
				view_kind: 'kanban',
				bucket_configuration_mode: 'manual',
				default_bucket_id: 11,
				project_id: 1,
			},
		],
		...overrides,
	}
}

async function mountModal(props: Record<string, unknown> = {}) {
	const i18n = createI18n({legacy: false, locale: 'en', messages})
	const wrapper = mount(CreateTicketModal, {
		props: {enabled: true, ...props},
		attachTo: document.body,
		global: {
			plugins: [i18n],
			components: {Modal: ModalStub},
			stubs: {
				Modal: ModalStub as Component,
				Editor: EditorStub as Component,
				PrioritySelect: PrioritySelectStub as Component,
				EditAssignees: EditAssigneesStub as Component,
				EditLabels: EditLabelsStub as Component,
				Datepicker: DatepickerStub as Component,
			},
		},
	})
	// Let the mocked query/store setup settle before asserting.
	await flushPromises()
	return wrapper
}

async function openPicker(wrapper: Awaited<ReturnType<typeof mountModal>>, label: string) {
	const chip = wrapper.findAll('.create-ticket__chip').find(item =>
		(item.attributes('aria-label') ?? '').toLowerCase().includes(label.toLowerCase())
		|| item.text().toLowerCase().includes(label.toLowerCase()),
	)
	if (!chip) throw new Error(`Chip "${label}" not found`)
	await chip.trigger('click')
}

describe('CreateTicketModal', () => {
	beforeEach(() => {
		quickAdd.createNewTicket.mockReset()
		projectState.projects = [project()]
		projectState.buckets = []
		projectState.currentProjectId = 1
		projectState.currentProjectViewId = 2
		projectState.isLoading = false
		quickAdd.createNewTicket.mockResolvedValue({id: 21, title: 'Plan the sprint', project_id: 1})
	})

	it('renders the create work item layout', async () => {
		const wrapper = await mountModal()

		expect(wrapper.find('.create-ticket__title').exists()).toBe(true)
		expect(wrapper.find('input.create-ticket__title-input').exists()).toBe(true)
		expect(wrapper.find('.description-stub').exists()).toBe(true)
		expect(wrapper.find('select.create-ticket__project').exists()).toBe(true)
		expect(wrapper.findAll('.create-ticket__chip')).toHaveLength(6)
		expect(wrapper.find('.create-ticket__submit').text()).toContain('Create')
		expect(wrapper.find('.create-ticket__discard').exists()).toBe(true)
		expect(wrapper.find('.create-ticket__create-more input').exists()).toBe(true)
	})

	it('sends every selected property to the quick add service', async () => {
		const wrapper = await mountModal()

		await wrapper.find('input.create-ticket__title-input').setValue('Plan the sprint')
		await wrapper.find('.description-stub').setValue('<p>Ship the board</p>')

		await openPicker(wrapper, 'Priority')
		await wrapper.find('.priority-stub').setValue('3')

		await openPicker(wrapper, 'Assignees')
		await wrapper.find('.assignees-stub').trigger('click')

		await openPicker(wrapper, 'Labels')
		await wrapper.find('.labels-stub').trigger('click')

		await openPicker(wrapper, 'Start date')
		await wrapper.find('.datepicker-stub').setValue('2026-12-01')

		await openPicker(wrapper, 'Due date')
		await wrapper.find('.datepicker-stub').setValue('2026-12-10')

		await wrapper.find('form').trigger('submit.prevent')
		await flushPromises()

		expect(quickAdd.createNewTicket).toHaveBeenCalledTimes(1)
		expect(quickAdd.createNewTicket).toHaveBeenCalledWith(expect.objectContaining({
			title: 'Plan the sprint',
			description: '<p>Ship the board</p>',
			project_id: 1,
			priority: 3,
			due_date: '2026-12-10T00:00:00.000Z',
			start_date: '2026-12-01T00:00:00.000Z',
			assignees: [expect.objectContaining({id: 3})],
			labels: [expect.objectContaining({id: 9, title: 'Bug'})],
		}))
	})

	it('submits only once while a create is pending', async () => {
		let resolve!: (ticket: unknown) => void
		quickAdd.createNewTicket.mockReturnValue(new Promise(resolvePromise => {
			resolve = resolvePromise
		}))

		const wrapper = await mountModal()
		await wrapper.find('input.create-ticket__title-input').setValue('One ticket')

		await wrapper.find('form').trigger('submit.prevent')
		await wrapper.find('form').trigger('submit.prevent')
		await wrapper.find('form').trigger('submit.prevent')
		await flushPromises()

		expect(quickAdd.createNewTicket).toHaveBeenCalledTimes(1)

		resolve({id: 1, title: 'One ticket', project_id: 1})
		await flushPromises()
	})

	it('shows a failed create inline and lets the user retry', async () => {
		quickAdd.createNewTicket.mockRejectedValueOnce(new Error('Network is down'))

		const wrapper = await mountModal()
		await wrapper.find('input.create-ticket__title-input').setValue('Plan the sprint')
		await wrapper.find('form').trigger('submit.prevent')
		await flushPromises()

		expect(wrapper.find('[role="alert"]').text()).toContain('Network is down')
		expect(wrapper.find('.create-ticket__submit').attributes('disabled')).toBeUndefined()

		await wrapper.find('form').trigger('submit.prevent')
		await flushPromises()
		expect(quickAdd.createNewTicket).toHaveBeenCalledTimes(2)
	})

	it('blocks create with a required title message before calling the service', async () => {
		const wrapper = await mountModal()

		await wrapper.find('form').trigger('submit.prevent')
		await flushPromises()

		expect(quickAdd.createNewTicket).not.toHaveBeenCalled()
		expect(wrapper.find('[role="alert"]').text()).toContain('Please specify a title')
	})

	it('shows an honest empty state without writable projects', async () => {
		projectState.projects = [project({max_permission: 0})]

		const wrapper = await mountModal()
		await flushPromises()

		expect(wrapper.find('.create-ticket__empty').exists()).toBe(true)
		expect(wrapper.find('.create-ticket__submit').attributes('disabled')).toBeDefined()
	})

	it('places a ticket in the selected bucket when a kanban view is active', async () => {
		projectState.buckets = [
			{id: 11, title: 'Backlog', project_view_id: 2},
			{id: 12, title: 'Doing', project_view_id: 2},
		]

		const wrapper = await mountModal()
		await flushPromises()

		await wrapper.find('input.create-ticket__title-input').setValue('Kanban ticket')
		await openPicker(wrapper, 'State')
		await wrapper.find('select.create-ticket__bucket').setValue('12')
		await wrapper.find('form').trigger('submit.prevent')
		await flushPromises()

		expect(quickAdd.createNewTicket).toHaveBeenCalledWith(expect.objectContaining({
			title: 'Kanban ticket',
			bucket_id: 12,
		}))
	})
})

describe('CreateTicketModal create more', () => {
	beforeEach(() => {
		quickAdd.createNewTicket.mockReset()
		projectState.projects = [project()]
		projectState.buckets = []
		quickAdd.createNewTicket.mockResolvedValue({id: 21, title: 'Plan the sprint', project_id: 1})
	})

	it('keeps the modal open and clears fields when create more is on', async () => {
		const wrapper = await mountModal()
		await wrapper.find('input.create-ticket__title-input').setValue('Plan the sprint')
		await wrapper.find('.create-ticket__create-more input').setValue(true)
		await wrapper.find('form').trigger('submit.prevent')
		await flushPromises()

		expect(wrapper.emitted('close')).toBeUndefined()
		expect((wrapper.find('input.create-ticket__title-input').element as HTMLInputElement).value).toBe('')
		expect((wrapper.find('.description-stub').element as HTMLTextAreaElement).value).toBe('')
	})

	it('closes after a create when create more is off', async () => {
		const wrapper = await mountModal()
		await wrapper.find('input.create-ticket__title-input').setValue('Plan the sprint')
		await wrapper.find('form').trigger('submit.prevent')
		await flushPromises()

		expect(wrapper.emitted('created')).toHaveLength(1)
		expect(wrapper.emitted('close')).toHaveLength(1)
	})
})
