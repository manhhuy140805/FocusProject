<template>
	<div
		class="ui-empty-state"
		:class="{'ui-empty-state--compact': compact}"
	>
		<div
			v-if="$slots.icon || icon"
			class="ui-empty-state__icon"
			aria-hidden="true"
		>
			<slot name="icon">
				<Icon :icon="icon!" />
			</slot>
		</div>
		<h3 class="ui-empty-state__title">
			{{ title }}
		</h3>
		<p
			v-if="description"
			class="ui-empty-state__description"
		>
			{{ description }}
		</p>
		<div
			v-if="$slots.default"
			class="ui-empty-state__body"
		>
			<slot />
		</div>
		<div
			v-if="$slots.actions"
			class="ui-empty-state__actions"
		>
			<slot name="actions" />
		</div>
	</div>
</template>

<script setup lang="ts">
import type {PropType} from 'vue'
import type {IconProp} from '@fortawesome/fontawesome-svg-core'

defineProps({
	icon: {type: [String, Array, Object] as PropType<IconProp>, default: 'layer-group'},
	title: {type: String, required: true},
	description: {type: String, default: ''},
	compact: {type: Boolean, default: false},
})
</script>

<style lang="scss" scoped>
.ui-empty-state {
	display: flex;
	flex-direction: column;
	align-items: center;
	justify-content: center;
	text-align: center;
	padding-block: var(--space-8, 2rem);
	padding-inline: var(--space-6, 1.5rem);
	border: 1px dashed var(--border-subtle, var(--border));
	border-radius: var(--radius-lg, 12px);
	background-color: var(--surface-primary, var(--white));
	color: var(--text-primary, var(--text));

	&--compact {
		padding-block: var(--space-5, 1.25rem);
		padding-inline: var(--space-4, 1rem);
	}
}

.ui-empty-state__icon {
	display: inline-flex;
	align-items: center;
	justify-content: center;
	inline-size: 2.75rem;
	block-size: 2.75rem;
	border-radius: var(--radius-full, 9999px);
	background-color: var(--surface-elevated, var(--grey-100));
	color: var(--accent-primary, var(--primary));
	font-size: 1.125rem;
	margin-block-end: var(--space-3, 0.75rem);
}

.ui-empty-state__title {
	margin: 0;
	font-family: var(--font-display, $vikunja-font);
	font-size: var(--text-card-title, 1rem);
	font-weight: 700 !important;
	color: var(--text-primary, var(--text-strong));
	line-height: var(--leading-tight, 1.25);
}

.ui-empty-state__description {
	margin-block: var(--space-2, 0.5rem) 0;
	margin-inline: 0;
	max-inline-size: 40ch;
	font-size: var(--text-body, 0.875rem);
	color: var(--text-secondary, var(--text-muted));
	line-height: var(--leading-normal, 1.5);
}

.ui-empty-state__body {
	margin-block-start: var(--space-3, 0.75rem);
}

.ui-empty-state__actions {
	display: flex;
	flex-wrap: wrap;
	justify-content: center;
	gap: var(--space-2, 0.5rem);
	margin-block-start: var(--space-4, 1rem);
}
</style>
