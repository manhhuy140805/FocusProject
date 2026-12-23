import {
	beforeEach,
	expect,
	it,
	vi,
} from 'vitest'
import {QueryClient} from '@tanstack/vue-query'
import {
	error,
	success,
} from '@/message'
import {
	normalizeTicket,
	ticketKeys,
} from './tickets'
import {setTicketSubscriptionMutationOptions} from './subscriptions'

const sdk = vi.hoisted(() => ({
	subscriptionsCreate: vi.fn(),
	subscriptionsDelete: vi.fn(),
}))
vi.mock('@/client/generated', () => sdk)
vi.mock('@/message', () => ({
	error: vi.fn(),
	success: vi.fn(),
}))

const subscription = {
	id: 3,
	entity: 'ticket',
	entity_id: 1,
} as const

let client: QueryClient
beforeEach(() => {
	vi.clearAllMocks()
	client = new QueryClient()
})

it('sets and clears a ticket subscription', async () => {
	client.setQueryData(ticketKeys.detail(1), normalizeTicket({id: 1}))
	sdk.subscriptionsCreate.mockResolvedValue({data: subscription})
	await client.getMutationCache().build(client, setTicketSubscriptionMutationOptions())
		.execute({
			ticketId: 1,
			subscribed: true,
		})
	expect(client.getQueryData(ticketKeys.detail(1))).toMatchObject({subscription})
	expect(sdk.subscriptionsCreate).toHaveBeenCalledWith({path: {
		entity: 'ticket',
		entityID: 1,
	}})
	expect(success).toHaveBeenCalledWith({message: 'You are now subscribed to this ticket'})

	sdk.subscriptionsDelete.mockResolvedValue({data: undefined})
	await client.getMutationCache().build(client, setTicketSubscriptionMutationOptions())
		.execute({
			ticketId: 1,
			subscribed: false,
		})
	expect(client.getQueryData(ticketKeys.detail(1))).toHaveProperty('subscription', undefined)
	expect(sdk.subscriptionsDelete).toHaveBeenCalledWith({path: {
		entity: 'ticket',
		entityID: 1,
	}})
	expect(success).toHaveBeenLastCalledWith({message: 'You are now unsubscribed to this ticket'})
})

it('does not create a cache entry for an unrelated ticket id', async () => {
	client.setQueryData(ticketKeys.detail(1), normalizeTicket({id: 1}))
	const entryCountBefore = client.getQueryCache().getAll().length
	sdk.subscriptionsCreate.mockResolvedValue({data: subscription})
	await client.getMutationCache().build(client, setTicketSubscriptionMutationOptions())
		.execute({
			ticketId: 99,
			subscribed: true,
		})
	expect(client.getQueryData(ticketKeys.detail(99))).toBeUndefined()
	expect(client.getQueryCache().getAll().length).toBe(entryCountBefore)
})

it('invalidates every cached detail expansion but leaves ticket lists alone', async () => {
	const detailKey = ticketKeys.detail(1, ['reactions'])
	client.setQueryData(detailKey, normalizeTicket({id: 1}))
	const listKey = ticketKeys.list({project: 1})
	client.setQueryData(listKey, {
		items: [normalizeTicket({id: 1})],
		total: 1,
		per_page: 50,
		total_pages: 1,
	})
	sdk.subscriptionsCreate.mockResolvedValue({data: subscription})
	await client.getMutationCache().build(client, setTicketSubscriptionMutationOptions())
		.execute({
			ticketId: 1,
			subscribed: true,
		})
	expect(client.getQueryState(detailKey)?.isInvalidated).toBe(true)
	expect(client.getQueryState(listKey)?.isInvalidated).toBe(false)
})

it('keeps a failed subscription change out of the cache', async () => {
	client.setQueryData(ticketKeys.detail(1), normalizeTicket({
		id: 1,
		subscription,
	}))
	sdk.subscriptionsDelete.mockRejectedValue(new Error('nope'))
	await expect(client.getMutationCache().build(client, setTicketSubscriptionMutationOptions())
		.execute({
			ticketId: 1,
			subscribed: false,
		})).rejects.toThrow('nope')
	expect(client.getQueryData(ticketKeys.detail(1))).toMatchObject({subscription})
	expect(error).toHaveBeenCalledTimes(1)
	expect(success).not.toHaveBeenCalled()
})
