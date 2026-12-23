import {describe, it, expect, beforeEach, afterEach, vi} from 'vitest'
import {defineComponent, h, nextTick} from 'vue'
import {mount, flushPromises, enableAutoUnmount} from '@vue/test-utils'
import {setActivePinia, createPinia} from 'pinia'
import {createRouter, createMemoryHistory, RouterView, type Router} from 'vue-router'

import type {Ticket as ITicket} from '@/client/generated'
import {createTicketDraft} from '@/helpers/ticket'
import {normalizeTicket} from '@/client/queries/tickets'

import {QueryClient, VueQueryPlugin} from '@tanstack/vue-query'

type TicketListRequest = {
	path: {project: number, view: number},
	query: Record<string, unknown> & {page: number},
}

const sdk = vi.hoisted(() => ({
	projectViewTicketsList: vi.fn(),
}))

vi.mock('@/client/generated', () => sdk)

function ticketListResponse(items: ITicket[], page: number) {
	return {
		data: {
			items,
			page,
			total_pages: 5,
		},
	}
}

vi.mock('@/message', () => ({error: vi.fn(), success: vi.fn()}))
import {error} from '@/message'
const queryClient = new QueryClient({defaultOptions: {queries: {retry: false}}})

beforeEach(() => {
	queryClient.clear()
	localStorage.clear()
	setActivePinia(createPinia())
	vi.mocked(error).mockClear()
	sdk.projectViewTicketsList.mockReset()
	sdk.projectViewTicketsList.mockImplementation(
		async ({query}: TicketListRequest) => ticketListResponse([], query.page),
	)
})

import {useTicketList, buildStoredQuery} from './useTicketList'
import {useViewFiltersStore} from '@/stores/viewFilters'

enableAutoUnmount(afterEach)

describe('buildStoredQuery', () => {
	it('includes sort when set', () => {
		expect(buildStoredQuery({sort: 'due_date:asc', filter: undefined, s: undefined, page: 1}))
			.toEqual({sort: 'due_date:asc'})
	})

	it('includes filter and search when set', () => {
		expect(buildStoredQuery({sort: undefined, filter: 'done = false', s: 'foo', page: 1}))
			.toEqual({filter: 'done = false', s: 'foo'})
	})

	it('omits page when it equals the default of 1', () => {
		expect(buildStoredQuery({sort: 'id:desc', filter: undefined, s: undefined, page: 1}))
			.toEqual({sort: 'id:desc'})
	})

	it('includes page when greater than 1', () => {
		expect(buildStoredQuery({sort: undefined, filter: undefined, s: undefined, page: 3}))
			.toEqual({page: '3'})
	})

	it('returns an empty object when nothing is set', () => {
		expect(buildStoredQuery({sort: undefined, filter: undefined, s: undefined, page: 1}))
			.toEqual({})
	})

	it('skips empty strings', () => {
		expect(buildStoredQuery({sort: '', filter: '', s: '', page: 1}))
			.toEqual({})
	})
})

function lastQuery(): Record<string, unknown> {
	return (sdk.projectViewTicketsList.mock.lastCall?.[0] as TicketListRequest).query
}

function listRequests() {
	return sdk.projectViewTicketsList.mock.calls.map(([request]) => ({
		path: (request as TicketListRequest).path,
		query: (request as TicketListRequest).query,
	}))
}

async function mountTicketList(query: Record<string, string>): Promise<Router> {
	const router = createRouter({
		history: createMemoryHistory(),
		routes: [{path: '/', name: 'home', component: {render: () => null}}],
	})
	await router.push({path: '/', query})
	await router.isReady()

	const TestComponent = defineComponent({
		setup() {
			useTicketList(() => 1, () => 1)
			return () => h('div')
		},
	})

	mount(TestComponent, {global: {plugins: [router, [VueQueryPlugin, {queryClient}]]}})
	await flushPromises()
	await nextTick()
	return router
}

describe('useTicketList sort handling for relevance ranking', () => {
	it('moves the id sort behind other fields without dropping them', async () => {
		await mountTicketList({sort: 'title:asc,id:desc,priority:desc'})

		expect(lastQuery().sort_by).toEqual(['title', 'priority', 'id'])
		expect(lastQuery().order_by).toEqual(['asc', 'desc', 'desc'])
	})

	it('omits the sort while searching with the default sort so the backend ranks by relevance', async () => {
		await mountTicketList({s: 'find me'})

		const query = lastQuery()
		expect(query.q).toBe('find me')
		expect(query.sort_by).toEqual([])
		expect(query.order_by).toEqual([])
	})

	it('keeps an explicit user sort while searching so the user sort is respected', async () => {
		await mountTicketList({s: 'find me', sort: 'title:asc'})

		const query = lastQuery()
		expect(query.q).toBe('find me')
		expect(query.sort_by).toEqual(['title'])
		expect(query.order_by).toEqual(['asc'])
	})

	it.each(['abc', '0'])('loads the first page when the url asks for page %s', async (page) => {
		await mountTicketList({page})

		expect(lastQuery().page).toBe(1)
	})

	it('sends the default sort when not searching', async () => {
		await mountTicketList({})

		const query = lastQuery()
		expect(query.q).toBe('')
		// id always sorts last so other sort columns take precedence.
		expect(query.sort_by).toEqual(['id'])
		expect(query.order_by).toEqual(['desc'])
	})
})

describe('useTicketList error reporting', () => {
	it('toasts a failing load instead of showing an empty list', async () => {
		sdk.projectViewTicketsList.mockRejectedValueOnce(new Error('Server is on fire'))

		await mountTicketList({})
		await flushPromises()

		expect(error).toHaveBeenCalledWith(expect.objectContaining({message: 'Server is on fire'}))
	})

	it('stays silent when the request was aborted', async () => {
		sdk.projectViewTicketsList.mockRejectedValueOnce(new DOMException('aborted', 'AbortError'))

		await mountTicketList({})
		await flushPromises()

		expect(error).not.toHaveBeenCalled()
	})
})

async function mountRoutedTicketList() {
	let ticketList: ReturnType<typeof useTicketList>
	const List = defineComponent({
		props: {projectId: {type: Number, required: true}, viewId: {type: Number, required: true}},
		setup(props) {
			ticketList = useTicketList(() => props.projectId, () => props.viewId, {position: 'asc'})
			return () => h('div')
		},
	})
	const View = defineComponent({
		props: {projectId: Number, viewId: Number},
		setup: props => () => h(List, {projectId: props.projectId!, viewId: props.viewId!}),
	})
	const router = createRouter({
		history: createMemoryHistory(),
		routes: [{
			path: '/projects/:projectId',
			redirect: to => `/projects/${to.params.projectId}/${to.params.projectId}1`,
		}, {
			path: '/projects/:projectId/:viewId',
			component: View,
			props: route => ({projectId: Number(route.params.projectId), viewId: Number(route.params.viewId)}),
		}],
	})
	await router.push('/projects/1/11')
	mount(defineComponent({render: () => h(RouterView)}), {global: {plugins: [router, [VueQueryPlugin, {queryClient}]]}})
	await flushPromises()
	return {router, ticketList: ticketList!}
}

describe('useTicketList navigation and lazy loading', () => {
	it('restores the sort when returning to a project', async () => {
		const {router, ticketList} = await mountRoutedTicketList()
		ticketList.sortByParam.value = {due_date: 'asc'}
		await flushPromises()

		sdk.projectViewTicketsList.mockClear()
		await router.push('/projects/2/21')
		await flushPromises()
		expect(listRequests()).toEqual([{
			path: {project: 2, view: 21},
			query: expect.objectContaining({sort_by: ['position'], order_by: ['asc'], page: 1}),
		}])
		expect(ticketList.sortByParam.value).toEqual({position: 'asc'})

		sdk.projectViewTicketsList.mockClear()
		await router.push('/projects/1/11')
		await flushPromises()
		expect(listRequests()).toEqual([{
			path: {project: 1, view: 11},
			query: expect.objectContaining({sort_by: ['due_date'], order_by: ['asc'], page: 1}),
		}])
		expect(router.currentRoute.value.query.sort).toBe('due_date:asc')
		expect(ticketList.sortByParam.value).toEqual({due_date: 'asc'})
	})

	it('keeps the sort when re-opening the already open project via its link', async () => {
		const {router, ticketList} = await mountRoutedTicketList()
		ticketList.sortByParam.value = {due_date: 'asc'}
		await flushPromises()

		sdk.projectViewTicketsList.mockClear()
		await router.push('/projects/1')
		await flushPromises()
		expect(router.currentRoute.value.query.sort).toBe('due_date:asc')
		expect(ticketList.sortByParam.value).toEqual({due_date: 'asc'})
		expect(listRequests().every(r => (r.query.sort_by as string[])[0] === 'due_date')).toBe(true)
	})

	it('keeps the default sort once the user picks it', async () => {
		const {router, ticketList} = await mountRoutedTicketList()
		await router.push('/projects/1')
		await flushPromises()
		ticketList.sortByParam.value = {due_date: 'asc'}
		await flushPromises()

		ticketList.sortByParam.value = {position: 'asc'}
		await flushPromises()
		expect(router.currentRoute.value.query.sort).toBeUndefined()
		expect(ticketList.sortByParam.value).toEqual({position: 'asc'})
	})

	it('loads a restored saved query once and never with the pre-restore params', async () => {
		const {router} = await mountRoutedTicketList()
		useViewFiltersStore().setViewQuery(21, {sort: 'due_date:asc', page: '2'})

		sdk.projectViewTicketsList.mockClear()
		await router.push('/projects/2/21')
		await flushPromises()

		// A stale stored page is dropped: the list lazy-loads from page 1 now.
		expect(listRequests()).toEqual([{
			path: {project: 2, view: 21},
			query: expect.objectContaining({sort_by: ['due_date'], order_by: ['asc'], page: 1}),
		}])
	})

	it('ignores a response from a project the user has left', async () => {
		const {router, ticketList} = await mountRoutedTicketList()
		let resolveOld!: (response: unknown) => void
		let resolveCurrent!: (response: unknown) => void
		sdk.projectViewTicketsList.mockImplementationOnce(() => new Promise(resolve => { resolveOld = resolve }))
		const previousLoad = ticketList.loadTickets()

		sdk.projectViewTicketsList.mockImplementationOnce(() => new Promise(resolve => { resolveCurrent = resolve }))
		await router.push('/projects/2/21')
		await flushPromises()
		expect(ticketList.tickets.value).toEqual([])

		const currentTickets = [normalizeTicket(createTicketDraft({id: 2, project_id: 2, title: 'Current project ticket'}))]
		resolveCurrent(ticketListResponse(currentTickets, 1))
		await flushPromises()
		expect(ticketList.tickets.value).toEqual(currentTickets)

		resolveOld(ticketListResponse([createTicketDraft({id: 1, project_id: 1, title: 'Previous project ticket'})], 1))
		await previousLoad
		expect(ticketList.tickets.value).toEqual(currentTickets)
	})

	it('reloads from the first page when the user changes the sort', async () => {
		const {ticketList} = await mountRoutedTicketList()
		await flushPromises()

		sdk.projectViewTicketsList.mockClear()
		ticketList.sortByParam.value = {due_date: 'asc'}
		await flushPromises()
		expect(lastQuery().sort_by).toEqual(['due_date'])
		expect(listRequests().every(r => r.query.page === 1)).toBe(true)
	})
})
