<template>
	<span
		class="ui-badge"
		:class="[
			`ui-badge--${variant}`,
			`ui-badge--${size}`,
		]"
	>
		<span
			v-if="dot"
			class="ui-badge__dot"
			aria-hidden="true"
		/>
		<Icon
			v-if="icon"
			:icon="icon"
			class="ui-badge__icon"
			aria-hidden="true"
		/>
		<span class="ui-badge__label">
			<slot />
		</span>
	</span>
</template>

<script setup lang="ts">
import type {PropType} from 'vue'
import type {IconProp} from '@fortawesome/fontawesome-svg-core'

export type BadgeVariant = 'neutral' | 'accent' | 'success' | 'warning' | 'danger' | 'info'
export type BadgeSize = 'sm' | 'md'

// Runtime props avoid vue-tsc TS2590 when combining IconProp with withDefaults.
defineProps({
	variant: {type: String as PropType<BadgeVariant>, default: 'neutral'},
	size: {type: String as PropType<BadgeSize>, default: 'md'},
	dot: {type: Boolean, default: false},
	icon: {type: [String, Array, Object] as PropType<IconProp>, default: undefined},
})

defineOptions({
	name: 'UiBadge',
})
</script>

<style lang="scss" scoped>
.ui-badge {
	display: inline-flex;
	align-items: center;
	gap: 0.375rem;
	border: 1px solid var(--border-subtle, var(--border));
	border-radius: var(--radius-full, 9999px);
	background-color: var(--surface-elevated, var(--grey-100));
	color: var(--text-secondary, var(--text));
	font-family: var(--font-sans, $family-sans-serif);
	font-weight: 600;
	line-height: 1;
	white-space: nowrap;

	&--sm {
		padding-block: 0.1875rem;
		padding-inline: 0.5rem;
		font-size: var(--text-meta-xs, 0.75rem);
	}

	&--md {
		padding-block: 0.25rem;
		padding-inline: 0.625rem;
		font-size: var(--text-meta, 0.8125rem);
	}

	&--accent {
		border-color: hsla(var(--primary-hsl), 0.35);
		background-color: hsla(var(--primary-hsl), 0.14);
		color: var(--link, var(--accent-primary));
	}

	&--success {
		border-color: hsla(var(--success-h), var(--success-s), var(--success-l), 0.35);
		background-color: hsla(var(--success-h), var(--success-s), var(--success-l), 0.14);
		color: var(--success-text, var(--status-success));
	}

	&--warning {
		border-color: hsla(var(--warning-h), var(--warning-s), var(--warning-l), 0.35);
		background-color: hsla(var(--warning-h), var(--warning-s), var(--warning-l), 0.14);
		color: var(--warning-dark, var(--status-warning));
	}

	&--danger {
		border-color: hsla(var(--danger-h), var(--danger-s), var(--danger-l), 0.35);
		background-color: hsla(var(--danger-h), var(--danger-s), var(--danger-l), 0.14);
		color: var(--danger-text, var(--status-danger));
	}

	&--info {
		border-color: hsla(var(--info-h), var(--info-s), var(--info-l), 0.35);
		background-color: hsla(var(--info-h), var(--info-s), var(--info-l), 0.14);
		color: var(--status-info, var(--info));
	}
}

.ui-badge__dot {
	inline-size: 0.375rem;
	block-size: 0.375rem;
	border-radius: var(--radius-full, 9999px);
	background-color: currentColor;
	flex-shrink: 0;
}

.ui-badge__icon {
	font-size: 0.75em;
	flex-shrink: 0;
}

:root.dark .ui-badge--warning {
	color: var(--status-warning, var(--warning));
}
</style>
