import {createI18n} from 'vue-i18n'
import {enableAutoUnmount, flushPromises, mount} from '@vue/test-utils'
import {afterEach, beforeEach, describe, expect, it, vi} from 'vitest'
import {defineComponent, type Component} from 'vue'

import en from '@/i18n/lang/en.json'

const quickAdd = vi.hoisted(() => ({
	ensureLabelsExist: vi.fn(),
	createNewTicketsBulk: vi.fn(),
	findProjectId: vi.fn(),
}))

vi.mock('@/composables/useQuickAddTicket', async () => {
	const {ref: createRef} = await import('vue')
	return {
		reportSkippedLabels: vi.fn(),
		useQuickAddTicket: () => ({
			isLoading: createRef(false),
			createNewTicketsBulk: quickAdd.createNewTicketsBulk,
			findProjectId: quickAdd.findProjectId,
			ensureLabelsExist: quickAdd.ensureLabelsExist,
		}),
	}
})

vi.mock('@/client/queries/ticketMutations', () => ({
	useCreateTicketRelationMutation: () => ({mutateAsync: vi.fn()}),
}))

vi.mock('@/stores/auth', () => ({
	useAuthStore: () => ({
		settings: {
			default_project_id: 1,
			frontend_settings: {
				quick_add_magic_mode: 'vikunja',
			},
		},
	}),
}))

vi.mock('@/stores/config', () => ({
	useConfigStore: () => ({concurrent_writes: 1}),
}))

vi.mock('vue-router', () => ({
	useRouter: () => ({currentRoute: {value: {params: {}}}}),
}))

vi.mock('@/message', () => ({error: vi.fn(), success: vi.fn()}))

import XButton from '@/components/input/Button.vue'
import focus from '@/directives/focus'

import AddTicket from './AddTicket.vue'

enableAutoUnmount(afterEach)

const i18n = createI18n({legacy: false, locale: 'en', messages: {en}})

const Icon = defineComponent({
	name: 'Icon',
	template: '<i class="icon-stub" />',
})

const Expandable = defineComponent({
	name: 'Expandable',
	template: '<div><slot /></div>',
})

const QuickAddMagic = defineComponent({
	name: 'QuickAddMagic',
	template: '<span class="quick-add-magic-stub" />',
})

const RouterLink = defineComponent({
	name: 'RouterLink',
	template: '<a><slot /></a>',
})

interface Deferred<T> {
	promise: Promise<T>
	resolve: (value: T) => void
}

function deferred<T>(): Deferred<T> {
	let resolve!: (value: T) => void
	const promise = new Promise<T>(res => {
		resolve = res
	})
	return {promise, resolve}
}

function createdTicket(id: number, title: string) {
	return {
		id,
		title,
		project_id: 1,
		done: false,
		created: '2026-12-06T00:00:00Z',
		updated: '2026-12-06T00:00:00Z',
	}
}

function mountAddTicket() {
	return mount(AddTicket, {
		props: {autofocus: false},
		attachTo: document.body,
		global: {
			plugins: [i18n],
			directives: {focus},
			components: {Icon, RouterLink},
			stubs: {
				XButton: XButton as Component,
				Expandable,
				QuickAddMagic,
			},
		},
	})
}

describe('AddTicket', () => {
	beforeEach(() => {
		quickAdd.ensureLabelsExist.mockReset()
		quickAdd.createNewTicketsBulk.mockReset()
		quickAdd.findProjectId.mockReset()

		quickAdd.ensureLabelsExist.mockResolvedValue({labels: [], skipped: []})
		quickAdd.createNewTicketsBulk.mockResolvedValue({
			tickets: [createdTicket(1, 'Ticket')],
			error: null,
		})
	})

	it('sends only one bulk request while a submission is pending', async () => {
		const pending = deferred<{tickets: ReturnType<typeof createdTicket>[], error: null}>()
		quickAdd.createNewTicketsBulk.mockReturnValue(pending.promise)

		const wrapper = mountAddTicket()
		const textarea = wrapper.find('textarea')

		await textarea.setValue('  First ticket  ')
		await textarea.trigger('keydown.enter')
		await textarea.trigger('keydown.enter')
		await textarea.trigger('keydown.enter')
		await flushPromises()

		expect(quickAdd.ensureLabelsExist).toHaveBeenCalledTimes(1)
		expect(quickAdd.createNewTicketsBulk).toHaveBeenCalledTimes(1)
		expect(quickAdd.createNewTicketsBulk).toHaveBeenCalledWith([
			{title: 'First ticket', project_id: 1},
		])

		pending.resolve({tickets: [createdTicket(1, 'First ticket')], error: null})
		await flushPromises()
	})

	it('blocks whitespace-only titles before parsing or sending', async () => {
		const wrapper = mountAddTicket()
		const textarea = wrapper.find('textarea')

		await textarea.setValue('   \n\t  ')
		await textarea.trigger('keydown.enter')
		await flushPromises()

		expect(quickAdd.ensureLabelsExist).not.toHaveBeenCalled()
		expect(quickAdd.createNewTicketsBulk).not.toHaveBeenCalled()
		expect(wrapper.find('.add-ticket-error').text()).toBe('Please specify a title.')
	})

	it('keeps focus and uses aria-disabled on the submit button while pending', async () => {
		const pending = deferred<{tickets: ReturnType<typeof createdTicket>[], error: null}>()
		quickAdd.createNewTicketsBulk.mockReturnValue(pending.promise)

		const wrapper = mountAddTicket()
		const textarea = wrapper.find('textarea')
		const textareaElement = textarea.element as HTMLTextAreaElement

		await textarea.setValue('Focus ticket')
		textareaElement.focus()
		await textarea.trigger('keydown.enter')
		await flushPromises()

		const button = wrapper.find('.add-ticket-button')
		expect(textareaElement.ownerDocument.activeElement).toBe(textareaElement)
		expect(button.attributes('aria-disabled')).toBe('true')
		expect(button.attributes('disabled')).toBeUndefined()

		pending.resolve({tickets: [createdTicket(1, 'Focus ticket')], error: null})
		await flushPromises()

		expect(button.attributes('aria-disabled')).toBeUndefined()
	})
})
