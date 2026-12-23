import {beforeEach, describe, expect, it, vi} from 'vitest'
import {defineComponent} from 'vue'
import {mount} from '@vue/test-utils'
import {createPinia} from 'pinia'
import {QueryClient, VueQueryPlugin} from '@tanstack/vue-query'

const sdk = vi.hoisted(() => ({
	ticketsCreate: vi.fn(),
	ticketsBulkCreate: vi.fn(),
	labelsList: vi.fn(),
	labelsCreate: vi.fn(),
	ticketLabelsCreate: vi.fn(),
	ticketAssigneesCreate: vi.fn(),
	projectsUsersSearch: vi.fn(),
	projectsList: vi.fn(),
}))
vi.mock('@/client/generated', () => sdk)
vi.mock('@/message', () => ({
	error: vi.fn(),
	success: vi.fn(),
	translatedError: (key: string) => new Error(key),
}))
vi.mock('vue-router', async importOriginal => ({
	...(await importOriginal<typeof import('vue-router')>()),
	useRouter: () => ({currentRoute: {value: {params: {}}}}),
}))

import {error} from '@/message'
import {useQuickAddTicket} from './useQuickAddTicket'

function quickAdd() {
	let actions!: ReturnType<typeof useQuickAddTicket>
	const queryClient = new QueryClient()
	mount(defineComponent({
		setup() {
			actions = useQuickAddTicket()
			return () => null
		},
	}), {global: {plugins: [createPinia(), [VueQueryPlugin, {queryClient}]]}})
	return actions
}

describe('useQuickAddTicket', () => {
	beforeEach(() => {
		vi.mocked(error).mockClear()
		Object.values(sdk).forEach(mock => mock.mockReset())
		sdk.labelsList.mockResolvedValue({data: {items: [], total_pages: 1}})
		sdk.projectsUsersSearch.mockResolvedValue({data: {items: []}})
		sdk.projectsList.mockResolvedValue({data: {items: [], total_pages: 1}})
		sdk.ticketAssigneesCreate.mockResolvedValue({data: {}})
		sdk.ticketLabelsCreate.mockResolvedValue({data: {}})
	})

	it('strips a matched assignee from the created title', async () => {
		sdk.projectsUsersSearch.mockResolvedValue({data: {items: [{id: 3, username: 'jane'}]}})
		sdk.ticketsCreate.mockResolvedValue({data: {id: 7, title: 'Buy milk', project_id: 1}})

		await quickAdd().createNewTicket({title: 'Buy milk @jane', project_id: 1})

		expect(sdk.ticketsCreate).toHaveBeenCalledWith(expect.objectContaining({
			body: expect.objectContaining({title: 'Buy milk'}),
		}))
	})

	it('keeps the created ticket when its label cannot be created', async () => {
		sdk.ticketsCreate.mockResolvedValue({data: {id: 7, title: 'Buy milk', project_id: 1}})
		sdk.labelsCreate.mockRejectedValue({status: 500})

		const ticket = await quickAdd().createNewTicket({title: 'Buy milk *Urgent', project_id: 1})

		expect(ticket).toMatchObject({id: 7, title: 'Buy milk'})
		expect(ticket.labels).toEqual([])
		expect(sdk.ticketLabelsCreate).not.toHaveBeenCalled()
		expect(error).toHaveBeenCalledTimes(1)
		expect(error).toHaveBeenCalledWith({message: expect.stringContaining('Urgent')})
	})

	it('creates no label when the whole title is magic', async () => {
		sdk.ticketsCreate.mockResolvedValue({data: {id: 7, title: '*Urgent', project_id: 1}})

		const ticket = await quickAdd().createNewTicket({title: '*Urgent', project_id: 1})

		expect(sdk.ticketsCreate).toHaveBeenCalledWith(expect.objectContaining({
			body: expect.objectContaining({title: '*Urgent'}),
		}))
		expect(ticket).toMatchObject({id: 7, title: '*Urgent'})
		expect(sdk.labelsCreate).not.toHaveBeenCalled()
		expect(sdk.ticketLabelsCreate).not.toHaveBeenCalled()
	})

	it('keeps a title that is only a project prefix in the input project', async () => {
		sdk.projectsList.mockResolvedValue({data: {items: [{id: 42, title: 'Other'}], total_pages: 1}})
		sdk.ticketsCreate.mockResolvedValue({data: {id: 7, title: '+Other', project_id: 1}})

		await quickAdd().createNewTicket({title: '+Other', project_id: 1})

		expect(sdk.ticketsCreate).toHaveBeenCalledWith(expect.objectContaining({
			body: expect.objectContaining({title: '+Other', project_id: 1}),
		}))
		expect(sdk.projectsUsersSearch).not.toHaveBeenCalled()
		expect(sdk.labelsCreate).not.toHaveBeenCalled()
		expect(sdk.ticketLabelsCreate).not.toHaveBeenCalled()
	})

	it('keeps explicit modal properties over the parsed magic defaults', async () => {
		sdk.projectsUsersSearch.mockResolvedValue({data: {items: []}})
		sdk.labelsList.mockResolvedValue({data: {items: [{id: 9, title: 'Bug'}], total_pages: 1}})
		sdk.ticketsCreate.mockResolvedValue({data: {id: 7, title: 'Plan the sprint', project_id: 1}})

		await quickAdd().createNewTicket({
			title: 'Plan the sprint',
			description: '<p>Ship it</p>',
			project_id: 1,
			priority: 3,
			due_date: '2026-12-10T00:00:00Z',
			start_date: '2026-12-01T00:00:00Z',
			bucket_id: 12,
			assignees: [{id: 3, username: 'jane'}],
			labels: [{id: 9, title: 'Bug'}],
		})

		expect(sdk.ticketsCreate).toHaveBeenCalledWith(expect.objectContaining({
			body: expect.objectContaining({
				title: 'Plan the sprint',
				description: '<p>Ship it</p>',
				priority: 3,
				due_date: '2026-12-10T00:00:00Z',
				start_date: '2026-12-01T00:00:00Z',
				bucket_id: 12,
			}),
		}))
		expect(sdk.ticketAssigneesCreate).toHaveBeenCalledTimes(1)
		expect(sdk.ticketLabelsCreate).toHaveBeenCalledWith(expect.objectContaining({
			body: expect.objectContaining({label_id: 9}),
		}))
	})

	it('does not toast per ticket when the same label create keeps failing in a bulk add', async () => {
		sdk.ticketsBulkCreate.mockResolvedValue({
			data: {
				tickets: [
					{id: 7, project_id: 1},
					{id: 8, project_id: 1},
					{id: 9, project_id: 1},
				],
			},
		})
		sdk.labelsCreate.mockRejectedValue({status: 500})

		const result = await quickAdd().createNewTicketsBulk([
			{title: 'One *Urgent', project_id: 1},
			{title: 'Two *Urgent', project_id: 1},
			{title: 'Three *Urgent', project_id: 1},
		])

		expect(result.tickets).toHaveLength(3)
		expect(sdk.ticketLabelsCreate).not.toHaveBeenCalled()
		expect(error).not.toHaveBeenCalled()
	})

	it('reports a failed label write on a bulk create without failing the create', async () => {
		sdk.labelsList.mockResolvedValue({data: {items: [{id: 9, title: 'Urgent'}], total_pages: 1}})
		sdk.ticketsBulkCreate.mockResolvedValue({data: {tickets: [{id: 7, title: 'Buy milk', project_id: 1}]}})
		sdk.ticketLabelsCreate.mockRejectedValue({status: 500})

		const result = await quickAdd().createNewTicketsBulk([{title: 'Buy milk *Urgent', project_id: 1}])

		expect(result.error).toBeNull()
		expect(result.tickets[0]).toMatchObject({id: 7, title: 'Buy milk'})
		expect(sdk.labelsCreate).not.toHaveBeenCalled()
		expect(error).toHaveBeenCalledTimes(1)
	})
})
