<template>
	<Modal
		:enabled="enabled"
		variant="default"
		class="create-ticket-modal"
		:aria-label="$t('ticket.create.title')"
		@close="emit('close')"
	>
		<CreateTicketForm
			:default-title="defaultTitle"
			:default-description="defaultDescription"
			:project-id="projectId"
			@close="emit('close')"
			@created="ticket => emit('created', ticket)"
		/>
	</Modal>
</template>

<script setup lang="ts">
import type {Ticket as ITicket} from '@/client/generated'

import Modal from '@/components/misc/Modal.vue'
import CreateTicketForm from '@/components/tickets/CreateTicketForm.vue'

withDefaults(defineProps<{
	enabled?: boolean,
	projectId?: number,
	defaultTitle?: string,
	defaultDescription?: string,
}>(), {
	enabled: true,
	projectId: 0,
	defaultTitle: '',
	defaultDescription: '',
})

const emit = defineEmits<{
	close: [],
	created: [ticket: ITicket],
}>()
</script>

<style lang="scss">
// Modal.vue's `.default .modal-content:not(.is-wide)` caps the width at 640px,
// so this needs an equal-or-higher specificity selector to widen the dialog.
.create-ticket-modal.default .modal-content:not(.is-wide) {
	inline-size: min(50rem, calc(100vw - 2rem));
	max-inline-size: 50rem;
	padding: 0;
	overflow: visible;
}

@media screen and (max-width: $tablet) {
	.create-ticket-modal.default .modal-content:not(.is-wide) {
		inline-size: calc(100vw - 1rem);
		max-inline-size: none;
	}
}
</style>
