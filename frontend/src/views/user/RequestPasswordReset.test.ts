import {QueryClient, VueQueryPlugin} from '@tanstack/vue-query'
import {beforeEach, describe, it, expect, vi} from 'vitest'
import {mount, flushPromises} from '@vue/test-utils'
import {createI18n} from 'vue-i18n'
import RequestPasswordReset from './RequestPasswordReset.vue'
import FormField from '@/components/input/FormField.vue'
import en from '@/i18n/lang/en.json'

const {requestResetPassword} = vi.hoisted(() => ({requestResetPassword: vi.fn()}))

vi.mock('@/client/generated', () => ({authPasswordToken: requestResetPassword}))

const i18n = createI18n({legacy: false, locale: 'en', messages: {en}})

function mountRequest() {
	return mount(RequestPasswordReset, {
		global: {
			plugins: [i18n, [VueQueryPlugin, {queryClient: new QueryClient()}]],
			directives: {focus: {}},
			stubs: {
				XButton: {props: ['loading'], template: '<button class="button" :class="{\'is-loading\': loading}"><slot /></button>'},
				FormField: true,
				RouterLink: {props: ['to'], template: '<a class="router-link"><slot /></a>'},
			},
		},
	})
}

describe('RequestPasswordReset', () => {
	beforeEach(() => {
		requestResetPassword.mockReset()
	})

	it('links back to sign in', () => {
		const wrapper = mountRequest()

		expect(wrapper.text()).toContain('Back to sign in')
	})

	it('shows the error when the request fails without a response', async () => {
		requestResetPassword.mockRejectedValue(new TypeError('Failed to fetch'))
		const errors: unknown[] = []

		const wrapper = mount(RequestPasswordReset, {
			global: {
				plugins: [i18n, [VueQueryPlugin, {queryClient: new QueryClient()}]],
				directives: {focus: {}},
				stubs: {XButton: true, FormField: true},
				config: {
					errorHandler(err) {
						errors.push(err)
					},
				},
			},
		})

		wrapper.findComponent(FormField).vm.$emit('update:modelValue', 'user@example.com')
		await wrapper.find('form').trigger('submit')
		await flushPromises()

		expect(errors).toEqual([])
		expect(requestResetPassword).toHaveBeenCalledWith({body: {email: 'user@example.com'}})
		expect(wrapper.text()).toContain('Failed to fetch')
	})

	it('shows the success state with a link back to sign in', async () => {
		requestResetPassword.mockResolvedValue({data: {}})
		const wrapper = mountRequest()

		wrapper.findComponent(FormField).vm.$emit('update:modelValue', 'user@example.com')
		await wrapper.find('form').trigger('submit')
		await flushPromises()

		expect(wrapper.find('.message.success').text()).toContain('Check your inbox')
		expect(wrapper.find('form').exists()).toBe(false)
		expect(wrapper.text()).toContain('Login')
	})
})
