import {createPinia} from 'pinia'
import {QueryClient, VueQueryPlugin} from '@tanstack/vue-query'
import {createI18n} from 'vue-i18n'
import {enableAutoUnmount, flushPromises, mount} from '@vue/test-utils'
import {afterEach, beforeEach, describe, expect, it, vi} from 'vitest'
import {defineComponent, h, nextTick, ref} from 'vue'

import en from '@/i18n/lang/en.json'

const sdk = vi.hoisted(() => ({
	ticketsRelationsCreate: vi.fn(),
	ticketsRelationsDelete: vi.fn(),
	patchTicketsRead: vi.fn(),
	ticketsList: vi.fn(),
	projectTicketsList: vi.fn(),
}))
vi.mock('@/client/generated', () => sdk)

const quickAdd = vi.hoisted(() => ({createNewTicket: vi.fn()}))
vi.mock('@/composables/useQuickAddTicket', () => ({
	useQuickAddTicket: () => ({createNewTicket: quickAdd.createNewTicket}),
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
				default_ticket_relation_type: 'related',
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
	useRoute: () => ({name: 'ticket.detail', fullPath: '/tickets/1'}),
}))

import RelatedTickets from './RelatedTickets.vue'

enableAutoUnmount(afterEach)

const i18n = createI18n({legacy: false, locale: 'en', messages: {en}})

const server = vi.hoisted(() => ({
	suggestions: [] as Record<string, unknown>[],
	search: [] as Record<string, unknown>[],
}))

function ticket(overrides: Record<string, unknown> = {}) {
	return {
		id: 1,
		title: 'Ticket',
		identifier: '',
		index: 1,
		done: false,
		priority: 0,
		project_id: 7,
		due_date: '',
		assignees: [],
		related_tickets: {},
		...overrides,
	}
}

function ticketPage(items: Record<string, unknown>[]) {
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

function mountRelatedTickets(props: Record<string, unknown> = {}) {
	const queryClient = new QueryClient({
		defaultOptions: {
			queries: {retry: false},
			mutations: {retry: false},
		},
	})

	return mount(RelatedTickets, {
		attachTo: document.body,
		props: {
			ticketId: 1,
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

function findButton(wrapper: ReturnType<typeof mountRelatedTickets>, text: string) {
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

	sdk.ticketsRelationsCreate.mockResolvedValue({data: {}})
	sdk.ticketsRelationsDelete.mockResolvedValue({data: undefined})
	sdk.patchTicketsRead.mockImplementation(async ({path}: {path: {ticket: number}}) => ({
		data: ticket({id: path.ticket}),
	}))
	sdk.projectTicketsList.mockImplementation(async () => ({data: ticketPage(server.suggestions)}))
	sdk.ticketsList.mockImplementation(async ({query}: {query: {q?: string}}) => ({
		data: ticketPage(query.q ? server.search : server.suggestions),
	}))
})

afterEach(() => {
	document.body.innerHTML = ''
})

describe('RelatedTickets', () => {
	it('renders subticket progress and indicators, and toggles completion', async () => {
		const openSubticket = ticket({
			id: 2,
			title: 'Open subticket',
			priority: 4,
			due_date: '2026-01-02T10:00:00Z',
			assignees: [{id: 3, username: 'assignee'}],
		})
		const doneSubticket = ticket({id: 3, title: 'Done subticket', done: true})
		const wrapper = mountRelatedTickets({
			mode: 'subtickets',
			initialRelatedTickets: {subticket: [openSubticket, doneSubticket]},
		})

		expect(wrapper.find('.subticket-progress').text()).toBe('1 / 2')
		// Each card renders kanban-style: one title link per ticket.
		expect(wrapper.findAll('.related-tickets .ticket .ticket-main a')).toHaveLength(2)
		expect(wrapper.findAll('.related-tickets .ticket .ticket-main a')[0]!.text()).toContain('Open subticket')
		// No bucket data means no status tag; the checkbox carries the state.
		expect(wrapper.find('.status-tag').exists()).toBe(false)
		// The open subticket shows its assignee as an avatar only.
		expect(wrapper.findAll('user-stub, .user')).toHaveLength(1)
		expect(wrapper.find('.subticket-due').exists()).toBe(true)
		expect(wrapper.find('.ticket-relations-toolbar #showSubticketFormButton').exists()).toBe(true)

		await wrapper.findAll('.fancy-checkbox-stub')[0]!.setValue(true)
		await flushPromises()

		expect(sdk.patchTicketsRead).toHaveBeenCalledOnce()
		const request = sdk.patchTicketsRead.mock.calls[0]![0] as {
			path: {ticket: number},
			body: {path: string, value: unknown}[],
		}
		expect(request.path).toEqual({ticket: 2})
		expect(request.body).toContainEqual({op: 'add', path: '/done', value: true})
		expect(message.success).toHaveBeenCalledOnce()
	})

	it('hides assignee names when a related ticket has several assignees', () => {
		const wrapper = mountRelatedTickets({
			mode: 'subtickets',
			initialRelatedTickets: {subticket: [ticket({
				id: 9,
				title: 'Shared subticket',
				assignees: [{id: 3, username: 'a'}, {id: 4, username: 'b'}],
			})]},
		})

		const users = wrapper.findAllComponents({name: 'User'})
		expect(users).toHaveLength(2)
		// Several assignees render as avatars only.
		expect(users.every(u => u.props('showUsername') === false)).toBe(true)
	})

	it('creates a new ticket and links it as an inline subticket', async () => {
		quickAdd.createNewTicket.mockResolvedValue(ticket({id: 50, title: 'Plan launch'}))
		const wrapper = mountRelatedTickets({
			mode: 'subtickets',
			initialRelatedTickets: {},
		})

		await wrapper.find('#showSubticketFormButton').trigger('click')
		await nextTick()
		expect(wrapper.find('.ticket-relation-search-field').exists()).toBe(true)
		expect(wrapper.find('select').exists()).toBe(false)

		await wrapper.find('.multiselect-input').setValue('Plan launch')
		await wrapper.find('.create-option').trigger('click')
		await flushPromises()

		expect(quickAdd.createNewTicket).toHaveBeenCalledWith({title: 'Plan launch', project_id: 7})
		expect(sdk.ticketsRelationsCreate).toHaveBeenCalledWith({
			path: {ticket: 1},
			body: {other_ticket_id: 50, relation_kind: 'subticket'},
		})
	})

	it('links an existing ticket as a subticket from the suggestions', async () => {
		server.suggestions = [ticket({id: 5, title: 'Existing subticket'})]
		const wrapper = mountRelatedTickets({
			mode: 'subtickets',
			initialRelatedTickets: {},
		})

		await wrapper.find('#showSubticketFormButton').trigger('click')
		await nextTick()
		await wrapper.find('.multiselect-stub').trigger('focusin')
		await flushPromises()

		await wrapper.find('.search-result-button').trigger('click')
		await findButton(wrapper, 'Create').trigger('click')
		await flushPromises()

		expect(sdk.ticketsRelationsCreate).toHaveBeenCalledWith({
			path: {ticket: 1},
			body: {other_ticket_id: 5, relation_kind: 'subticket'},
		})
		expect(wrapper.find('.ticket-relation-search-field').exists()).toBe(false)
	})

	it('shows ten recent suggestions and searches across projects', async () => {
		server.suggestions = [
			ticket({id: 1, title: 'Current ticket'}),
			...Array.from({length: 12}, (_, index) => ticket({
				id: 100 + index,
				title: `Suggestion ${index}`,
			})),
		]
		server.search = [
			ticket({id: 30, title: 'Queue candidate other', project_id: 8}),
			ticket({id: 20, title: 'Queue candidate current', project_id: 7}),
		]
		const wrapper = mountRelatedTickets({
			mode: 'relations',
			initialRelatedTickets: {},
		})

		await wrapper.find('.multiselect-stub').trigger('focusin')
		await flushPromises()

		const suggestionButtons = wrapper.findAll('.search-result-button')
		expect(suggestionButtons).toHaveLength(10)
		expect(suggestionButtons.map(button => button.text()).join(' ')).not.toContain('Current ticket')
		expect(wrapper.find('.quick-add-magic-stub').exists()).toBe(true)

		const suggestionRequest = sdk.projectTicketsList.mock.calls[0]![0] as {
			path: {project: number},
			query: {sort_by: string[], order_by: string[], per_page: number},
		}
		expect(suggestionRequest.path).toEqual({project: 7})
		expect(suggestionRequest.query.sort_by).toEqual(['updated'])
		expect(suggestionRequest.query.order_by).toEqual(['desc'])
		expect(suggestionRequest.query.per_page).toBe(11)

		await wrapper.find('.multiselect-input').setValue('Queue candidate')
		await flushPromises()

		const searchRequest = sdk.ticketsList.mock.calls[0]![0] as {query: {q: string}}
		expect(searchRequest.query.q).toBe('Queue candidate')

		const searchButtons = wrapper.findAll('.search-result-button')
		expect(searchButtons).toHaveLength(2)
		expect(searchButtons[0]!.text()).toContain('Queue candidate current')
		expect(searchButtons[0]!.find('.different-project').exists()).toBe(false)
		expect(searchButtons[1]!.text()).toContain('Other Project')
		expect(searchButtons[1]!.text()).toContain('Queue candidate other')
	})

	it.each(['blocking', 'subticket'])('creates a %s relation from the kind selector', async kind => {
		server.suggestions = [ticket({id: 3, title: 'Related candidate'})]
		const wrapper = mountRelatedTickets({
			mode: 'relations',
			initialRelatedTickets: {},
		})

		await wrapper.find('.multiselect-stub').trigger('focusin')
		await flushPromises()
		await wrapper.find('.search-result-button').trigger('click')
		await wrapper.find('select').setValue(kind)
		await findButton(wrapper, 'Add a New Ticket Relation').trigger('click')
		await flushPromises()

		expect(sdk.ticketsRelationsCreate).toHaveBeenCalledWith({
			path: {ticket: 1},
			body: {other_ticket_id: 3, relation_kind: kind},
		})
	})

	it('shows parent, subticket and other relations grouped in the Related Tickets tab', async () => {
		const wrapper = mountRelatedTickets({
			mode: 'relations',
			initialRelatedTickets: {
				subticket: [ticket({id: 2, title: 'A subticket'})],
				parentticket: [ticket({id: 3, title: 'The parent'})],
				blocking: [ticket({id: 4, title: 'A blocker'})],
				related: [ticket({id: 5, title: 'A related ticket'})],
			},
		})

		const titles = wrapper.findAll('.related-tickets .title').map(title => title.text())
		expect(titles).toEqual(['Parent Ticket', 'Blocking', 'Related Ticket', 'Subticket'])
		expect(wrapper.text()).toContain('The parent')
		expect(wrapper.text()).toContain('A subticket')

		const link = wrapper.find('.related-tickets .ticket a')
		expect(link.exists()).toBe(true)
	})

	it('asks for confirmation before unlinking a relation', async () => {
		const wrapper = mountRelatedTickets({
			mode: 'relations',
			initialRelatedTickets: {blocking: [ticket({id: 9, title: 'Blocker'})]},
		})

		await wrapper.find('.ticket .remove').trigger('click')
		expect(wrapper.find('.confirmation-dialog-stub').attributes('data-enabled')).toBe('true')
		expect(sdk.ticketsRelationsDelete).not.toHaveBeenCalled()

		await wrapper.find('.confirmation-confirm').trigger('click')
		await flushPromises()

		expect(sdk.ticketsRelationsDelete).toHaveBeenCalledWith({
			path: {ticket: 1, relationKind: 'blocking', otherTicket: 9},
		})
	})

	it('keeps the form state when the backend rejects a cycle', async () => {
		server.suggestions = [ticket({id: 3, title: 'Cycle candidate'})]
		sdk.ticketsRelationsCreate.mockRejectedValueOnce({code: 4023, message: 'cycle'})
		const wrapper = mountRelatedTickets({
			mode: 'relations',
			initialRelatedTickets: {},
		})

		await wrapper.find('.multiselect-stub').trigger('focusin')
		await flushPromises()
		await wrapper.find('.search-result-button').trigger('click')
		await wrapper.find('select').setValue('subticket')
		await findButton(wrapper, 'Add a New Ticket Relation').trigger('click')
		await flushPromises()

		expect(message.error).toHaveBeenCalledWith({code: 4023, message: 'cycle'})
		expect(wrapper.find('.ticket-relation-search-field').exists()).toBe(true)
		expect(wrapper.find('.selected-value').text()).toBe('Cycle candidate')
	})

	it('renders every relation kind present as its own group with a count', async () => {
		const wrapper = mountRelatedTickets({
			mode: 'relations',
			initialRelatedTickets: {
				subticket: [ticket({id: 2, title: 'A subticket'})],
				parentticket: [ticket({id: 3, title: 'The parent'})],
				blocking: [ticket({id: 4, title: 'A blocker'})],
				blocked: [ticket({id: 5, title: 'A blocked ticket'})],
				related: [ticket({id: 6, title: 'A related ticket'})],
				precedes: [ticket({id: 7, title: 'A preceding ticket'})],
				follows: [ticket({id: 8, title: 'A following ticket'})],
				duplicateof: [ticket({id: 9, title: 'A duplicate of ticket'})],
				duplicates: [ticket({id: 10, title: 'A duplicate ticket'})],
				copiedfrom: [ticket({id: 11, title: 'A copied from ticket'})],
				copiedto: [ticket({id: 12, title: 'A copied to ticket'})],
			},
		})

		const groups = wrapper.findAll('.related-tickets')
		expect(groups).toHaveLength(11)
		expect(groups.map(group => group.find('.title').text())).toEqual([
			'Parent Ticket',
			'Blocking',
			'Blocked By',
			'Related Ticket',
			'Precedes',
			'Follows',
			'Duplicate Of',
			'Duplicates',
			'Copied From',
			'Copied To',
			'Subticket',
		])
		expect(groups.every(group => group.find('.related-tickets__count').text() === '1')).toBe(true)
	})

	it('shows a subticket header with the total and completed count', () => {
		const wrapper = mountRelatedTickets({
			mode: 'subtickets',
			initialRelatedTickets: {
				subticket: [
					ticket({id: 2, title: 'Open', done: false}),
					ticket({id: 3, title: 'Done', done: true}),
				],
			},
		})

		expect(wrapper.find('.ticket-relations__heading').text()).toContain('Subtickets')
		expect(wrapper.find('.subticket-progress').text()).toBe('1 / 2')
	})

	it('renders relations as grouped cards with help text and an add dropdown', () => {
		const wrapper = mountRelatedTickets({
			mode: 'relations',
			initialRelatedTickets: {blocking: [ticket({id: 4, title: 'A blocker'})]},
		})

		expect(wrapper.find('.ticket-relations__intro').exists()).toBe(true)
		expect(wrapper.find('#showRelatedTicketsFormButton').classes()).toContain('ticket-relation-add')
		expect(wrapper.find('.related-tickets').classes()).toContain('relation-group-card')
		expect(wrapper.find('.related-tickets__count').text()).toBe('1')
	})

	it('hides write controls without permission', async () => {
		const wrapper = mountRelatedTickets({
			mode: 'subtickets',
			editEnabled: false,
			initialRelatedTickets: {subticket: [ticket({id: 2, title: 'Read only subticket'})]},
		})

		expect(wrapper.find('#showSubticketFormButton').exists()).toBe(false)
		expect(wrapper.find('.ticket .remove').exists()).toBe(false)

		const checkbox = wrapper.find('.fancy-checkbox-stub')
		expect(checkbox.attributes('disabled')).toBeDefined()
		await checkbox.setValue(true)
		await flushPromises()
		expect(sdk.patchTicketsRead).not.toHaveBeenCalled()

		const relationsWrapper = mountRelatedTickets({
			mode: 'relations',
			editEnabled: false,
			initialRelatedTickets: {related: [ticket({id: 4, title: 'Read only relation'})]},
		})
		expect(relationsWrapper.find('#showRelatedTicketsFormButton').exists()).toBe(false)
		expect(relationsWrapper.find('.multiselect-stub').exists()).toBe(false)
		expect(relationsWrapper.find('select').exists()).toBe(false)
	})
})
