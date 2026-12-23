import {useMutation} from '@tanstack/vue-query'
import {contextMutationOptions} from './contextMutation'
import {setSubscription} from './subscriptionRequests'
import {mapTicketEverywhere} from './ticketCache'
import {ticketKeys} from './tickets'
import {i18n} from '@/i18n'

export function setTicketSubscriptionMutationOptions() {
	return contextMutationOptions({
		mutationFn: ({ticketId, subscribed}: {
			ticketId: number,
			subscribed: boolean,
		}) => setSubscription('ticket', ticketId, subscribed),
		onSuccess: (subscription, {ticketId}, client) => {
			mapTicketEverywhere(client, ticketId, ticket => ({
				...ticket,
				subscription,
			}))
		},
		onSettled: ({ticketId}, client) => client.invalidateQueries({queryKey: [...ticketKeys.details, ticketId]}),
		successMessage: (_data, {subscribed}) => i18n.global.t(subscribed
			? 'ticket.subscription.subscribeSuccessTicket'
			: 'ticket.subscription.unsubscribeSuccessTicket'),
	})
}

export function useSetTicketSubscriptionMutation() {
	return useMutation(setTicketSubscriptionMutationOptions())
}
