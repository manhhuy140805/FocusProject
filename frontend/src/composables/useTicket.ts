import {computed, toValue, type MaybeRefOrGetter} from 'vue'
import {useQuery} from '@tanstack/vue-query'
import {ticketQuery, type TicketExpansion} from '@/client/queries/tickets'

export function useTicket(id: MaybeRefOrGetter<number>, expand: MaybeRefOrGetter<TicketExpansion> = []) {
	const query = useQuery(computed(() => ({
		...ticketQuery(toValue(id), toValue(expand)),
		// Both readers render the failure themselves: the detail view routes a missing ticket to
		// not-found, a ticket link renders an inline pill.
		meta: {handlesError: true},
	})))
	return {...query, ticket: query.data}
}
