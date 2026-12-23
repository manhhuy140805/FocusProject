import {describe, it, expect, beforeEach, afterEach, vi} from 'vitest'
import {mount, flushPromises, type VueWrapper} from '@vue/test-utils'
import {setActivePinia, createPinia, type Pinia} from 'pinia'
import {createI18n} from 'vue-i18n'
import {createRouter, createMemoryHistory, type Router} from 'vue-router'
import {QueryClient, VueQueryPlugin} from '@tanstack/vue-query'

import NotificationsInbox from '@/views/notifications/NotificationsInbox.vue'
import en from '@/i18n/lang/en.json'
import {NOTIFICATION_NAMES} from '@/helpers/notification'

const state = vi.hoisted(() => ({
	items: [] as unknown[],
	markRead: vi.fn(),
	markAllRead: vi.fn(),
	clearAll: vi.fn(),
}))

vi.mock('@/client/queries/notifications', () => ({
	notificationsQuery: () => ({
		queryKey: ['notifications'],
		queryFn: async () => ({
			items: state.items,
			page: 1,
			per_page: 20,
			total: state.items.length,
			total_pages: 1,
		}),
		initialPageParam: 1,
		getNextPageParam: () => undefined,
	}),
	useMarkNotificationReadMutation: () => ({mutate: state.markRead}),
	useMarkAllNotificationsReadMutation: () => ({mutate: state.markAllRead}),
	useClearNotificationsMutation: () => ({mutate: state.clearAll}),
}))

const i18n = createI18n({legacy: false, locale: 'en', messages: {en}})

const StubView = {template: '<div>stub</div>'}

const TICKET = {id: 5, identifier: 'FP-5', index: 5, title: 'Compact board'}
const NOTIFICATIONS = [
	{
		id: 1,
		name: NOTIFICATION_NAMES.TICKET_ASSIGNED,
		created: '2026-12-09T10:00:00Z',
		read_at: null,
		notification: {
			ticket: TICKET,
			assignee: {id: 1, username: 'me'},
			doer: {id: 2, username: 'ana'},
		},
	},
	{
		id: 2,
		name: NOTIFICATION_NAMES.TICKET_COMMENT,
		created: '2026-12-08T09:00:00Z',
		read_at: '2026-12-08T10:00:00Z',
		notification: {
			ticket: TICKET,
			doer: {id: 3, username: 'sam'},
		},
	},
]

let wrapper: VueWrapper | undefined
let pinia: Pinia
let queryClient: QueryClient
let router: Router

async function mountInbox() {
	router = createRouter({
		history: createMemoryHistory(),
		routes: [
			{path: '/', name: 'home', component: StubView},
			{path: '/notifications', name: 'notifications.index', component: StubView},
			{path: '/tickets/:id', name: 'ticket.detail', component: StubView}, {path: '/projects/:projectId(\\d+)/tickets/:index(\\d+)', name: 'ticket.detail.project', component: StubView}, {path: '/tickets/:project/:index', name: 'ticket.detail.byIndex', component: StubView},
			{path: '/projects/:projectId', name: 'project.index', component: StubView},
			{path: '/teams/:id/edit', name: 'teams.edit', component: StubView},
			{path: '/user/settings/feeds', name: 'user.settings.feeds', component: StubView},
		],
	})
	await router.push('/notifications')
	await router.isReady()

	queryClient = new QueryClient({defaultOptions: {queries: {retry: false}}})

	wrapper = mount(NotificationsInbox, {
		global: {
			plugins: [pinia, i18n, router, [VueQueryPlugin, {queryClient}]],
			directives: {tooltip: {}},
			stubs: {
				Icon: true,
				User: true,
				UserAvatar: true,
				EmptyState: {props: ['title'], template: '<div class="ui-empty-state">{{ title }}</div>'},
			},
		},
	})
	await flushPromises()
	return wrapper
}

describe('NotificationsInbox', () => {
	beforeEach(() => {
		pinia = createPinia()
		setActivePinia(pinia)
		state.items = NOTIFICATIONS
		state.markRead.mockReset()
		state.markAllRead.mockReset()
		state.clearAll.mockReset()
	})

	afterEach(() => {
		wrapper?.unmount()
		wrapper = undefined
		queryClient?.clear()
	})

	it('renders the inbox header, filters and real notification rows', async () => {
		await mountInbox()

		expect(wrapper!.get('.notifications-inbox__title').text()).toBe(i18n.global.t('notification.inbox'))
		expect(wrapper!.get('.notifications-inbox__unread-count').text()).toBe('1')
		expect(wrapper!.findAll('.inbox-filter__tab')).toHaveLength(2)
		expect(wrapper!.findAll('.inbox-row')).toHaveLength(2)
		expect(wrapper!.findAll('.inbox-row.is-unread')).toHaveLength(1)
		expect(wrapper!.find('.inbox-mark-all').exists()).toBe(true)
		expect(wrapper!.find('.inbox-feed').exists()).toBe(true)
	})

	it('shows the actor, notification text and linked item for each row', async () => {
		await mountInbox()

		const rows = wrapper!.findAll('.inbox-row')
		expect(rows[0].get('.inbox-row__doer').text()).toContain('ana')
		expect(rows[0].get('.inbox-row__text').text()).toContain('FP-5')
		expect(rows[0].get('.inbox-row__target').text()).toContain('Compact board')
		expect(rows[0].find('.inbox-row__time').exists()).toBe(true)
	})

	it('renders an honest empty state when there are no notifications', async () => {
		state.items = []
		await mountInbox()

		expect(wrapper!.find('.inbox-row').exists()).toBe(false)
		expect(wrapper!.find('.ui-empty-state').exists()).toBe(true)
	})
})
