import {computed, type Ref} from 'vue'
import type {Ticket} from '@/client/generated'
import type {Filters} from '@/composables/useRouteFilters'
import {useQuery} from '@tanstack/vue-query'
import {allTicketsQuery} from '@/client/queries/tickets'
import type {TicketFilterParams} from '@/client/queries/tickets'
import {useCreateTicketMutation, useUpdateTicketMutation} from '@/client/queries/ticketMutations'
import {useAuthStore} from '@/stores/auth'

export function useGanttTicketList<F extends Filters>(
	filters: Ref<F>,
	filterToApiParams: (filters: F) => TicketFilterParams,
	viewId: Ref<number>,
) {
	const auth = useAuthStore()
	const query = useQuery(computed(() => allTicketsQuery({
		project: filters.value.projectId,
		view: viewId.value,
		params: {...filterToApiParams(filters.value), filter_timezone: auth.settings.timezone},
	})))
	const tickets = computed(() => new Map((query.data.value ?? []).map(ticket => [ticket.id, ticket])))
	const create = useCreateTicketMutation()
	const update = useUpdateTicketMutation(true)
	return {
		tickets, isLoading: query.isFetching,
		loadTickets: async () => { await query.refetch() },
		addTicket: (ticket: Ticket) => create.mutateAsync({...ticket, project_id: filters.value.projectId}),
		updateTicket: async (ticket: Ticket) => {
			const current = tickets.value.get(ticket.id!)
			if (current) await update.mutateAsync({...current, ...ticket, id: ticket.id!})
		},
	}
}

export type UseGanttTicketListReturn = ReturnType<typeof useGanttTicketList>
