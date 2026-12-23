<template>
	<div
		v-if="labels?.length > 0"
		class="label-wrapper"
	>
		<XLabel
			v-for="label in displayLabels"
			:key="label.id"
			:label="label"
		/>
		<span
			v-if="hiddenLabels.length > 0"
			:title="hiddenLabels.map(label => label.title).join(', ')"
			:aria-label="hiddenLabels.map(label => label.title).join(', ')"
			class="tag label-overflow"
		>
			+{{ hiddenLabels.length }}
		</span>
	</div>
</template>

<script setup lang="ts">
import {computed} from 'vue'

import type {Label} from '@/client/generated'
import XLabel from '@/components/tickets/partials/Label.vue'

const props = withDefaults(defineProps<{
	labels: Label[],
	max?: number,
}>(), {
	max: undefined,
})

const sortedLabels = computed(() =>
	Array.from(new Map(props.labels.map(label => [label.id, label])).values())
		.sort((a, b) => (a.title ?? '').localeCompare(b.title ?? '')),
)

const displayLabels = computed(() => props.max === undefined
	? sortedLabels.value
	: sortedLabels.value.slice(0, props.max),
)

const hiddenLabels = computed(() => props.max === undefined
	? []
	: sortedLabels.value.slice(props.max),
)
</script>

<style lang="scss" scoped>
.label-wrapper {
	display: inline-flex;
	flex-wrap: wrap;
	gap: 0.25rem;
	align-items: flex-start;

	:deep(.tag) {
		margin: 0;
	}
}

.label-overflow {
	flex: 0 0 auto;
	padding-inline: .375rem;
	border: 1px solid var(--border-subtle);
	background: var(--surface-elevated, var(--grey-100));
	color: var(--text-secondary);
	font-size: .75rem;
	font-weight: 600;
	white-space: nowrap;
}
</style>
