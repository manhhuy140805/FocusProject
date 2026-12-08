<template>
	<div
		class="done-donut"
		:data-done="done"
		:data-open="open"
	>
		<div class="done-donut__chart">
			<svg
				viewBox="0 0 120 120"
				role="img"
				:aria-label="`${$t('yourWork.charts.done')}: ${done}, ${$t('yourWork.charts.open')}: ${open}`"
			>
				<circle
					class="done-donut__track"
					cx="60"
					cy="60"
					r="46"
					fill="none"
					stroke-width="18"
				/>
				<circle
					v-if="doneLength > 0"
					class="done-donut__segment done-donut__segment--done"
					cx="60"
					cy="60"
					r="46"
					fill="none"
					stroke-width="18"
					:stroke-dasharray="`${doneLength} ${circumference}`"
					transform="rotate(-90 60 60)"
				/>
				<circle
					v-if="openLength > 0"
					class="done-donut__segment done-donut__segment--open"
					cx="60"
					cy="60"
					r="46"
					fill="none"
					stroke-width="18"
					:stroke-dasharray="`${openLength} ${circumference}`"
					:stroke-dashoffset="-doneLength"
					transform="rotate(-90 60 60)"
				/>
			</svg>
		</div>

		<ul class="done-donut__legend">
			<li
				class="done-donut__legend-item"
				data-status="done"
			>
				<span
					class="done-donut__swatch done-donut__swatch--done"
					aria-hidden="true"
				/>
				<span class="done-donut__legend-label">
					{{ $t('yourWork.charts.done') }}
				</span>
				<span class="done-donut__legend-count">{{ done }}</span>
			</li>
			<li
				class="done-donut__legend-item"
				data-status="open"
			>
				<span
					class="done-donut__swatch done-donut__swatch--open"
					aria-hidden="true"
				/>
				<span class="done-donut__legend-label">
					{{ $t('yourWork.charts.open') }}
				</span>
				<span class="done-donut__legend-count">{{ open }}</span>
			</li>
		</ul>
	</div>
</template>

<script setup lang="ts">
import {computed} from 'vue'

const props = defineProps<{
	done: number,
	open: number,
}>()

const RADIUS = 46
const circumference = 2 * Math.PI * RADIUS

const total = computed(() => props.done + props.open)
const doneLength = computed(() => total.value === 0 ? 0 : (props.done / total.value) * circumference)
const openLength = computed(() => total.value === 0 ? 0 : (props.open / total.value) * circumference)
</script>

<style lang="scss" scoped>
.done-donut {
	display: flex;
	align-items: center;
	justify-content: center;
	gap: var(--space-6);
	flex-wrap: wrap;
	min-block-size: 12rem;
}

.done-donut__chart {
	flex: 0 0 auto;
	inline-size: 10rem;
	block-size: 10rem;
}

.done-donut__track {
	stroke: var(--surface-elevated);
}

.done-donut__segment {
	transition: stroke-dasharray 0.3s ease;

	&--done {
		stroke: var(--success);
	}

	&--open {
		stroke: var(--accent-primary);
	}
}

.done-donut__legend {
	margin: 0;
	padding: 0;
	list-style: none;
	display: flex;
	flex-direction: column;
	gap: var(--space-2);
	min-inline-size: 9rem;
}

.done-donut__legend-item {
	display: flex;
	align-items: center;
	gap: var(--space-2);
	font-size: var(--text-body, 0.875rem);
	color: var(--text-primary);
}

.done-donut__swatch {
	flex-shrink: 0;
	inline-size: 0.625rem;
	block-size: 0.625rem;
	border-radius: var(--radius-sm, 4px);

	&--done {
		background-color: var(--success);
	}

	&--open {
		background-color: var(--accent-primary);
	}
}

.done-donut__legend-label {
	flex: 1;
}

.done-donut__legend-count {
	font-weight: 700;
	font-variant-numeric: tabular-nums;
}

@media (prefers-reduced-motion: reduce) {
	.done-donut__segment {
		transition: none;
	}
}
</style>
