<template>
	<span
		class="ticket-state-chip"
		:class="done ? 'is-done' : 'is-todo'"
	>
		<Icon
			:icon="done ? 'check-circle' : ['far', 'circle']"
			aria-hidden="true"
		/>
		{{ done ? $t('ticket.attributes.done') : $t('ticket.detail.statusTodo') }}
	</span>
</template>

<script setup lang="ts">
import Icon from '@/components/misc/Icon.ts'

withDefaults(defineProps<{
	done?: boolean,
}>(), {
	done: false,
})
</script>

<style lang="scss" scoped>
// The state chip shared by kanban cards and the related-ticket cards: a
// small bordered badge showing To-do / Done with a matching icon.
.ticket-state-chip {
	display: inline-flex;
	align-items: center;
	gap: var(--space-1, .25rem);
	padding: .125rem .375rem;
	border: 1px solid var(--border-subtle);
	border-radius: var(--radius-sm);
	background-color: var(--surface-primary);
	color: var(--text-secondary);
	font-size: .75rem;
	line-height: 1.2;
	white-space: nowrap;

	svg {
		inline-size: .75rem;
		block-size: .75rem;
	}

	&.is-done {
		border-color: color-mix(in srgb, var(--status-success) 35%, var(--border-subtle));
		background-color: color-mix(in srgb, var(--status-success) 14%, var(--surface-primary));
		color: var(--success-text, var(--status-success));
	}

	&.is-todo {
		svg {
			color: var(--grey-400);
		}
	}
}
</style>
