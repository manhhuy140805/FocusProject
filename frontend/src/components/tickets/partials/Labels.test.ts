import {describe, it, expect} from 'vitest'
import {mount} from '@vue/test-utils'

import type {Label} from '@/client/generated'
import Labels from './Labels.vue'

function makeLabel(id: number): Label {
	return {id, title: `Label ${id}`, hex_color: '428bca'}
}

describe('Labels', () => {
	it('renders every label when no maximum is set', () => {
		const wrapper = mount(Labels, {props: {labels: [makeLabel(1), makeLabel(2), makeLabel(3)]}})

		expect(wrapper.findAll('.tag')).toHaveLength(3)
		expect(wrapper.find('.label-overflow').exists()).toBe(false)
	})

	it('collapses the overflow into a real count with the hidden titles', () => {
		const labels = Array.from({length: 10}, (_, index) => makeLabel(index + 1))
		const wrapper = mount(Labels, {props: {labels, max: 3}})

		expect(wrapper.findAll('.tag')).toHaveLength(4)
		const overflow = wrapper.get('.label-overflow')
		expect(overflow.text()).toBe('+7')
		const sortedTitles = [...labels].sort((a, b) => (a.title ?? '').localeCompare(b.title ?? '')).map(label => label.title)
		expect(overflow.attributes('title')).toBe(sortedTitles.slice(3).join(', '))
	})

	it('never renders more than the maximum when labels are duplicated by id', () => {
		const wrapper = mount(Labels, {props: {labels: [makeLabel(1), makeLabel(1), makeLabel(2)], max: 2}})

		expect(wrapper.findAll('.tag')).toHaveLength(2)
		expect(wrapper.find('.label-overflow').exists()).toBe(false)
	})
})
