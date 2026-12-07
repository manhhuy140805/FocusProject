import {describe, it, expect, vi, beforeEach} from 'vitest'
import {mount} from '@vue/test-utils'
import {reactive} from 'vue'
import {createI18n} from 'vue-i18n'

import NoAuthWrapper from './NoAuthWrapper.vue'
import en from '@/i18n/lang/en.json'

const {route} = vi.hoisted(() => ({
	route: {
		meta: {} as Record<string, unknown>,
	},
}))

vi.mock('vue-router', async importOriginal => ({
	...await importOriginal<typeof import('vue-router')>(),
	useRoute: () => route,
}))

vi.mock('@/stores/config', () => ({
	useConfigStore: () => reactive({motd: ''}),
}))

vi.mock('@/helpers/desktopAuth', () => ({
	isDesktopApp: () => false,
}))

const i18n = createI18n({legacy: false, locale: 'en', messages: {en}})

function mountWrapper(layout: 'centered' | 'split' = 'centered') {
	return mount(NoAuthWrapper, {
		props: {layout},
		global: {
			plugins: [i18n],
			stubs: {
				ApiConfig: true,
				Legal: true,
				Logo: {template: '<div class="logo-stub" />'},
			},
		},
	})
}

describe('NoAuthWrapper', () => {
	beforeEach(() => {
		route.meta = {
			title: 'user.auth.login',
			subtitle: 'user.auth.loginSubtitle',
		}
	})

	it('renders the brand panel and tagline asset in the split layout', () => {
		const wrapper = mountWrapper('split')

		expect(wrapper.find('.brand-panel').exists()).toBe(true)
		const tagline = wrapper.find('img.auth-tagline')
		expect(tagline.exists()).toBe(true)
		expect(tagline.attributes('src')).toBe('/images/logo-focus-project/focus-project-logo-tagline.png')
		// Brand panel is decorative; the form column keeps the only main landmark.
		expect(wrapper.find('.brand-panel').attributes('aria-hidden')).toBe('true')
		expect(wrapper.findAll('main')).toHaveLength(1)
	})

	it('does not render the brand panel in the centered layout', () => {
		const wrapper = mountWrapper('centered')

		expect(wrapper.find('.brand-panel').exists()).toBe(false)
		expect(wrapper.find('.logo-stub').exists()).toBe(true)
	})

	it('renders the route title and subtitle together', () => {
		const wrapper = mountWrapper('split')

		expect(wrapper.find('.title').text()).toBe('Login')
		expect(wrapper.find('.auth-subtitle').text()).toBe('Sign in to continue to your projects.')
	})

	it('omits the subtitle when the route does not declare one', () => {
		route.meta = {title: 'user.auth.login'}

		const wrapper = mountWrapper('centered')

		expect(wrapper.find('.title').text()).toBe('Login')
		expect(wrapper.find('.auth-subtitle').exists()).toBe(false)
	})
})
