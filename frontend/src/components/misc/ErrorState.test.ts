import {describe, it, expect} from 'vitest'
import {mount} from '@vue/test-utils'
import {defineComponent, h} from 'vue'
import ErrorState from './ErrorState.vue'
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
		XButton,
	},
	stubs: {
		RouterLink: true,
	},
}

describe('ErrorState.vue', () => {
	it('renders alert with error message and emits retry', async () => {
		const wrapper = mount(ErrorState, {
			global: globalConfig,
			props: {
				title: 'Failed to load',
				error: new Error('Network unreachable'),
			},
		})

		const alert = wrapper.get('[role="alert"]')
		expect(alert.get('.ui-error-state__title').text()).toBe('Failed to load')
		expect(alert.get('.ui-error-state__message').text()).toBe('Network unreachable')

		await alert.get('button').trigger('click')
		expect(wrapper.emitted('retry')).toHaveLength(1)
	})

	it('keeps retry button focusable via aria-disabled and blocks duplicate retries when retrying', async () => {
		const wrapper = mount(ErrorState, {
			attachTo: document.body,
			global: globalConfig,
			props: {
				message: 'Timed out',
				retrying: true,
			},
		})

		const retryBtn = wrapper.get('button')
		expect(retryBtn.attributes('disabled')).toBeUndefined()
		expect(retryBtn.attributes('aria-disabled')).toBe('true')

		retryBtn.element.focus()
		await retryBtn.trigger('click')

		expect(wrapper.emitted('retry')).toBeUndefined()
		expect(document.activeElement).toBe(retryBtn.element)

		wrapper.unmount()
	})

	it('renders nothing when error is a request-context AbortError', () => {
		const wrapper = mount(ErrorState, {
			global: globalConfig,
			props: {
				error: new DOMException('Client request context changed', 'AbortError'),
			},
		})

		expect(wrapper.find('[role="alert"]').exists()).toBe(false)
	})
})
