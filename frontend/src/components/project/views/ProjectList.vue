<template>
	<ProjectWrapper
		class="project-list"
		:is-loading-project="isLoadingProject"
		:project-id="projectId"
		:view-id
	>
		<template #header>
			<div class="filter-container">
				<SortPopup
					v-model="sortByParam"
				/>
				<FilterPopup
					v-if="!isSavedFilterProject(project)"
					v-model="params"
					:view
					@update:modelValue="loadTasks()"
				/>
				<DisplayPopup
					:model-value="displayOptions"
					@update:modelValue="setDisplayOptions"
					@order="applyDisplayOrder"
				/>
			</div>
		</template>

		<template #default>
			<FilterChips
				v-if="filterChipsModel"
				:model-value="filterChipsModel"
				:readonly="isSavedFilter"
				class="list-view__chips mbe-2"
				@update:modelValue="filterModel = $event"
			/>
			<div
				:class="{ 'is-loading': showLoading }"
				class="loader-container list-view"
			>
				<Card
					:padding="false"
					:has-content="false"
					class="has-overflow"
				>
					<Nothing v-if="ctaVisible && tasks.length === 0 && !loading">
						{{ $t('project.list.empty') }}
						<ButtonLink
							v-if="(project?.id ?? 0) > 0 && canWrite"
							@click="focusNewTaskInput()"
						>
							{{ $t('project.list.newTaskCta') }}
						</ButtonLink>
					</Nothing>

					<draggable
						v-if="tasks && tasks.length > 0"
						v-model="tasks"
						:group="taskDragGroup"
						:disabled="!canDragTasks || !isPositionSorting"
						item-key="id"
						tag="ul"
						:component-data="{
							class: {
								tasks: true,
								'dragging-disabled': !canDragTasks || !isPositionSorting
							},
							type: 'transition-group'
						}"
						:animation="100"
						:handle="dragHandle"
						:delay-on-touch-only="!isTouchDevice"
						:delay="isTouchDevice ? 0 : 1000"
						ghost-class="task-ghost"
						@start="handleDragStart"
						@end="saveTaskPosition"
					>
						<template #item="{element: t, index}">
							<SingleTaskInProject
								:ref="(el) => setTaskRef(el as InstanceType<typeof SingleTaskInProject> | null, index)"
								:show-list-color="false"
								:can-mark-as-done="canWrite || isPseudoProject"
								:show-priority="isVisible('priority')"
								:show-due-date="isVisible('dueDate')"
								:show-labels="isVisible('labels')"
								:show-assignees="isVisible('assignees')"
								:the-task="t"
								:all-tasks="allTasks"
								@taskUpdated="updateTasks"
							>
								<span
									v-if="canDragTasks && isPositionSorting"
									class="icon handle"
								>
									<Icon icon="grip-lines" />
								</span>
							</SingleTaskInProject>
						</template>
					</draggable>

					<AddTask
						v-if="!project?.is_archived && canWrite"
						ref="addTaskRef"
						class="list-view__add-task d-print-none"
						@tasksAdded="updateTaskList"
					/>

					<!-- First load: skeleton rows instead of an empty spinner overlay. -->
					<ul
						v-if="isLoadingFirstPage"
						class="list-view__skeleton"
						aria-hidden="true"
					>
						<li
							v-for="row in 6"
							:key="row"
							class="list-view__skeleton-row"
						>
							<Skeleton
								width="1.5rem"
								height="1.1rem"
								radius="sm"
							/>
							<Skeleton
								height="1.1rem"
								width="55%"
								radius="sm"
							/>
							<Skeleton
								width="6rem"
								height="1.1rem"
								radius="sm"
							/>
						</li>
					</ul>

					<!-- Lazy-loading: skeleton rows while the next page is in flight. -->
					<div
						v-if="isFetchingNextPage"
						class="list-view__skeleton"
						aria-hidden="true"
					>
						<div
							v-for="row in 2"
							:key="row"
							class="list-view__skeleton-row"
						>
							<Skeleton
								width="1.5rem"
								height="1.1rem"
								radius="sm"
							/>
							<Skeleton
								height="1.1rem"
								width="45%"
								radius="sm"
							/>
							<Skeleton
								width="6rem"
								height="1.1rem"
								radius="sm"
							/>
						</div>
					</div>

					<div
						ref="loadMoreSentinel"
						class="list-view__load-more"
						aria-hidden="true"
					/>
				</Card>
			</div>
		</template>
	</ProjectWrapper>
</template>


<script setup lang="ts">
import {useUpdateTaskPositionMutation} from '@/client/queries/taskMutations'
import {ref, computed, nextTick, onMounted, onBeforeUnmount, watch, toRef} from 'vue'
import {draggableFor} from '@/components/base/Draggable'

import ProjectWrapper from '@/components/project/ProjectWrapper.vue'
import ButtonLink from '@/components/misc/ButtonLink.vue'
import AddTask from '@/components/tasks/AddTask.vue'
import SingleTaskInProject from '@/components/tasks/partials/SingleTaskInProject.vue'
import FilterPopup from '@/components/project/partials/FilterPopup.vue'
import Nothing from '@/components/misc/Nothing.vue'
import Skeleton from '@/components/misc/Skeleton.vue'
import SortPopup from '@/components/project/partials/SortPopup.vue'
import FilterChips from '@/components/project/partials/FilterChips.vue'
import DisplayPopup from '@/components/project/partials/DisplayPopup.vue'

import {useTaskList, type SortBy} from '@/composables/useTaskList'
import {useDisplayOptions} from '@/composables/useDisplayOptions'
import {useTaskDragToProject} from '@/composables/useTaskDragToProject'
import {useCurrentProject} from '@/composables/useCurrentProject'
import {shouldShowTaskInListView} from '@/composables/useTaskListFiltering'
import {PERMISSIONS as Permissions} from '@/constants/permissions'
import {eventToShortcutString} from '@/helpers/shortcut'
import {calculateItemPosition} from '@/helpers/calculateItemPosition'
import type {TaskResponse} from '@/client/queries/tasks'
import type {ProjectView} from '@/client/generated'
import {isSavedFilterProject} from '@/client/queries/projects'

import {useBaseStore} from '@/stores/base'
import {useTaskDragState} from '@/composables/useTaskDragState'
import {useDelayedLoading} from '@/composables/useDelayedLoading'


const props = defineProps<{
	isLoadingProject: boolean,
	projectId: number,
	viewId: number,
	view: ProjectView,
}>()

const draggable = draggableFor<TaskResponse>()

// Must keep its identity: a new group object mid-drag makes Sortable reject the reorder.
const taskDragGroup = {name: 'tasks', put: false}

const projectId = toRef(props, 'projectId')

defineOptions({name: 'List'})

const baseStore = useBaseStore()
const {setDraggedTask} = useTaskDragState()
const {handleTaskDropToProject} = useTaskDragToProject()
const {currentProject: project} = useCurrentProject()

const ctaVisible = ref(false)

const drag = ref(false)

const {
	tasks: allTasks,
	loading,
	isLoadingFirstPage,
	isFetchingNextPage,
	hasMore,
	loadNextPage,
	loadTasks,
	params,
	sortByParam,
	includeSubprojects,
} = useTaskList(
	() => projectId.value,
	() => props.viewId,
	{position: 'asc'},
	() => projectId.value === -1
		? ['comment_count', 'is_unread']
		: ['subtasks', 'comment_count', 'is_unread'],
	() => props.view,
)
const showLoading = useDelayedLoading(loading)

// Lazy-load the next page when the reader approaches the end of the list.
const loadMoreSentinel = ref<HTMLElement | null>(null)
let sentinelObserver: IntersectionObserver | undefined
onMounted(() => {
	sentinelObserver = new IntersectionObserver(entries => {
		if (entries.some(entry => entry.isIntersecting)) void loadNextPage()
	}, {rootMargin: '240px'})
	watch(hasMore, active => {
		if (active && loadMoreSentinel.value) sentinelObserver?.observe(loadMoreSentinel.value)
		else sentinelObserver?.disconnect()
	}, {immediate: true, flush: 'post'})
})
onBeforeUnmount(() => sentinelObserver?.disconnect())

const {options: displayOptions, isVisible, setOptions: setDisplayOptions} = useDisplayOptions()

const filterModel = computed({
	get: () => params.value.filter ?? '',
	set: (value: string) => {
		params.value.filter = value
	},
})

const isSavedFilter = computed(() => isSavedFilterProject(project.value))

// The saved filter's view filter is applied by the API, so it never reaches params.filter.
const filterChipsModel = computed(() => isSavedFilter.value
	? props.view?.filter?.filter ?? ''
	: filterModel.value)

// Display order mirrors the existing sort query, so viewFiltersStore still owns per-view sorting.
function applyDisplayOrder(orderBy: string) {
	if (orderBy === 'manual') {
		sortByParam.value = {position: 'asc'}
		return
	}
	const [field, order] = orderBy.split(':') as [string, 'asc' | 'desc']
	sortByParam.value = {[field]: order} as SortBy
}

const positionMutation = useUpdateTaskPositionMutation()

const dragTasks = ref<TaskResponse[] | null>(null)
const tasks = computed({
	get: () => dragTasks.value ?? allTasks.value.filter(task => shouldShowTaskInListView(task, allTasks.value)),
	set: value => { dragTasks.value = value },
})
watch([projectId, () => props.viewId], () => { dragTasks.value = null })

const isPositionSorting = computed(() => 'position' in sortByParam.value)

const canWrite = computed(() => {
	return typeof project.value?.max_permission === 'number' &&
		project.value.max_permission > Permissions.READ &&
		project.value.id > 0
})

const isPseudoProject = computed(() => isSavedFilterProject(project.value) || project.value?.id === -1)

onMounted(async () => {
	await nextTick()
	ctaVisible.value = true
})

const canDragTasks = computed(() => canWrite.value || isSavedFilterProject(project.value))

const isTouchDevice = ref(false)
if (typeof window !== 'undefined') {
	isTouchDevice.value = !window.matchMedia('(hover: hover) and (pointer: fine)').matches
}
const dragHandle = computed(() => isTouchDevice.value ? '.handle' : undefined)

const addTaskRef = ref<typeof AddTask | null>(null)

function focusNewTaskInput() {
	addTaskRef.value?.focusTaskInput()
}

function updateTaskList() {
	baseStore.setHasTasks(true)
}

function updateTasks() {
	if (projectId.value < 0) void loadTasks()
}

function handleDragStart(e: { item: HTMLElement }) {
	drag.value = true
	dragTasks.value = [...tasks.value]
	const taskId = parseInt(e.item.dataset.taskId ?? '', 10)
	const task = tasks.value.find(t => t.id === taskId)

	if (task) {
		setDraggedTask(task)
	}
}

async function saveTaskPosition(e: { originalEvent?: MouseEvent, to: HTMLElement, from: HTMLElement, item: HTMLElement, newIndex: number }) {
	drag.value = false
	try {

		// Check if dropped on a sidebar project
		const {moved} = await handleTaskDropToProject(e, (task) => {
			// The target project may still be in this list, so let the reload decide.
			if (includeSubprojects.value) {
				return
			}

			tasks.value = tasks.value.filter(t => t.id !== task.id)
		})

		if (moved) {
			if (includeSubprojects.value) {
				await loadTasks()
			}
			return
		}

		// If dropped outside this list
		if (e.to !== e.from) {
			return
		}

		// e.newIndex is a DOM index: it counts elements still leaving the transition group, so it can
		// point past the last task. The list is already reordered here, so resolve the task by its id.
		const movedTaskId = parseInt(e.item.dataset.taskId ?? '', 10)
		const newIndex = tasks.value.findIndex(t => t.id === movedTaskId)

		if (newIndex === -1) {
			return
		}

		const taskBefore = tasks.value[newIndex - 1] ?? null
		const taskAfter = tasks.value[newIndex + 1] ?? null

		const position = calculateItemPosition(
			taskBefore !== null ? taskBefore.position : null,
			taskAfter !== null ? taskAfter.position : null,
		)

		await positionMutation.mutateAsync({
			position,
			project_view_id: props.viewId,
			taskId: movedTaskId,
		})
	} catch { /* Mutation reports the error. */ } finally {
		dragTasks.value = null
	}
}

const taskRefs = ref<(InstanceType<typeof SingleTaskInProject> | null)[]>([])
const focusedIndex = ref(-1)

function setTaskRef(el: InstanceType<typeof SingleTaskInProject> | null, index: number) {
	if (el === null) {
		delete taskRefs.value[index]
	} else {
		taskRefs.value[index] = el
	}
}

function focusTask(index: number) {
	if (index < 0 || index >= tasks.value.length) {
		return
	}

	const taskRef = taskRefs.value[index]

	focusedIndex.value = index
	taskRef?.focus()
}

function handleListNavigation(e: KeyboardEvent) {
	if (e.target instanceof HTMLElement && (e.target.closest('input, textarea, select, [contenteditable="true"]'))) {
		return
	}

	const shortcut = eventToShortcutString(e)
	if (shortcut === 'KeyJ') {
		e.preventDefault()
		focusTask(Math.min(focusedIndex.value + 1, tasks.value.length - 1))
		return
	}

	if (shortcut === 'KeyK') {
		e.preventDefault()
		if (focusedIndex.value === -1) {
			focusTask(tasks.value.length - 1)
			return
		}

		if (focusedIndex.value === 0) {
			addTaskRef.value?.focusTaskInput()
			focusedIndex.value = -1
			return
		}

		focusTask(Math.max(focusedIndex.value - 1, 0))
		return
	}

	if (shortcut === 'Enter') {
		// Links and buttons activate natively on Enter; leave them alone
		if (e.target instanceof HTMLElement && e.target.closest('a, button, [role="button"]')) {
			return
		}

		// Only act when a row was focused via J/K roving navigation
		if (focusedIndex.value < 0) {
			return
		}

		e.preventDefault()
		taskRefs.value[focusedIndex.value]?.click(e)
	}
}

onMounted(() => {
	document.addEventListener('keydown', handleListNavigation)
})

onBeforeUnmount(() => {
	document.removeEventListener('keydown', handleListNavigation)
})
</script>

<style lang="scss" scoped>
.filter-container {
	display: flex;
	align-items: center;
	gap: .5rem;

	:deep(.popup) {
		max-inline-size: 300px;
	}
}

.tasks {
	display: flex;
	flex-direction: column;
	gap: 0;
	padding: 0;
	margin: 0;
	list-style: none;
}

:deep(.single-task) {
	border: 0;
	border-radius: 0;
	border-block-end: 1px solid var(--border-subtle, var(--grey-200));
	background-color: transparent;

	&:hover {
		background-color: var(--surface-elevated, var(--grey-100));
	}
}

/* Keep the last row flush with the inline add row's divider. */
:deep(.single-task-wrapper:last-child .single-task) {
	border-block-end: 0;
}

.task-ghost {
	border-radius: var(--radius-md, #{$radius});
	background: var(--surface-elevated, var(--grey-100));
	border: 2px dashed var(--grey-300);

	* {
		opacity: 0;
	}
}

.list-view__add-task {
	padding: var(--space-2, .5rem) var(--space-3, .75rem);
	border-block-start: 1px solid var(--border-subtle, var(--grey-200));
}

.list-view__skeleton {
	display: flex;
	flex-direction: column;
	list-style: none;
	margin: 0;
	padding: 0;
}

.list-view__skeleton-row {
	display: flex;
	align-items: center;
	gap: var(--space-3, .75rem);
	padding: var(--space-3, .75rem) var(--space-4, 1rem);
	border-block-end: 1px solid var(--border-subtle, var(--grey-200));
}

// Invisible scroll sentinel: just tall enough for the IntersectionObserver
// to fire before the reader reaches the real end of the list.
.list-view__load-more {
	block-size: 1px;
}

.link-share-view .card {
	border: none;
	box-shadow: none;
}

:deep(.single-task .handle) {
	cursor: grab;
	margin-inline-end: .25rem;
	color: var(--text-muted);
}

@media (hover: hover) and (pointer: fine) {
	:deep(.single-task .handle) {
		display: none;
	}
}

:deep(.tasks:not(.dragging-disabled) .single-task) {
	cursor: grab;
	-webkit-touch-callout: none;
	user-select: none;
	touch-action: manipulation;

	&:active {
		cursor: grabbing;
	}
}

.list-view {
	padding-block-end: 1rem;

	:deep(.card) {
		margin-block-end: 0;
	}
}

.list-view__chips {
	padding-block-start: var(--space-1, 0.25rem);
}
</style>
