import {enableAutoUnmount, flushPromises, mount} from '@vue/test-utils'
import {afterEach, beforeEach, describe, expect, it, vi} from 'vitest'
import {nextTick} from 'vue'

const updateTicket = vi.hoisted(() => ({mutateAsync: vi.fn()}))
const uploadAttachments = vi.hoisted(() => ({mutateAsync: vi.fn()}))
const routeLeave = vi.hoisted(() => ({callback: null as null | (() => unknown)}))

vi.mock('@/client/queries/ticketMutations', () => ({
	useUpdateTicketMutation: () => updateTicket,
}))
vi.mock('@/client/queries/attachments', () => ({
	useUploadAttachmentsMutation: () => uploadAttachments,
}))
vi.mock('vue-router', () => ({
	onBeforeRouteLeave: (callback: () => unknown) => {
		routeLeave.callback = callback
	},
}))
vi.mock('vue-i18n', async importOriginal => ({
	...await importOriginal<typeof import('vue-i18n')>(),
	useI18n: () => ({t: (key: string) => key}),
}))
// The real editor loads TipTap and its extensions; the description logic only needs the contract.
vi.mock('@/components/input/AsyncEditor', () => ({
	default: {
		name: 'Editor',
		props: [
			'modelValue',
			'isEditEnabled',
			'uploadCallback',
			'placeholder',
			'showSave',
			'editShortcut',
			'enableDiscardShortcut',
			'enableMentions',
			'projectId',
			'storageKey',
		],
		emits: ['update:modelValue', 'save'],
		template: '<div class="editor-stub" />',
	},
}))

import Description from './Description.vue'
import type {Ticket as ITicket} from '@/client/generated'

enableAutoUnmount(afterEach)

function descriptionTicket(overrides: Partial<ITicket> = {}): ITicket {
	return {
		id: 1,
		title: 'A ticket',
		description: '<p>old</p>',
		project_id: 4,
		done: false,
		...overrides,
	} as ITicket
}

function mountDescription({
	ticket = descriptionTicket(),
	canWrite = true,
}: {
	ticket?: ITicket,
	canWrite?: boolean,
} = {}) {
	return mount(Description, {
		attachTo: document.body,
		props: {modelValue: ticket, canWrite},
		global: {
			mocks: {$t: (key: string) => key},
			stubs: {
				Icon: true,
				CustomTransition: {template: '<div><slot /></div>'},
			},
		},
	})
}

function editorOf(wrapper: ReturnType<typeof mountDescription>) {
	return wrapper.findComponent({name: 'Editor'})
}

describe('Description', () => {
	beforeEach(() => {
		vi.useFakeTimers()
		updateTicket.mutateAsync.mockReset()
		updateTicket.mutateAsync.mockImplementation(async (input: ITicket) => input)
		uploadAttachments.mutateAsync.mockReset()
		routeLeave.callback = null
		;(window as unknown as {API_URL?: string}).API_URL = 'http://localhost:3456'
	})

	afterEach(() => {
		vi.useRealTimers()
	})

	it('keeps the editor contract: KeyE, mentions, ticket storage key and the five second save plumbing', () => {
		const wrapper = mountDescription()

		const editor = editorOf(wrapper)
		expect(editor.props('isEditEnabled')).toBe(true)
		expect(editor.props('editShortcut')).toBe('KeyE')
		expect(editor.props('enableMentions')).toBe(true)
		expect(editor.props('enableDiscardShortcut')).toBe(true)
		expect(editor.props('showSave')).toBe(true)
		expect(editor.props('storageKey')).toBe('ticket-description-1')
		expect(editor.props('projectId')).toBe(4)
	})

	it('turns the editor read-only when the user cannot write', () => {
		const wrapper = mountDescription({canWrite: false})

		expect(editorOf(wrapper).props('isEditEnabled')).toBe(false)
		expect(wrapper.find('.ticket-description').classes()).toContain('is-read-only')
	})

	it('waits five seconds after the last change before saving', async () => {
		const wrapper = mountDescription()

		editorOf(wrapper).vm.$emit('update:modelValue', '<p>new</p>')
		await nextTick()
		await vi.advanceTimersByTimeAsync(4999)

		expect(updateTicket.mutateAsync).not.toHaveBeenCalled()

		await vi.advanceTimersByTimeAsync(1)

		expect(updateTicket.mutateAsync).toHaveBeenCalledTimes(1)
		expect(updateTicket.mutateAsync.mock.calls[0][0]).toMatchObject({
			id: 1,
			description: '<p>new</p>',
		})
	})

	it('resets the five second timer when the content keeps changing', async () => {
		const wrapper = mountDescription()

		editorOf(wrapper).vm.$emit('update:modelValue', '<p>one</p>')
		await nextTick()
		await vi.advanceTimersByTimeAsync(4000)

		editorOf(wrapper).vm.$emit('update:modelValue', '<p>two</p>')
		await nextTick()
		await vi.advanceTimersByTimeAsync(4000)

		expect(updateTicket.mutateAsync).not.toHaveBeenCalled()

		await vi.advanceTimersByTimeAsync(1000)

		expect(updateTicket.mutateAsync).toHaveBeenCalledTimes(1)
		expect(updateTicket.mutateAsync.mock.calls[0][0].description).toBe('<p>two</p>')
	})

	it('saves immediately when the editor asks to save', async () => {
		const wrapper = mountDescription()

		editorOf(wrapper).vm.$emit('update:modelValue', '<p>new</p>')
		await nextTick()
		editorOf(wrapper).vm.$emit('save')
		await flushPromises()

		expect(updateTicket.mutateAsync).toHaveBeenCalledTimes(1)
		expect(wrapper.emitted('update:modelValue')?.at(-1)?.[0]).toMatchObject({description: '<p>new</p>'})
	})

	it('saves before leaving the route', async () => {
		const wrapper = mountDescription()

		editorOf(wrapper).vm.$emit('update:modelValue', '<p>new</p>')
		await nextTick()

		expect(routeLeave.callback).toBeTypeOf('function')
		await routeLeave.callback!()
		await flushPromises()

		expect(updateTicket.mutateAsync).toHaveBeenCalledTimes(1)
	})

	it('shows saving and then saved without flickering away the indicator', async () => {
		let resolveUpdate: (value: ITicket) => void = () => {}
		updateTicket.mutateAsync.mockReturnValueOnce(new Promise<ITicket>(resolve => {
			resolveUpdate = resolve
		}))
		const wrapper = mountDescription()

		editorOf(wrapper).vm.$emit('update:modelValue', '<p>new</p>')
		await nextTick()
		await vi.advanceTimersByTime(5000)
		await nextTick()

		expect(wrapper.text()).toContain('misc.saving')
		expect(wrapper.find('.save-indicator').classes()).toContain('is-saving')

		resolveUpdate(descriptionTicket({description: '<p>new</p>'}))
		await flushPromises()

		// The floor keeps the saving state readable even when the request resolves at once.
		expect(wrapper.text()).toContain('misc.saving')

		await vi.advanceTimersByTime(500)
		await nextTick()

		expect(wrapper.text()).toContain('misc.saved')
		expect(wrapper.find('.save-indicator').classes()).toContain('is-saved')
	})

	it('stays quiet when the ticket was deleted while editing', async () => {
		updateTicket.mutateAsync.mockRejectedValueOnce({status: 404})
		const wrapper = mountDescription()

		editorOf(wrapper).vm.$emit('update:modelValue', '<p>new</p>')
		await nextTick()

		editorOf(wrapper).vm.$emit('save')
		await flushPromises()

		expect(wrapper.emitted('update:modelValue')).toBeUndefined()
		expect(wrapper.text()).not.toContain('misc.saved')
	})

	it('uploads inline images through the attachment mutation', async () => {
		uploadAttachments.mutateAsync.mockResolvedValueOnce({
			success: [{id: 7}],
			errors: [],
		})
		const wrapper = mountDescription()
		const file = new File(['image'], 'image.png', {type: 'image/png'})

		const uploadCallback = editorOf(wrapper).props('uploadCallback') as (files: File[]) => Promise<string[]>

		await expect(uploadCallback([file])).resolves.toEqual([
			'http://localhost:3456/api/v2/tickets/1/attachments/7',
		])
		expect(uploadAttachments.mutateAsync).toHaveBeenCalledWith({ticketId: 1, files: [file]})
	})

	it('saves a pending edit when the detail view closes', async () => {
		const wrapper = mountDescription()

		editorOf(wrapper).vm.$emit('update:modelValue', '<p>unsaved</p>')
		await nextTick()

		expect(updateTicket.mutateAsync).not.toHaveBeenCalled()

		wrapper.unmount()
		await flushPromises()

		expect(updateTicket.mutateAsync).toHaveBeenCalledWith(expect.objectContaining({
			id: 1,
			description: '<p>unsaved</p>',
		}))
	})

	it('marks the description as print-hidden when empty', async () => {
		const wrapper = mountDescription({ticket: descriptionTicket({description: ''})})

		await nextTick()

		expect(wrapper.find('.ticket-description').classes()).toContain('d-print-none')
	})
})
