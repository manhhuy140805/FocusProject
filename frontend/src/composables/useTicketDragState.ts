import {shallowRef} from 'vue'
import {createSharedComposable} from '@vueuse/core'
import type {TicketResponse} from '@/client/queries/tickets'

export const useTicketDragState = createSharedComposable(() => {
	const draggedTicket = shallowRef<TicketResponse | null>(null)
	return {draggedTicket, setDraggedTicket: (ticket: TicketResponse | null) => { draggedTicket.value = ticket }}
})
