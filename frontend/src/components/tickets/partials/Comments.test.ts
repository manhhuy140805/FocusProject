import {beforeEach, describe, expect, it, vi} from 'vitest'
import {createPinia, setActivePinia} from 'pinia'
import {createI18n} from 'vue-i18n'
import {flushPromises, mount} from '@vue/test-utils'
import {QueryClient, VueQueryPlugin} from '@tanstack/vue-query'
import {defineComponent} from 'vue'

import en from '@/i18n/lang/en.json'
import {useConfigStore} from '@/stores/config'
import Comments from './Comments.vue'
import type {CommentResponse} from '@/client/queries/comments'

const commentsApi = vi.hoisted(() => ({
	list: vi.fn(),
	create: vi.fn(),
	update: vi.fn(),
	remove: vi.fn(),
}))

vi.mock('@/client/queries/comments', () => ({
	commentsQuery: (ticketId: number, order: string, page: number) => ({
		queryKey: ['comments', ticketId, order, page],
		queryFn: async () => {
			const response = await commentsApi.list({ticketId, order, page}) as {
				data: {items: unknown[], total_pages?: number},
			}
			return {
				items: response.data.items,
				total_pages: response.data.total_pages ?? 0,
				page,
				per_page: 50,
				total: response.data.items.length,
			}
		},
		enabled: ticketId > 0,
	}),
	useCreateCommentMutation: () => ({mutateAsync: commentsApi.create, isPending: {value: false}}),
	useUpdateCommentMutation: () => ({mutateAsync: commentsApi.update, isPending: {value: false}}),
	useDeleteCommentMutation: () => ({mutateAsync: commentsApi.remove, isPending: {value: false}}),
}))

vi.mock('@/client/queries/account', () => ({
	useUpdateFrontendSettingsMutation: () => ({mutateAsync: vi.fn()}),
}))

vi.mock('@/client/queries/attachments', () => ({
	useUploadAttachmentsMutation: () => () => ({mutateAsync: vi.fn()}),
}))

vi.mock('@/helpers/attachments', () => ({
	generateAttachmentUrl: (ticketId: number, attachmentId: number) => `/tickets/${ticketId}/attachments/${attachmentId}`,
}))

vi.mock('@/composables/useDelayedLoading', () => ({
	useDelayedLoading: (source: unknown) => source,
}))

vi.mock('@/helpers/time/formatDate', () => ({
	formatDateLong: (date: string) => `long:${date}`,
	formatDisplayDate: (date: string) => `display:${date}`,
	formatDateSince: (date: string) => `since:${date}`,
	formatISO: (date: string) => date,
}))

vi.mock('@/stores/auth', () => ({
	useAuthStore: () => ({
		info: {id: 1, username: 'alice', name: 'Alice'},
		session: null,
		isLinkShareAuth: false,
		settings: {frontend_settings: {comment_sort_order: 'asc'}},
	}),
}))

vi.mock('@/components/input/AsyncEditor', async () => {
	const {defineComponent, h} = await import('vue')
	return {
		default: defineComponent({
			name: 'Editor',
			props: {
				modelValue: {type: String, default: ''},
				isEditEnabled: {type: Boolean, default: false},
				bottomActions: {type: Array, default: () => []},
				showSave: {type: Boolean, default: false},
				enableDiscardShortcut: {type: Boolean, default: false},
				enableMentions: {type: Boolean, default: false},
				projectId: {type: Number, default: 0},
				initialMode: {type: String, default: 'edit'},
				uploadCallback: {type: Function, default: undefined},
				uploadEnabled: {type: Boolean, default: false},
				placeholder: {type: String, default: ''},
				storageKey: {type: String, default: ''},
			},
			emits: ['update:modelValue', 'save'],
			setup(props) {
				return () => h('div', {class: ['editor-stub', props.isEditEnabled ? 'is-editable' : 'is-readonly']}, props.modelValue)
			},
		}),
	}
})

vi.mock('@/components/input/Reactions.vue', async () => {
	const {defineComponent, h} = await import('vue')
	return {
		default: defineComponent({
			name: 'Reactions',
			props: ['modelValue', 'entityKind', 'entityId', 'ticketId', 'disabled'],
			setup() {
				return () => h('div', {class: 'reactions-stub'})
			},
		}),
	}
})

const i18n = createI18n({legacy: false, locale: 'en', messages: {en}})

const comment = {
	id: 11,
	comment: '<p>Looks good to me</p>',
	author: {id: 2, username: 'bob', name: 'Bob'},
	created: '2026-12-01T10:00:00Z',
	updated: '2026-12-01T10:00:00Z',
	reactions: {},
} as unknown as CommentResponse

const UserAvatar = defineComponent({
	name: 'UserAvatar',
	props: ['user', 'size'],
	template: '<span class="avatar-stub" />',
})

const BaseButton = defineComponent({
	name: 'BaseButton',
	emits: ['click'],
	template: '<button class="base-button-stub" type="button" @click="$emit(\'click\')"><slot /></button>',
})

const XButton = defineComponent({
	name: 'XButton',
	props: ['loading', 'ariaDisabled'],
	emits: ['click'],
	template: '<button class="x-button-stub" type="button" @click="$emit(\'click\')"><slot /></button>',
})

const PaginationEmit = defineComponent({
	name: 'PaginationEmit',
	props: ['totalPages', 'currentPage'],
	emits: ['pageChanged'],
	template: '<nav class="pagination-stub" />',
})

function mountComments(props: Record<string, unknown> = {}) {
	const pinia = createPinia()
	setActivePinia(pinia)
	useConfigStore().ticket_comments_enabled = true

	const queryClient = new QueryClient({
		defaultOptions: {queries: {retry: false, staleTime: Infinity}},
	})

	return mount(Comments, {
		props: {
			ticketId: 5,
			projectId: 2,
			canWrite: true,
			...props,
		},
		global: {
			plugins: [pinia, i18n, [VueQueryPlugin, {queryClient}]],
			stubs: {
				Icon: true,
				UserAvatar,
				BaseButton,
				XButton,
				PaginationEmit,
				CustomTransition: {template: '<span><slot /></span>'},
				Modal: {template: '<div class="modal-stub"><slot name="header" /><slot name="text" /></div>'},
			},
		},
	})
}

beforeEach(() => {
	vi.clearAllMocks()
	// vue-i18n compiles JIT messages lazily; warm the new collaboration keys
	// before mount so the first render resolves them (the build precompiles them).
	i18n.global.t('ticket.comment.empty')
	i18n.global.t('ticket.comment.none')
	i18n.global.t('ticket.comment.loadError')
	i18n.global.t('ticket.comment.retry')
	i18n.global.t('ticket.comment.commented')
	commentsApi.list.mockResolvedValue({data: {items: [comment], total_pages: 1}})
})

describe('Comments', () => {
	it('renders each comment as a card with author, relative time, permalink and reactions', async () => {
		const wrapper = mountComments()
		await flushPromises()

		const card = wrapper.find('.comment-card')
		expect(card.exists()).toBe(true)
		expect(card.text()).toContain('Bob')
		expect(card.text()).toContain('commented')
		expect(card.find('.comment-time').text()).toBe('since:2026-12-01T10:00:00Z')
		expect(card.find('.comment-permalink').exists()).toBe(true)
		expect(card.find('.reactions-stub').exists()).toBe(true)
		expect(card.find('.editor-stub').exists()).toBe(true)
	})

	it('shows an honest empty state instead of an empty thread', async () => {
		commentsApi.list.mockResolvedValue({data: {items: [], total_pages: 0}})

		const wrapper = mountComments()
		await flushPromises()

		expect(wrapper.find('.comment-card').exists()).toBe(false)
		expect(i18n.global.te('ticket.comment.empty')).toBe(true)
		expect(wrapper.find('.comments-empty').text()).toContain('No comments yet')
	})

	it('shows a load error with a retry that refetches', async () => {
		commentsApi.list
			.mockRejectedValueOnce(new Error('network down'))
			.mockResolvedValue({data: {items: [comment], total_pages: 1}})

		const wrapper = mountComments()
		await flushPromises()

		expect(wrapper.find('.comments-error').text()).toContain('could not be loaded')
		expect(commentsApi.list).toHaveBeenCalledTimes(1)

		await wrapper.find('.comments-retry').trigger('click')
		await flushPromises()

		expect(commentsApi.list).toHaveBeenCalledTimes(2)
		expect(wrapper.find('.comment-card').exists()).toBe(true)
	})

	it('shows a loading indicator while the thread is fetched', async () => {
		commentsApi.list.mockReturnValue(new Promise(() => {}))

		const wrapper = mountComments()
		await flushPromises()

		expect(wrapper.find('.comments-loading').exists()).toBe(true)
	})

	it('hides the composer and comment editing without write permission', async () => {
		const wrapper = mountComments({canWrite: false})
		await flushPromises()

		expect(wrapper.find('.comment-composer').exists()).toBe(false)
		const editors = wrapper.findAll('.editor-stub')
		expect(editors.length).toBeGreaterThan(0)
		expect(editors.every(editor => editor.classes().includes('is-readonly'))).toBe(true)
	})
})
