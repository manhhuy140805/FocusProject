import {describe, it, expect, vi, afterEach} from 'vitest'
import {mount} from '@vue/test-utils'

import Logo from './Logo.vue'

const colorScheme = vi.hoisted(() => ({isDark: {value: false}}))

vi.mock('@/stores/auth', () => ({
	useAuthStore: () => ({settings: {frontend_settings: {allow_icon_changes: false}}}),
}))

vi.mock('@/stores/config', () => ({
	useConfigStore: () => ({allow_icon_changes: false}),
}))

vi.mock('@/composables/useColorScheme', () => ({
	useColorScheme: () => ({isDark: colorScheme.isDark}),
}))

const LIGHT_LOGO = '/images/logo-focus-project/focus-project-logo-light.png'
const DARK_LOGO = '/images/logo-focus-project/focus-project-logo-dark.png'
const COMPACT_LOGO = '/images/logo-focus-project/focus-project-icon.png'

afterEach(() => {
	window.CUSTOM_LOGO_URL = ''
	window.CUSTOM_LOGO_URL_DARK = ''
	colorScheme.isDark.value = false
})

describe('Logo.vue', () => {
	it('renders the FocusProject light lockup by default', () => {
		const wrapper = mount(Logo)

		expect(wrapper.find('img').attributes('src')).toBe(LIGHT_LOGO)
		expect(wrapper.find('img').attributes('alt')).toBe('FocusProject')
	})

	it('renders the FocusProject dark lockup in dark mode', () => {
		colorScheme.isDark.value = true

		const wrapper = mount(Logo)

		expect(wrapper.find('img').attributes('src')).toBe(DARK_LOGO)
	})

	it('renders the FocusProject icon in compact mode', () => {
		const wrapper = mount(Logo, {props: {compact: true}})

		expect(wrapper.find('img').attributes('src')).toBe(COMPACT_LOGO)
		expect(wrapper.find('img').classes()).toContain('is-compact')
	})

	it('renders the custom light logo as img and takes precedence', () => {
		window.CUSTOM_LOGO_URL = 'https://example.com/logo.png'

		const wrapper = mount(Logo)

		expect(wrapper.find('img').attributes('src')).toBe('https://example.com/logo.png')
	})

	it('renders the custom dark logo when in dark mode', () => {
		window.CUSTOM_LOGO_URL = 'https://example.com/light.png'
		window.CUSTOM_LOGO_URL_DARK = 'https://example.com/dark.png'
		colorScheme.isDark.value = true

		const wrapper = mount(Logo)

		expect(wrapper.find('img').attributes('src')).toBe('https://example.com/dark.png')
	})

	it('keeps the custom logo even in compact mode', () => {
		window.CUSTOM_LOGO_URL = 'https://example.com/logo.png'

		const wrapper = mount(Logo, {props: {compact: true}})

		expect(wrapper.find('img').attributes('src')).toBe('https://example.com/logo.png')
	})
})
