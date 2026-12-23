import {describe, it, expect, beforeEach, afterEach, vi} from 'vitest'
import {mount, flushPromises, type VueWrapper} from '@vue/test-utils'
import {createPinia, setActivePinia} from 'pinia'
import {createI18n} from 'vue-i18n'
import {createRouter, createMemoryHistory} from 'vue-router'
import {QueryClient, VueQueryPlugin} from '@tanstack/vue-query'
import type {Directive} from 'vue'

import en from '@/i18n/lang/en.json'
import {PRO_FEATURE} from '@/constants/proFeatures'
import {useConfigStore} from '@/stores/config'
import {queryClient as appQueryClient} from '@/client/queryClient'

const sdk = vi.hoisted(() => ({
	projectsList: vi.fn(async () => ({data: {items: [], total: 0, page: 1, per_page: 50, total_pages: 1}})),
	timeEntriesList: vi.fn(async (_options: {query?: {filter?: string}} = {}) => ({data: {items: [], total: 0, page: 1, per_page: 50, total_pages: 0}})),
}))

vi.mock('@/client/generated', () => sdk)
vi.mock('@/message', () => ({
	error: vi.fn(),
	success: vi.fn(),
}))

import TimeTracking from '@/views/time-tracking/TimeTracking.vue'
import TimeTrackingLocked from '@/components/time-tracking/TimeTrackingLocked.vue'

const i18n = createI18n({
	legacy: false,
	locale: 'en',
	messages: {en},
})

const cy: Directive<HTMLElement, string> = {
	mounted(el, {value}) {
		el.setAttribute('data-cy', value)
	},
}

let wrapper: VueWrapper | undefined

async function mountTimeTracking(path = '/time-tracking', features: string[] = []) {
	setActivePinia(createPinia())
	useConfigStore().enabled_pro_features = features
	const router = createRouter({
		history: createMemoryHistory(),
		routes: [
			{path: '/time-tracking', name: 'time-tracking', component: TimeTracking},
			{path: '/tickets/:id', name: 'ticket.detail', component: {template: '<div />'}}, {path: '/projects/:projectId(\\d+)/tickets/:index(\\d+)', name: 'ticket.detail.project', component: {template: '<div />'}},
			{path: '/projects/:projectId', name: 'project.index', component: {template: '<div />'}},
		],
	})
	await router.push(path)
	await router.isReady()

	wrapper = mount(TimeTracking, {
		global: {
			plugins: [
				i18n,
				router,
				[VueQueryPlugin, {queryClient: new QueryClient({defaultOptions: {queries: {retry: false}}})}],
			],
			directives: {cy, tooltip: {}},
			stubs: {
				Icon: {props: ['icon'], template: '<span class="icon-stub" />'},
				TimeEntryForm: true,
				TimeEntryList: true,
				PaginationEmit: true,
				Modal: {template: '<div><slot /></div>'},
				Card: {props: ['title'], template: '<section class="card-stub"><slot /></section>'},
				DatepickerWithRange: true,
				Multiselect: true,
				ProjectSearch: true,
			},
		},
	})
	await flushPromises()
	return {view: wrapper, router}
}

describe('TimeTracking', () => {
	beforeEach(() => {
		vi.clearAllMocks()
		appQueryClient.clear()
	})

	afterEach(() => {
		wrapper?.unmount()
		wrapper = undefined
	})

	it('shows the locked feature state and does not query entries when time tracking is disabled', async () => {
		const {view} = await mountTimeTracking()

		expect(useConfigStore().isProFeatureEnabled(PRO_FEATURE.TIME_TRACKING)).toBe(false)
		expect(view.findComponent(TimeTrackingLocked).exists()).toBe(true)
		expect(view.find('[data-cy="timeTrackingLocked"]').exists()).toBe(true)
		expect(view.find('[data-cy="addTimeEntry"]').exists()).toBe(false)
		expect(view.find('[data-cy="openTimeTrackingFilters"]').exists()).toBe(false)
		expect(sdk.timeEntriesList).not.toHaveBeenCalled()
	})

	it('renders the log-time controls when the feature is enabled', async () => {
		const {view} = await mountTimeTracking('/time-tracking', [PRO_FEATURE.TIME_TRACKING])

		expect(view.findComponent(TimeTrackingLocked).exists()).toBe(false)
		expect(view.find('[data-cy="addTimeEntry"]').exists()).toBe(true)
		expect(view.find('[data-cy="openTimeTrackingFilters"]').exists()).toBe(true)
		expect(view.text()).toContain('All entries')
	})

	it('restores the filter from the URL and keeps it in sync', async () => {
		const {router} = await mountTimeTracking('/time-tracking?from=2026-01-01&to=2026-02-01', [PRO_FEATURE.TIME_TRACKING])
		await flushPromises()

		expect(router.currentRoute.value.query).toMatchObject({from: '2026-01-01', to: '2026-02-01'})
		const filter = sdk.timeEntriesList.mock.calls.at(-1)?.[0]?.query?.filter as string | undefined
		expect(filter).toContain('start_time > 2026-01-01')
		expect(filter).toContain('start_time < 2026-02-01')
	})
})
