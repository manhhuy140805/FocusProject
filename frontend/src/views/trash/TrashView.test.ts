import {describe, it, expect, beforeEach, afterEach} from 'vitest'
import {mount, flushPromises, type VueWrapper} from '@vue/test-utils'
import {createI18n} from 'vue-i18n'
import {createRouter, createMemoryHistory} from 'vue-router'

import TrashView from '@/views/trash/TrashView.vue'
import en from '@/i18n/lang/en.json'

const StubView = {template: '<div class="tab-stub" />'}

const i18n = createI18n({
	legacy: false,
	locale: 'en',
	messages: {en},
})

let wrapper: VueWrapper | undefined

async function mountTrash(path = '/trash/tickets') {
	const router = createRouter({
		history: createMemoryHistory(),
		routes: [
			{
				path: '/trash',
				component: TrashView,
				children: [
					{path: '', name: 'trash', redirect: {name: 'trash.tickets'}},
					{path: 'archived', name: 'trash.archived', component: StubView},
					{path: 'tickets', name: 'trash.tickets', component: StubView},
					{path: 'projects', name: 'trash.projects', component: StubView},
				],
			},
		],
	})
	await router.push(path)
	await router.isReady()

	wrapper = mount({template: '<RouterView />'}, {
		global: {
			plugins: [i18n, router],
			stubs: {
				Icon: true,
			},
		},
	})
	await flushPromises()
	return {view: wrapper, router}
}

describe('TrashView', () => {
	beforeEach(() => {
		document.body.innerHTML = ''
	})

	afterEach(() => {
		wrapper?.unmount()
		wrapper = undefined
		document.body.innerHTML = ''
	})

	it('renders the three archive tabs and the shared actions slot', async () => {
		const {view} = await mountTrash()

		const tabs = view.findAll('.trash-tab')
		expect(tabs).toHaveLength(3)
		expect(tabs.map(tab => tab.text())).toEqual([
			'Archived projects',
			'Trashed tickets',
			'Trashed projects',
		])
		expect(view.find('#trash-actions').exists()).toBe(true)
	})

	it('marks the active tab and navigates between tabs', async () => {
		const {view, router} = await mountTrash()

		const ticketsTab = view.findAll('.trash-tab').find(tab => tab.text() === 'Trashed tickets')!
		expect(ticketsTab.classes()).toContain('is-active')
		expect(ticketsTab.attributes('aria-current')).toBe('page')

		await view.findAll('.trash-tab')[0].trigger('click')
		await flushPromises()
		expect(router.currentRoute.value.name).toBe('trash.archived')
	})

	it('renders the archives page heading and description', async () => {
		const {view} = await mountTrash()

		expect(view.find('h1').text()).toBe('Trash')
		expect(view.find('.trash-header__description').text()).toContain('Archived projects and deleted items')
	})
})
