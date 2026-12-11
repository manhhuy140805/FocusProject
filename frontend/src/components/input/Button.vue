<template>
	<BaseButton
		class="button"
		:class="[
			variantClass,
			{
				'is-loading': showLoading,
				'has-no-shadow': !shadow || variant === 'tertiary' || variant === 'ghost',
				'is-danger': danger,
				'is-small': size === 'sm',
			},
		]"
		:disabled="disabled"
		:aria-disabled="loading || ariaDisabled || undefined"
		:style="{
			'--button-white-space': wrap ? 'break-spaces' : 'nowrap',
		}"
	>
		<template v-if="icon">
			<Icon
				v-if="!$slots.default"
				:icon="icon"
				:style="{color: iconColor}"
			/>
			<span
				v-else
				class="icon is-small"
			>
				<Icon
					:icon="icon"
					:style="{color: iconColor}"
				/>
			</span>
		</template>
		<span v-if="$slots.default">
			<slot />
		</span>
	</BaseButton>
</template>

<script setup lang="ts">
import {
	computed,
	type PropType,
} from 'vue'
import type {IconProp} from '@fortawesome/fontawesome-svg-core'
import BaseButton from '@/components/base/BaseButton.vue'
import {useDelayedLoading} from '@/composables/useDelayedLoading'

export type ButtonTypes = 'primary' | 'secondary' | 'tertiary' | 'ghost'
export type ButtonSize = 'sm' | 'md'

// Runtime prop declaration: with a type-only one, Vue casts absent boolean props
// to false, so `shadow` and `wrap` would default to false instead of true.
// Combining IconProp with withDefaults blows up the type checker (TS2590).
const props = defineProps({
	variant: {type: String as PropType<ButtonTypes>, default: 'primary'},
	size: {type: String as PropType<ButtonSize>, default: 'md'},
	icon: {type: [String, Array, Object] as PropType<IconProp>, default: undefined},
	iconColor: {type: String, default: undefined},
	loading: {type: Boolean, default: false},
	disabled: {type: Boolean, default: false},
	ariaDisabled: {type: Boolean, default: false},
	shadow: {type: Boolean, default: true},
	wrap: {type: Boolean, default: true},
	danger: {type: Boolean, default: false},
})

defineOptions({name: 'XButton'})

const VARIANT_CLASS_MAP: Record<ButtonTypes, string> = {
	primary: 'is-primary',
	secondary: 'is-outlined',
	tertiary: 'is-text is-inverted underline-none',
	ghost: 'is-ghost underline-none',
}

const variantClass = computed<string>(() => VARIANT_CLASS_MAP[props.variant])
const showLoading = useDelayedLoading(() => props.loading)
</script>

<style lang="scss" scoped>
.button {
	// Button text must stay white on solid primary/danger fills regardless of theme.
	--button-text-color: var(--white, #ffffff);

	// Base structure (replaces Bulma's .button)
	display: inline-flex;
	align-items: center;
	justify-content: center;
	vertical-align: top;
	cursor: pointer;
	text-align: center;
	white-space: var(--button-white-space);

	// Custom styles
	transition:
		background-color var(--transition-fast, 120ms ease),
		border-color var(--transition-fast, 120ms ease),
		color var(--transition-fast, 120ms ease),
		box-shadow var(--transition-fast, 120ms ease);
	border: 1px solid transparent;
	font-family: var(--font-sans, $family-sans-serif);
	font-size: 0.875rem;
	font-weight: 600;
	block-size: auto;
	min-block-size: $button-height;
	box-shadow: var(--shadow-xs);
	line-height: 1.1;
	padding-inline: 0.75rem;
	padding-block: 0.375rem;
	gap: 0.375rem;

	// Default/Primary variant colors
	background-color: var(--accent-primary, var(--primary));
	// Contrast token: white on black (light) / black on white (dark); danger overrides back to white.
	color: var(--accent-primary-contrast, var(--button-text-color));
	border-radius: var(--radius-md, $radius);

	[dir="rtl"] & {
		flex-direction: row-reverse;
	}

	&:hover {
		box-shadow: var(--shadow-sm);
		background-color: var(--accent-hover, var(--primary-dark));
	}

	&:focus,
	&:focus-visible {
		outline: 2px solid var(--accent-primary, var(--primary));
		outline-offset: 2px;
	}

	&.is-active,
	&.is-focused,
	&:active,
	&:focus,
	&:focus:not(:active) {
		box-shadow: var(--shadow-xs) !important;
	}

	&[disabled],
	&[aria-disabled='true'] {
		opacity: 0.5;
		cursor: not-allowed;
		pointer-events: none;
	}

	.icon {
		margin: 0 !important;
	}

	// Primary variant (default, explicit)
	&.is-primary {
		background-color: var(--accent-primary, var(--primary));
		color: var(--accent-primary-contrast, var(--button-text-color));

		&:hover {
			background-color: var(--accent-hover, var(--primary-dark));
		}
	}

	// Secondary/Outlined variant
	&.is-outlined {
		background-color: var(--surface-primary, var(--scheme-main));
		border-color: var(--border-subtle, var(--border));
		color: var(--text-primary, var(--grey-900));

		&:hover {
			background-color: var(--surface-elevated, var(--grey-100));
			border-color: var(--border-subtle, var(--border-hover));
			color: var(--text-primary, var(--grey-900));
		}
	}

	// Tertiary/Text & Ghost variants
	&.is-text,
	&.is-ghost {
		background-color: transparent;
		border-color: transparent;
		color: var(--text-secondary, var(--text));
		box-shadow: none;

		&:hover {
			background-color: var(--surface-elevated, var(--grey-100));
			color: var(--text-primary, var(--text-strong));
			box-shadow: none;
		}
	}

	&.is-inverted {
		// Used with is-text for tertiary buttons
		color: inherit;
	}

	// Danger modifier - solid filled button (default and primary variant)
	&.is-danger {
		background-color: var(--danger);
		border-color: transparent;
		color: var(--button-text-color);

		&:hover {
			background-color: var(--danger-dark, color-mix(in srgb, var(--danger) 85%, black));
			border-color: transparent;
		}

		&:focus,
		&:focus-visible {
			outline-color: var(--danger);
			&:not(:active) {
				box-shadow: 0 0 0 0.125em hsla(var(--danger-h), var(--danger-s), var(--danger-l), 0.25);
			}
		}

		&:active {
			background-color: var(--danger-dark, color-mix(in srgb, var(--danger) 85%, black));
			border-color: transparent;
		}
	}

	// Danger + outlined/secondary variant
	&.is-danger.is-outlined {
		background-color: transparent;
		border: 1px solid var(--danger);
		color: var(--danger-text, var(--danger));

		&:hover,
		&:focus {
			background-color: var(--danger);
			border-color: var(--danger);
			color: var(--button-text-color);
		}
	}

	// Danger + text/tertiary/ghost variant
	&.is-danger.is-text,
	&.is-danger.is-ghost {
		background-color: transparent;
		border-color: transparent;
		color: var(--danger-text, var(--danger));

		&:hover {
			background-color: hsla(var(--danger-h), var(--danger-s), var(--danger-l), 0.12);
		}
	}

	// Danger loading spinner - white on solid, danger-colored on outlined/text/ghost
	&.is-danger.is-loading::after {
		border-color: transparent transparent var(--button-text-color) var(--button-text-color);
	}

	&.is-danger.is-outlined.is-loading::after,
	&.is-danger.is-text.is-loading::after,
	&.is-danger.is-ghost.is-loading::after {
		border-color: transparent transparent var(--danger-text, var(--danger)) var(--danger-text, var(--danger));
	}

	// Loading state
	&.is-loading {
		color: transparent !important;
		pointer-events: none;
		position: relative;

		&::after {
			content: "";
			position: absolute;
			display: block;
			block-size: 1em;
			inline-size: 1em;
			border: 2px solid var(--button-text-color);
			border-radius: 50%;
			border-inline-end-color: transparent;
			border-block-start-color: transparent;
			animation: spin-around 500ms infinite linear;

			// Center the spinner
			inset-inline-start: calc(50% - 0.5em);
			inset-block-start: calc(50% - 0.5em);
		}
	}

	&.is-outlined.is-loading::after,
	&.is-text.is-loading::after,
	&.is-ghost.is-loading::after {
		border-color: var(--text-secondary, var(--grey-700));
		border-inline-end-color: transparent;
		border-block-start-color: transparent;
	}

	&.is-small {
		min-block-size: 28px;
		padding-inline: 0.625rem;
		padding-block: 0.25rem;
		font-size: 0.8125rem;
		border-radius: var(--radius-sm, $radius);
	}
}

@keyframes spin-around {
	from {
		transform: rotate(0deg);
	}
	to {
		transform: rotate(360deg);
	}
}

.underline-none {
	text-decoration: none !important;
}
</style>
