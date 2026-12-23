import {createPinia} from 'pinia'
import {afterEach, beforeEach, describe, expect, it, vi} from 'vitest'
import {QueryClient, VueQueryPlugin} from '@tanstack/vue-query'
import {enableAutoUnmount, flushPromises, shallowMount, type VueWrapper} from '@vue/test-utils'
import {createMemoryHistory, createRouter, type RouteLocationRaw} from 'vue-router'

const sdk = vi.hoisted(() => ({
	ticketsRead: vi.fn(),
	ticketsReadByIndex: vi.fn(),
	patchTicketsRead: vi.fn(),
	ticketsList: vi.fn(async () => ({data: {items: []}})),
	projectTicketsList: vi.fn(async () => ({data: {items: []}})),
	projectViewTicketsList: vi.fn(async () => ({data: {items: []}})),
	projectViewBucketsTicketsList: vi.fn(async () => ({data: {items: []}})),
	bucketsList: vi.fn(async () => ({data: {items: []}})),
}))
vi.mock('@/client/generated', () => sdk)
const message = vi.hoisted(() => ({error: vi.fn(), success: vi.fn()}))
vi.mock('@/message', () => message)
const projects = vi.hoisted(() => ({} as Record<number, unknown>))
vi.mock('@/composables/useProjects', () => ({useProjects: () => ({projects})}))
vi.mock('@/composables/useLabels', () => ({useLabels: () => ({filterLabelsByQuery: () => [], isPending: {value: false}, getLabelById: vi.fn()})}))
vi.mock('vue-i18n', async importOriginal => ({
	...await importOriginal<typeof import('vue-i18n')>(),
	useI18n: () => ({t: (key: string, named?: Record<string, unknown>) => named ? `${key}:${JSON.stringify(named)}` : key}),
}))

vi.mock('@/i18n/lang/en.json', () => ({default: {}}))

import {ApiError} from '@/client/problem'
import ProjectInTrashNotice from '@/components/project/ProjectInTrashNotice.vue'
import TicketInTrashNotice from '@/components/tickets/partials/TicketInTrashNotice.vue'
import {mapTicketEverywhere} from '@/client/queries/ticketCache'
import {ticketKeys} from '@/client/queries/tickets'
import PercentDoneSelect from '@/components/tickets/partials/PercentDoneSelect.vue'
import TicketProperties from '@/components/tickets/workspace/TicketProperties.vue'
import Datepicker from '@/components/input/Datepicker.vue'
import TicketDetailView from './TicketDetailView.vue'

enableAutoUnmount(afterEach)

function serverTicket(id: number, overrides: Record<string, unknown> = {}) {
	return {
		id,
		title: `Ticket ${id}`,
		description: '',
		done: false,
		project_id: 1,
		percent_done: 0.25,
		due_date: '2024-01-01T10:00:00Z',
		labels: [{id: 1, title: 'First'}],
		assignees: [],
		max_permission: 2,
		...overrides,
	}
}

let queryClient: QueryClient

function dueDatePicker(wrapper: VueWrapper) {
	return wrapper.findAllComponents(Datepicker)[0]!
}

async function mountDetail(ticketId = 1, {visited = [], stubs = {}, props, beforeMount}: {visited?: RouteLocationRaw[], stubs?: Record<string, unknown>, props?: Record<string, unknown>, beforeMount?: (client: QueryClient) => void} = {}) {
	queryClient = new QueryClient({defaultOptions: {queries: {retry: false}}})
	beforeMount?.(queryClient)
	const router = createRouter({
		history: createMemoryHistory(),
		routes: [
			{path: '/', component: {render: () => null}},
			{path: '/tickets/:id', name: 'ticket.detail', component: {render: () => null}}, {path: '/projects/:projectId(\\d+)/tickets/:index(\\d+)', name: 'ticket.detail.project', component: {render: () => null}}, {path: '/tickets/:project/:index', name: 'ticket.detail.byIndex', component: {render: () => null}},
			{path: '/projects/:projectId', name: 'project.index', component: {render: () => null}},
			{path: '/:pathMatch(.*)*', name: 'not-found', component: {render: () => null}},
		],
	})
	await router.push('/')
	for (const location of visited) {
		await router.push(location)
	}
	const wrapper = shallowMount(TicketDetailView, {
		attachTo: document.body,
		props: props ?? {
			ticketId,
		},
		global: {
			plugins: [createPinia(), router, [VueQueryPlugin, {queryClient}]],
			mocks: {$t: (key: string) => key},
			stubs: {Icon: true, XButton: true, Modal: true, TicketPropertyRow: false, TicketProperties: false, ...stubs},
			directives: {tooltip: () => {}, cy: () => {}, shortcut: () => {}},
		},
	})
	await flushPromises()
	return wrapper
}

describe('TicketDetailView draft', () => {
	beforeEach(() => {
		sdk.ticketsRead.mockReset()
		sdk.ticketsRead.mockImplementation(async ({path}: {path: {ticket: number}}) => ({data: serverTicket(path.ticket)}))
		sdk.patchTicketsRead.mockReset()
		sdk.patchTicketsRead.mockImplementation(async () => ({data: serverTicket(1)}))
	})

	it('keeps unsaved edits when the cached ticket changes and follows mutation-owned fields', async () => {
		const wrapper = await mountDetail()
		expect(dueDatePicker(wrapper).props('modelValue')).toEqual(new Date('2024-01-01T10:00:00Z'))

		dueDatePicker(wrapper).vm.$emit('update:modelValue', new Date('2024-02-02T10:00:00Z'))
		await flushPromises()

		mapTicketEverywhere(queryClient, 1, ticket => ({...ticket, is_unread: true, labels: [{id: 1, title: 'First'}, {id: 2, title: 'Second'}]}))
		await flushPromises()

		expect(sdk.patchTicketsRead).not.toHaveBeenCalled()
		expect(dueDatePicker(wrapper).props('modelValue')).toEqual(new Date('2024-02-02T10:00:00Z'))
		// Labels follow the cache: the properties (and the header's type
		// combobox) receive the updated ticket.
		expect(wrapper.findComponent(TicketProperties).props('modelValue').labels).toEqual([{id: 1, title: 'First'}, {id: 2, title: 'Second'}])
	})

	it('reseeds the draft when the ticket id changes', async () => {
		const wrapper = await mountDetail()
		dueDatePicker(wrapper).vm.$emit('update:modelValue', new Date('2024-02-02T10:00:00Z'))
		await flushPromises()

		await wrapper.setProps({ticketId: 2})
		await flushPromises()

		expect(dueDatePicker(wrapper).props('modelValue')).toEqual(new Date('2024-01-01T10:00:00Z'))
	})

	it('reseeds the draft from the response of a save', async () => {
		sdk.patchTicketsRead.mockImplementation(async () => ({data: serverTicket(1, {percent_done: 0.9, due_date: '2024-03-03T10:00:00Z'})}))
		const wrapper = await mountDetail()

		wrapper.findComponent(PercentDoneSelect).vm.$emit('update:modelValue', 0.9)
		await flushPromises()

		expect(sdk.patchTicketsRead).toHaveBeenCalledOnce()
		expect(wrapper.findAllComponents(Datepicker)[0]?.props('modelValue')).toEqual(new Date('2024-03-03T10:00:00Z'))
	})
})

describe('TicketDetailView mark done and go back', () => {
	beforeEach(() => {
		for (const id of Object.keys(projects)) {
			delete projects[Number(id)]
		}
		sdk.ticketsRead.mockReset()
		sdk.ticketsRead.mockImplementation(async ({path}: {path: {ticket: number}}) => ({data: serverTicket(path.ticket)}))
		sdk.patchTicketsRead.mockReset()
		sdk.patchTicketsRead.mockImplementation(async () => ({data: serverTicket(1, {done: true})}))
	})

	function pressShiftT() {
		document.body.dispatchEvent(new KeyboardEvent('keydown', {code: 'KeyT', key: 'T', shiftKey: true, bubbles: true}))
	}

	it('marks the ticket done and returns to the project list it was opened from', async () => {
		projects[5] = {id: 5, title: 'Origin'}
		const wrapper = await mountDetail(1, {visited: ['/projects/5', {path: '/tickets/1', state: {back: '/projects/5'}}]})

		pressShiftT()
		await flushPromises()
		await vi.waitFor(() => expect(wrapper.vm.$router.currentRoute.value.path).toBe('/projects/5'))

		expect(sdk.patchTicketsRead).toHaveBeenCalledOnce()
		expect(sdk.patchTicketsRead.mock.calls[0]![0].body).toContainEqual({op: 'add', path: '/done', value: true})
	})

	it('falls back to the ticket project when opened directly', async () => {
		const wrapper = await mountDetail(1, {visited: ['/tickets/1']})

		pressShiftT()
		await flushPromises()

		expect(wrapper.vm.$router.currentRoute.value.path).toBe('/projects/1')
	})

	it('stays on the ticket when saving fails', async () => {
		sdk.patchTicketsRead.mockRejectedValue(new Error('nope'))
		const wrapper = await mountDetail(1, {visited: ['/tickets/1']})

		pressShiftT()
		await flushPromises()

		expect(sdk.patchTicketsRead).toHaveBeenCalledOnce()
		expect(message.error).toHaveBeenCalled()
		expect(wrapper.vm.$router.currentRoute.value.path).toBe('/tickets/1')
	})

	it('does nothing for a ticket that is already done', async () => {
		sdk.ticketsRead.mockImplementation(async ({path}: {path: {ticket: number}}) => ({data: serverTicket(path.ticket, {done: true})}))
		const wrapper = await mountDetail(1, {visited: ['/tickets/1']})

		pressShiftT()
		await flushPromises()

		expect(sdk.patchTicketsRead).not.toHaveBeenCalled()
		expect(wrapper.vm.$router.currentRoute.value.path).toBe('/tickets/1')
	})
})

describe('TicketDetailView in a trashed project', () => {
	it('shows the project notice without leaving the ticket route', async () => {
		message.error.mockClear()
		const inTrash = {
			id: 1,
			deleted_at: '2026-01-01T00:00:00Z',
			can_restore: true,
			can_restore_root: false,
		}
		sdk.ticketsRead.mockRejectedValue(new ApiError({
			status: 404,
			code: 3018,
			detail: 'project in trash',
			details: inTrash,
		}))
		const wrapper = await mountDetail(1, {visited: ['/tickets/1']})

		expect(message.error).not.toHaveBeenCalled()
		expect(wrapper.findComponent(ProjectInTrashNotice).props('inTrash')).toEqual(inTrash)
		expect(wrapper.findComponent(TicketInTrashNotice).exists()).toBe(false)
		expect(wrapper.classes()).not.toContain('is-loading')
		expect(wrapper.vm.$router.currentRoute.value.path).toBe('/tickets/1')
	})

	it('restores focus when restoring the project reveals a ticket still in the trash', async () => {
		const projectInTrash = {
			id: 1,
			deleted_at: '2026-01-01T00:00:00Z',
			can_restore: true,
			can_restore_root: false,
		}
		const ticketInTrash = {
			id: 1,
			project_id: 1,
			deleted_at: '2026-01-01T00:00:00Z',
			can_restore: true,
		}
		sdk.ticketsRead.mockRejectedValueOnce(new ApiError({
			status: 404,
			code: 3018,
			detail: 'project in trash',
			details: projectInTrash,
		})).mockRejectedValue(new ApiError({
			status: 404,
			code: 4040,
			detail: 'ticket in trash',
			details: ticketInTrash,
		}))
		const wrapper = await mountDetail(1, {visited: ['/tickets/1']})
		const projectNotice = wrapper.findComponent(ProjectInTrashNotice).element as HTMLElement
		projectNotice.tabIndex = -1
		projectNotice.focus()
		expect(document.activeElement).toBe(projectNotice)

		await queryClient.invalidateQueries({queryKey: ticketKeys.details})
		await flushPromises()

		expect(wrapper.findComponent(TicketInTrashNotice).props('inTrash')).toEqual(ticketInTrash)
		expect(document.activeElement).toBe(wrapper.element)
	})
})

describe('TicketDetailView property sidebar', () => {
	beforeEach(() => {
		sdk.ticketsRead.mockReset()
		sdk.patchTicketsRead.mockReset()
	})

	function serve(overrides: Record<string, unknown> = {}) {
		sdk.ticketsRead.mockImplementation(async ({path}: {path: {ticket: number}}) => ({data: serverTicket(path.ticket, overrides)}))
		sdk.patchTicketsRead.mockImplementation(async () => ({data: serverTicket(1, overrides)}))
	}

	const renderButtons = {BaseButton: {template: '<button><slot/></button>'}}

	it('keeps the activity panel mounted after saving another field', async () => {
		serve()
		const openRelations = vi.fn()
		const wrapper = await mountDetail(1, {
			stubs: {
				ActivityPanel: {
					name: 'ActivityPanel',
					template: '<div class="activity-panel-stub" />',
					methods: {openRelations},
				},
			},
		})
		expect(wrapper.find('.activity-panel-stub').exists()).toBe(true)

		document.body.dispatchEvent(new KeyboardEvent('keydown', {code: 'KeyR', key: 'r', bubbles: true}))
		await flushPromises()
		expect(openRelations).toHaveBeenCalledOnce()

		wrapper.findComponent(PercentDoneSelect).vm.$emit('update:modelValue', 0.9)
		await flushPromises()

		expect(sdk.patchTicketsRead).toHaveBeenCalledOnce()
		expect(openRelations).toHaveBeenCalledOnce()
		expect(wrapper.find('.activity-panel-stub').exists()).toBe(true)
	})

	it('shows every property row to users who can edit the ticket', async () => {
		serve({due_date: '', labels: []})
		const wrapper = await mountDetail()

		expect(wrapper.find('.property-due-date').exists()).toBe(true)
		// Labels double as the work package type, edited in the header combobox.
		expect(wrapper.find('.property-labels').exists()).toBe(false)
		expect(wrapper.find('.property-due-date').classes()).not.toContain('is-set')
	})

	it('only shows rows with a value to read-only users', async () => {
		serve({max_permission: 0, labels: []})
		const wrapper = await mountDetail()

		expect(wrapper.find('.property-due-date').classes()).toContain('is-set')
		expect(wrapper.find('.property-percent-done').exists()).toBe(true)
		expect(wrapper.find('.property-labels').exists()).toBe(false)
		expect(wrapper.find('.property-priority').exists()).toBe(false)
		expect(wrapper.find('.sidebar-toolbar').exists()).toBe(false)
	})

	it.each([
		[{repeat_after: 0, repeat_mode: 0}, 'misc.notSet'],
		[{repeat_after: 172800, repeat_mode: 0}, 'ticket.repeat.summary.days:{"count":2}'],
		[{repeat_after: 0, repeat_mode: 1}, 'ticket.repeat.monthly'],
		[{repeat_after: 604800, repeat_mode: 2}, 'ticket.repeat.summary.fromCurrentDate:{"interval":"ticket.repeat.summary.weeks:{\\"count\\":1}"}'],
		[{repeat_after: 0, repeat_mode: 2}, 'ticket.repeat.fromCurrentDate'],
	])('summarizes repeat settings %o as %s', async (repeat, summary) => {
		serve(repeat)
		const wrapper = await mountDetail(1, {stubs: renderButtons})

		expect(wrapper.find('.property-repeat .property-value-button').text()).toBe(summary)
	})
})

describe('TicketDetailView ticket workspace panel', () => {
	beforeEach(() => {
		sdk.ticketsRead.mockReset()
		sdk.ticketsRead.mockImplementation(async ({path}: {path: {ticket: number}}) => ({data: serverTicket(path.ticket)}))
		sdk.patchTicketsRead.mockReset()
		sdk.patchTicketsRead.mockImplementation(async () => ({data: serverTicket(1)}))
	})

	it('renders the right panel without a collapse toggle', async () => {
		const page = await mountDetail()
		expect(page.find('.ticket-columns').classes()).toContain('ticket-workspace')
		expect(page.find('.panel-toggle').exists()).toBe(false)
		expect(page.find('.workspace-center').exists()).toBe(true)
		expect(page.find('.panel-body').exists()).toBe(true)
	})

})

describe('TicketDetailView Plane detail layout', () => {
	beforeEach(() => {
		sdk.ticketsRead.mockReset()
		sdk.ticketsRead.mockImplementation(async ({path}: {path: {ticket: number}}) => ({data: serverTicket(path.ticket)}))
		sdk.patchTicketsRead.mockReset()
		sdk.patchTicketsRead.mockImplementation(async () => ({data: serverTicket(1)}))
	})

	it('renders the editable property list in the main column below the description', async () => {
		const wrapper = await mountDetail()

		expect(wrapper.find('.workspace-center .property-list').exists()).toBe(true)
		expect(wrapper.find('.ticket-sidebar .property-list').exists()).toBe(false)
	})

	it('keeps the right panel to activity, files, related tickets and AI agent', async () => {
		const wrapper = await mountDetail()

		// shallowMount stubs ActivityPanel; assert it mounts and the sidebar no longer holds properties.
		const sidebar = wrapper.find('.ticket-sidebar')
		expect(sidebar.exists()).toBe(true)
		expect(sidebar.find('.property-list').exists()).toBe(false)
		expect(sidebar.text()).not.toContain('ticket.detail.properties.title')
		expect(wrapper.findComponent({name: 'ActivityPanel'}).exists()).toBe(true)
		// The property summary chips are gone: properties live in the main column.
		expect(wrapper.findComponent({name: 'TicketPropertyChips'}).exists()).toBe(false)
		// Subtickets are managed as relations in the Related Tickets tab, not as a section.
		expect(wrapper.find('.subtickets').exists()).toBe(false)
	})

	it('renders the OpenProject shell with a main column and right tab panel', async () => {
		const wrapper = await mountDetail()

		expect(wrapper.find('.ticket-columns').classes()).toContain('ticket-detail-layout')
		expect(wrapper.find('.workspace-center').exists()).toBe(true)
		expect(wrapper.find('.ticket-sidebar .panel-body').exists()).toBe(true)
		// Properties are always open, next to the description, with no toggle.
		expect(wrapper.find('.properties-section').exists()).toBe(true)
		expect(wrapper.find('.properties-section__toggle').exists()).toBe(false)
		expect(wrapper.findComponent({name: 'TicketProperties'}).exists()).toBe(true)
		expect(wrapper.findComponent({name: 'TicketHeader'}).exists()).toBe(true)
		expect(wrapper.findComponent({name: 'ActivityPanel'}).exists()).toBe(true)
	})

})

describe('TicketDetailView addresses', () => {
	beforeEach(() => {
		sdk.ticketsRead.mockReset()
		sdk.ticketsRead.mockImplementation(async ({path}: {path: {ticket: number}}) => ({
			data: serverTicket(path.ticket, {project_id: 3, index: 97, identifier: 'PROJ-97'}),
		}))
		sdk.ticketsReadByIndex.mockReset()
		sdk.ticketsReadByIndex.mockImplementation(async ({path}: {path: {project: string, index: number}}) => ({
			data: serverTicket(5, {project_id: 3, index: 97, identifier: 'PROJ-97'}),
		}))
	})

	it('rewrites a legacy numeric address to the canonical project ticket address', async () => {
		const wrapper = await mountDetail(1, {visited: ['/tickets/1']})

		await flushPromises()
		expect(wrapper.vm.$router.currentRoute.value.path).toBe('/projects/3/tickets/97')
	})

	it('resolves a ticket-code address through the by-index endpoint', async () => {
		const wrapper = await mountDetail(1, {props: {projectKey: 'PROJ', index: 97}})

		await flushPromises()
		expect(sdk.ticketsReadByIndex).toHaveBeenCalledWith(expect.objectContaining({path: {project: 'PROJ', index: 97}}))
		expect(sdk.ticketsRead).toHaveBeenCalledWith(expect.objectContaining({path: {ticket: 5}}))
	})

	it('resolves a legacy ticket-code address through the legacy lookup and rewrites the canonical url', async () => {
		sdk.ticketsRead.mockImplementation(async ({path}: {path: {ticket: number}}) => ({
			data: serverTicket(path.ticket, {project_id: 3, index: 2, identifier: 'CNF-2'}),
		}))
		sdk.ticketsReadByIndex.mockImplementation(async () => ({
			data: serverTicket(34, {project_id: 3, index: 2, identifier: 'CNF-2'}),
		}))
		const wrapper = await mountDetail(1, {props: {projectKey: '3', index: 17, legacy: true}})

		await flushPromises()
		expect(sdk.ticketsReadByIndex).toHaveBeenCalledWith(expect.objectContaining({path: {project: '3', index: 17}, query: {legacy: true}}))
		expect(sdk.ticketsRead).toHaveBeenCalledWith(expect.objectContaining({path: {ticket: 34}}))
		expect(wrapper.vm.$router.currentRoute.value.path).toBe('/projects/3/tickets/2')
	})

	it('resolves a ticket-code address from the detail cache without an api call', async () => {
		const wrapper = await mountDetail(1, {
			props: {projectKey: '3', index: 97},
			beforeMount: client => client.setQueryData(
				ticketKeys.detail(7),
				serverTicket(7, {project_id: 3, index: 97, identifier: 'PROJ-97'}),
			),
		})

		await flushPromises()
		expect(sdk.ticketsReadByIndex).not.toHaveBeenCalled()
		expect(sdk.ticketsRead).toHaveBeenCalledWith(expect.objectContaining({path: {ticket: 7}}))
	})

})
