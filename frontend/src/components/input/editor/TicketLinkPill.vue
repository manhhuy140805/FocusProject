<template>
	<span v-if="state.status === 'invalid'">{{ href }}</span>
	<a
		v-else-if="state.status === 'error'"
		:href="href"
		class="ticket-link-pill ticket-link-pill--fallback"
		target="_blank"
		rel="noopener noreferrer nofollow"
	>{{ href }}</a>
	<span
		v-else-if="state.status === 'loading'"
		class="ticket-link-pill ticket-link-pill--loading"
	>{{ href }}</span>
	<TicketGlanceTooltip
		v-else-if="state.status === 'loaded'"
		:ticket="state.ticket"
	>
		<a
			:href="href"
			class="ticket-link-pill ticket-link-pill--ticket"
			:class="{'ticket-link-pill--done': state.ticket.done}"
			@click="onClick"
		>
			<span
				v-if="projectPrefix"
				class="ticket-link-pill__project"
			>{{ projectPrefix }} <span aria-hidden="true">›</span></span>
			<span class="ticket-link-pill__identifier">{{ getTicketIdentifier(state.ticket) }}</span>
			<span class="ticket-link-pill__title">{{ state.ticket.title }}</span>
			<template v-if="state.ticket.done">
				<Icon
					icon="check-double"
					class="ticket-link-pill__done"
				/>
				<span class="is-sr-only">{{ $t('ticket.attributes.done') }}</span>
			</template>
		</a>
	</TicketGlanceTooltip>
</template>

<script lang="ts" setup>
import {computed, inject} from 'vue'
import {useQuery} from '@tanstack/vue-query'

import type {TicketResponse} from '@/client/queries/tickets'
import {ticketIdByIndexQuery, ticketIdByLegacyIndexQuery} from '@/client/queries/tickets'
import {getTicketIdentifier} from '@/helpers/ticket'
import {getProjectTitle} from '@/helpers/getProjectTitle'
import {parseTicketAddressFromUrl} from '@/helpers/parseTicketIdFromUrl'
import {useTicket} from '@/composables/useTicket'
import {useBaseStore} from '@/stores/base'
import {useProjects} from '@/composables/useProjects'
import TicketGlanceTooltip from '@/components/tickets/partials/TicketGlanceTooltip.vue'

import {ticketLinkCurrentProjectIdKey} from './ticketLinkContext'

type PillState =
	| {status: 'loading'}
	| {status: 'loaded', ticket: TicketResponse}
	| {status: 'error'}
	| {status: 'invalid'}

const props = defineProps<{
	href: string
}>()

const emit = defineEmits<{
	open: [ticket: TicketResponse]
}>()

const baseStore = useBaseStore()
const projectList = useProjects()
const providedProjectId = inject(ticketLinkCurrentProjectIdKey, null)

const currentProjectId = computed(() => providedProjectId?.value ?? (baseStore.currentProjectId || undefined))

// Ticket links carry the project address (/projects/3/tickets/97), a legacy
// numeric id (/tickets/5) or a legacy ticket code (/tickets/PROJ-97). Legacy
// codes resolve through the alias table because indexes were renumbered.
const address = computed(() => parseTicketAddressFromUrl(props.href))
const legacyQuery = useQuery(computed(() => ({
	...ticketIdByLegacyIndexQuery(
		address.value?.kind === 'code' ? address.value.projectKey : '',
		address.value?.kind === 'code' ? address.value.index : 0,
	),
	enabled: address.value?.kind === 'code',
})))
const projectQuery = useQuery(computed(() => ({
	...ticketIdByIndexQuery(
		address.value?.kind === 'project' ? address.value.projectKey : '',
		address.value?.kind === 'project' ? address.value.index : 0,
	),
	enabled: address.value?.kind === 'project',
})))
const byIndexError = computed(() => legacyQuery.isError.value || projectQuery.isError.value)
const taskId = computed(() => {
	if (address.value?.kind === 'id') return address.value.id
	if (address.value?.kind === 'code') return legacyQuery.data.value ?? null
	if (address.value?.kind === 'project') return projectQuery.data.value ?? null
	return null
})
const query = useTicket(() => taskId.value ?? 0)
const state = computed<PillState>(() => {
	if (address.value === null) return {status: 'invalid'}
	if (taskId.value === null) {
		return {status: byIndexError.value ? 'error' : 'loading'}
	}
	if (query.data.value) return {status: 'loaded', ticket: query.data.value}
	return {status: query.isError.value ? 'error' : 'loading'}
})

const projectPrefix = computed(() => {
	if (state.value.status !== 'loaded') {
		return ''
	}
	const projectId = state.value.ticket.project_id
	if (currentProjectId.value === projectId) {
		return ''
	}
	const project = projectList.projects[projectId]
	return project ? getProjectTitle(project) : ''
})

function onClick(e: MouseEvent) {
	// Leave modified clicks to the browser so they can open a new tab.
	if (e.metaKey || e.ctrlKey || e.shiftKey || e.altKey) {
		return
	}
	e.preventDefault()
	if (state.value.status === 'loaded') {
		emit('open', state.value.ticket)
	}
}
</script>

<style lang="scss" scoped>
.ticket-link-pill--ticket {
	display: inline-flex;
	align-items: center;
	gap: .35em;
	max-inline-size: 100%;
	padding: .05em .5em;
	border: 1px solid var(--grey-400);
	border-radius: 9999px;
	background: var(--grey-200);
	color: var(--text);
	text-decoration: none;
	line-height: 1.5;
	vertical-align: baseline;
	transition: background-color $transition, border-color $transition;

	&:hover {
		background: var(--grey-300);
		border-color: var(--grey-500);
		color: var(--text);
	}

	.ticket-link-pill__project,
	.ticket-link-pill__identifier {
		color: var(--grey-600);
		font-size: .85em;
		white-space: nowrap;
	}

	.ticket-link-pill__title {
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}

	.ticket-link-pill__done {
		color: var(--grey-600);
		font-size: .85em;
	}

	&.ticket-link-pill--done .ticket-link-pill__title {
		text-decoration: line-through;
		color: var(--grey-600);
	}
}

.ticket-link-pill--loading {
	color: var(--link);
}
</style>
