<template>
	<div
		ref="card"
		class="ticket loader-container draggable"
		:class="{
			'is-loading': showLoading,
			'is-pending': pending,
			'draggable': !loadingInternal,
			// Done cards keep a subtle visual state even without the old
			// done tag: the e2e suite and users both read it at a glance.
			'is-done': ticket.done,
		}"
		:style="{'--ticket-color': color ?? undefined}"
		:data-ticket-id="ticket.id"
		:data-is-overdue="isOverdue || undefined"
		:aria-busy="pending || undefined"
		:aria-disabled="pending || undefined"
		@click.exact="openTicketDetail()"
		@click.ctrl="() => toggleTicketDone(ticket)"
		@click.meta="() => toggleTicketDone(ticket)"
	>
		<span
			v-if="color"
			class="kanban-card__accent"
			aria-hidden="true"
		/>
		<img
			v-if="coverImageBlobUrl"
			:src="coverImageBlobUrl"
			alt=""
			class="kanban-card__cover"
		>
		<div class="kanban-card__body">
			<!-- Row 1: ticket metadata — ID and project name. -->
			<div class="kanban-card__meta">
				<span class="ticket-id kanban-card__id">
					{{ getTicketIdentifier(ticket) }}
					<span
						v-if="showTicketPosition"
						class="ticket-position"
					>
						{{ ticket.position }}
					</span>
				</span>
				<span
					v-if="projectTitle"
					class="project-title"
				>
					- {{ projectTitle }}
				</span>
			</div>

			<!-- Row 2: the work package type and the title share one inline
				text flow, so wrapped lines align with the card's left edge.
				The done state is intentionally not shown as a tag here. -->
			<h3 class="kanban-card__title">
				<RouterLink
					:to="ticketRoute(ticket)"
					class="kanban-card__title-link"
					draggable="false"
					@click.exact.prevent.stop="openTicketDetail()"
					@click.ctrl.stop
					@click.meta.stop
				>
					<span
						v-if="showLabels && ticketType"
						class="kanban-card__type"
						:style="ticketTypeColor ? {color: ticketTypeColor} : undefined"
					>{{ ticketType }}</span>
					{{ displayTitle }}
				</RouterLink>
			</h3>


			<ProgressBar
				v-if="ticket.percent_done > 0"
				class="ticket-progress"
				:value="ticket.percent_done * 100"
			/>
			<ChecklistSummary
				v-if="hasChecklistProgress"
				:ticket="ticket"
				class="checklist kanban-card__checklist"
			/>

			<div class="footer kanban-card__footer">
				<div
					v-if="ticket.assignees.length > 0"
					class="footer__assignee"
				>
					<!-- A single assignee shows their name next to the avatar; with
						several assignees only the avatars fit. -->
					<User
						v-for="assignee in ticket.assignees"
						:key="assignee.id"
						:user="assignee"
						:avatar-size="24"
						:show-username="ticket.assignees.length === 1"
					/>
				</div>
				<div class="footer__meta">
					<span
						v-if="showDueDate && hasDueDate"
						v-tooltip="formatDateLong(ticket.due_date)"
						class="due-date"
					>
						<OverdueIndicator v-if="isOverdue" />
						<time :datetime="formatISO(ticket.due_date)">
							{{ formatDisplayDate(ticket.due_date) }}
						</time>
					</span>
					<span
						v-if="ticket.attachments.length > 0"
						class="icon"
						role="img"
						:aria-label="$t('ticket.attributes.attachment', ticket.attachments.length)"
					>
						<Icon icon="paperclip" />
					</span>
					<span
						v-if="!isEditorContentEmpty(ticket.description)"
						class="icon"
					>
						<Icon icon="align-left" />
					</span>
					<span
						v-if="ticket.repeat_after > 0"
						class="icon"
					>
						<Icon icon="history" />
					</span>
					<CommentCount
						:ticket="ticket"
						class="project-ticket-icon"
					/>
					<span
						v-if="showUpdated"
						v-tooltip="{content: updatedTooltip, popperClass: 'is-multiline'}"
						class="updated"
					>
						<Icon :icon="['far', 'clock']" />
						<span class="is-sr-only">{{ updatedLabel }}</span>
						<time :datetime="formatISO(ticket.updated)">
							{{ formatDateSince(ticket.updated) }}
						</time>
					</span>
				</div>
			</div>
		</div>
	</div>
</template>

<script lang="ts" setup>
import {computed, onBeforeUnmount, onMounted, ref, useTemplateRef, watch} from 'vue'
import {useRouter} from 'vue-router'
import {useI18n} from 'vue-i18n'

import {useGlobalNow} from '@/composables/useGlobalNow'

import OverdueIndicator from '@/components/tickets/partials/OverdueIndicator.vue'
import ProgressBar from '@/components/misc/ProgressBar.vue'
import ChecklistSummary from './ChecklistSummary.vue'
import CommentCount from './CommentCount.vue'

import {getHexColor, getTicketIdentifier} from '@/helpers/ticket'
import {ticketRoute} from '@/helpers/ticket'
import {stripTitleTypePrefix} from '@/helpers/ticketType'
import {getChecklistStatistics} from '@/helpers/checklistFromText'
import {getDisplayName} from '@/helpers/user'
import type {Ticket as ITicket} from '@/client/generated'
import type {TicketResponse} from '@/client/queries/tickets'
import {canPreviewImage} from '@/helpers/attachmentPreview'
import {fetchAttachmentUrl, releaseAttachmentUrl} from '@/helpers/attachments'
import {ApiError} from '@/client/problem'

import {formatDateLong, formatDateSince, formatDisplayDate, formatISO} from '@/helpers/time/formatDate'
import {useUpdateTicketMutation} from '@/client/queries/ticketMutations'
import User from '@/components/misc/User.vue'
import {playPopSound} from '@/helpers/playPop'
import {isEditorContentEmpty} from '@/helpers/editorContentEmpty'
import {useProjects} from '@/composables/useProjects'
import {useDelayedLoading} from '@/composables/useDelayedLoading'
import {TICKET_REPEAT_MODES} from '@/types/IRepeatMode'
import {useAuthStore} from '@/stores/auth'

const props = withDefaults(defineProps<{
	ticket: TicketResponse,
	projectId: number,
	pending?: boolean,
	showDueDate?: boolean,
	showLabels?: boolean,
}>(), {
	showDueDate: true,
	showLabels: true,
})

const emit = defineEmits<{
	'ticketCompletedRecurring': [ticket: ITicket]
}>()

const router = useRouter()
const {t} = useI18n({useScope: 'global'})
const authStore = useAuthStore()
const updateTicket = useUpdateTicketMutation()

const loadingInternal = ref(false)
const showLoading = useDelayedLoading(loadingInternal)

const color = computed(() => getHexColor(props.ticket.hex_color))

const projectList = useProjects()

// Row 1 always names the project the ticket belongs to.
const projectTitle = computed(() => projectList.projects[props.ticket.project_id]?.title)

// The footer shows one small avatar per assignee — no name text — so a
// ticket with two assignees renders two avatars side by side.

// The work package type is the ticket's label; its color tints the type
// token on the card (Bug red, Feature blue, ...).
const ticketType = computed(() => props.ticket.labels?.[0]?.title ?? '')
const ticketTypeColor = computed(() => {
	const hex = props.ticket.labels?.[0]?.hex_color
	return hex && hex !== '' ? `#${hex}` : undefined
})

// Never show the type twice: when the card renders the type token, a
// legacy "[FEATURE] " style prefix in the title is dropped.
const displayTitle = computed(() => {
	const title = props.ticket.title ?? ''
	return ticketType.value ? stripTitleTypePrefix(title, ticketType.value) : title
})

const showTicketPosition = computed(() => window.DEBUG_TICKET_POSITION)

const {now} = useGlobalNow()
const hasDueDate = computed(() => new Date(props.ticket.due_date ?? 0).getTime() > 0)
const isOverdue = computed(() => (
	!props.ticket.done &&
	props.ticket.due_date !== null &&
	hasDueDate.value &&
	new Date(props.ticket.due_date ?? 0).getTime() <= now.value.getTime()
))

// Only real progress may show: description checkboxes or actual related subtickets.
const checklistStatistics = computed(() => getChecklistStatistics(props.ticket.description ?? ''))
const hasChecklistProgress = computed(() => (
	checklistStatistics.value.total > 0 ||
	(props.ticket.related_tickets?.subticket?.length ?? 0) > 0
))

const showUpdated = computed(() => authStore.settings.frontend_settings.show_kanban_card_updated)

// The server sets updated to created on creation, so equal values mean the ticket was never changed.
const wasUpdated = computed(() => +new Date(props.ticket.created ?? 0) !== +new Date(props.ticket.updated ?? 0))

const updatedLabel = computed(() => t(wasUpdated.value ? 'ticket.attributes.updated' : 'ticket.attributes.created'))

const updatedTooltip = computed(() => {
	const created = t('ticket.detail.created', [formatDateLong(props.ticket.created), getDisplayName(props.ticket.created_by)])
	if (!wasUpdated.value) {
		return created
	}
	return `${t('ticket.detail.updated', [formatDateLong(props.ticket.updated)])}\n${created}`
})

async function toggleTicketDone(ticket: TicketResponse) {
	if (props.pending) return
	const isRecurringTicket = ticket.repeat_after > 0 || ticket.repeat_mode === TICKET_REPEAT_MODES.REPEAT_MODE_MONTH
	const wasBeingMarkedDone = !ticket.done
	
	loadingInternal.value = true
	try {
		const updatedTicket = await updateTicket.mutateAsync({
			...ticket,
			done: !ticket.done,
		})

		if (updatedTicket.done) {
			playPopSound()
		}
		
		// Emit event if this was a recurring ticket being marked as done
		if (isRecurringTicket && wasBeingMarkedDone && updatedTicket.done) {
			emit('ticketCompletedRecurring', updatedTicket)
		}
	} finally {
		loadingInternal.value = false
	}
}

function openTicketDetail() {
	if (props.pending) return
	router.push(ticketRoute(props.ticket))
}

const coverImageBlobUrl = ref<string | null>(null)

function showCoverImage(url: string | null) {
	releaseAttachmentUrl(coverImageBlobUrl.value)
	coverImageBlobUrl.value = url
}

let coverRequest = 0
let coverRetry: ReturnType<typeof setTimeout> | undefined
// the server answers 503 while its preview queue is full
const COVER_RETRY_DELAY = 5000

async function maybeDownloadCoverImage(retryWhenBusy = true) {
	clearTimeout(coverRetry)
	const request = ++coverRequest
	if (!props.ticket.cover_image_attachment_id) {
		showCoverImage(null)
		return
	}

	const attachment = props.ticket.attachments.find(a => a.id === props.ticket.cover_image_attachment_id)
	if (!attachment || !canPreviewImage(attachment)) {
		return
	}

	try {
		const url = await fetchAttachmentUrl({id: attachment.id!, ticket_id: props.ticket.id}, 'lg')
		if (request !== coverRequest) {
			releaseAttachmentUrl(url)
			return
		}
		showCoverImage(url)
	} catch (error) {
		// the cover is decorative, the card works without it
		if (retryWhenBusy && request === coverRequest && error instanceof ApiError && error.status === 503) {
			coverRetry = setTimeout(() => maybeDownloadCoverImage(false), COVER_RETRY_DELAY)
		}
	}
}

const card = useTemplateRef<HTMLElement>('card')
const hasBeenVisible = ref(false)
let visibilityObserver: IntersectionObserver | undefined

// rootMargin only grows the viewport; buckets scroll on their own and need scrollMargin
const COVER_PRELOAD_MARGIN = '200px'

onMounted(() => {
	visibilityObserver = new IntersectionObserver(
		entries => {
			if (!entries.some(entry => entry.isIntersecting)) {
				return
			}
			hasBeenVisible.value = true
			visibilityObserver?.disconnect()
		},
		{
			rootMargin: COVER_PRELOAD_MARGIN,
			scrollMargin: COVER_PRELOAD_MARGIN,
		},
	)
	visibilityObserver.observe(card.value!)
})

watch(
	[hasBeenVisible, () => props.ticket.cover_image_attachment_id],
	([visible]) => {
		if (visible) {
			maybeDownloadCoverImage()
		}
	},
)

onBeforeUnmount(() => {
	visibilityObserver?.disconnect()
	clearTimeout(coverRetry)
	coverRequest++
	showCoverImage(null)
})
</script>

<style lang="scss" scoped>
.ticket {
	position: relative;
	display: block;
	cursor: pointer;
	border: 1px solid var(--border-subtle);
	border-radius: var(--radius-sm, 5px);
	background-color: var(--surface-primary);
	color: var(--text-primary);
	box-shadow: var(--shadow-xs);
	transition:
		box-shadow var(--transition-fast, 120ms ease),
		border-color var(--transition-fast, 120ms ease),
		transform var(--transition-fast, 120ms ease);
	-webkit-touch-callout: none; // iOS Safari
	user-select: none;
	overflow: hidden;

	&:hover {
		border-color: color-mix(in srgb, var(--accent-primary) 35%, var(--border-subtle));
		box-shadow: var(--shadow-md);
		transform: translateY(-1px);
	}

	&.ticket-dragging {
		border-color: color-mix(in srgb, var(--accent-primary) 55%, var(--border-subtle));
		box-shadow: var(--shadow-lg);
	}

	@media (prefers-reduced-motion: reduce) {
		transition: none;

		&:hover {
			transform: none;
		}
	}

	&.loader-container.is-loading::after {
		inline-size: 1.5rem;
		block-size: 1.5rem;
		inset-block-start: calc(50% - .75rem);
		inset-inline-start: calc(50% - .75rem);
		border-width: 2px;
	}

	&.is-moving,
	&.is-pending {
		opacity: .65;
	}

	&.is-pending {
		cursor: progress;
		box-shadow: none;
		transform: none;

		&:hover {
			border-color: var(--border-subtle);
			box-shadow: none;
			transform: none;
		}
	}

	span {
		inline-size: auto;
	}
}

.kanban-card__accent {
	position: absolute;
	inset-block-start: 0;
	inset-inline: 0;
	z-index: 2;
	block-size: 3px;
	background-color: var(--ticket-color, var(--accent-primary));
	border-start-start-radius: var(--radius-md, 8px);
	border-start-end-radius: var(--radius-md, 8px);
}

.kanban-card__cover {
	display: block;
	inline-size: 100%;
	block-size: auto;
	max-block-size: 10rem;
	object-fit: cover;
	border-block-end: 1px solid var(--border-subtle);
}

.kanban-card__body {
	display: flex;
	flex-direction: column;
	gap: var(--space-2, .5rem);
	padding: 1rem;
}

// Row 1: ticket metadata — ID (medium, neutral gray) and project name
// (italic, muted gray) on one shared line.
.kanban-card__meta {
	display: flex;
	align-items: baseline;
	gap: .375rem;
	min-inline-size: 0;
}

.ticket-id {
	display: inline-flex;
	align-items: center;
	gap: var(--space-1, .25rem);
	min-inline-size: 0;
	color: var(--text-muted, var(--text-secondary));
	font-size: .6875rem;
	font-weight: 500;
	letter-spacing: .01em;
	line-height: 1.2;
}

.ticket-position {
	padding-inline-start: .5rem;
	color: var(--danger-text);
}

.ticket.is-done .kanban-card__title {
	// Done cards read as finished without a tag: dimmed, struck through.
	color: var(--text-secondary);
	text-decoration: line-through;
}

.kanban-card__title {
	margin: 0;
	color: var(--text-primary);
	font-family: var(--font-sans, $family-sans-serif);
	font-size: .875rem;
	font-weight: 400;
	line-height: 1.25;
	// Undo the global balanced heading wrap: the title must fill the full
	// card width before it wraps to the next line.
	text-wrap: initial;
	// Words break at spaces and after hyphens — never mid-word.
	word-break: normal;
	overflow-wrap: break-word;
}

.kanban-card__type {
	// OpenProject-style work package type token: bold colored uppercase
	// text inline before the title. No pill, no badge, no border.
	// One step smaller than the title so the token reads as a chip label.
	font-size: .875rem;
	font-weight: 700;
	text-transform: uppercase;
	letter-spacing: .01em;
	margin-inline-end: .375rem;
}

.kanban-card__title-link {
	display: -webkit-box;
	-webkit-box-orient: vertical;
	-webkit-line-clamp: 3;
	overflow: hidden;
	color: inherit;
	text-decoration: none;

	&:hover {
		.kanban-card__type {
			text-decoration: underline;
		}
	}
}

.project-title {
	color: var(--text-secondary);
	font-size: .6875rem;
	font-style: italic;
	line-height: 1.2;
	min-inline-size: 0;
	overflow: hidden;
	text-overflow: ellipsis;
	white-space: nowrap;
}

.footer__assignee {
	display: inline-flex;
	align-items: center;
	gap: .1875rem;
	flex-shrink: 0;
	min-inline-size: 0;

	:deep(.user) {
		gap: .25rem;
	}

	:deep(.user .username) {
		max-inline-size: 10rem;
		overflow: hidden;
		color: var(--text-secondary);
		font-size: .6875rem;
		line-height: 1.2;
		white-space: nowrap;
		text-overflow: ellipsis;
	}
}

.assignee-name {
	color: var(--text-secondary);
	font-size: .6875rem;
	line-height: 1.2;
	white-space: nowrap;
	overflow: hidden;
	text-overflow: ellipsis;
}

.ticket-progress {
	margin: .25rem 0 0;
	inline-size: 100%;
	block-size: .4rem;
}

.kanban-card__checklist {
	display: inline-flex;
	padding-inline-start: 0;
	font-size: .6875rem;
}

.footer {
	display: flex;
	align-items: center;
	gap: var(--space-1, .25rem);
	margin-block-start: .125rem;
	padding-block-start: .375rem;
	border-block-start: 1px solid var(--border-subtle);

	// Compact meta row: small date, small icons, all left-aligned.
	&__meta {
		display: inline-flex;
		flex-wrap: wrap;
		align-items: center;
		gap: .375rem;
		min-inline-size: 0;
		order: 2;
		margin-inline-start: auto;
		color: var(--text-secondary);
		font-size: .625rem;
		line-height: 1.2;

		.icon {
			display: inline-flex;
			align-items: center;
			justify-content: center;
			inline-size: auto;
			block-size: auto;
			font-size: .625rem;
		}
	}

	:deep(.checklist-summary) {
		padding-inline-start: 0;
		font-size: .625rem;
	}

}

.footer__meta > .icon,
.due-date {
	.icon {
		margin: 0;
	}
}

.ticket[data-is-overdue] .due-date {
	border-color: color-mix(in srgb, var(--danger) 40%, var(--border-subtle));
	background-color: color-mix(in srgb, var(--danger) 12%, var(--surface-primary));
	color: var(--danger-text);
}

.updated {
	display: inline-flex;
	align-items: center;
	gap: .1875rem;
	padding: 0;
	color: var(--text-secondary);
	font-size: .625rem;
}

:deep(.comment-count) {
	padding: 0 .25rem;
	border: 0;
	border-radius: 0;
	background-color: transparent;
	font-size: .625rem;
}

.ticket.has-custom-background-color {
	color: #000000; // pure black, not grey-800: guarantees 4.5:1 at the luminance flip point

	.kanban-card__accent {
		background-color: color-mix(in srgb, var(--ticket-color) 70%, #000000);
	}

	.footer {
		border-block-start-color: color-mix(in srgb, #000000 15%, transparent);
	}

	.footer__meta > .icon,
	.card-state,
	.due-date,
	.priority-label {
		border-color: transparent;
		background: hsl(220, 13%, 91%);
		color: #000000;
	}

	// beat component-level color: var(--grey-500) so secondary text tracks the guaranteed main text color
	.ticket-id,
	.project-title,
	.updated {
		color: inherit;
	}

	.kanban-card__title,
	.kanban-card__title-link:hover {
		color: inherit;
	}

	.footer :deep(.checklist-summary) {
		color: inherit;
	}
}

.ticket.has-light-text {
	--white: hsla(var(--white-h), var(--white-s), var(--white-l), var(--white-a)) !important;
	color: var(--white);

	.kanban-card__title,
	.kanban-card__title-link:hover {
		color: inherit;
	}

	.footer {
		border-block-start-color: rgba(255, 255, 255, .16);

		.icon svg {
			fill: var(--white);
		}
	}

	.footer__meta > .icon,
	.card-state,
	.due-date,
	.priority-label {
		border-color: transparent;
		background: hsl(215, 27.9%, 16.9%); // grey-800
		color: var(--white);
	}

	// beat component-level color: var(--grey-500) so secondary text tracks the guaranteed main text color
	.ticket-id,
	.project-title,
	.updated {
		color: inherit;
	}

	.footer :deep(.checklist-summary) {
		color: inherit;
	}

	// var(--danger-text)/PriorityLabel's --danger-text fail on the dark grey-800 chip bg; brightened red keeps hue/sat, hits >= 4.5:1
	&[data-is-overdue] .due-date,
	.priority-label.high-priority {
		color: hsl(var(--danger-h), var(--danger-s), 68%);
	}
}
</style>
