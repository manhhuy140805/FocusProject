import {describe, it, expect, beforeEach, afterEach, vi} from 'vitest'
import {defineComponent, h} from 'vue'
import {mount, flushPromises, type VueWrapper} from '@vue/test-utils'
import {setActivePinia, createPinia} from 'pinia'
import {createI18n} from 'vue-i18n'
import {createRouter, createMemoryHistory, type Router} from 'vue-router'
import {VueQueryPlugin, QueryClient} from '@tanstack/vue-query'

import QuickActions from '@/components/quick-actions/QuickActions.vue'
import {useBaseStore} from '@/stores/base'
import {normalizeProject, type ProjectResponse} from '@/client/queries/projects'
import en from '@/i18n/lang/en.json'
import type {QuickAddPrefill} from '@/helpers/quickAddPrefill'

const sdk = vi.hoisted(() => ({
	teamsList: vi.fn(async () => ({data: {items: []}})),
	ticketsList: vi.fn(async () => ({data: {items: []}})),
	ticketsReadByIndex: vi.fn(async () => ({data: {}})),
	labelsList: vi.fn(async () => ({data: {items: [], total_pages: 1}})),
	projectsList: vi.fn(async () => ({data: {items: [], total_pages: 1}})),
	projectsRead: vi.fn(async () => ({data: {id: 1, title: 'Test'}})),
}))

vi.mock('@/client/generated', () => sdk)

const colorScheme = vi.hoisted(() => ({value: 'light'}))
const setColorScheme = vi.hoisted(() => vi.fn(async () => {}))

vi.mock('@/composables/useColorScheme', () => ({
	useColorScheme: () => ({store: colorScheme, setColorScheme}),
}))

const i18n = createI18n({legacy: false, locale: 'en', messages: {en}})

const StubView = {template: '<div />'}

interface MountOptions {
	quickAddMode?: boolean
}

async function mountQuickActions(
	project: ProjectResponse | null,
	prefill: QuickAddPrefill | null = null,
	options: MountOptions = {},
): Promise<{wrapper: VueWrapper, errors: unknown[], router: Router}> {
	const errors: unknown[] = []
	const router = createRouter({
		history: createMemoryHistory(),
		routes: [
			{path: '/', name: 'home', component: StubView},
			{path: '/upcoming', name: 'tickets.range', component: StubView},
			{path: '/projects', name: 'projects.index', component: StubView},
			{path: '/settings', name: 'user.settings', component: StubView},
			{path: '/admin', name: 'admin.overview', component: StubView},
		],
	})
	await router.push('/')
	await router.isReady()

	window.history.replaceState({}, '', options.quickAddMode ? '/?mode=quick-add' : '/')

	// The stores can only be created from within a component setup because the
	// base store itself calls useI18n().
	const Host = defineComponent({
		setup() {
			const baseStore = useBaseStore()
			baseStore.setCurrentProject(project)
			baseStore.setQuickActionsActive(true, prefill)
			return () => h(QuickActions)
		},
	})

	const wrapper = mount(Host, {
		global: {
			plugins: [i18n, router, [VueQueryPlugin, {queryClient: new QueryClient()}]],
			stubs: {
				Modal: {template: '<div><slot /></div>'},
				QuickAddMagic: true,
				Icon: true,
				XLabel: true,
				SingleTicketInlineReadonly: true,
			},
			directives: {focus: {}},
			config: {
				errorHandler(err: unknown) {
					errors.push(err)
				},
			},
		},
		attachTo: document.body,
	})
	await flushPromises()
	return {wrapper, errors, router}
}

function commandButton(wrapper: VueWrapper, label: string) {
	const button = wrapper.findAll('.result-item-button').find(item => item.text().includes(label))
	if (!button) {
		throw new Error(`Command "${label}" not found`)
	}
	return button
}

describe('QuickActions', () => {
	beforeEach(() => {
		setActivePinia(createPinia())
		vi.clearAllMocks()
		colorScheme.value = 'light'
		window.history.replaceState({}, '', '/')
		vi.stubGlobal('ResizeObserver', class {
			observe() {}
			unobserve() {}
			disconnect() {}
		})
	})

	afterEach(() => {
		document.body.innerHTML = ''
		vi.unstubAllGlobals()
	})

	it('opens without a current project', async () => {
		const {wrapper, errors} = await mountQuickActions(null)

		expect(errors).toEqual([])
		expect(wrapper.find('.quick-actions').exists()).toBe(true)
	})

	it('opens with a current project', async () => {
		const {wrapper, errors} = await mountQuickActions(normalizeProject({id: 1, title: 'Test'}))

		expect(errors).toEqual([])
		expect(wrapper.find('.quick-actions').exists()).toBe(true)
	})

	it('prevents the Escape keydown default so closing does not leave fullscreen', async () => {
		const {wrapper, errors} = await mountQuickActions(null)

		const event = new KeyboardEvent('keydown', {key: 'Escape', bubbles: true, cancelable: true})
		wrapper.get('input.input').element.dispatchEvent(event)
		await flushPromises()

		expect(errors).toEqual([])
		expect(event.defaultPrevented).toBe(true)
		expect(useBaseStore().quickActionsActive).toBe(false)
	})

	it('opens the new ticket command with a prefill', async () => {
		const {wrapper, errors} = await mountQuickActions(null, {title: 'Page', url: 'https://example.com', description: ''})

		expect(errors).toEqual([])
		expect((wrapper.get('input.input').element as HTMLInputElement).value).toBe('"Page"')
		expect(wrapper.get('.prefill-description').text()).toContain('https://example.com')
	})

	it('hands the new ticket command to the create modal', async () => {
		const {wrapper, errors} = await mountQuickActions(null)

		await commandButton(wrapper, 'New ticket').trigger('click')
		await flushPromises()

		const input = wrapper.get('input.input')
		await input.setValue('Plan the sprint')
		await input.trigger('keydown', {key: 'Enter'})
		await flushPromises()

		const baseStore = useBaseStore()
		expect(errors).toEqual([])
		expect(baseStore.quickActionsActive).toBe(false)
		expect(baseStore.createTicketActive).toBe(true)
		expect(baseStore.createTicketPrefill?.title).toBe('Plan the sprint')
	})

	it('renders the command menu with filter chips, navigation and theme commands', async () => {
		const {wrapper, errors} = await mountQuickActions(null)

		expect(errors).toEqual([])
		expect(wrapper.find('.filter-chips').exists()).toBe(true)
		expect(wrapper.findAll('.filter-chip').map(chip => chip.text())).toEqual(['All', 'Tickets', 'Projects', 'Teams'])

		const text = wrapper.text()
		expect(text).toContain('Navigate: Dashboard')
		expect(text).toContain('Navigate: Upcoming')
		expect(text).toContain('Navigate: All Projects')
		expect(text).toContain('Navigate: Settings')
		expect(text).toContain('Theme: Dark')
		expect(text).toContain('Theme: Light')
		expect(text).toContain('Theme: Auto')
		expect(text).not.toContain('Navigate: Admin')
		expect(wrapper.find('.shortcut-hints').exists()).toBe(true)
	})

	it('navigates when a navigation command is selected', async () => {
		const {wrapper, errors, router} = await mountQuickActions(null)

		await commandButton(wrapper, 'Navigate: Upcoming').trigger('click')
		await flushPromises()

		expect(errors).toEqual([])
		expect(router.currentRoute.value.name).toBe('tickets.range')
		expect(useBaseStore().quickActionsActive).toBe(false)
	})

	it('switches the color scheme when a theme command is selected', async () => {
		const {wrapper, errors} = await mountQuickActions(null)

		await commandButton(wrapper, 'Theme: Dark').trigger('click')
		await flushPromises()

		expect(errors).toEqual([])
		expect(setColorScheme).toHaveBeenCalledWith('dark')
		expect(useBaseStore().quickActionsActive).toBe(false)
	})

	it('filters results with the segmented chips', async () => {
		const {wrapper, errors} = await mountQuickActions(null)

		const ticketsChip = wrapper.findAll('.filter-chip').find(chip => chip.text() === 'Tickets')!
		await ticketsChip.trigger('click')

		expect(errors).toEqual([])
		expect(ticketsChip.attributes('aria-pressed')).toBe('true')
		expect(wrapper.text()).not.toContain('Navigate: Dashboard')
	})

	it('moves through results with the arrow keys and activates the selection with Enter', async () => {
		const {wrapper, errors} = await mountQuickActions(null)

		const input = wrapper.get('input.input')
		await input.trigger('keydown', {key: 'ArrowDown'})
		await flushPromises()

		const buttons = wrapper.findAll('.result-item-button')
		expect(errors).toEqual([])
		expect(document.activeElement).toBe(buttons[0].element)

		await buttons[0].trigger('keydown', {key: 'ArrowDown'})
		expect(document.activeElement).toBe(buttons[1].element)

		await buttons[1].trigger('keydown', {key: 'ArrowUp'})
		expect(document.activeElement).toBe(buttons[0].element)

		await buttons[0].trigger('keyup', {key: 'Enter'})
		await flushPromises()

		expect(wrapper.get('.active-cmd').text()).toContain('New ticket')
	})

	it('returns focus to the search input when Escape is pressed on a result', async () => {
		const {wrapper, errors} = await mountQuickActions(null)

		await wrapper.get('input.input').trigger('keydown', {key: 'ArrowDown'})
		await flushPromises()

		const firstResult = wrapper.findAll('.result-item-button')[0]
		await firstResult.trigger('keydown', {key: 'Escape'})
		await flushPromises()

		expect(errors).toEqual([])
		expect(document.activeElement).toBe(wrapper.get('input.input').element)
	})

	it('groups the command palette into Create, Navigate and Appearance sections', async () => {
		const {wrapper, errors} = await mountQuickActions(null)

		expect(errors).toEqual([])
		expect(wrapper.findAll('.command-group-title').map(title => title.text())).toEqual([
			i18n.global.t('quickActions.groups.create'),
			i18n.global.t('quickActions.groups.navigate'),
			i18n.global.t('quickActions.groups.appearance'),
		])
	})

	it('shows a search summary once a query is typed', async () => {
		const {wrapper, errors} = await mountQuickActions(null)

		expect(wrapper.find('.search-summary').exists()).toBe(false)
		await wrapper.get('input.input').setValue('compact')
		await flushPromises()

		expect(errors).toEqual([])
		expect(wrapper.get('.search-summary').text()).toContain('compact')
	})

	it('hides navigation, theme, chips and shortcut hints in Electron quick-add mode', async () => {
		const {wrapper, errors} = await mountQuickActions(null, null, {quickAddMode: true})

		const input = wrapper.get('input.input')
		await input.trigger('keyup', {key: 'Backspace'})
		await flushPromises()

		expect(errors).toEqual([])
		expect(wrapper.find('.filter-chips').exists()).toBe(false)
		expect(wrapper.find('.shortcut-hints').exists()).toBe(false)
		expect(wrapper.text()).not.toContain('Navigate: Dashboard')
		expect(wrapper.text()).not.toContain('Theme: Dark')
		expect(wrapper.text()).toContain('New ticket')
	})

	it('resolves a ticket-code query to its ticket', async () => {
		sdk.ticketsReadByIndex.mockImplementation(async () => ({
			data: {id: 126, title: 'Fix login redirect', project_id: 3, index: 126, identifier: 'CNF-126', done: false},
		}))
		const {wrapper, errors} = await mountQuickActions(null)

		await wrapper.get('input.input').setValue('CNF-126')
		await flushPromises()

		expect(sdk.ticketsReadByIndex).toHaveBeenCalledWith({path: {project: 'CNF', index: 126}})
		const ticketRows = wrapper.findAllComponents({name: 'SingleTicketInlineReadonly'})
		expect(ticketRows.some(row => (row.props('ticket') as {title?: string} | undefined)?.title === 'Fix login redirect')).toBe(true)
		expect(errors).toEqual([])
	})

	it('does not resolve a plain-text query through the by-index endpoint', async () => {
		const {wrapper, errors} = await mountQuickActions(null)

		await wrapper.get('input.input').setValue('just some words')
		await flushPromises()

		expect(sdk.ticketsReadByIndex).not.toHaveBeenCalled()
		expect(errors).toEqual([])
	})
})
