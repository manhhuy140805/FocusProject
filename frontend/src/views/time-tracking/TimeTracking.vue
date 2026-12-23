<template>
	<div class="time-tracking">
		<TimeTrackingLocked v-if="locked" />

		<template v-else>
			<header class="time-tracking__header">
				<div class="time-tracking__heading">
					<h1 class="time-tracking__title text-page-title">
						{{ $t('timeTracking.title') }}
					</h1>
					<span class="time-tracking__range">
						<Icon
							icon="calendar"
							class="time-tracking__range-icon"
							aria-hidden="true"
						/>
						{{ rangeLabel }}
					</span>
				</div>
				<div class="time-tracking__buttons">
					<XButton
						v-cy="'addTimeEntry'"
						variant="secondary"
						icon="plus"
						:class="{'is-active': showForm}"
						@click="showForm = !showForm"
					>
						{{ $t('timeTracking.logTime') }}
					</XButton>
					<XButton
						v-cy="'openTimeTrackingFilters'"
						variant="secondary"
						icon="filter"
						:class="{'has-filters': hasFilters}"
						@click="filterModalOpen = true"
					>
						{{ $t('filters.title') }}
					</XButton>
				</div>
			</header>

			<Card
				v-if="formVisible"
				:title="$t(editingEntry ? 'timeTracking.editEntry' : 'timeTracking.logTime')"
			>
				<TimeEntryForm
					:entry="editingEntry"
					:recent-entries="entries"
					@saved="onSaved"
					@cancel="editingEntry = null"
				/>
			</Card>

			<div class="time-tracking__section-header">
				<h2 class="time-tracking__section-title">
					{{ $t('timeTracking.allEntries') }}
				</h2>
			</div>

			<TimeEntryList
				:entries="entries"
				:empty-text="$t('timeTracking.list.emptyFiltered')"
				:paged="totalPages > 1"
				@edit="editingEntry = $event"
				@delete="onDelete"
			/>

			<PaginationEmit
				v-if="totalPages > 1"
				:total-pages="totalPages"
				:current-page="currentPage"
				@pageChanged="currentPage = $event"
			/>

			<Modal
				:enabled="filterModalOpen"
				:overflow="true"
				variant="hint-modal"
				@close="filterModalOpen = false"
			>
				<Card
					class="has-overflow"
					:title="$t('filters.title')"
					show-close
					@close="filterModalOpen = false"
				>
					<div class="field">
						<label class="label">{{ $t('misc.dateRange') }}</label>
						<DatepickerWithRange v-model="dateRange">
							<template #trigger="{toggle, buttonText}">
								<XButton
									variant="secondary"
									:shadow="false"
									@click.prevent.stop="toggle()"
								>
									{{ buttonText || $t('timeTracking.browse.selectRange') }}
								</XButton>
							</template>
						</DatepickerWithRange>
					</div>
					<div class="filter-columns">
						<div class="field">
							<label class="label">{{ $t('ticket.attributes.project') }}</label>
							<ProjectSearch v-model="selectedProject" />
						</div>
						<div class="field">
							<label class="label">{{ $t('timeTracking.form.ticket') }}</label>
							<Multiselect
								v-model="selectedTicket"
								:placeholder="$t('timeTracking.form.ticketSearch')"
								:loading="ticketQuery.isFetching.value"
								:search-results="foundTickets"
								label="title"
								@search="findTickets"
							>
								<template #searchResult="{option}">
									{{ option.title }}
								</template>
							</Multiselect>
						</div>
					</div>
					<div class="field">
						<label class="label">{{ $t('misc.user') }}</label>
						<Multiselect
							v-model="selectedUser"
							:placeholder="$t('timeTracking.browse.userSearch')"
							:loading="usersLoading"
							:search-results="foundUsers"
							label="username"
							@search="findUsers"
						>
							<template #searchResult="{option}">
								{{ option.username }}
							</template>
						</Multiselect>
					</div>
				</Card>
			</Modal>
		</template>
	</div>
</template>

<script setup lang="ts">
import {ref, computed, watch, nextTick, onMounted} from 'vue'
import {useRoute, useRouter} from 'vue-router'
import {useI18n} from 'vue-i18n'

import Modal from '@/components/misc/Modal.vue'
import Card from '@/components/misc/Card.vue'
import DatepickerWithRange from '@/components/date/DatepickerWithRange.vue'
import {DATE_RANGES} from '@/components/date/dateRanges'
import Multiselect from '@/components/input/Multiselect.vue'
import PaginationEmit from '@/components/misc/PaginationEmit.vue'
import ProjectSearch from '@/components/tickets/partials/ProjectSearch.vue'
import TimeEntryForm from '@/components/time-tracking/TimeEntryForm.vue'
import TimeEntryList from '@/components/time-tracking/TimeEntryList.vue'
import TimeTrackingLocked from '@/components/time-tracking/TimeTrackingLocked.vue'

import {useTickets} from '@/composables/useTickets'
import {ensureTicket} from '@/client/queries/tickets'
import {searchUsers} from '@/client/queries/userSearch'
import {useUserSearch} from '@/composables/useUserSearch'
import {useTitle} from '@/composables/useTitle'
import {useTimeEntries} from '@/composables/useTimeTracking'
import {useDeleteTimeEntryMutation} from '@/client/queries/timeEntries'
import {useBaseStore} from '@/stores/base'
import {useConfigStore} from '@/stores/config'
import {useProjects} from '@/composables/useProjects'
import {PRO_FEATURE} from '@/constants/proFeatures'

import type {ProjectResponse} from '@/client/queries/projects'
import type {TicketResponse} from '@/client/queries/tickets'
import type {User as IUser} from '@/client/generated'
import type {TimeEntryResponse as ITimeEntry} from '@/client/queries/timeEntries'

const {t} = useI18n()
const route = useRoute()
const router = useRouter()
const deleteMutation = useDeleteTimeEntryMutation()
const baseStore = useBaseStore()
const projectList = useProjects()
const configStore = useConfigStore()

// The feature is licensed per instance; the page still renders (deep links and
// bookmarks) but shows the locked state instead of the entry list.
const locked = computed(() => !configStore.isProFeatureEnabled(PRO_FEATURE.TIME_TRACKING))

useTitle(() => t('timeTracking.title'))

const showForm = ref(false)
const editingEntry = ref<ITimeEntry | null>(null)
const formVisible = computed(() => showForm.value || editingEntry.value !== null)

function onSaved() {
	editingEntry.value = null
	showForm.value = false
}

async function onDelete(entry: ITimeEntry) {
	if (deleteMutation.isPending.value) {
		return
	}
	try {
		await deleteMutation.mutateAsync({
			id: entry.id,
			ticketId: entry.ticket_id,
		})
	} catch {
		return
	}
	currentPage.value = Math.min(currentPage.value, Math.max(1, totalPages.value))
}

// --- Filter ---------------------------------------------------------------

// DatepickerWithRange emits null for a side when the range is cleared (Custom).
const dateRange = ref<{dateFrom: Date | string | null, dateTo: Date | string | null}>({
	dateFrom: 'now/d',
	dateTo: 'now/d+1d',
})
const selectedProject = ref<ProjectResponse | null>(null)
const selectedTicket = ref<TicketResponse | null>(null)
const selectedUser = ref<IUser | null>(null)
const filterModalOpen = ref(false)

const hasFilters = computed(() =>
	selectedProject.value !== null ||
	selectedTicket.value !== null ||
	selectedUser.value !== null ||
	dateRange.value.dateFrom !== 'now/d' ||
	dateRange.value.dateTo !== 'now/d+1d',
)

// The active range as a label (the preset name when it matches, else the dates).
const rangeLabel = computed(() => {
	const {dateFrom, dateTo} = dateRange.value
	if (!dateFrom || !dateTo) {
		return t('timeTracking.browse.selectRange')
	}
	const preset = Object.entries(DATE_RANGES).find(
		([, range]) => dateFrom === range[0] && dateTo === range[1],
	)
	if (preset) {
		return t(`input.datepickerRange.ranges.${preset[0]}`)
	}
	return t('input.datepickerRange.fromto', {from: dateValue(dateFrom), to: dateValue(dateTo)})
})

const ticketSearch = ref('')
const ticketQuery = useTickets(() => ({params: {q: ticketSearch.value, sort_by: ['done']}}), {enabled: () => ticketSearch.value !== ''})
const foundTickets = ticketQuery.tickets
function findTickets(query: string) { ticketSearch.value = query }


const userSearch = ref('')
const {users: foundUsers, isFetching: usersLoading} = useUserSearch(userSearch)
function findUsers(query: string) {
	userSearch.value = query
}

// Datemath preset strings (now/M) pass through unchanged; a custom Date becomes
// YYYY-MM-DD — both avoid the ':' the filter grammar tokenises on.
function dateValue(value: Date | string): string {
	if (typeof value === 'string') {
		return value
	}
	const year = value.getFullYear()
	const month = String(value.getMonth() + 1).padStart(2, '0')
	const day = String(value.getDate()).padStart(2, '0')
	return `${year}-${month}-${day}`
}

const filter = computed(() => {
	const parts: string[] = []
	if (dateRange.value.dateFrom) {
		parts.push(`start_time > ${dateValue(dateRange.value.dateFrom)}`)
	}
	if (dateRange.value.dateTo) {
		parts.push(`start_time < ${dateValue(dateRange.value.dateTo)}`)
	}
	if (selectedUser.value !== null) {
		parts.push(`user_id = ${selectedUser.value.id}`)
	}
	if (selectedTicket.value !== null) {
		parts.push(`ticket_id = ${selectedTicket.value.id}`)
	}
	if (selectedProject.value !== null) {
		parts.push(`project_id = ${selectedProject.value.id}`)
	}
	return parts.join(' && ')
})

// Persist the active filter to the URL so it's shareable and survives reloads.
const filterQuery = computed(() => {
	const q: Record<string, string> = {}
	if (dateRange.value.dateFrom && dateRange.value.dateFrom !== 'now/d') {
		q.from = dateValue(dateRange.value.dateFrom)
	}
	if (dateRange.value.dateTo && dateRange.value.dateTo !== 'now/d+1d') {
		q.to = dateValue(dateRange.value.dateTo)
	}
	if (selectedProject.value !== null) {
		q.project = String(selectedProject.value.id)
	}
	if (selectedTicket.value !== null) {
		q.ticket = String(selectedTicket.value.id)
	}
	if (selectedUser.value !== null) {
		q.user = selectedUser.value.username ?? ''
	}
	return q
})

const ready = ref(false)
const currentPage = ref(1)
const {entries, totalPages} = useTimeEntries(() => filter.value, {
	enabled: () => ready.value && !locked.value,
	keepPrevious: true,
	page: currentPage,
})

watch(filter, () => {
	currentPage.value = 1
})

async function restoreFromQuery() {
	const q = route.query
	if (typeof q.from === 'string') {
		dateRange.value.dateFrom = q.from
	}
	if (typeof q.to === 'string') {
		dateRange.value.dateTo = q.to
	}
	// Resolve project/ticket by id and the user by username up front (the project
	// store may not be hydrated yet on a hard reload), so the first request
	// already carries the full filter — and the modal shows the real names.
	await Promise.all([
		typeof q.project === 'string'
			? projectList.loadProject(Number(q.project))
				.then(p => { selectedProject.value = p })
				.catch(() => { /* project gone — drop the filter */ })
			: Promise.resolve(),
		typeof q.ticket === 'string'
			? ensureTicket(Number(q.ticket))
				.then(t => { selectedTicket.value = t })
				.catch(() => { /* ticket gone — drop the filter */ })
			: Promise.resolve(),
		typeof q.user === 'string'
			? searchUsers(q.user)
				.then(users => {
					selectedUser.value = users.find(u => u.username === q.user) ?? null
				})
				.catch(() => { /* user not found — drop the filter */ })
			: Promise.resolve(),
	])
}

onMounted(async () => {
	// Standalone page: drop any stale project so the app header shows this
	// page's title instead of the last visited project.
	baseStore.setCurrentProject(null)
	await restoreFromQuery()
	ready.value = true
})

// DatepickerWithRange only syncs its display from modelValue on change, and it
// remounts each time the modal opens — re-push the value so the range shows.
watch(filterModalOpen, open => {
	if (open) {
		nextTick(() => {
			dateRange.value = {...dateRange.value}
		})
	}
})

watch(filterQuery, q => {
	if (!ready.value) {
		return
	}
	router.replace({query: q}).catch(() => { /* ignore redundant navigation */ })
})
</script>

<style lang="scss" scoped>
.time-tracking {
	display: flex;
	flex-direction: column;
	gap: var(--space-5, 1.25rem);
}

.time-tracking__header {
	display: flex;
	flex-wrap: wrap;
	align-items: flex-end;
	justify-content: space-between;
	gap: var(--space-4, 1rem);
	padding-block-end: var(--space-4, 1rem);
	border-block-end: 1px solid var(--border-subtle, var(--border));
}

.time-tracking__heading {
	display: flex;
	flex-direction: column;
	gap: var(--space-1, 0.25rem);
	min-inline-size: 0;
}

.time-tracking__title {
	margin: 0;
	color: var(--text-primary, var(--text-strong));
}

.time-tracking__range {
	display: inline-flex;
	align-items: center;
	gap: var(--space-1, 0.25rem);
	align-self: flex-start;
	padding: 0.1875rem var(--space-2, 0.5rem);
	border: 1px solid var(--border-subtle, var(--border));
	border-radius: var(--radius-full, 9999px);
	background-color: var(--surface-elevated, var(--grey-100));
	color: var(--text-secondary, var(--grey-500));
	font-size: var(--text-meta, 0.8125rem);
	line-height: 1;
}

.time-tracking__range-icon {
	font-size: 0.75rem;
}

.time-tracking__section-header {
	display: flex;
	align-items: center;
	padding: var(--space-1, 0.25rem) var(--space-1, 0.25rem);
	margin-block-start: calc(var(--space-1, 0.25rem) * -1);
}

.time-tracking__section-title {
	margin: 0;
	color: var(--text-secondary, var(--grey-500));
	font-size: var(--text-meta, 0.8125rem);
	font-weight: 700;
	letter-spacing: 0.01em;
}

.time-tracking__buttons {
	display: flex;
	flex-wrap: wrap;
	gap: var(--space-2, 0.5rem);
}

.filter-columns {
	display: flex;
	gap: var(--space-4, 1rem);

	> .field {
		flex: 1;
		min-inline-size: 0;
	}
}

// The multiselect's per-row "click or press enter to select" hint is
// transparent but still reserves its (long) width, clipping the project/ticket
// title to a few characters in the narrow side-by-side columns. Drop it.
:deep(.hint-text) {
	display: none;
}

$filter-bubble-size: 0.75rem;

// Blue dot on the filter button when any filter is active (mirrors project views).
.has-filters {
	position: relative;

	&::after {
		content: '';
		position: absolute;
		inset-block-start: math.div($filter-bubble-size, -2);
		inset-inline-end: math.div($filter-bubble-size, -2);

		inline-size: $filter-bubble-size;
		block-size: $filter-bubble-size;
		border-radius: 100%;
		background: var(--primary);
	}
}
</style>
