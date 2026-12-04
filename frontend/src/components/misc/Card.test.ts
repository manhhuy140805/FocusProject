import {describe, it, expect} from 'vitest'
import {mount} from '@vue/test-utils'
import {defineComponent, h} from 'vue'
import Card from './Card.vue'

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
	},
	stubs: {
		RouterLink: true,
	},
}

describe('Card.vue', () => {
	it('renders title, default content, and footer slot', () => {
		const wrapper = mount(Card, {
			global: globalConfig,
			props: {title: 'Project Settings'},
			slots: {
				default: '<p class="body-copy">Body</p>',
				footer: '<button type="button">Save</button>',
			},
		})

		expect(wrapper.get('.card-header-title').text()).toBe('Project Settings')
		expect(wrapper.get('.body-copy').text()).toBe('Body')
		expect(wrapper.get('.card-footer button').text()).toBe('Save')
	})

	it('emits close with an accessible close button when showClose is true', async () => {
		const wrapper = mount(Card, {
			global: globalConfig,
			props: {
				title: 'Modal Card',
				showClose: true,
			},
		})

		const closeBtn = wrapper.get('button.card-header-icon.close')
		expect(closeBtn.attributes('aria-label')).toBe('misc.close')

		await closeBtn.trigger('click')
		expect(wrapper.emitted('close')).toHaveLength(1)
	})

	it('applies padding and shadow modifiers', () => {
		const wrapper = mount(Card, {
			global: globalConfig,
			props: {
				padding: false,
				shadow: false,
			},
			slots: {default: 'Content'},
		})

		expect(wrapper.classes()).toContain('has-no-shadow')
		expect(wrapper.get('.card-content').classes()).toContain('p-0')
	})
})
