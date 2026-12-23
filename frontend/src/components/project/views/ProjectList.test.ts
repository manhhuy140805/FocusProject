import {shallowMount, flushPromises} from '@vue/test-utils'
import {describe, expect, it, vi, beforeEach} from 'vitest'
import {QueryClient, VueQueryPlugin} from '@tanstack/vue-query'
import {nextTick} from 'vue'
import {createRouter, createMemoryHistory} from 'vue-router'
import {createPinia} from 'pinia'
import draggable from 'zhyswan-vuedraggable'

import type {Ticket as ITicket} from '@/client/generated'

const sdk = vi.hoisted(() => ({
	ticketsPositionUpdate: vi.fn(),
	projectViewTicketsList: vi.fn(),
}))
const {ticketsPositionUpdate: updatePosition} = sdk

vi.mock('@/client/generated', () => sdk)
vi.mock('@/stores/auth', () => ({useAuthStore: () => ({settings: {timezone: 'UTC'}})}))
vi.mock('@/message', () => ({error: vi.fn()}))
vi.mock('@/composables/useTicketDragToProject', () => ({
	useTicketDragToProject: () => ({
		handleTicketDropToProject: async () => ({moved: false, targetProjectId: null}),
	}),
}))

vi.mock('@/stores/base', () => ({
	useBaseStore: () => ({setHasTickets: vi.fn()}),
}))

vi.mock('@/composables/useCurrentProject', () => ({
	useCurrentProject: () => ({
		currentProject: {value: {id: 1, max_permission: 2}},
		isPending: {value: false},
	}),
}))

vi.mock('vue-i18n', async importOriginal => ({
	...await importOriginal<typeof import('vue-i18n')>(),
	useI18n: () => ({t: (key: string) => key}),
}))

import ProjectList from './ProjectList.vue'

function makeTicket(id: number, position: number): ITicket {
	return {id, title: `Ticket ${id}`, position} as ITicket
}

async function mountList() {
	const router = createRouter({history: createMemoryHistory(), routes: [{path: '/', component: {render: () => null}}]})
	await router.push('/')
	const wrapper = shallowMount(ProjectList, {
		props: {
			isLoadingProject: false,
			projectId: 1,
			viewId: 10,
			view: {id: 10, view_kind: 'list'},
		},
		global: {
			plugins: [
				router,
				createPinia(),
				[VueQueryPlugin, {queryClient: new QueryClient({defaultOptions: {queries: {retry: false}}})}],
			],
			mocks: {$t: (key: string) => key},
			stubs: {
				ProjectWrapper: {template: '<div><slot name="default"/></div>'},
			},
		},
	})

	await flushPromises()

	return wrapper
}

function dragEndEvent(ticketId: string, newIndex: number) {
	const item = document.createElement('li')
	item.dataset.ticketId = ticketId
	const list = document.createElement('ul')
	return {item, to: list, from: list, newIndex}
}

describe('ProjectList', () => {
	beforeEach(() => {
		updatePosition.mockReset()
		updatePosition.mockResolvedValue({data: {position: 200}})
		// Asymmetric positions: the midpoint between the neighbours must differ from the dragged ticket's own position.
		sdk.projectViewTicketsList.mockResolvedValue({
			data: {
				items: [makeTicket(1, 100), makeTicket(2, 250), makeTicket(3, 300)],
				page: 1,
				total_pages: 1,
			},
		})
	})

	it('saves the position of the dropped ticket', async () => {
		const wrapper = await mountList()

		// The DOM index sortable reports can point past the last ticket
		wrapper.findComponent(draggable).vm.$emit('end', dragEndEvent('2', 42))
		await flushPromises()

		expect(updatePosition).toHaveBeenCalledWith(expect.objectContaining({
			path: {ticket: 2},
			body: {position: 200, project_view_id: 10},
		}))
	})

	it('saves the position of a ticket reordered between two others', async () => {
		const wrapper = await mountList()
		const list = wrapper.findComponent(draggable)

		list.vm.$emit('update:modelValue', [makeTicket(1, 100), makeTicket(3, 300), makeTicket(2, 250)])
		await nextTick()
		list.vm.$emit('end', dragEndEvent('3', 1))
		await flushPromises()

		expect(updatePosition).toHaveBeenCalledWith(expect.objectContaining({
			path: {ticket: 3},
			body: {position: 175, project_view_id: 10},
		}))
	})

	it('does nothing when the dropped ticket is gone', async () => {
		const wrapper = await mountList()

		wrapper.findComponent(draggable).vm.$emit('end', dragEndEvent('404', 0))
		await flushPromises()

		expect(updatePosition).not.toHaveBeenCalled()
	})
})
