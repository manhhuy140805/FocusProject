import {describe, it, expect, vi} from 'vitest'
import {mount} from '@vue/test-utils'
import {createI18n} from 'vue-i18n'
import type {Directive} from 'vue'

import TimeTrackingLocked from '@/components/time-tracking/TimeTrackingLocked.vue'
import en from '@/i18n/lang/en.json'

const i18n = createI18n({
	legacy: false,
	locale: 'en',
	messages: {en},
})

const cy: Directive<HTMLElement, string> = {
	mounted(el, {value}) {
		el.setAttribute('data-cy', value)
	},
}

describe('TimeTrackingLocked', () => {
	it('renders the pro-feature gate copy', () => {
		const wrapper = mount(TimeTrackingLocked, {
			global: {
				plugins: [i18n],
				directives: {cy},
				stubs: {
					Icon: {props: ['icon'], template: '<span class="icon-stub" />'},
					Badge: {template: '<span class="badge-stub"><slot /></span>'},
				},
			},
		})

		expect(wrapper.find('[data-cy="timeTrackingLocked"]').exists()).toBe(true)
		expect(wrapper.text()).toContain('Pro feature')
		expect(wrapper.text()).toContain('Time tracking is not enabled')
		expect(wrapper.text()).toContain('Ask your administrator')
	})
})
