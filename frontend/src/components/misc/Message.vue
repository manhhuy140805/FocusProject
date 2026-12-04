<template>
	<div
		class="message-wrapper"
		:role="variant === 'danger' ? 'alert' : undefined"
	>
		<div
			class="message"
			:class="[variant, textAlignClass]"
		>
			<slot />
		</div>
	</div>
</template>

<script lang="ts" setup>
import {computed} from 'vue'

const props = withDefaults(defineProps<{
	variant?: 'info' | 'danger' | 'warning' | 'success',
	textAlign?: TextAlignVariant
}>(), {
	variant: 'info',
	textAlign: 'left',
})

const TEXT_ALIGN_MAP = {
	left: '',
	center: 'has-text-centered',
	right: 'has-text-end',
} as const

export type TextAlignVariant = keyof typeof TEXT_ALIGN_MAP

const textAlignClass = computed(() => TEXT_ALIGN_MAP[props.textAlign])
</script>

<style lang="scss" scoped>
.message-wrapper {
	border-radius: var(--radius-md, $radius);
	background: var(--surface-primary, var(--white));
	// Modal dialogs set white text for their dark backdrop
	color: var(--text-primary, var(--text));
}

.message {
	padding-block: 0.75rem;
	padding-inline: 1rem;
	border-radius: var(--radius-md, $radius);
}

.info {
	border: 1px solid var(--status-info, var(--primary));
	background: hsla(var(--info-h), var(--info-s), var(--info-l), 0.08);
}

.danger {
	border: 1px solid var(--status-danger, var(--danger));
	background: hsla(var(--danger-h), var(--danger-s), var(--danger-l), 0.08);
}

.warning {
	border: 1px solid var(--status-warning, var(--warning));
	background: hsla(var(--warning-h), var(--warning-s), var(--warning-l), 0.08);
}

.success {
	border: 1px solid var(--status-success, var(--success));
	background: hsla(var(--success-h), var(--success-s), var(--success-l), 0.08);
}
</style>
