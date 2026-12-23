import {mount, flushPromises, enableAutoUnmount} from '@vue/test-utils'
import {afterEach, describe, expect, it, vi, beforeEach} from 'vitest'
import {QueryClient, VueQueryPlugin} from '@tanstack/vue-query'
import {createRouter, createMemoryHistory} from 'vue-router'
import {createPinia} from 'pinia'

import type {Ticket as ITicket} from '@/client/generated'

const sdk = vi.hoisted(() => ({
	projectViewTicketsList: vi.fn(),
	patchTicketsRead: vi.fn(),
}))

vi.mock('@/client/generated', () => sdk)
vi.mock('@/stores/auth', () => ({
	useAuthStore: () => ({
		settings: {
			timezone: 'UTC',
			frontend_settings: {minimum_priority: 0},
		},
	}),
}))
vi.mock('@/message', () => ({error: vi.fn()}))
vi.mock('@/composables/useProjects', () => ({
	useProjects: () => ({projects: {1: {id: 1, title: 'Project One'}}}),
}))
vi.mock('@/composables/useCurrentProject', () => ({
	useCurrentProject: () => ({currentProject: {value: {id: 1, max_permission: 2}}}),
}))
vi.mock('vue-i18n', async importOriginal => ({
	...await importOriginal<typeof import('vue-i18n')>(),
	useI18n: () => ({t: (key: string) => key}),
}))

import ProjectTable from './ProjectTable.vue'

enableAutoUnmount(afterEach)

function makeTicket(id: number, title: string): ITicket {
	return {
		id,
		index: id,
		identifier: `#${id}`,
		title,
		project_id: 1,
		done: false,
		priority: 0,
		percent_done: 0,
		labels: [],
		assignees: [],
		attachments: [],
		related_tickets: {},
	} as unknown as ITicket
}

function page(items: ITicket[], totalPages = 1) {
	return {
		data: {
			items,
			page: 1,
			per_page: 50,
			total: items.length,
			total_pages: totalPages,
		},
	}
}

const popupStub = {
	inheritAttrs: false,
	template: `<div>
		<slot name="trigger" :toggle="() => {}" :is-open="true" />
		<div class="popup-stub"><slot name="content" :is-open="true" :toggle="() => {}" :close="() => {}" /></div>
	</div>`,
}

async function mountTable() {
	const router = createRouter({
		history: createMemoryHistory(),
		routes: [
			{path: '/', name: 'project.view', component: {render: () => null}},
			{path: '/tickets/:id', name: 'ticket.detail', component: {render: () => null}}, {path: '/projects/:projectId(\\d+)/tickets/:index(\\d+)', name: 'ticket.detail.project', component: {render: () => null}}, {path: '/tickets/:project/:index', name: 'ticket.detail.byIndex', component: {render: () => null}},
		],
	})
	await router.push('/')

	const wrapper = mount(ProjectTable, {
		props: {
			isLoadingProject: false,
			projectId: 1,
			viewId: 10,
			view: {id: 10, view_kind: 'table'},
		},
		global: {
			plugins: [
				router,
				createPinia(),
				[VueQueryPlugin, {queryClient: new QueryClient({defaultOptions: {queries: {retry: false, staleTime: 0}}})}],
			],
			mocks: {$t: (key: string) => key},
			directives: {tooltip: () => {}, cy: () => {}},
			stubs: {
				ProjectWrapper: {template: '<div><slot name="header" /><slot /></div>'},
				Card: {template: '<div class="card"><slot /></div>'},
				FilterPopup: true,
				AddTicket: true,
				TicketGlanceTooltip: {template: '<span><slot /></span>'},
				Popup: popupStub,
				EditLabels: true,
				EditAssignees: true,
			},
		},
	})

	await flushPromises()

	return {wrapper, router}
}

function header(wrapper: Awaited<ReturnType<typeof mountTable>>['wrapper'], text: string) {
	return wrapper.findAll('th').find(th => th.text().trim() === text)
}

function columnCheckbox(wrapper: Awaited<ReturnType<typeof mountTable>>['wrapper'], text: string) {
	const label = wrapper.findAll('.columns-filter label').find(candidate => candidate.text().trim().endsWith(text))
	if (!label) throw new Error(`No column checkbox for ${text}`)
	return label.find('input[type="checkbox"]')
}

describe('ProjectTable', () => {
	beforeEach(() => {
		window.localStorage.clear()
		sdk.projectViewTicketsList.mockReset()
		sdk.patchTicketsRead.mockReset()
		sdk.projectViewTicketsList.mockResolvedValue(page([makeTicket(1, 'First ticket'), makeTicket(2, 'Second ticket')]))
	})

	it('toggles column visibility from the columns selector', async () => {
		const {wrapper} = await mountTable()

		expect(header(wrapper, 'ticket.attributes.priority')).toBeUndefined()
		expect(header(wrapper, 'ticket.attributes.done')).toBeDefined()

		await columnCheckbox(wrapper, 'ticket.attributes.priority').setValue(true)
		await columnCheckbox(wrapper, 'ticket.attributes.done').setValue(false)
		await flushPromises()

		expect(header(wrapper, 'ticket.attributes.priority')).toBeDefined()
		expect(header(wrapper, 'ticket.attributes.done')).toBeUndefined()
	})

	it('sorts the table through the clickable header and updates the server query', async () => {
		const {wrapper} = await mountTable()
		sdk.projectViewTicketsList.mockClear()

		const titleHeader = header(wrapper, 'ticket.attributes.title')!
		await titleHeader.find('button').trigger('click')
		await flushPromises()

		const request = sdk.projectViewTicketsList.mock.lastCall![0]
		expect(request.query.sort_by).toEqual(['title'])
		expect(request.query.order_by).toEqual(['desc'])
		expect(header(wrapper, 'ticket.attributes.title')!.attributes('aria-sort')).toBe('descending')
	})

	it('lazy-loads the next page when the scroll sentinel becomes visible', async () => {
		// Capture the sentinel's observer callback so the test can simulate the
		// list being scrolled to the end.
		const observerCallbacks: IntersectionObserverCallback[] = []
		const observerInstances: MockIntersectionObserver[] = []
		class MockIntersectionObserver {
			constructor(callback: IntersectionObserverCallback) {
				observerCallbacks.push(callback)
				observerInstances.push(this)
			}
			observe() { /* noop */ }
			disconnect() { /* noop */ }
			unobserve() { /* noop */ }
			takeRecords(): IntersectionObserverEntry[] { return [] }
		}
		vi.stubGlobal('IntersectionObserver', MockIntersectionObserver)

		sdk.projectViewTicketsList.mockResolvedValue(page([makeTicket(1, 'First ticket')], 3))
		const {wrapper} = await mountTable()
		sdk.projectViewTicketsList.mockClear()
		sdk.projectViewTicketsList.mockResolvedValueOnce(page([
			makeTicket(1, 'First ticket'),
			makeTicket(2, 'Second ticket'),
		], 3))

		const entries = [{isIntersecting: true}] as unknown as IntersectionObserverEntry[]
		observerCallbacks.forEach(callback => callback(entries, observerInstances[0] as unknown as IntersectionObserver))
		await flushPromises()

		expect(sdk.projectViewTicketsList.mock.lastCall![0].query.page).toBe(2)
		expect(wrapper.text()).toContain('Second ticket')
		vi.unstubAllGlobals()
	})

	it('toggles a ticket done inline without leaving the table', async () => {
		sdk.patchTicketsRead.mockResolvedValue({data: {...makeTicket(1, 'First ticket'), done: true}})
		const {wrapper} = await mountTable()

		await wrapper.get('.table-state-toggle').trigger('click')
		await flushPromises()

		expect(sdk.patchTicketsRead).toHaveBeenCalledWith(expect.objectContaining({
			path: {ticket: 1},
			body: expect.arrayContaining([{op: 'add', path: '/done', value: true}]),
		}))
	})

	it('edits the priority inline', async () => {
		sdk.patchTicketsRead.mockResolvedValue({data: {...makeTicket(1, 'First ticket'), priority: 4}})
		const {wrapper} = await mountTable()

		await columnCheckbox(wrapper, 'ticket.attributes.priority').setValue(true)
		await flushPromises()

		const select = wrapper.get('select.table-inline-select')
		await select.setValue('4')
		await flushPromises()

		expect(sdk.patchTicketsRead).toHaveBeenCalledWith(expect.objectContaining({
			path: {ticket: 1},
			body: expect.arrayContaining([{op: 'add', path: '/priority', value: 4}]),
		}))
	})

	it('renders the due date as an inline picker for users who can write', async () => {
		const {wrapper} = await mountTable()

		expect(wrapper.find('.table-inline-date').exists()).toBe(true)
	})

	it('opens the ticket detail page from its row', async () => {
		const {wrapper, router} = await mountTable()

		await wrapper.get('tbody tr').trigger('click')
		await flushPromises()

		// The detail route carries the project-scoped ticket number.
		expect(router.currentRoute.value.path).toBe('/projects/1/tickets/1')
	})

	it('leaves clicks on row controls alone', async () => {
		const {wrapper, router} = await mountTable()

		await wrapper.get('.table-state-toggle').trigger('click')
		await flushPromises()

		expect(router.currentRoute.value.path).not.toBe('/tickets/1/1')
	})
})
