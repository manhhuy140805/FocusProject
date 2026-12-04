import {describe, it, expect, afterEach} from 'vitest'
import {mount} from '@vue/test-utils'
import {defineComponent, h, type Component} from 'vue'
import Dropdown from './Dropdown.vue'
import DropdownItem from './DropdownItem.vue'

const ItemComponent = DropdownItem as Component

const IconStub = defineComponent({
	props: {icon: {type: [String, Array, Object], default: ''}},
	setup(props) {
		return () => h('span', {'data-icon': String(props.icon)})
	},
})

const globalConfig = {
	components: {
		Icon: IconStub,
	},
	stubs: {
		RouterLink: true,
	},
}

afterEach(() => {
	document.body.innerHTML = ''
})

describe('Dropdown.vue', () => {
	it('preserves dropdown selectors and toggles menu open on trigger click', async () => {
		const wrapper = mount(Dropdown, {
			attachTo: document.body,
			global: globalConfig,
			props: {triggerLabel: 'Open menu'},
			slots: {
				default: () => [
					h(ItemComponent, null, {default: () => 'Edit'}),
					h(ItemComponent, null, {default: () => 'Delete'}),
				],
			},
		})

		const trigger = wrapper.get('button.dropdown-trigger')
		expect(trigger.attributes('aria-label')).toBe('Open menu')
		expect(trigger.attributes('aria-expanded')).toBe('false')

		await trigger.trigger('click')

		expect(trigger.attributes('aria-expanded')).toBe('true')
		const menu = wrapper.get('.dropdown-menu')
		expect(menu.isVisible()).toBe(true)
		expect(wrapper.findAll('.dropdown-item')).toHaveLength(2)

		wrapper.unmount()
	})

	it('navigates items with ArrowDown/ArrowUp and closes on Escape restoring trigger focus', async () => {
		const wrapper = mount(Dropdown, {
			attachTo: document.body,
			global: globalConfig,
			props: {triggerLabel: 'Actions'},
			slots: {
				default: () => [
					h(ItemComponent, null, {default: () => 'First'}),
					h(ItemComponent, {disabled: true}, {default: () => 'Disabled'}),
					h(ItemComponent, null, {default: () => 'Third'}),
				],
			},
		})

		const trigger = wrapper.get('button.dropdown-trigger')
		await trigger.trigger('click')

		const items = wrapper.findAll('button.dropdown-item')
		await wrapper.get('.dropdown').trigger('keydown', {key: 'ArrowDown'})
		expect(document.activeElement).toBe(items[0].element)

		await wrapper.get('.dropdown').trigger('keydown', {key: 'ArrowDown'})
		expect(document.activeElement).toBe(items[2].element)

		await wrapper.get('.dropdown').trigger('keydown', {key: 'ArrowUp'})
		expect(document.activeElement).toBe(items[0].element)

		await wrapper.get('.dropdown').trigger('keydown', {key: 'Escape'})
		expect(trigger.attributes('aria-expanded')).toBe('false')
		expect(document.activeElement).toBe(trigger.element)

		wrapper.unmount()
	})
})
