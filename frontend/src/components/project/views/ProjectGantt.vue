<template>
	<ProjectWrapper
		class="project-gantt"
		:is-loading-project="isLoadingProject"
		:project-id
		:view-id
	>
		<template #default>
			<Card :has-content="false">
				<div class="gantt-options">
					<div class="gantt-options__group gantt-options__group--range">
						<FormField
							id="range"
							:label="$t('misc.dateRange')"
						>
							<template #default="{ id }">
								<DateRangeInput
									:id="id"
									v-model="dateRange"
									:placeholder="$t('misc.dateRange')"
								/>
							</template>
						</FormField>
						<XButton
							v-if="!hasDefaultFilters"
							class="gantt-reset"
							variant="ghost"
							size="sm"
							icon="undo"
							@click="setDefaultFilters"
						>
							Reset
						</XButton>
					</div>

					<div
						class="gantt-options__group gantt-options__presets"
						role="group"
						:aria-label="$t('misc.dateRange')"
					>
						<button
							v-for="preset in rangePresets"
							:key="preset.id"
							type="button"
							class="gantt-preset"
							@click="setRangePreset(preset.id)"
						>
							{{ $t(preset.label) }}
						</button>
					</div>

					<div class="gantt-options__group gantt-options__toggles">
						<FancyCheckbox
							v-model="filters.showTicketsWithoutDates"
							is-block
						>
							{{ $t('ticket.show.noDates') }}
						</FancyCheckbox>
						<FancyCheckbox
							v-if="filters.projectId > 0"
							v-model="includeSubprojects"
							v-tooltip="includeSubprojectsFromView
								? $t('project.views.includeSubprojectsFromView')
								: $t('project.views.includeSubprojectsHint')"
							:disabled="includeSubprojectsFromView"
							is-block
						>
							{{ $t('project.views.includeSubprojects') }}
						</FancyCheckbox>
					</div>

					<div class="gantt-options__group gantt-options__actions">
						<button
							type="button"
							class="gantt-toolbar-button gantt-today-button"
							@click="scrollToToday"
						>
							<Icon icon="calendar-day" />
							<span>{{ $t('input.datepicker.today') }}</span>
						</button>
						<div
							class="gantt-zoom"
							role="group"
							:aria-label="$t('project.gantt.zoomPresets')"
						>
							<button
								v-for="preset in zoomPresets"
								:key="preset.id"
								type="button"
								class="gantt-toolbar-button gantt-zoom__button"
								:class="{'is-active': zoomPreset === preset.id}"
								:aria-pressed="zoomPreset === preset.id"
								@click="zoomPreset = preset.id"
							>
								{{ $t(preset.label) }}
							</button>
						</div>
					</div>
				</div>
			</Card>

			<div class="gantt-chart-container">
				<Card
					:has-content="false"
					:padding="false"
					class="has-overflow gantt-chart-card"
				>
					<GanttChart
						ref="ganttChartRef"
						:filters="filters"
						:include-subprojects="includeSubprojects"
						:tickets="tickets"
						:is-loading="isLoading"
						:default-ticket-start-date="defaultTicketStartDate"
						:default-ticket-end-date="defaultTicketEndDate"
						:zoom-preset="zoomPreset"
						@update:ticket="updateTicket"
					/>
					<TicketForm
						v-if="canWrite"
						@createTicket="addGanttTicket"
					/>
				</Card>
			</div>
		</template>
	</ProjectWrapper>
</template>

<script setup lang="ts">
import {computed, ref, toRefs} from 'vue'
import type {RouteLocationNormalized} from 'vue-router'

import {useCurrentProject} from '@/composables/useCurrentProject'

import DateRangeInput from '@/components/input/DateRangeInput.vue'
import ProjectWrapper from '@/components/project/ProjectWrapper.vue'
import FancyCheckbox from '@/components/input/FancyCheckbox.vue'
import TicketForm from '@/components/tickets/TicketForm.vue'
import FormField from '@/components/input/FormField.vue'

import GanttChart from '@/components/gantt/GanttChart.vue'
import {useGanttFilters} from '../../../views/project/helpers/useGanttFilters'
import {PERMISSIONS} from '@/constants/permissions'

import type {DateISO} from '@/types/DateISO'
import type {Ticket as ITicket, ProjectView} from '@/client/generated'

const props = defineProps<{
	isLoadingProject: boolean,
	projectId: number,
	route: RouteLocationNormalized
	viewId: number
	view: ProjectView
}>()


const {currentProject} = useCurrentProject()
const canWrite = computed(() =>
	typeof currentProject.value?.max_permission === 'number' &&
	currentProject.value.max_permission > PERMISSIONS.READ,
)

const {route, projectId, viewId} = toRefs(props)
const {
	filters,
	hasDefaultFilters,
	setDefaultFilters,
	tickets,
	isLoading,
	addTicket,
	updateTicket,
	includeSubprojects,
	includeSubprojectsFromView,
} = useGanttFilters(route, projectId, viewId, () => props.view)

const DEFAULT_DATE_RANGE_DAYS = 7

const today = new Date()
const defaultTicketStartDate: DateISO = new Date(today.setHours(0, 0, 0, 0)).toISOString()
const defaultTicketEndDate: DateISO = new Date(new Date(
	today.getFullYear(),
	today.getMonth(),
	today.getDate() + DEFAULT_DATE_RANGE_DAYS,
).setHours(23, 59, 0, 0)).toISOString()

async function addGanttTicket(title: ITicket['title']) {
	return await addTicket({
		title,
		project_id: filters.value.projectId,
		start_date: defaultTicketStartDate,
		end_date: defaultTicketEndDate,
	})
}

const dateRange = computed({
	get: () => ({
		start: new Date(filters.value.dateFrom),
		end: new Date(filters.value.dateTo),
	}),
	set({start, end}: {start: Date, end: Date}) {
		Object.assign(filters.value, {dateFrom: start.toISOString(), dateTo: end.toISOString()})
	},
})

const ganttChartRef = ref<InstanceType<typeof GanttChart> | null>(null)

function scrollToToday() {
	ganttChartRef.value?.scrollToToday()
}

type GanttZoomPreset = 'week' | 'month' | 'quarter'

const zoomPreset = ref<GanttZoomPreset>('month')

const zoomPresets: Array<{id: GanttZoomPreset, label: string}> = [
	{id: 'week', label: 'project.gantt.weekZoom'},
	{id: 'month', label: 'project.gantt.monthZoom'},
	{id: 'quarter', label: 'project.gantt.quarterZoom'},
]

type RangePresetId = 'next7Days' | 'thisMonth' | 'next30Days'

const rangePresets: Array<{id: RangePresetId, label: string}> = [
	{id: 'next7Days', label: 'input.datepickerRange.ranges.next7Days'},
	{id: 'thisMonth', label: 'input.datepickerRange.ranges.thisMonth'},
	{id: 'next30Days', label: 'input.datepickerRange.ranges.next30Days'},
]

function setRangePreset(preset: RangePresetId) {
	const start = new Date()
	start.setHours(0, 0, 0, 0)
	const end = new Date(start)

	if (preset === 'thisMonth') {
		start.setDate(1)
		end.setFullYear(start.getFullYear(), start.getMonth() + 1, 0)
		end.setHours(23, 59, 0, 0)
	} else if (preset === 'next7Days') {
		end.setDate(end.getDate() + 7)
		end.setHours(23, 59, 0, 0)
	} else {
		end.setDate(end.getDate() + 30)
		end.setHours(23, 59, 0, 0)
	}

	Object.assign(filters.value, {dateFrom: start.toISOString(), dateTo: end.toISOString()})
}
</script>

<style lang="scss" scoped>
.gantt-chart-container {
	padding-block-end: 1rem;
	position: relative;
	z-index: 0;
	min-inline-size: 0;
}

.gantt-chart-card {
	overflow: hidden;
}

.gantt-options {
	display: flex;
	flex-wrap: wrap;
	align-items: flex-end;
	gap: .75rem 1rem;

	@media screen and (max-width: $tablet) {
		flex-direction: column;
		align-items: stretch;
	}
}

.gantt-options__group {
	display: flex;
	align-items: center;
	gap: .5rem;
	min-inline-size: 0;

	&--range {
		flex: 1 1 18rem;
		align-items: flex-end;

		:deep(.field) {
			flex: 1 1 auto;
			margin-block-end: 0;
			min-inline-size: 0;
		}

		:deep(.field .label) {
			margin-block-end: .25rem;
			color: var(--text-secondary);
			font-size: .75rem;
			font-weight: 600;
		}

		:deep(.input) {
			block-size: auto;
			font-size: .8125rem;
		}
	}

	&--presets {
		flex-wrap: wrap;
	}

	&--toggles {
		flex-wrap: wrap;
		gap: .25rem .75rem;

		:deep(.fancy-checkbox.is-block) {
			margin: .125rem 0;
		}

		:deep(.fancy-checkbox__content) {
			color: var(--text-secondary);
		}
	}

	&--actions {
		margin-inline-start: auto;

		@media screen and (max-width: $tablet) {
			margin-inline-start: 0;
		}
	}
}

.gantt-preset {
	padding: .3rem .625rem;
	border: 1px solid var(--border-subtle);
	border-radius: var(--radius-full, 9999px);
	background: var(--surface-elevated);
	color: var(--text-secondary);
	font-size: .75rem;
	font-weight: 600;
	line-height: 1.2;
	cursor: pointer;
	transition:
		background-color var(--transition-fast, 120ms ease),
		border-color var(--transition-fast, 120ms ease),
		color var(--transition-fast, 120ms ease);

	&:hover {
		border-color: color-mix(in srgb, var(--accent-primary) 45%, var(--border-subtle));
		background: color-mix(in srgb, var(--accent-primary) 10%, var(--surface-elevated));
		color: var(--text-primary);
	}

	&:focus-visible {
		outline: 2px solid var(--accent-primary);
		outline-offset: 1px;
	}
}

.gantt-zoom {
	display: inline-flex;
	align-items: center;
	padding: 2px;
	border: 1px solid var(--border-subtle);
	border-radius: var(--radius-md, 6px);
	background: var(--surface-elevated);
}

.gantt-toolbar-button {
	display: inline-flex;
	align-items: center;
	justify-content: center;
	gap: .375rem;
	min-block-size: 30px;
	padding: .25rem .5rem;
	border: 1px solid transparent;
	border-radius: var(--radius-sm, 4px);
	background: transparent;
	color: var(--text-secondary);
	font-size: .75rem;
	font-weight: 600;
	cursor: pointer;
	transition:
		background-color var(--transition-fast, 120ms ease),
		color var(--transition-fast, 120ms ease);

	&:hover {
		background: var(--surface-primary);
		color: var(--text-primary);
	}

	&:focus-visible {
		outline: 2px solid var(--accent-primary);
		outline-offset: 1px;
	}
}

.gantt-zoom__button.is-active {
	background: var(--surface-primary);
	color: var(--text-primary);
	box-shadow: var(--shadow-xs);
}

.gantt-today-button {
	border-color: var(--border-subtle);
	background: var(--surface-primary);
	color: var(--accent-primary);
	box-shadow: var(--shadow-xs);

	&:hover {
		background: color-mix(in srgb, var(--accent-primary) 10%, var(--surface-primary));
		color: var(--accent-primary);
	}
}

.gantt-reset {
	flex: 0 0 auto;
	white-space: nowrap;
}

:global(.link-share-view:not(.has-background)) .gantt-options {
	border: none;
	box-shadow: none;

	.card-content {
		padding: .5rem;
	}
}
</style>
