import {describe, it, expect} from 'vitest'
import {mount} from '@vue/test-utils'
import {defineComponent, h} from 'vue'
import EmptyState from './EmptyState.vue'

const IconStub = defineComponent({
	props: {icon: {type: [String, Array, Object], default: ''}},
	setup(props) {
		return () => h('span', {'data-icon': String(props.icon)})
	},
})

describe('EmptyState.vue', () => {
	it('renders title, description, body, and actions slots', () => {
		const wrapper = mount(EmptyState, {
			global: {
				components: {Icon: IconStub},
			},
			props: {
				title: 'No tickets yet',
				description: 'Create your first ticket to get started.',
				compact: true,
			},
			slots: {
				default: '<span class="extra-hint">Tip</span>',
				actions: '<button type="button" class="cta">Create ticket</button>',
			},
		})

		expect(wrapper.classes()).toContain('ui-empty-state--compact')
		expect(wrapper.get('.ui-empty-state__title').text()).toBe('No tickets yet')
		expect(wrapper.get('.ui-empty-state__description').text()).toBe('Create your first ticket to get started.')
		expect(wrapper.get('.extra-hint').text()).toBe('Tip')
		expect(wrapper.get('button.cta').text()).toBe('Create ticket')
	})
})
