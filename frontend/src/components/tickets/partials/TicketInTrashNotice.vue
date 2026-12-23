<template>
	<InTrashNotice
		v-cy="'ticketInTrashNotice'"
		:label="deletedLabel"
		:deleted-at="inTrash.deleted_at"
		:can-restore="inTrash.can_restore"
		:restoring="restoreTicket.isPending.value"
		:trash-route="{name: 'trash.tickets'}"
		@restore="restoreTicket.mutate(inTrash.id)"
	/>
</template>

<script setup lang="ts">
import {computed} from 'vue'

import InTrashNotice from '@/components/misc/InTrashNotice.vue'
import {useRestoreTicketMutation, type TicketInTrash} from '@/client/queries/trash'
import {useDeletedLabel} from '@/composables/useDeletedLabel'

const props = defineProps<{
	inTrash: TicketInTrash,
}>()

const ticketInTrashLabel = useDeletedLabel({
	unknown: 'trash.ticketInTrash',
	by: 'trash.ticketInTrashBy',
	byYou: 'trash.ticketInTrashByYou',
})
const restoreTicket = useRestoreTicketMutation()

const deletedLabel = computed(() => ticketInTrashLabel(props.inTrash))
</script>
