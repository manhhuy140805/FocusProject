<template>
	<svg
		class="gantt-relation-arrows"
		:width="width"
		:height="height"
		xmlns="http://www.w3.org/2000/svg"
		aria-hidden="true"
	>
		<defs>
			<marker
				id="arrowhead-danger"
				markerWidth="7"
				markerHeight="7"
				refX="5.5"
				refY="3.5"
				orient="auto"
			>
				<polygon
					points="0,0 6.5,3.5 0,7"
					fill="var(--status-danger)"
				/>
			</marker>
			<marker
				id="arrowhead-grey"
				markerWidth="7"
				markerHeight="7"
				refX="5.5"
				refY="3.5"
				orient="auto"
			>
				<polygon
					points="0,0 6.5,3.5 0,7"
					fill="var(--text-muted)"
				/>
			</marker>
		</defs>

		<!-- Soft halo under the line keeps arrows readable across bars and grid lines -->
		<path
			v-for="(arrow, index) in arrows"
			:key="`halo-${index}`"
			:d="computePath(arrow)"
			stroke="var(--surface-primary)"
			stroke-width="4.5"
			stroke-linecap="round"
			fill="none"
			opacity="0.7"
			class="gantt-arrow-halo"
		/>

		<path
			v-for="(arrow, index) in arrows"
			:key="`arrow-${index}`"
			:d="computePath(arrow)"
			:stroke="getArrowColor(arrow)"
			stroke-width="1.75"
			stroke-linecap="round"
			fill="none"
			:stroke-dasharray="arrow.relationKind === 'precedes' ? '6,4' : 'none'"
			:marker-end="getMarkerEnd(arrow)"
			class="gantt-arrow"
		/>
	</svg>
</template>

<script setup lang="ts">
import type {GanttArrow} from '@/helpers/ganttRelationArrows'

defineProps<{
	arrows: GanttArrow[]
	width: number
	height: number
	rowHeight: number
}>()

/**
 * Computes a bezier curve path for an arrow.
 * Uses horizontal bezier curves that curve around obstacles.
 */
function computePath(arrow: GanttArrow): string {
	const {startX, startY, endX, endY} = arrow

	// Horizontal distance
	const dx = endX - startX
	const dy = endY - startY

	// Control point offset (how much the curve bends)
	const cpOffset = Math.min(Math.abs(dx) * 0.4, 60)

	if (dx >= 0) {
		// Target is to the right - simple S-curve
		const cp1x = startX + cpOffset
		const cp1y = startY
		const cp2x = endX - cpOffset
		const cp2y = endY

		return `M ${startX} ${startY} C ${cp1x} ${cp1y}, ${cp2x} ${cp2y}, ${endX} ${endY}`
	} else {
		// Target is to the left - need to route around
		// Go right first, then down/up, then left to target
		const routeOffset = 30
		const midY = startY + (dy > 0 ? routeOffset : -routeOffset)

		const cp1x = startX + routeOffset
		const cp1y = startY
		const cp2x = startX + routeOffset
		const cp2y = midY

		const cp3x = endX - routeOffset
		const cp3y = midY
		const cp4x = endX - routeOffset
		const cp4y = endY

		return `M ${startX} ${startY} ` +
			`C ${cp1x} ${cp1y}, ${cp2x} ${cp2y}, ${startX + routeOffset} ${midY} ` +
			`L ${endX - routeOffset} ${midY} ` +
			`C ${cp3x} ${cp3y}, ${cp4x} ${cp4y}, ${endX} ${endY}`
	}
}

function getArrowColor(arrow: GanttArrow): string {
	return arrow.relationKind === 'blocking' ? 'var(--status-danger)' : 'var(--text-muted)'
}

function getMarkerEnd(arrow: GanttArrow): string {
	return arrow.relationKind === 'blocking'
		? 'url(#arrowhead-danger)'
		: 'url(#arrowhead-grey)'
}
</script>

<style scoped lang="scss">
.gantt-relation-arrows {
	position: absolute;
	inset-block-start: 0;
	inset-inline-start: var(--gantt-label-width, 220px);
	pointer-events: none;
	z-index: 5;
}

.gantt-arrow {
	opacity: 0.9;
}
</style>
