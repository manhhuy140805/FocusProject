<template>
	<div class="content home-dashboard">
		<header class="dashboard-header">
			<h1
				v-if="salutation"
				class="dashboard-greeting text-page-title"
			>
				{{ salutation }}
			</h1>
			<p class="dashboard-date">
				{{ formattedCurrentDate }}
			</p>
		</header>

		<Message
			v-if="deletionScheduledAt !== null"
			variant="danger"
			class="dashboard-banner"
		>
			{{
				$t('user.deletion.scheduled', {
					date: formatDisplayDate(deletionScheduledAt),
					dateSince: formatDateSince(deletionScheduledAt),
				})
			}}
			<RouterLink :to="{name: 'user.settings.deletion'}">
				{{ $t('user.deletion.scheduledCancel') }}
			</RouterLink>
		</Message>

		<QuickLinks />

		<section
			v-if="hasWritableProject"
			class="dashboard-quick-create"
		>
			<AddTicket @ticketsAdded="updateTicketKey" />
			<ImportHint v-if="ticketsLoaded" />
		</section>
		<ImportHint v-else-if="ticketsLoaded" />

		<section
			v-if="projectList.hasProjects"
			class="dashboard-metrics-section"
			:aria-label="tFallback('home.metrics.title', 'Ticket metrics')"
		>
			<ErrorState
				v-if="metrics.isError.value"
				:error="metrics.error.value"
				:retrying="metrics.isFetching.value"
				:message="tFallback('home.metrics.loadError', 'Could not load ticket metrics.')"
				compact
				class="dashboard-metrics-error"
				@retry="metrics.refetch()"
			/>
			<div
				v-else-if="metrics.isLoading.value"
				class="dashboard-metrics"
			>
				<div
					v-for="index in 4"
					:key="index"
					class="metric-card metric-card--skeleton"
				>
					<Skeleton
						width="55%"
						height="0.875rem"
					/>
					<Skeleton
						width="35%"
						height="1.75rem"
					/>
				</div>
			</div>
			<div
				v-else
				class="dashboard-metrics"
			>
				<article
					class="metric-card"
					data-metric="active"
				>
					<span class="metric-card__label">
						<Icon
							icon="tickets"
							class="metric-card__icon"
						/>
						{{ tFallback('home.metrics.active', 'Active Tickets') }}
					</span>
					<strong class="metric-card__value">{{ metrics.activeCount.value }}</strong>
				</article>
				<article
					class="metric-card"
					data-metric="completed"
				>
					<span class="metric-card__label">
						<Icon
							icon="check-double"
							class="metric-card__icon"
						/>
						{{ tFallback('home.metrics.completed', 'Completed') }}
					</span>
					<strong class="metric-card__value">{{ metrics.completedCount.value }}</strong>
				</article>
				<RouterLink
					:to="{name: 'tickets.range', query: {from: 'now', to: 'now+7d', showOverdue: 'true'}}"
					class="metric-card metric-card--link"
					:class="{'metric-card--danger': metrics.overdueCount.value > 0}"
					data-metric="overdue"
				>
					<span class="metric-card__label">
						<Icon
							icon="exclamation-circle"
							class="metric-card__icon"
						/>
						{{ $t('ticket.detail.overdue') }}
					</span>
					<strong class="metric-card__value">{{ metrics.overdueCount.value }}</strong>
				</RouterLink>
				<RouterLink
					:to="{name: 'tickets.range', query: {from: 'now', to: 'now+7d', showOverdue: 'false'}}"
					class="metric-card metric-card--link"
					:class="{'metric-card--accent': metrics.upcomingCount.value > 0}"
					data-metric="upcoming"
				>
					<span class="metric-card__label">
						<Icon
							icon="calendar"
							class="metric-card__icon"
						/>
						{{ $t('input.datepickerRange.ranges.next7Days') }}
					</span>
					<strong class="metric-card__value">{{ metrics.upcomingCount.value }}</strong>
				</RouterLink>
			</div>
		</section>
		<EmptyState
			v-else-if="!projectList.isLoading"
			icon="layer-group"
			:title="tFallback('home.empty.title', 'No projects yet')"
			:description="tFallback('home.empty.description', 'Create a project from the sidebar to start organizing your tickets.')"
			class="dashboard-empty"
		/>

		<section
			v-if="showRecents || showRecentActivity"
			class="dashboard-secondary"
			:class="{'dashboard-secondary--single': !(showRecents && showRecentActivity)}"
		>
			<div
				v-if="showRecents"
				class="dashboard-recents"
			>
				<RecentsCard :projects="projectHistory" />
			</div>
			<RecentActivityCard
				v-if="showRecentActivity"
				class="dashboard-activity-panel"
			/>
		</section>
		<ShowTickets
			v-if="projectList.hasProjects"
			:key="showTicketsKey"
			:label-ids="labelIds"
			class="show-tickets"
			@ticketsLoaded="ticketsLoaded = true"
			@clearLabelFilter="handleClearLabelFilter"
		/>
	</div>
</template>

<script lang="ts" setup>
import dayjs from 'dayjs'
import {ref, computed, watch} from 'vue'
import {useRoute, useRouter} from 'vue-router'
import {useI18n} from 'vue-i18n'

import EmptyState from '@/components/misc/EmptyState.vue'
import ErrorState from '@/components/misc/ErrorState.vue'
import Icon from '@/components/misc/Icon'
import Message from '@/components/misc/Message.vue'
import Skeleton from '@/components/misc/Skeleton.vue'
import ShowTickets from '@/views/tickets/ShowTickets.vue'
import AddTicket from '@/components/tickets/AddTicket.vue'
import ImportHint from '@/components/home/ImportHint.vue'
import QuickLinks from '@/components/home/QuickLinks.vue'
import RecentsCard from '@/components/home/RecentsCard.vue'
import RecentActivityCard from '@/components/home/RecentActivityCard.vue'

import {PERMISSIONS} from '@/constants/permissions'
import {getHistory} from '@/modules/projectHistory'
import {parseDateOrNull} from '@/helpers/parseDateOrNull'
import {parseQuickAddPrefill, QUICK_ADD_PREFILL_PARAMS} from '@/helpers/quickAddPrefill'
import {formatDateSince, formatDisplayDate} from '@/helpers/time/formatDate'
import {useDayjsLanguageSync} from '@/i18n/useDayjsLanguageSync'
import {useDashboardMetrics} from '@/composables/useDashboardMetrics'
import {useDaytimeSalutation} from '@/composables/useDaytimeSalutation'
import {useGlobalNow} from '@/composables/useGlobalNow'

import {useProjects} from '@/composables/useProjects'
import {useAuthStore} from '@/stores/auth'
import {useBaseStore} from '@/stores/base'

const salutation = useDaytimeSalutation()
const dayjsLanguageLoading = useDayjsLanguageSync(dayjs)
const {now} = useGlobalNow()

const formattedCurrentDate = computed(() => {
	// Read dayjsLanguageLoading so the formatted date re-computes once the locale loads.
	void dayjsLanguageLoading.value
	return dayjs(now.value).format('dddd, LL')
})

const authStore = useAuthStore()
const projectList = useProjects()
const route = useRoute()
const router = useRouter()
const baseStore = useBaseStore()
const {t, te} = useI18n({useScope: 'global'})

function tFallback(key: string, fallback: string) {
	return te(key) ? t(key) : fallback
}

const metrics = useDashboardMetrics({
	enabled: () => projectList.hasProjects,
})

const hasWritableProject = computed(() =>
	projectList.projectsArray.some(
		project =>
			project.id > 0
			&& typeof project.max_permission === 'number'
			&& project.max_permission > PERMISSIONS.READ,
	),
)

watch(() => route.query, query => {
	const prefill = parseQuickAddPrefill(query)
	if (prefill === null) {
		return
	}
	baseStore.setQuickActionsActive(true, prefill)
	// Stripped so a reload doesn't open the dialog again.
	const rest = {...query}
	QUICK_ADD_PREFILL_PARAMS.forEach(param => delete rest[param])
	router.replace({name: 'home', query: rest})
}, {immediate: true})

const projectHistory = computed(() => {
	// If we don't check this, it tries to load the project background right after logging out	
	if(!authStore.authenticated) {
		return []
	}
	
	return getHistory()
		.map(l => projectList.projects[l.id])
		.filter(l => Boolean(l))
})

const showRecents = computed(() =>
	authStore.settings.frontend_settings.show_last_viewed !== false
	&& projectHistory.value.length > 0,
)

const showRecentActivity = computed(() =>
	authStore.authenticated && !authStore.authLinkShare,
)

const ticketsLoaded = ref(false)

const deletionScheduledAt = computed(() => parseDateOrNull(authStore.info?.deletion_scheduled_at))

// Extract label IDs from query parameter
const labelIds = computed(() => {
	const labelsParam = route.query.labels
	if (!labelsParam) {
		return undefined
	}
	return Array.isArray(labelsParam) ? labelsParam.filter((id): id is string => id !== null) : [labelsParam]
})

// This is to reload the tickets list after adding a new ticket through the global ticket add.
// FIXME: Should use pinia (somehow?)
const showTicketsKey = ref(0)

function updateTicketKey() {
	showTicketsKey.value++
}

function handleClearLabelFilter() {
	const query = {...route.query}
	delete query.labels
	router.push({
		name: route.name as string,
		query,
	})
}
</script>

<style scoped lang="scss">
.home-dashboard {
	inline-size: 100%;
	text-align: start;
}

.dashboard-header {
	margin-block-end: var(--space-6);
	text-align: center;
}

.dashboard-greeting {
	margin-block: 0 var(--space-1);
	color: var(--text-primary);
	font-family: var(--font-display);
	font-size: var(--text-page-title);
	font-weight: 700;
	line-height: var(--leading-tight);
}

.dashboard-date {
	margin-block: 0;
	color: var(--text-secondary);
	font-size: var(--text-body);
	line-height: var(--leading-normal);
}

.dashboard-banner {
	margin-block-end: var(--space-5);
}

.dashboard-quick-create {
	background-color: var(--surface-primary);
	border: 1px solid var(--border-subtle);
	border-radius: var(--radius-lg);
	padding-block: var(--space-4);
	padding-inline: var(--space-5);
	margin-block-end: var(--space-6);
	box-shadow: var(--shadow-sm);
}

.dashboard-metrics-section {
	margin-block-end: var(--space-6);
}

.dashboard-metrics {
	display: grid;
	grid-template-columns: repeat(4, minmax(0, 1fr));
	gap: var(--space-4);

	@media (width <= 768px) {
		grid-template-columns: repeat(2, minmax(0, 1fr));
	}

	@media (width <= 480px) {
		grid-template-columns: 1fr;
	}
}

.metric-card {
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

	&--link {
		transition: border-color 0.15s ease, box-shadow 0.15s ease, transform 0.15s ease;

		&:hover,
		&:focus-visible {
			border-color: var(--accent-primary);
			box-shadow: var(--shadow-md);
			transform: translateY(-1px);
		}
	}

	&--danger {
		border-color: hsla(var(--danger-h), var(--danger-s), var(--danger-l), 0.35);

		.metric-card__value,
		.metric-card__icon {
			color: var(--danger-text, var(--danger));
		}
	}

	&--accent {
		.metric-card__value,
		.metric-card__icon {
			color: var(--accent-primary);
		}
	}
}

.metric-card__label {
	display: inline-flex;
	align-items: center;
	gap: var(--space-2);
	font-size: var(--text-caption, 0.8125rem);
	font-weight: 600;
	color: var(--text-secondary);
}

.metric-card__icon {
	font-size: 0.875rem;
	color: var(--text-tertiary, var(--text-secondary));
}

.metric-card__value {
	font-family: var(--font-display);
	font-size: var(--text-section-title, 1.5rem);
	font-weight: 700;
	line-height: var(--leading-tight);
	color: var(--text-primary);
	font-variant-numeric: tabular-nums;
}

.dashboard-empty {
	margin-block-start: var(--space-6);
}

.dashboard-secondary {
	display: grid;
	grid-template-columns: minmax(0, 1.35fr) minmax(0, 1fr);
	gap: var(--space-6);
	align-items: start;
	margin-block-start: var(--space-6);

	&--single {
		grid-template-columns: minmax(0, 1fr);
	}

	@media (width <= 1024px) {
		grid-template-columns: minmax(0, 1fr);
	}
}

.dashboard-recents {
	min-inline-size: 0;
}

.dashboard-activity-panel {
	min-inline-size: 0;
}

.show-tickets {
	margin-block-start: var(--space-8);
}
</style>
