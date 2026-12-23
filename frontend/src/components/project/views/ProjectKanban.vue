<template>
	<ProjectWrapper
		class="project-kanban"
		:is-loading-project="isLoadingProject"
		:project-id="projectId"
		:view-id
	>
		<template #header>
			<div class="filter-container">
				<FilterPopup
					v-if="!isSavedFilterProject(project)"
					v-model="params"
					:view
					@update:modelValue="updateFilters"
				/>
				<DisplayPopup
					:model-value="displayOptions"
					:show-order="false"
					@update:modelValue="setDisplayOptions"
				/>
			</div>
		</template>

		<template #default>
			<div class="kanban-view">
				<div
					:class="{'is-dragging': drag || dragBucket}"
					class="kanban kanban-bucket-container"
					:aria-busy="showInitialLoading || undefined"
				>
					<div
						v-if="showInitialLoading && buckets.length === 0"
						class="kanban-skeleton"
						aria-hidden="true"
					>
						<div
							v-for="column in 3"
							:key="column"
							class="kanban-skeleton__column"
						>
							<div class="kanban-skeleton__header">
								<Skeleton
									width="55%"
									height="0.875rem"
									radius="sm"
								/>
								<Skeleton
									width="2rem"
									height="1.125rem"
									radius="full"
								/>
							</div>
							<div class="kanban-skeleton__cards">
								<Skeleton
									v-for="card in 3"
									:key="card"
									height="4.75rem"
									radius="lg"
								/>
							</div>
						</div>
					</div>

					<BucketDraggable
						v-bind="DRAG_OPTIONS"
						:model-value="displayBuckets"
						group="buckets"
						:disabled="!canWrite || newTicketInputFocused || dragLocked"
						tag="ul"
						:item-key="({id}: BucketResponse) => `bucket${id}`"
						:component-data="bucketDraggableComponentData"
						@update:modelValue="updateBuckets"
						@end="updateBucketPosition"
						@start="() => dragBucket = true"
					>
						<template #item="{element: bucket, index: bucketIndex }">
							<li
								class="bucket"
								:class="{
									'is-collapsed': isCollapsed(bucket),
									'is-done-bucket': bucket.id !== 0 && view.done_bucket_id === bucket.id,
									'is-default-bucket': bucket.id !== 0 && view.default_bucket_id === bucket.id,
								}"
								:data-bucket-id="bucket.id"
								:style="{'--bucket-accent': bucket.hex_color ? `#${bucket.hex_color}` : bucketAccent(bucketIndex)}"
							>
								<div
									class="bucket-header"
									@click="() => unCollapseBucket(bucket)"
									@dragenter="() => expandWhileDragging(bucket)"
								>
									<span
										v-if="bucket.hex_color"
										class="bucket-color-dot"
										:style="{backgroundColor: `#${bucket.hex_color}`}"
										aria-hidden="true"
									/>
									<span
										v-if="bucket.id !== 0 && (view.done_bucket_id === bucket.id || view.default_bucket_id === bucket.id)"
										class="bucket-status"
									>
										<span
											v-if="view.done_bucket_id === bucket.id"
											v-tooltip="$t('project.kanban.doneBucketHint')"
											class="bucket-status__dot is-done"
											role="img"
											:aria-label="$t('project.kanban.doneBucket')"
										/>
										<span
											v-if="view.default_bucket_id === bucket.id"
											v-tooltip="$t('project.kanban.defaultBucketHint')"
											class="bucket-status__dot is-default"
											role="img"
											:aria-label="$t('project.kanban.defaultBucket')"
										/>
									</span>
									<h2
										class="title input"
										:contenteditable="(bucketTitleEditable && canWrite && !collapsedBuckets[bucket.id]) ? true : undefined"
										:spellcheck="false"
										@keydown.enter.prevent.stop="!$event.isComposing && ($event.target as HTMLElement).blur()"
										@keydown.esc.prevent.stop="!$event.isComposing && ($event.target as HTMLElement).blur()"
										@blur="saveBucketTitle(bucket.id, ($event.target as HTMLElement).textContent as string)"
										@click="focusBucketTitle"
									>
										{{ bucket.title }}
									</h2>
									<span class="bucket-count">{{ bucket.count }}</span>
									<span
										v-if="bucket.limit > 0 || alwaysShowBucketTicketCount"
										v-tooltip="isBucketFull(bucket) ? $t('project.kanban.bucketLimitReached') : ''"
										:class="{'is-max': isBucketFull(bucket)}"
										class="limit"
									>
										<Icon
											v-if="isBucketFull(bucket)"
											icon="exclamation-circle"
											class="mie-1"
										/>
										{{ bucket.count }}<template v-if="bucket.limit > 0">/{{ bucket.limit }}</template>
										<span
											v-if="isBucketFull(bucket)"
											class="is-sr-only"
										>{{ $t('project.kanban.bucketLimitReachedShort') }}</span>
									</span>
									<Dropdown
										v-if="canWrite && !collapsedBuckets[bucket.id]"
										class="is-right options"
										trigger-icon="ellipsis-v"
										:trigger-label="$t('project.kanban.bucketOptions')"
										@close="() => showSetLimitInput = false"
									>
										<div
											v-if="showSetLimitInput"
											class="field has-addons"
										>
											<div class="control">
												<input
													ref="bucketLimitInputRef"
													v-focus.always
													:value="bucket.limit"
													class="input"
													type="number"
													min="0"
													@keyup.esc="() => showSetLimitInput = false"
													@keyup.enter="() => {setBucketLimit(bucket.id, true); showSetLimitInput = false}"
													@input="setBucketLimit(bucket.id)"
												>
											</div>
											<div class="control">
												<XButton
													v-cy="'setBucketLimit'"
													:aria-label="$t('misc.save')"
													:disabled="bucket.limit < 0"
													:icon="['far', 'save']"
													:shadow="false"
													@click="() => {setBucketLimit(bucket.id, true); showSetLimitInput = false}"
												/>
											</div>
										</div>
										<DropdownItem
											v-else
											@click.stop="showSetLimitInput = true"
										>
											{{
												$t('project.kanban.limit', {limit: bucket.limit > 0 ? bucket.limit : $t('misc.notSet')})
											}}
										</DropdownItem>
										<DropdownItem
											icon="palette"
											@click.stop="() => {
												showBucketColorPicker = showBucketColorPicker === bucket.id ? null : bucket.id
												bucketColorDraft = bucket.hex_color ? `#${bucket.hex_color}` : ''
											}"
										>
											{{ $t('project.kanban.bucketColor') }}
										</DropdownItem>
										<div
											v-if="showBucketColorPicker === bucket.id"
											class="field bucket-color-field"
											@click.stop
										>
											<div class="control">
												<ColorPicker
													v-model="bucketColorDraft"
													:resettable="false"
												/>
											</div>
											<div class="control">
												<XButton
													:aria-label="$t('project.kanban.clearBucketColor')"
													icon="times"
													:shadow="false"
													@click="() => {bucketColorDraft = ''}"
												/>
											</div>
										</div>
										<DropdownItem
											v-tooltip="$t('project.kanban.doneBucketHintExtended')"
											:icon-class="{'has-text-success': bucket.id === view.done_bucket_id}"
											icon="check-double"
											@click.stop="toggleDoneBucket(bucket)"
										>
											{{ $t('project.kanban.doneBucket') }}
										</DropdownItem>
										<DropdownItem
											v-tooltip="$t('project.kanban.defaultBucketHint')"
											:icon-class="{'has-text-primary': bucket.id === view.default_bucket_id}"
											icon="th"
											@click.stop="toggleDefaultBucket(bucket)"
										>
											{{ $t('project.kanban.defaultBucket') }}
										</DropdownItem>
										<DropdownItem
											icon="angles-up"
											@click.stop="() => collapseBucket(bucket)"
										>
											{{ $t('project.kanban.collapse') }}
										</DropdownItem>
										<DropdownItem
											v-tooltip="buckets.length <= 1 ? $t('project.kanban.deleteLast') : ''"
											class="has-text-danger"
											:class="{'is-disabled': buckets.length <= 1}"
											icon-class="has-text-danger"
											icon="trash-alt"
											@click.stop="() => deleteBucketModal(bucket.id)"
										>
											{{ $t('misc.delete') }}
										</DropdownItem>
									</Dropdown>
									<button
										v-if="canWrite && !isCollapsed(bucket)"
										type="button"
										class="bucket-collapse"
										:aria-label="$t('project.kanban.collapse')"
										@click.stop="() => collapseBucket(bucket)"
									>
										<Icon icon="angles-up" />
									</button>
								</div>

								<span
									class="bucket-accent"
									aria-hidden="true"
								/>
								<div
									v-if="canCreateTickets"
									class="bucket-footer"
								>
									<div
										v-if="showNewTicketInput === bucket.id"
										class="field"
									>
										<div
											class="control"
											:class="{'is-loading': showTicketLoading}"
										>
											<input
												v-model="newTicketText"
												v-focus.always
												class="input"
												:disabled="initialLoading || ticketLoading || undefined"
												:placeholder="$t('project.kanban.addTicketPlaceholder')"
												type="text"
												@focusout="toggleShowNewTicketInput(bucket.id)"
												@focusin="() => newTicketInputFocused = true"
												@keyup.enter="addTicketToBucket(bucket.id)"
												@keyup.esc="toggleShowNewTicketInput(bucket.id)"
											>
										</div>
										<p
											v-if="newTicketError[bucket.id] && newTicketText === ''"
											class="help is-danger"
										>
											{{ $t('project.create.addTitleRequired') }}
										</p>
									</div>
									<XButton
										v-else
										v-tooltip="isBucketFull(bucket) ? $t('project.kanban.bucketLimitReached') : ''"
										class="is-fullwidth has-text-centered"
										:shadow="false"
										icon="plus"
										variant="secondary"
										:disabled="isBucketFull(bucket)"
										@click="toggleShowNewTicketInput(bucket.id)"
									>
										{{
											bucket.tickets.length === 0 ? $t('project.kanban.addTicket') : $t('project.kanban.addAnotherTicket')
										}}
									</XButton>
								</div>

								<div class="tickets-scroll">
									<TicketDraggable
										v-bind="DRAG_OPTIONS"
										:handle="ticketDragHandle"
										:delay="isTouchDevice ? 300 : 1000"
										:model-value="bucket.tickets"
										:group="{name: 'tickets', put: shouldAcceptDrop(bucket) && !dragBucket}"
										:disabled="!canWrite || dragLocked"
										:data-bucket-index="bucketIndex"
										tag="ul"
										:item-key="(ticket: TicketResponse) => `bucket${bucket.id}-ticket${ticket.id}`"
										:component-data="getTicketDraggableTicketComponentData(bucket)"
										@update:modelValue="(tickets) => updateTickets(bucket.id, tickets)"
										@start="handleTicketDragStart"
										@end="updateTicketPosition"
									>
										<template #footer>
											<li
												v-if="loadingNextPageBucketId === bucket.id"
												class="bucket-page-skeleton"
												aria-hidden="true"
											>
												<div
													v-for="card in 3"
													:key="card"
													class="bucket-page-skeleton__card"
												>
													<Skeleton
														width="72%"
														height="0.875rem"
														radius="sm"
													/>
													<Skeleton
														width="45%"
														height="0.75rem"
														radius="sm"
													/>
													<Skeleton
														height="2.75rem"
														radius="md"
													/>
												</div>
											</li>
											<li
												v-if="bucket.tickets.length === 0 && !showInitialLoading"
												class="bucket-empty"
												aria-hidden="true"
											>
												<span class="bucket-empty__icon">
													<Icon icon="inbox" />
												</span>
											</li>
										</template>

										<template #item="{element: ticket}">
											<li
												class="ticket-item"
												:class="{'is-pending': pendingTicketId === ticket.id}"
												:data-ticket-id="ticket.id"
												:aria-busy="pendingTicketId === ticket.id || undefined"
											>
												<span
													v-if="canWrite && isTouchDevice"
													class="handle"
													@click="openTicket(ticket)"
													@touchstart.passive="onHandleTouchStart"
													@touchmove.passive="onHandleTouchMove"
												/>
												<KanbanCard
													class="kanban-card"
													:ticket="ticket"
													:project-id="projectId"
													:pending="pendingTicketId === ticket.id"
													:show-due-date="isVisible('dueDate')"
													:show-labels="isVisible('labels')"
													@ticketCompletedRecurring="handleRecurringTicketCompletion"
												/>
											</li>
										</template>
									</TicketDraggable>
									<div
										class="bucket-scrollbar"
										:class="{'is-scrolling': scrollbarScrolling[bucket.id]}"
										aria-hidden="true"
									>
										<span
											:ref="(el) => setScrollbarThumbRef(bucket.id, el)"
											class="bucket-scrollbar__thumb"
											@pointerdown="(event) => onScrollbarThumbPointerDown(bucket.id, event)"
										/>
									</div>
								</div>
							</li>
						</template>
					</BucketDraggable>

					<div
						v-if="canWrite && !initialLoading && buckets.length > 0"
						class="bucket new-bucket"
					>
						<input
							v-if="showNewBucketInput"
							v-model="newBucketTitle"
							v-focus.always
							:class="{'is-loading': showInitialLoading}"
							:disabled="showInitialLoading || undefined"
							class="input"
							:placeholder="$t('project.kanban.addBucketPlaceholder')"
							type="text"
							@blur="() => showNewBucketInput = false"
							@keyup.enter="createNewBucket"
							@keyup.esc="($event.target as HTMLInputElement).blur()"
						>
						<XButton
							v-else
							:shadow="false"
							class="is-transparent is-fullwidth has-text-centered"
							variant="secondary"
							icon="plus"
							@click="() => showNewBucketInput = true"
						>
							{{ $t('project.kanban.addBucket') }}
						</XButton>
					</div>
				</div>

				<Modal
					:enabled="showBucketDeleteModal"
					@close="showBucketDeleteModal = false"
					@submit="deleteBucket()"
				>
					<template #header>
						<span>{{ $t('project.kanban.deleteHeaderBucket') }}</span>
					</template>

					<template #text>
						<p>
							{{ $t('project.kanban.deleteBucketText1') }}<br>
							{{ $t('project.kanban.deleteBucketText2') }}
						</p>
					</template>
				</Modal>
			</div>
		</template>
	</ProjectWrapper>
</template>

<script setup lang="ts">
import {useKanban} from '@/composables/useKanban'
import {bucketHasMore, kanbanKeys, nextBucketPage, type BucketResponse} from '@/client/queries/kanban'
import {removeTicketFromBoard} from '@/client/queries/ticketCache'
import {useUpdateTicketPositionMutation, useMoveTicketMutation} from '@/client/queries/ticketMutations'
import {
	useCreateBucketMutation,
	useDeleteBucketMutation,
	useUpdateBucketMutation,
	useLoadBucketPageMutation,
} from '@/client/queries/kanbanMutations'
import {computed, nextTick, onBeforeUnmount, onMounted, ref, watch, toRef, type ComponentPublicInstance} from 'vue'
import {useQuery, useQueryClient} from '@tanstack/vue-query'
import {useRouter} from 'vue-router'
import {useRouteQuery} from '@vueuse/router'
import {useI18n} from 'vue-i18n'
import {draggableFor} from '@/components/base/Draggable'
import type {SortableEvent} from 'sortablejs'

import {PERMISSIONS as Permissions} from '@/constants/permissions'

import {useQuickAddTicket} from '@/composables/useQuickAddTicket'
import {useDelayedLoading} from '@/composables/useDelayedLoading'
import {useDisplayOptions} from '@/composables/useDisplayOptions'
import {useTicketDragState} from '@/composables/useTicketDragState'
import {useAuthStore} from '@/stores/auth'

import ProjectWrapper from '@/components/project/ProjectWrapper.vue'
import FilterPopup from '@/components/project/partials/FilterPopup.vue'
import DisplayPopup from '@/components/project/partials/DisplayPopup.vue'
import KanbanCard from '@/components/tickets/partials/KanbanCard.vue'
import Dropdown from '@/components/misc/Dropdown.vue'
import DropdownItem from '@/components/misc/DropdownItem.vue'
import ColorPicker from '@/components/input/ColorPicker.vue'
import Skeleton from '@/components/misc/Skeleton.vue'

import {
	type CollapsedBuckets,
	getCollapsedBucketState,
	saveCollapsedBucketState,
} from '@/helpers/saveCollapsedBucketState'
import {calculateItemPosition} from '@/helpers/calculateItemPosition'
import {ticketRoute} from '@/helpers/ticket'

import {getSavedFilterIdFromProjectId, isSavedFilterProject} from '@/client/queries/projects'
import {savedFilterQuery} from '@/client/queries/savedFilters'
import {useCurrentProject} from '@/composables/useCurrentProject'
import {useTicketDragToProject} from '@/composables/useTicketDragToProject'
import type {TicketFilterParams, TicketResponse} from '@/client/queries/tickets'
import type {ProjectView} from '@/client/generated'
import {createProjectViewUpdate, useUpdateProjectViewMutation} from '@/client/queries/projectViews'

const props = defineProps<{
	isLoadingProject: boolean,
	projectId: number,
	viewId: number,
	view: ProjectView,
}>()
const BucketDraggable = draggableFor<BucketResponse>()
const TicketDraggable = draggableFor<TicketResponse>()

const projectId = toRef(props, 'projectId')

const DRAG_OPTIONS = {
	// sortable options
	animation: 150,
	ghostClass: 'ghost',
	dragClass: 'ticket-dragging',
	delayOnTouchOnly: true,
	delay: 1000,
	// With native drag sortable leaves the board to the browser's auto-scroll: Chrome's edge zone is ~20px, Firefox has none.
	forceAutoScrollFallback: true,
	scrollSensitivity: 100,
} as const

const MIN_SCROLL_HEIGHT_PERCENT = 0.25

// One accent per column, cycled from the semantic palette so both themes keep their contrast.
const BUCKET_ACCENTS = [
	'var(--accent-primary)',
	'var(--status-info)',
	'var(--status-success)',
	'var(--status-warning)',
	'var(--status-danger)',
]
const bucketAccent = (index: number) => BUCKET_ACCENTS[index % BUCKET_ACCENTS.length]

const {t} = useI18n({useScope: 'global'})
const isCurrentProject = ({projectId: id}: {projectId: number}) => projectId.value === id
const updateDefaultBucket = useUpdateProjectViewMutation(t('project.kanban.defaultBucketSavedSuccess'), isCurrentProject)
const updateDoneBucket = useUpdateProjectViewMutation(t('project.kanban.doneBucketSavedSuccess'), isCurrentProject)

const {createNewTicket, isLoading: quickAddLoading} = useQuickAddTicket()
const {setDraggedTicket} = useTicketDragState()
const authStore = useAuthStore()

const alwaysShowBucketTicketCount = computed(() => authStore.settings.frontend_settings.always_show_bucket_ticket_count)
const {options: displayOptions, isVisible, setOptions: setDisplayOptions} = useDisplayOptions()
const {handleTicketDropToProject} = useTicketDragToProject()
const positionMutation = useUpdateTicketPositionMutation()
const moveMutation = useMoveTicketMutation()
// A second drag while the first drop is still saving would race its optimistic snapshot.
const dragLocked = computed(() => moveMutation.isPending.value || positionMutation.isPending.value)

const savedFilter = useQuery(computed(() => savedFilterQuery(getSavedFilterIdFromProjectId(projectId.value)))).data

const ticketContainerRefs = ref<{ [id: number]: HTMLElement }>({})
const bucketLimitInputRef = ref<HTMLInputElement | null>(null)

const drag = ref(false)
const dragBucket = ref(false)
const sourceBucket = ref(0)
const pendingTicketId = ref<number | null>(null)

const showBucketDeleteModal = ref(false)
const bucketToDelete = ref(0)
const bucketTitleEditable = ref(false)

const newTicketText = ref('')
const showNewTicketInput = ref<number | null>(null)

const newBucketTitle = ref('')
const showNewBucketInput = ref(false)
const newTicketError = ref<{ [id: number]: boolean }>({})
const newTicketInputFocused = ref(false)

const showSetLimitInput = ref(false)
const showBucketColorPicker = ref<number | null>(null)
const bucketColorDraft = ref('')
const collapsedBuckets = ref<CollapsedBuckets>({})
const dragExpandedBuckets = ref(new Set<number>())

// URL-synchronized filter parameters
const filter = useRouteQuery('filter')
const s = useRouteQuery('s')

const params = ref<TicketFilterParams>({
	sort_by: [],
	order_by: [],
	filter: '',
	filter_include_nulls: false,
	q: '',
})

watch([filter, s], ([filterValue, sValue]) => {
	params.value.filter = String(filterValue ?? '')
	params.value.q = String(sValue ?? '')
}, { immediate: true })

function updateFilters(newParams: TicketFilterParams) {
	// Update all params
	params.value = { ...newParams }
	
	// Sync only filter and s to URL
	filter.value = newParams.filter || undefined
	s.value = newParams.q || undefined
}

const getTicketDraggableTicketComponentData = computed(() => (bucket: BucketResponse) => {
	return {
		ref: (el: HTMLElement) => setTicketContainerRef(bucket.id, el),
		onScroll: (event: Event) => handleTicketContainerScroll(bucket.id, event.target as HTMLElement),
		type: 'transition-group',
		name: !drag.value ? 'move-card' : null,
		class: [
			'tickets',
			{'dragging-disabled': !canWrite.value},
		],
	}
})

const bucketDraggableComponentData = computed(() => ({
	type: 'transition-group',
	name: !dragBucket.value ? 'move-bucket' : null,
	class: [
		'kanban-bucket-container',
		{'dragging-disabled': !canWrite.value},
	],
}))
const {currentProject: project} = useCurrentProject()
const canWrite = computed(() =>
	typeof project.value?.max_permission === 'number' &&
	project.value.max_permission > Permissions.READ &&
	props.view.bucket_configuration_mode === 'manual',
)
const canCreateTickets = computed(() => canWrite.value && projectId.value > 0)

const isTouchDevice = ref(false)
if (typeof window !== 'undefined') {
	isTouchDevice.value = !window.matchMedia('(hover: hover) and (pointer: fine)').matches
}
const ticketDragHandle = computed(() => isTouchDevice.value ? '.handle' : undefined)

const router = useRouter()
const touchStartY = ref(0)

function openTicket(ticket: TicketResponse) {
	router.push(ticketRoute(ticket))
}

function onHandleTouchStart(e: TouchEvent) {
	touchStartY.value = e.touches[0].clientY
}

function onHandleTouchMove(e: TouchEvent) {
	if (drag.value) return

	const currentY = e.touches[0].clientY
	const deltaY = touchStartY.value - currentY
	const scrollContainer = (e.target as HTMLElement).closest('.tickets') as HTMLElement | null
	if (scrollContainer) {
		scrollContainer.scrollTop += deltaY
		touchStartY.value = currentY
	}
}

const boardParams = computed(() => ({...params.value, filter_timezone: authStore.settings.timezone}))
const board = useKanban(projectId, () => props.viewId, boardParams)
const queryClient = useQueryClient()
const buckets = board.buckets

// The default bucket is the backlog: it always reads in ticket-code order,
// smallest first, regardless of the stored drag order. The other buckets keep
// their manual (drag) order.
const displayBuckets = computed<BucketResponse[]>(() => {
	const defaultId = props.view?.default_bucket_id
	if (!defaultId) {
		return buckets.value
	}
	return buckets.value.map(bucket => (
		bucket.id === defaultId && (bucket.tickets?.length ?? 0) > 1
			? {...bucket, tickets: [...bucket.tickets ?? []].sort((a, b) => (a.index ?? 0) - (b.index ?? 0))}
			: bucket
	))
})
const createBucketMutation = useCreateBucketMutation()
const deleteBucketMutation = useDeleteBucketMutation(t('project.kanban.deleteBucketSuccess'))
const updateBucketMutation = useUpdateBucketMutation()
const saveBucketTitleMutation = useUpdateBucketMutation(t('project.kanban.bucketTitleSavedSuccess'))
const saveBucketLimitMutation = useUpdateBucketMutation(t('project.kanban.bucketLimitSavedSuccess'))
const bucketPageMutation = useLoadBucketPageMutation()
const getBucketById = (id: number) => buckets.value.find(bucket => bucket.id === id)

type BucketPatch = {id: number} & Partial<Pick<BucketResponse, 'title' | 'limit' | 'position' | 'hex_color'>>

// The update is a PUT: the fields the caller does not touch come from the cached bucket.
function updateBucket(patch: BucketPatch, mutation = updateBucketMutation) {
	const cached = getBucketById(patch.id)
	if (!cached) return
	return mutation.mutateAsync({
		project: projectId.value,
		view: props.viewId,
		bucket: {title: cached.title, limit: cached.limit, position: cached.position, hex_color: cached.hex_color ?? '', ...patch},
	})
}
const initialLoading = board.isLoading
const projectIdWithFallback = computed<number>(() => project.value?.id || projectId.value)

const ticketLoading = computed(() => quickAddLoading.value || positionMutation.isPending.value)
const showInitialLoading = useDelayedLoading(initialLoading)
const showTicketLoading = useDelayedLoading(() => initialLoading.value || ticketLoading.value)

watch(
	projectId,
	id => {
		if (!id) {
			return
		}
		collapsedBuckets.value = getCollapsedBucketState(id)
	},
	{immediate: true},
)

function setTicketContainerRef(id: number, el: HTMLElement) {
	if (!el) return
	ticketContainerRefs.value[id] = el
}

// The buckets hide their native scrollbar (it would eat card width), so a thin
// overlay thumb is drawn instead: it shows on hover or while scrolling and
// hides again once the scrolling stops.
const BUCKET_SCROLLBAR_IDLE_MS = 2000
const scrollbarThumbRefs = ref<{ [id: number]: HTMLElement }>({})
const scrollbarScrolling = ref<{ [id: number]: boolean }>({})
const scrollbarIdleTimers: { [id: number]: ReturnType<typeof setTimeout> } = {}

function setScrollbarThumbRef(id: number, el: Element | ComponentPublicInstance | null) {
	if (!(el instanceof HTMLElement)) {
		delete scrollbarThumbRefs.value[id]
		return
	}
	scrollbarThumbRefs.value[id] = el
}

function updateBucketScrollbar(id: number) {
	const container = ticketContainerRefs.value[id]
	const thumb = scrollbarThumbRefs.value[id]
	if (!container || !thumb) return
	const wrapper = thumb.parentElement as HTMLElement
	const {scrollTop, scrollHeight, clientHeight} = container
	const overflowing = scrollHeight > clientHeight + 1
	wrapper.classList.toggle('is-overflowing', overflowing)
	if (!overflowing) return

	const trackHeight = wrapper.clientHeight
	const thumbHeight = Math.max(24, Math.round(clientHeight / scrollHeight * trackHeight))
	const maxOffset = trackHeight - thumbHeight
	const offset = Math.round(scrollTop / (scrollHeight - clientHeight) * maxOffset)
	thumb.style.blockSize = `${thumbHeight}px`
	thumb.style.insetBlockStart = `${offset}px`

	scrollbarScrolling.value = {...scrollbarScrolling.value, [id]: true}
	clearTimeout(scrollbarIdleTimers[id])
	scrollbarIdleTimers[id] = setTimeout(() => {
		scrollbarScrolling.value = {...scrollbarScrolling.value, [id]: false}
	}, BUCKET_SCROLLBAR_IDLE_MS)
}

function onScrollbarThumbPointerDown(bucketId: number, event: PointerEvent) {
	const container = ticketContainerRefs.value[bucketId]
	const thumb = scrollbarThumbRefs.value[bucketId]
	if (!container || !thumb || event.button !== 0) return
	event.preventDefault()
	const track = thumb.parentElement as HTMLElement
	const pixelsPerTrackPixel = container.scrollHeight / track.clientHeight
	const startY = event.clientY
	const startScrollTop = container.scrollTop
	thumb.setPointerCapture(event.pointerId)
	thumb.classList.add('is-dragging')
	const onMove = (moveEvent: PointerEvent) => {
		container.scrollTop = startScrollTop + (moveEvent.clientY - startY) * pixelsPerTrackPixel
	}
	const onUp = () => {
		thumb.classList.remove('is-dragging')
		thumb.removeEventListener('pointermove', onMove)
		thumb.removeEventListener('pointerup', onUp)
		thumb.removeEventListener('pointercancel', onUp)
	}
	thumb.addEventListener('pointermove', onMove)
	thumb.addEventListener('pointerup', onUp)
	thumb.addEventListener('pointercancel', onUp)
}

// Keep thumb geometry in sync when tickets are added, loaded or collapsed.
watch([() => board.data.value, collapsedBuckets], () => {
	void nextTick(() => {
		Object.keys(ticketContainerRefs.value).forEach(id => updateBucketScrollbar(Number(id)))
	})
}, {flush: 'post'})

function handleWindowResize() {
	Object.keys(ticketContainerRefs.value).forEach(id => updateBucketScrollbar(Number(id)))
}
onMounted(handleWindowResize)
window.addEventListener('resize', handleWindowResize)
onBeforeUnmount(() => {
	window.removeEventListener('resize', handleWindowResize)
	Object.values(scrollbarIdleTimers).forEach(clearTimeout)
})

function handleTicketContainerScroll(id: number, el: HTMLElement) {
	if (!el) {
		return
	}
	updateBucketScrollbar(id)
	const scrollTopMax = el.scrollHeight - el.clientHeight
	const threshold = el.scrollTop + el.scrollTop * MIN_SCROLL_HEIGHT_PERCENT
	if (scrollTopMax > threshold) {
		return
	}
	loadNextBucketPage(id)?.catch(() => { /* Mutation reports the error. */ })
}

// The bucket whose next page is currently loading, so its skeleton cards can show.
const loadingNextPageBucketId = ref<number | null>(null)

function loadNextBucketPage(id: number) {
	// Mid-drag the copy in `buckets` is one ticket short, which would look like a missing page.
	const bucket = board.data.value?.buckets.find(item => item.id === id)
	if (bucketPageMutation.isPending.value || !bucket || !bucketHasMore(bucket)) return
	loadingNextPageBucketId.value = id
	return bucketPageMutation.mutateAsync({
		project: projectId.value,
		view: props.viewId,
		params: boardParams.value,
		bucket: id,
		page: nextBucketPage(bucket),
	}).finally(() => {
		if (loadingNextPageBucketId.value === id) loadingNextPageBucketId.value = null
	})
}

const loadedTicketCount = (id: number) => board.data.value?.buckets.find(bucket => bucket.id === id)?.tickets.length ?? 0

// A bucket without a scrollbar, e.g. after moving its tickets out, never fires the scroll that loads more.
let fillingBuckets = false
async function fillUnderfilledBuckets() {
	if (fillingBuckets) return
	fillingBuckets = true
	// A count the server can't satisfy would otherwise load forever.
	const exhausted = new Set<number>()
	try {
		while (!drag.value) {
			await nextTick()
			const bucket = board.data.value?.buckets.find(item => {
				const el = ticketContainerRefs.value[item.id]
				return el
					&& !exhausted.has(item.id)
					&& !collapsedBuckets.value[item.id]
					&& bucketHasMore(item)
					&& el.scrollHeight <= el.clientHeight
			})
			if (!bucket) return
			const before = loadedTicketCount(bucket.id)
			const load = loadNextBucketPage(bucket.id)
			if (!load) return
			await load
			if (loadedTicketCount(bucket.id) <= before) exhausted.add(bucket.id)
		}
	} catch { /* Mutation reports the error. */ } finally {
		fillingBuckets = false
	}
}
watch([() => board.data.value, drag], fillUnderfilledBuckets, {flush: 'post'})

function updateTickets(bucketId: number, tickets: BucketResponse['tickets']) {
	if (!board.dragBuckets.value) board.startDrag()
	board.dragBuckets.value = board.dragBuckets.value!.map(bucket => bucket.id === bucketId
		? {...bucket, tickets}
		: bucket)
}

// Sortable ignores the last dragover right after it swaps within the source list (its global
// `_silent` flag), so a quick release can report the source list while the pointer is over another bucket.
let lastDragPoint: {x: number, y: number} | null = null

function trackDragPoint(event: DragEvent) {
	lastDragPoint = {x: event.clientX, y: event.clientY}
}

function bucketIndexAtLastDragPoint(): number | undefined {
	if (lastDragPoint === null) return undefined
	const list = document.elementFromPoint(lastDragPoint.x, lastDragPoint.y)?.closest<HTMLElement>('.tickets[data-bucket-index]')
	return list ? Number(list.dataset.bucketIndex) : undefined
}

async function updateTicketPosition(e: SortableEvent & {originalEvent?: MouseEvent}) {
	const project = projectId.value
	const view = props.viewId
	const ticketId = Number(e.item.dataset.ticketId)
	pendingTicketId.value = Number.isFinite(ticketId) ? ticketId : null
	drag.value = false
	dragExpandedBuckets.value.clear()
	document.removeEventListener('dragover', trackDragPoint, true)
	const pointedBucketIndex = bucketIndexAtLastDragPoint()
	lastDragPoint = null
	try {
		const {moved} = await handleTicketDropToProject(e, ticket => {
			// A moved ticket stays in a pseudo-project board (favorites, saved filters) until the board is re-read.
			if (project < 0) {
				removeTicketFromBoard(queryClient, kanbanKeys.board(project, view, boardParams.value), ticket.id)
			}
		})
		if (moved) return
		const sourceIndex = Number(e.from.dataset.bucketIndex)
		const reportedIndex = Number(e.to.dataset.bucketIndex)
		const droppedAcross = reportedIndex === sourceIndex
			&& pointedBucketIndex !== undefined
			&& pointedBucketIndex !== sourceIndex
			&& buckets.value[pointedBucketIndex] !== undefined
		const bucket = buckets.value[droppedAcross ? pointedBucketIndex : reportedIndex]
		const sourceTicket = buckets.value[sourceIndex]?.tickets.find(ticket => ticket.id === ticketId)
		if (!bucket) return
		let index = bucket.tickets.findIndex(ticket => ticket.id === ticketId)
		if (droppedAcross) {
			// Not in the target list yet: append after its last ticket.
			if (!sourceTicket) return
			index = bucket.tickets.length
		}
		if (index < 0) return
		const ticket = droppedAcross ? sourceTicket! : bucket.tickets[index]
		const before = bucket.tickets[index - 1]
		const after = droppedAcross ? undefined : bucket.tickets[index + 1]
		if (bucket.id !== sourceBucket.value) {
			const result = await moveMutation.mutateAsync({project, view, bucket: bucket.id, ticket})
			if (result.bucket_id !== undefined && result.bucket_id !== bucket.id) return
		}
		await positionMutation.mutateAsync({
			ticketId: ticket.id,
			project_view_id: view,
			position: calculateItemPosition(before?.position ?? null, after?.position ?? null),
		})

		// Dropping at the top gives position 0, which the next ticket may already have.
		if (index === 0 && after?.position === 0) {
			const afterAfter = bucket.tickets[index + 2]
			await positionMutation.mutateAsync({
				ticketId: after.id,
				project_view_id: view,
				position: calculateItemPosition(0, afterAfter?.position ?? null),
			})
		}
	} catch { return } finally {
		pendingTicketId.value = null
		board.endDrag()
	}
}

function toggleShowNewTicketInput(bucketId: number) {
	if (initialLoading.value || ticketLoading.value) {
		return
	}
	showNewTicketInput.value = showNewTicketInput.value === bucketId 
		? null
		: bucketId
	newTicketInputFocused.value = false
}

async function addTicketToBucket(bucketId: number) {
	if (newTicketText.value === '') {
		newTicketError.value[bucketId] = true
		return
	}
	newTicketError.value[bucketId] = false

	await createNewTicket({
		title: newTicketText.value,
		bucket_id: bucketId,
		project_id: projectIdWithFallback.value,
	})
	newTicketText.value = ''
	scrollTicketContainerToTop(bucketId)

	const bucket = getBucketById(bucketId)
	if (bucket && isBucketFull(bucket)) {
		toggleShowNewTicketInput(bucketId)
	}
}

function scrollTicketContainerToTop(bucketId: number) {
	const bucketEl = ticketContainerRefs.value[bucketId]
	if (!bucketEl) {
		return
	}
	bucketEl.scrollTop = 0
}

async function createNewBucket() {
	if (newBucketTitle.value === '') {
		return
	}

	await createBucketMutation.mutateAsync({
		project: projectId.value,
		view: props.viewId,
		bucket: {title: newBucketTitle.value},
	})
	newBucketTitle.value = ''
}

function deleteBucketModal(bucketId: number) {
	if (buckets.value.length <= 1) {
		return
	}

	bucketToDelete.value = bucketId
	showBucketDeleteModal.value = true
}

async function deleteBucket() {
	try {
		await deleteBucketMutation.mutateAsync({
			project: projectId.value,
			view: props.viewId,
			bucket: bucketToDelete.value,
		})
	} finally {
		showBucketDeleteModal.value = false
	}
}

/** This little helper allows us to drag a bucket around at the title without focusing on it right away. */
async function focusBucketTitle(e: Event) {
	bucketTitleEditable.value = true
	await nextTick()
	const target = e.target as HTMLInputElement
	target.focus()
}

async function saveBucketTitle(bucketId: number, bucketTitle: string) {
	
	const bucket = getBucketById(bucketId)
	if (bucket?.title === bucketTitle) {
		bucketTitleEditable.value = false
		return
	}
	
	await updateBucket({
		id: bucketId,
		title: bucketTitle,
	}, saveBucketTitleMutation)
	bucketTitleEditable.value = false
}

function updateBuckets(value: BucketResponse[]) {
	// (1) buckets get updated in store and tickets positions get invalidated
	board.dragBuckets.value = value
}

function handleRecurringTicketCompletion() {
	// Only reload if we're in a saved filter and the filter contains date fields
	if (!isSavedFilterProject(project.value)) {
		return
	}

	const savedFilterQueryString = savedFilter.value?.filters.filter ?? ''
	const filterContainsDateFields = savedFilterQueryString.includes('due_date') ||
		savedFilterQueryString.includes('start_date') ||
		savedFilterQueryString.includes('end_date')
		
	if (filterContainsDateFields) {
		// Reload the kanban board to refresh tickets that now match/don't match the filter
		board.refetch()
	}
}

// TODO: fix type
async function updateBucketPosition(e: { item: HTMLElement }) {
	// (2) bucket positon is changed
	dragBucket.value = false

	// Sortable reports a DOM index which can point past the last bucket, for example while a
	// deleted bucket is still leaving the transition group. The buckets are already updated here.
	const movedBucketId = parseInt(e.item.dataset.bucketId ?? '', 10)
	const bucketIndex = buckets.value.findIndex(b => b.id === movedBucketId)

	if (bucketIndex === -1) {
		board.endDrag()
		return
	}

	const bucketBefore = buckets.value[bucketIndex - 1] ?? null
	const bucketAfter = buckets.value[bucketIndex + 1] ?? null

	try {
		await updateBucket({
			id: movedBucketId,
			position: calculateItemPosition(
				bucketBefore !== null ? bucketBefore.position : null,
				bucketAfter !== null ? bucketAfter.position : null,
			),
		})
	} catch { /* Mutation reports the error. */ } finally { board.endDrag() }
}

async function saveBucketLimit(bucketId: number, limit: number) {
	if (limit < 0) {
		return
	}

	await updateBucket({
		id: bucketId,
		limit,
	}, saveBucketLimitMutation)
}

const setBucketLimitCancel = ref<ReturnType<typeof setTimeout> | null>(null)

// Picking a color saves it immediately: the color picker only shows a
// clear control, so the draft is pushed to the API whenever it changes.
// A short debounce keeps dragging the picker from spamming requests.
const saveBucketColorCancel = ref<ReturnType<typeof setTimeout> | null>(null)

watch(bucketColorDraft, (draft) => {
	const bucketId = showBucketColorPicker.value
	if (bucketId === null) {
		return
	}
	const hex = draft.trim().replace(/^#/, '')
	const bucket = board.data.value?.buckets.find(b => b.id === bucketId)
	if ((bucket?.hex_color ?? '') === hex) {
		return
	}
	if (saveBucketColorCancel.value !== null) {
		clearTimeout(saveBucketColorCancel.value)
	}
	saveBucketColorCancel.value = setTimeout(saveBucketColor, 600, bucketId)
})

async function saveBucketColor(bucketId: number) {
	let hex = bucketColorDraft.value.trim()
	if (hex.startsWith('#')) {
		hex = hex.slice(1)
	}
	if (hex !== '' && !/^[0-9a-fA-F]{3}([0-9a-fA-F]{3})?$/.test(hex)) {
		return
	}
	await updateBucket({id: bucketId, hex_color: hex}, updateBucketMutation)
}

async function setBucketLimit(bucketId: number, now: boolean = false) {
	const limit = parseInt(bucketLimitInputRef.value?.value || '')

	if (setBucketLimitCancel.value !== null) {
		clearTimeout(setBucketLimitCancel.value)
	}

	if (now) {
		return saveBucketLimit(bucketId, limit)
	}

	setBucketLimitCancel.value = setTimeout(saveBucketLimit, 2500, bucketId, limit)
}

function isBucketFull(bucket: BucketResponse) {
	return bucket.limit > 0 && bucket.count >= bucket.limit
}

function shouldAcceptDrop(bucket: BucketResponse) {
	return (
		// When dragging from a bucket who has its limit reached, dragging should still be possible
		bucket.id === sourceBucket.value ||
		// If there is no limit set, dragging & dropping should always work
		bucket.limit === 0 ||
		// Disallow dropping to buckets which have their limit reached
		bucket.count < bucket.limit
	)
}

function dragstart(bucket: BucketResponse) {
	drag.value = true
	sourceBucket.value = bucket.id
}

function handleTicketDragStart(e: SortableEvent) {
	lastDragPoint = null
	document.addEventListener('dragover', trackDragPoint, true)
	const ticketId = Number(e.item.dataset.ticketId)
	const bucketIndex = Number(e.from.dataset.bucketIndex)
	const bucket = buckets.value[bucketIndex]
	const ticket = bucket?.tickets.find(t => t.id === ticketId)

	if (ticket) {
		board.startDrag()
		setDraggedTicket(ticket)
	}
	dragstart(bucket)
}

function toggleDefaultBucket(bucket: BucketResponse) {
	const currentView = props.view
	if (!currentView.id) {
		return
	}
	const defaultBucketId = currentView.default_bucket_id === bucket.id
		? 0
		: bucket.id

	updateDefaultBucket.mutate({
		projectId: projectId.value,
		viewId: currentView.id,
		view: createProjectViewUpdate({...currentView, default_bucket_id: defaultBucketId}),
	})
}

function toggleDoneBucket(bucket: BucketResponse) {
	const currentView = props.view
	if (!currentView.id) {
		return
	}
	const doneBucketId = currentView.done_bucket_id === bucket.id
		? 0
		: bucket.id

	updateDoneBucket.mutate({
		projectId: projectId.value,
		viewId: currentView.id,
		view: createProjectViewUpdate({...currentView, done_bucket_id: doneBucketId}),
	})
}

function collapseBucket(bucket: BucketResponse) {
	collapsedBuckets.value[bucket.id] = true
	saveCollapsedBucketState(projectIdWithFallback.value, collapsedBuckets.value)
}

function isCollapsed(bucket: BucketResponse) {
	return collapsedBuckets.value[bucket.id] && !dragExpandedBuckets.value.has(bucket.id)
}

// Collapsed buckets hide their ticket list, leaving nothing to drop on.
function expandWhileDragging(bucket: BucketResponse) {
	if (drag.value && collapsedBuckets.value[bucket.id]) {
		dragExpandedBuckets.value.add(bucket.id)
	}
}

function unCollapseBucket(bucket: BucketResponse) {
	if (!collapsedBuckets.value[bucket.id]) {
		return
	}

	collapsedBuckets.value[bucket.id] = false
	saveCollapsedBucketState(projectIdWithFallback.value, collapsedBuckets.value)
}
</script>

<style lang="scss" scoped>
.control.is-loading {
  &::after {
    inset-block-start: 30%;
    inset-inline-end: 50%;
    transform: translate(-50%, 0);

	--loader-border-color: var(--grey-500);
  }
}

// Inline bucket color editing inside the bucket options dropdown.
.bucket-color-field {
	display: flex;
	align-items: center;
	gap: .5rem;
	padding: .5rem .75rem;

	:deep(.color-picker-container) {
		inline-size: 100%;
		justify-content: flex-start;
	}
}
</style>


<style lang="scss">
$bucket-width: 300px;
$bucket-header-height: 60px;
$bucket-right-margin: 1rem;
$crazy-height-calculation: '100vh - 4.5rem - 1.5rem - 1rem - 1.5rem - 11px';
$filter-container-height: '1rem - #{$switch-view-height}';

// Pin the kanban board to the viewport: the page itself never scrolls —
// each bucket scrolls its own tickets and the board scrolls horizontally.
// The app content's top padding is trimmed to a slim gap on this view so
// the board gets the vertical space back.
@media screen and (min-width: $bp-laptop) {
	.app-content:has(.project-kanban) {
		padding-block-start: calc(var(--topbar-height, #{$navbar-height}) + .5rem);
	}
}

.project-kanban {
	@media screen and (min-width: $bp-laptop) {
		display: flex;
		flex-direction: column;
		// Fill exactly the space below the slim top gap, so no page-level
		// scrollbar appears.
		block-size: calc(100dvh - var(--topbar-height, #{$navbar-height}) - .5rem);
	}

	.project-header,
	.filter-container {
		flex-shrink: 0;
	}

	.kanban-view {
		display: flex;
		flex-direction: column;
		flex: 1 1 auto;
		min-block-size: 0;
	}

	// Inside the pinned shell the board stretches instead of using the
	// fragile viewport height calculation.
	.kanban {
		flex: 1 1 auto;
		min-block-size: 0;
		block-size: auto;
	}
}

.kanban {
	overflow-x: auto;
	overflow-y: hidden;
	block-size: calc(#{$crazy-height-calculation});
	margin: 0 -1.5rem;
	padding: 0 1.5rem .5rem;
	scrollbar-color: var(--grey-300) transparent;

	&:focus, .bucket .tickets:focus {
		box-shadow: none;
	}

	&.is-dragging {
		cursor: grabbing;
		user-select: none;

		.bucket .tickets .ticket,
		.bucket .ticket-item {
			cursor: grabbing;
		}

		.bucket .ticket {
			transition: none;
		}
	}

	@media screen and (max-width: $tablet) {
		block-size: calc(#{$crazy-height-calculation} - #{$filter-container-height} + 9px);
		scroll-snap-type: x mandatory;
		margin: 0 -0.5rem;
		padding-inline: .5rem;

		// Snapping undoes sortable's small auto-scroll steps, so the board never scrolls while dragging.
		&.is-dragging {
			scroll-snap-type: none;
		}
	}

	&-bucket-container {
		display: flex;
		list-style: none;
	}

	.ghost {
		position: relative;
		border-radius: var(--radius-lg);
		background-color: color-mix(in srgb, var(--accent-primary) 8%, transparent);

		* {
			opacity: 0;
		}

		&::after {
			content: '';
			position: absolute;
			display: block;
			inset-block-start: 0.25rem;
			inset-inline-end: 0.5rem;
			inset-block-end: 0.25rem;
			inset-inline-start: 0.5rem;
			border: 2px dashed var(--accent-primary);
			border-radius: var(--radius-lg);
			background-color: color-mix(in srgb, var(--accent-primary) 6%, transparent);
			opacity: .8;
		}
	}

	.kanban-skeleton {
		display: flex;
		align-items: flex-start;
		gap: $bucket-right-margin;
		flex-shrink: 0;

		&__column {
			display: flex;
			flex-direction: column;
			gap: var(--space-3, .75rem);
			inline-size: $bucket-width;
			flex-shrink: 0;
			padding: var(--space-3, .75rem);
			border: 1px solid var(--border-subtle);
			border-radius: var(--radius-lg);
			background-color: var(--surface-primary);
		}

		&__header {
			display: flex;
			align-items: center;
			justify-content: space-between;
			gap: var(--space-2, .5rem);
		}

		&__cards {
			display: flex;
			flex-direction: column;
			gap: var(--space-2, .5rem);
		}
	}

	.bucket {
		position: relative;
		display: flex;
		flex-direction: column;
		inline-size: $bucket-width;
		max-block-size: 100%;
		min-block-size: 20px;
		margin: 0 $bucket-right-margin 0 0;
		border: 1px solid color-mix(in srgb, var(--bucket-accent, var(--accent-primary)) 45%, transparent);
		border-radius: var(--radius-lg);
		background-color: color-mix(in srgb, var(--surface-primary) 55%, var(--bg-app));
		overflow: hidden; // Make sure the edges are always rounded
		transition:
			border-color var(--transition-fast, 120ms ease),
			box-shadow var(--transition-fast, 120ms ease),
			background-color var(--transition-fast, 120ms ease);

		&:has(.ghost) {
			border-color: color-mix(in srgb, var(--accent-primary) 55%, var(--border-subtle));
			background-color: color-mix(in srgb, var(--accent-primary) 5%, var(--surface-primary));
			box-shadow: 0 0 0 1px color-mix(in srgb, var(--accent-primary) 25%, transparent);
		}

		@media screen and (max-width: $tablet) {
			scroll-snap-align: center;
		}

		&.is-done-bucket {
			border-color: color-mix(in srgb, var(--status-success) 45%, var(--border-subtle));
		}

		&.is-default-bucket {
			border-color: color-mix(in srgb, var(--accent-primary) 45%, var(--border-subtle));
		}

		.tickets-scroll {
			position: relative;
			flex: 1 1 auto;
			min-block-size: 2.75rem;
			display: flex;
		}

		.tickets {
			flex: 1 1 auto;
			min-block-size: 2.75rem;
			overflow: hidden auto;
			list-style: none;
			margin: 0;
			padding: 0;

			// The native scrollbar would eat card width even while hidden, so it is
			// removed entirely; the overlay thumb below replaces it.
			scrollbar-width: none;

			&::-webkit-scrollbar {
				display: none;
			}
		}

		.bucket-scrollbar {
			position: absolute;
			inset-block: 0;
			inset-inline-end: 0;
			inline-size: 10px;
			opacity: 0;
			pointer-events: none;
			transition: opacity var(--transition-fast, 120ms ease);

			// Without overflow there is nothing to scroll, so the thumb must not
			// block clicks on the cards under it.
			&:not(.is-overflowing) {
				visibility: hidden;
			}

			.bucket:hover &,
			.bucket:focus-within &,
			&.is-scrolling {
				opacity: 1;
			}

			&__thumb {
				position: absolute;
				inset-inline-end: 1px;
				inline-size: 4px;
				pointer-events: auto;
				min-block-size: 24px;
				border-radius: 999px;
				background-color: color-mix(in srgb, var(--grey-400) 55%, transparent);
				cursor: grab;
				touch-action: none;

				&.is-dragging {
					background-color: color-mix(in srgb, var(--grey-500) 70%, transparent);
					cursor: grabbing;
				}
			}
		}

		.bucket-page-skeleton {
			display: flex;
			flex-direction: column;
			gap: .5rem;
			padding-block: .25rem .5rem;
			padding-inline: .5rem;
			list-style: none;

			&__card {
				display: flex;
				flex-direction: column;
				gap: .375rem;
				padding: .75rem;
				border: 1px solid var(--border-subtle);
				border-radius: var(--radius-lg);
				background-color: var(--surface-primary);
			}
		}

		.ticket-item {
			padding-block: .25rem;
			padding-inline: .5rem;
			position: relative;

			&.is-pending .ticket {
				opacity: .65;
				cursor: progress;
				box-shadow: none;
				transform: none;
			}

			&:first-of-type {
				padding-block-start: .5rem;
			}

			&:last-of-type {
				padding-block-end: .5rem;
			}

			.handle {
				position: absolute;
				inset: 0;
				z-index: 1;
				opacity: 0;
				touch-action: none;
				-webkit-touch-callout: none;
				user-select: none;
			}
		}

		.no-move {
			transition: transform 0s;
		}

		h2 {
			font-size: 1rem;
			margin: 0;
			font-weight: 600 !important;
		}

		&.new-bucket {
			min-inline-size: calc(#{$bucket-width} + 1rem);
			border: 0;
			background: transparent;

			.input {
				inline-size: 100%;
			}

			.button {
				inline-size: 100%;
				border: 1px dashed var(--border-subtle);
				background-color: var(--surface-elevated);
				color: var(--text-secondary);

				&:hover {
					border-color: var(--accent-primary);
					color: var(--text-primary);
				}
			}
		}

		&.is-collapsed {
			align-self: flex-start;
			transform: rotate(90deg) translateY(-100%);
			transform-origin: top left;
			// Using negative margins instead of translateY here to make all other buckets fill the empty space
			margin-inline-end: calc((#{$bucket-width} - #{$bucket-header-height} - #{$bucket-right-margin} - 2px) * -1);
			cursor: pointer;

			.bucket-header {
				block-size: $bucket-header-height;
				border-block-end: 0;
			}

			.tickets, .bucket-footer, .bucket-empty {
				display: none;
			}
		}
	}

	.bucket-accent {
		display: block;
		flex-shrink: 0;
		block-size: 2px;
		margin-inline: .625rem;
		background-color: var(--bucket-accent, var(--accent-primary));
		border-radius: 1px;
	}

	.bucket-header {
		display: flex;
		align-items: center;
		gap: var(--space-1, .375rem);
		min-inline-size: 0;
		min-block-size: 2.75rem;
		padding: .5rem .625rem .25rem;
		background-color: transparent;

		.bucket-status {
			display: inline-flex;
			align-items: center;
			gap: var(--space-1, .25rem);
			flex-shrink: 0;
		}

		.bucket-color-dot {
			display: inline-block;
			inline-size: .5rem;
			block-size: .5rem;
			border-radius: var(--radius-full, 50%);
			flex-shrink: 0;
		}

		.bucket-status__dot {
			display: inline-block;
			inline-size: .5rem;
			block-size: .5rem;
			border-radius: var(--radius-full, 50%);

			&.is-done {
				background-color: var(--status-success);
				box-shadow: 0 0 0 2px color-mix(in srgb, var(--status-success) 18%, transparent);
			}

			&.is-default {
				background-color: var(--accent-primary);
				box-shadow: 0 0 0 2px color-mix(in srgb, var(--accent-primary) 18%, transparent);
			}
		}

		.bucket-count {
			display: inline-flex;
			align-items: center;
			justify-content: center;
			flex-shrink: 0;
			min-inline-size: 1.5rem;
			padding: .125rem .375rem;
			border-radius: var(--radius-full, 9999px);
			background-color: color-mix(in srgb, var(--text-primary) 7%, transparent);
			color: var(--text-secondary);
			font-size: var(--text-meta-xs, .75rem);
			font-variant-numeric: tabular-nums;
			font-weight: 600;
			line-height: 1.4;
			white-space: nowrap;
		}

		.limit {
			display: inline-flex;
			align-items: center;
			justify-content: center;
			flex-shrink: 0;
			min-inline-size: 1.75rem;
			padding: .125rem .5rem;
			border: 1px solid var(--border-subtle);
			border-radius: var(--radius-full, 9999px);
			background-color: var(--surface-elevated);
			color: var(--text-secondary);
			font-size: var(--text-meta-xs, .75rem);
			font-weight: 700;
			line-height: 1.2;
			white-space: nowrap;

			&.is-max {
				border-color: color-mix(in srgb, var(--danger) 40%, var(--border-subtle));
				background-color: color-mix(in srgb, var(--danger) 14%, var(--surface-elevated));
				color: var(--danger-text);
			}
		}

		.title.input {
			flex: 1 1 auto;
			inline-size: auto;
			min-inline-size: 0;
			max-inline-size: 100%;
			block-size: auto;
			margin: 0;
			padding: .25rem .375rem;
			border: 1px solid transparent;
			border-radius: var(--radius-sm);
			background-color: transparent;
			box-shadow: none;
			color: var(--text-primary);
			font-size: .9375rem;
			font-weight: 600 !important;
			line-height: 1.3;
			overflow: hidden;
			text-overflow: ellipsis;
			white-space: nowrap;
			cursor: pointer;

			&:hover {
				border-color: var(--border-subtle);
				background-color: var(--surface-elevated);
			}

			&:focus {
				border-color: var(--accent-primary);
				background-color: var(--surface-primary);
				outline: none;
				cursor: text;
			}
		}

		.dropdown-trigger {
			padding: .375rem;
			border-radius: var(--radius-sm);
			color: var(--text-secondary);

			&:hover {
				background-color: var(--surface-elevated);
				color: var(--text-primary);
			}
		}

		.bucket-collapse {
			display: inline-flex;
			align-items: center;
			justify-content: center;
			flex-shrink: 0;
			inline-size: 1.75rem;
			block-size: 1.75rem;
			padding: 0;
			border: 1px solid transparent;
			border-radius: var(--radius-sm);
			background-color: transparent;
			color: var(--text-secondary);
			cursor: pointer;
			transition:
				background-color var(--transition-fast, 120ms ease),
				color var(--transition-fast, 120ms ease);

			&:hover {
				background-color: var(--surface-elevated);
				color: var(--text-primary);
			}

			&:focus-visible {
				outline: 2px solid var(--accent-primary);
				outline-offset: 1px;
			}
		}
	}

	.bucket-empty {
		display: flex;
		align-items: center;
		justify-content: center;
		min-block-size: 3rem;
		margin: .5rem;
		border: 1px dashed var(--border-subtle);
		border-radius: var(--radius-md);
		color: var(--text-muted);
		pointer-events: none;

		&__icon {
			font-size: .9rem;
			opacity: .7;
		}
	}

	.bucket-footer {
		flex-shrink: 0;
		padding: .25rem .5rem .5rem;

		.button {
			inline-size: 100%;
			justify-content: center;
			border-style: solid;
			border-color: color-mix(in srgb, var(--accent-primary) 35%, var(--border-subtle));
			background-color: transparent;
			box-shadow: none;
			color: var(--text-secondary);
			min-block-size: 2rem;

			&:hover {
				border-color: var(--accent-primary);
				background-color: var(--surface-elevated);
				color: var(--text-primary);
				box-shadow: none;
			}
		}
	}
}

// FIXME: This does not seem to work
.ticket-dragging {
	transform: rotateZ(3deg);
	transition: transform 0.18s ease;
}

.move-card-move {
	transform: rotateZ(3deg);
	transition: transform $transition-duration;
}

.move-card-leave-from,
.move-card-leave-to,
.move-card-leave-active {
	display: none;
}
</style>
