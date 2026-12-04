<template>
	<div
		v-if="!isIgnoredAbort"
		class="ui-error-state"
		:class="{'ui-error-state--compact': compact}"
		role="alert"
	>
		<div
			class="ui-error-state__icon"
			aria-hidden="true"
		>
			<Icon icon="exclamation-circle" />
		</div>
		<div class="ui-error-state__content">
			<h3
				v-if="title"
				class="ui-error-state__title"
			>
				{{ title }}
			</h3>
			<p class="ui-error-state__message">
				<slot>{{ displayMessage }}</slot>
			</p>
		</div>
		<div
			v-if="showRetry || $slots.actions"
			class="ui-error-state__actions"
		>
			<slot name="actions">
				<XButton
					v-if="showRetry"
					variant="secondary"
					size="sm"
					:loading="retrying"
					:aria-disabled="retrying || undefined"
					@click="onRetry"
				>
					{{ retryLabel || $t('loadingError.tryAgain') }}
				</XButton>
			</slot>
		</div>
	</div>
</template>

<script setup lang="ts">
import {computed} from 'vue'
import {isRequestContextAbort} from '@/client/requestContext'

const props = withDefaults(defineProps<{
	title?: string,
	message?: string,
	error?: unknown,
	retryLabel?: string,
	showRetry?: boolean,
	retrying?: boolean,
	compact?: boolean,
}>(), {
	title: '',
	message: '',
	error: undefined,
	retryLabel: '',
	showRetry: true,
	retrying: false,
	compact: false,
})

const emit = defineEmits<{
	'retry': [],
}>()

const isIgnoredAbort = computed(() => isRequestContextAbort(props.error))

const displayMessage = computed(() => {
	if (props.message) {
		return props.message
	}
	if (props.error instanceof Error && props.error.message) {
		return props.error.message
	}
	return ''
})

function onRetry() {
	if (props.retrying) {
		return
	}
	emit('retry')
}
</script>

<style lang="scss" scoped>
.ui-error-state {
	display: flex;
	align-items: flex-start;
	gap: var(--space-3, 0.75rem);
	padding-block: var(--space-4, 1rem);
	padding-inline: var(--space-4, 1rem);
	border: 1px solid hsla(var(--danger-h), var(--danger-s), var(--danger-l), 0.45);
	border-radius: var(--radius-lg, 12px);
	background-color: hsla(var(--danger-h), var(--danger-s), var(--danger-l), 0.08);
	color: var(--text-primary, var(--text));

	&--compact {
		padding-block: var(--space-3, 0.75rem);
		padding-inline: var(--space-3, 0.75rem);
	}
}

.ui-error-state__icon {
	color: var(--danger-text, var(--status-danger));
	font-size: 1.125rem;
	line-height: 1.4;
	flex-shrink: 0;
}

.ui-error-state__content {
	flex: 1 1 auto;
	min-inline-size: 0;
}

.ui-error-state__title {
	margin-block: 0 var(--space-1, 0.25rem);
	margin-inline: 0;
	font-family: var(--font-display, $vikunja-font);
	font-size: var(--text-card-title, 1rem);
	font-weight: 700 !important;
	color: var(--danger-text, var(--text-primary));
}

.ui-error-state__message {
	margin: 0;
	font-size: var(--text-body, 0.875rem);
	color: var(--text-secondary, var(--text));
	line-height: var(--leading-normal, 1.5);
}

.ui-error-state__actions {
	display: flex;
	align-items: center;
	gap: var(--space-2, 0.5rem);
	flex-shrink: 0;
}
</style>
