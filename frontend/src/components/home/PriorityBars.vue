<template>
	<div class="priority-bars">
		<div
			v-for="bucket in buckets"
			:key="bucket.priority"
			class="priority-bar"
			:data-priority="bucket.priority"
		>
			<span
				class="priority-bar__count"
				:aria-label="`${bucket.label}: ${bucket.count}`"
			>
				{{ bucket.count }}
			</span>
			<span class="priority-bar__track">
				<span
					class="priority-bar__fill"
					:class="`priority-bar__fill--${bucket.priority}`"
					:style="{height: heightPercent(bucket.count)}"
				/>
			</span>
			<span class="priority-bar__label">
				{{ bucket.label }}
			</span>
		</div>
	</div>
</template>

<script setup lang="ts">
import {computed} from 'vue'

export interface PriorityBucket {
	priority: number,
	label: string,
	count: number,
}

const props = defineProps<{
	buckets: PriorityBucket[],
}>()

const maxCount = computed(() => props.buckets.reduce((max, bucket) => Math.max(max, bucket.count), 0))

function heightPercent(count: number): string {
	if (maxCount.value === 0) {
		return '0%'
	}

	// An empty bucket still gets a hairline so the axis stays readable.
	return count === 0 ? '2px' : `${Math.round((count / maxCount.value) * 100)}%`
}
</script>

<style lang="scss" scoped>
.priority-bars {
	display: grid;
	grid-template-columns: repeat(6, minmax(0, 1fr));
	gap: var(--space-3);
	align-items: end;
	min-block-size: 12rem;
}

.priority-bar {
	display: flex;
	flex-direction: column;
	align-items: center;
	justify-content: flex-end;
	gap: var(--space-2);
	block-size: 100%;
}

.priority-bar__count {
	font-size: var(--text-meta, 0.75rem);
	font-weight: 700;
	color: var(--text-secondary);
	font-variant-numeric: tabular-nums;
}

.priority-bar__track {
	display: flex;
	align-items: flex-end;
	justify-content: center;
	inline-size: 100%;
	flex: 1;
	border-block-end: 1px solid var(--border-subtle);
}

.priority-bar__fill {
	inline-size: 55%;
	min-block-size: 2px;
	border-radius: var(--radius-sm, 4px) var(--radius-sm, 4px) 0 0;
	background-color: var(--accent-primary);

	&--5,
	&--4 {
		background-color: var(--danger);
	}

	&--3 {
		background-color: var(--warning);
	}

	&--2 {
		background-color: var(--info);
	}

	&--1,
	&--0 {
		background-color: var(--text-secondary);
	}
}

.priority-bar__label {
	font-size: var(--text-meta-xs, 0.75rem);
	color: var(--text-secondary);
	text-align: center;
	overflow: hidden;
	text-overflow: ellipsis;
	white-space: nowrap;
	max-inline-size: 100%;
}
</style>
