import {describe, it, expect, beforeEach, afterEach, vi} from 'vitest'
import {mount, flushPromises, type VueWrapper} from '@vue/test-utils'
import {createI18n} from 'vue-i18n'
import {VueQueryPlugin, QueryClient} from '@tanstack/vue-query'
import WebhookManager from './WebhookManager.vue'
import {readFileSync} from 'node:fs'
import {resolve} from 'node:path'

const state = vi.hoisted(() => ({
	webhooks: [] as Array<Record<string, unknown>>,
}))

vi.mock('@/client/queries/webhooks', () => ({
	webhooksQuery: vi.fn(() => ({
		queryKey: ['webhooks', 'list', 'user'],
		queryFn: async () => ({
			items: state.webhooks,
			total: state.webhooks.length,
			total_pages: state.webhooks.length > 0 ? 1 : 0,
		}),
	})),
	webhookEventsQuery: vi.fn(() => ({
		queryKey: ['webhooks', 'events', 'user'],
		queryFn: async () => ['ticket.created', 'ticket.deleted'],
	})),
	useCreateWebhookMutation: () => ({mutateAsync: vi.fn(), isPending: {value: false}}),
	useDeleteWebhookMutation: () => ({mutate: vi.fn(), isPending: {value: false}}),
}))

// Raw JSON: the i18n Vite plugin's compiled AST is not stable under Vitest's module cache.
const en = JSON.parse(readFileSync(resolve('src/i18n/lang/en.json'), 'utf8'))
const i18n = createI18n({legacy: false, locale: 'en', messages: {en}})

let wrapper: VueWrapper | undefined

async function mountManager() {
	const queryClient = new QueryClient({defaultOptions: {queries: {retry: false}}})
	wrapper = mount(WebhookManager, {
		props: {scope: {kind: 'user'}},
		global: {
			plugins: [i18n, [VueQueryPlugin, {queryClient}]],
			stubs: {
				Modal: {
					props: ['enabled'],
					template: '<div v-if="enabled" class="modal-stub"><slot name="header" /><slot name="text" /><slot name="actions" /></div>',
				},
				XButton: {
					template: '<button type="button" @click="$emit(\'click\', $event)"><slot /></button>',
					emits: ['click'],
				},
				BaseButton: {template: '<a><slot /></a>'},
				Expandable: {template: '<div><slot /></div>'},
				FormField: {template: '<label><slot /></label>'},
				FormInput: true,
				FancyCheckbox: {template: '<label><slot /></label>'},
				User: true,
				PaginationEmit: true,
				Icon: true,
			},
		},
	})
	await flushPromises()
	return wrapper
}

describe('WebhookManager', () => {
	beforeEach(() => {
		state.webhooks = []
	})

	afterEach(() => {
		wrapper?.unmount()
		wrapper = undefined
	})

	it('shows an empty state whose action opens the add webhook dialog', async () => {
		await mountManager()

		expect(wrapper!.text()).toContain('No webhook added yet')

		const addButton = wrapper!.findAll('button').find(button => /create webhook/i.test(button.text()))
		expect(addButton).toBeTruthy()
		await addButton!.trigger('click')

		expect(wrapper!.find('.modal-stub').exists()).toBe(true)
		expect(wrapper!.text()).toContain('ticket.created')
		expect(wrapper!.text()).toContain('ticket.deleted')
	})

	it('lists existing webhooks instead of the empty state', async () => {
		state.webhooks = [{
			id: 1,
			target_url: 'https://example.com/hooks/tickets',
			events: ['ticket.created'],
			created: '2026-01-01T00:00:00Z',
			created_by: {username: 'user1'},
		}]
		await mountManager()

		expect(wrapper!.text()).toContain('https://example.com/hooks/tickets')
		expect(wrapper!.text()).not.toContain('No webhook added yet')
	})
})
