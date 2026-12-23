<template>
	<form
		class="add-new-ticket"
		@submit.prevent="createTicket"
	>
		<CustomTransition name="width">
			<input
				v-if="newTicketFieldActive"
				ref="newTicketTitleField"
				v-model="newTicketTitle"
				class="input"
				type="text"
				:maxlength="MaxTicketTitleLength"
				:aria-label="$t('ticket.new')"
				@blur="hideCreateNewTicket"
				@keyup.esc="newTicketFieldActive = false"
			>
		</CustomTransition>
		<XButton
			:shadow="false"
			:aria-disabled="isSubmitting || undefined"
			:loading="isSubmitting"
			icon="plus"
			@click="showCreateTicketOrCreate"
		>
			{{ $t('ticket.new') }}
		</XButton>
	</form>
</template>

<script setup lang="ts">
import {nextTick, ref} from 'vue'
import type {Ticket as ITicket} from '@/client/generated'

import CustomTransition from '@/components/misc/CustomTransition.vue'

const emit = defineEmits<{
	(e: 'createTicket', title: string): Promise<ITicket>
}>()

const newTicketFieldActive = ref(false)
const newTicketTitleField = ref()
const newTicketTitle = ref('')
const isSubmitting = ref(false)

// Matches MaxTicketTitleLength in pkg/models/tickets.go; the API rejects longer titles.
const MaxTicketTitleLength = 1000

function showCreateTicketOrCreate() {
	if (isSubmitting.value) {
		return
	}

	if (!newTicketFieldActive.value) {
		// Timeout to not send the form if the field isn't even shown
		setTimeout(() => {
			newTicketFieldActive.value = true
			nextTick(() => newTicketTitleField.value.focus())
		}, 100)
	} else {
		createTicket()
	}
}

function hideCreateNewTicket() {
	if (newTicketTitle.value.trim() === '') {
		nextTick(() => (newTicketFieldActive.value = false))
	}
}

async function createTicket() {
	if (isSubmitting.value || !newTicketFieldActive.value) {
		return
	}

	const title = newTicketTitle.value.trim()
	if (title === '') {
		return
	}

	isSubmitting.value = true
	try {
		await emit('createTicket', title)
		newTicketTitle.value = ''
		hideCreateNewTicket()
	} finally {
		isSubmitting.value = false
	}
}
</script>

<style scoped lang="scss">
.add-new-ticket {
	padding: 1rem .7rem .4rem;
	display: flex;
	align-items: stretch;
	max-inline-size: 450px;
	gap: .7rem;

	.input {
		flex-grow: 1;
		font-size: .8rem;
		background-color: var(--surface-elevated, var(--scheme-main-bis));
		border: 1px solid var(--border-subtle, var(--border));
		border-radius: var(--radius-md, $radius);
		color: var(--text-primary, var(--text));
		box-shadow: none;
		transition: border-color $transition, outline-color $transition;

		&::placeholder {
			color: var(--text-secondary, var(--grey-500));
		}

		&:focus,
		&:focus-visible {
			border-color: var(--accent-primary, var(--primary));
			outline: 2px solid var(--accent-primary, var(--primary));
			outline-offset: 1px;
			box-shadow: none;
		}
	}

	.button {
		font-size: .68rem;
		white-space: nowrap;
	}
}
</style>
