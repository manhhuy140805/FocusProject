import {describe, it, expect, vi, afterEach} from 'vitest'
import {defineComponent, h, nextTick} from 'vue'
import {createPinia} from 'pinia'
import {mount, flushPromises, type VueWrapper} from '@vue/test-utils'
import {QueryClient, useQuery, VueQueryPlugin} from '@tanstack/vue-query'
import Modal from '@/components/misc/Modal.vue'
import BaseButton from '@/components/base/BaseButton.vue'
import XButton from '@/components/input/Button.vue'
import type {TicketAttachment as IAttachment} from '@/client/generated'
import type {Ticket as ITicket} from '@/client/generated'

const sdk = vi.hoisted(() => ({
	patchTicketsRead: vi.fn(),
	ticketsRead: vi.fn(),
	ticketAttachmentsUpload: vi.fn(),
	ticketAttachmentsDownload: vi.fn(),
	ticketAttachmentsDelete: vi.fn(),
}))

const {errorMessage} = vi.hoisted(() => ({errorMessage: vi.fn()}))

vi.mock('@/client/generated', () => sdk)

vi.mock('vue-i18n', async importOriginal => ({
	...(await importOriginal<typeof import('vue-i18n')>()),
	useI18n: () => ({t: (key: string) => key}),
}))

vi.mock('@/message', () => ({error: errorMessage, success: vi.fn()}))

import {normalizeTicket, ticketKeys, ticketQuery} from '@/client/queries/tickets'
import Attachments from './Attachments.vue'

const attachment = {
	id: 1,
	ticket_id: 1,
	file: {name: 'invoice.pdf', size: 1234, mime: 'application/pdf'},
	created: new Date().toISOString(),
	created_by: {id: 1, username: 'demo'},
} as unknown as IAttachment

const ticket = {id: 1, attachments: [attachment]} as unknown as ITicket

const mounted: VueWrapper[] = []
const renderErrors: unknown[] = []

// Mirrors TicketDetailView: the ticket detail query owns the attachment list, the component only renders it.
function mountAttachments(editEnabled = true) {
	const queryClient = new QueryClient({defaultOptions: {queries: {
		retry: false,
		staleTime: Infinity,
	}}})
	queryClient.setQueryData(ticketKeys.detail(1), normalizeTicket(ticket))

	const TicketHost = defineComponent({
		setup() {
			const query = useQuery(ticketQuery(1))
			return () => query.data.value === undefined
				? null
				: h(Attachments, {ticket: query.data.value as ITicket, editEnabled})
		},
	})

	const wrapper = mount(TicketHost, {
		attachTo: document.body,
		global: {
			plugins: [createPinia(), [VueQueryPlugin, {queryClient}]],
			components: {XButton, BaseButton, Modal},
			stubs: {
				Icon: true,
				User: true,
				FilePreview: true,
				AudioPreview: true,
				ImageLightbox: true,
				RouterLink: true,
			},
			directives: {tooltip: {}, cy: {}},
			mocks: {$t: (key: string) => key},
			config: {
				errorHandler: (err: unknown) => renderErrors.push(err),
			},
		},
	})
	mounted.push(wrapper)
	return wrapper
}

afterEach(() => {
	mounted.splice(0).forEach(wrapper => wrapper.unmount())
	renderErrors.length = 0
	document.body.innerHTML = ''
	sdk.ticketsRead.mockReset()
	sdk.ticketAttachmentsUpload.mockReset()
	sdk.ticketAttachmentsDownload.mockReset()
	sdk.ticketAttachmentsDelete.mockReset()
	errorMessage.mockClear()
})

describe('Attachments delete modal', () => {
	it('does not render the attachment name after the modal was closed', async () => {
		const wrapper = mountAttachments()
		await flushPromises()

		await wrapper.find('.attachment-actions [aria-label="ticket.attachment.deleteTooltip"]').trigger('click')
		await nextTick()

		expect(document.body.innerHTML).toContain('ticket.attachment.deleteText1')

		// The modal keeps its slot mounted for the duration of the close
		// transition, so it re-renders once the attachment is already gone.
		wrapper.findComponent(Modal).vm.$emit('close')
		await nextTick()

		expect(renderErrors).toEqual([])
		expect(document.querySelector('dialog.modal-dialog')).not.toBeNull()
		expect(document.body.innerHTML).not.toContain('ticket.attachment.deleteText1')
	})
})

function dropFile(file: File) {
	const event = new Event('drop', {bubbles: true, cancelable: true})
	Object.defineProperty(event, 'dataTransfer', {
		value: {
			files: [file],
			items: [{kind: 'file', type: file.type}],
			types: ['Files'],
			dropEffect: 'none',
		},
	})
	document.body.dispatchEvent(event)
}

async function pickFiles(wrapper: VueWrapper, files: File[]) {
	const fileInput = wrapper.find('input[type="file"]')
	Object.defineProperty(fileInput.element, 'files', {
		value: files,
		configurable: true,
	})
	await fileInput.trigger('change')
	await flushPromises()
}

describe('Attachments download', () => {
	it('toasts once when the download fails', async () => {
		sdk.ticketAttachmentsDownload.mockRejectedValue(new Error('network error'))

		const wrapper = mountAttachments()
		await flushPromises()

		await wrapper.find('.attachment-actions [aria-label="ticket.attachment.downloadTooltip"]').trigger('click')
		await flushPromises()

		expect(errorMessage).toHaveBeenCalledTimes(1)
	})

	it('does not toast when the download aborts because the session changed', async () => {
		sdk.ticketAttachmentsDownload.mockRejectedValue(new DOMException('aborted', 'AbortError'))

		const wrapper = mountAttachments()
		await flushPromises()

		await wrapper.find('.attachment-actions [aria-label="ticket.attachment.downloadTooltip"]').trigger('click')
		await flushPromises()

		expect(errorMessage).not.toHaveBeenCalled()
	})
})

describe('Attachments upload', () => {
	it('uploads the remaining files after one request fails', async () => {
		sdk.ticketAttachmentsUpload
			.mockRejectedValueOnce(new Error('413 Payload Too Large'))
			.mockResolvedValueOnce({data: {success: []}})

		const wrapper = mountAttachments()
		await flushPromises()

		const fileInput = wrapper.find('input[type="file"]')
		Object.defineProperty(fileInput.element, 'files', {
			value: [
				new File(['x'], 'too-big.zip', {type: 'application/zip'}),
				new File(['y'], 'cover-image.png', {type: 'image/png'}),
			],
			configurable: true,
		})

		await fileInput.trigger('change')
		await flushPromises()

		expect(sdk.ticketAttachmentsUpload).toHaveBeenCalledTimes(2)
		expect(errorMessage).toHaveBeenCalledTimes(1)
	})

	it('toasts every per-file failure with its code, which the message alone would lose', async () => {
		sdk.ticketAttachmentsUpload.mockResolvedValue({data: {errors: [
			{code: 4014},
			{
				code: 4015,
				message: 'file is too large',
			},
		]}})

		const wrapper = mountAttachments()
		await flushPromises()

		const fileInput = wrapper.find('input[type="file"]')
		Object.defineProperty(fileInput.element, 'files', {
			value: [new File(['x'], 'too-big.zip', {type: 'application/zip'})],
			configurable: true,
		})

		await fileInput.trigger('change')
		await flushPromises()

		expect(errorMessage).toHaveBeenCalledTimes(2)
		expect(errorMessage).toHaveBeenNthCalledWith(1, {code: 4014})
		expect(errorMessage).toHaveBeenNthCalledWith(2, {
			code: 4015,
			message: 'file is too large',
		})
	})

	it('shows the bar for the whole of a single-file upload', async () => {
		let finishUpload: (result: unknown) => void = () => {}
		sdk.ticketAttachmentsUpload.mockReturnValue(new Promise(resolve => {
			finishUpload = resolve
		}))

		const wrapper = mountAttachments()
		await flushPromises()

		expect(wrapper.find('progress').exists()).toBe(false)

		await pickFiles(wrapper, [new File(['x'], 'cover-image.png', {type: 'image/png'})])

		const bar = wrapper.find('progress')
		expect(bar.exists()).toBe(true)
		expect(bar.attributes('value')).toBeUndefined()
		expect(bar.attributes('aria-label')).toBe('ticket.attachment.upload')

		finishUpload({data: {success: []}})
		await flushPromises()

		expect(wrapper.find('progress').exists()).toBe(false)
	})

	it('advances the bar by one file as each upload completes', async () => {
		const finishers: ((result: unknown) => void)[] = []
		sdk.ticketAttachmentsUpload.mockImplementation(() => new Promise(resolve => {
			finishers.push(resolve)
		}))

		const wrapper = mountAttachments()
		await flushPromises()

		await pickFiles(wrapper, [
			new File(['a'], 'a.png', {type: 'image/png'}),
			new File(['b'], 'b.png', {type: 'image/png'}),
			new File(['c'], 'c.png', {type: 'image/png'}),
			new File(['d'], 'd.png', {type: 'image/png'}),
		])

		expect(wrapper.find('progress').attributes('value')).toBeUndefined()

		for (const completed of [1, 2, 3]) {
			finishers[completed - 1]({data: {success: []}})
			await flushPromises()

			expect(wrapper.find('progress').attributes('value')).toBe(`${completed * 25}`)
		}

		finishers[3]({data: {success: []}})
		await flushPromises()

		expect(wrapper.find('progress').exists()).toBe(false)
	})

	it('renders the uploaded file without refetching the ticket', async () => {
		sdk.ticketAttachmentsUpload.mockResolvedValue({data: {success: [{
			id: 2,
			ticket_id: 1,
			file: {
				name: 'cover-image.png',
				size: 42,
				mime: 'image/png',
			},
		}]}})

		const wrapper = mountAttachments()
		await flushPromises()

		expect(wrapper.findAll('.attachment')).toHaveLength(1)

		await pickFiles(wrapper, [new File(['x'], 'cover-image.png', {type: 'image/png'})])

		expect(wrapper.findAll('.attachment')).toHaveLength(2)
		expect(wrapper.text()).toContain('cover-image.png')
		expect(sdk.ticketsRead).not.toHaveBeenCalled()
	})

	it('drops the deleted row without refetching the ticket', async () => {
		sdk.ticketAttachmentsDelete.mockResolvedValue({data: {message: 'deleted'}})

		const wrapper = mountAttachments()
		await flushPromises()

		await wrapper.find('.attachment-actions [aria-label="ticket.attachment.deleteTooltip"]').trigger('click')
		await nextTick()
		wrapper.findComponent(Modal).vm.$emit('submit')
		await flushPromises()

		expect(sdk.ticketAttachmentsDelete).toHaveBeenCalledWith({path: {
			ticket: 1,
			attachment: 1,
		}})
		expect(wrapper.findAll('.attachment')).toHaveLength(0)
		expect(sdk.ticketsRead).not.toHaveBeenCalled()
	})

	it('ignores a drop while another batch is still uploading', async () => {
		let finishUpload: (result: unknown) => void = () => {}
		sdk.ticketAttachmentsUpload.mockReturnValue(new Promise(resolve => {
			finishUpload = resolve
		}))

		const wrapper = mountAttachments()
		await flushPromises()

		const fileInput = wrapper.find('input[type="file"]')
		Object.defineProperty(fileInput.element, 'files', {
			value: [new File(['x'], 'first.png', {type: 'image/png'})],
			configurable: true,
		})
		await fileInput.trigger('change')
		await flushPromises()

		dropFile(new File(['y'], 'second.png', {type: 'image/png'}))
		await flushPromises()

		expect(sdk.ticketAttachmentsUpload).toHaveBeenCalledTimes(1)

		finishUpload({data: {success: []}})
		await flushPromises()
	})
})

describe('Attachments layout', () => {
	afterEach(() => localStorage.clear())

	it('hides the attachments and remembers it when collapsed', async () => {
		const wrapper = mountAttachments()
		await flushPromises()

		const toggle = wrapper.find('.attachments-toggle')
		expect(toggle.attributes('aria-expanded')).toBe('true')

		await toggle.trigger('click')
		await flushPromises()

		expect(toggle.attributes('aria-expanded')).toBe('false')
		expect(wrapper.find('.attachment').exists()).toBe(false)
		expect(localStorage.getItem('ticketAttachmentsCollapsed')).toBe('true')
	})

	it('expands again when the file picker opens', async () => {
		localStorage.setItem('ticketAttachmentsCollapsed', 'true')
		const wrapper = mountAttachments()
		await flushPromises()
		expect(wrapper.find('.attachment').exists()).toBe(false)

		wrapper.findComponent(Attachments).vm.openFilePicker()
		await flushPromises()

		expect(wrapper.find('.attachment').exists()).toBe(true)
	})

	it('switches between the detailed, list and gallery views', async () => {
		const wrapper = mountAttachments()
		await flushPromises()
		expect(wrapper.find('.files').classes()).toContain('is-detailed')

		await wrapper.find('[aria-label="ticket.attachment.viewList"]').trigger('click')
		expect(wrapper.find('.files').classes()).toContain('is-list')

		await wrapper.find('[aria-label="ticket.attachment.viewGallery"]').trigger('click')
		expect(wrapper.find('.files').classes()).toContain('is-gallery')
		expect(localStorage.getItem('ticketAttachmentsViewMode')).toBe('gallery')
	})

	it('renders a compact row with file name and size like the reference', async () => {
		const wrapper = mountAttachments()
		await flushPromises()

		const row = wrapper.find('.attachment')
		expect(row.find('.filename').text()).toBe('invoice.pdf')
		expect(row.find('.attachment-size').text()).toBe('1.21 KB')
		expect(row.find('.attachment-actions').exists()).toBe(true)
	})

	it('opens the file picker from the header add control', async () => {
		const wrapper = mountAttachments()
		await flushPromises()

		const input = wrapper.find('input[type="file"]').element as HTMLInputElement
		const click = vi.spyOn(input, 'click').mockImplementation(() => {})

		await wrapper.find('.attachments-add').trigger('click')

		expect(click).toHaveBeenCalledOnce()
		click.mockRestore()
	})

	it('renders the attachment list as a card surface', async () => {
		const wrapper = mountAttachments()
		await flushPromises()

		expect(wrapper.find('.files').classes()).toContain('attachments-card')
	})

	it('hides the add control and destructive actions without edit permission', async () => {
		const wrapper = mountAttachments(false)
		await flushPromises()

		expect(wrapper.find('.attachments-add').exists()).toBe(false)
		expect(wrapper.find('[aria-label="ticket.attachment.deleteTooltip"]').exists()).toBe(false)
		expect(wrapper.find('[aria-label="ticket.attachment.setAsCover"]').exists()).toBe(false)
	})
})
