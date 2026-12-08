<template>
	<component
		:is="is"
		class="switch-view"
	>
		<slot />
	</component>
</template>

<script setup lang="ts">
import type {Component} from 'vue'

withDefaults(defineProps<{
	is?: string | Component,
}>(), {
	is: 'div',
})
</script>

<style lang="scss" scoped>
.switch-view {
	background: var(--surface-elevated, var(--grey-100));
	display: inline-flex;
	align-items: center;
	gap: .125rem;
	border: 1px solid var(--border-subtle, var(--grey-200));
	border-radius: var(--radius-md, #{$radius});
	font-size: .75rem;
	box-shadow: none;
	padding: .2rem;
}

::v-slotted(.switch-view-button) {
	padding: .3125rem .625rem;
	display: inline-flex;
	align-items: center;
	white-space: nowrap;
	border-radius: var(--radius-sm, #{$radius});
	color: var(--text-secondary);
	font-weight: 500;
	transition: background-color 100ms, color 100ms, box-shadow 100ms;

	&:not(:last-child) {
		margin-inline-end: 0;
	}

	&:hover {
		color: var(--text-primary);
		background: color-mix(in srgb, var(--surface-primary) 60%, transparent);
	}

	&.is-active {
		color: var(--text-primary);
		background: var(--surface-primary);
		font-weight: 600;
		box-shadow: var(--shadow-xs);
	}
}
</style>
