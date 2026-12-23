<template>
	<NodeViewWrapper
		as="span"
		class="ticket-link"
		:class="{'ticket-link--selected': selected}"
	>
		<TicketLinkPill
			:href="node.attrs.href"
			@open="open"
		/>
	</NodeViewWrapper>
</template>

<script lang="ts" setup>
import {nodeViewProps, NodeViewWrapper} from '@tiptap/vue-3'
import {useRouter} from 'vue-router'
import {ticketRoute} from '@/helpers/ticket'

import type {Ticket as ITicket} from '@/client/generated'
import TicketLinkPill from './TicketLinkPill.vue'

const props = defineProps(nodeViewProps)
const router = useRouter()

// Checked at click time: node views are not re-rendered when the editor
// toggles editable. In edit mode the pill only selects, like a mention.
function open(ticket: ITicket) {
	if (props.editor.isEditable) {
		return
	}
	router.push(ticketRoute(ticket))
}
</script>

<style lang="scss">
.tiptap .ticket-link {
	display: inline;

	&--selected .ticket-link-pill--ticket {
		outline: 2px solid var(--primary);
		outline-offset: 1px;
	}
}
</style>
