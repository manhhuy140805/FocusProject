import {mount} from '@vue/test-utils'
import {describe, expect, it, vi} from 'vitest'
import {defineComponent} from 'vue'

vi.mock('vue-i18n', async importOriginal => ({
	...await importOriginal<typeof import('vue-i18n')>(),
	useI18n: () => ({t: (key: string) => key}),
}))

import DisplayPopup from './DisplayPopup.vue'
import type {DisplayOptions} from '@/composables/useDisplayOptions'

const PopupStub = defineComponent({
	name: 'Popup',
	template: `<div>
		<slot name="trigger" :toggle="() => {}" :isOpen="true" />
		<slot name="content" :close="() => {}" :isOpen="true" />
	</div>`,
})
const CardStub = defineComponent({template: '<div><slot /><slot name="footer" /></div>'})
const ButtonStub = defineComponent({
	template: '<button v-bind="$attrs"><slot /></button>',
})

function mountPopup(modelValue: DisplayOptions = {hiddenProperties: [], orderBy: 'manual'}) {
	return mount(DisplayPopup, {
		props: {modelValue},
		global: {
			stubs: {Popup: PopupStub, Card: CardStub, XButton: ButtonStub, Icon: true},
			mocks: {$t: (key: string) => key},
		},
	})
}

describe('DisplayPopup', () => {
	it('hides a property when its toggle is pressed', async () => {
		const wrapper = mountPopup()

		await wrapper.find('[data-display-property="priority"]').trigger('click')

		expect(wrapper.emitted('update:modelValue')?.[0]).toEqual([{
			hiddenProperties: ['priority'],
			orderBy: 'manual',
		}])
	})

	it('shows a hidden property again when its toggle is pressed twice', async () => {
		const wrapper = mountPopup({hiddenProperties: ['labels'], orderBy: 'manual'})

		await wrapper.find('[data-display-property="labels"]').trigger('click')

		expect(wrapper.emitted('update:modelValue')?.[0]).toEqual([{
			hiddenProperties: [],
			orderBy: 'manual',
		}])
	})

	it('marks toggles with aria-pressed for the visible state', () => {
		const wrapper = mountPopup({hiddenProperties: ['assignees'], orderBy: 'manual'})

		expect(wrapper.find('[data-display-property="assignees"]').attributes('aria-pressed')).toBe('false')
		expect(wrapper.find('[data-display-property="priority"]').attributes('aria-pressed')).toBe('true')
	})

	it('emits the chosen order and persists it in the model', async () => {
		const wrapper = mountPopup()

		await wrapper.find('[data-display-order]').setValue('created:desc')

		expect(wrapper.emitted('order')?.[0]).toEqual(['created:desc'])
		expect(wrapper.emitted('update:modelValue')?.[0]).toEqual([{
			hiddenProperties: [],
			orderBy: 'created:desc',
		}])
	})

	it('omits the order control where the layout cannot sort', () => {
		const wrapper = mount(DisplayPopup, {
			props: {modelValue: {hiddenProperties: [], orderBy: 'manual'}, showOrder: false},
			global: {
				stubs: {Popup: PopupStub, Card: CardStub, XButton: ButtonStub, Icon: true},
				mocks: {$t: (key: string) => key},
			},
		})

		expect(wrapper.find('[data-display-order]').exists()).toBe(false)
	})
})
