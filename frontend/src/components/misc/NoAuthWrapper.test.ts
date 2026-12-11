import {describe, it, expect, vi, beforeEach, afterEach} from 'vitest'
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

function mountWrapper(layout: 'centered' | 'split' = 'centered', props: Record<string, unknown> = {}) {
	return mount(NoAuthWrapper, {
		props: {layout, ...props},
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

	it('renders the brand panel with wordmark and tagline in the split layout', () => {
		const wrapper = mountWrapper('split')

		expect(wrapper.find('.brand-panel').exists()).toBe(true)
		const brandIcon = wrapper.find('img.brand-panel__icon')
		expect(brandIcon.exists()).toBe(true)
		expect(brandIcon.attributes('src')).toBe('/images/logo-focus-project/focus-project-app-icon-gradient.png')
		expect(wrapper.find('.brand-panel__heading').text()).toContain('Welcome back!')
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

	it('hides the api config when no api url was stored', () => {
		localStorage.removeItem('API_URL')
		window.API_URL = 'http://localhost:3456' // auto-resolved default

		const wrapper = mountWrapper('centered', {showApiConfig: true})

		expect(wrapper.findComponent({name: 'ApiConfig'}).exists()).toBe(false)
	})

	it('shows the api config when an api url was explicitly stored', () => {
		localStorage.setItem('API_URL', 'https://api.example.com')

		const wrapper = mountWrapper('centered', {showApiConfig: true})

		expect(wrapper.findComponent({name: 'ApiConfig'}).exists()).toBe(true)
	})

	afterEach(() => {
		localStorage.removeItem('API_URL')
	})
})
