<template>
	<ProjectWrapper
		class="project-table"
		:is-loading-project="isLoadingProject"
		:project-id="projectId"
		:view-id
	>
		<template #header>
			<div class="filter-container">
				<Popup
					placement="bottom-start"
					:anchor="columnsTriggerEl"
				>
					<template #trigger="{toggle}">
						<XButton
							ref="columnsTrigger"
							icon="th"
							variant="secondary"
							class="mie-2"
							@click.prevent.stop="toggle()"
						>
							{{ $t('project.table.columns') }}
						</XButton>
					</template>
					<template #content="{isOpen}">
						<Card
							class="columns-filter"
							:class="{'is-open': isOpen}"
						>
							<FancyCheckbox v-model="activeColumns.index">
								#
							</FancyCheckbox>
							<FancyCheckbox v-model="activeColumns.done">
								{{ $t('ticket.attributes.done') }}
							</FancyCheckbox>
							<FancyCheckbox v-model="activeColumns.project">
								{{ $t('ticket.attributes.project') }}
							</FancyCheckbox>
							<FancyCheckbox v-model="activeColumns.title">
								{{ $t('ticket.attributes.title') }}
							</FancyCheckbox>
							<FancyCheckbox v-model="activeColumns.priority">
								{{ $t('ticket.attributes.priority') }}
							</FancyCheckbox>
							<FancyCheckbox v-model="activeColumns.labels">
								{{ $t('ticket.attributes.labels') }}
							</FancyCheckbox>
							<FancyCheckbox v-model="activeColumns.assignees">
								{{ $t('ticket.attributes.assignees') }}
							</FancyCheckbox>
							<FancyCheckbox v-model="activeColumns.commentCount">
								{{ $t('ticket.attributes.commentCount') }}
							</FancyCheckbox>
							<FancyCheckbox v-model="activeColumns.dueDate">
								{{ $t('ticket.attributes.dueDate') }}
							</FancyCheckbox>
							<FancyCheckbox v-model="activeColumns.startDate">
								{{ $t('ticket.attributes.startDate') }}
							</FancyCheckbox>
							<FancyCheckbox v-model="activeColumns.endDate">
								{{ $t('ticket.attributes.endDate') }}
							</FancyCheckbox>
							<FancyCheckbox v-model="activeColumns.percentDone">
								{{ $t('ticket.attributes.percentDone') }}
							</FancyCheckbox>
							<FancyCheckbox v-model="activeColumns.doneAt">
								{{ $t('ticket.attributes.doneAt') }}
							</FancyCheckbox>
							<FancyCheckbox v-model="activeColumns.created">
								{{ $t('ticket.attributes.created') }}
							</FancyCheckbox>
							<FancyCheckbox v-model="activeColumns.updated">
								{{ $t('ticket.attributes.updated') }}
							</FancyCheckbox>
							<FancyCheckbox v-model="activeColumns.createdBy">
								{{ $t('ticket.attributes.createdBy') }}
							</FancyCheckbox>
						</Card>
					</template>
				</Popup>
				<FilterPopup
					v-if="!isSavedFilterProject({id: projectId})"
					v-model="params"
					:view
					@update:modelValue="ticketList.loadTickets()"
				/>
				<DisplayPopup
					:model-value="displayOptions"
					@update:modelValue="setDisplayOptions"
					@order="applyDisplayOrder"
				/>
			</div>
		</template>

		<template #default>
			<div
				:class="{'is-loading': loading}"
				class="loader-container"
			>
				<Card
					:padding="false"
					:has-content="false"
				>
					<div class="table-scroll has-horizontal-overflow">
						<table class="table has-actions is-hoverable is-fullwidth mbe-0">
							<thead>
								<tr>
									<th
										v-if="activeColumns.index"
										:aria-sort="ariaSort('index')"
									>
										#
										<Sort
											:order="sortBy.index"
											label="#"
											@click="sort('index', $event)"
										/>
									</th>
									<th
										v-if="activeColumns.done"
										:aria-sort="ariaSort('done')"
									>
										{{ $t('ticket.attributes.done') }}
										<Sort
											:order="sortBy.done"
											:label="$t('ticket.attributes.done')"
											@click="sort('done', $event)"
										/>
									</th>
									<th v-if="activeColumns.project">
										{{ $t('ticket.attributes.project') }}
									</th>
									<th
										v-if="activeColumns.title"
										:aria-sort="ariaSort('title')"
									>
										{{ $t('ticket.attributes.title') }}
										<Sort
											:order="sortBy.title"
											:label="$t('ticket.attributes.title')"
											@click="sort('title', $event)"
										/>
									</th>
									<th
										v-if="activeColumns.priority && isVisible('priority')"
										:aria-sort="ariaSort('priority')"
									>
										{{ $t('ticket.attributes.priority') }}
										<Sort
											:order="sortBy.priority"
											:label="$t('ticket.attributes.priority')"
											@click="sort('priority', $event)"
										/>
									</th>
									<th v-if="activeColumns.labels && isVisible('labels')">
										{{ $t('ticket.attributes.labels') }}
									</th>
									<th v-if="activeColumns.assignees && isVisible('assignees')">
										{{ $t('ticket.attributes.assignees') }}
									</th>
									<th
										v-if="activeColumns.dueDate && isVisible('dueDate')"
										:aria-sort="ariaSort('due_date')"
									>
										{{ $t('ticket.attributes.dueDate') }}
										<Sort
											:order="sortBy.due_date"
											:label="$t('ticket.attributes.dueDate')"
											@click="sort('due_date', $event)"
										/>
									</th>
									<th v-if="activeColumns.commentCount">
										{{ $t('ticket.attributes.commentCount') }}
									</th>
									<th
										v-if="activeColumns.startDate"
										:aria-sort="ariaSort('start_date')"
									>
										{{ $t('ticket.attributes.startDate') }}
										<Sort
											:order="sortBy.start_date"
											:label="$t('ticket.attributes.startDate')"
											@click="sort('start_date', $event)"
										/>
									</th>
									<th
										v-if="activeColumns.endDate"
										:aria-sort="ariaSort('end_date')"
									>
										{{ $t('ticket.attributes.endDate') }}
										<Sort
											:order="sortBy.end_date"
											:label="$t('ticket.attributes.endDate')"
											@click="sort('end_date', $event)"
										/>
									</th>
									<th
										v-if="activeColumns.percentDone"
										:aria-sort="ariaSort('percent_done')"
									>
										{{ $t('ticket.attributes.percentDone') }}
										<Sort
											:order="sortBy.percent_done"
											:label="$t('ticket.attributes.percentDone')"
											@click="sort('percent_done', $event)"
										/>
									</th>
									<th
										v-if="activeColumns.doneAt"
										:aria-sort="ariaSort('done_at')"
									>
										{{ $t('ticket.attributes.doneAt') }}
										<Sort
											:order="sortBy.done_at"
											:label="$t('ticket.attributes.doneAt')"
											@click="sort('done_at', $event)"
										/>
									</th>
									<th
										v-if="activeColumns.created"
										:aria-sort="ariaSort('created')"
									>
										{{ $t('ticket.attributes.created') }}
										<Sort
											:order="sortBy.created"
											:label="$t('ticket.attributes.created')"
											@click="sort('created', $event)"
										/>
									</th>
									<th
										v-if="activeColumns.updated"
										:aria-sort="ariaSort('updated')"
									>
										{{ $t('ticket.attributes.updated') }}
										<Sort
											:order="sortBy.updated"
											:label="$t('ticket.attributes.updated')"
											@click="sort('updated', $event)"
										/>
									</th>
									<th v-if="activeColumns.createdBy">
										{{ $t('ticket.attributes.createdBy') }}
									</th>
								</tr>
							</thead>
							<tbody>
								<!-- First load: skeleton rows instead of a spinner overlay. -->
								<template v-if="isLoadingFirstPage">
									<tr
										v-for="row in 6"
										:key="`skeleton-${row}`"
										class="table-view__skeleton-row"
										aria-hidden="true"
									>
										<td :colspan="visibleColumnCount || 1">
											<Skeleton
												height="1.1rem"
												width="65%"
												radius="sm"
											/>
										</td>
									</tr>
								</template>
								<!-- tickets is empty during the first load, so no rows double up. -->
								<tr
									v-for="t in tickets"
									:key="t.id"
									:data-ticket-id="t.id"
									@click="openTicket(t, $event)"
								>
									<td v-if="activeColumns.index">
										<RouterLink :to="ticketDetailRoutes[t.id]">
											{{ getTicketIdentifier(t) }}
										</RouterLink>
									</td>
									<td v-if="activeColumns.done">
										<button
											v-if="canWrite"
											type="button"
											class="table-state-toggle"
											:class="{'is-done': t.done}"
											:aria-label="$t('ticket.detail.markAsDone', {ticket: t.title})"
											:aria-pressed="t.done"
											@click="toggleDone(t)"
										>
											<Icon
												:icon="t.done ? 'check-circle' : 'circle'"
												aria-hidden="true"
											/>
											<span>{{ t.done ? $t('ticket.attributes.done') : $t('misc.open') }}</span>
										</button>
										<Done
											v-else
											:is-done="t.done"
											variant="small"
										/>
									</td>
									<td v-if="activeColumns.project">
										<RouterLink
											v-if="projectList.projects[t.project_id]"
											:to="{ name: 'project.index', params: { projectId: t.project_id } }"
										>
											{{ projectList.projects[t.project_id].title }}
										</RouterLink>
									</td>
									<td v-if="activeColumns.title">
										<TicketGlanceTooltip :ticket="t">
											<RouterLink :to="ticketDetailRoutes[t.id]">
												{{ t.title }}
											</RouterLink>
										</TicketGlanceTooltip>
									</td>
									<td v-if="activeColumns.priority && isVisible('priority')">
										<PriorityLabel
											v-if="!canWrite"
											:priority="t.priority"
											:show-all="true"
										/>
										<span
											v-else
											class="table-priority-cell"
										>
											<PriorityLabel
												:priority="t.priority"
												:show-all="true"
											/>
											<PrioritySelect
												:model-value="t.priority ?? 0"
												class="table-inline-select"
												@update:modelValue="value => patchTicket(t, {priority: value})"
											/>
										</span>
									</td>
									<td v-if="activeColumns.labels && isVisible('labels')">
										<EditLabels
											v-if="canWrite"
											:model-value="t.labels"
											:ticket-id="t.id"
											class="table-inline-labels"
										/>
										<Labels
											v-else
											:labels="t.labels"
											:max="2"
										/>
									</td>
									<td v-if="activeColumns.assignees && isVisible('assignees')">
										<EditAssignees
											v-if="canWrite"
											:model-value="t.assignees"
											:ticket-id="t.id"
											:project-id="projectId"
											class="table-inline-assignees"
										/>
										<AssigneeList
											v-else-if="t.assignees.length > 0"
											:assignees="t.assignees"
											:avatar-size="28"
											class="mis-1"
											:inline="true"
										/>
									</td>
									<td v-if="activeColumns.dueDate && isVisible('dueDate')">
										<Datepicker
											v-if="canWrite"
											:model-value="t.due_date ?? null"
											:empty-label="$t('input.datepicker.chooseDate')"
											class="table-inline-date"
											@update:modelValue="value => patchTicket(t, {due_date: value ? value.toISOString() : ''})"
										/>
										<DateTableCell
											v-else
											:date="t.due_date"
										/>
									</td>
									<td v-if="activeColumns.commentCount">
										<CommentCount :ticket="t" />
									</td>
									<DateTableCell
										v-if="activeColumns.startDate"
										:date="t.start_date"
									/>
									<DateTableCell
										v-if="activeColumns.endDate"
										:date="t.end_date"
									/>
									<td v-if="activeColumns.percentDone">
										{{ t.percent_done * 100 }}%
									</td>
									<DateTableCell
										v-if="activeColumns.doneAt"
										:date="t.done_at"
									/>
									<DateTableCell
										v-if="activeColumns.created"
										:date="t.created"
									/>
									<DateTableCell
										v-if="activeColumns.updated"
										:date="t.updated"
									/>
									<td v-if="activeColumns.createdBy">
										<User
											:avatar-size="27"
											:show-username="false"
											:user="t.created_by ?? {}"
										/>
									</td>
								</tr>
								<!-- Lazy-loading: skeleton row while the next page is in flight. -->
								<tr
									v-if="isFetchingNextPage"
									class="table-view__skeleton-row"
									aria-hidden="true"
								>
									<td :colspan="visibleColumnCount || 1">
										<Skeleton
											height="1.1rem"
											width="45%"
											radius="sm"
										/>
									</td>
								</tr>
							</tbody>
						</table>
					</div>

					<AddTicket
						v-if="canWrite"
						class="table-view__add-ticket d-print-none"
						:autofocus="false"
					/>

					<div
						ref="loadMoreSentinel"
						class="table-view__load-more"
						aria-hidden="true"
					/>
				</Card>
			</div>
		</template>
	</ProjectWrapper>
</template>

<script setup lang="ts">
import {computed, onBeforeUnmount, onMounted, ref, type ComponentPublicInstance, type Ref, watch} from 'vue'
import {useRouter} from 'vue-router'

import {useStorage} from '@vueuse/core'

import ProjectWrapper from '@/components/project/ProjectWrapper.vue'
import Done from '@/components/misc/Done.vue'
import User from '@/components/misc/User.vue'
import PriorityLabel from '@/components/tickets/partials/PriorityLabel.vue'
import PrioritySelect from '@/components/tickets/partials/PrioritySelect.vue'
import Labels from '@/components/tickets/partials/Labels.vue'
import EditLabels from '@/components/tickets/partials/EditLabels.vue'
import EditAssignees from '@/components/tickets/partials/EditAssignees.vue'
import TicketGlanceTooltip from '@/components/tickets/partials/TicketGlanceTooltip.vue'
import DateTableCell from '@/components/tickets/partials/DateTableCell.vue'
import CommentCount from '@/components/tickets/partials/CommentCount.vue'
import FancyCheckbox from '@/components/input/FancyCheckbox.vue'
import Datepicker from '@/components/input/Datepicker.vue'
import Icon from '@/components/misc/Icon'
import Sort from '@/components/tickets/partials/Sort.vue'
import FilterPopup from '@/components/project/partials/FilterPopup.vue'
import DisplayPopup from '@/components/project/partials/DisplayPopup.vue'
import Skeleton from '@/components/misc/Skeleton.vue'
import Popup from '@/components/misc/Popup.vue'
import AddTicket from '@/components/tickets/AddTicket.vue'

import type {SortBy} from '@/composables/useTicketList'
import {useTicketList} from '@/composables/useTicketList'
import type {TicketResponse} from '@/client/queries/tickets'
import type {ProjectView} from '@/client/generated'
import {useTableSort} from '@/composables/useTableSort'
import {useDelayedLoading} from '@/composables/useDelayedLoading'
import {useDisplayOptions} from '@/composables/useDisplayOptions'
import {useUpdateTicketMutation} from '@/client/queries/ticketMutations'
import AssigneeList from '@/components/tickets/partials/AssigneeList.vue'
import {getTicketIdentifier, ticketRoute} from '@/helpers/ticket'
import { camelCase } from 'change-case'
import {isSavedFilterProject} from '@/client/queries/projects'
import {useProjects} from '@/composables/useProjects'
import {useCurrentProject} from '@/composables/useCurrentProject'
import {PERMISSIONS as Permissions} from '@/constants/permissions'

const props = defineProps<{
	isLoadingProject: boolean,
	projectId: number,
	viewId: number,
	view: ProjectView,
}>()

const projectList = useProjects()
const {currentProject: project} = useCurrentProject()

const canWrite = computed(() => typeof project.value?.max_permission === 'number' &&
	project.value.max_permission > Permissions.READ &&
	project.value.id > 0 &&
	!project.value.is_archived)

const columnsTrigger = ref<ComponentPublicInstance | null>(null)
const columnsTriggerEl = computed<HTMLElement | null>(() => (columnsTrigger.value?.$el as HTMLElement) ?? null)

const ACTIVE_COLUMNS_DEFAULT = {
	index: true,
	done: true,
	project: false,
	title: true,
	priority: false,
	labels: true,
	assignees: true,
	dueDate: true,
	startDate: false,
	endDate: false,
	percentDone: false,
	created: false,
	updated: false,
	createdBy: false,
	doneAt: false,
	commentCount: false,
}

const SORT_BY_DEFAULT: SortBy = {
	index: 'desc',
}

const activeColumns = useStorage('tableViewColumns', {...ACTIVE_COLUMNS_DEFAULT})
const visibleColumnCount = computed(() => Object.values(activeColumns.value).filter(Boolean).length)
const sortBy = useStorage<SortBy>('tableViewSortBy', {...SORT_BY_DEFAULT})

const {options: displayOptions, isVisible, setOptions: setDisplayOptions} = useDisplayOptions()

function applyDisplayOrder(orderBy: string) {
	if (orderBy === 'manual') {
		return
	}
	const [field, order] = orderBy.split(':') as [string, 'asc' | 'desc']
	sortBy.value = {[field]: order} as SortBy
}

const ticketList = useTicketList(
	() => props.projectId, 
	() => props.viewId, 
	sortBy.value,
	() => ['comment_count', 'is_unread'],
	() => props.view,
)

const {
	params,
	isLoadingFirstPage,
	isFetchingNextPage,
	hasMore,
	loadNextPage,
	sortByParam,
} = ticketList
const loading = useDelayedLoading(ticketList.loading)
const tickets: Ref<TicketResponse[]> = ticketList.tickets

// Lazy-load the next page when the reader approaches the end of the table.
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

const updateTicket = useUpdateTicketMutation()

type InlineTicketPatch = Partial<Pick<TicketResponse, 'done' | 'priority' | 'due_date'>>

async function patchTicket(ticket: TicketResponse, patch: InlineTicketPatch) {
	try {
		await updateTicket.mutateAsync({...ticket, ...patch})
	} catch { /* Mutation reports the error. */ }
}

function toggleDone(ticket: TicketResponse) {
	void patchTicket(ticket, {done: !ticket.done})
}

watch(
	() => activeColumns.value,
	() => setActiveColumnsSortParam(),
	{deep: true},
)

const {sort, ariaSort} = useTableSort<keyof SortBy>(sortBy, setActiveColumnsSortParam)

function setActiveColumnsSortParam() {
	sortByParam.value = (Object.keys(sortBy.value) as (keyof SortBy)[])
		.filter(prop => activeColumns.value[camelCase(prop) as keyof typeof activeColumns.value])
		.reduce<SortBy>((obj, key) => {
			obj[key] = sortBy.value[key]
			return obj
		}, {})
}

const router = useRouter()

const ticketDetailRoutes = computed(() => Object.fromEntries(
	tickets.value.map(ticket => ([
		ticket.id,
		ticketRoute(ticket),
	])),
))

function openTicket(ticket: TicketResponse, event: MouseEvent) {
	if (event.target instanceof HTMLElement && event.target.closest('a, button, input, select, label, [role="button"]')) {
		return
	}

	const route = ticketDetailRoutes.value[ticket.id]
	if (route) {
		void router.push(route)
	}
}
</script>

<style lang="scss" scoped>
.filter-container {
	display: flex;
	align-items: center;
	gap: var(--space-2, .5rem);

	:deep(.popup) {
		max-inline-size: 320px;
	}
}

.table-scroll {
	inline-size: 100%;
	max-inline-size: 100%;
	overflow-x: auto;
	overflow-y: hidden;
	overscroll-behavior-x: contain;
	-webkit-overflow-scrolling: touch;

	// A bounded scroll area on larger screens keeps the sticky header pinned
	// while the table scrolls instead of the whole page.
	@media screen and (min-width: $tablet) {
		max-block-size: 70vh;
		overflow-y: auto;
	}
}

.table {
	background: transparent;
	min-inline-size: 100%;
	border-collapse: separate;
	border-spacing: 0;

	th {
		position: sticky;
		inset-block-start: 0;
		z-index: 1;
		background-color: var(--surface-primary, var(--white));
		color: var(--text-secondary);
		font-size: var(--text-meta-xs, .75rem);
		font-weight: 700;
		letter-spacing: .04em;
		text-transform: uppercase;
		white-space: nowrap;
		vertical-align: middle;
		border-block-end: 1px solid var(--border-subtle, var(--grey-200));
		padding-block: var(--space-2, .5rem);
		padding-inline: var(--space-3, .75rem);

		:deep(.sort__icon) {
			color: var(--text-muted);
		}

		:deep(.button) {
			color: inherit;

			&:hover {
				color: var(--text-primary);
			}
		}
	}

	td {
		vertical-align: middle;
		padding-block: var(--space-2, .5rem);
		padding-inline: var(--space-3, .75rem);
		border-block-end: 1px solid var(--border-subtle, var(--grey-200));
	}

	tbody tr {
		transition: background-color $transition;

		&:hover {
			background-color: var(--surface-elevated, var(--grey-100));
		}

		&:last-child td {
			border-block-end: none;
		}
	}

	a {
		color: var(--text-primary, var(--text));
		transition: color $transition;

		&:hover {
			color: var(--accent-primary, var(--primary));
		}
	}

	.user {
		margin: 0;
	}
}

.table-state-toggle {
	display: inline-flex;
	align-items: center;
	gap: .375rem;
	max-inline-size: 100%;
	padding: .125rem .5rem;
	border: 1px dashed var(--border-subtle);
	border-radius: var(--radius-full, 9999px);
	background: transparent;
	color: var(--text-secondary);
	font-size: var(--text-meta-xs, .75rem);
	font-weight: 600;
	line-height: 1.4;
	cursor: pointer;
	transition: background-color $transition, border-color $transition, color $transition;

	&:hover {
		border-color: color-mix(in srgb, var(--accent-primary) 45%, var(--border-subtle));
		background: var(--surface-elevated);
		color: var(--text-primary);
	}

	&:focus-visible {
		outline: 2px solid var(--accent-primary);
		outline-offset: 1px;
	}

	&.is-done {
		border-style: solid;
		border-color: color-mix(in srgb, var(--status-success) 35%, var(--border-subtle));
		background: color-mix(in srgb, var(--status-success) 14%, transparent);
		color: var(--success-text, var(--status-success));
	}

	svg {
		inline-size: .875rem;
		block-size: .875rem;
	}
}

.table-inline-select {
	inline-size: 100%;
	block-size: 100%;
	margin: 0;
	border: 0;
	opacity: 0;
	cursor: pointer;
}

.table-priority-cell {
	position: relative;
	display: inline-flex;
	align-items: center;
	max-inline-size: 100%;
	border-radius: var(--radius-sm, 4px);

	&:focus-within {
		outline: 2px solid var(--accent-primary);
		outline-offset: 1px;
	}

	:deep(.select) {
		position: absolute;
		inset: 0;
		inline-size: 100%;
		block-size: 100%;
		margin: 0;
	}
}

.table-inline-labels,
.table-inline-assignees {
	min-inline-size: 9rem;
	max-inline-size: 18rem;
	font-size: var(--text-meta, .8125rem);
}

.table-inline-date {
	white-space: nowrap;

	:deep(.show) {
		color: var(--text-secondary);
		font-size: var(--text-meta, .8125rem);
	}
}

.table-view__add-ticket {
	padding: var(--space-4, 1rem);
	border-block-start: 1px solid var(--border-subtle, var(--grey-200));
}

// Invisible scroll sentinel for the lazy next page.
.table-view__load-more {
	block-size: 1px;
}

.columns-filter {
	margin: 0;

	:deep(.card-content) {
		padding: var(--space-3, .75rem);
	}

	:deep(.card-content .content) {
		display: flex;
		flex-direction: column;
		gap: var(--space-1, .25rem);
	}
}

.link-share-view .card {
	border: none;
	box-shadow: none;
}
</style>
