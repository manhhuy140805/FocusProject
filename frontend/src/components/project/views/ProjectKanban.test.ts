import {shallowMount, flushPromises} from '@vue/test-utils'
import {describe, expect, it, vi, beforeEach} from 'vitest'
import {createPinia} from 'pinia'
import {nextTick} from 'vue'
import draggable from 'zhyswan-vuedraggable'
import {QueryClient, VueQueryPlugin} from '@tanstack/vue-query'

const sdk = vi.hoisted(() => ({
	projectViewBucketsTicketsList: vi.fn(),
	projectViewTicketsList: vi.fn(),
	bucketsUpdate: vi.fn(),
	ticketsCreate: vi.fn(),
	ticketBucketUpdate: vi.fn(),
	ticketsPositionUpdate: vi.fn(),
}))
const {projectViewBucketsTicketsList: loadBoard, projectViewTicketsList: loadBucketPage, bucketsUpdate: updateBucket} = sdk

// Asymmetric positions: the midpoint between the neighbours must differ from the dragged bucket's own position.
const buckets = [
	{id: 1, title: 'First', position: 100, tickets: [{id: 11, title: 'Ticket 11'}], count: 1, limit: 0},
	{id: 2, title: 'Second', position: 250, tickets: [], count: 0, limit: 0},
	{id: 3, title: 'Third', position: 300, tickets: [], count: 0, limit: 0},
]

vi.mock('@/client/generated', () => sdk)
vi.mock('@/message', () => ({error: vi.fn(), success: vi.fn()}))
type TestView = {
	id: number,
	view_kind: 'kanban',
	bucket_configuration_mode: 'manual',
	done_bucket_id?: number,
	default_bucket_id?: number,
}

const project = vi.hoisted(() => ({
	id: 1,
	title: 'Test',
	max_permission: 2,
	views: [] as TestView[],
}))
vi.mock('@/composables/useCurrentProject', () => ({
	useCurrentProject: () => ({
		currentProject: {value: project},
		isPending: {value: false},
	}),
}))

const drop = vi.hoisted(() => ({
	result: {moved: false, targetProjectId: null as number | null},
	ticket: {id: 11, title: 'Ticket 11'},
}))
vi.mock('@/composables/useTicketDragToProject', () => ({
	useTicketDragToProject: () => ({
		handleTicketDropToProject: async (
			_e: unknown,
			onSuccess?: (ticket: unknown, targetProjectId: number) => void,
		) => {
			if (drop.result.moved) onSuccess?.(drop.ticket, drop.result.targetProjectId!)
			return drop.result
		},
	}),
}))

vi.mock('@/stores/auth', () => ({
	useAuthStore: () => ({
		settings: {
			frontend_settings: {
				always_show_bucket_ticket_count: false,
				quick_add_magic_mode: 'vikunja',
				quick_add_default_reminders: [],
			},
		},
	}),
}))

vi.mock('@/client/queries/savedFilters', () => ({
	savedFilterQuery: (id: number) => ({
		queryKey: ['saved-filters', 'detail', id],
		queryFn: async () => null,
		enabled: false,
	}),
}))

vi.mock('@vueuse/router', () => ({
	useRouteQuery: () => ({value: undefined}),
}))

vi.mock('vue-router', () => ({
	useRouter: () => ({push: vi.fn(), currentRoute: {value: {fullPath: '/', params: {}}}}),
}))

vi.mock('vue-i18n', async importOriginal => ({
	...await importOriginal<typeof import('vue-i18n')>(),
	useI18n: () => ({t: (key: string) => key}),
}))

import ProjectKanban from './ProjectKanban.vue'
import {kanbanKeys, normalizeBucket, type BoardData} from '@/client/queries/kanban'
import {projectKeys} from '@/client/queries/projects'
import {error} from '@/message'

let queryClient: QueryClient

const defaultView: TestView = {id: 10, view_kind: 'kanban', bucket_configuration_mode: 'manual'}

async function mountKanban(
	stubs: Record<string, unknown> = {},
	projectId = 1,
	view: TestView = defaultView,
) {
	queryClient = new QueryClient()
	// ProjectView only mounts a board once the project with its views is cached.
	queryClient.setQueryData(projectKeys.detail(project.id), project)
	const wrapper = shallowMount(ProjectKanban, {
		props: {
			isLoadingProject: false,
			projectId,
			viewId: view.id,
			view,
		},
		global: {
			plugins: [createPinia(), [VueQueryPlugin, {queryClient}]],
			mocks: {$t: (key: string) => key},
			directives: {focus: () => {}, tooltip: () => {}, cy: () => {}},
			stubs: {
				ProjectWrapper: {template: '<div><slot name="default"/></div>'},
				...stubs,
			},
		},
	})

	await flushPromises()
	return wrapper
}

// vuedraggable is stubbed away by shallowMount, but the add ticket control lives in its footer slot.
const DRAGGABLE_STUB = {
	props: ['modelValue'],
	template: '<ul><template v-for="(element, index) in modelValue"><slot name="item" :element="element" :index="index" /></template><slot name="footer" /></ul>',
}

function dragEndEvent(bucketId: string) {
	const item = document.createElement('li')
	item.dataset.bucketId = bucketId
	// The DOM index sortable reports does not have to be a valid bucket index
	return {item, newIndex: 42}
}

function ticketDragEndEvent(ticketId: number, bucketIndex = 0) {
	const item = document.createElement('li')
	item.dataset.ticketId = String(ticketId)
	const list = document.createElement('ul')
	list.dataset.bucketIndex = String(bucketIndex)
	return {item, to: list, from: list, originalEvent: new MouseEvent('mouseup'), newIndex: 0}
}

function ticketDropEvent(ticketId: number, fromIndex: number, toIndex: number) {
	const event = ticketDragEndEvent(ticketId, fromIndex)
	const to = document.createElement('ul')
	to.dataset.bucketIndex = String(toIndex)
	return {...event, to}
}

// The bucket draggable comes first, each bucket renders its own ticket draggable after it.
function ticketDraggable(wrapper: Awaited<ReturnType<typeof mountKanban>>) {
	return wrapper.findAllComponents(draggable)[1]
}

function cachedBoard() {
	const entries = queryClient.getQueriesData<{
		buckets: {id: number, tickets: {id: number}[], count: number}[],
	}>({queryKey: ['kanban']})
	return entries[0][1]
}

function boardFor(view: number) {
	return queryClient.getQueriesData<BoardData>({queryKey: ['kanban']})
		.find(([key]) => key[2] === view)?.[1]
}

function ticketIds(board: BoardData | undefined, bucketIndex: number) {
	return board?.buckets[bucketIndex].tickets.map(ticket => ticket.id)
}

type KanbanVm = {
	updateTickets: (bucketId: number, tickets: unknown[]) => void,
	dragLocked: boolean,
}

function dragTicketAcross(
	wrapper: Awaited<ReturnType<typeof mountKanban>>,
	ticketId: number,
	fromIndex: number,
	toIndex: number,
) {
	const vm = wrapper.vm as unknown as KanbanVm
	const board = boardFor(10)!
	const ticket = board.buckets[fromIndex].tickets.find(item => item.id === ticketId)!
	const list = ticketDraggable(wrapper)
	list.vm.$emit('start', ticketDragEndEvent(ticketId, fromIndex))
	vm.updateTickets(board.buckets[fromIndex].id, [])
	vm.updateTickets(board.buckets[toIndex].id, [ticket])
	list.vm.$emit('end', ticketDropEvent(ticketId, fromIndex, toIndex))
}

describe('ProjectKanban', () => {
	beforeEach(() => {
		updateBucket.mockClear()
		updateBucket.mockResolvedValue({data: {id: 2, position: 200}})
		loadBoard.mockClear()
		loadBoard.mockResolvedValue({data: {items: buckets}})
		loadBucketPage.mockClear()
		loadBucketPage.mockResolvedValue({data: {items: []}})
		sdk.ticketsCreate.mockReset()
		sdk.ticketBucketUpdate.mockReset()
		sdk.ticketBucketUpdate.mockResolvedValue({data: {ticket_id: 11, bucket_id: 2}})
		sdk.ticketsPositionUpdate.mockReset()
		sdk.ticketsPositionUpdate.mockResolvedValue({data: {ticket_id: 11, position: 1}})
		drop.result = {moved: false, targetProjectId: null}
		project.views = [defaultView]
		vi.mocked(error).mockClear()
	})

	it('shows the limit on headers when one is set and hides bare counts by default', async () => {
		loadBoard.mockResolvedValue({data: {items: [{...buckets[0], limit: 5}, buckets[1], buckets[2]]}})
		const wrapper = await mountKanban({BucketDraggable: DRAGGABLE_STUB, TicketDraggable: DRAGGABLE_STUB})

		const columns = wrapper.findAll('.bucket[data-bucket-id]')
		expect(columns[0].get('.limit').text()).toContain('1/5')
		expect(columns[1].find('.limit').exists()).toBe(false)
	})

	it('renders a colored top bar and the ticket count for every bucket', async () => {
		loadBoard.mockResolvedValue({data: {items: [{...buckets[0], count: 4}, buckets[1], buckets[2]]}})
		const wrapper = await mountKanban({BucketDraggable: DRAGGABLE_STUB, TicketDraggable: DRAGGABLE_STUB})

		const columns = wrapper.findAll('.bucket[data-bucket-id]')
		expect(columns).toHaveLength(3)
		columns.forEach(column => expect(column.find('.bucket-accent').exists()).toBe(true))
		expect(columns[0].get('.bucket-count').text()).toBe('4')
		expect(columns[1].get('.bucket-count').text()).toBe('0')
	})

	it('puts the add ticket control directly under the bucket title', async () => {
		const wrapper = await mountKanban({BucketDraggable: DRAGGABLE_STUB, TicketDraggable: DRAGGABLE_STUB})

		const bucket = wrapper.findAll('.bucket[data-bucket-id]')[0]
		const header = bucket.get('.bucket-header')
		// The thin accent bar sits between the header and the footer.
		const accent = header.element.nextElementSibling
		expect(accent).toBe(bucket.get('.bucket-accent').element)
		expect(accent?.nextElementSibling).toBe(bucket.get('.bucket-footer').element)
	})

	it('saves the position of the dropped bucket', async () => {
		const wrapper = await mountKanban()

		wrapper.findComponent(draggable).vm.$emit('end', dragEndEvent('2'))
		await flushPromises()

		expect(updateBucket).toHaveBeenCalledWith(expect.objectContaining({
			path: {project: 1, view: 10, bucket: 2},
			body: expect.objectContaining({position: 200}),
		}))
	})

	it('keeps the add bucket column while the board refetches in the background', async () => {
		const wrapper = await mountKanban()
		expect(wrapper.find('.new-bucket').exists()).toBe(true)

		loadBoard.mockReturnValue(new Promise(() => {}))
		queryClient.refetchQueries()
		await nextTick()

		expect(wrapper.find('.new-bucket').exists()).toBe(true)
	})

	it('does not load another bucket page while a ticket is dragged out of the bucket', async () => {
		const wrapper = await mountKanban()
		// The scroll handler is wired through vuedraggable's component-data, which the stub does not render.
		const vm = wrapper.vm as unknown as {
			updateTickets: (bucketId: number, tickets: unknown[]) => void,
			handleTicketContainerScroll: (id: number, el: HTMLElement) => void,
		}

		vm.updateTickets(1, [])
		vm.handleTicketContainerScroll(1, document.createElement('div'))
		await flushPromises()

		expect(loadBucketPage).not.toHaveBeenCalled()
	})

	it('marks the board as dragging while a ticket is dragged', async () => {
		const wrapper = await mountKanban({BucketDraggable: DRAGGABLE_STUB, TicketDraggable: DRAGGABLE_STUB})
		const event = ticketDragEndEvent(11)

		ticketDraggable(wrapper).vm.$emit('start', event)
		await nextTick()
		expect(wrapper.find('.kanban').classes()).toContain('is-dragging')

		ticketDraggable(wrapper).vm.$emit('end', event)
		await flushPromises()
		expect(wrapper.find('.kanban').classes()).not.toContain('is-dragging')
	})

	it('marks the board as dragging while a bucket is dragged', async () => {
		const wrapper = await mountKanban({BucketDraggable: DRAGGABLE_STUB, TicketDraggable: DRAGGABLE_STUB})

		wrapper.findAllComponents(draggable)[0].vm.$emit('start')
		await nextTick()
		expect(wrapper.find('.kanban').classes()).toContain('is-dragging')

		wrapper.findAllComponents(draggable)[0].vm.$emit('end', dragEndEvent('2'))
		await flushPromises()
		expect(wrapper.find('.kanban').classes()).not.toContain('is-dragging')
	})

	it('does not refetch the board after a ticket was dropped on another project', async () => {
		const wrapper = await mountKanban({BucketDraggable: DRAGGABLE_STUB, TicketDraggable: DRAGGABLE_STUB})
		drop.result = {moved: true, targetProjectId: 2}
		loadBoard.mockClear()

		ticketDraggable(wrapper).vm.$emit('end', ticketDragEndEvent(11))
		await flushPromises()

		expect(loadBoard).not.toHaveBeenCalled()
	})

	it('drops the card from a saved filter board when the ticket moved to another project', async () => {
		const wrapper = await mountKanban({BucketDraggable: DRAGGABLE_STUB, TicketDraggable: DRAGGABLE_STUB}, -2)
		drop.result = {moved: true, targetProjectId: 2}

		ticketDraggable(wrapper).vm.$emit('end', ticketDragEndEvent(11))
		await flushPromises()

		expect(cachedBoard()?.buckets[0].tickets).toEqual([])
		expect(cachedBoard()?.buckets[0].count).toBe(0)
	})

	it('leaves a real project board to the mutation when the ticket moved to another project', async () => {
		const wrapper = await mountKanban({BucketDraggable: DRAGGABLE_STUB, TicketDraggable: DRAGGABLE_STUB})
		drop.result = {moved: true, targetProjectId: 2}

		ticketDraggable(wrapper).vm.$emit('end', ticketDragEndEvent(11))
		await flushPromises()

		expect(cachedBoard()?.buckets[0].tickets).toHaveLength(1)
		expect(cachedBoard()?.buckets[0].count).toBe(1)
	})

	it('re-enables the add ticket input once the create settles, without a board request', async () => {
		const wrapper = await mountKanban({BucketDraggable: DRAGGABLE_STUB, TicketDraggable: DRAGGABLE_STUB})
		let resolveCreate!: (value: unknown) => void
		sdk.ticketsCreate.mockImplementation(() => new Promise(resolve => { resolveCreate = resolve }))

		;(wrapper.vm as unknown as {toggleShowNewTicketInput: (id: number) => void}).toggleShowNewTicketInput(1)
		await nextTick()
		await wrapper.find('.bucket-footer input').setValue('New ticket')
		await wrapper.find('.bucket-footer input').trigger('keyup.enter')
		await flushPromises()
		expect(wrapper.find('.bucket-footer input').attributes('disabled')).toBeDefined()

		loadBoard.mockClear()
		resolveCreate({data: {id: 12, title: 'New ticket', project_id: 1, bucket_id: 1}})
		await flushPromises()

		expect(wrapper.find('.bucket-footer input').attributes('disabled')).toBeUndefined()
		expect(loadBoard).not.toHaveBeenCalled()
	})

	it('closes the add ticket input when the created ticket fills the bucket limit', async () => {
		loadBoard.mockResolvedValue({data: {items: [{...buckets[0], count: 1, limit: 2}, buckets[1], buckets[2]]}})
		sdk.ticketsCreate.mockResolvedValue({data: {id: 12, title: 'New ticket', project_id: 1, bucket_id: 1}})
		const wrapper = await mountKanban({BucketDraggable: DRAGGABLE_STUB, TicketDraggable: DRAGGABLE_STUB})

		;(wrapper.vm as unknown as {toggleShowNewTicketInput: (id: number) => void}).toggleShowNewTicketInput(1)
		await nextTick()
		await wrapper.find('.bucket-footer input').setValue('New ticket')
		await wrapper.find('.bucket-footer input').trigger('keyup.enter')
		await flushPromises()

		expect(wrapper.find('.bucket-footer input').exists()).toBe(false)
	})

	it('does nothing when the dropped bucket is gone', async () => {
		const wrapper = await mountKanban()

		wrapper.findComponent(draggable).vm.$emit('end', dragEndEvent('42'))

		expect(updateBucket).not.toHaveBeenCalled()
	})

	it('moves a ticket released over the lower part of an empty bucket', async () => {
		const wrapper = await mountKanban({BucketDraggable: DRAGGABLE_STUB, TicketDraggable: DRAGGABLE_STUB})
		const ticketList = ticketDraggable(wrapper)
		const sourceItem = document.createElement('li')
		sourceItem.dataset.ticketId = '11'
		const sourceList = document.createElement('ul')
		sourceList.dataset.bucketIndex = '0'
		ticketList.vm.$emit('start', {item: sourceItem, from: sourceList})
		// Sortable ignores the last dragover after a same-list swap and reports the source list as the drop target.
		const targetList = document.createElement('ul')
		targetList.className = 'tickets'
		targetList.dataset.bucketIndex = '1'
		const lowerPart = document.createElement('div')
		targetList.append(lowerPart)
		document.body.append(targetList)
		const elementFromPoint = vi.fn(() => lowerPart)
		document.elementFromPoint = elementFromPoint
		document.dispatchEvent(new MouseEvent('dragover', {clientX: 120, clientY: 340}))

		ticketList.vm.$emit('end', {item: sourceItem, from: sourceList, to: sourceList, originalEvent: new MouseEvent('drop'), newIndex: 0})
		await flushPromises()

		expect(elementFromPoint).toHaveBeenCalledWith(120, 340)
		expect(sdk.ticketBucketUpdate).toHaveBeenCalledWith(expect.objectContaining({
			path: {project: 1, view: 10, bucket: 2},
			body: {ticket_id: 11},
		}))
		targetList.remove()
		delete (document as {elementFromPoint?: unknown}).elementFromPoint
	})

	it('rolls back a cross-bucket drop rejected by the bucket limit and notifies', async () => {
		const wrapper = await mountKanban({BucketDraggable: DRAGGABLE_STUB, TicketDraggable: DRAGGABLE_STUB})
		const before = JSON.parse(JSON.stringify(cachedBoard()))
		const failure = Object.assign(new Error('bucket limit'), {status: 412, code: 10004})
		sdk.ticketBucketUpdate.mockRejectedValue(failure)
		loadBoard.mockClear()

		dragTicketAcross(wrapper, 11, 0, 1)
		await flushPromises()

		expect(sdk.ticketBucketUpdate).toHaveBeenCalledWith({
			path: {project: 1, view: 10, bucket: 2},
			body: {ticket_id: 11},
		})
		expect(error).toHaveBeenCalledWith(failure)
		expect(cachedBoard()).toEqual(before)
		expect(wrapper.findAll('.bucket')[0].findAll('.ticket-item')).toHaveLength(1)
		expect(wrapper.findAll('.bucket')[1].findAll('.ticket-item')).toHaveLength(0)
		expect(sdk.ticketsPositionUpdate).not.toHaveBeenCalled()
		expect(loadBoard).not.toHaveBeenCalled()
	})

	it('rolls back a cross-bucket drop when the network fails', async () => {
		const wrapper = await mountKanban({BucketDraggable: DRAGGABLE_STUB, TicketDraggable: DRAGGABLE_STUB})
		const before = JSON.parse(JSON.stringify(cachedBoard()))
		const failure = new TypeError('Failed to fetch')
		sdk.ticketBucketUpdate.mockRejectedValue(failure)

		dragTicketAcross(wrapper, 11, 0, 1)
		await flushPromises()

		expect(error).toHaveBeenCalledWith(failure)
		expect(cachedBoard()).toEqual(before)
		expect(wrapper.findAll('.bucket')[0].findAll('.ticket-item')).toHaveLength(1)
		expect(wrapper.findAll('.bucket')[1].findAll('.ticket-item')).toHaveLength(0)
	})

	it('rolls back an intra-bucket reorder when the position request fails', async () => {
		loadBoard.mockResolvedValue({
			data: {
				items: [
					{
						id: 1,
						title: 'First',
						position: 100,
						count: 3,
						limit: 0,
						tickets: [
							{id: 11, title: 'Ticket 11', position: 100},
							{id: 12, title: 'Ticket 12', position: 250},
							{id: 13, title: 'Ticket 13', position: 300},
						],
					},
					{id: 2, title: 'Second', position: 250, count: 0, limit: 0, tickets: []},
					{id: 3, title: 'Third', position: 300, count: 0, limit: 0, tickets: []},
				],
			},
		})
		const wrapper = await mountKanban({BucketDraggable: DRAGGABLE_STUB, TicketDraggable: DRAGGABLE_STUB})
		const before = JSON.parse(JSON.stringify(cachedBoard()))
		const failure = new TypeError('Failed to fetch')
		sdk.ticketsPositionUpdate.mockRejectedValue(failure)
		const vm = wrapper.vm as unknown as KanbanVm
		const [first, second, third] = boardFor(10)!.buckets[0].tickets
		const list = ticketDraggable(wrapper)

		list.vm.$emit('start', ticketDragEndEvent(13, 0))
		vm.updateTickets(1, [first, third, second])
		list.vm.$emit('end', ticketDragEndEvent(13, 0))
		await flushPromises()

		expect(sdk.ticketsPositionUpdate).toHaveBeenCalledWith({
			path: {ticket: 13},
			body: {project_view_id: 10, position: 175},
		})
		expect(sdk.ticketBucketUpdate).not.toHaveBeenCalled()
		expect(error).toHaveBeenCalledWith(failure)
		expect(cachedBoard()).toEqual(before)
		expect(wrapper.findAll('.bucket')[0].findAll('.ticket-item')
			.map(item => item.attributes('data-ticket-id'))).toEqual(['11', '12', '13'])
	})

	it('moves a ticket into the done bucket and reconciles the other cached views without refetching', async () => {
		const doneView: TestView = {
			id: 10,
			view_kind: 'kanban',
			bucket_configuration_mode: 'manual',
			done_bucket_id: 2,
			default_bucket_id: 1,
		}
		const otherView: TestView = {
			id: 5,
			view_kind: 'kanban',
			bucket_configuration_mode: 'manual',
			done_bucket_id: 5,
			default_bucket_id: 4,
		}
		project.views = [doneView, otherView]
		const wrapper = await mountKanban(
			{BucketDraggable: DRAGGABLE_STUB, TicketDraggable: DRAGGABLE_STUB},
			1,
			doneView,
		)
		queryClient.setQueryData(kanbanKeys.board(1, 5), {
			buckets: [
				normalizeBucket({id: 4, count: 1, tickets: [{id: 11, project_id: 1, done: false, position: 100}]}),
				normalizeBucket({id: 5, count: 0, tickets: []}),
			],
		})
		sdk.ticketBucketUpdate.mockResolvedValue({
			data: {bucket_id: 2, ticket: {id: 11, project_id: 1, done: true, bucket_id: 2}},
		})
		loadBoard.mockClear()

		dragTicketAcross(wrapper, 11, 0, 1)
		await flushPromises()

		expect(ticketIds(boardFor(10), 0)).toEqual([])
		expect(boardFor(10)?.buckets[1].tickets).toMatchObject([{id: 11, done: true}])
		expect(ticketIds(boardFor(5), 0)).toEqual([])
		expect(boardFor(5)?.buckets[1].tickets).toMatchObject([{id: 11, done: true}])
		expect(loadBoard).not.toHaveBeenCalled()
	})

	it('moves a ticket out of the done bucket and clears done in the other cached views', async () => {
		const doneView: TestView = {
			id: 10,
			view_kind: 'kanban',
			bucket_configuration_mode: 'manual',
			done_bucket_id: 2,
			default_bucket_id: 1,
		}
		const otherView: TestView = {
			id: 5,
			view_kind: 'kanban',
			bucket_configuration_mode: 'manual',
			done_bucket_id: 5,
			default_bucket_id: 4,
		}
		loadBoard.mockResolvedValue({
			data: {
				items: [
					{id: 1, title: 'First', position: 100, count: 0, limit: 0, tickets: []},
					{
						id: 2,
						title: 'Second',
						position: 250,
						count: 1,
						limit: 0,
						tickets: [{id: 11, title: 'Ticket 11', position: 100, done: true}],
					},
					{id: 3, title: 'Third', position: 300, count: 0, limit: 0, tickets: []},
				],
			},
		})
		project.views = [doneView, otherView]
		const wrapper = await mountKanban(
			{BucketDraggable: DRAGGABLE_STUB, TicketDraggable: DRAGGABLE_STUB},
			1,
			doneView,
		)
		queryClient.setQueryData(kanbanKeys.board(1, 5), {
			buckets: [
				normalizeBucket({id: 4, count: 0, tickets: []}),
				normalizeBucket({id: 5, count: 1, tickets: [{id: 11, project_id: 1, done: true, position: 100}]}),
			],
		})
		sdk.ticketBucketUpdate.mockResolvedValue({
			data: {bucket_id: 1, ticket: {id: 11, project_id: 1, done: false, bucket_id: 1}},
		})
		loadBoard.mockClear()

		dragTicketAcross(wrapper, 11, 1, 0)
		await flushPromises()

		expect(boardFor(10)?.buckets[0].tickets).toMatchObject([{id: 11, done: false}])
		expect(ticketIds(boardFor(10), 1)).toEqual([])
		expect(boardFor(5)?.buckets[0].tickets).toMatchObject([{id: 11, done: false}])
		expect(ticketIds(boardFor(5), 1)).toEqual([])
		expect(loadBoard).not.toHaveBeenCalled()
	})

	it('keeps the moved card busy and locks dragging until the request settles', async () => {
		const wrapper = await mountKanban({BucketDraggable: DRAGGABLE_STUB, TicketDraggable: DRAGGABLE_STUB})
		let resolveMove!: (value: unknown) => void
		sdk.ticketBucketUpdate.mockImplementation(() => new Promise(resolve => { resolveMove = resolve }))

		dragTicketAcross(wrapper, 11, 0, 1)
		await flushPromises()

		const vm = wrapper.vm as unknown as KanbanVm
		expect(vm.dragLocked).toBe(true)
		const card = wrapper.findAll('.ticket-item')
			.find(item => item.attributes('data-ticket-id') === '11')!
		expect(card.classes()).toContain('is-pending')
		expect(card.attributes('aria-busy')).toBeDefined()

		resolveMove({data: {bucket_id: 2, ticket: {id: 11, project_id: 1, done: false}}})
		await flushPromises()

		expect(vm.dragLocked).toBe(false)
		expect(wrapper.find('.ticket-item.is-pending').exists()).toBe(false)
	})
})
