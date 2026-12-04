<template>
	<div
		class="ui-skeleton-group"
		:role="label ? 'status' : undefined"
		:aria-label="label"
		:aria-hidden="label ? undefined : 'true'"
	>
		<span
			v-for="index in lineCount"
			:key="index"
			class="ui-skeleton"
			:class="`ui-skeleton--${radius}`"
			:style="{
				inlineSize: index === lineCount && lineCount > 1 ? '75%' : width,
				blockSize: height,
			}"
		/>
	</div>
</template>

<script setup lang="ts">
import {computed} from 'vue'

export type SkeletonRadius = 'sm' | 'md' | 'lg' | 'full'

const props = withDefaults(defineProps<{
	width?: string,
	height?: string,
	radius?: SkeletonRadius,
	lines?: number,
	label?: string,
}>(), {
	width: '100%',
	height: '1rem',
	radius: 'md',
	lines: 1,
	label: undefined,
})

defineOptions({
	name: 'UiSkeleton',
})

const lineCount = computed(() => Math.max(1, Math.floor(props.lines)))
</script>

<style lang="scss" scoped>
.ui-skeleton-group {
	display: flex;
	flex-direction: column;
	gap: var(--space-2, 0.5rem);
}

.ui-skeleton {
	display: block;
	background-color: var(--surface-elevated, var(--grey-200));
	background-image: linear-gradient(
		90deg,
		var(--surface-elevated, var(--grey-200)) 0%,
		var(--border-subtle, var(--grey-300)) 50%,
		var(--surface-elevated, var(--grey-200)) 100%
	);
	background-size: 200% 100%;
	animation: ui-skeleton-shimmer 1.4s ease-in-out infinite;

	&--sm {
		border-radius: var(--radius-sm, 6px);
	}

	&--md {
		border-radius: var(--radius-md, 8px);
	}

	&--lg {
		border-radius: var(--radius-lg, 12px);
	}

	&--full {
		border-radius: var(--radius-full, 9999px);
	}

	@media (prefers-reduced-motion: reduce) {
		animation: none;
		background-image: none;
	}
}

@keyframes ui-skeleton-shimmer {
	0% {
		background-position: 200% 0;
	}

	100% {
		background-position: -200% 0;
	}
}
</style>
