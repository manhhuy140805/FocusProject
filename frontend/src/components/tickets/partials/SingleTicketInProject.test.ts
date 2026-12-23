import {describe, it, expect, vi, beforeEach} from 'vitest'
import {mount, shallowMount, flushPromises} from '@vue/test-utils'
import {createPinia, setActivePinia} from 'pinia'
import {createRouter, createMemoryHistory} from 'vue-router'
import {QueryClient, VueQueryPlugin} from '@tanstack/vue-query'

import type {Ticket as ITicket} from '@/client/generated'

const sdk = vi.hoisted(() => ({
	patchTicketsRead: vi.fn(),
}))

vi.mock('@/client/generated', () => sdk)
vi.mock('@/message', () => ({error: vi.fn(), success: vi.fn()}))
vi.mock('@/helpers/playPop', () => ({playPopSound: vi.fn()}))
vi.mock('@/composables/useProjects', () => ({useProjects: () => ({projects: {}})}))
vi.mock('@/composables/useCurrentProject', () => ({useCurrentProject: () => ({currentProject: {value: null}})}))
vi.mock('vue-i18n', async importOriginal => ({
	...(await importOriginal<typeof import('vue-i18n')>()),
	useI18n: () => ({t: (key: string) => key}),
}))

import SingleTicketInProject from './SingleTicketInProject.vue'

const theTicket = {id: 7, project_id: 1, title: 'Water the plants', done: true, is_favorite: false} as ITicket

function deferred() {
	let resolve!: (value: unknown) => void
	const promise = new Promise(done => resolve = done)
	return {promise, resolve}
}

function createTestRouter() {
	return createRouter({
		history: createMemoryHistory(),
		routes: [
			{path: '/tickets/:id', name: 'ticket.detail', component: {render: () => null}}, {path: '/projects/:projectId(\\d+)/tickets/:index(\\d+)', name: 'ticket.detail.project', component: {render: () => null}}, {path: '/tickets/:project/:index', name: 'ticket.detail.byIndex', component: {render: () => null}},
			{path: '/projects/:projectId', name: 'project.index', component: {render: () => null}},
		],
	})
}

function globalOptions() {
	return {
		plugins: [createPinia(), createTestRouter(), [VueQueryPlugin, {queryClient: new QueryClient({defaultOptions: {queries: {retry: false}}})}]] as never[],
		directives: {tooltip: {}},
		mocks: {$t: (key: string) => key},
		stubs: {TicketGlanceTooltip: {template: '<span><slot /></span>'}, CommentCount: true, ChecklistSummary: true, FancyCheckbox: true},
	}
}

function mountRow() {
	return shallowMount(SingleTicketInProject, {
		props: {theTicket},
		global: globalOptions(),
	})
}

describe('SingleTicketInProject', () => {
	beforeEach(() => {
		setActivePinia(createPinia())
		sdk.patchTicketsRead.mockReset()
	})

	it('shows the row as loading while marking it undone is in flight', async () => {
		const update = deferred()
		sdk.patchTicketsRead.mockReturnValue(update.promise)
		const wrapper = mountRow()

		wrapper.getComponent({name: 'FancyCheckbox'}).vm.$emit('update:modelValue', false)
		await flushPromises()

		await vi.waitFor(() => expect(wrapper.get('.ticket').classes()).toContain('is-loading'))

		update.resolve({data: {...theTicket, done: false}})
		await flushPromises()

		expect(wrapper.get('.ticket').classes()).not.toContain('is-loading')
	})

	it('keeps a 250 character title and ten labels inside the row', () => {
		const longTicket = {
			...theTicket,
			id: 8,
			title: 'A'.repeat(250),
			labels: Array.from({length: 10}, (_, index) => ({id: index + 1, title: `Label ${index + 1}`, hex_color: '428bca'})),
		} as ITicket
		const wrapper = mount(SingleTicketInProject, {
			props: {theTicket: longTicket},
			global: globalOptions(),
		})

		expect(wrapper.get('.ticket-link').text()).toHaveLength(250)
		expect(wrapper.findAll('.label-wrapper .tag')).toHaveLength(4)
		expect(wrapper.get('.label-overflow').text()).toBe('+7')
		expect(wrapper.get('.ticket-state-badge').text()).toBe('ticket.attributes.done')
	})

	it('opens the ticket detail page from the row', async () => {
		const router = createTestRouter()
		await router.push('/projects/1')
		const wrapper = mount(SingleTicketInProject, {
			props: {theTicket},
			global: {
				plugins: [createPinia(), router, [VueQueryPlugin, {queryClient: new QueryClient({defaultOptions: {queries: {retry: false}}})}]] as never[],
				directives: {tooltip: {}},
				mocks: {$t: (key: string) => key},
				stubs: {TicketGlanceTooltip: {template: '<span><slot /></span>'}, CommentCount: true, ChecklistSummary: true, FancyCheckbox: true},
			},
		})

		await wrapper.get('.ticket').trigger('click')
		await flushPromises()

		expect(router.currentRoute.value.path).toBe('/tickets/7')
	})

	it('shows the row as loading while favouring it is in flight', async () => {
		const favorite = deferred()
		sdk.patchTicketsRead.mockReturnValue(favorite.promise)
		const wrapper = mountRow()

		await wrapper.get('.favorite').trigger('click')
		await flushPromises()

		expect(sdk.patchTicketsRead).toHaveBeenCalledWith(expect.objectContaining({
			path: {ticket: 7},
			body: [expect.objectContaining({path: '/is_favorite', value: true})],
		}))
		await vi.waitFor(() => expect(wrapper.get('.ticket').classes()).toContain('is-loading'))

		favorite.resolve({data: {...theTicket, is_favorite: true}})
		await flushPromises()

		expect(wrapper.get('.ticket').classes()).not.toContain('is-loading')
	})

	describe('subticket rendering', () => {
		function ticket(id: number, subticketIds: number[] = []): ITicket {
			return {
				id,
				project_id: 1,
				title: `Ticket ${id}`,
				done: false,
				is_favorite: false,
				related_tickets: {subticket: subticketIds.map(subId => ({id: subId}))},
			} as ITicket
		}

		function mountTree(tickets: ITicket[]) {
			return mount(SingleTicketInProject, {
				props: {theTicket: tickets[0], allTickets: tickets},
				global: globalOptions(),
			})
		}

		function renderedTicketIds(wrapper: ReturnType<typeof mountTree>) {
			return wrapper.findAll('[data-ticket-id]').map(el => Number(el.attributes('data-ticket-id')))
		}

		it('renders each ticket of a diamond graph a bounded number of times', () => {
			// Every ticket of a level is a subticket of every ticket of the level above.
			const levels = 4
			const width = 4
			const ids = Array.from({length: levels}, (_, level) =>
				Array.from({length: width}, (_, i) => 2 + level * width + i))
			const tickets = [
				ticket(1, ids[0]),
				...ids.flatMap((levelIds, level) => levelIds.map(id => ticket(id, ids[level + 1] ?? []))),
			]

			const rendered = renderedTicketIds(mountTree(tickets))

			expect(new Set(rendered)).toEqual(new Set(tickets.map(t => t.id)))
			const edgeCount = tickets.reduce((sum, t) => sum + (t.related_tickets?.subticket?.length ?? 0), 0)
			expect(rendered.length).toBeLessThanOrEqual(edgeCount + 1)
		})

		it('renders a plain tree completely', () => {
			const tickets = [
				ticket(1, [2, 3]),
				ticket(2, [4, 5]),
				ticket(3, [6]),
				ticket(4),
				ticket(5),
				ticket(6),
			]

			expect(renderedTicketIds(mountTree(tickets))).toEqual([1, 2, 4, 5, 3, 6])
		})

		it('stops nesting subtickets after five levels', () => {
			const tickets = Array.from({length: 10}, (_, i) => ticket(i + 1, i < 9 ? [i + 2] : []))

			expect(renderedTicketIds(mountTree(tickets))).toEqual([1, 2, 3, 4, 5, 6])
		})
	})
})
