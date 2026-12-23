import {enableAutoUnmount, flushPromises, mount} from '@vue/test-utils'
import {afterEach, beforeEach, describe, expect, it, vi} from 'vitest'
import {createMemoryHistory, createRouter} from 'vue-router'

const copy = vi.hoisted(() => vi.fn(async (_text: string) => {}))
vi.mock('@/composables/useCopyToClipboard', () => ({useCopyToClipboard: () => copy}))

const message = vi.hoisted(() => ({success: vi.fn(), error: vi.fn()}))
vi.mock('@/message', () => message)

const projects = vi.hoisted(() => ({} as Record<number, {id: number, title: string}>))
const getAncestors = vi.hoisted(() => vi.fn())
vi.mock('@/composables/useProjects', () => ({
	useProjects: () => ({projects, getAncestors}),
}))
vi.mock('@/helpers/getProjectTitle', () => ({
	getProjectTitle: (project: {title: string}) => project.title,
}))
vi.mock('vue-i18n', async importOriginal => ({
	...await importOriginal<typeof import('vue-i18n')>(),
	useI18n: () => ({t: (key: string) => key}),
}))

import TicketHeader from './TicketHeader.vue'
import type {Ticket as ITicket} from '@/client/generated'

enableAutoUnmount(afterEach)

const ticket: ITicket = {
	id: 42,
	index: 7,
	identifier: 'TEST',
	title: 'A ticket',
	description: '',
	done: false,
	is_favorite: false,
	project_id: 7,
}

const stubs = {
	BaseButton: {template: '<button><slot /></button>'},
	Heading: {
		props: ['ticket', 'canWrite'],
		template: '<div class="heading" :data-can-write="String(canWrite)"><span class="title ticket-id">{{ ticket.id }}</span></div>',
	},
	StatusControl: {
		props: ['ticket', 'canWrite'],
		template: '<div class="status-control" :data-can-write="String(canWrite)" />',
	},
	BucketSelect: {
		props: ['ticket', 'canWrite'],
		template: '<span class="bucket-select" :data-can-write="String(canWrite)" />',
	},
	ChecklistSummary: {template: '<span class="checklist-summary" />'},
	Dropdown: {
		template: '<div class="dropdown"><slot name="trigger" :toggleOpen="() => {}" :open="false" /><slot :close="() => {}" /></div>',
	},
	DropdownItem: {
		emits: ['click'],
		template: '<button class="dropdown-item" @click="$emit(\'click\')"><slot /></button>',
	},
	Icon: true,
}

const directives = {
	tooltip: () => {},
	shortcut: () => {},
	cy: (el: HTMLElement, binding: {value: string}) => el.setAttribute('data-cy', binding.value),
}

async function mountHeader(overrides: Record<string, unknown> = {}) {
	const router = createRouter({
		history: createMemoryHistory(),
		routes: [
			{path: '/', component: {render: () => null}},
			{path: '/tickets/:id', name: 'ticket.detail', component: {render: () => null}}, {path: '/projects/:projectId(\\d+)/tickets/:index(\\d+)', name: 'ticket.detail.project', component: {render: () => null}}, {path: '/tickets/:project/:index', name: 'ticket.detail.byIndex', component: {render: () => null}},
			{path: '/projects/:projectId', name: 'project.index', component: {render: () => null}},
		],
	})
	await router.push('/')

	return mount(TicketHeader, {
		props: {
			ticket: {...ticket, ...(overrides.ticket as Record<string, unknown> ?? {})},
			canWrite: true,
			timeTrackingEnabled: true,
			...(overrides.props as Record<string, unknown> ?? {}),
		},
		global: {
			plugins: [router],
			stubs,
			directives,
			mocks: {$t: (key: string) => key},
		},
	})
}

describe('TicketHeader', () => {
	beforeEach(() => {
		copy.mockClear()
		message.success.mockClear()
		projects[5] = {id: 5, title: 'Parent'}
		projects[7] = {id: 7, title: 'Child'}
		getAncestors.mockReturnValue([projects[5], projects[7]])
	})

	it('renders back navigation, breadcrumbs, title, copy link, and quick actions', async () => {
		const wrapper = await mountHeader()

		expect(wrapper.find('.back-button').exists()).toBe(true)
		expect(wrapper.find('nav.subtitle').text()).toContain('Parent')
		expect(wrapper.find('nav.subtitle').text()).toContain('Child')
		expect(wrapper.find('.bucket-select').attributes('data-can-write')).toBe('true')
		expect(wrapper.find('.heading').attributes('data-can-write')).toBe('true')
		expect(wrapper.find('[data-cy="ticketDetail.copyLink"]').exists()).toBe(true)
		expect(wrapper.find('.status-control').exists()).toBe(true)
		expect(wrapper.find('.favorite-button').exists()).toBe(true)
		expect(wrapper.find('.ticket-actions-menu').exists()).toBe(true)
		expect(wrapper.find('[data-cy="ticketDetail.moreActions"]').exists()).toBe(true)
		expect(wrapper.find('[data-cy="ticketTrackTimeAction"]').exists()).toBe(true)
		expect(wrapper.find('.checklist-summary').exists()).toBe(true)
	})

	it('copies the canonical ticket URL and confirms it', async () => {
		const wrapper = await mountHeader()

		await wrapper.find('[data-cy="ticketDetail.copyLink"]').trigger('click')
		await flushPromises()

		expect(copy).toHaveBeenCalledOnce()
		// The canonical link uses the project-scoped ticket number.
		expect(copy.mock.calls[0]![0]).toBe(new URL('/projects/7/tickets/7', window.location.origin).href)
		expect(message.success).toHaveBeenCalledWith({message: 'ticket.detail.linkCopied'})
	})

	it('emits navigation and primary quick actions', async () => {
		const wrapper = await mountHeader()

		await wrapper.find('.back-button').trigger('click')
		await wrapper.find('.favorite-button').trigger('click')

		expect(wrapper.emitted('back')).toHaveLength(1)
		expect(wrapper.emitted('toggleFavorite')).toHaveLength(1)
	})

	it('hides write controls when canWrite is false without hiding navigation', async () => {
		const wrapper = await mountHeader({props: {canWrite: false}})

		expect(wrapper.find('.status-control').attributes('data-can-write')).toBe('false')
		expect(wrapper.find('.favorite-button').exists()).toBe(false)
		expect(wrapper.find('.ticket-actions-menu').exists()).toBe(false)
		expect(wrapper.find('.heading').attributes('data-can-write')).toBe('false')
		expect(wrapper.find('.bucket-select').attributes('data-can-write')).toBe('false')
		expect(wrapper.find('.back-button').exists()).toBe(true)
		expect(wrapper.find('[data-cy="ticketDetail.copyLink"]').exists()).toBe(true)
	})

	it('emits every more-actions command', async () => {
		const wrapper = await mountHeader()
		const clickItem = async (label: string) => {
			const item = wrapper.findAll('.dropdown-item').find(candidate => candidate.text() === label)
			expect(item, `missing dropdown item ${label}`).toBeDefined()
			await item!.trigger('click')
		}

		await clickItem('ticket.detail.actions.attachments')
		await clickItem('ticket.detail.actions.relatedTickets')
		await clickItem('ticket.detail.actions.timeTracking')
		await clickItem('ticket.detail.actions.moveProject')
		await clickItem('ticket.detail.actions.duplicate')
		await clickItem('ticket.detail.actions.delete')

		expect(wrapper.emitted('openAttachments')).toHaveLength(1)
		expect(wrapper.emitted('openRelatedTickets')).toHaveLength(1)
		expect(wrapper.emitted('openTimeTracking')).toHaveLength(1)
		expect(wrapper.emitted('openMoveProject')).toHaveLength(1)
		expect(wrapper.emitted('duplicate')).toHaveLength(1)
		expect(wrapper.emitted('delete')).toHaveLength(1)
	})

	it('hides the time tracking action when the feature is disabled', async () => {
		const wrapper = await mountHeader({props: {timeTrackingEnabled: false}})

		expect(wrapper.find('[data-cy="ticketTrackTimeAction"]').exists()).toBe(false)
	})

	it('renders the OpenProject title block, meta line and parent breadcrumb', async () => {
		const wrapper = await mountHeader({
			ticket: {
				created: '2024-01-01T10:00:00Z',
				created_by: {id: 3, username: 'alice', name: 'Alice'},
				related_tickets: {parentticket: [{id: 9, title: 'E7-T1 — Responsive Pass (Desktop → Mobile)', project_id: 7}]},
			},
		})

		expect(wrapper.find('.ticket-header__breadcrumb').exists()).toBe(true)
		// The parent ticket shows only its ticket code; the full title stays on the tooltip.
		expect(wrapper.find('.ticket-header__parent').text()).toBe('E7-T1')
		expect(wrapper.find('nav.subtitle').text()).not.toContain('Responsive Pass')
		expect(wrapper.find('.ticket-title-block').exists()).toBe(true)
		expect(wrapper.find('.ticket-title-block .heading').exists()).toBe(true)
		// The ticket code lives once, in the title line — not in the meta row.
		expect(wrapper.find('.ticket-meta').text()).not.toContain('TEST')
		expect(wrapper.find('.ticket-meta').text()).toContain('ticket.detail.created')
		expect(wrapper.find('.ticket-header__actions [data-cy="ticketDetail.copyLink"]').exists()).toBe(true)
	})
})
