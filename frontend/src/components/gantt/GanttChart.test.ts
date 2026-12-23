import {describe, it, expect} from 'vitest'
import {mount, flushPromises} from '@vue/test-utils'
import {createI18n} from 'vue-i18n'
import {createRouter, createMemoryHistory} from 'vue-router'
import {createPinia} from 'pinia'

import GanttChart from './GanttChart.vue'
import GanttTimelineHeader from './GanttTimelineHeader.vue'
import en from '@/i18n/lang/en.json'
import {i18n as globalI18n} from '@/i18n'
import type {TicketResponse} from '@/client/queries/tickets'
import type {GanttFilters} from '@/views/project/helpers/useGanttFilters'

const i18n = createI18n({legacy: false, locale: 'en', messages: {en}})

// the dayjs locale sync reads the app-wide i18n instance, not the one installed on the wrapper
globalI18n.global.locale.value = 'en'
const router = createRouter({history: createMemoryHistory(), routes: [{path: '/', component: {template: '<div/>'}}]})

const FILTERS: GanttFilters = {
	projectId: 1,
	viewId: 1,
	dateFrom: '2026-08-01T00:00:00.000Z',
	dateTo: '2026-10-01T00:00:00.000Z',
	showTicketsWithoutDates: false,
}

function mountChart(isLoading: boolean) {
	return mount(GanttChart, {
		shallow: true,
		props: {
			isLoading,
			filters: FILTERS,
			tickets: new Map<number, TicketResponse>(),
			defaultTicketStartDate: FILTERS.dateFrom,
			defaultTicketEndDate: FILTERS.dateTo,
		},
		global: {
			plugins: [i18n, router, createPinia()],
		},
	})
}

describe('GanttChart.vue', () => {
	it('measures the day width once the chart replaces the loading state', async () => {
		const wrapper = mountChart(true)
		expect(wrapper.findComponent(GanttTimelineHeader).exists()).toBe(false)

		await wrapper.setProps({isLoading: false})

		expect(wrapper.findComponent(GanttTimelineHeader).props('dayWidthPixels')).toBeGreaterThan(0)
	})

	it('scales the timeline with the week, month and quarter presets', async () => {
		const wrapper = mountChart(false)
		await flushPromises()

		const monthWidth = wrapper.findComponent(GanttTimelineHeader).props('dayWidthPixels')
		expect(monthWidth).toBeGreaterThan(0)

		await wrapper.setProps({zoomPreset: 'week'})
		expect(wrapper.findComponent(GanttTimelineHeader).props('dayWidthPixels')).toBeGreaterThan(monthWidth)

		await wrapper.setProps({zoomPreset: 'quarter'})
		expect(wrapper.findComponent(GanttTimelineHeader).props('dayWidthPixels')).toBeLessThan(monthWidth)
	})
})
