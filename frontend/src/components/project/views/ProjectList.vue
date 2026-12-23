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
					@update:modelValue="loadTickets()"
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
					<Nothing v-if="ctaVisible && tickets.length === 0 && !loading">
						{{ $t('project.list.empty') }}
						<ButtonLink
							v-if="(project?.id ?? 0) > 0 && canWrite"
							@click="focusNewTicketInput()"
						>
							{{ $t('project.list.newTicketCta') }}
						</ButtonLink>
					</Nothing>

					<draggable
						v-if="tickets && tickets.length > 0"
						v-model="tickets"
						:group="ticketDragGroup"
						:disabled="!canDragTickets || !isPositionSorting"
						item-key="id"
						tag="ul"
						:component-data="{
							class: {
								tickets: true,
								'dragging-disabled': !canDragTickets || !isPositionSorting
							},
							type: 'transition-group'
						}"
						:animation="100"
						:handle="dragHandle"
						:delay-on-touch-only="!isTouchDevice"
						:delay="isTouchDevice ? 0 : 1000"
						ghost-class="ticket-ghost"
						@start="handleDragStart"
						@end="saveTicketPosition"
					>
						<template #item="{element: t, index}">
							<SingleTicketInProject
								:ref="(el) => setTicketRef(el as InstanceType<typeof SingleTicketInProject> | null, index)"
								:show-list-color="false"
								:can-mark-as-done="canWrite || isPseudoProject"
								:show-priority="isVisible('priority')"
								:show-due-date="isVisible('dueDate')"
								:show-labels="isVisible('labels')"
								:show-assignees="isVisible('assignees')"
								:the-ticket="t"
								:all-tickets="allTickets"
								@ticketUpdated="updateTickets"
							>
								<span
									v-if="canDragTickets && isPositionSorting"
									class="icon handle"
								>
									<Icon icon="grip-lines" />
								</span>
							</SingleTicketInProject>
						</template>
					</draggable>

					<AddTicket
						v-if="!project?.is_archived && canWrite"
						ref="addTicketRef"
						class="list-view__add-ticket d-print-none"
						@ticketsAdded="updateTicketList"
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
import {useUpdateTicketPositionMutation} from '@/client/queries/ticketMutations'
import {ref, computed, nextTick, onMounted, onBeforeUnmount, watch, toRef} from 'vue'
import {draggableFor} from '@/components/base/Draggable'

import ProjectWrapper from '@/components/project/ProjectWrapper.vue'
import ButtonLink from '@/components/misc/ButtonLink.vue'
import AddTicket from '@/components/tickets/AddTicket.vue'
import SingleTicketInProject from '@/components/tickets/partials/SingleTicketInProject.vue'
import FilterPopup from '@/components/project/partials/FilterPopup.vue'
import Nothing from '@/components/misc/Nothing.vue'
import Skeleton from '@/components/misc/Skeleton.vue'
import SortPopup from '@/components/project/partials/SortPopup.vue'
import FilterChips from '@/components/project/partials/FilterChips.vue'
import DisplayPopup from '@/components/project/partials/DisplayPopup.vue'

import {useTicketList, type SortBy} from '@/composables/useTicketList'
import {useDisplayOptions} from '@/composables/useDisplayOptions'
import {useTicketDragToProject} from '@/composables/useTicketDragToProject'
import {useCurrentProject} from '@/composables/useCurrentProject'
import {shouldShowTicketInListView} from '@/composables/useTicketListFiltering'
import {PERMISSIONS as Permissions} from '@/constants/permissions'
import {eventToShortcutString} from '@/helpers/shortcut'
import {calculateItemPosition} from '@/helpers/calculateItemPosition'
import type {TicketResponse} from '@/client/queries/tickets'
import type {ProjectView} from '@/client/generated'
import {isSavedFilterProject} from '@/client/queries/projects'

import {useBaseStore} from '@/stores/base'
import {useTicketDragState} from '@/composables/useTicketDragState'
import {useDelayedLoading} from '@/composables/useDelayedLoading'


const props = defineProps<{
	isLoadingProject: boolean,
	projectId: number,
	viewId: number,
	view: ProjectView,
}>()

const draggable = draggableFor<TicketResponse>()

// Must keep its identity: a new group object mid-drag makes Sortable reject the reorder.
const ticketDragGroup = {name: 'tickets', put: false}

const projectId = toRef(props, 'projectId')

defineOptions({name: 'List'})

const baseStore = useBaseStore()
const {setDraggedTicket} = useTicketDragState()
const {handleTicketDropToProject} = useTicketDragToProject()
const {currentProject: project} = useCurrentProject()

const ctaVisible = ref(false)

const drag = ref(false)

const {
	tickets: allTickets,
	loading,
	isLoadingFirstPage,
	isFetchingNextPage,
	hasMore,
	loadNextPage,
	loadTickets,
	params,
	sortByParam,
	includeSubprojects,
} = useTicketList(
	() => projectId.value,
	() => props.viewId,
	{position: 'asc'},
	() => projectId.value === -1
		? ['comment_count', 'is_unread']
		: ['subtickets', 'comment_count', 'is_unread'],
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

const positionMutation = useUpdateTicketPositionMutation()

const dragTickets = ref<TicketResponse[] | null>(null)
const tickets = computed({
	get: () => dragTickets.value ?? allTickets.value.filter(ticket => shouldShowTicketInListView(ticket, allTickets.value)),
	set: value => { dragTickets.value = value },
})
watch([projectId, () => props.viewId], () => { dragTickets.value = null })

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

const canDragTickets = computed(() => canWrite.value || isSavedFilterProject(project.value))

const isTouchDevice = ref(false)
if (typeof window !== 'undefined') {
	isTouchDevice.value = !window.matchMedia('(hover: hover) and (pointer: fine)').matches
}
const dragHandle = computed(() => isTouchDevice.value ? '.handle' : undefined)

const addTicketRef = ref<typeof AddTicket | null>(null)

function focusNewTicketInput() {
	addTicketRef.value?.focusTicketInput()
}

function updateTicketList() {
	baseStore.setHasTickets(true)
}

function updateTickets() {
	if (projectId.value < 0) void loadTickets()
}

function handleDragStart(e: { item: HTMLElement }) {
	drag.value = true
	dragTickets.value = [...tickets.value]
	const ticketId = parseInt(e.item.dataset.ticketId ?? '', 10)
	const ticket = tickets.value.find(t => t.id === ticketId)

	if (ticket) {
		setDraggedTicket(ticket)
	}
}

async function saveTicketPosition(e: { originalEvent?: MouseEvent, to: HTMLElement, from: HTMLElement, item: HTMLElement, newIndex: number }) {
	drag.value = false
	try {

		// Check if dropped on a sidebar project
		const {moved} = await handleTicketDropToProject(e, (ticket) => {
			// The target project may still be in this list, so let the reload decide.
			if (includeSubprojects.value) {
				return
			}

			tickets.value = tickets.value.filter(t => t.id !== ticket.id)
		})

		if (moved) {
			if (includeSubprojects.value) {
				await loadTickets()
			}
			return
		}

		// If dropped outside this list
		if (e.to !== e.from) {
			return
		}

		// e.newIndex is a DOM index: it counts elements still leaving the transition group, so it can
		// point past the last ticket. The list is already reordered here, so resolve the ticket by its id.
		const movedTicketId = parseInt(e.item.dataset.ticketId ?? '', 10)
		const newIndex = tickets.value.findIndex(t => t.id === movedTicketId)

		if (newIndex === -1) {
			return
		}

		const ticketBefore = tickets.value[newIndex - 1] ?? null
		const ticketAfter = tickets.value[newIndex + 1] ?? null

		const position = calculateItemPosition(
			ticketBefore !== null ? ticketBefore.position : null,
			ticketAfter !== null ? ticketAfter.position : null,
		)

		await positionMutation.mutateAsync({
			position,
			project_view_id: props.viewId,
			ticketId: movedTicketId,
		})
	} catch { /* Mutation reports the error. */ } finally {
		dragTickets.value = null
	}
}

const ticketRefs = ref<(InstanceType<typeof SingleTicketInProject> | null)[]>([])
const focusedIndex = ref(-1)

function setTicketRef(el: InstanceType<typeof SingleTicketInProject> | null, index: number) {
	if (el === null) {
		delete ticketRefs.value[index]
	} else {
		ticketRefs.value[index] = el
	}
}

function focusTicket(index: number) {
	if (index < 0 || index >= tickets.value.length) {
		return
	}

	const ticketRef = ticketRefs.value[index]

	focusedIndex.value = index
	ticketRef?.focus()
}

function handleListNavigation(e: KeyboardEvent) {
	if (e.target instanceof HTMLElement && (e.target.closest('input, textarea, select, [contenteditable="true"]'))) {
		return
	}

	const shortcut = eventToShortcutString(e)
	if (shortcut === 'KeyJ') {
		e.preventDefault()
		focusTicket(Math.min(focusedIndex.value + 1, tickets.value.length - 1))
		return
	}

	if (shortcut === 'KeyK') {
		e.preventDefault()
		if (focusedIndex.value === -1) {
			focusTicket(tickets.value.length - 1)
			return
		}

		if (focusedIndex.value === 0) {
			addTicketRef.value?.focusTicketInput()
			focusedIndex.value = -1
			return
		}

		focusTicket(Math.max(focusedIndex.value - 1, 0))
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
		ticketRefs.value[focusedIndex.value]?.click(e)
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

.tickets {
	display: flex;
	flex-direction: column;
	gap: 0;
	padding: 0;
	margin: 0;
	list-style: none;
}

:deep(.single-ticket) {
	border: 0;
	border-radius: 0;
	border-block-end: 1px solid var(--border-subtle, var(--grey-200));
	background-color: transparent;

	&:hover {
		background-color: var(--surface-elevated, var(--grey-100));
	}
}

/* Keep the last row flush with the inline add row's divider. */
:deep(.single-ticket-wrapper:last-child .single-ticket) {
	border-block-end: 0;
}

.ticket-ghost {
	border-radius: var(--radius-md, #{$radius});
	background: var(--surface-elevated, var(--grey-100));
	border: 2px dashed var(--grey-300);

	* {
		opacity: 0;
	}
}

.list-view__add-ticket {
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

:deep(.single-ticket .handle) {
	cursor: grab;
	margin-inline-end: .25rem;
	color: var(--text-muted);
}

@media (hover: hover) and (pointer: fine) {
	:deep(.single-ticket .handle) {
		display: none;
	}
}

:deep(.tickets:not(.dragging-disabled) .single-ticket) {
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
