<template>
	<div class="gantt-grid-lines">
		<svg
			class="gantt-vertical-lines"
			:width="totalWidth"
			:height="height"
			xmlns="http://www.w3.org/2000/svg"
			shape-rendering="crispEdges"
			aria-hidden="true"
		>
			<!-- Weekend column shading -->
			<rect
				v-for="rect in weekendColumns"
				:key="`weekend-${rect.index}`"
				:x="rect.index * dayWidthPixels"
				:y="0"
				:width="dayWidthPixels"
				:height="height"
				fill="var(--surface-elevated)"
				opacity="0.4"
			/>

			<!-- Today column highlight -->
			<rect
				v-if="todayIndex >= 0"
				:x="todayIndex * dayWidthPixels"
				:y="0"
				:width="dayWidthPixels"
				:height="height"
				fill="var(--accent-primary)"
				opacity="0.06"
			/>

			<line
				v-for="(date, index) in timelineData"
				:key="date.toISOString()"
				:x1="index * dayWidthPixels"
				:y1="0"
				:x2="index * dayWidthPixels"
				:y2="height"
				:stroke="isMonthStart(date) ? 'var(--grey-300)' : 'var(--border-subtle)'"
				:stroke-width="isMonthStart(date) ? 1 : 0.75"
			/>

			<!-- Today indicator line -->
			<g v-if="todayIndex >= 0">
				<line
					class="gantt-today-line"
					:x1="todayIndex * dayWidthPixels + dayWidthPixels / 2"
					:y1="0"
					:x2="todayIndex * dayWidthPixels + dayWidthPixels / 2"
					:y2="height"
					stroke="var(--accent-primary)"
					stroke-width="2"
				/>
				<circle
					:cx="todayIndex * dayWidthPixels + dayWidthPixels / 2"
					cy="5"
					r="3.5"
					fill="var(--accent-primary)"
				/>
			</g>
		</svg>
	</div>
</template>

<script setup lang="ts">
import {computed} from 'vue'
import {useGlobalNow} from '@/composables/useGlobalNow'

const props = defineProps<{
	timelineData: Date[]
	totalWidth: number
	height: number
	dayWidthPixels: number
}>()

const {now} = useGlobalNow()

const todayIndex = computed(() => {
	const todayStr = now.value.toDateString()
	return props.timelineData.findIndex(date => date.toDateString() === todayStr)
})

const weekendColumns = computed(() => props.timelineData
	.map((date, index) => ({date, index}))
	.filter(({date}) => isWeekend(date)))

function isWeekend(date: Date): boolean {
	const day = date.getDay()
	return day === 0 || day === 6
}

function isMonthStart(date: Date): boolean {
	return date.getDate() === 1
}
</script>

<style scoped lang="scss">
.gantt-grid-lines {
	position: absolute;
	inset-block-start: 0;
	inset-inline-start: var(--gantt-label-width, 220px);
	z-index: 1;
	pointer-events: none;
}

.gantt-vertical-lines {
	position: absolute;
	inset-block-start: 0;
	inset-inline-start: 0;
}
</style>
