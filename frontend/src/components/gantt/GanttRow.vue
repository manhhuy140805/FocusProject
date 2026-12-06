<template>
	<GanttRowPrimitive
		:id="id"
		@focus="onFocus"
		@select="onSelect"
	>
		<div
			class="gantt-row-inner"
			:class="{'is-alt': index % 2 === 1}"
			role="presentation"
		>
			<slot />
		</div>
	</GanttRowPrimitive>
</template>

<script setup lang="ts">
import GanttRowPrimitive from '@/components/gantt/primitives/GanttRowPrimitive.vue'

const props = defineProps<{ 
	id: string
	index: number 
}>()
const emit = defineEmits<{
  (e: 'focus', id: string): void
  (e: 'select', id: string): void
}>()
const onFocus = () => emit('focus', props.id)
const onSelect = () => emit('select', props.id)
</script>

<style scoped>
.gantt-row-inner {
	inline-size: 100%;
	transition: background-color var(--transition-fast, 120ms ease);
}

.gantt-row-inner.is-alt {
	background: color-mix(in srgb, var(--surface-elevated) 45%, transparent);
}

.gantt-row-inner:hover {
	background: color-mix(in srgb, var(--accent-primary) 4%, transparent);
}
</style>
