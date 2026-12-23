import {describe, it, expect, beforeEach, afterEach, vi} from 'vitest'
import {mount, flushPromises} from '@vue/test-utils'
import {defineComponent, h, nextTick} from 'vue'
import ConfirmationDialog from './ConfirmationDialog.vue'
import Modal from './Modal.vue'
import XButton from '@/components/input/Button.vue'

const IconStub = defineComponent({
	props: {icon: {type: [String, Array, Object], default: ''}},
	setup(props) {
		return () => h('span', {'data-icon': String(props.icon)})
	},
})

const globalConfig = {
	mocks: {
		$t: (key: string) => key,
	},
	components: {
		Icon: IconStub,
		Modal,
		XButton,
	},
	directives: {
		cy: () => {},
	},
	stubs: {
		RouterLink: true,
	},
}

beforeEach(() => {
	vi.spyOn(HTMLDialogElement.prototype, 'showModal')
})

afterEach(() => {
	vi.restoreAllMocks()
	document.body.innerHTML = ''
})

describe('ConfirmationDialog.vue', () => {
	it('renders title, message, and emits confirm and cancel events', async () => {
		const wrapper = mount(ConfirmationDialog, {
			attachTo: document.body,
			global: globalConfig,
			props: {
				enabled: true,
				title: 'Delete ticket?',
				message: 'This action moves the ticket to trash.',
				confirmLabel: 'Delete',
				cancelLabel: 'Keep',
			},
		})
		await flushPromises()
		await nextTick()

		const dialog = document.querySelector('dialog.modal-dialog')!
		expect(dialog.querySelector('.modal-header')?.textContent?.trim()).toBe('Delete ticket?')
		expect(dialog.querySelector('.ui-confirmation-dialog__message')?.textContent?.trim()).toBe(
			'This action moves the ticket to trash.',
		)

		const buttons = [...dialog.querySelectorAll('.actions button')] as HTMLButtonElement[]
		expect(buttons.map(b => b.textContent?.trim())).toEqual(['Keep', 'Delete'])

		buttons[1].click()
		await nextTick()
		expect(wrapper.emitted('confirm')).toHaveLength(1)

		buttons[0].click()
		await nextTick()
		expect(wrapper.emitted('cancel')).toHaveLength(1)
		expect(wrapper.emitted('close')).toHaveLength(1)

		wrapper.unmount()
	})

	it('guards confirm/cancel and preserves focus via aria-disabled while loading', async () => {
		const wrapper = mount(ConfirmationDialog, {
			attachTo: document.body,
			global: globalConfig,
			props: {
				enabled: true,
				title: 'Confirm',
				loading: true,
			},
		})
		await flushPromises()
		await nextTick()

		const dialog = document.querySelector('dialog.modal-dialog')!
		const buttons = [...dialog.querySelectorAll('.actions button')] as HTMLButtonElement[]
		const confirmButton = buttons[1]

		expect(confirmButton.hasAttribute('disabled')).toBe(false)
		expect(confirmButton.getAttribute('aria-disabled')).toBe('true')

		confirmButton.focus()
		confirmButton.click()
		await nextTick()

		expect(wrapper.emitted('confirm')).toBeUndefined()
		expect(document.activeElement).toBe(confirmButton)

		wrapper.unmount()
	})
})
