<template>
	<RelatedTickets
		:ticket-id="ticketId"
		:initial-related-tickets="initialRelatedTickets"
		:project-id="projectId"
		:edit-enabled="editEnabled"
		:show-no-relations-notice="showNoRelationsNotice"
		mode="subtickets"
	/>
</template>

<script setup lang="ts">
import type {Ticket as ITicket} from '@/client/generated'

import RelatedTickets from '@/components/tickets/partials/RelatedTickets.vue'

withDefaults(defineProps<{
	ticketId: number,
	initialRelatedTickets?: ITicket['related_tickets'],
	showNoRelationsNotice?: boolean,
	projectId: number,
	editEnabled: boolean,
}>(), {
	initialRelatedTickets: () => ({}),
	showNoRelationsNotice: false,
})
</script>
