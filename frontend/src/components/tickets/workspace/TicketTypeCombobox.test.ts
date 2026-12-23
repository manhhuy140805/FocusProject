import {enableAutoUnmount, flushPromises, mount} from '@vue/test-utils'
import {afterEach, beforeEach, describe, expect, it, vi} from 'vitest'
import {createMemoryHistory, createRouter} from 'vue-router'
import {createPinia} from 'pinia'
import {QueryClient, VueQueryPlugin} from '@tanstack/vue-query'

const addLabel = vi.hoisted(() => ({mutateAsync: vi.fn(), isPending: {value: false}}))
const updateTicket = vi.hoisted(() => ({mutateAsync: vi.fn(), isPending: {value: false}}))
const message = vi.hoisted(() => ({error: vi.fn(), success: vi.fn()}))
const labelsData = vi.hoisted(() => ({data: [] as Array<{id: number, title: string, hex_color: string}>}))

vi.mock('@/client/queries/ticketMutations', async importOriginal => ({
	...await importOriginal<typeof import('@/client/queries/ticketMutations')>(),
	useAddTicketLabelMutation: () => addLabel,
	useUpdateTicketMutation: () => updateTicket,
}))

vi.mock('@/client/queries/labels', async importOriginal => ({
	...await importOriginal<typeof import('@/client/queries/labels')>(),
	labelsQuery: () => ({queryKey: ['labels'], queryFn: async () => labelsData.data}),
}))

vi.mock('@/message', () => ({
	error: message.error,
	success: message.success,
}))

vi.mock('vue-i18n', async importOriginal => ({
	...await importOriginal<typeof import('vue-i18n')>(),
	useI18n: () => ({t: (key: string) => key}),
}))

import TicketTypeCombobox from './TicketTypeCombobox.vue'
import type {Ticket as ITicket} from '@/client/generated'

enableAutoUnmount(afterEach)

const epicLabel = {id: 11, title: 'Epic', hex_color: '#7f23ff'}
const featureLabel = {id: 12, title: 'Feature', hex_color: ''}

function makeTicket(overrides: Record<string, unknown> = {}): ITicket {
	return {
		id: 1,
		title: 'Phase 1 — Foundations',
		labels: [],
		related_tickets: {},
		...overrides,
	} as ITicket
}

async function mountCombobox(ticketOverrides: Record<string, unknown> = {}, canWrite = true) {
	const router = createRouter({
		history: createMemoryHistory(),
		routes: [
			{path: '/', component: {render: () => null}},
			{path: '/tickets/:id', name: 'ticket.detail', component: {render: () => null}}, {path: '/projects/:projectId(\\d+)/tickets/:index(\\d+)', name: 'ticket.detail.project', component: {render: () => null}},
		],
	})
	await router.push('/')

	const wrapper = mount(TicketTypeCombobox, {
		attachTo: document.body,
		props: {
			ticket: makeTicket(ticketOverrides),
			canWrite,
		},
		global: {
			plugins: [router, createPinia(), [VueQueryPlugin, {queryClient: new QueryClient({defaultOptions: {queries: {retry: false}}})}]],
			mocks: {$t: (key: string) => key},
			stubs: {Icon: true},
			directives: {tooltip: () => {}},
		},
	})
	await flushPromises()
	return wrapper
}

describe('TicketTypeCombobox', () => {
	beforeEach(() => {
		labelsData.data = [epicLabel, featureLabel]
		addLabel.mutateAsync.mockReset()
		addLabel.mutateAsync.mockImplementation(async ({label}) => label)
		updateTicket.mutateAsync.mockReset()
		updateTicket.mutateAsync.mockImplementation(async (input: ITicket) => input)
		message.error.mockClear()
		message.success.mockClear()
	})

	it('shows the ticket\'s current label as the type', async () => {
		const wrapper = await mountCombobox({labels: [epicLabel]})
		expect(wrapper.find('.ticket-type').text()).toBe('Epic')
	})

	it('shows the placeholder when the ticket has no label', async () => {
		const wrapper = await mountCombobox()
		expect(wrapper.find('.ticket-type').text()).toBe('ticket.detail.type')
		expect(wrapper.find('.ticket-type').classes()).toContain('is-empty')
	})

	it('offers the existing labels — and only them — as options', async () => {
		const wrapper = await mountCombobox()
		await wrapper.find('.ticket-type-trigger').trigger('click')
		await flushPromises()

		const options = wrapper.findAll('.ticket-type-option')
		expect(options).toHaveLength(2)
		expect(options.map(option => option.text())).toEqual(['Epic', 'Feature'])
	})

	it('shows a hint instead of a create action when no labels exist', async () => {
		labelsData.data = []
		const wrapper = await mountCombobox()
		await wrapper.find('.ticket-type-trigger').trigger('click')
		await flushPromises()

		expect(wrapper.findAll('.ticket-type-option')).toHaveLength(0)
		expect(wrapper.find('.ticket-type-options__empty').exists()).toBe(true)
	})

	it('shows the check icon next to the selected label', async () => {
		const wrapper = await mountCombobox({labels: [epicLabel]})
		await wrapper.find('.ticket-type-trigger').trigger('click')
		await flushPromises()

		const selected = wrapper.find('.ticket-type-option.is-selected')
		expect(selected.exists()).toBe(true)
		expect(selected.text()).toBe('Epic')
		expect(selected.find('svg').exists()).toBe(true)
	})

	it('persists the picked label through the existing mutation', async () => {
		const wrapper = await mountCombobox()
		await wrapper.find('.ticket-type-trigger').trigger('click')
		await flushPromises()

		await wrapper.findAll('.ticket-type-option').find(option => option.text() === 'Epic')!.trigger('click')
		await flushPromises()

		expect(addLabel.mutateAsync).toHaveBeenCalledTimes(1)
		expect(addLabel.mutateAsync.mock.calls[0][0]).toMatchObject({ticketId: 1, label: {id: 11, title: 'Epic'}})
		expect(message.success).toHaveBeenCalled()
	})

	it('replaces a different label instead of stacking labels', async () => {
		const wrapper = await mountCombobox({labels: [featureLabel]})
		await wrapper.find('.ticket-type-trigger').trigger('click')
		await flushPromises()

		await wrapper.findAll('.ticket-type-option').find(option => option.text() === 'Epic')!.trigger('click')
		await flushPromises()

		expect(addLabel.mutateAsync).toHaveBeenCalledTimes(1)
		expect(addLabel.mutateAsync.mock.calls[0][0].label).toMatchObject({id: 11, title: 'Epic'})
	})

	it('strips the legacy title prefix when the picked label matches it', async () => {
		const wrapper = await mountCombobox({title: '[Epic] Phase 1 — Foundations'})
		await wrapper.find('.ticket-type-trigger').trigger('click')
		await flushPromises()

		await wrapper.findAll('.ticket-type-option').find(option => option.text() === 'Epic')!.trigger('click')
		await flushPromises()

		expect(updateTicket.mutateAsync).toHaveBeenCalledTimes(1)
		expect(updateTicket.mutateAsync.mock.calls[0][0]).toMatchObject({id: 1, title: 'Phase 1 — Foundations'})
	})

	it('keeps the title untouched when the prefix names another label', async () => {
		const wrapper = await mountCombobox({title: '[Epic] Phase 1 — Foundations'})
		await wrapper.find('.ticket-type-trigger').trigger('click')
		await flushPromises()

		await wrapper.findAll('.ticket-type-option').find(option => option.text() === 'Feature')!.trigger('click')
		await flushPromises()

		expect(updateTicket.mutateAsync).not.toHaveBeenCalled()
	})

	it('does nothing for read-only users', async () => {
		const wrapper = await mountCombobox({}, false)
		await wrapper.find('.ticket-type-trigger').trigger('click')
		await flushPromises()

		expect(wrapper.find('.ticket-type-options').exists()).toBe(false)
	})

	it('reports errors instead of crashing', async () => {
		addLabel.mutateAsync.mockRejectedValue(new Error('boom'))
		const wrapper = await mountCombobox()
		await wrapper.find('.ticket-type-trigger').trigger('click')
		await flushPromises()

		await wrapper.findAll('.ticket-type-option').find(option => option.text() === 'Epic')!.trigger('click')
		await flushPromises()

		expect(message.error).toHaveBeenCalled()
		expect(message.success).not.toHaveBeenCalled()
	})
})
