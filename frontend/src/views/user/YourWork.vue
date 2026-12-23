<template>
	<div
		v-cy="'yourWork'"
		class="content your-work"
	>
		<header class="your-work__header">
			<h1 class="your-work__title">
				{{ $t('yourWork.title') }}
			</h1>
			<p class="your-work__subtitle">
				{{ $t('yourWork.subtitle') }}
			</p>
		</header>

		<EmptyState
			v-if="!isEnabled"
			icon="user"
			:title="$t('yourWork.signIn.title')"
			:description="$t('yourWork.signIn.description')"
			class="your-work__sign-in-required"
		/>

		<template v-else>
			<nav
				class="your-work__tabs"
				:aria-label="$t('yourWork.tabs.summary')"
			>
				<span
					class="your-work__tab your-work__tab--active"
					aria-current="page"
				>
					{{ $t('yourWork.tabs.summary') }}
				</span>
				<RouterLink
					v-for="tab in detailsTabs"
					:key="tab.key"
					:to="tab.to"
					class="your-work__tab"
				>
					{{ tab.label }}
				</RouterLink>
			</nav>

			<section
				class="your-work__counters"
				:aria-label="$t('yourWork.counters.title')"
			>
				<h2 class="your-work__section-title your-work__overview-title">
					{{ $t('yourWork.counters.title') }}
				</h2>
				<ErrorState
					v-if="countersError"
					:error="countersError"
					:retrying="countersRetrying"
					:message="$t('yourWork.loadError')"
					compact
					class="your-work__error"
					@retry="retryCounters"
				/>
				<div
					v-else-if="countersLoading"
					class="your-work__counter-grid"
				>
					<div
						v-for="index in 4"
						:key="index"
						class="your-work__counter your-work__skeleton"
					>
						<Skeleton
							width="55%"
							height="0.875rem"
						/>
						<Skeleton
							width="30%"
							height="1.75rem"
						/>
					</div>
				</div>
				<div
					v-else
					class="your-work__counter-grid"
				>
					<RouterLink
						v-for="counter in counterCards"
						:key="counter.key"
						:to="counter.to"
						:data-counter="counter.key"
						class="your-work__counter"
						:class="{
							'your-work__counter--danger': counter.key === 'overdue' && counter.value > 0,
							'your-work__counter--success': counter.key === 'done',
						}"
					>
						<span class="your-work__counter-label">
							<Icon
								:icon="counter.icon"
								class="your-work__counter-icon"
							/>
							{{ counter.label }}
						</span>
						<strong class="your-work__counter-value">{{ counter.value }}</strong>
					</RouterLink>
				</div>
			</section>

			<section class="your-work__charts">
				<ErrorState
					v-if="chartError"
					:error="chartError"
					:retrying="chartRetrying"
					:message="$t('yourWork.loadError')"
					class="your-work__error"
					@retry="retryChart"
				/>
				<div
					v-else-if="chartLoading"
					class="your-work__charts-grid"
				>
					<div
						v-for="index in 2"
						:key="index"
						class="your-work__chart-card your-work__chart-card--skeleton"
					>
						<Skeleton
							width="40%"
							height="1rem"
						/>
						<div class="your-work__chart-skeleton-body">
							<Skeleton
								v-for="row in 4"
								:key="row"
								width="100%"
								height="1.5rem"
							/>
						</div>
					</div>
				</div>
				<EmptyState
					v-else-if="totalAssigned === 0"
					icon="check-double"
					:title="$t('yourWork.empty.title')"
					:description="$t('yourWork.empty.description')"
					compact
					class="your-work__empty"
				/>
				<template v-else>
					<div class="your-work__charts-grid">
						<article class="your-work__chart-card">
							<h2 class="your-work__chart-title">
								{{ $t('yourWork.charts.priorityTitle') }}
							</h2>
							<PriorityBars :buckets="priorityBuckets" />
						</article>
						<article class="your-work__chart-card">
							<h2 class="your-work__chart-title">
								{{ $t('yourWork.charts.statusTitle') }}
							</h2>
							<DoneDonut
								:done="doneCount"
								:open="openCount"
							/>
						</article>
					</div>
					<p
						v-if="isTruncated"
						class="your-work__truncation"
					>
						{{ $t('yourWork.truncation', {shown: fetchedTickets.length, total: totalAssigned}) }}
					</p>
				</template>
			</section>

			<section
				v-if="recentTickets.length > 0"
				class="your-work__recent"
				:aria-label="$t('yourWork.recent.title')"
			>
				<h2 class="your-work__section-title">
					{{ $t('yourWork.recent.title') }}
				</h2>
				<ul class="your-work__recent-list">
					<li
						v-for="ticket in recentTickets"
						:key="ticket.id"
						class="your-work__recent-item"
					>
						<RouterLink
							:to="ticketRoute(ticket)"
							class="your-work__recent-row"
						>
							<span
								v-if="ticket.identifier"
								class="your-work__recent-identifier"
							>
								{{ ticket.identifier }}
							</span>
							<span class="your-work__recent-title">{{ ticket.title }}</span>
							<time
								v-if="ticket.updated"
								:datetime="formatISO(ticket.updated)"
								class="your-work__recent-time"
							>
								{{ formatDateSince(ticket.updated) }}
							</time>
						</RouterLink>
					</li>
				</ul>
			</section>
		</template>
	</div>
</template>

<script setup lang="ts">
import {computed, toValue, watchEffect, type MaybeRefOrGetter} from 'vue'
import {useI18n} from 'vue-i18n'
import {ticketRoute} from '@/helpers/ticket'
import {useQuery} from '@tanstack/vue-query'
import type {IconProp} from '@fortawesome/fontawesome-svg-core'

import DoneDonut from '@/components/home/DoneDonut.vue'
import PriorityBars from '@/components/home/PriorityBars.vue'
import EmptyState from '@/components/misc/EmptyState.vue'
import ErrorState from '@/components/misc/ErrorState.vue'
import Icon from '@/components/misc/Icon'
import Skeleton from '@/components/misc/Skeleton.vue'

import {ticketsQuery} from '@/client/queries/tickets'
import {PRIORITIES} from '@/constants/priorities'
import {formatDateSince, formatISO} from '@/helpers/time/formatDate'
import {setTitle} from '@/helpers/setTitle'
import {useAuthStore} from '@/stores/auth'

/**
 * The charts aggregate client side over one bounded page so the dashboard never
 * sweeps every page of tickets. When the page is truncated the note says so.
 */
const CHART_PAGE_SIZE = 100
const RECENT_TICKET_LIMIT = 5

const authStore = useAuthStore()
const {t} = useI18n({useScope: 'global'})

const timezone = computed(() => authStore.settings?.timezone ?? '')
const username = computed(() => authStore.info?.username ?? '')
const userId = computed(() => authStore.info?.id ?? 0)
const isEnabled = computed(() => authStore.authenticated && username.value !== '' && userId.value > 0)

const filters = computed(() => ({
	assigned: `assignees in ${username.value}`,
	created: `created_by_id = ${userId.value}`,
	overdue: `done = false && due_date < now && due_date != '0001-01-01T00:00:00Z' && assignees in ${username.value}`,
	done: `done = true && assignees in ${username.value}`,
}))

function useCounterQuery(filter: MaybeRefOrGetter<string>) {
	return useQuery(computed(() => ({
		...ticketsQuery({
			project: null,
			params: {
				filter: toValue(filter),
				filter_include_nulls: false,
				filter_timezone: timezone.value,
				per_page: 1,
			},
		}),
		enabled: isEnabled.value,
		meta: {handlesError: true},
	})))
}

const assignedQuery = useCounterQuery(() => filters.value.assigned)
const createdQuery = useCounterQuery(() => filters.value.created)
const overdueQuery = useCounterQuery(() => filters.value.overdue)
const doneQuery = useCounterQuery(() => filters.value.done)
const counterQueries = [assignedQuery, createdQuery, overdueQuery, doneQuery]

const countersLoading = computed(() => isEnabled.value && counterQueries.some(query => query.isPending.value))
const countersRetrying = computed(() => counterQueries.some(query => query.isFetching.value))
const countersError = computed(() => counterQueries.find(query => query.isError.value)?.error.value ?? null)

async function retryCounters() {
	await Promise.all(counterQueries.map(query => query.refetch()))
}

const myTicketsQuery = useQuery(computed(() => ({
	...ticketsQuery({
		project: null,
		params: {
			filter: filters.value.assigned,
			filter_include_nulls: false,
			filter_timezone: timezone.value,
			per_page: CHART_PAGE_SIZE,
			sort_by: ['updated'],
			order_by: ['desc'],
		},
	}),
	enabled: isEnabled.value,
	meta: {handlesError: true},
})))

const chartLoading = computed(() => isEnabled.value && myTicketsQuery.isPending.value)
const chartRetrying = computed(() => myTicketsQuery.isFetching.value)
const chartError = computed(() => myTicketsQuery.error.value ?? null)

async function retryChart() {
	await myTicketsQuery.refetch()
}

const fetchedTickets = computed(() => myTicketsQuery.data.value?.items ?? [])
const totalAssigned = computed(() => myTicketsQuery.data.value?.total ?? 0)
const isTruncated = computed(() => totalAssigned.value > fetchedTickets.value.length)
const recentTickets = computed(() => fetchedTickets.value.slice(0, RECENT_TICKET_LIMIT))

const doneCount = computed(() => fetchedTickets.value.filter(ticket => ticket.done).length)
const openCount = computed(() => fetchedTickets.value.length - doneCount.value)

const PRIORITY_BUCKETS = [
	{priority: PRIORITIES.DO_NOW, labelKey: 'ticket.priority.doNow'},
	{priority: PRIORITIES.URGENT, labelKey: 'ticket.priority.urgent'},
	{priority: PRIORITIES.HIGH, labelKey: 'ticket.priority.high'},
	{priority: PRIORITIES.MEDIUM, labelKey: 'ticket.priority.medium'},
	{priority: PRIORITIES.LOW, labelKey: 'ticket.priority.low'},
	{priority: PRIORITIES.UNSET, labelKey: 'ticket.priority.unset'},
] as const

const priorityBuckets = computed(() => PRIORITY_BUCKETS.map(bucket => ({
	priority: bucket.priority,
	label: t(bucket.labelKey),
	count: fetchedTickets.value.filter(ticket => ticket.priority === bucket.priority).length,
})))

function filteredListRoute(filter: string, title: string) {
	return {
		name: 'tickets.filtered',
		query: {
			filter,
			title,
		},
	}
}

interface CounterCard {
	key: string,
	label: string,
	icon: IconProp,
	value: number,
	to: ReturnType<typeof filteredListRoute>,
}

const counterCards = computed<CounterCard[]>(() => {
	const definitions: Array<Omit<CounterCard, 'to'> & {filter: string}> = [
		{
			key: 'assigned',
			label: t('yourWork.counters.assigned'),
			icon: 'user',
			value: assignedQuery.data.value?.total ?? 0,
			filter: filters.value.assigned,
		},
		{
			key: 'created',
			label: t('yourWork.counters.created'),
			icon: 'plus',
			value: createdQuery.data.value?.total ?? 0,
			filter: filters.value.created,
		},
		{
			key: 'overdue',
			label: t('yourWork.counters.overdue'),
			icon: 'exclamation-circle',
			value: overdueQuery.data.value?.total ?? 0,
			filter: filters.value.overdue,
		},
		{
			key: 'done',
			label: t('yourWork.counters.done'),
			icon: 'check-double',
			value: doneQuery.data.value?.total ?? 0,
			filter: filters.value.done,
		},
	]

	return definitions.map(({filter, ...counter}) => ({
		...counter,
		to: filteredListRoute(filter, counter.label),
	}))
})

const detailsTabs = computed(() => [
	{
		key: 'assigned',
		label: t('yourWork.tabs.assigned'),
		to: filteredListRoute(filters.value.assigned, t('yourWork.counters.assigned')),
	},
	{
		key: 'created',
		label: t('yourWork.tabs.created'),
		to: filteredListRoute(filters.value.created, t('yourWork.counters.created')),
	},
])

watchEffect(() => setTitle(t('yourWork.title')))
</script>

<style scoped lang="scss">
.your-work {
	inline-size: 100%;
	text-align: start;
}

.your-work__header {
	margin-block-end: var(--space-5);
}

.your-work__title {
	margin-block: 0 var(--space-1);
	font-family: var(--font-display);
	font-size: var(--text-page-title);
	font-weight: 700;
	color: var(--text-primary);
	line-height: var(--leading-tight);
}

.your-work__subtitle {
	margin: 0;
	font-size: var(--text-body);
	color: var(--text-secondary);
	line-height: var(--leading-normal);
}

.your-work__tabs {
	display: flex;
	flex-wrap: wrap;
	align-items: center;
	gap: var(--space-1);
	margin-block-end: var(--space-5);
	border-block-end: 1px solid var(--border-subtle);
}

.your-work__tab {
	position: relative;
	padding-block: var(--space-2);
	padding-inline: var(--space-3);
	color: var(--text-secondary);
	font-size: var(--text-body);
	font-weight: 600;
	text-decoration: none;

	&:hover,
	&:focus-visible {
		color: var(--text-primary);
	}

	&--active {
		color: var(--text-primary);

		&::after {
			content: '';
			position: absolute;
			inset-block-end: -1px;
			inset-inline: var(--space-2);
			block-size: 2px;
			border-radius: var(--radius-full);
			background-color: var(--accent-primary);
		}
	}
}

.your-work__counters {
	margin-block-end: var(--space-6);
}

.your-work__overview-title {
	margin-block: 0 var(--space-3);
}

.your-work__counter-grid {
	display: grid;
	grid-template-columns: repeat(4, minmax(0, 1fr));
	gap: var(--space-4);

	@media (width <= 900px) {
		grid-template-columns: repeat(2, minmax(0, 1fr));
	}

	@media (width <= 480px) {
		grid-template-columns: minmax(0, 1fr);
	}
}

.your-work__counter {
	display: flex;
	flex-direction: column;
	gap: var(--space-2);
	padding-block: var(--space-4);
	padding-inline: var(--space-5);
	background-color: var(--surface-primary);
	border: 1px solid var(--border-subtle);
	border-radius: var(--radius-lg);
	box-shadow: var(--shadow-sm);
	color: var(--text-primary);
	text-decoration: none;
	transition: border-color 0.15s ease, box-shadow 0.15s ease;

	&--danger .your-work__counter-value,
	&--danger .your-work__counter-icon {
		color: var(--danger);
	}

	&--success .your-work__counter-value,
	&--success .your-work__counter-icon {
		color: var(--success);
	}

	&:hover,
	&:focus-visible {
		border-color: var(--accent-primary);
		box-shadow: var(--shadow-md);
	}
}

.your-work__counter-label {
	display: inline-flex;
	align-items: center;
	gap: var(--space-2);
	font-size: var(--text-caption, 0.8125rem);
	font-weight: 600;
	color: var(--text-secondary);
}

.your-work__counter-icon {
	font-size: 0.875rem;
	color: var(--text-secondary);
}

.your-work__counter-value {
	font-family: var(--font-display);
	font-size: var(--text-section-title);
	font-weight: 700;
	line-height: var(--leading-tight);
	font-variant-numeric: tabular-nums;
}

.your-work__charts-grid {
	display: grid;
	grid-template-columns: minmax(0, 1.15fr) minmax(0, 1fr);
	gap: var(--space-6);

	@media (width <= 1024px) {
		grid-template-columns: minmax(0, 1fr);
	}
}

.your-work__chart-card {
	display: flex;
	flex-direction: column;
	gap: var(--space-4);
	padding-block: var(--space-5);
	padding-inline: var(--space-5);
	background-color: var(--surface-primary);
	border: 1px solid var(--border-subtle);
	border-radius: var(--radius-lg);
	box-shadow: var(--shadow-sm);
}

.your-work__chart-card--skeleton {
	gap: var(--space-3);
}

.your-work__chart-skeleton-body {
	display: flex;
	flex-direction: column;
	gap: var(--space-2);
	margin-block-start: var(--space-3);
}

.your-work__chart-title {
	margin: 0;
	font-family: var(--font-display);
	font-size: var(--text-card-title);
	font-weight: 700;
	color: var(--text-primary);
	line-height: var(--leading-tight);
}

.your-work__truncation {
	margin-block: var(--space-3) 0;
	font-size: var(--text-meta);
	color: var(--text-secondary);
}

.your-work__recent {
	margin-block-start: var(--space-6);
}

.your-work__section-title {
	margin-block: 0 var(--space-3);
	font-family: var(--font-display);
	font-size: var(--text-card-title);
	font-weight: 700;
	color: var(--text-primary);
}

.your-work__recent-list {
	margin: 0;
	padding: 0;
	list-style: none;
	display: flex;
	flex-direction: column;
	gap: var(--space-1);
	background-color: var(--surface-primary);
	border: 1px solid var(--border-subtle);
	border-radius: var(--radius-lg);
	box-shadow: var(--shadow-sm);
	padding-block: var(--space-2);
	padding-inline: var(--space-3);
}

.your-work__recent-row {
	display: flex;
	align-items: center;
	gap: var(--space-3);
	padding-block: var(--space-2);
	padding-inline: var(--space-2);
	border-radius: var(--radius-md);
	color: var(--text-primary);
	text-decoration: none;

	&:hover,
	&:focus-visible {
		background-color: var(--surface-elevated);
	}
}

.your-work__recent-identifier {
	flex-shrink: 0;
	font-size: var(--text-meta);
	font-weight: 600;
	color: var(--text-secondary);
	font-variant-numeric: tabular-nums;
}

.your-work__recent-title {
	flex: 1;
	min-inline-size: 0;
	overflow: hidden;
	text-overflow: ellipsis;
	white-space: nowrap;
	font-size: var(--text-body);
}

.your-work__recent-time {
	flex-shrink: 0;
	font-size: var(--text-meta-xs);
	color: var(--text-secondary);
}

.your-work__skeleton {
	gap: var(--space-2);
}
</style>
