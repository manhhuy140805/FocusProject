import type {TicketCollection} from '@/client/generated'

export type EditableTicketCollection = Required<Omit<TicketCollection, 'sort_by' | 'order_by' | 'include_subprojects'>> & {
	sort_by: string[]
	order_by: string[]
}
