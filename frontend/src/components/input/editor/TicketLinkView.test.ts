import {describe, it, expect, beforeEach, vi} from 'vitest'
import {mount} from '@vue/test-utils'

const push = vi.fn()
vi.mock('vue-router', async (importOriginal) => ({
	...await importOriginal<typeof import('vue-router')>(),
	useRouter: () => ({push}),
	useRoute: () => ({fullPath: '/projects/1/2'}),
}))

import TicketLinkView from './TicketLinkView.vue'

const HREF = 'http://localhost:3000/tickets/5'

function mountView(isEditable: boolean) {
	return mount(TicketLinkView, {
		props: {
			node: {attrs: {href: HREF}},
			editor: {isEditable},
			decorations: [],
			selected: false,
			extension: {},
			getPos: () => 0,
			updateAttributes: () => {},
			deleteNode: () => {},
			view: {},
			innerDecorations: {},
			HTMLAttributes: {},
		} as never,
		global: {
			stubs: {
				NodeViewWrapper: {template: '<span><slot /></span>'},
				TicketLinkPill: {
					template: '<a @click="$emit(\'open\', {id: 5})" />',
					emits: ['open'],
				},
			},
		},
	})
}

describe('TicketLinkView', () => {
	beforeEach(() => {
		push.mockReset()
	})

	it('opens the ticket detail page when not editable', async () => {
		const wrapper = mountView(false)

		await wrapper.find('a').trigger('click')

		expect(push).toHaveBeenCalledWith({
			name: 'ticket.detail',
			params: {id: 5},
		})
	})

	it('does not navigate while the editor is editable', async () => {
		const wrapper = mountView(true)

		await wrapper.find('a').trigger('click')

		expect(push).not.toHaveBeenCalled()
	})
})
