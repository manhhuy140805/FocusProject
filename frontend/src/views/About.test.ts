import {mount} from '@vue/test-utils'
import {createI18n} from 'vue-i18n'
import {beforeEach, describe, expect, it, vi} from 'vitest'

import en from '@/i18n/lang/en.json'
import About from './About.vue'

const goBack = vi.fn()

vi.mock('@/stores/config', () => ({
	useConfigStore: () => ({
		version: '1.0.0',
		enabled_pro_features: [],
	}),
}))

vi.mock('@/composables/useGoBack', () => ({
	useGoBack: () => goBack,
}))

const i18n = createI18n({
	legacy: false,
	locale: 'en',
	messages: {en},
})

const ModalStub = {template: '<div class="modal-stub"><slot /></div>'}
const CardStub = {
	props: ['title'],
	template: '<div class="card-stub"><h1>{{ title }}</h1><slot /><slot name="footer" /></div>',
}
const XButtonStub = {template: '<button class="x-button-stub"><slot /></button>'}

function mountAbout() {
	return mount(About, {
		global: {
			plugins: [i18n],
			stubs: {
				Modal: ModalStub,
				Card: CardStub,
				XButton: XButtonStub,
			},
		},
	})
}

describe('About', () => {
	beforeEach(() => {
		goBack.mockClear()
	})

	it('keeps the version information', () => {
		const wrapper = mountAbout()
		const text = wrapper.text()

		expect(text).toContain('Frontend version: dev')
		expect(text).toContain('API version: 1.0.0')
	})

	it('credits the upstream Vikunja project and AGPLv3 license', () => {
		const wrapper = mountAbout()
		const text = wrapper.text()

		expect(text).toContain('AGPLv3')
		expect(text).toContain('Vikunja')
		expect(text).toContain('FocusProject')
	})
})
