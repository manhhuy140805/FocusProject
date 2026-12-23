<template>
	<div
		v-if="enabled"
		ref="commentsRef"
		class="content details comments-container"
	>
		<h2
			v-if="canWrite || comments.length > 0"
			class="comments-heading ticket-section-title"
			:class="{'d-print-none': comments.length === 0}"
		>
			<span>
				<span class="icon is-grey">
					<Icon :icon="['far', 'comments']" />
				</span>
				{{ $t('ticket.comment.title') }}
			</span>
			<BaseButton
				v-if="comments.length > 0"
				class="comment-sort-button"
				@click="toggleSortOrder"
			>
				<Icon :icon="commentSortOrder === 'asc' ? 'arrow-down-short-wide' : 'arrow-up-short-wide'" />
				{{ commentSortOrder === 'asc' ? $t('ticket.comment.sortOldestFirst') : $t('ticket.comment.sortNewestFirst') }}
			</BaseButton>
		</h2>
		<div class="comments">
			<span
				v-if="listPending"
				class="comments-loading is-flex is-align-items-center mbs-4 mbe-4 mis-2"
			>
				<span class="loader is-inline-block mie-2" />
				{{ $t('ticket.comment.loading') }}
			</span>
			<div
				v-else-if="commentQuery.isError.value"
				class="comments-error"
				role="alert"
			>
				<p>{{ $t('ticket.comment.loadError') }}</p>
				<BaseButton
					class="comments-retry"
					@click="refetchComments()"
				>
					{{ $t('ticket.comment.retry') }}
				</BaseButton>
			</div>
			<p
				v-else-if="comments.length === 0"
				class="comments-empty"
			>
				{{ canWrite ? $t('ticket.comment.empty') : $t('ticket.comment.none') }}
			</p>
			<div
				v-for="c in comments"
				:id="`comment-${c.id}`"
				:key="c.id"
				class="media comment"
			>
				<figure class="media-left">
					<UserAvatar
						:user="c.author"
						:size="32"
						class="image is-avatar"
					/>
					<figcaption class="is-sr-only">
						{{ $t('misc.avatarOfUser', {user: getDisplayName(c.author)}) }}
					</figcaption>
				</figure>
				<div class="media-content comment-card">
					<div class="comment-info">
						<strong>{{ getDisplayName(c.author) }}</strong>
						<span class="comment-verb">{{ $t('ticket.comment.commented') }}</span>
						<time
							v-tooltip="formatDateLong(c.created)"
							:datetime="formatISO(c.created)"
							class="comment-time"
						>
							{{ formatDateSince(c.created) }}
						</time>
						<span
							v-if="c.created && c.updated && +new Date(c.created) !== +new Date(c.updated)"
							v-tooltip="formatDateLong(c.updated)"
							class="comment-edited"
						>
							· {{ $t('ticket.comment.edited', {date: formatDisplayDate(c.updated)}) }}
						</span>
						<a
							v-tooltip="$t('ticket.comment.permalink')"
							:href="`#comment-${c.id}`"
							class="comment-permalink"
							:title="$t('ticket.comment.permalink')"
							@click.prevent.stop="copy(getCommentUrl(`${c.id}`))"
						>
							<span class="is-sr-only">{{ $t('ticket.comment.permalink') }}</span>
							<Icon icon="link" />
						</a>
						<CustomTransition name="fade">
							<span
								v-if="
									showLoading &&
										saving === c.id
								"
								class="is-inline-flex"
							>
								<span class="loader is-inline-block mie-2" />
								{{ $t('misc.saving') }}
							</span>
							<span
								v-else-if="
									!showLoading &&
										saved === c.id
								"
								class="has-text-success"
							>
								{{ $t('misc.saved') }}
							</span>
						</CustomTransition>
					</div>
					<Editor
						:model-value="commentDrafts[c.id] ?? c.comment"
						:is-edit-enabled="canWrite && c.author?.id === currentUserId"
						:upload-callback="attachmentUpload"
						:upload-enabled="true"
						:bottom-actions="actions[c.id]"
						:show-save="true"
						:enable-discard-shortcut="true"
						:enable-mentions="true"
						:project-id="projectId"
						initial-mode="preview"
						@update:modelValue="value => changeComment(c, value)"
						@save="() => {
							captureEditDraft(c)
							editComment(ticketId)
						}"
					/>
					<Reactions 
						:model-value="c.reactions"
						class="mbs-2 d-print-none"
						entity-kind="comments"
						:entity-id="c.id"
						:ticket-id="ticketId"
						:disabled="!canWrite"
					/>
				</div>
			</div>

			<PaginationEmit
				v-if="totalPages > 1"
				:total-pages="totalPages"
				:current-page="currentPage"
				@pageChanged="changePage"
			/>
		</div>

		<!-- Compact new-comment box, pinned to the bottom of the panel
			frame so it stays reachable while scrolling the comments. -->
		<div
			v-if="canWrite"
			class="comment-composer d-print-none"
		>
			<div class="comment-composer__editor-wrap">
				<CustomTransition name="fade">
					<span
						v-if="showLoading && creating"
						class="comment-composer__status is-inline-flex"
					>
						<span class="loader is-inline-block mie-2" />
						{{ $t('ticket.comment.creating') }}
					</span>
				</CustomTransition>
				<Editor
					v-if="editorActive"
					:key="ticketId"
					ref="newCommentEditor"
					v-model="newCommentText"
					:class="{
						'is-loading':
							showLoading &&
							!isCommentEdit,
					}"
					:upload-callback="attachmentUpload"
					:placeholder="$t('ticket.comment.placeholder')"
					:enable-mentions="true"
					:project-id="projectId"
					:storage-key="commentStorageKey"
					@save="addComment()"
				/>
			</div>
			<XButton
				class="comment-composer__submit"
				:loading="loading && !isCommentEdit"
				:aria-disabled="newCommentText === '' || creating"
				@click="addComment()"
			>
				{{ $t('ticket.comment.comment') }}
			</XButton>
		</div>


		<Modal
			:enabled="showDeleteModal"
			@close="showDeleteModal = false"
			@submit="() => deleteComment(commentToDelete)"
		>
			<template #header>
				<span>{{ $t('ticket.comment.delete') }}</span>
			</template>

			<template #text>
				<p>
					{{ $t('ticket.comment.deleteText1') }}<br>
					<strong class="has-text-white">{{ $t('misc.cannotBeUndone') }}</strong>
				</p>
			</template>
		</Modal>
	</div>
</template>

<script setup lang="ts">
import {useUpdateFrontendSettingsMutation} from '@/client/queries/account'
import {ref, computed, nextTick, provide, watch, onBeforeUnmount} from 'vue'
import {useI18n} from 'vue-i18n'

import BaseButton from '@/components/base/BaseButton.vue'
import CustomTransition from '@/components/misc/CustomTransition.vue'
import Editor from '@/components/input/AsyncEditor'
import PaginationEmit from '@/components/misc/PaginationEmit.vue'
import UserAvatar from '@/components/misc/UserAvatar.vue'

import {useQuery} from '@tanstack/vue-query'
import {
	commentsQuery,
	useCreateCommentMutation,
	useUpdateCommentMutation,
	useDeleteCommentMutation,
	type CommentResponse,
} from '@/client/queries/comments'

import type {Ticket as ITicket} from '@/client/generated'

import {generateAttachmentUrl} from '@/helpers/attachments'
import {useUploadAttachmentsMutation} from '@/client/queries/attachments'
import {formatDateLong, formatDateSince, formatDisplayDate, formatISO} from '@/helpers/time/formatDate'
import {clearEditorDraft} from '@/helpers/editorDraftStorage'
import {getDisplayName} from '@/helpers/user'
import {useConfigStore} from '@/stores/config'
import {useAuthStore} from '@/stores/auth'
import Reactions from '@/components/input/Reactions.vue'
import {useCopyToClipboard} from '@/composables/useCopyToClipboard'
import {useDelayedLoading} from '@/composables/useDelayedLoading'
import {commentReplyContextKey, scrollAndHighlightComment} from '@/components/tickets/partials/commentReplyContext'

const props = withDefaults(defineProps<{
	ticketId: number,
	projectId: number,
	canWrite?: boolean,
}>(), {
	canWrite: true,
})

const copy = useCopyToClipboard()

const {t} = useI18n({useScope: 'global'})
const configStore = useConfigStore()
const authStore = useAuthStore()
const updateFrontendSettings = useUpdateFrontendSettingsMutation()

const localSortOrder = ref<'asc' | 'desc' | null>(null)
const commentSortOrder = computed(() => localSortOrder.value ?? authStore.settings.frontend_settings.comment_sort_order ?? 'asc')

const currentPage = ref(1)
const commentQuery = useQuery(computed(() => ({
	...commentsQuery(props.ticketId, commentSortOrder.value, currentPage.value),
	enabled: configStore.ticket_comments_enabled && props.ticketId > 0,
})))
const comments = computed(() => commentQuery.data.value?.items ?? [])
const totalPages = computed(() => commentQuery.data.value?.total_pages ?? 0)
const createMutation = useCreateCommentMutation()
const updateMutation = useUpdateCommentMutation()
const deleteMutation = useDeleteCommentMutation()
const listPending = useDelayedLoading(commentQuery.isLoading)
const loading = computed(() => createMutation.isPending.value || updateMutation.isPending.value)
const showLoading = useDelayedLoading(loading)
const commentDrafts = ref<Record<number, string>>({})

const showDeleteModal = ref(false)
const commentToDelete = ref<number | null>(null)

const isCommentEdit = ref(false)
const commentEdit = ref<CommentResponse | null>(null)

const newCommentText = ref('')

const saved = ref<ITicket['id'] | null>(null)
const saving = ref<ITicket['id'] | null>(null)

const currentUserId = computed(() => authStore.info?.id ?? null)
const enabled = computed(() => configStore.ticket_comments_enabled)
const actions = computed(() => {
	if (!props.canWrite) {
		return {}
	}
	return Object.fromEntries(comments.value.map((comment) => {
		const list: {action: () => void, title: string}[] = [{
			action: () => startReplyTo(comment),
			title: t('ticket.comment.reply'),
		}]
		if (comment.author?.id === currentUserId.value) {
			list.push({
				action: () => toggleDelete(comment.id),
				title: t('misc.delete'),
			})
		}
		return [comment.id, list]
	}))
})

const commentStorageKey = computed(() => `ticket-comment-${props.ticketId}`)

const commentsRef = ref<HTMLElement | null>(null)
const newCommentEditor = ref<{setReplyContent: (html: string) => Promise<void>} | null>(null)

provide(commentReplyContextKey, {
	findComment: (id: number) => comments.value.find(c => c.id === id),
	scrollToComment: scrollAndHighlightComment,
})

// Strip <mention-user> elements from a reply quote so reposting the parent
// body doesn't trigger fresh notifications for users mentioned in the
// original. The inner text is kept so the quote still reads correctly.
function stripMentionsForQuote(html: string): string {
	if (!html) {
		return ''
	}
	const doc = new DOMParser().parseFromString(`<div>${html}</div>`, 'text/html')
	doc.querySelectorAll('mention-user').forEach((el) => {
		const label = (el.getAttribute('data-label') ?? el.textContent ?? '').trim()
		el.replaceWith(label ? `@${label.replace(/^@+/, '')}` : '')
	})
	return doc.body.firstElementChild?.innerHTML ?? ''
}

async function startReplyTo(parent: CommentResponse) {
	const body = stripMentionsForQuote(parent.comment ?? '')
	const draft = `<blockquote data-comment-id="${parent.id}">${body}</blockquote><p></p>`
	if (!editorActive.value) {
		editorActive.value = true
	}
	// Editor mounts asynchronously through defineAsyncComponent; wait until
	// the ref is populated before pushing content in. Bail with a warning
	// rather than fall back to `newCommentText = draft` — the modelValue
	// watcher in TipTap.vue would land the editor in preview mode, leaving
	// the user unable to type without clicking the editor first.
	const editor = await waitForEditorRef()
	if (!editor) {
		console.warn('Reply editor did not mount in time; aborting reply prefill.')
		return
	}
	await editor.setReplyContent(draft)
}

async function waitForEditorRef() {
	const start = performance.now()
	while (!newCommentEditor.value && performance.now() - start < 2000) {

		await nextTick()
	}
	return newCommentEditor.value
}


// the editor toasts the rejection itself, a mutation toast would duplicate it
const uploadAttachments = useUploadAttachmentsMutation(() => false)

function attachmentUpload(files: File[] | FileList): Promise<string[]> {
	return Promise.all(Array.from(files).map(async file => {
		const result = await uploadAttachments.mutateAsync({
			ticketId: props.ticketId,
			files: [file],
		})
		const [uploaded] = result.success ?? []
		// forwarded verbatim: the editor's toast translates the error code, which a rewrapped message would lose
		if (uploaded?.id === undefined) throw result.errors?.[0] ?? new Error('Attachment upload returned no file')
		return generateAttachmentUrl(props.ticketId, uploaded.id)
	}))
}

async function changePage(page: number) {
	commentsRef.value?.scrollIntoView({ behavior: 'smooth', block: 'start', inline: 'nearest' })
	currentPage.value = page
}

async function refetchComments() {
	await commentQuery.refetch()
}

async function toggleSortOrder() {
	const newOrder = commentSortOrder.value === 'asc' ? 'desc' : 'asc'
	const session = authStore.session
	if (session && !authStore.isLinkShareAuth) {
		localSortOrder.value = newOrder
		try {
			await updateFrontendSettings.mutateAsync({
				id: session.id,
				type: session.type,
				frontendSettings: {comment_sort_order: newOrder},
			})
		} catch {
			return
		} finally {
			localSortOrder.value = null
		}
	} else {
		localSortOrder.value = newOrder
	}
	currentPage.value = 1
}

watch(() => props.ticketId, (_ticketId, previousTicketId) => {
	// Reads the pending draft, so it has to run before the resets below drop it.
	flushPendingEdit(previousTicketId)
	currentPage.value = 1
	newCommentText.value = ''
	commentDrafts.value = {}
	commentEdit.value = null
	commentToDelete.value = null
	showDeleteModal.value = false
})

const editorActive = ref(true)
const creating = ref(false)

async function addComment() {
	if (!newCommentText.value || creating.value) return
	const ticketId = props.ticketId
	const text = newCommentText.value
	creating.value = true
	try {
		await createMutation.mutateAsync({ticketId, comment: text})
		if (props.ticketId !== ticketId) return
		currentPage.value = commentSortOrder.value === 'desc' ? 1 : Math.max(1, totalPages.value)
		if (newCommentText.value === text) {
			newCommentText.value = ''
			clearEditorDraft(commentStorageKey.value)
		}
		if (commentSortOrder.value === 'desc') commentsRef.value?.scrollIntoView({behavior: 'smooth', block: 'start'})
	} catch {
		return
	} finally {
		creating.value = false
	}
}

function captureEditDraft(comment: CommentResponse) {
	isCommentEdit.value = true
	commentEdit.value = {...comment, comment: commentDrafts.value[comment.id] ?? comment.comment}
}

function changeComment(comment: CommentResponse, text: string) {
	commentDrafts.value[comment.id] = text
	captureEditDraft(comment)
	editCommentWithDelay()
}

function toggleDelete(id: number) {
	commentToDelete.value = id
	showDeleteModal.value = true
}

const changeTimeout = ref<ReturnType<typeof setTimeout> | null>(null)
let savedTimeout: ReturnType<typeof setTimeout> | undefined
onBeforeUnmount(() => {
	flushPendingEdit(props.ticketId)
	clearTimeout(savedTimeout)
})

function cancelPendingEdit() {
	if (changeTimeout.value === null) return
	clearTimeout(changeTimeout.value)
	changeTimeout.value = null
}

function flushPendingEdit(ticketId: number) {
	if (changeTimeout.value === null) return
	cancelPendingEdit()
	void editComment(ticketId)
}

function editCommentWithDelay() {
	cancelPendingEdit()
	changeTimeout.value = setTimeout(() => editComment(props.ticketId), 5000)
}

async function editComment(ticketId: number) {
	const draft = commentEdit.value
	if (!draft?.comment) {
		isCommentEdit.value = false
		return
	}
	cancelPendingEdit()
	saving.value = draft.id
	try {
		await updateMutation.mutateAsync({ticketId, id: draft.id, comment: draft.comment})
		if (props.ticketId !== ticketId) return
		if (commentDrafts.value[draft.id] === draft.comment) delete commentDrafts.value[draft.id]
		saved.value = draft.id
		clearTimeout(savedTimeout)
		savedTimeout = setTimeout(() => { saved.value = null }, 2000)
	} catch {
		return
	} finally {
		isCommentEdit.value = false
		saving.value = null
	}
}

async function deleteComment(id: number | null) {
	if (id === null) return
	const ticketId = props.ticketId
	try {
		await deleteMutation.mutateAsync({ticketId, id})
	} catch {
		return
	}
	if (props.ticketId === ticketId && commentToDelete.value === id) {
		showDeleteModal.value = false
		commentToDelete.value = null
		currentPage.value = Math.min(currentPage.value, Math.max(1, totalPages.value))
	}
}

function getCommentUrl(commentId: string) {
	const frontendUrl = configStore.frontend_url
	const baseUrl = frontendUrl.endsWith('/') ? frontendUrl.slice(0, -1) : frontendUrl
	const url = new URL(location.pathname + location.search, baseUrl)
	url.hash = `comment-${commentId}`
	return url.toString()
}
</script>

<style lang="scss" scoped>
.media {
	align-items: flex-start;
	display: flex;
	text-align: inherit;
	padding-block-start: .5rem;

	& + .media {
		margin-block-start: .5rem;
	}
}

.media-left {
	flex-basis: auto;
	flex-grow: 0;
	flex-shrink: 0;
	margin: 0 .25rem !important;
}

.comment-info {
	display: flex;
	flex-wrap: wrap;
	align-items: baseline;
	gap: .25rem .5rem;
	color: var(--text-muted);

	strong {
		color: var(--text);
		font-size: var(--text-meta);
		font-weight: 600;
	}

	span,
	time,
	.comment-permalink {
		font-size: var(--text-meta-xs);
		line-height: 1.4;
	}

	.comment-verb,
	.comment-time,
	.comment-edited {
		color: var(--text-muted);
	}

	.comment-permalink {
		display: inline-flex;
		align-items: center;
		padding: .2rem;
		border: 1px solid transparent;
		border-radius: var(--radius-full);
		color: var(--grey-500);
		opacity: 0;
		transition: opacity var(--transition-fast), border-color var(--transition-fast), color var(--transition-fast);

		&:hover,
		&:focus-visible {
			color: var(--text);
			border-color: var(--border);
		}
	}
}

.comment:hover .comment-permalink,
.comment:focus-within .comment-permalink {
	opacity: 1;
}

.comment-card {
	padding: .5rem .75rem;
	border: 1px solid var(--border);
	border-radius: var(--radius-md);
	background-color: var(--surface-primary);
	font-size: .875rem;
	line-height: 1.5;

	// OpenProject comment card: a muted header line (author + time) above the body.
	.comment-info {
		padding-block-end: .25rem;
		margin-block-end: .25rem;
		border-block-end: 1px solid var(--border-subtle);
	}
}

.image.is-avatar {
	border-radius: 100%;
}

.media-content {
	flex-basis: auto;
	flex-grow: 1;
	flex-shrink: 1;
	text-align: inherit;
	inline-size: calc(100% - 32px - 1rem);
	min-inline-size: 0;
}

.comments-empty {
	padding: var(--space-4);
	border: 1px dashed var(--border);
	border-radius: var(--radius-lg);
	color: var(--text-muted);
	font-size: var(--text-meta);
	text-align: center;
}

.comments-error {
	display: flex;
	flex-wrap: wrap;
	align-items: center;
	justify-content: space-between;
	gap: var(--space-2);
	padding: var(--space-3) var(--space-4);
	border: 1px solid var(--danger);
	border-radius: var(--radius-md);
	color: var(--danger-text);
	font-size: var(--text-meta);

	p {
		margin: 0;
	}
}

.comments-loading {
	color: var(--text-muted);
	font-size: var(--text-meta);
}

.comments-heading {
	display: flex;
	align-items: center;
	justify-content: space-between;
}

.comment-sort-button {
	font-size: .75rem;
	font-weight: normal;
	color: var(--grey-500);
	display: inline-flex;
	align-items: center;
	gap: .25rem;

	&:hover {
		color: var(--grey-700);
	}
}

.comments-container {
	scroll-margin-block-start: 4rem;
	display: flex;
	flex-direction: column;
	min-block-size: 0;
}

// Inside the activity panel the list fills the space above the pinned
// composer and scrolls on its own.
.comments-container.activity-panel__comments {
	flex: 1 1 auto;
}

.comments {
	display: flex;
	flex-direction: column;
	min-block-size: 0;

	.activity-panel__comments & {
		flex: 1 1 auto;
		overflow-y: auto;
		overscroll-behavior: contain;
	}
}


// The new-comment box: a slim footer that stays at the bottom of the
// panel frame while the comments scroll above it.
.comment-composer {
	flex-shrink: 0;
	display: flex;
	align-items: flex-end;
	gap: .375rem;
	padding-block: .25rem;
	border-block-start: 1px solid var(--border-subtle);
	background-color: var(--scheme-main);

	.comment-composer__editor-wrap {
		flex: 1 1 auto;
		min-inline-size: 0;
	}

	.comment-composer__status {
		margin-block-end: .25rem;
		color: var(--text-muted);
		font-size: var(--text-meta-xs);
	}

	// Keep the pinned footer a single slim input line: the editor toolbar
	// only appears while the composer has focus.
	:deep(.editor-toolbar) {
		display: none;
	}

	&:focus-within {
		:deep(.editor-toolbar) {
			display: flex;
		}
	}

	:deep(.tiptap__editor) {
		// The global editing editor reserves 10rem; the pinned composer only
		// needs a slim one-line input that grows while typing.
		min-block-size: 0;
	}

	:deep(.tiptap__content) {
		min-block-size: 2rem;
		padding-block: .25rem;
	}

	.comment-composer__submit {
		flex-shrink: 0;
		min-block-size: 2rem;
		padding-block: .25rem;
		font-size: var(--text-meta-xs);
	}
}

// The placeholder hint is long and overflows in the narrow activity panel,
// so it renders one step smaller than the editor body text.
:deep(.tiptap p::before) {
	font-size: .75rem;
}

@media screen and (max-width: $tablet) {
	.comment-card {
		padding: var(--space-2) var(--space-3);
	}

	.media-left {
		margin-inline: 0 .35rem !important;
	}
}

.media.comment {
	scroll-margin-block-start: 4rem;
	transition: background-color .3s ease-out;
	border-radius: $radius;
}

.media.comment.comment-highlight {
	background-color: hsla(var(--primary-hsl), 0.18);
	transition: background-color .15s ease-in;
}
</style>
