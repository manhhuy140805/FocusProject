<template>
	<div
		v-cy="'showTickets'"
		class="has-text-start"
	>
		<div class="show-tickets-header">
			<h2 class="title show-tickets-title">
				{{ pageTitle }}
			</h2>
			<span
				v-if="hasTickets"
				class="show-tickets-count"
			>
				{{ ticketTotal }}
			</span>
		</div>
		<Message
			v-if="filteredLabels.length > 0"
			class="label-filter-info mbe-2"
		>
			<i18n-t
				keypath="ticket.show.filterByLabel"
				tag="span"
				class="filter-label-text"
			>
				<template #label>
					<XLabel
						v-for="label in filteredLabels"
						:key="label.id"
						:label="label"
					/>
				</template>
			</i18n-t>
			<BaseButton
				v-tooltip="$t('ticket.show.clearLabelFilter')"
				class="clear-filter-button"
				:aria-label="$t('ticket.show.clearLabelFilter')"
				@click="clearLabelFilter"
			>
				<Icon icon="times" />
			</BaseButton>
		</Message>
		<Message
			v-if="savedFilterIgnored"
			class="mbe-2"
		>
			{{ $t('ticket.show.savedFilterIgnored') }}
		</Message>
		<p
			v-if="!showAll"
			class="show-tickets-options"
		>
			<DatepickerWithRange
				:model-value="{dateFrom: dateFrom ?? null, dateTo: dateTo ?? null}"
				@update:modelValue="setDate"
			>
				<template #trigger="{toggle}">
					<XButton
						variant="primary"
						:shadow="false"
						class="mbe-2"
						@click.prevent.stop="toggle()"
					>
						{{ $t('ticket.show.select') }}
					</XButton>
				</template>
			</DatepickerWithRange>
			<FancyCheckbox
				:model-value="showNulls"
				class="mie-2"
				@update:modelValue="setShowNulls"
			>
				{{ $t('ticket.show.noDates') }}
			</FancyCheckbox>
			<FancyCheckbox
				:model-value="showOverdue"
				@update:modelValue="setShowOverdue"
			>
				{{ $t('ticket.show.overdue') }}
			</FancyCheckbox>
		</p>
		<ErrorState
			v-if="ticketQuery.isError.value"
			:error="ticketQuery.error.value"
			:retrying="loading"
			class="mbs-2"
			@retry="updateTickets"
		/>
		<Card
			v-else-if="loading && !hasTickets"
			:padding="false"
			:has-content="false"
			class="show-tickets-skeleton-card"
		>
			<ul class="p-2 tickets">
				<li
					v-for="index in 5"
					:key="index"
					class="show-tickets-skeleton-row"
				>
					<Skeleton
						width="60%"
						height="1rem"
					/>
					<Skeleton
						width="20%"
						height="0.875rem"
					/>
				</li>
			</ul>
		</Card>
		<EmptyState
			v-else-if="!loading && !hasTickets"
			icon="check-double"
			:title="$t('ticket.show.noTickets')"
			class="show-tickets-empty"
		/>
		<Card
			v-else-if="hasTickets"
			:padding="false"
			class="has-overflow"
			:has-content="false"
			:loading="loading"
		>
			<ul class="p-2 tickets">
				<li
					v-for="ticket in tickets"
					:key="ticket.id"
				>
					<SingleTicketInProject
						:show-project="true"
						:the-ticket="ticket"
						:can-mark-as-done="(projectList.projects[ticket.project_id]?.max_permission ?? 0) > PERMISSIONS.READ"
						@ticketUpdated="updateTickets"
					/>
				</li>
			</ul>
		</Card>
	</div>
</template>

<script setup lang="ts">
import {computed, ref, watch, watchEffect} from 'vue'
import {useRoute, useRouter} from 'vue-router'
import {useI18n} from 'vue-i18n'
import {useQuery} from '@tanstack/vue-query'

import {formatDate} from '@/helpers/time/formatDate'
import {setTitle} from '@/helpers/setTitle'

import BaseButton from '@/components/base/BaseButton.vue'
import EmptyState from '@/components/misc/EmptyState.vue'
import ErrorState from '@/components/misc/ErrorState.vue'
import Icon from '@/components/misc/Icon'
import Message from '@/components/misc/Message.vue'
import Skeleton from '@/components/misc/Skeleton.vue'
import FancyCheckbox from '@/components/input/FancyCheckbox.vue'
import SingleTicketInProject from '@/components/tickets/partials/SingleTicketInProject.vue'
import DatepickerWithRange from '@/components/date/DatepickerWithRange.vue'
import XLabel from '@/components/tickets/partials/Label.vue'
import {DATE_RANGES} from '@/components/date/dateRanges'
import {useAuthStore} from '@/stores/auth'
import {useProjects} from '@/composables/useProjects'
import {useLabels} from '@/composables/useLabels'
import {ticketsQuery, type TicketFilterParams, type TicketScope} from '@/client/queries/tickets'
import {PERMISSIONS} from '@/constants/permissions'

const props = withDefaults(defineProps<{
	dateFrom?: Date | string,
	dateTo?: Date | string,
	showNulls?: boolean,
	showOverdue?: boolean,
	labelIds?: string[],
	filter?: string,
	title?: string,
}>(), {
	showNulls: false,
	showOverdue: false,
	dateFrom: undefined,
	dateTo: undefined,
	labelIds: undefined,
	filter: '',
	title: '',
})

const emit = defineEmits<{
	'ticketsLoaded': [loaded: true],
	'clearLabelFilter': [],
}>()

const authStore = useAuthStore()
const projectList = useProjects()
const {getLabelById} = useLabels()

const route = useRoute()
const router = useRouter()
const {t} = useI18n({useScope: 'global'})

const ticketScope = ref<TicketScope | null>(null)
const ticketQuery = useQuery(computed(() => ({
	...ticketsQuery(ticketScope.value ?? {}, 1),
	enabled: Boolean(authStore.authenticated && ticketScope.value !== null),
	meta: {handlesError: true},
})))
const tickets = computed(() => ticketQuery.data.value?.items ?? [])
const ticketTotal = computed(() => ticketQuery.data.value?.total ?? tickets.value.length)

const showAll = computed(() => typeof props.dateFrom === 'undefined' || typeof props.dateTo === 'undefined')

const filteredLabels = computed(() => {
	if (!props.labelIds || props.labelIds.length === 0) {
		return []
	}
	return props.labelIds
		.map(id => getLabelById(Number(id)))
		.filter(label => label !== null && label !== undefined)
})

const savedFilterIgnored = computed(() => {
	return filteredLabels.value.length > 0
		&& filterIdUsedOnOverview.value
		&& typeof projectList.projects[filterIdUsedOnOverview.value] !== 'undefined'
})

const pageTitle = computed(() => {
	if (props.title.trim() !== '') {
		return props.title.trim()
	}

	// We need to define "key" because it is the first parameter in the array and we need the second
	const predefinedRange = Object.entries(DATE_RANGES)
		.find(([, value]) => props.dateFrom === value[0] && props.dateTo === value[1])
		?.[0]
	if (typeof predefinedRange !== 'undefined') {
		return t(`input.datepickerRange.ranges.${predefinedRange}`)
	}

	return showAll.value
		? t('ticket.show.titleCurrent')
		: t('ticket.show.fromuntil', {
			from: formatDate(props.dateFrom, 'LL'),
			until: formatDate(props.dateTo, 'LL'),
		})
})
const hasTickets = computed(() => tickets.value && tickets.value.length > 0)
const userAuthenticated = computed(() => authStore.authenticated)
const loading = ticketQuery.isFetching
const filterIdUsedOnOverview = computed(() => authStore.settings?.frontend_settings?.filter_id_used_on_overview)

interface dateStrings {
	dateFrom: Date | string | null,
	dateTo: Date | string | null,
}

function setDate(dates: dateStrings) {
	const from = dates.dateFrom ?? props.dateFrom
	const to = dates.dateTo ?? props.dateTo
	router.push({
		name: route.name as string,
		query: {
			from: from instanceof Date ? from.toISOString() : from,
			to: to instanceof Date ? to.toISOString() : to,
			showOverdue: props.showOverdue ? 'true' : 'false',
			showNulls: props.showNulls ? 'true' : 'false',
		},
	})
}

function setShowOverdue(show: boolean) {
	router.push({
		name: route.name as string,
		query: {
			...route.query,
			showOverdue: show ? 'true' : 'false',
		},
	})
}

function setShowNulls(show: boolean) {
	router.push({
		name: route.name as string,
		query: {
			...route.query,
			showNulls: show ? 'true' : 'false',
		},
	})
}

function clearLabelFilter() {
	emit('clearLabelFilter')
}

async function loadPendingTickets(from: Date|string|undefined, to: Date|string|undefined, filterId: number | null | undefined) {
	// FIXME: HACK! This should never happen.
	// Since this route is authentication only, users would get an error message if they access the page unauthenticated.
	// Since this component is mounted as the home page before unauthenticated users get redirected
	// to the login page, they will almost always see the error message.
	if (!userAuthenticated.value) {
		return
	}

	const params: TicketFilterParams = {
		sort_by: ['due_date', 'priority', 'id'],
		order_by: ['asc', 'desc', 'desc'],
		filter: props.filter.trim() !== '' ? props.filter.trim() : 'done = false',
		filter_include_nulls: props.showNulls,
		q: '',
		expand: ['comment_count', 'is_unread'],
	}

	if (!showAll.value) {

		params.filter += ` && due_date < '${to instanceof Date ? to.toISOString() : to}'`

		// NOTE: Ideally we could also show tickets with a start or end date in the specified range, but the api
		//       is not capable (yet) of combining multiple filters with 'and' and 'or'.

		if (!props.showOverdue) {
			params.filter += ` && due_date > '${from instanceof Date ? from.toISOString() : from}'`
		}
	}

	// Add label filtering
	if (props.labelIds && props.labelIds.length > 0) {
		const labelFilter = `labels in ${props.labelIds.join(', ')}`
		params.filter += params.filter ? ` && ${labelFilter}` : labelFilter
	}

	let projectId = null
	if (showAll.value && filterId && typeof projectList.projects[filterId] !== 'undefined'
		&& props.filter.trim() === ''
		&& (!props.labelIds || props.labelIds.length === 0)) {
		projectId = filterId
	}

	ticketScope.value = {project: projectId, params: {...params, filter_timezone: authStore.settings.timezone}}
}

watch(ticketQuery.data, data => { if (data) emit('ticketsLoaded', true) })

function updateTickets() { return ticketQuery.refetch() }

// Keep sidebar setting changes from reloading tickets.
watch(
	[
		() => props.dateFrom,
		() => props.dateTo,
		filterIdUsedOnOverview,
		() => props.showOverdue,
		() => props.showNulls,
		() => props.labelIds,
		() => props.filter,
	],
	([from, to, filterId]) => loadPendingTickets(from, to, filterId),
	{immediate: true},
)
watchEffect(() => setTitle(pageTitle.value))
</script>

<style lang="scss" scoped>
.show-tickets-header {
	display: flex;
	align-items: center;
	gap: var(--space-3);
	margin-block-end: var(--space-4);
}

.show-tickets-title {
	margin-block: 0;
	font-family: var(--font-display);
	font-size: var(--text-section-title, 1.25rem);
	font-weight: 700;
	color: var(--text-primary);
}

.show-tickets-count {
	display: inline-flex;
	align-items: center;
	justify-content: center;
	min-inline-size: 1.5rem;
	padding-block: 0.125rem;
	padding-inline: var(--space-2);
	border-radius: var(--radius-full, 9999px);
	background-color: var(--surface-elevated);
	color: var(--text-secondary);
	font-size: var(--text-caption, 0.75rem);
	font-weight: 600;
	font-variant-numeric: tabular-nums;
}

.tickets {
	display: flex;
	flex-direction: column;
	gap: var(--space-1, .25rem);
	list-style: none;
	margin: 0;
}

.show-tickets-options {
	display: flex;
	flex-wrap: wrap;
	align-items: center;
	gap: var(--space-3);
	margin-block-end: var(--space-4);
}

.show-tickets-skeleton-card {
	border: 1px solid var(--border-subtle);
	border-radius: var(--radius-lg);
}

.show-tickets-skeleton-row {
	display: flex;
	align-items: center;
	justify-content: space-between;
	gap: var(--space-4);
	padding-block: var(--space-3);
	padding-inline: var(--space-4);
	border-block-end: 1px solid var(--border-subtle);

	&:last-child {
		border-block-end: none;
	}
}

.show-tickets-empty {
	margin-block-start: var(--space-4);
}

.label-filter-info {
	margin-block-end: var(--space-4);

	.clear-filter-button {
		margin-inline-start: auto;
		padding: var(--space-1) var(--space-2);

		&:hover {
			color: var(--danger);
		}
	}

	:deep(.message.info) {
		inline-size: 100%;
		display: flex;
		align-items: center;
		justify-content: center;
		gap: var(--space-2);
	}
}
</style>
