<template>
	<div
		class="card"
		:class="{'has-no-shadow': !shadow}"
	>
		<header
			v-if="title !== ''"
			class="card-header"
		>
			<p class="card-header-title">
				{{ title }}
			</p>
			<BaseButton
				v-if="showClose"
				class="card-header-icon close"
				:aria-label="$t('misc.close')"
				@click="$emit('close')"
			>	
				<span class="icon">
					<Icon icon="times" />
				</span>
			</BaseButton>
		</header>
		<div
			class="card-content loader-container"
			:class="{
				'p-0': !padding,
				'is-loading': showLoading
			}"
		>
			<div :class="{'content': hasContent}">
				<slot />
			</div>
		</div>

		<footer
			v-if="$slots.footer"
			class="card-footer"
		>
			<slot name="footer" />
		</footer>
	</div>
</template>

<script setup lang="ts">
import BaseButton from '@/components/base/BaseButton.vue'
import {useDelayedLoading} from '@/composables/useDelayedLoading'

const props = withDefaults(defineProps<{
	title?: string
	padding?: boolean
	shadow?: boolean
	hasContent?: boolean
	loading?: boolean
	showClose?: boolean
}>(), {
	title: '',
	padding: true,
	shadow: true,
	hasContent: true,
	loading: false,
	showClose: false,
})

defineEmits<{
	'close': []
}>()

const showLoading = useDelayedLoading(() => props.loading)
</script>

<style lang="scss" scoped>
.card {
	background-color: var(--surface-primary, var(--white));
	border-radius: var(--radius-lg, $radius);
	margin-block-end: 1rem;
	border: 1px solid var(--border-subtle, var(--card-border-color));
	box-shadow: var(--shadow-sm);
	color: var(--text-primary, var(--text));
	max-inline-size: 100%;
	position: relative;

	@media print {
		box-shadow: none;
		border: none;
	}
}

.card-header {
	background-color: transparent;
	align-items: center;
	display: flex;
	box-shadow: none;
	border-block-end: 1px solid var(--border-subtle, var(--card-border-color));
	border-start-start-radius: var(--radius-lg, $radius);
	border-start-end-radius: var(--radius-lg, $radius);
}

.card-header-title {
	align-items: center;
	color: var(--text-primary, var(--text-strong));
	display: flex;
	flex-grow: 1;
	font-weight: 700;
	padding-block: 0.75rem;
	padding-inline: 1rem;

	&.is-centered {
		justify-content: center;
	}
}

.card-header-icon {
	align-items: center;
	cursor: pointer;
	display: flex;
	justify-content: center;
	color: var(--text-secondary);
	padding-block: 0.625rem;
	padding-inline: 0.875rem;
	border-radius: var(--radius-sm, $radius);
	margin-inline-end: 0.25rem;
	transition:
		background-color var(--transition-fast, 120ms ease),
		color var(--transition-fast, 120ms ease);

	&:hover {
		background-color: var(--surface-elevated);
		color: var(--text-primary);
	}
}

.card-content {
	background-color: transparent;
	padding: 1.5rem;

	&:first-child {
		border-start-start-radius: var(--radius-lg, $radius);
		border-start-end-radius: var(--radius-lg, $radius);
	}

	&:last-child {
		border-end-start-radius: var(--radius-lg, $radius);
		border-end-end-radius: var(--radius-lg, $radius);
	}

	// Utility classes like .p-0 are defined globally with lower specificity
	// than Vue-scoped selectors; restore precedence explicitly.
	&.p-0 {
		padding: 0;
	}
}

.card-footer {
	align-items: stretch;
	background-color: var(--surface-elevated, var(--grey-50));
	border-block-start: 1px solid var(--border-subtle, var(--card-border-color));
	border-end-start-radius: var(--radius-lg, $radius);
	border-end-end-radius: var(--radius-lg, $radius);
	padding-block: 1rem;
	padding-inline: 1.25rem;
	display: flex;
	justify-content: flex-end;
	gap: 0.5rem;
}
</style>
