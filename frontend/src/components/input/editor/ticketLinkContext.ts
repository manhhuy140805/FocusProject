import type {InjectionKey, Ref} from 'vue'

// The global project selection can point at the backdrop project in ticket modals.
export const ticketLinkCurrentProjectIdKey: InjectionKey<Ref<number | undefined>> = Symbol('ticketLinkCurrentProjectId')
