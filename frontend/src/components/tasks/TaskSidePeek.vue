<template>
	<div
		class="task-side-peek"
		:class="{'is-expanded': expanded}"
	>
		<div
			class="task-side-peek__scrim d-print-none"
			@click="$emit('close')"
		/>
		<section
			ref="panel"
			class="task-side-peek__panel"
			role="dialog"
			aria-modal="false"
			:aria-label="label"
			tabindex="-1"
		>
			<div class="task-side-peek__toolbar d-print-none">
				<BaseButton
					v-tooltip="expanded ? $t('task.peek.collapse') : $t('task.peek.expand')"
					class="task-side-peek__expand"
					:aria-label="expanded ? $t('task.peek.collapse') : $t('task.peek.expand')"
					:aria-expanded="expanded"
					@click="expanded = !expanded"
				>
					<Icon :icon="expanded ? 'compress' : 'expand'" />
				</BaseButton>
				<BaseButton
					class="task-side-peek__close"
					:aria-label="$t('misc.close')"
					@click="$emit('close')"
				>
					<Icon icon="xmark" />
				</BaseButton>
			</div>
			<div class="task-side-peek__body">
				<slot />
			</div>
		</section>
	</div>
</template>

<script lang="ts" setup>
import {nextTick, onBeforeUnmount, onMounted, ref} from 'vue'

import BaseButton from '@/components/base/BaseButton.vue'

const props = defineProps<{
	/** Accessible name of the drawer, usually the task detail title. */
	label: string,
	/** Used to hand focus back to the row when the opener is no longer focused. */
	taskId?: number,
}>()

const emit = defineEmits<{
	close: [],
}>()

const panel = ref<HTMLElement | null>(null)
const expanded = ref(false)

let lastFocused: HTMLElement | null = null

function restoreFocusTarget() {
	if (lastFocused?.isConnected && lastFocused !== document.body) {
		return lastFocused
	}

	if (props.taskId === undefined) {
		return null
	}

	// A mouse click does not always focus the row link, so fall back to the row itself.
	return document.querySelector<HTMLElement>(`[data-task-id="${props.taskId}"] .task-link`)
		?? document.querySelector<HTMLElement>(`[data-task-id="${props.taskId}"]`)
}

function handleKeydown(event: KeyboardEvent) {
	// Popups (datepicker, multiselect, dropdowns) consume Escape before the drawer.
	if (event.key !== 'Escape' || event.defaultPrevented) {
		return
	}

	emit('close')
}

onMounted(async () => {
	lastFocused = document.activeElement instanceof HTMLElement ? document.activeElement : null
	document.addEventListener('keydown', handleKeydown)
	await nextTick()
	panel.value?.focus({preventScroll: true})
})

onBeforeUnmount(() => {
	document.removeEventListener('keydown', handleKeydown)
	restoreFocusTarget()?.focus({preventScroll: true})
})
</script>

<style lang="scss" scoped>
.task-side-peek {
	position: fixed;
	inset-block: var(--shell-topbar-height, #{$navbar-height}) 0;
	inset-inline: 0;
	z-index: 3000; // under the modal layer, over the page content
	display: flex;
	justify-content: flex-end;
	pointer-events: none;

	&__scrim {
		display: none;
		pointer-events: auto;
		position: absolute;
		inset: 0;
		background: color-mix(in srgb, var(--bg-app) 60%, transparent);

		@media screen and (max-width: $tablet) {
			display: block;
		}
	}

	&__panel {
		pointer-events: auto;
		position: relative;
		display: flex;
		flex-direction: column;
		block-size: 100%;
		inline-size: min(60vw, 72rem);
		min-inline-size: 26rem;
		border-inline-start: 1px solid var(--border-subtle);
		background: var(--surface-primary);
		box-shadow: var(--shadow-lg);
		animation: task-side-peek-in var(--transition-panel, 200ms) ease-out;

		&:focus {
			outline: none;
		}

		@media screen and (max-width: $tablet) {
			inline-size: 100%;
			min-inline-size: 0;
			border-inline-start: 0;
		}
	}

	&.is-expanded &__panel {
		inline-size: 100%;
		min-inline-size: 0;
	}

	&__toolbar {
		display: flex;
		align-items: center;
		gap: var(--space-1, .25rem);
		padding: var(--space-2, .5rem);
		border-block-end: 1px solid var(--border-subtle);
		background: var(--surface-primary);
	}

	&__expand,
	&__close {
		display: inline-flex;
		align-items: center;
		justify-content: center;
		inline-size: 2rem;
		block-size: 2rem;
		padding: 0;
		border-radius: $radius;
		color: var(--text-secondary);
		background: transparent;
		transition: color $transition, background-color $transition;

		&:hover,
		&:focus-visible {
			color: var(--text-primary);
			background: var(--surface-elevated);
		}
	}

	&__body {
		flex: 1 1 auto;
		min-block-size: 0;
		overflow-y: auto;
		overscroll-behavior: contain;
	}
}

@keyframes task-side-peek-in {
	from {
		transform: translateX(1.5rem);
		opacity: 0;
	}

	to {
		transform: translateX(0);
		opacity: 1;
	}
}

@media (prefers-reduced-motion: reduce) {
	.task-side-peek__panel {
		animation: none;
	}
}
</style>
