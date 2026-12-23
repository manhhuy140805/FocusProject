<template>
	<!-- First load: skeleton rows instead of a spinner. -->
	<div
		v-if="(isLoading && !ganttBars.length) || dayjsLanguageLoading"
		class="gantt-container gantt-skeleton"
		aria-hidden="true"
	>
		<Skeleton
			height="2.25rem"
			width="100%"
			radius="md"
		/>
		<div
			v-for="row in 9"
			:key="row"
			class="gantt-skeleton__row"
		>
			<Skeleton
				width="9rem"
				height="1.1rem"
				radius="sm"
			/>
			<Skeleton
				:width="`${28 + ((row * 17) % 42)}%`"
				height="0.9rem"
				radius="full"
			/>
		</div>
	</div>
	<div
		v-else
		ref="ganttContainer"
		class="gantt-container"
		role="application"
		:aria-label="$t('project.gantt.chartLabel')"
	>
		<div
			class="gantt-chart-wrapper"
			:style="{'--gantt-label-width': `${LABEL_COLUMN_WIDTH}px`}"
		>
			<div
				class="gantt-header"
				:style="{width: `${LABEL_COLUMN_WIDTH + totalWidth}px`}"
			>
				<div
					class="gantt-label-header"
					aria-hidden="true"
				>
					<span>{{ $t('quickActions.tickets') }}</span>
				</div>
				<GanttTimelineHeader
					:timeline-data="timelineData"
					:day-width-pixels="dayWidthPixels"
				/>
			</div>

			<div
				class="gantt-rows-container"
				:style="{width: `${LABEL_COLUMN_WIDTH + totalWidth}px`}"
			>
				<GanttVerticalGridLines
					:timeline-data="timelineData"
					:total-width="totalWidth"
					:height="ganttRows.length * ROW_HEIGHT"
					:day-width-pixels="dayWidthPixels"
				/>

				<!-- Group background bands for parent-child visual grouping -->
				<div
					v-for="(band, bandIndex) in parentGroupBands"
					:key="`band-${bandIndex}`"
					class="gantt-group-band"
					:style="{
						top: `${band.startIndex * ROW_HEIGHT}px`,
						height: `${(band.endIndex - band.startIndex + 1) * ROW_HEIGHT}px`,
						left: `${LABEL_COLUMN_WIDTH + band.left}px`,
						width: `${band.width}px`,
					}"
				/>

				<GanttChartBody
					ref="ganttChartBodyRef"
					:rows="ganttRows"
					:cells-by-row="cellsByRow"
					@update:focused="handleFocusChange"
					@enterPressed="handleEnterPressed"
				>
					<template #default="{ focusedRow, focusedCell }">
						<div class="gantt-rows">
							<GanttRow
								v-for="(rowId, index) in ganttRows"
								:id="rowId"
								:key="rowId"
								:index="index"
							>
								<div class="gantt-row-content">
									<div
										v-if="ganttBars[index]?.[0]"
										class="gantt-row-label"
										:class="{'is-parent': ganttBars[index][0].meta?.isParent}"
										:title="ganttBars[index][0].meta?.label"
										@dblclick.stop="openTicket(ganttBars[index][0])"
									>
										<button
											v-if="ganttBars[index][0].meta?.isParent"
											type="button"
											class="gantt-row-toggle"
											:aria-label="collapsedTicketIds.has(Number(ganttBars[index][0].id))
												? $t('project.gantt.expandGroup', {ticket: ganttBars[index][0].meta?.label || ''})
												: $t('project.gantt.collapseGroup', {ticket: ganttBars[index][0].meta?.label || ''})"
											@click.stop="toggleCollapse(Number(ganttBars[index][0].id))"
										>
											<Icon :icon="collapsedTicketIds.has(Number(ganttBars[index][0].id)) ? 'chevron-right' : 'chevron-down'" />
										</button>
										<span
											v-else
											class="gantt-row-toggle-spacer"
										/>
										<span
											class="gantt-row-dot"
											:style="{backgroundColor: ganttBars[index][0].meta?.color || 'var(--accent-primary)'}"
										/>
										<span
											class="gantt-row-label-text"
											:style="{paddingInlineStart: `${(ganttBars[index][0].meta?.indentLevel ?? 0) * 12}px`}"
										>
											<span
												class="gantt-row-title"
												:class="{'is-done': ganttBars[index][0].meta?.isDone}"
											>{{ ganttBars[index][0].meta?.label || ganttBars[index][0].id }}</span>
											<span
												v-if="ganttBars[index][0].meta?.projectTitle"
												class="gantt-row-project"
											>{{ ganttBars[index][0].meta.projectTitle }}</span>
										</span>
									</div>

									<div
										class="gantt-row-timeline"
										:style="{width: `${totalWidth}px`}"
									>
										<GanttRowBars
											:bars="ganttBars[index] ?? []"
											:total-width="totalWidth"
											:date-from-date="dateFromDate"
											:date-to-date="dateToDate"
											:day-width-pixels="dayWidthPixels"
											:is-dragging="isDragging"
											:is-resizing="isResizing"
											:drag-state="dragState"
											:focused-row="focusedRow ?? null"
											:focused-cell="focusedCell"
											:row-id="rowId"
											@barPointerDown="handleBarPointerDown"
											@startResize="startResize"
											@updateTicket="updateGanttTicket"
										/>
									</div>
								</div>
							</GanttRow>
						</div>
					</template>
				</GanttChartBody>

				<GanttRelationArrows
					v-if="relationArrows.length > 0"
					:arrows="relationArrows"
					:width="totalWidth"
					:height="totalHeight"
					:row-height="ROW_HEIGHT"
				/>
			</div>
		</div>
	</div>
</template>

<script setup lang="ts">
import {parseDateOrNull} from '@/helpers/parseDateOrNull'
import {computed, ref, watch, toRefs, nextTick, onMounted, onBeforeUnmount, onUnmounted} from 'vue'
import {useRouter} from 'vue-router'
import dayjs from 'dayjs'
import {useDayjsLanguageSync} from '@/i18n/useDayjsLanguageSync'

import {getHexColor, ticketRoute} from '@/helpers/ticket'
import {buildGanttTicketTree, type GanttTicketTreeNode} from '@/helpers/ganttTicketTree'
import {buildRelationArrows, type GanttBarPosition, type GanttArrow} from '@/helpers/ganttRelationArrows'

import type {Ticket as ITicket} from '@/client/generated'
import type {TicketResponse} from '@/client/queries/tickets'
type ITicketPartialWithId = ITicket & Required<Pick<ITicket, 'id'>>
import type {DateISO} from '@/types/DateISO'
import type {GanttFilters} from '@/views/project/helpers/useGanttFilters'
import type {GanttBarModel, GanttBarDateType} from '@/composables/useGanttBar'
import {useProjects} from '@/composables/useProjects'

import GanttChartBody from '@/components/gantt/GanttChartBody.vue'
import GanttRow from '@/components/gantt/GanttRow.vue'
import GanttRowBars from '@/components/gantt/GanttRowBars.vue'
import GanttVerticalGridLines from '@/components/gantt/GanttVerticalGridLines.vue'
import GanttTimelineHeader from '@/components/gantt/GanttTimelineHeader.vue'
import GanttRelationArrows from '@/components/gantt/GanttRelationArrows.vue'

import {getCalendarDayDiff, getNaturalDayCount, roundToNaturalDayBoundary} from '@/helpers/time/roundToNaturalDayBoundary'

const props = withDefaults(defineProps<{
	isLoading: boolean,
	filters: GanttFilters,
	includeSubprojects?: boolean,
	tickets: Map<number, TicketResponse>,
	defaultTicketStartDate: DateISO
	defaultTicketEndDate: DateISO
	zoomPreset?: 'week' | 'month' | 'quarter',
}>(), {
	includeSubprojects: false,
	zoomPreset: 'month',
})

const emit = defineEmits<{
  (e: 'update:ticket', ticket: ITicketPartialWithId): void
}>()

// Row height and label column width are shared with GanttRelationArrows and the E2E drag tests.
const ROW_HEIGHT = 40
const LABEL_COLUMN_WIDTH = 220

const DAY_WIDTH_PIXELS_MIN = 30
const ZOOM_PRESET_SCALE = {
	week: 2.5,
	month: 1,
	quarter: 0.5,
} as const

const baseDayWidthPixels = ref(0)
const dayWidthPixels = computed(() => baseDayWidthPixels.value * ZOOM_PRESET_SCALE[props.zoomPreset])

let resizeObserver: ResizeObserver | undefined

const {tickets, filters} = toRefs(props)
const projectList = useProjects()

const dayjsLanguageLoading = useDayjsLanguageSync(dayjs)
const ganttContainer = ref<HTMLElement | null>(null)
const ganttChartBodyRef = ref<InstanceType<typeof GanttChartBody> | null>(null)
const router = useRouter()

const isDragging = ref(false)
const isResizing = ref(false)

const currentFocusedRow = ref<string | null>(null)
const currentFocusedCell = ref<number | null>(null)

const dragState = ref<{
	barId: string
	startX: number
	originalStart: Date
	originalEnd: Date
	currentDays: number
	edge?: 'start' | 'end'
} | null>(null)

let dragMoveHandler: ((e: PointerEvent) => void) | null = null
let dragStopHandler: (() => void) | null = null

const dateFromDate = computed(() => dayjs(filters.value.dateFrom).startOf('day').toDate())
const dateToDate = computed(() => dayjs(filters.value.dateTo).endOf('day').toDate())

function getTimelineDayCount(): number {
	return getCalendarDayDiff(dateFromDate.value, dateToDate.value) + 1
}

const totalWidth = computed(() => {
	return getTimelineDayCount() * dayWidthPixels.value
})

const timelineData = computed(() => {
	const dates: Date[] = []
	const currentDate = new Date(dateFromDate.value)
	
	while (currentDate <= dateToDate.value) {
		dates.push(new Date(currentDate))
		currentDate.setDate(currentDate.getDate() + 1)
	}
	
	return dates
})

const ganttBars = ref<GanttBarModel[][]>([])
// Tickets behind the bars, keyed by bar id, so the detail route can use the per-project ticket address.
const ganttTicketRouteTargets = ref(new Map<string, ITicket>())
const ganttRows = ref<string[]>([])
const cellsByRow = ref<Record<string, string[]>>({})

// Hierarchy state
const collapsedTicketIds = ref(new Set<number>())
const allNodes = ref<GanttTicketTreeNode[]>([])

const visibleNodes = computed(() => {
	const result: GanttTicketTreeNode[] = []
	const hiddenParents = new Set<number>()

	for (const node of allNodes.value) {
		const parents = node.ticket.related_tickets.parentticket ?? []
		const isHidden = parents.some(p =>
			collapsedTicketIds.value.has(p.id) || hiddenParents.has(p.id),
		)

		if (isHidden) {
			hiddenParents.add(node.ticket.id)
			continue
		}

		result.push(node)
	}

	return result
})

// Map hidden tickets to their visible ancestor for arrow re-routing
const hiddenToAncestor = computed(() => {
	const map = new Map<number, number>()
	const hiddenParents = new Set<number>()

	for (const node of allNodes.value) {
		const parents = node.ticket.related_tickets.parentticket ?? []
		const collapsedParent = parents.find(p =>
			collapsedTicketIds.value.has(p.id),
		)

		if (collapsedParent && tickets.value.has(collapsedParent.id)) {
			map.set(node.ticket.id, collapsedParent.id)
			hiddenParents.add(node.ticket.id)
		} else {
			const hiddenAncestor = parents.find(p => hiddenParents.has(p.id))
			if (hiddenAncestor) {
				const ancestorTarget = map.get(hiddenAncestor.id) ?? hiddenAncestor.id
				map.set(node.ticket.id, ancestorTarget)
				hiddenParents.add(node.ticket.id)
			}
		}
	}

	return map
})

function toggleCollapse(ticketId: number) {
	const newSet = new Set(collapsedTicketIds.value)
	if (newSet.has(ticketId)) {
		newSet.delete(ticketId)
	} else {
		newSet.add(ticketId)
	}
	collapsedTicketIds.value = newSet
}

function getRoundedDate(value: string | Date | undefined, fallback: Date | string, isStart: boolean) {
	return roundToNaturalDayBoundary(value ? new Date(value) : new Date(fallback), isStart)
}

function getTicketProjectTitle(ticket: ITicket): string | undefined {
	if (!props.includeSubprojects) {
		return undefined
	}

	const isProjectContext = filters.value.projectId > 0
	if (isProjectContext && ticket.project_id === filters.value.projectId) {
		return undefined
	}

	return ticket.project_id ? projectList.projects[ticket.project_id]?.title : undefined
}

function transformTicketToGanttBar(node: GanttTicketTreeNode): GanttBarModel {
	const t = node.ticket
	ganttTicketRouteTargets.value.set(String(t.id), t)
	const DEFAULT_SPAN_DAYS = 7

	// Use derived dates for dateless parents
	const effectiveEndDate = parseDateOrNull(t.end_date)
		|| parseDateOrNull(t.due_date)
		|| (node.hasDerivedDates ? node.derivedEndDate : null)
	const effectiveStartDate = parseDateOrNull(t.start_date) || (node.hasDerivedDates ? node.derivedStartDate : null)

	let startDate: Date
	let endDate: Date
	let dateType: GanttBarDateType

	if (effectiveStartDate && effectiveEndDate) {
		startDate = getRoundedDate(effectiveStartDate, effectiveStartDate, true)
		endDate = getRoundedDate(effectiveEndDate, effectiveEndDate, false)
		dateType = 'both'
	} else if (effectiveStartDate && !effectiveEndDate) {
		startDate = getRoundedDate(effectiveStartDate, effectiveStartDate, true)
		const defaultEnd = new Date(startDate)
		defaultEnd.setDate(defaultEnd.getDate() + DEFAULT_SPAN_DAYS)
		endDate = getRoundedDate(defaultEnd, defaultEnd, false)
		dateType = 'startOnly'
	} else if (!effectiveStartDate && effectiveEndDate) {
		endDate = getRoundedDate(effectiveEndDate, effectiveEndDate, false)
		const defaultStart = new Date(endDate)
		defaultStart.setDate(defaultStart.getDate() - DEFAULT_SPAN_DAYS)
		startDate = getRoundedDate(defaultStart, defaultStart, true)
		dateType = 'endOnly'
	} else {
		startDate = getRoundedDate(undefined, props.defaultTicketStartDate, true)
		endDate = getRoundedDate(undefined, props.defaultTicketEndDate, false)
		dateType = 'both'
	}

	const ticketColor = getHexColor(t.hex_color)

	return {
		id: String(t.id),
		start: startDate,
		end: endDate,
		meta: {
			label: t.title,
			projectTitle: getTicketProjectTitle(t),
			ticket: t,
			color: ticketColor,
			hasActualDates: Boolean(
				parseDateOrNull(t.start_date)
				&& (parseDateOrNull(t.end_date) || parseDateOrNull(t.due_date)),
			),
			dateType,
			isDone: t.done,
			isParent: node.isParent,
			hasDerivedDates: node.hasDerivedDates,
			indentLevel: node.indentLevel,
		},
	}
}

function updateDayWidthPixels() {
	const node = ganttContainer.value
	if (!node) return

	const rect = node.getBoundingClientRect()
	const styles = window.getComputedStyle(node)

	const marginLeft = parseFloat(styles.marginLeft) || 0
	const marginRight = parseFloat(styles.marginRight) || 0

	// max width without overflow
	const maxWidth = rect.width - marginLeft - marginRight - LABEL_COLUMN_WIDTH

	const dayCount = getTimelineDayCount()

	baseDayWidthPixels.value = Math.max(
		maxWidth / dayCount,
		DAY_WIDTH_PIXELS_MIN,
	)
}

// The container only exists once loading finished, so measure and observe when the element appears
// instead of on mount - otherwise the day width stays 0 until the next window resize.
watch(ganttContainer, el => {
	resizeObserver?.disconnect()
	resizeObserver = undefined

	if (!el) {
		return
	}

	updateDayWidthPixels()
	resizeObserver = new ResizeObserver(updateDayWidthPixels)
	resizeObserver.observe(el)
}, {flush: 'post', immediate: true})

onMounted(() => window.addEventListener('resize', updateDayWidthPixels))

onBeforeUnmount(() => {
	resizeObserver?.disconnect()
	window.removeEventListener('resize', updateDayWidthPixels)
})

watch(
	[dateFromDate, dateToDate],
	async () => {
		await nextTick()
		updateDayWidthPixels()
	},
	{flush: 'post'},
)

function scrollToToday() {
	const node = ganttContainer.value
	if (!node) return

	const today = new Date()
	const todayIndex = getCalendarDayDiff(dateFromDate.value, today)
	const target = todayIndex * dayWidthPixels.value - node.clientWidth / 2 + dayWidthPixels.value / 2

	node.scrollTo({
		left: Math.max(0, target),
		behavior: 'smooth',
	})
}

// Build the ticket tree when tickets change
watch(
	[tickets, filters],
	() => {
		allNodes.value = buildGanttTicketTree(tickets.value)
	},
	{deep: true, immediate: true},
)

// Derive bars, rows, and cells from visible nodes
watch(
	[visibleNodes, filters],
	() => {
		const bars: GanttBarModel[] = []
		const rows: string[] = []
		const cells: Record<string, string[]> = {}

		visibleNodes.value.forEach((node, index) => {
			const bar = transformTicketToGanttBar(node)

			// Check if ticket is visible in the current date range
			const hasAnyDate = Boolean(
				parseDateOrNull(node.ticket.start_date)
				|| parseDateOrNull(node.ticket.end_date)
				|| parseDateOrNull(node.ticket.due_date)
				|| node.hasDerivedDates,
			)
			if (!filters.value.showTicketsWithoutDates && !hasAnyDate) {
				return
			}
			if (bar.start > dateToDate.value || bar.end < dateFromDate.value) {
				return
			}

			bars.push(bar)

			const rowId = `row-${index}`
			rows.push(rowId)

			const rowCells: string[] = []
			timelineData.value.forEach((_, dayIndex) => {
				rowCells.push(`${rowId}-cell-${dayIndex}`)
			})
			cells[rowId] = rowCells
		})

		ganttBars.value = bars.map(bar => [bar])
		ganttRows.value = rows
		cellsByRow.value = cells
	},
	{deep: true, immediate: true},
)

// Compute bar positions for arrow rendering
const barPositions = computed(() => {
	const positions = new Map<number, GanttBarPosition>()
	const ds = dragState.value
	const dragPixelOffset = ds ? ds.currentDays * dayWidthPixels.value : 0

	ganttBars.value.forEach((rowBars, rowIndex) => {
		for (const bar of rowBars) {
			const ticketId = Number(bar.id)
			let x = computeBarX(bar.start)
			let width = computeBarWidth(bar)
			const y = rowIndex * ROW_HEIGHT + ROW_HEIGHT / 2

			// Apply drag/resize offset for the active bar
			if (ds && bar.id === ds.barId && dragPixelOffset !== 0) {
				if (isDragging.value) {
					x += dragPixelOffset
				} else if (isResizing.value) {
					if (ds.edge === 'start') {
						x += dragPixelOffset
						width -= dragPixelOffset
					} else {
						width += dragPixelOffset
					}
				}
			}

			positions.set(ticketId, {x, y, width, rowIndex})
		}
	})

	return positions
})

function computeBarX(date: Date): number {
	return getCalendarDayDiff(dateFromDate.value, date) * dayWidthPixels.value
}

function computeBarWidth(bar: GanttBarModel): number {
	return getNaturalDayCount(bar.start, bar.end) * dayWidthPixels.value
}

// Compute relation arrows
const relationArrows = computed<GanttArrow[]>(() => {
	return buildRelationArrows(tickets.value, barPositions.value, hiddenToAncestor.value)
})

const totalHeight = computed(() => ganttRows.value.length * ROW_HEIGHT)

// Compute parent-child group bands for visual grouping background
const GROUP_BAND_PADDING = 12

const parentGroupBands = computed(() => {
	const bands: Array<{ startIndex: number; endIndex: number; left: number; width: number }> = []
	const bars = ganttBars.value
	const positions = barPositions.value

	for (let i = 0; i < bars.length; i++) {
		const bar = bars[i]?.[0]
		if (!bar?.meta?.isParent) continue

		const parentLevel = bar.meta.indentLevel ?? 0
		let endIndex = i

		// Find last consecutive child with deeper indent
		for (let j = i + 1; j < bars.length; j++) {
			const childBar = bars[j]?.[0]
			const childLevel = childBar?.meta?.indentLevel ?? 0
			if (childLevel <= parentLevel) break
			endIndex = j
		}

		// Only create a band if there are actual children visible
		if (endIndex > i) {
			// Compute horizontal extent from bar positions
			let minX = Infinity
			let maxX = -Infinity

			for (let k = i; k <= endIndex; k++) {
				const ticketId = Number(bars[k]?.[0]?.id)
				const pos = positions.get(ticketId)
				if (!pos) continue
				minX = Math.min(minX, pos.x)
				maxX = Math.max(maxX, pos.x + pos.width)
			}

			if (minX < Infinity) {
				bands.push({
					startIndex: i,
					endIndex,
					left: Math.max(0, minX - GROUP_BAND_PADDING),
					width: maxX - minX + GROUP_BAND_PADDING * 2,
				})
			}
		}
	}

	return bands
})

function updateGanttTicket(id: string, newStart: Date, newEnd: Date) {
	const ticket = tickets.value.get(Number(id))
	if (!ticket) return

	const update: ITicketPartialWithId = {
		id: Number(id),
	}

	const hasStartDate = Boolean(parseDateOrNull(ticket.start_date))
	const hasEndDate = Boolean(parseDateOrNull(ticket.end_date))
	const hasDueDate = Boolean(parseDateOrNull(ticket.due_date))

	if (hasStartDate && hasEndDate) {
		// Both dates exist — update both
		update.start_date = roundToNaturalDayBoundary(newStart, true).toISOString()
		update.end_date = roundToNaturalDayBoundary(newEnd).toISOString()
	} else if (hasStartDate && !hasEndDate && hasDueDate) {
		// startDate + dueDate (no endDate) — treat as fully dated
		update.start_date = roundToNaturalDayBoundary(newStart, true).toISOString()
		update.due_date = roundToNaturalDayBoundary(newEnd).toISOString()
	} else if (hasStartDate && !hasEndDate) {
		// startOnly — only update startDate, don't persist the synthetic end
		update.start_date = roundToNaturalDayBoundary(newStart, true).toISOString()
	} else if (!hasStartDate && (hasEndDate || hasDueDate)) {
		// endOnly / dueOnly — only update the end side
		if (hasEndDate) {
			update.end_date = roundToNaturalDayBoundary(newEnd).toISOString()
		}
		if (hasDueDate) {
			update.due_date = roundToNaturalDayBoundary(newEnd).toISOString()
		}
	} else {
		// No dates at all — update both (existing behavior for dateless tickets)
		update.start_date = roundToNaturalDayBoundary(newStart, true).toISOString()
		update.end_date = roundToNaturalDayBoundary(newEnd).toISOString()
	}

	emit('update:ticket', update)
}

function openTicket(bar: GanttBarModel) {
	const ticket = ganttTicketRouteTargets.value.get(bar.id)
	router.push(ticket
		? ticketRoute(ticket)
		: {name: 'ticket.detail', params: {id: Number(bar.id)}})
}

// Double-click and drag detection
let lastClickTime = 0
let dragStarted = false

const DOUBLE_CLICK_THRESHOLD_MS = 500
const DRAG_THRESHOLD_PIXELS = 5

function handleBarPointerDown(bar: GanttBarModel, event: PointerEvent) {
	event.preventDefault()
	
	const barIndex = ganttBars.value.findIndex(barGroup => barGroup.some(b => b.id === bar.id))
	if (barIndex !== -1 && ganttRows.value[barIndex]) {
		focusTicketBar(ganttRows.value[barIndex])
	}
	
	const currentTime = Date.now()
	const timeDiff = currentTime - lastClickTime
	
	if (timeDiff < DOUBLE_CLICK_THRESHOLD_MS) {	
		openTicket(bar)
		lastClickTime = 0
		return
	}
	
	lastClickTime = currentTime
	dragStarted = false
	
	const startX = event.clientX
	const startY = event.clientY
	
	const handleMove = (e: PointerEvent) => {
		const diffX = Math.abs(e.clientX - startX)
		const diffY = Math.abs(e.clientY - startY)
		
		// Start drag if mouse moved more than threshhold
		if (!dragStarted && (diffX > DRAG_THRESHOLD_PIXELS || diffY > DRAG_THRESHOLD_PIXELS)) {	
			dragStarted = true
			document.removeEventListener('pointermove', handleMove)
			document.removeEventListener('pointerup', handleStop)
			startDrag(bar, event)
		}
	}
	
	const handleStop = () => {
		document.removeEventListener('pointermove', handleMove)
		document.removeEventListener('pointerup', handleStop)
		// If no drag was started, this was just a click (do nothing)
	}
	
	document.addEventListener('pointermove', handleMove)
	document.addEventListener('pointerup', handleStop)
}

function setCursor(cursor: string, barElement?: Element | null) {
	document.body.style.setProperty('cursor', cursor, 'important')
	if (barElement) {
		(barElement as HTMLElement).style.setProperty('cursor', cursor, 'important')
	}
}

function clearCursor(barElement?: Element | null) {
	document.body.style.removeProperty('cursor')
	if (barElement) {
		(barElement as HTMLElement).style.removeProperty('cursor')
	}
}

function startDrag(bar: GanttBarModel, event: PointerEvent) {
	event.preventDefault()
	
	isDragging.value = true
	dragState.value = {
		barId: bar.id,
		startX: event.clientX,
		originalStart: new Date(bar.start),
		originalEnd: new Date(bar.end),
		currentDays: 0,
	}
	
	const barGroup = (event.target as Element).closest('g')
	const barElement = barGroup?.querySelector('.gantt-bar')
	setCursor('grabbing', barElement)
	
	const handleMove = (e: PointerEvent) => {
		if (!dragState.value || !isDragging.value) return
		
		const diff = e.clientX - dragState.value.startX
		const days = Math.round(diff / dayWidthPixels.value)
		
		if (days !== dragState.value.currentDays) {
			dragState.value.currentDays = days
		}
	}
	
	const handleStop = () => {
		if (dragMoveHandler) {
			document.removeEventListener('pointermove', dragMoveHandler)
			dragMoveHandler = null
		}
		if (dragStopHandler) {
			document.removeEventListener('pointerup', dragStopHandler)
			dragStopHandler = null
		}
		
		clearCursor(barElement)
		
		if (dragState.value && dragState.value.currentDays !== 0) {
			const newStart = new Date(dragState.value.originalStart)
			newStart.setDate(newStart.getDate() + dragState.value.currentDays)
			const newEnd = new Date(dragState.value.originalEnd)
			newEnd.setDate(newEnd.getDate() + dragState.value.currentDays)
			
			updateGanttTicket(bar.id, newStart, newEnd)
		}
		
		isDragging.value = false
		dragState.value = null
	}
	
	// Store handlers for cleanup
	dragMoveHandler = handleMove
	dragStopHandler = handleStop
	
	document.addEventListener('pointermove', handleMove)
	document.addEventListener('pointerup', handleStop)
}

function startResize(bar: GanttBarModel, edge: 'start' | 'end', event: PointerEvent) {
	event.preventDefault()
	event.stopPropagation() // Prevent drag from triggering
	
	isResizing.value = true
	dragState.value = {
		barId: bar.id,
		startX: event.clientX,
		originalStart: new Date(bar.start),
		originalEnd: new Date(bar.end),
		currentDays: 0,
		edge,
	}
	
	const barGroup = (event.target as Element).closest('g')
	const barElement = barGroup?.querySelector('.gantt-bar')
	setCursor('col-resize', barElement)
	
	const handleMove = (e: PointerEvent) => {
		if (!dragState.value || !isResizing.value) return
		
		const diff = e.clientX - dragState.value.startX
		const days = Math.round(diff / dayWidthPixels.value)
		
		if (edge === 'start') {
			const newStart = new Date(dragState.value.originalStart)
			newStart.setDate(newStart.getDate() + days)
			if (newStart >= dragState.value.originalEnd) return
		} else {
			const newEnd = new Date(dragState.value.originalEnd)
			newEnd.setDate(newEnd.getDate() + days)
			if (newEnd <= dragState.value.originalStart) return
		}
		
		if (days !== dragState.value.currentDays) {
			dragState.value.currentDays = days
		}
	}
	
	const handleStop = () => {
		if (dragMoveHandler) {
			document.removeEventListener('pointermove', dragMoveHandler)
			dragMoveHandler = null
		}
		if (dragStopHandler) {
			document.removeEventListener('pointerup', dragStopHandler)
			dragStopHandler = null
		}
		
		clearCursor(barElement)
		
		if (dragState.value && dragState.value.currentDays !== 0) {
			if (edge === 'start') {
				const newStart = new Date(dragState.value.originalStart)
				newStart.setDate(newStart.getDate() + dragState.value.currentDays)
				
				// Ensure start doesn't go past end
				if (newStart < dragState.value.originalEnd) {
					updateGanttTicket(bar.id, newStart, dragState.value.originalEnd)
				}
			} else {
				const newEnd = new Date(dragState.value.originalEnd)
				newEnd.setDate(newEnd.getDate() + dragState.value.currentDays)
				
				// Ensure end doesn't go before start
				if (newEnd > dragState.value.originalStart) {
					updateGanttTicket(bar.id, dragState.value.originalStart, newEnd)
				}
			}
		}
		
		isResizing.value = false
		dragState.value = null
	}
	
	// Store handlers for cleanup
	dragMoveHandler = handleMove
	dragStopHandler = handleStop
	
	document.addEventListener('pointermove', handleMove)
	document.addEventListener('pointerup', handleStop)
}

function handleFocusChange(payload: { row: string | null; cell: number | null }) {
	currentFocusedRow.value = payload.row
	currentFocusedCell.value = payload.cell
}

function handleEnterPressed(payload: { row: string; cell: number }) {
	const rowIndex = ganttRows.value.indexOf(payload.row)
	if (rowIndex !== -1 && ganttBars.value[rowIndex]?.[0]) {
		const bar = ganttBars.value[rowIndex][0]
		openTicket(bar)
	}
}

function focusTicketBar(rowId: string) {
	setTimeout(() => {
		const ticketBarElement = document.querySelector(`[data-row-id="${rowId}"] [role="slider"]`) as HTMLElement
		if (ticketBarElement) {
			ticketBarElement.focus({preventScroll: true})
		}
	}, 0)
}

defineExpose({
	scrollToToday,
})

onUnmounted(() => {
	if (dragMoveHandler) {
		document.removeEventListener('pointermove', dragMoveHandler)
		dragMoveHandler = null
	}
	if (dragStopHandler) {
		document.removeEventListener('pointerup', dragStopHandler)
		dragStopHandler = null
	}
	document.body.style.removeProperty('cursor')
})
</script>

<style scoped lang="scss">
.gantt-container {
	overflow-x: auto;
	max-inline-size: 100%;
	min-inline-size: 0;
	overscroll-behavior-x: contain;
	scrollbar-color: var(--grey-300) transparent;
	scrollbar-width: thin;
}

.gantt-skeleton {
	overflow-x: hidden;
	display: flex;
	flex-direction: column;
	gap: var(--space-3, .75rem);
	padding: var(--space-3, .75rem);

	&__row {
		display: flex;
		align-items: center;
		gap: var(--space-3, .75rem);
	}
}

.gantt-chart-wrapper {
	inline-size: max-content;
	min-inline-size: 100%;
	position: relative;
}

.gantt-header {
	display: flex;
	position: sticky;
	inset-block-start: 0;
	z-index: 12;
}

.gantt-label-header {
	position: sticky;
	inset-inline-start: 0;
	z-index: 14;
	display: flex;
	align-items: flex-end;
	flex: 0 0 var(--gantt-label-width);
	inline-size: var(--gantt-label-width);
	padding-block: .5rem;
	padding-inline: .75rem;
	background: var(--surface-primary);
	border-block-end: 1px solid var(--border-subtle);
	border-inline-end: 1px solid var(--border-subtle);
	color: var(--text-secondary);
	font-size: var(--text-meta-xs, .75rem);
	font-weight: 700;
	letter-spacing: .02em;
	text-transform: uppercase;
}

.gantt-rows-container {
	position: relative;
}

.gantt-rows {
	position: relative;
}

.gantt-row-content {
	display: flex;
	min-block-size: 40px;
}

.gantt-row-label {
	position: sticky;
	inset-inline-start: 0;
	z-index: 6;
	display: flex;
	align-items: center;
	gap: .375rem;
	flex: 0 0 var(--gantt-label-width);
	inline-size: var(--gantt-label-width);
	min-inline-size: 0;
	padding-inline: .5rem .75rem;
	background: var(--bg-sidebar);
	border-inline-end: 1px solid var(--border-subtle);
	color: var(--text-primary);
	font-size: .8125rem;
	line-height: 1.2;
	cursor: default;
}

.gantt-row-toggle,
.gantt-row-toggle-spacer {
	display: inline-flex;
	align-items: center;
	justify-content: center;
	flex: 0 0 1rem;
	inline-size: 1rem;
	block-size: 1rem;
}

.gantt-row-toggle {
	padding: 0;
	border: 0;
	border-radius: var(--radius-sm);
	background: transparent;
	color: var(--text-secondary);
	font-size: .625rem;
	cursor: pointer;

	&:hover {
		background: var(--surface-elevated);
		color: var(--text-primary);
	}

	&:focus-visible {
		outline: 2px solid var(--accent-primary);
		outline-offset: 1px;
	}
}

.gantt-row-dot {
	flex: 0 0 .5rem;
	inline-size: .5rem;
	block-size: .5rem;
	border-radius: var(--radius-full, 50%);
	box-shadow: 0 0 0 2px color-mix(in srgb, currentcolor 10%, transparent);
}

.gantt-row-label-text {
	display: flex;
	align-items: center;
	gap: .375rem;
	min-inline-size: 0;
	overflow: hidden;
}

.gantt-row-title {
	overflow: hidden;
	text-overflow: ellipsis;
	white-space: nowrap;
	font-weight: 500;

	&.is-done {
		color: var(--text-secondary);
		text-decoration: line-through;
	}
}

.gantt-row-project {
	flex: 0 0 auto;
	max-inline-size: 45%;
	overflow: hidden;
	text-overflow: ellipsis;
	white-space: nowrap;
	color: var(--text-muted);
	font-size: .6875rem;
}

.gantt-row-timeline {
	position: relative;
	flex: 0 0 auto;
}

.gantt-group-band {
	position: absolute;
	background: color-mix(in srgb, var(--accent-primary) 6%, transparent);
	border: 1px solid color-mix(in srgb, var(--accent-primary) 14%, transparent);
	border-radius: var(--radius-md, 6px);
	pointer-events: none;
	z-index: 1;
}
</style>
