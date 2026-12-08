import {mount} from '@vue/test-utils'
import {describe, expect, it, vi} from 'vitest'

vi.mock('vue-i18n', async importOriginal => ({
	...await importOriginal<typeof import('vue-i18n')>(),
	useI18n: () => ({t: (key: string, params?: Record<string, unknown>) => params ? `${key}:${JSON.stringify(params)}` : key}),
}))
vi.mock('@/composables/useLabels', () => ({
	useLabels: () => ({
		getLabelById: (id: number) => (id === 2 ? {id, title: 'Backend'} : null),
	}),
}))
vi.mock('@/composables/useProjects', () => ({
	useProjects: () => ({
		projects: {4: {id: 4, title: 'Focus'}},
	}),
}))

import FilterChips from './FilterChips.vue'

function mountChips(modelValue: string) {
	return mount(FilterChips, {
		props: {modelValue},
		global: {
			stubs: {Icon: true},
			mocks: {$t: (key: string, params?: Record<string, unknown>) => params ? `${key}:${JSON.stringify(params)}` : key},
		},
	})
}

describe('FilterChips', () => {
	it('renders one removable chip per active condition', () => {
		const wrapper = mountChips('done = false && labels in 2 && assignees in alice && project in 4 && priority >= 3')

		const chips = wrapper.findAll('[data-chip-key]')
		expect(chips.map(chip => chip.attributes('data-chip-key'))).toEqual([
			'done',
			'label:2',
			'assignee:alice',
			'project:4',
			'priority',
		])
		expect(wrapper.text()).toContain('filters.chips.label')
		expect(wrapper.text()).toContain('Backend')
		expect(wrapper.text()).toContain('Focus')
	})

	it('emits the remaining filter string when a chip is removed', async () => {
		const wrapper = mountChips('done = false && priority >= 3')

		await wrapper.find('[data-chip-key="priority"] button').trigger('click')

		expect(wrapper.emitted('update:modelValue')?.[0]).toEqual(['done = false'])
	})

	it('renders nothing for an empty filter', () => {
		const wrapper = mountChips('')
		expect(wrapper.findAll('[data-chip-key]')).toHaveLength(0)
	})

	it('hides remove actions for read-only saved filters', () => {
		const wrapper = mount(FilterChips, {
			props: {modelValue: 'done = false && labels in 2', readonly: true},
			global: {
				stubs: {Icon: true},
				mocks: {$t: (key: string, params?: Record<string, unknown>) => params ? `${key}:${JSON.stringify(params)}` : key},
			},
		})

		expect(wrapper.findAll('[data-chip-key]')).toHaveLength(2)
		expect(wrapper.findAll('.filter-chips__remove')).toHaveLength(0)
	})

	it('explains that advanced filters are edited in the query box', () => {
		const wrapper = mountChips('done = false || priority >= 3')
		expect(wrapper.text()).toContain('filters.chips.advanced')
		expect(wrapper.findAll('[data-chip-key]')).toHaveLength(0)
	})
})
