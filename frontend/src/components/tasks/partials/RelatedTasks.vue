<template>
	<div
		class="task-relations"
		:class="{
			'task-relations--subtasks': isSubtasksMode,
			'task-relations--relations': isRelationsMode,
		}"
	>
		<div
			v-if="isSubtasksMode"
			class="task-relations-toolbar"
		>
			<div class="task-relations__title-group">
				<span class="task-relations__heading">
					{{ $t('task.relation.kinds.subtask', subtasks.length) }}
				</span>
				<span class="subtask-progress">
					{{ completedSubtaskCount }} / {{ subtasks.length }}
				</span>
				<span
					v-if="subtasks.length > 0"
					class="subtask-progress-bar"
					role="progressbar"
					:aria-label="$t('task.relation.kinds.subtask', subtasks.length)"
					:aria-valuenow="completedSubtaskCount"
					aria-valuemin="0"
					:aria-valuemax="subtasks.length"
				>
					<span
						class="subtask-progress-bar__value"
						:style="{inlineSize: `${completedSubtaskCount / subtasks.length * 100}%`}"
					/>
				</span>
			</div>
			<XButton
				v-if="editEnabled"
				id="showSubtaskFormButton"
				v-tooltip="$t('task.relation.kinds.subtask', 1)"
				:aria-label="$t('task.relation.kinds.subtask', 1)"
				class="add-task-relation-button"
				:class="{'is-active': showNewRelationForm}"
				variant="secondary"
				icon="plus"
				:shadow="false"
				@click="toggleNewRelationForm"
			>
				{{ $t('task.relation.kinds.subtask', 1) }}
			</XButton>
		</div>
		<div
			v-else-if="isRelationsMode"
			class="task-relations__header-row"
		>
			<p class="task-relations__intro">
				{{ tFallback('task.relation.intro', 'Add relations to other work items to create a link between them.') }}
			</p>
			<XButton
				v-if="editEnabled"
				id="showRelatedTasksFormButton"
				v-tooltip="$t('task.relation.add')"
				:aria-label="$t('task.relation.add')"
				class="task-relation-add add-task-relation-button d-print-none"
				:class="{'is-active': showNewRelationForm}"
				variant="secondary"
				icon="plus"
				:shadow="false"
				@click="toggleNewRelationForm"
			>
				{{ $t('task.attributes.relatedTasks') }}
			</XButton>
		</div>
		<XButton
			v-else-if="editEnabled"
			id="showRelatedTasksFormButton"
			v-tooltip="$t('task.relation.add')"
			:aria-label="$t('task.relation.add')"
			class="is-pulled-end add-task-relation-button d-print-none"
			:class="{'is-active': showNewRelationForm}"
			variant="secondary"
			icon="plus"
			:shadow="false"
			@click="toggleNewRelationForm"
		/>
		<transition-group name="fade">
			<template v-if="editEnabled && showCreate">
				<label
					key="label"
					class="label"
				>
					{{ isSubtasksMode ? $t('task.relation.kinds.subtask', 1) : $t('task.relation.new') }}
					<CustomTransition name="fade">
						<span
							v-if="isSaving"
							class="is-inline-flex"
						>
							<span class="loader is-inline-block mie-2" />
							{{ $t('misc.saving') }}
						</span>
						<span
							v-else-if="saved"
							class="has-text-success"
						>
							{{ $t('misc.saved') }}
						</span>
					</CustomTransition>
				</label>
				<div
					key="field-search"
					class="field task-relation-search-field"
				>
					<Multiselect
						v-model="newTaskRelation.task"
						v-focus
						:placeholder="$t('task.relation.searchPlaceholder')"
						:loading="isSearching"
						:search-results="mappedFoundTasks"
						:show-empty="true"
						label="title"
						:creatable="true"
						:create-placeholder="$t('task.relation.createPlaceholder')"
						@search="findTasks"
						@create="createAndRelateTask"
						@focusin="suggestionsRequested = true"
					>
						<template #searchResult="{option: task}">
							<span
								class="search-result"
								:class="{'is-strikethrough': task.done}"
							>
								<span
									v-if="task.project_id !== projectId"
									class="different-project"
								>
									<span
										v-if="projectList.projects[task.project_id ?? 0]?.title"
										v-tooltip="$t('task.relation.differentProject')"
									>
										{{ projectList.projects[task.project_id ?? 0]?.title }} >
									</span>
								</span>
								<span class="task-identifier">{{ getTaskIdentifier(task) }}</span>
								{{ task.title }}
							</span>
						</template>
					</Multiselect>
					<QuickAddMagic />
				</div>
				<div
					v-if="!isSubtasksMode"
					key="field-kind"
					class="field has-addons mbe-4"
				>
					<div class="control is-expanded">
						<div class="select is-fullwidth has-defaults">
							<select
								v-model="newTaskRelation.kind"
								:aria-label="$t('task.relation.select')"
							>
								<option
									v-for="rk in SELECTABLE_RELATION_KINDS"
									:key="`option_${rk}`"
									:value="rk"
								>
									{{ $t(`task.relation.kinds.${rk}`, 1) }}
								</option>
							</select>
						</div>
					</div>
					<div class="control">
						<XButton @click="addTaskRelation()">
							{{ $t('task.relation.add') }}
						</XButton>
					</div>
				</div>
				<div
					v-else
					key="field-submit"
					class="field mbe-4"
				>
					<XButton @click="addTaskRelation()">
						{{ $t('misc.create') }}
					</XButton>
				</div>
			</template>
		</transition-group>

		<div
			v-for="rts in mappedRelatedTasks"
			:key="rts.kind"
			class="related-tasks"
			:class="{'relation-group-card': !isSubtasksMode}"
		>
			<div
				v-if="!isSubtasksMode"
				class="related-tasks__header"
			>
				<span class="title">{{ rts.title }}</span>
				<span class="related-tasks__count">{{ rts.tasks.length }}</span>
			</div>
			<div class="tasks">
				<div
					v-for="task in rts.tasks"
					:key="task.id"
					class="task related-task"
				>
					<div class="task-main">
						<!-- Row 1: ticket metadata, the same hierarchy the kanban cards use. -->
						<div class="related-task-meta">
							<FancyCheckbox
								:model-value="task.done ?? false"
								:disabled="!editEnabled"
								class="task-done-checkbox"
								@update:modelValue="toggleTaskDone({...task, done: $event})"
							/>
							<span class="task-identifier">{{ getTaskIdentifier(task) }}</span>
							<span
								v-if="task.project_id !== projectId && projectList.projects[task.project_id ?? 0]?.title"
								v-tooltip="$t('task.relation.differentProject')"
								class="related-task-project"
							>- {{ projectList.projects[task.project_id ?? 0]?.title }}</span>
						</div>
						<!-- Row 2: work package type + title in one inline text flow. -->
						<RouterLink
							:to="taskRoute(task)"
							class="related-task-title-link"
							:class="{ 'is-strikethrough': task.done}"
						>
							<span
								v-if="getTaskTypeLabel(task)"
								class="related-task-type"
								:style="taskTypeStyle(getTaskTypeLabel(task)!)"
							>{{ getTaskTypeLabel(task)!.title }}</span>{{ displayTitle(task) }}
						</RouterLink>
						<!-- Row 3: status, assignee avatars and due date. -->
						<div class="task-indicators">
							<RouterLink
								v-if="statusBucket(task) !== null"
								:to="taskRoute(task)"
								class="status-tag"
								:style="bucketStyle(statusBucket(task) as Bucket)"
							>
								<Icon icon="columns" />
								{{ statusBucket(task)?.title }}
							</RouterLink>
							<template
								v-for="assignee in (task.assignees ?? [])"
								:key="assignee.id"
							>
								<!-- Same rule as the kanban cards: a single assignee
									shows their name, several assignees show avatars only. -->
								<User
									:user="assignee"
									:avatar-size="24"
									:show-username="(task.assignees?.length ?? 0) === 1"
								/>
							</template>
							<span
								v-if="hasValidDueDate(task)"
								v-tooltip="formatDateLong(task.due_date)"
								class="subtask-due"
							>
								<Icon icon="calendar-day" />
								<time :datetime="formatISO(task.due_date)">
									{{ formatDisplayDate(task.due_date) }}
								</time>
							</span>
						</div>
					</div>
					<BaseButton
						v-if="editEnabled"
						class="remove"
						:aria-label="$t('task.relation.delete')"
						@click="setRelationToDelete({
							relation_kind: rts.kind,
							other_task_id: task.id
						})"
					>
						<Icon icon="ellipsis-h" />
					</BaseButton>
				</div>
			</div>
		</div>
		<p
			v-if="showEmptyNotice"
			class="none"
		>
			{{ isSubtasksMode ? $t('task.relation.noSubtasksYet') : $t('task.relation.noneYet') }}
		</p>

		<ConfirmationDialog
			:enabled="relationToDelete !== undefined"
			:title="$t('task.relation.delete')"
			:message="$t('task.relation.deleteText1')"
			:loading="deleteRelation.isPending.value"
			@confirm="removeTaskRelation()"
			@cancel="relationToDelete = undefined"
		/>
	</div>
</template>

<script setup lang="ts">
import {ref, reactive, computed} from 'vue'
import {useI18n} from 'vue-i18n'

import {useTasks} from '@/composables/useTasks'
import {useDelayedLoading} from '@/composables/useDelayedLoading'
import {useCreateTaskRelationMutation, useDeleteTaskRelationMutation, useUpdateTaskMutation} from '@/client/queries/taskMutations'
import {createTaskDraft, getTaskIdentifier, taskRoute} from '@/helpers/task'
import type {Task as ITask} from '@/client/generated'
import type {TaskRelation as ITaskRelation} from '@/client/generated'
import Icon from '@/components/misc/Icon.ts'
import User from '@/components/misc/User.vue'
import {getTaskTypeLabel, stripTitleTypePrefix} from '@/helpers/taskType'
import {RELATION_KINDS} from '@/types/IRelationKind'
import type {Bucket} from '@/client/generated'
import {formatDateLong, formatDisplayDate, formatISO} from '@/helpers/time/formatDate'

import CustomTransition from '@/components/misc/CustomTransition.vue'
import BaseButton from '@/components/base/BaseButton.vue'
import Multiselect from '@/components/input/Multiselect.vue'
import FancyCheckbox from '@/components/input/FancyCheckbox.vue'
import QuickAddMagic from '@/components/tasks/partials/QuickAddMagic.vue'
import ConfirmationDialog from '@/components/misc/ConfirmationDialog.vue'

import {error, success} from '@/message'
import {useQuickAddTask} from '@/composables/useQuickAddTask'
import {PROJECT_VIEW_KINDS} from '@/constants/projectView'
import {useProjects} from '@/composables/useProjects'
import {useAuthStore} from '@/stores/auth'
import {playPopSound} from '@/helpers/playPop'

// RELATION_KINDS predates the API's duplicateof kind, so add it to the selector without
// introducing a parallel relation model: every value still maps to a native relation kind.
type RelationKind =
	| 'subtask'
	| 'parenttask'
	| 'related'
	| 'duplicates'
	| 'blocking'
	| 'blocked'
	| 'precedes'
	| 'follows'
	| 'copiedfrom'
	| 'copiedto'
	| 'duplicateof'

const props = withDefaults(defineProps<{
	taskId: number,
	initialRelatedTasks?: ITask['related_tasks'],
	showNoRelationsNotice?: boolean,
	projectId: number,
	editEnabled: boolean,
	mode?: 'all' | 'subtasks' | 'relations',
}>(), {
	initialRelatedTasks: () => ({}),
	showNoRelationsNotice: false,
	mode: 'all',
})

const SELECTABLE_RELATION_KINDS: readonly RelationKind[] = [
	...RELATION_KINDS,
	'duplicateof',
]

const {createNewTask} = useQuickAddTask()
const updateTask = useUpdateTaskMutation()
const projectList = useProjects()
const authStore = useAuthStore()
const {t, te} = useI18n({useScope: 'global'})

function tFallback(key: string, fallback: string) {
	return te(key) ? t(key) : fallback
}

type TaskRelation = {kind: RelationKind, task: ITask}

const createRelation = useCreateTaskRelationMutation()
const deleteRelation = useDeleteTaskRelationMutation()
const isSaving = useDelayedLoading(() => createRelation.isPending.value || deleteRelation.isPending.value)

const isSubtasksMode = computed(() => props.mode === 'subtasks')
const isRelationsMode = computed(() => props.mode === 'relations')

const relatedTasks = computed(() => props.initialRelatedTasks ?? {})
const subtasks = computed(() => relatedTasks.value.subtask ?? [])

// The status of a related task is the kanban bucket it currently sits in
// (the same workflow the task detail's status control uses). Tasks without
// a bucket embed fall back to the plain To-do / Done pair.
// The work package type renders as bold colored uppercase text inline
// before the title, like the kanban cards; no chip, no pill.
const taskTypeStyle = (label: NonNullable<ReturnType<typeof getTaskTypeLabel>>) => {
	const hex = label.hex_color ? `#${label.hex_color.replace(/^#/, '')}` : ''
	return hex ? {color: hex} : undefined
}

// Never show the type twice: when the type token renders, a legacy
// "[FEATURE] " style prefix in the title is dropped.
const displayTitle = (task: ITask) => {
	const label = getTaskTypeLabel(task)
	return label ? stripTitleTypePrefix(task.title ?? '', label.title ?? '') : task.title
}

const statusBucket = (task: ITask): Bucket | null => {
	const buckets = task.buckets ?? []
	if (buckets.length === 0) {
		return null
	}

	const project = projectList.projects[task.project_id ?? 0]
	const manualKanbanViews = (project?.views ?? []).filter(
		view => view.view_kind === PROJECT_VIEW_KINDS.KANBAN
			&& view.bucket_configuration_mode === 'manual',
	)
	if (manualKanbanViews.length === 1) {
		const match = buckets.find(bucket => bucket.project_view_id === manualKanbanViews[0].id)
		if (match) {
			return match
		}
	}

	return buckets[0]
}

const bucketStyle = (bucket: Bucket) => {
	const hex = bucket.hex_color ? `#${bucket.hex_color.replace(/^#/, '')}` : ''
	return hex
		? {backgroundColor: hex, color: 'var(--scheme-main)'}
		: undefined
}
const completedSubtaskCount = computed(() => subtasks.value.filter(task => task.done === true).length)

function defaultRelationKind(): RelationKind {
	if (isSubtasksMode.value) {
		return 'subtask'
	}
	return authStore.settings.frontend_settings.default_task_relation_type as RelationKind
}

const newTaskRelation: TaskRelation = reactive({
	kind: defaultRelationKind(),
	task: createTaskDraft(),
})

const showNewRelationForm = ref(false)

const query = ref('')
const taskQuery = useTasks(() => ({params: {q: query.value, sort_by: ['done']}}), {enabled: () => query.value !== ''})
const foundTasks = taskQuery.tasks
function findTasks(value: string) { query.value = value }

const SUGGESTION_COUNT = 10
const suggestionsRequested = ref(false)
const suggestionQuery = useTasks(() => ({
	project: props.projectId,
	params: {
		sort_by: ['updated'],
		order_by: ['desc'],
		// One extra so dropping the current task still leaves a full list.
		per_page: SUGGESTION_COUNT + 1,
	},
}), {enabled: () => suggestionsRequested.value && query.value === ''})
const suggestedTasks = computed(() => suggestionQuery.tasks.value
	.filter(t => t.id !== props.taskId)
	.slice(0, SUGGESTION_COUNT))
const isSearching = computed(() => query.value === ''
	? suggestionQuery.isFetching.value
	: taskQuery.isFetching.value)

function sortTasksForRelationSearch(tasks: ITask[]) {
	return [...tasks].sort((a, b) => {
		if (a.done !== b.done) {
			return a.done ? 1 : -1
		}

		const aIsCurrentProject = a.project_id === props.projectId
		const bIsCurrentProject = b.project_id === props.projectId

		if (aIsCurrentProject === bIsCurrentProject) {
			return 0
		}

		return aIsCurrentProject ? -1 : 1
	})
}

const RELATION_ORDER: RelationKind[] = [
	'parenttask',
	'blocking',
	'blocked',
	'related',
	'precedes',
	'follows',
	'duplicateof',
	'duplicates',
	'copiedfrom',
	'copiedto',
]

function relationTitle(kind: RelationKind, count: number): string {
	return t(`task.relation.kinds.${kind}`, count)
}

const mappedRelatedTasks = computed<{kind: RelationKind, title: string, tasks: ITask[]}[]>(() => {
	if (isSubtasksMode.value) {
		return [{
			kind: 'subtask',
			title: relationTitle('subtask', subtasks.value.length),
			tasks: subtasks.value,
		}]
	}

	// Subtasks are a relation kind, too: the Related Tasks tab shows them
	// alongside the other groups.
	const entries = Object.entries(relatedTasks.value)
		.filter(([, tasks]) => (tasks ?? []).length > 0)
		.map(([kind, tasks]) => ({
			kind: kind as RelationKind,
			title: relationTitle(kind as RelationKind, (tasks ?? []).length),
			tasks: tasks ?? [],
		}))

	if (!isRelationsMode.value) {
		return entries
	}

	const rank = (kind: RelationKind) => {
		const index = RELATION_ORDER.indexOf(kind)
		return index === -1 ? RELATION_ORDER.length : index
	}
	return [...entries].sort((a, b) => rank(a.kind) - rank(b.kind))
})

const showCreate = computed(() => isSubtasksMode.value
	? showNewRelationForm.value
	: mappedRelatedTasks.value.length === 0 || showNewRelationForm.value)
const showEmptyNotice = computed(() => {
	if (isSubtasksMode.value) {
		return subtasks.value.length === 0
	}
	return props.showNoRelationsNotice && mappedRelatedTasks.value.length === 0
})

const mappedFoundTasks = computed(() => query.value === ''
	? suggestedTasks.value
	: sortTasksForRelationSearch(foundTasks.value.filter(t => t.id !== props.taskId)))

const saved = ref(false)

function toggleNewRelationForm() {
	showNewRelationForm.value = !showNewRelationForm.value
	if (showNewRelationForm.value) {
		newTaskRelation.kind = defaultRelationKind()
	}
}

function hasValidDueDate(task: ITask) {
	return Boolean(task.due_date) && +new Date(task.due_date ?? 0) > 0
}

function flashSaved() {
	saved.value = true
	setTimeout(() => {
		saved.value = false
	}, 2000)
}

async function addTaskRelation() {
	if (newTaskRelation.task.id === 0 && query.value !== '') {
		return createAndRelateTask(query.value)
	}

	if (!newTaskRelation.task.id) {
		error({message: t('task.relation.taskRequired')})
		return
	}

	const selectedTaskId = newTaskRelation.task.id
	const relationKind = newTaskRelation.kind
	try {
		await createRelation.mutateAsync({
			taskId: props.taskId,
			other_task_id: selectedTaskId,
			relation_kind: relationKind,
		})
	} catch {
		// The mutation's onError already surfaces cycle/duplicate/self errors as a toast.
		return
	}

	if (newTaskRelation.task.id === selectedTaskId && newTaskRelation.kind === relationKind) {
		newTaskRelation.task = createTaskDraft()
		newTaskRelation.kind = defaultRelationKind()
		showNewRelationForm.value = false
	}
	flashSaved()
}

const relationToDelete = ref<Partial<ITaskRelation>>()

function setRelationToDelete(relation: Partial<ITaskRelation>) {
	relationToDelete.value = relation
}

async function removeTaskRelation() {
	const relation = relationToDelete.value
	if (!relation || !relation.relation_kind || !relation.other_task_id) {
		relationToDelete.value = undefined
		return
	}
	try {
		const relationKind = relation.relation_kind
		await deleteRelation.mutateAsync({relationKind, task: props.taskId, otherTask: relation.other_task_id})
		flashSaved()
	} catch {
		// The mutation's onError already surfaced the failure.
	} finally {
		if (relationToDelete.value === relation) {
			relationToDelete.value = undefined
		}
	}
}

async function createAndRelateTask(title: string) {
	let newTask: ITask
	try {
		newTask = await createNewTask({title, project_id: props.projectId})
	} catch {
		return
	}
	newTaskRelation.task = newTask
	await addTaskRelation()
}

async function toggleTaskDone(task: ITask) {
	if (!props.editEnabled) {
		return
	}

	try {
		await updateTask.mutateAsync({...task, id: task.id!})
	} catch {
		return
	}

	if (task.done) {
		playPopSound()
	}

	success({message: t('task.detail.updateSuccess')})
}
</script>

<style lang="scss" scoped>
.task-relations-toolbar {
	display: flex;
	align-items: center;
	justify-content: space-between;
	gap: .5rem .75rem;
	padding-block-end: .5rem;
	border-block-end: 1px solid var(--border);
	margin-block-end: .25rem;
}

.task-relations__title-group {
	display: flex;
	flex-wrap: wrap;
	align-items: center;
	gap: .35rem .6rem;
	min-inline-size: 0;
}

.task-relations__heading {
	color: var(--text);
	font-size: var(--text-card-title);
	font-weight: 600;
	line-height: var(--leading-tight);
}

.subtask-progress {
	color: var(--text-muted);
	font-size: var(--text-meta);
	font-variant-numeric: tabular-nums;
	font-weight: 600;
}

.subtask-progress-bar {
	display: inline-flex;
	align-items: center;
	inline-size: 4rem;
	block-size: .25rem;
	overflow: hidden;
	border-radius: var(--radius-full);
	background-color: var(--grey-200);
}

.subtask-progress-bar__value {
	display: block;
	block-size: 100%;
	border-radius: inherit;
	background-color: var(--primary);
	transition: inline-size var(--transition-fast);
}

.task-relations__header-row {
	display: flex;
	align-items: flex-start;
	justify-content: space-between;
	gap: var(--space-3, .75rem);
	margin-block-end: var(--space-3, .75rem);
}

.task-relations__intro {
	flex: 1 1 auto;
	margin: 0;
	color: var(--text-muted);
	font-size: var(--text-meta);
	line-height: var(--leading-normal);
}

.task-relation-add {
	flex: 0 0 auto;
}

.add-task-relation-button {
	svg {
		transition: transform $transition;
	}

	&.is-active svg {
		transform: rotate(45deg);
	}
}

.task-relations > .add-task-relation-button {
	margin-block-start: -3rem;
}

.different-project {
	color: var(--grey-500);
	inline-size: auto;
}

// Kanban-card-style related task row: metadata line, inline type + title,
// then status / avatars / due date.
.related-task-meta {
	display: flex;
	align-items: center;
	gap: .375rem;
	min-inline-size: 0;

	.task-identifier {
		color: var(--text-muted);
		font-weight: 500;
		font-size: .75rem;
		font-variant-numeric: tabular-nums;
	}
}

.related-task-project {
	color: var(--text-secondary);
	font-size: .75rem;
	font-style: italic;
	min-inline-size: 0;
	overflow: hidden;
	text-overflow: ellipsis;
	white-space: nowrap;
}

.task .related-task-title-link {
	display: block;
	margin-block-start: .125rem;
	color: var(--text);
	font-size: 1rem;
	font-weight: 400;
	line-height: 1.3;
	// Undo the global balanced heading wrap and mid-word breaks: the title
	// fills the line before it wraps, like the kanban cards.
	text-wrap: initial;
	word-break: normal;
	overflow-wrap: break-word;

	&:hover {
		color: var(--grey-900);
	}

	&.is-strikethrough {
		text-decoration: line-through;
	}
}

.related-task-type {
	font-weight: 700;
	text-transform: uppercase;
	letter-spacing: .01em;
	margin-inline-end: .375rem;
}

.related-tasks {
	margin-block-start: .5rem;

	& + & {
		margin-block-start: 1rem;
	}
}

.related-tasks__header {
	display: flex;
	align-items: center;
	gap: .4rem;
	padding-block-end: .4rem;

	// OpenProject group headers: small, uppercase, muted label + count badge.
	.title {
		text-transform: uppercase;
		font-size: var(--text-meta-xs);
		letter-spacing: .03em;
	}
}

// Relation kinds render as cards: a tinted header row with the count badge,
// then one compact row per related task.
.related-tasks.relation-group-card {
	overflow: hidden;
	border: 1px solid var(--border-subtle);
	border-radius: var(--radius-md);
	background: var(--surface-primary);

	.related-tasks__header {
		padding: .55rem .75rem;
		border-block-end: 1px solid var(--border-subtle);
		background: var(--grey-100);
	}

	.task {
		padding: .55rem .75rem;
	}
}

.related-tasks__count {
	padding-inline: .4rem;
	border-radius: var(--radius-full);
	background-color: var(--grey-200);
	color: var(--text-muted);
	font-size: var(--text-meta-xs);
	font-weight: 600;
	line-height: 1.5;
}

.title {
	color: var(--text-muted);
	font-size: var(--text-meta);
	font-weight: 600;
	letter-spacing: .01em;
	margin: 0;
}

.tasks {
	padding: 0;
}

.task {
	display: flex;
	align-items: flex-start;
	justify-content: space-between;
	gap: .25rem .5rem;
	padding: .5rem .25rem;
	border-block-end: 1px solid var(--border);
	transition: background-color $transition;
	position: relative;

	// The status sits in the item's top-right corner, outside the text flow.
	&:has(.status-tag) {
		padding-inline-end: 5.5rem;
	}

	&:last-child {
		border-block-end: 0;
	}

	&:hover {
		background-color: var(--grey-100);
	}

	a {
		transition: color ease $transition-duration;
	}
}

.status-tag {
	position: absolute;
	inset-block-start: .5rem;
	inset-inline-end: .375rem;
	display: inline-flex;
	align-items: center;
	gap: var(--space-1, .25rem);
	padding: .125rem .375rem;
	border: 1px solid var(--border-subtle);
	border-radius: var(--radius-sm);
	background: var(--grey-200);
	color: var(--scheme-main);
	font-size: .75rem;
	line-height: 1.2;
	white-space: nowrap;
	text-decoration: none;

	svg {
		inline-size: .75rem;
		block-size: .75rem;
	}

	&:hover,
	&:focus-visible {
		filter: brightness(.95);
		text-decoration: none;
	}
}

.task-main {
	min-inline-size: 0;
	flex: 1 1 12rem;
}

.task-indicators {
	display: inline-flex;
	flex-wrap: wrap;
	align-items: center;
	gap: .375rem;
	margin-block-start: .25rem;
	color: var(--grey-500);
	font-size: var(--text-meta-xs);

	// Assignees: avatar with the display name right next to it.
	:deep(.user) {
		display: inline-flex;
		align-items: center;
		gap: .25rem;
	}

	:deep(.user .username) {
		color: var(--text-secondary);
		font-size: .75rem;
		line-height: 1.2;
		white-space: nowrap;
	}

	:deep(.priority-label) {
		inline-size: auto;
		white-space: nowrap;
	}
}

.subtask-due {
	display: inline-flex;
	align-items: center;
	gap: .25rem;
	white-space: nowrap;
}

.remove {
	position: absolute;
	inset-block-end: .35rem;
	inset-inline-end: .375rem;
	display: inline-flex;
	align-items: center;
	justify-content: center;
	padding: var(--space-1);
	border-radius: var(--radius-sm);
	text-align: center;
	color: var(--text-muted);
	opacity: 0;
	transition: opacity $transition, color $transition, background-color $transition;

	&:hover,
	&:focus-visible {
		color: var(--danger);
		background: var(--grey-100);
	}
}

.task:hover .remove,
.task:focus-within .remove {
	opacity: 1;
}

@media (hover: none) {
	.task .remove {
		opacity: 1;
	}
}

.none {
	color: var(--text-muted);
	font-size: var(--text-meta);
	font-style: italic;
	text-align: start;
}

:deep(.multiselect .search-results button) {
	padding: 0.5rem;
}

.task-relation-search-field {
	position: relative;

	:deep(.quick-add-magic-trigger-btn) {
		position: absolute;
		inset-block-start: .75rem;
		inset-inline-end: .75rem;
		z-index: 4;
	}
}

// FIXME: The height of the actual checkbox in the <FancyCheckbox/> component is too much resulting in a
//  weired positioning of the checkbox. Setting the height here is a workaround until we fix the styling
//  of the component.
.task-done-checkbox {
	padding: 0;
	block-size: 18px; // The exact height of the checkbox in the container
	margin-inline-end: .75rem;
}
</style>
