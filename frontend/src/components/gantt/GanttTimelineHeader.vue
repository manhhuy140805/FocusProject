<template>
	<div
		class="gantt-timeline"
		role="columnheader"
		:aria-label="$t('project.gantt.timelineHeader')"
	>
		<!-- Upper timeunit for months -->
		<div
			class="gantt-timeline-months"
			role="row"
			:aria-label="$t('project.gantt.monthsRow')"
		>
			<div
				v-for="monthGroup in monthGroups"
				:key="monthGroup.key"
				class="timeunit-month"
				:style="{ width: `${monthGroup.width}px` }"
				role="columnheader"
				:aria-label="$t('project.gantt.monthLabel', {month: monthGroup.label})"
			>
				{{ monthGroup.label }}
			</div>
		</div>
        
		<!-- Lower timeunit for days -->
		<div
			class="gantt-timeline-days"
			role="row"
			:aria-label="$t('project.gantt.daysRow')"
		>
			<div
				v-for="date in timelineData"
				:key="date.toISOString()"
				class="timeunit"
				:style="{ width: `${dayWidthPixels}px` }"
				role="columnheader"
				:aria-label="dateIsToday(date) 
					? $t('project.gantt.dayLabelToday', {
						date: date.toLocaleDateString(),
						weekday: weekDayFromDate(date)
					})
					: $t('project.gantt.dayLabel', {
						date: date.toLocaleDateString(),
						weekday: weekDayFromDate(date)
					})"
			>
				<div
					class="timeunit-wrapper"
					:class="{'today': dateIsToday(date), 'is-weekend': dateIsWeekend(date)}"
				>
					<span>{{ date.getDate() }}</span>
					<span class="weekday">
						{{ weekDayFromDate(date) }}
					</span>
				</div>
			</div>
		</div>
	</div>
</template>

<script setup lang="ts">
import {computed} from 'vue'
import {useGlobalNow} from '@/composables/useGlobalNow'
import {useWeekDayFromDate} from '@/helpers/time/formatDate'
import dayjs from 'dayjs'

const props = defineProps<{
    timelineData: Date[]
    dayWidthPixels: number
}>()

const weekDayFromDate = useWeekDayFromDate()
const { now: today } = useGlobalNow()

const dateIsToday = computed(() => {
	const todayStr = today.value.toDateString()
	return (date: Date) => date.toDateString() === todayStr
})

function dateIsWeekend(date: Date): boolean {
	const day = date.getDay()
	return day === 0 || day === 6
}

const monthGroups = computed(() => {
	const groups = props.timelineData.reduce(
		(groups, date) => {
			const month = date.getMonth()
			const year = date.getFullYear()
			const key = `${year}-${month}`

			const lastGroup = groups[groups.length - 1]
			if (lastGroup?.key === key) {
				lastGroup.width += props.dayWidthPixels
			} else {
				groups.push({
					key,
					label: dayjs(date).format('MMMM YYYY'),
					width: props.dayWidthPixels,
				})
			}

			return groups
		},
		[] as Array<{key: string; label: string; width: number}>,
	)

	return groups
})
</script>

<style scoped lang="scss">
.gantt-timeline {
	background: var(--surface-primary);
	border-block-end: 1px solid var(--border-subtle);
	position: sticky;
	inset-block-start: 0;
	z-index: 12;
	flex: 0 0 auto;
}

.gantt-timeline-months {
	display: flex;

	.timeunit-month {
		background: var(--surface-elevated);
		font-family: $vikunja-font;
		font-weight: 700;
		border-inline-end: 1px solid var(--border-subtle);
		padding: .375rem 0;
		text-align: center;
		font-size: .8125rem;
		letter-spacing: .01em;
		color: var(--text-secondary);
		white-space: nowrap;
		overflow: hidden;
	}
}

.gantt-timeline-days {
	display: flex;

	.timeunit {
		.timeunit-wrapper {
			margin: .25rem;
			padding: .25rem 0;
			font-size: .75rem;
			display: flex;
			flex-direction: column;
			align-items: center;
			justify-content: center;
			inline-size: calc(100% - .5rem);
			min-block-size: 2.25rem;
			border-radius: var(--radius-sm, 4px);
			color: var(--text-primary);
			font-family: $vikunja-font;
			line-height: 1.15;
			transition:
				background-color var(--transition-fast, 120ms ease),
				color var(--transition-fast, 120ms ease);

			&.is-weekend:not(.today) {
				color: var(--text-muted);
			}

			&.today {
				background: var(--accent-primary);
				color: #ffffff;
				font-weight: 700;
				box-shadow: var(--shadow-xs);
			}

			.weekday {
				font-size: .625rem;
				opacity: .85;
			}
		}
	}
}
</style>
