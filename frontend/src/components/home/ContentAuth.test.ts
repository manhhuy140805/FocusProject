import {describe, it, expect, beforeEach, afterEach, vi} from 'vitest'
import {ref} from 'vue'
import {mount, flushPromises, type VueWrapper} from '@vue/test-utils'
import {setActivePinia, createPinia, type Pinia} from 'pinia'
import {createI18n} from 'vue-i18n'
import {createRouter, createMemoryHistory} from 'vue-router'
import {QueryClient, VueQueryPlugin} from '@tanstack/vue-query'
import ContentAuth from '@/components/home/ContentAuth.vue'
import {useBaseStore} from '@/stores/base'
import en from '@/i18n/lang/en.json'

const mocks = vi.hoisted(() => ({
	renewTokenOnFocus: vi.fn(),
	serverCacheEvents: vi.fn(),
	wsConnect: vi.fn(),
	background: null as {value: string | null} | null,
	blurHashUrl: null as {value: string | null} | null,
}))

vi.mock('@/composables/useProjectBackground', () => {
	const background = ref<string | null>(null)
	const blurHashUrl = ref<string | null>(null)
	mocks.background = background
	mocks.blurHashUrl = blurHashUrl
	return {
		useProjectBackground: () => ({
			background,
			blurHashUrl,
		}),
	}
})

vi.mock('@/composables/useRenewTokenOnFocus', () => ({
	useRenewTokenOnFocus: mocks.renewTokenOnFocus,
}))

vi.mock('@/composables/useServerCacheEvents', () => ({
	useServerCacheEvents: mocks.serverCacheEvents,
}))

vi.mock('@/composables/useWebSocket', () => ({
	useWebSocket: () => ({
		connect: mocks.wsConnect,
	}),
}))

const i18n = createI18n({
	legacy: false,
	locale: 'en',
	messages: {en},
})

const StubView = {template: '<div class="stub-view">view</div>'}

let wrapper: VueWrapper | undefined
let queryClient: QueryClient | undefined
let pinia: Pinia

async function mountContentAuth(path = '/') {
	const router = createRouter({
		history: createMemoryHistory(),
		routes: [
			{
				path: '/',
				name: 'home',
				component: StubView,
			},
			{
				path: '/tickets/:id',
				name: 'ticket.detail',
				component: StubView,
			},
		],
	})
	await router.push(path)
	await router.isReady()

	queryClient = new QueryClient({
		defaultOptions: {
			queries: {retry: false},
		},
	})

	wrapper = mount(ContentAuth, {
		global: {
			plugins: [pinia, i18n, router, [VueQueryPlugin, {queryClient}]],
			directives: {
				shortcut: {},
			},
			stubs: {
				Navigation: {template: '<aside class="menu-container" />'},
				QuickActions: true,
				Modal: {template: '<div class="modal-stub"><slot /></div>'},
				Icon: true,
				BaseButton: {
					template: '<button type="button" v-bind="$attrs" @click="$emit(\'click\', $event)"><slot /></button>',
					emits: ['click'],
				},
			},
		},
	})
	await flushPromises()
	return {router}
}

describe('ContentAuth shell layout', () => {
	beforeEach(() => {
		pinia = createPinia()
		setActivePinia(pinia)
		vi.stubGlobal('BroadcastChannel', class {
			onmessage: ((event: MessageEvent) => void) | null = null
			close = vi.fn()
		})
	})

	afterEach(() => {
		vi.clearAllMocks()
		vi.unstubAllGlobals()
		if (mocks.background) mocks.background.value = null
		if (mocks.blurHashUrl) mocks.blurHashUrl.value = null
		wrapper?.unmount()
		wrapper = undefined
		queryClient?.clear()
	})

	it('renders skip-to-content target #main-content with tabindex="-1" and initializes shell services', async () => {
		await mountContentAuth()

		const main = wrapper!.find('main#main-content')
		expect(main.exists()).toBe(true)
		expect(main.attributes('tabindex')).toBe('-1')
		expect(mocks.renewTokenOnFocus).toHaveBeenCalledTimes(1)
		expect(mocks.serverCacheEvents).toHaveBeenCalledTimes(1)
		expect(mocks.wsConnect).toHaveBeenCalledTimes(1)
	})

	it('toggles expanded/collapsed sidebar classes and closes mobile overlay on click', async () => {
		await mountContentAuth()
		const baseStore = useBaseStore(pinia)
		const main = wrapper!.find('main#main-content')

		baseStore.setMenuActive(true)
		await flushPromises()
		expect(main.classes()).toContain('is-menu-enabled')
		expect(main.classes()).not.toContain('is-sidebar-collapsed')
		expect(main.attributes('style')).toContain('--sidebar-width: 280px')

		await wrapper!.find('.mobile-overlay').trigger('click')
		await flushPromises()
		expect(baseStore.menuActive).toBe(false)
		expect(main.classes()).not.toContain('is-menu-enabled')
		expect(main.classes()).toContain('is-sidebar-collapsed')
	})

	it('applies background and blurHash styles to app container', async () => {
		await mountContentAuth()

		mocks.background!.value = 'https://example.com/bg.jpg'
		mocks.blurHashUrl!.value = 'data:image/png;base64,AAA'
		await flushPromises()

		const container = wrapper!.find('.app-container')
		const bgLayer = wrapper!.find('.app-container-background')
		expect(container.classes()).toContain('has-background')
		expect(container.attributes('style')).toContain('data:image/png;base64,AAA')
		expect(bgLayer.classes()).toContain('is-visible')
		expect(bgLayer.attributes('style')).toContain('https://example.com/bg.jpg')
	})

	it('marks full-page ticket.detail route as full-bleed', async () => {
		await mountContentAuth('/tickets/42')

		const main = wrapper!.find('main#main-content')
		expect(main.classes()).toContain('is-full-bleed')
	})

	it('renders the ticket detail route as a dedicated page without modal or side peek', async () => {
		const {router} = await mountContentAuth('/')

		await router.push({name: 'ticket.detail', params: {id: 42}})
		await flushPromises()

		expect(wrapper!.find('.ticket-side-peek__panel').exists()).toBe(false)
		expect(wrapper!.find('.ticket-detail-view-modal').exists()).toBe(false)
		expect(wrapper!.find('.stub-view').exists()).toBe(true)
	})
})
