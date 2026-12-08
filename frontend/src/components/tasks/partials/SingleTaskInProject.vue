<template>
	<div
		:data-task-id="task.id"
		class="single-task-wrapper"
	>
		<div
			ref="taskRoot"
			:class="{'is-loading': isLoading}"
			class="task loader-container single-task"
			tabindex="-1"
			:data-is-overdue="isOverdue || undefined"
			@click="openTaskDetail"
			@keyup.enter="openTaskDetail"
		>
			<span
				v-tooltip="!canMarkAsDone ? $t('task.readOnlyCheckbox') : ''"
				class="task-checkbox is-inline-flex is-align-items-center"
			>
				<FancyCheckbox
					:model-value="task.done ?? false"
					:disabled="isArchived || disabled || !canMarkAsDone"
					:aria-label="$t('task.detail.markAsDone', {task: task.title})"
					@update:modelValue="markAsDone"
					@click.stop
				/>
			</span>

			<ColorBubble
				v-if="!showProjectSeparately && projectColor !== '' && currentProject?.id !== task.project_id"
				:color="projectColor"
				class="mie-1"
			/>

			<div
				:class="{ 'done': task.done, 'show-project': showProject && project}"
				class="tasktext"
			>
				<span class="task-primary">
					<span
						v-if="task.identifier || task.index"
						class="task-identifier"
						:title="getTaskIdentifier(task)"
					>
						{{ getTaskIdentifier(task) }}
					</span>

					<RouterLink
						v-if="showProject && typeof project !== 'undefined'"
						v-tooltip="$t('task.detail.belongsToProject', {project: project.title})"
						:to="{ name: 'project.index', params: { projectId: task.project_id } }"
						class="task-project task-project-badge"
						@click.stop
					>
						<ColorBubble
							v-if="projectColor !== ''"
							:color="projectColor"
						/>
						{{ project.title }}
					</RouterLink>

					<ColorBubble
						v-if="task.hex_color !== ''"
						:color="getHexColor(task.hex_color)"
						class="mie-1"
					/>

					<PriorityLabel
						v-if="showPriority"
						:priority="task.priority ?? 0"
						:done="task.done"
						class="pis-2 mie-1"
					/>

					<TaskGlanceTooltip :task="task">
						<RouterLink
							ref="taskLinkRef"
							:to="taskDetailRoute"
							class="task-link"
						>
							{{ task.title }}
						</RouterLink>
					</TaskGlanceTooltip>
				</span>

				<span class="task-meta">
					<span
						class="task-state-badge"
						:class="{'is-done': task.done}"
					>
						<Icon
							:icon="task.done ? 'check-circle' : 'circle'"
							aria-hidden="true"
						/>
						<span>{{ task.done ? $t('task.attributes.done') : $t('misc.open') }}</span>
					</span>

					<Labels
						v-if="showLabels && (task.labels?.length ?? 0) > 0"
						class="labels mie-1"
						:labels="task.labels ?? []"
						:max="3"
					/>

					<AssigneeList
						v-if="showAssignees && (task.assignees?.length ?? 0) > 0"
						:assignees="task.assignees ?? []"
						:avatar-size="25"
						:inline="true"
					/>

					<Popup
						v-if="showDueDate && task.due_date && +new Date(task.due_date) > 0"
						placement="bottom-start"
						:anchor="dueDateTriggerEl"
						sheet-on-mobile
						:sheet-title="$t('task.deferDueDate.title')"
					>
						<template #trigger="{toggle, isOpen}">
							<BaseButton
								ref="dueDateTrigger"
								v-tooltip="formatDateLong(task.due_date)"
								class="dueDate"
								@click.prevent.stop="toggle()"
							>
								<OverdueIndicator
									v-if="isOverdue"
									class="mie-1"
								/>
								<time
									:datetime="formatISO(task.due_date)"
									:aria-expanded="isOpen ? 'true' : 'false'"
								>
									{{ $t('task.detail.due', {at: dueDateFormatted}) }}
								</time>
							</BaseButton>
						</template>
						<template #content="{isOpen}">
							<DeferTask
								v-if="isOpen"
								:model-value="task"
							/>
						</template>
					</Popup>

					<span class="task-icons">
						<span
							v-if="(task.attachments?.length ?? 0) > 0"
							class="project-task-icon"
							role="img"
							:aria-label="$t('task.attributes.attachment', (task.attachments?.length ?? 0))"
						>
							<Icon icon="paperclip" />
						</span>
						<span
							v-if="!isEditorContentEmpty((task.description ?? ''))"
							class="project-task-icon is-mirrored-rtl"
						>
							<Icon icon="align-left" />
						</span>
						<span
							v-if="isRepeating"
							class="project-task-icon"
						>
							<Icon icon="history" />
						</span>
						<CommentCount
							:task="task"
							class="project-task-icon"
						/>
					</span>

					<ChecklistSummary :task="task" />
				</span>
			</div>

			<ProgressBar
				v-if="(task.percent_done ?? 0) > 0"
				:value="(task.percent_done ?? 0) * 100"
				is-small
			/>

			<ColorBubble
				v-if="showProjectSeparately && projectColor !== '' && currentProject?.id !== task.project_id"
				:color="projectColor"
				class="mie-1"
			/>

			<RouterLink
				v-if="showProjectSeparately && project"
				v-tooltip="$t('task.detail.belongsToProject', {project: project.title})"
				:to="{ name: 'project.index', params: { projectId: task.project_id } }"
				class="task-project task-project-badge"
				@click.stop
			>
				{{ project.title }}
			</RouterLink>

			<BaseButton
				:class="{'is-favorite': task.is_favorite}"
				class="favorite"
				@click.stop="toggleFavorite"
			>
				<span class="is-sr-only">{{
					task.is_favorite ? $t('task.detail.actions.unfavorite') : $t('task.detail.actions.favorite')
				}}</span>
				<Icon
					v-if="task.is_favorite"
					icon="star"
				/>
				<Icon
					v-else
					:icon="['far', 'star']"
				/>
			</BaseButton>
			<slot />
		</div>
		<template v-if="expandsSubtasks && typeof task.related_tasks?.subtask !== 'undefined'">
			<template v-for="subtask in task.related_tasks.subtask">
				<template v-if="getTaskById(subtask.id)">
					<single-task-in-project
						:key="subtask.id"
						:the-task="getTaskById(subtask.id)!"
						:disabled="disabled"
						:can-mark-as-done="canMarkAsDone"
						:all-tasks="allTasks"
						class="subtask-nested"
					/>
				</template>
			</template>
		</template>
	</div>
</template>

<script lang="ts">
import type {InjectionKey} from 'vue'

// Subtasks form a DAG: without dedup, a task shared by several parents renders once per path.
const MAX_SUBTASK_DEPTH = 5
const subtaskTreeKey: InjectionKey<{expandedTaskIds: Set<number>, depth: number}> = Symbol('subtaskTree')
</script>

<script setup lang="ts">
import {ref, watch, onMounted, onBeforeUnmount, computed, inject, provide} from 'vue'
import {useI18n} from 'vue-i18n'
import {useRouter} from 'vue-router'

import {getHexColor, getTaskIdentifier} from '@/helpers/task'
import type {Task as ITask} from '@/client/generated'

import PriorityLabel from '@/components/tasks/partials/PriorityLabel.vue'
import Labels from '@/components/tasks/partials/Labels.vue'
import TaskGlanceTooltip from '@/components/tasks/partials/TaskGlanceTooltip.vue'
import DeferTask from '@/components/tasks/partials/DeferTask.vue'
import OverdueIndicator from '@/components/tasks/partials/OverdueIndicator.vue'
import ChecklistSummary from '@/components/tasks/partials/ChecklistSummary.vue'
import CommentCount from '@/components/tasks/partials/CommentCount.vue'

import ProgressBar from '@/components/misc/ProgressBar.vue'
import BaseButton from '@/components/base/BaseButton.vue'
import FancyCheckbox from '@/components/input/FancyCheckbox.vue'
import ColorBubble from '@/components/misc/ColorBubble.vue'
import Popup from '@/components/misc/Popup.vue'


import {formatDisplayDate, formatISO, formatDateLong} from '@/helpers/time/formatDate'
import {success} from '@/message'

import {useProjects} from '@/composables/useProjects'
import {useCurrentProject} from '@/composables/useCurrentProject'
import {useUpdateTaskMutation, useFavoriteTaskMutation} from '@/client/queries/taskMutations'
import AssigneeList from '@/components/tasks/partials/AssigneeList.vue'
import {useIntervalFn} from '@vueuse/core'
import {playPopSound} from '@/helpers/playPop'
import {isEditorContentEmpty} from '@/helpers/editorContentEmpty'
import {TASK_REPEAT_MODES} from '@/types/IRepeatMode'
import {useGlobalNow} from '@/composables/useGlobalNow'
import {useDelayedLoading} from '@/composables/useDelayedLoading'

const props = withDefaults(defineProps<{
	theTask: ITask,
	isArchived?: boolean,
	showProject?: boolean,
	showPriority?: boolean,
	showDueDate?: boolean,
	showLabels?: boolean,
	showAssignees?: boolean,
	disabled?: boolean,
	canMarkAsDone?: boolean,
	allTasks?: ITask[],
}>(), {
	isArchived: false,
	showProject: false,
	showPriority: true,
	showDueDate: true,
	showLabels: true,
	showAssignees: true,
	disabled: false,
	canMarkAsDone: true,
	allTasks: () => [],
})

const emit = defineEmits<{
	'taskUpdated': [task: ITask],
}>()

function getTaskById(taskId: number | undefined): ITask | undefined {
	if (typeof props.allTasks === 'undefined' || props.allTasks.length === 0) {
		return undefined
	}

	return props.allTasks.find(t => t.id === taskId)
}

const {t} = useI18n({useScope: 'global'})

const task = computed(() => props.theTask)

const parentTree = inject(subtaskTreeKey, null)
const subtaskTree = {
	expandedTaskIds: parentTree?.expandedTaskIds ?? new Set<number>(),
	depth: parentTree ? parentTree.depth + 1 : 0,
}
provide(subtaskTreeKey, subtaskTree)

// Claimed once at setup, which runs in depth-first render order, so re-renders keep the first occurrence expanded.
function claimSubtaskExpansion(taskId: number | undefined): boolean {
	if (taskId === undefined || subtaskTree.depth >= MAX_SUBTASK_DEPTH || subtaskTree.expandedTaskIds.has(taskId)) {
		return false
	}
	subtaskTree.expandedTaskIds.add(taskId)
	onBeforeUnmount(() => subtaskTree.expandedTaskIds.delete(taskId))
	return true
}
// eslint-disable-next-line vue/no-setup-props-reactivity-loss -- claim is intentionally fixed per instance
const expandsSubtasks = claimSubtaskExpansion(props.theTask.id)

const isRepeating = computed(() => (task.value.repeat_after ?? 0) > 0
	|| ((task.value.repeat_after ?? 0) === 0
		&& task.value.repeat_mode === TASK_REPEAT_MODES.REPEAT_MODE_MONTH))

const projectList = useProjects()
const router = useRouter()
const opensSidePeek = computed(() => {
	const name = router.currentRoute.value.name
	return typeof name === 'string' && (name.startsWith('project.') || name.startsWith('tasks.'))
})
const updateTask = useUpdateTaskMutation(true)
const favoriteTask = useFavoriteTaskMutation()
const isLoading = useDelayedLoading(() => updateTask.isPending.value || favoriteTask.isPending.value)

const project = computed(() => projectList.projects[task.value.project_id ?? 0])
const projectColor = computed(() => project.value?.hex_color ?? '')

const showProjectSeparately = computed(() => !props.showProject
	&& currentProject.value?.id !== task.value.project_id
	&& project.value)

const {currentProject} = useCurrentProject()

const taskDetailRoute = computed(() => ({
	name: 'task.detail',
	params: {id: task.value.id},
	// Rows in a project view open the side peek; a direct task URL still renders the full page.
	...(opensSidePeek.value ? {state: {backdropView: router.currentRoute.value.fullPath, sidePeek: true}} : {}),
}))

function updateDueDate() {
	if (!task.value.due_date) {
		return
	}

	dueDateFormatted.value = formatDisplayDate(task.value.due_date)
}

const dueDateFormatted = ref('')
useIntervalFn(updateDueDate, 60_000, {
	immediateCallback: true,
})
onMounted(updateDueDate)

watch(() => task.value.due_date, updateDueDate)

const {now} = useGlobalNow()
const isOverdue = computed(() => (
	!task.value.done &&
	task.value.due_date !== null &&
	new Date(task.value.due_date ?? 0).getTime() > 0 &&
	new Date(task.value.due_date ?? 0).getTime() <= now.value.getTime()
))

let oldTask: ITask

async function markAsDone(checked: boolean, wasReverted: boolean = false) {
	if (!wasReverted) oldTask = {...task.value}

	// Fire the request immediately and with the intended done value snapshotted, so a re-render or
	// teardown during the animation delay can neither drop the save nor make it send a stale state.
	const source = wasReverted && isRepeating.value ? oldTask : task.value
	const updatePromise = updateTask.mutateAsync({
		...source,
		id: source.id!,
		done: checked,
	}).catch(() => undefined)

	const finish = async () => {
		const newTask = await updatePromise
		if (!newTask) return

		updateDueDate()

		if (wasReverted) {
			return
		}

		if (checked) {
			playPopSound()
		}
		emit('taskUpdated', newTask)

		let message = t('task.doneSuccess')
		if (!task.value.done && !isRepeating.value) {
			message = t('task.undoneSuccess')
		}

		success({message}, [{
			title: t('task.undo'),
			callback: () => undoDone(checked),
		}])
	}

	if (checked) {
		setTimeout(finish, 300) // Delay only the follow-up to show the animation when marking a task as done
	} else {
		await finish() // Don't delay it when un-marking it as it doesn't have an animation the other way around
	}
}

function undoDone(checked: boolean) {
	markAsDone(!checked, true)
}

async function toggleFavorite() {
	const updated = await favoriteTask.mutateAsync({...task.value, id: task.value.id!})
	emit('taskUpdated', updated)
}

const taskRoot = ref<HTMLElement | null>(null)
const dueDateTrigger = ref<InstanceType<typeof BaseButton> | null>(null)
const dueDateTriggerEl = computed<HTMLElement | null>(() => dueDateTrigger.value?.$el ?? null)
const taskLinkRef = ref<InstanceType<typeof BaseButton> | null>(null)

function hasTextSelected() {
	const isTextSelected = window.getSelection()?.toString()
	return !(typeof isTextSelected === 'undefined' || isTextSelected === '' || isTextSelected === '\n')
}

function openTaskDetail(event: MouseEvent | KeyboardEvent) {
	if (event.target instanceof HTMLElement) {
		const isInteractiveElement = event.target.closest('a, button, label, input[type="checkbox"], .favorite, [role="button"]')
		if (isInteractiveElement || hasTextSelected()) {
			return
		}
	}

	taskLinkRef.value?.$el.click()
}

defineExpose({
	focus: () => taskRoot.value?.focus(),
	click: (e: MouseEvent | KeyboardEvent) => openTaskDetail(e),
})
</script>

<style lang="scss" scoped>
.task {
	display: flex;
	flex-wrap: wrap;
	align-items: center;
	gap: var(--space-2, .5rem);
	padding: var(--space-2, .5rem) var(--space-3, .75rem);
	position: relative;
	cursor: pointer;
	background-color: var(--surface-primary, var(--white));
	border: 1px solid var(--border-subtle, var(--grey-200));
	border-radius: var(--radius-md, #{$radius});
	transition:
		background-color $transition,
		border-color $transition,
		box-shadow $transition;

	&:hover {
		background-color: var(--surface-elevated, var(--grey-100));
		border-color: var(--grey-300);
	}

	&:has(*:focus-visible), &:focus, &:focus-visible {
		outline: none;
		border-color: var(--primary);
		box-shadow: 0 0 0 2px hsla(var(--primary-hsl), .5);

		a.task-link {
			box-shadow: none;
		}
	}

	.task-checkbox {
		flex: 0 0 auto;
	}

	.tasktext {
		display: flex;
		flex-direction: row;
		align-items: center;
		gap: var(--space-3, .75rem);
		flex: 1 1 auto;
		min-inline-size: 0;
		overflow: hidden;

		&.done .task-link {
			text-decoration: line-through;
			color: var(--text-muted);
		}

		@media screen and (max-width: $tablet) {
			flex-direction: column;
			align-items: flex-start;
			gap: 2px;
		}
	}

	.task-primary {
		display: flex;
		flex-wrap: nowrap;
		align-items: center;
		gap: .375rem;
		flex: 1 1 auto;
		min-inline-size: 0;
		line-height: var(--leading-normal, 1.5);

		@media screen and (max-width: $tablet) {
			flex-wrap: wrap;
			inline-size: 100%;
		}
	}

	.task-identifier {
		display: inline-flex;
		align-items: center;
		flex: 0 0 auto;
		padding: .0625rem .375rem;
		border-radius: var(--radius-sm, #{$radius});
		background-color: var(--surface-elevated, var(--grey-100));
		color: var(--text-muted);
		font-family: var(--font-mono, monospace);
		font-size: var(--text-meta-xs, .75rem);
		font-weight: 600;
		letter-spacing: .02em;
		line-height: 1.4;
	}

	.task-meta {
		display: flex;
		flex-wrap: nowrap;
		align-items: center;
		justify-content: flex-end;
		gap: var(--space-2, .5rem);
		flex: 0 1 auto;
		min-inline-size: 0;
		max-inline-size: 60%;
		overflow: hidden;
		font-size: var(--text-meta, .8125rem);
		color: var(--text-secondary);

		&:empty {
			display: none;
		}

		@media screen and (max-width: $tablet) {
			flex-wrap: wrap;
			justify-content: flex-start;
			max-inline-size: 100%;
			inline-size: 100%;
		}
	}

	.task-icons {
		display: inline-flex;
		align-items: center;
		gap: var(--space-1, .25rem);
		color: var(--text-muted);
	}

	.task-state-badge {
		display: inline-flex;
		align-items: center;
		gap: .25rem;
		flex: 0 0 auto;
		padding: .0625rem .375rem;
		border: 1px solid var(--border-subtle);
		border-radius: var(--radius-full, 9999px);
		background-color: var(--surface-elevated, var(--grey-100));
		color: var(--text-secondary);
		font-size: var(--text-meta-xs, .75rem);
		font-weight: 600;
		line-height: 1.4;
		white-space: nowrap;

		svg {
			inline-size: .75rem;
			block-size: .75rem;
		}

		&.is-done {
			border-color: color-mix(in srgb, var(--status-success) 35%, var(--border-subtle));
			background-color: color-mix(in srgb, var(--status-success) 14%, transparent);
			color: var(--success-text, var(--status-success));
		}
	}

	.dueDate {
		display: inline-flex;
		align-items: center;
		gap: .125rem;
		padding: .0625rem .25rem;
		margin: 0;
		border-radius: var(--radius-sm, #{$radius});
		color: var(--text-secondary);
		font-size: var(--text-meta, .8125rem);
		transition: background-color $transition, color $transition;

		&:hover {
			background-color: var(--surface-elevated, var(--grey-100));
			color: var(--text-primary);
		}

		time {
			white-space: nowrap;
		}

		&:focus-visible {
			box-shadow: none;

			time {
				box-shadow: 0 0 0 1px hsla(var(--primary-hsl), .5);
				border-radius: 3px;
			}
		}
	}

	&[data-is-overdue] .dueDate {
		color: var(--danger-text);
	}

	.task-project {
		inline-size: auto;
		color: var(--text-secondary);
		font-size: var(--text-meta, .8125rem);
		white-space: nowrap;
	}

	.task-project-badge {
		display: inline-flex;
		align-items: center;
		gap: var(--space-1, .25rem);
		flex: 0 0 auto;
		max-inline-size: 16rem;
		padding: .0625rem .375rem;
		border: 1px solid var(--border-subtle);
		border-radius: var(--radius-full, 9999px);
		background-color: var(--surface-elevated, var(--grey-100));
		color: var(--text-secondary);
		font-size: var(--text-meta-xs, .75rem);
		overflow: hidden;
		text-overflow: ellipsis;

		&:hover {
			color: var(--text-primary);
			border-color: var(--grey-300);
		}
	}

	.tasktext :deep(.color-bubble),
	.tasktext :deep(.avatar-wrapper),
	.tasktext :deep(.labels .tag) {
		vertical-align: middle;
	}

	.avatar {
		border-radius: 50%;
		vertical-align: bottom;
		margin-inline-start: 5px;
		block-size: 27px;
		inline-size: 27px;
	}

	.project-task-icon {
		display: inline-flex;
		align-items: center;
		color: var(--text-muted);
	}

	a {
		color: var(--text);
		transition: color ease $transition-duration;

		&:hover {
			color: var(--grey-900);
		}
	}

	.task-link {
		display: block;
		flex: 0 1 auto;
		min-inline-size: 0;
		max-inline-size: 100%;
		overflow: hidden;
		overflow-wrap: anywhere;
		text-overflow: ellipsis;
		white-space: nowrap;
		font-weight: 600;
		line-height: var(--leading-normal, 1.5);
	}

	.favorite {
		opacity: 1;
		display: inline-flex;
		align-items: center;
		justify-content: center;
		flex: 0 0 auto;
		text-align: center;
		inline-size: 27px;
		block-size: 27px;
		padding: 0;
		transition: opacity $transition, color $transition;
		border-radius: var(--radius-sm, #{$radius});
		color: var(--text-muted);

		&:hover {
			color: var(--warning);
			background-color: var(--surface-elevated);
		}

		&.is-favorite {
			opacity: 1;
			color: var(--warning);
		}
	}

	@media(hover: hover) and (pointer: fine) {
		& .favorite {
			opacity: 0;
		}

		&:hover .favorite {
			opacity: 1;
		}
	}

	.favorite:focus,
	.favorite:focus-visible {
		opacity: 1;
	}

	:deep(.fancy-checkbox) {
		block-size: 18px;
		padding-block-start: 0;
		padding-inline-end: .5rem;

		span {
			display: none;
		}

		// Extend the hit target to >=44x44 without affecting layout (WCAG 2.5.5).
		.base-checkbox__label {
			position: relative;

			&::before {
				content: '';
				position: absolute;
				inset-block-start: 50%;
				inset-inline-start: 50%;
				min-block-size: 44px;
				min-inline-size: 44px;
				block-size: 100%;
				inline-size: 100%;
				transform: translate(-50%, -50%);
			}
		}
	}

	&.loader-container.is-loading:after {
		inset-block-start: calc(50% - 1rem);
		inset-inline-start: calc(50% - 1rem);
		inline-size: 2rem;
		block-size: 2rem;
		border-inline-start-color: var(--grey-300);
		border-block-end-color: var(--grey-300);
	}
}

.subtask-nested {
	position: relative;
	margin-inline-start: 1.75rem;

	&::before {
		content: '';
		position: absolute;
		inset-block: .5rem;
		inset-inline-start: -.875rem;
		border-inline-start: 1px solid var(--border-subtle);
	}
}

:deep(.popup) {
	border-radius: var(--radius-lg, #{$radius});
	background-color: var(--surface-primary, var(--white));
	box-shadow: var(--shadow-lg);
	color: var(--text-primary, var(--text));

	&.is-open {
		padding: 1rem;
		border: 1px solid var(--border-subtle, var(--grey-200));
	}
}
</style>
