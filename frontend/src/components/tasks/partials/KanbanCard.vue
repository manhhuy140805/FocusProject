<template>
	<div
		ref="card"
		class="task loader-container draggable"
		:class="{
			'is-loading': showLoading,
			'is-pending': pending,
			'draggable': !loadingInternal,
			'has-light-text': !colorIsDark(color),
			'has-custom-background-color': color ?? undefined,
		}"
		:style="{'--task-color': color ?? undefined, 'background-color': color ?? undefined}"
		:data-task-id="task.id"
		:data-is-overdue="isOverdue || undefined"
		:aria-busy="pending || undefined"
		:aria-disabled="pending || undefined"
		@click.exact="openTaskDetail()"
		@click.ctrl="() => toggleTaskDone(task)"
		@click.meta="() => toggleTaskDone(task)"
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
			<div class="kanban-card__header">
				<span class="task-id kanban-card__id">
					<Done
						class="kanban-card__done"
						:is-done="task.done"
						variant="small"
					/>
					{{ getTaskIdentifier(task) }}
					<span
						v-if="showTaskPosition"
						class="task-position"
					>
						{{ task.position }}
					</span>
				</span>
			</div>
			
			<h3 class="kanban-card__title">
				<RouterLink
					:to="{ name: 'task.detail', params: {id: task.id} }"
					class="kanban-card__title-link"
					draggable="false"
					@click.exact.prevent.stop="openTaskDetail()"
					@click.ctrl.stop
					@click.meta.stop
				>
					{{ task.title }}
				</RouterLink>
			</h3>
			
			<span
				v-if="projectTitle"
				class="project-title"
			>
				{{ projectTitle }}
			</span>

			<Labels
				v-if="showLabels && task.labels.length > 0"
				:labels="task.labels"
				:max="3"
				class="kanban-card__labels"
			/>

			<ProgressBar
				v-if="task.percent_done > 0"
				class="task-progress"
				:value="task.percent_done * 100"
			/>
			<ChecklistSummary
				v-if="hasChecklistProgress"
				:task="task"
				class="checklist kanban-card__checklist"
			/>

			<div class="footer kanban-card__footer">
				<div class="footer__meta">
					<span
						class="card-state"
						:class="{'is-done': task.done}"
					>
						<Icon
							:icon="task.done ? 'check-circle' : 'circle'"
							aria-hidden="true"
						/>
						{{ task.done ? $t('task.attributes.done') : $t('misc.open') }}
					</span>
					<PriorityLabel
						v-if="showPriority"
						:priority="task.priority"
						:done="task.done"
						class="priority-label"
					/>
					<span
						v-if="showDueDate && hasDueDate"
						v-tooltip="formatDateLong(task.due_date)"
						class="due-date"
					>
						<span class="icon">
							<OverdueIndicator v-if="isOverdue" />
							<Icon
								v-else
								:icon="['far', 'calendar-alt']"
							/>
						</span>
						<time :datetime="formatISO(task.due_date)">
							{{ formatDisplayDate(task.due_date) }}
						</time>
					</span>
					<span
						v-if="task.attachments.length > 0"
						class="icon"
						role="img"
						:aria-label="$t('task.attributes.attachment', task.attachments.length)"
					>
						<Icon icon="paperclip" />
					</span>
					<span
						v-if="!isEditorContentEmpty(task.description)"
						class="icon"
					>
						<Icon icon="align-left" />
					</span>
					<span
						v-if="task.repeat_after > 0"
						class="icon"
					>
						<Icon icon="history" />
					</span>
					<CommentCount
						:task="task"
						class="project-task-icon"
					/>
					<span
						v-if="showUpdated"
						v-tooltip="{content: updatedTooltip, popperClass: 'is-multiline'}"
						class="updated"
					>
						<Icon :icon="['far', 'clock']" />
						<span class="is-sr-only">{{ updatedLabel }}</span>
						<time :datetime="formatISO(task.updated)">
							{{ formatDateSince(task.updated) }}
						</time>
					</span>
				</div>
				<AssigneeList
					v-if="task.assignees.length > 0"
					:assignees="task.assignees"
					:avatar-size="24"
					class="footer__assignees"
				/>
			</div>
		</div>
	</div>
</template>

<script lang="ts" setup>
import {computed, onBeforeUnmount, onMounted, ref, useTemplateRef, watch} from 'vue'
import {useRouter} from 'vue-router'
import {useI18n} from 'vue-i18n'

import {useGlobalNow} from '@/composables/useGlobalNow'

import PriorityLabel from '@/components/tasks/partials/PriorityLabel.vue'
import OverdueIndicator from '@/components/tasks/partials/OverdueIndicator.vue'
import ProgressBar from '@/components/misc/ProgressBar.vue'
import Done from '@/components/misc/Done.vue'
import Labels from '@/components/tasks/partials/Labels.vue'
import ChecklistSummary from './ChecklistSummary.vue'
import CommentCount from './CommentCount.vue'

import {getHexColor, getTaskIdentifier} from '@/helpers/task'
import {getChecklistStatistics} from '@/helpers/checklistFromText'
import {getDisplayName} from '@/helpers/user'
import type {Task as ITask} from '@/client/generated'
import type {TaskResponse} from '@/client/queries/tasks'
import {canPreviewImage} from '@/helpers/attachmentPreview'
import {fetchAttachmentUrl, releaseAttachmentUrl} from '@/helpers/attachments'
import {ApiError} from '@/client/problem'

import {formatDateLong, formatDateSince, formatDisplayDate, formatISO} from '@/helpers/time/formatDate'
import {colorIsDark} from '@/helpers/color/colorIsDark'
import {useUpdateTaskMutation} from '@/client/queries/taskMutations'
import AssigneeList from '@/components/tasks/partials/AssigneeList.vue'
import {playPopSound} from '@/helpers/playPop'
import {isEditorContentEmpty} from '@/helpers/editorContentEmpty'
import {useProjects} from '@/composables/useProjects'
import {useDelayedLoading} from '@/composables/useDelayedLoading'
import {TASK_REPEAT_MODES} from '@/types/IRepeatMode'
import {useAuthStore} from '@/stores/auth'

const props = withDefaults(defineProps<{
	task: TaskResponse,
	projectId: number,
	pending?: boolean,
	showPriority?: boolean,
	showDueDate?: boolean,
	showLabels?: boolean,
}>(), {
	showPriority: true,
	showDueDate: true,
	showLabels: true,
})

const emit = defineEmits<{
	'taskCompletedRecurring': [task: ITask]
}>()

const router = useRouter()
const {t} = useI18n({useScope: 'global'})
const authStore = useAuthStore()
const updateTask = useUpdateTaskMutation()

const loadingInternal = ref(false)
const showLoading = useDelayedLoading(loadingInternal)

const color = computed(() => getHexColor(props.task.hex_color))

const projectList = useProjects()

const projectTitle = computed(() => {
	if (props.projectId === props.task.project_id) {
		return
	}
	
	const project = projectList.projects[props.task.project_id]
	return project?.title
})

const showTaskPosition = computed(() => window.DEBUG_TASK_POSITION)

const {now} = useGlobalNow()
const hasDueDate = computed(() => new Date(props.task.due_date ?? 0).getTime() > 0)
const isOverdue = computed(() => (
	!props.task.done &&
	props.task.due_date !== null &&
	hasDueDate.value &&
	new Date(props.task.due_date ?? 0).getTime() <= now.value.getTime()
))

// Only real progress may show: description checkboxes or actual related subtasks.
const checklistStatistics = computed(() => getChecklistStatistics(props.task.description ?? ''))
const hasChecklistProgress = computed(() => (
	checklistStatistics.value.total > 0 ||
	(props.task.related_tasks?.subtask?.length ?? 0) > 0
))

const showUpdated = computed(() => authStore.settings.frontend_settings.show_kanban_card_updated)

// The server sets updated to created on creation, so equal values mean the task was never changed.
const wasUpdated = computed(() => +new Date(props.task.created ?? 0) !== +new Date(props.task.updated ?? 0))

const updatedLabel = computed(() => t(wasUpdated.value ? 'task.attributes.updated' : 'task.attributes.created'))

const updatedTooltip = computed(() => {
	const created = t('task.detail.created', [formatDateLong(props.task.created), getDisplayName(props.task.created_by)])
	if (!wasUpdated.value) {
		return created
	}
	return `${t('task.detail.updated', [formatDateLong(props.task.updated)])}\n${created}`
})

async function toggleTaskDone(task: TaskResponse) {
	if (props.pending) return
	const isRecurringTask = task.repeat_after > 0 || task.repeat_mode === TASK_REPEAT_MODES.REPEAT_MODE_MONTH
	const wasBeingMarkedDone = !task.done
	
	loadingInternal.value = true
	try {
		const updatedTask = await updateTask.mutateAsync({
			...task,
			done: !task.done,
		})

		if (updatedTask.done) {
			playPopSound()
		}
		
		// Emit event if this was a recurring task being marked as done
		if (isRecurringTask && wasBeingMarkedDone && updatedTask.done) {
			emit('taskCompletedRecurring', updatedTask)
		}
	} finally {
		loadingInternal.value = false
	}
}

function openTaskDetail() {
	if (props.pending) return
	router.push({
		name: 'task.detail',
		params: {id: props.task.id},
		state: {backdropView: router.currentRoute.value.fullPath},
	})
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
	if (!props.task.cover_image_attachment_id) {
		showCoverImage(null)
		return
	}

	const attachment = props.task.attachments.find(a => a.id === props.task.cover_image_attachment_id)
	if (!attachment || !canPreviewImage(attachment)) {
		return
	}

	try {
		const url = await fetchAttachmentUrl({id: attachment.id!, task_id: props.task.id}, 'lg')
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
	[hasBeenVisible, () => props.task.cover_image_attachment_id],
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
.task {
	position: relative;
	display: block;
	cursor: pointer;
	border: 1px solid var(--border-subtle);
	border-radius: var(--radius-md, 8px);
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

	&.task-dragging {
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
	background-color: var(--task-color, var(--accent-primary));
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
	gap: var(--space-1, .375rem);
	padding: .625rem .75rem;
}

.kanban-card__header {
	display: flex;
	align-items: center;
	justify-content: space-between;
	gap: var(--space-2, .5rem);
	min-inline-size: 0;
}

.task-id {
	display: inline-flex;
	align-items: center;
	gap: var(--space-1, .25rem);
	min-inline-size: 0;
	color: var(--text-muted, var(--text-secondary));
	font-size: .75rem;
	font-weight: 500;
	letter-spacing: .01em;
	line-height: 1.2;
}

.task-position {
	padding-inline-start: .5rem;
	color: var(--danger-text);
}

.kanban-card__title {
	display: -webkit-box;
	-webkit-box-orient: vertical;
	-webkit-line-clamp: 3;
	margin: 0;
	overflow: hidden;
	color: var(--text-primary);
	font-family: var(--font-sans, $family-sans-serif);
	font-size: .875rem;
	font-weight: 400;
	line-height: var(--leading-snug, 1.4);
	overflow-wrap: anywhere;
}

.kanban-card__title-link {
	color: inherit;
	text-decoration: none;

	&:hover {
		color: var(--accent-primary);
	}
}

.project-title {
	display: flex;
	margin-block-end: .125rem;
	color: var(--text-secondary);
	font-size: .75rem;
	line-height: 1.2;
}

.kanban-card__labels {
	margin-block-start: .125rem;

	:deep(.tag) {
		margin: 0;
	}
}

.task-progress {
	margin: .25rem 0 0;
	inline-size: 100%;
	block-size: .4rem;
}

.kanban-card__checklist {
	display: inline-flex;
	padding-inline-start: 0;
	font-size: .75rem;
}

.footer {
	display: flex;
	flex-wrap: wrap;
	align-items: center;
	justify-content: space-between;
	gap: var(--space-2, .5rem);
	margin-block-start: .125rem;
	padding-block-start: .375rem;
	border-block-start: 1px solid var(--border-subtle);

	&__meta {
		display: inline-flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: flex-end;
		gap: var(--space-1, .25rem);
		min-inline-size: 0;
		order: 2;
		margin-inline-start: auto;
	}

	&__assignees {
		flex-shrink: 0;
		order: 1;
		margin-inline-start: 0;
		margin-inline-end: auto;
	}

	:deep(.checklist-summary) {
		padding-inline-start: 0;
	}

	.priority-label {
		font-size: .75rem;
	}

	:deep(.priority-label .icon) {
		block-size: 1rem;
		padding-inline-end: .25rem;
		margin-block-start: 0;
	}
}

.footer__meta > .icon,
.due-date,
.priority-label,
.card-state {
	display: inline-flex;
	align-items: center;
	gap: var(--space-1, .25rem);
	padding: .125rem .375rem;
	border: 1px solid var(--border-subtle);
	border-radius: var(--radius-sm);
	background-color: var(--surface-primary);
	color: var(--text-secondary);
	font-size: .75rem;
	line-height: 1.2;
	white-space: nowrap;
}

.card-state {
	svg {
		inline-size: .75rem;
		block-size: .75rem;
	}

	&.is-done {
		border-color: color-mix(in srgb, var(--status-success) 35%, var(--border-subtle));
		background-color: color-mix(in srgb, var(--status-success) 14%, var(--surface-primary));
		color: var(--success-text, var(--status-success));
	}
}

.due-date {
	.icon {
		margin: 0;
	}
}

.task[data-is-overdue] .due-date {
	border-color: color-mix(in srgb, var(--danger) 40%, var(--border-subtle));
	background-color: color-mix(in srgb, var(--danger) 12%, var(--surface-primary));
	color: var(--danger-text);
}

.updated {
	display: inline-flex;
	align-items: center;
	gap: var(--space-1, .25rem);
	padding: 0 .25rem;
	color: var(--text-secondary);
	font-size: .75rem;
}

:deep(.comment-count) {
	padding: .125rem .375rem;
	border: 1px solid var(--border-subtle);
	border-radius: var(--radius-sm);
	background-color: var(--surface-primary);
}

.kanban-card__done {
	margin-inline-end: .25rem;
}

.task.has-custom-background-color {
	color: #000000; // pure black, not grey-800: guarantees 4.5:1 at the luminance flip point

	.kanban-card__accent {
		background-color: color-mix(in srgb, var(--task-color) 70%, #000000);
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
	.task-id,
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

.task.has-light-text {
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
	.task-id,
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
