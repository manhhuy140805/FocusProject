import {enableAutoUnmount, flushPromises, mount} from '@vue/test-utils'
import {afterEach, beforeEach, describe, expect, it, vi} from 'vitest'
import {createMemoryHistory, createRouter} from 'vue-router'
import {createPinia} from 'pinia'
import {QueryClient, VueQueryPlugin} from '@tanstack/vue-query'

const updateTicket = vi.hoisted(() => ({mutateAsync: vi.fn(), isPending: {value: false}}))
const message = vi.hoisted(() => ({error: vi.fn(), success: vi.fn()}))
const copy = vi.hoisted(() => vi.fn(async (_text: string) => {}))

vi.mock('@/client/queries/ticketMutations', () => ({useUpdateTicketMutation: () => updateTicket}))
vi.mock('@/message', () => message)
vi.mock('@/composables/useCopyToClipboard', () => ({useCopyToClipboard: () => copy}))
vi.mock('vue-i18n', async importOriginal => ({
	...await importOriginal<typeof import('vue-i18n')>(),
	useI18n: () => ({t: (key: string) => key}),
}))

import Heading from './Heading.vue'
import type {Ticket as ITicket} from '@/client/generated'

enableAutoUnmount(afterEach)

const ticket = {
	id: 42,
	index: 7,
	identifier: 'TEST',
	title: 'A ticket',
	description: '',
	done: false,
	is_favorite: false,
	project_id: 7,
} as ITicket

async function mountHeading(canWrite = true) {
	const router = createRouter({
		history: createMemoryHistory(),
		routes: [
			{path: '/', component: {render: () => null}},
			{path: '/tickets/:id', name: 'ticket.detail', component: {render: () => null}}, {path: '/projects/:projectId(\\d+)/tickets/:index(\\d+)', name: 'ticket.detail.project', component: {render: () => null}}, {path: '/tickets/:project/:index', name: 'ticket.detail.byIndex', component: {render: () => null}},
		],
	})
	await router.push('/')

	const wrapper = mount(Heading, {
		attachTo: document.body,
		props: {ticket, canWrite},
		global: {
			plugins: [router, createPinia(), [VueQueryPlugin, {queryClient: new QueryClient({defaultOptions: {queries: {retry: false}}})}]],
			mocks: {$t: (key: string) => key},
			stubs: {
				Icon: true,
				ColorBubble: true,
				Done: true,
				// The type combobox is covered by its own tests.
				TicketTypeCombobox: true,
				CustomTransition: {template: '<div><slot /></div>'},
			},
			directives: {tooltip: () => {}},
		},
	})
	await flushPromises()
	return wrapper
}

describe('Heading', () => {
	beforeEach(() => {
		updateTicket.mutateAsync.mockReset()
		updateTicket.mutateAsync.mockImplementation(async (input: ITicket) => input)
		message.error.mockClear()
	})

	it('shows the ticket code above the title', async () => {
		const wrapper = await mountHeading()

		const code = wrapper.get('.heading__ticket-code')
		// The fixture identifier ("TEST") lacks the index suffix, so the
		// fallback "<project id>-<index>" applies.
		expect(code.text()).toBe('7-7')
	})

	it('renders the title read-only until it is clicked', async () => {
		const wrapper = await mountHeading()
		const title = wrapper.get('h1.title')

		expect(title.text()).toBe('A ticket')
		expect(title.attributes('contenteditable')).toBeUndefined()
		expect(title.classes()).toContain('is-editable')

		await title.trigger('click')

		expect(wrapper.get('h1.title').attributes('contenteditable')).toBe('true')
		expect(document.activeElement).toBe(wrapper.get('h1.title').element)
	})

	it('saves the edited title on blur', async () => {
		const wrapper = await mountHeading()
		const title = wrapper.get('h1.title')
		await title.trigger('click')

		title.element.textContent = 'A better title'
		await title.trigger('input')
		await title.trigger('blur')
		await flushPromises()

		expect(updateTicket.mutateAsync).toHaveBeenCalledWith(expect.objectContaining({id: 42, title: 'A better title'}))
		expect(wrapper.emitted('update:ticket')).toHaveLength(1)
		expect(wrapper.get('h1.title').attributes('contenteditable')).toBeUndefined()
	})

	it('cancels the edit on Escape and restores the title', async () => {
		const wrapper = await mountHeading()
		const title = wrapper.get('h1.title')
		await title.trigger('click')

		title.element.textContent = 'Discarded'
		await title.trigger('input')
		await title.trigger('keydown', {key: 'Escape'})
		await flushPromises()

		expect(updateTicket.mutateAsync).not.toHaveBeenCalled()
		expect(wrapper.get('h1.title').text()).toBe('A ticket')
	})

	it('rejects an empty title and keeps the previous one', async () => {
		const wrapper = await mountHeading()
		const title = wrapper.get('h1.title')
		await title.trigger('click')

		title.element.textContent = '   '
		await title.trigger('input')
		await title.trigger('blur')
		await flushPromises()

		expect(updateTicket.mutateAsync).not.toHaveBeenCalled()
		expect(message.error).toHaveBeenCalledWith({message: 'ticket.detail.titleRequired'})
		expect(wrapper.get('h1.title').text()).toBe('A ticket')
	})

	it('gives read-only users no edit affordance', async () => {
		const wrapper = await mountHeading(false)
		const title = wrapper.get('h1.title')

		expect(title.classes()).not.toContain('is-editable')
		expect(title.attributes('contenteditable')).toBeUndefined()
		expect(title.attributes('tabindex')).toBeUndefined()

		await title.trigger('click')

		expect(wrapper.get('h1.title').attributes('contenteditable')).toBeUndefined()
		expect(updateTicket.mutateAsync).not.toHaveBeenCalled()
	})
})
