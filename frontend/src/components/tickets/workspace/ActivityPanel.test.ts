import {beforeEach, describe, expect, it, vi} from 'vitest'
import {createPinia, setActivePinia, type Pinia} from 'pinia'
import {createI18n} from 'vue-i18n'
import {mount} from '@vue/test-utils'

import en from '@/i18n/lang/en.json'
import type {Ticket as ITicket} from '@/client/generated'
import {useConfigStore} from '@/stores/config'
import ActivityPanel from './ActivityPanel.vue'

const attachmentsOpenFilePicker = vi.fn()
const relatedFormClicks = vi.fn()

const CommentsStub = {
	name: 'Comments',
	props: ['ticketId', 'projectId', 'canWrite'],
	template: '<div class="comments-stub">comments</div>',
}

const AttachmentsStub = {
	name: 'Attachments',
	props: ['ticket', 'editEnabled'],
	template: '<div class="attachments-stub">attachments</div>',
	methods: {openFilePicker: attachmentsOpenFilePicker},
}

const RelatedTicketsStub = {
	name: 'RelatedTickets',
	props: ['ticketId', 'initialRelatedTickets', 'projectId', 'editEnabled', 'mode', 'showNoRelationsNotice'],
	data: () => ({formOpen: false}),
	template: '<div class="related-tickets-stub"><button id="showRelatedTicketsFormButton" type="button" @click="clickForm(); formOpen = true">add</button><div v-if="formOpen" class="ticket-relation-search-field"><input></div></div>',
	methods: {clickForm: relatedFormClicks},
}

const RouterLinkStub = {
	props: ['to'],
	template: '<a class="router-link-stub" :data-to="JSON.stringify(to)"><slot /></a>',
}

const i18n = createI18n({
	legacy: false,
	locale: 'en',
	messages: {en},
})

function makeTicket(overrides: Record<string, unknown> = {}) {
	return {
		id: 7,
		title: 'Ship the activity panel',
		project_id: 3,
		created: '2024-01-01T10:00:00Z',
		updated: '2024-01-02T11:00:00Z',
		done: true,
		done_at: '2024-01-03T12:00:00Z',
		created_by: {
			id: 1,
			username: 'alice',
			name: 'Alice',
		},
		attachments: [{id: 1}, {id: 2}],
		related_tickets: {
			subticket: [{id: 10}],
			blocking: [{id: 11}],
			related: [{id: 12}],
		},
		max_permission: 2,
		...overrides,
	} as unknown as ITicket
}

let pinia: Pinia

beforeEach(() => {
	pinia = createPinia()
	setActivePinia(pinia)
	attachmentsOpenFilePicker.mockClear()
	relatedFormClicks.mockClear()
})

function mountPanel(
	ticket: ITicket = makeTicket(),
	{comments = true, attachments = true}: {comments?: boolean, attachments?: boolean} = {},
	{attachTo}: {attachTo?: HTMLElement} = {},
) {
	const configStore = useConfigStore()
	configStore.ticket_comments_enabled = comments
	configStore.ticket_attachments_enabled = attachments

	return mount(ActivityPanel, {
		props: {
			ticket,
			canWrite: true,
		},
		attachTo,
		global: {
			plugins: [pinia, i18n],
			stubs: {
				Icon: true,
				Comments: CommentsStub,
				Attachments: AttachmentsStub,
				RelatedTickets: RelatedTicketsStub,
				RouterLink: RouterLinkStub,
			},
		},
	})
}

describe('ActivityPanel', () => {
	it('renders real lifecycle milestones and comments on the Activity tab by default', () => {
		const wrapper = mountPanel()

		expect(wrapper.find('#activity-tab-activity').attributes('aria-selected')).toBe('true')
		expect(wrapper.find('.comments-stub').exists()).toBe(true)
		expect(wrapper.text()).toContain('Created')
		expect(wrapper.text()).toContain('Alice')
		expect(wrapper.text()).toContain('Updated')
		expect(wrapper.text()).toContain('Done')
		expect(wrapper.find('time[datetime="2024-01-01T10:00:00.000Z"]').exists()).toBe(true)
		expect(wrapper.find('time[datetime="2024-01-02T11:00:00.000Z"]').exists()).toBe(true)
		expect(wrapper.find('time[datetime="2024-01-03T12:00:00.000Z"]').exists()).toBe(true)
		expect(wrapper.text()).toContain('Detailed field-change history is not provided by this FocusProject server.')
	})

	it('switches between Files, Relations and AI Agent tabs', async () => {
		const ticket = makeTicket()
		const wrapper = mountPanel(ticket)

		expect((wrapper.find('#activity-panel-files').element as HTMLElement).style.display).toBe('none')

		await wrapper.find('#activity-tab-files').trigger('click')
		expect((wrapper.find('#activity-panel-files').element as HTMLElement).style.display).not.toBe('none')
		expect(wrapper.find('#activity-tab-files').text()).toContain('2')

		await wrapper.find('#activity-tab-relations').trigger('click')
		expect((wrapper.find('#activity-panel-relations').element as HTMLElement).style.display).not.toBe('none')
		// The badge counts subtickets too, they render in the relations tab.
		expect(wrapper.find('#activity-tab-relations').text()).toContain('3')
		const relatedTickets = wrapper.findComponent({name: 'RelatedTickets'})
		expect(relatedTickets.props('mode')).toBe('relations')
		expect(relatedTickets.props('initialRelatedTickets')).toEqual(ticket.related_tickets)

		await wrapper.find('#activity-tab-ai-agent').trigger('click')
		expect(wrapper.find('.ui-empty-state__title').text()).toContain('AI Agent integration is not available')
		expect(wrapper.text()).toContain('does not provide a native AI Agent execution API')
		expect(wrapper.text()).toContain('this FocusProject server')
		expect(wrapper.text()).not.toContain('Vikunja')
		expect(wrapper.find('.router-link-stub').attributes('data-to')).toContain('user.settings.mcp')
		expect(wrapper.find('[data-agent-run]').exists()).toBe(false)
	})

	it('honors the comments and attachments feature gates', () => {
		const wrapper = mountPanel(makeTicket(), {comments: false, attachments: false})

		expect(wrapper.find('.comments-stub').exists()).toBe(false)
		expect(wrapper.find('.attachments-stub').exists()).toBe(false)
		expect(wrapper.find('#activity-tab-files').exists()).toBe(false)
		expect(wrapper.find('#activity-tab-activity').exists()).toBe(true)
		expect(wrapper.text()).toContain('Created')
	})

	it('opens the Files picker and Relations form through its exposed methods', async () => {
		const wrapper = mountPanel()

		await (wrapper.vm as unknown as {openFiles: () => Promise<void>}).openFiles()
		expect(attachmentsOpenFilePicker).toHaveBeenCalledOnce()
		expect(wrapper.find('#activity-tab-files').attributes('aria-selected')).toBe('true')

		await (wrapper.vm as unknown as {openRelations: () => Promise<void>}).openRelations()
		expect(relatedFormClicks).toHaveBeenCalledOnce()
		expect(wrapper.find('#activity-tab-relations').attributes('aria-selected')).toBe('true')
	})


	it('never fabricates property history rows', () => {
		const wrapper = mountPanel()
		const text = wrapper.text()

		expect(text).not.toContain('state changed')
		expect(text).not.toContain('assignee changed')
		expect(text).not.toContain('added to the cycle')
	})

	it('does not show a Done event for an unfinished ticket with a zero-value done_at', () => {
		const wrapper = mountPanel(makeTicket({done: false, done_at: '0001-01-01T00:00:00Z'}))
		const labels = wrapper.findAll('.activity-feed__text').map(node => node.text())

		expect(labels.some(label => label === 'Done')).toBe(false)
		expect(labels).toContain('Updated')
	})

	it('hides the comments when they are disabled', () => {
		const wrapper = mountPanel(makeTicket(), {comments: false})

		expect(wrapper.find('.activity-subtabs').exists()).toBe(false)
		expect(wrapper.find('.comments-stub').exists()).toBe(false)
	})

	it('shows the timeline and comments without a filter toolbar', () => {
		const wrapper = mountPanel(makeTicket({is_unread: true}))

		expect(wrapper.find('.activity-timeline').exists()).toBe(true)
		// The view filter and sort control are gone: the timeline shows
		// everything and the comment list keeps its own sort control.
		expect(wrapper.find('.activity-toolbar').exists()).toBe(false)
		expect(wrapper.find('.activity-feed-wrap').exists()).toBe(true)
		expect(wrapper.findComponent({name: 'Comments'}).exists()).toBe(true)
		expect(wrapper.findAll('.activity-feed__unread').length).toBeGreaterThan(0)
	})

	it('moves focus into the relation search when the form opens from another tab', async () => {
		const host = document.createElement('div')
		document.body.append(host)
		const wrapper = mountPanel(makeTicket(), {}, {attachTo: host})

		await (wrapper.vm as unknown as {openRelations: () => Promise<void>}).openRelations()

		expect(document.activeElement).toBe(wrapper.find('.ticket-relation-search-field input').element)
		wrapper.unmount()
		host.remove()
	})
})
