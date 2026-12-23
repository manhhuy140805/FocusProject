<template>
	<form
		ref="formEl"
		v-cy="'timeEntryForm'"
		class="time-entry-form"
		@submit.prevent="saveEntry"
	>
		<div
			v-if="ticketId === undefined"
			class="field-columns"
		>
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
		<p
			v-if="showPrivateHint"
			v-cy="'timeEntryPrivateHint'"
			class="help time-entry-form__hint"
		>
			{{ $t('timeTracking.form.privateHint') }}
		</p>

		<div class="field">
			<label class="label">{{ $t('timeTracking.commentLabel') }}</label>
			<input
				v-model="comment"
				v-cy="'timeEntryComment'"
				class="input"
				type="text"
				:placeholder="$t('timeTracking.form.commentPlaceholder')"
			>
		</div>

		<div class="field is-grouped from-to-row">
			<div class="control is-expanded">
				<label class="label">{{ $t('input.datepickerRange.from') }}</label>
				<Datepicker
					v-model="from"
					:show-shortcuts="false"
				/>
			</div>
			<div class="control is-expanded">
				<label class="label">{{ $t('input.datepickerRange.to') }}</label>
				<Datepicker
					v-model="to"
					:show-shortcuts="false"
					:empty-label="$t('misc.notSet')"
				/>
			</div>
			<div class="control">
				<BaseButton
					v-tooltip="$t('timeTracking.form.smartFill')"
					v-cy="'smartFill'"
					class="smart-fill"
					:aria-label="$t('timeTracking.form.smartFill')"
					@click="smartFill"
				>
					<Icon :icon="['far', 'clock']" />
				</BaseButton>
			</div>
		</div>

		<div class="field form-actions">
			<template v-if="isEditing">
				<XButton
					v-cy="'updateTimeEntry'"
					:loading="isSaving"
					@click="saveEntry"
				>
					{{ $t('timeTracking.form.update') }}
				</XButton>
				<XButton
					variant="secondary"
					@click="cancelEdit"
				>
					{{ $t('misc.cancel') }}
				</XButton>
			</template>
			<template v-else>
				<XButton
					v-cy="'saveTimeEntry'"
					:loading="isSaving"
					@click="saveEntry"
				>
					{{ $t('timeTracking.form.save') }}
				</XButton>
				<XButton
					v-cy="'startTimer'"
					variant="secondary"
					:loading="isSaving"
					@click="startTimer"
				>
					{{ $t('timeTracking.form.startTimer') }}
				</XButton>
			</template>
		</div>
		<p
			v-if="backdatedStopAt !== null"
			v-cy="'backdatedStopHint'"
			class="help time-entry-form__hint"
		>
			{{ $t('timeTracking.form.endsSpanningEntriesAt', {time: formatDayTime(backdatedStopAt, timeFormat)}) }}
		</p>
	</form>
</template>

<script setup lang="ts">
import {ref, computed, watch, nextTick} from 'vue'

import BaseButton from '@/components/base/BaseButton.vue'
import Multiselect from '@/components/input/Multiselect.vue'
import Datepicker from '@/components/input/Datepicker.vue'
import ProjectSearch from '@/components/tickets/partials/ProjectSearch.vue'

import {useTickets} from '@/composables/useTickets'
import {smartFillStart} from '@/helpers/time/smartFillStart'
import {formatDayTime} from '@/helpers/time/formatTimeRange'
import {useTimeEntries, useTimeTracking} from '@/composables/useTimeTracking'
import {useTimeFormat} from '@/composables/useTimeFormat'
import {useCreateTimeEntryMutation, useUpdateTimeEntryMutation} from '@/client/queries/timeEntries'
import type {UpdateTimeEntryInput} from '@/client/queries/timeEntries'
import type {TimeEntryWritable} from '@/client/generated'
import {parseDateOrNull} from '@/helpers/parseDateOrNull'
import {useAuthStore} from '@/stores/auth'
import {useProjects} from '@/composables/useProjects'

import type {ProjectResponse} from '@/client/queries/projects'
import type {TicketResponse} from '@/client/queries/tickets'
import type {TimeEntryResponse as ITimeEntry} from '@/client/queries/timeEntries'

const props = withDefaults(defineProps<{
	// When set, the entry is locked to this ticket and the project/ticket pickers are hidden.
	ticketId?: number
	// When set, the form edits this entry (Update + Cancel) instead of creating.
	entry?: ITimeEntry | null
	// Entries the smart-clock looks at to continue from the last one's end.
	recentEntries?: ITimeEntry[]
}>(), {
	ticketId: undefined,
	entry: undefined,
	recentEntries: () => [],
})

const emit = defineEmits<{
	saved: []
	cancel: []
}>()

const createMutation = useCreateTimeEntryMutation()
const updateMutation = useUpdateTimeEntryMutation()
const authStore = useAuthStore()
const projectList = useProjects()
const {activeTimer} = useTimeTracking()
const {store: timeFormat} = useTimeFormat()

const isEditing = computed(() => props.entry != null)

const formEl = ref<HTMLFormElement | null>(null)
const selectedProject = ref<ProjectResponse | null>(null)
const selectedTicket = ref<TicketResponse | null>(null)
const start = ref<{date: Date | null, chosen: boolean}>({
	date: new Date(),
	chosen: false,
})
const from = computed({
	get: () => start.value.date,
	set: date => {
		start.value = {
			date,
			chosen: true,
		}
	},
})
const to = ref<Date | null>(null)

// Mirrors the server: starting a timer at a past start ends the user's entries spanning it there.
const backdateTo = computed(() => {
	const date = start.value.date
	if (isEditing.value || !start.value.chosen || date === null || date >= new Date()) {
		return null
	}
	return date
})
const spanningFilter = computed(() => {
	const at = backdateTo.value?.toISOString()
	return at === undefined ? '' : `user_id = ${authStore.info?.id} && start_time < '${at}' && end_time > '${at}'`
})
const {entries: spanningEntries} = useTimeEntries(spanningFilter, {enabled: () => spanningFilter.value !== ''})
const backdatedStopAt = computed(() => {
	const at = backdateTo.value
	if (at === null) {
		return null
	}
	const runningStart = parseDateOrNull(activeTimer.value?.start_time)
	const spansRunning = runningStart !== null && runningStart < at
	return spansRunning || spanningEntries.value.length > 0 ? at : null
})
const comment = ref('')
const isSaving = ref(false)

// Mutually exclusive so applyTarget never picks a stale target.
watch(selectedTicket, ticket => {
	if (ticket !== null) {
		selectedProject.value = null
	}
})
watch(selectedProject, project => {
	if (project !== null) {
		selectedTicket.value = null
	}
})

const ticketSearch = ref('')
const ticketQuery = useTickets(
	() => ({project: selectedProject.value?.id, params: {q: ticketSearch.value, sort_by: ['done']}}),
	{enabled: () => ticketSearch.value !== ''},
)
const foundTickets = ticketQuery.tickets
function findTickets(query: string) { ticketSearch.value = query }

// False until the edited entry's container is in the pickers; a failed lookup must not read as "detach".
const containerLoaded = ref(false)
const showPrivateHint = computed(() => props.ticketId === undefined
	&& selectedTicket.value === null
	&& selectedProject.value === null
	&& (!isEditing.value || containerLoaded.value))

function smartFill() {
	from.value = smartFillStart(
		props.recentEntries,
		authStore.settings.frontend_settings.time_tracking_default_start ?? '09:00',
		new Date(),
	)
	to.value = new Date()
}

function applyTarget(payload: TimeEntryWritable) {
	if (props.ticketId !== undefined) {
		payload.ticket_id = props.ticketId
	} else if (selectedTicket.value !== null) {
		payload.ticket_id = selectedTicket.value.id
	} else if (selectedProject.value !== null) {
		payload.project_id = selectedProject.value.id
	}
}

function buildPayload(includeEnd: boolean): TimeEntryWritable {
	const payload: TimeEntryWritable = {
		comment: comment.value,
		start_time: (from.value ?? new Date()).toISOString(),
	}
	applyTarget(payload)
	// Saving a manual entry always has an end (an empty "To" means "until now");
	// only the Start-timer path omits it to create a running timer.
	if (includeEnd) {
		payload.end_time = (to.value ?? new Date()).toISOString()
	}
	return payload
}

function reset() {
	selectedTicket.value = null
	selectedProject.value = null
	comment.value = ''
	start.value = {
		date: new Date(),
		chosen: false,
	}
	to.value = null
}

// Prefill from the entry being edited; a null entry returns the form to create mode.
watch(() => props.entry, async (entry, _previous, onCleanup) => {
	let active = true
	onCleanup(() => { active = false })
	containerLoaded.value = false
	if (entry == null) {
		reset()
		return
	}
	comment.value = entry.comment
	from.value = parseDateOrNull(entry.start_time)
	to.value = parseDateOrNull(entry.end_time)
	// Bring the form into view — the edit button may be far down the list.
	await nextTick()
	if (!active) return
	formEl.value?.scrollIntoView({behavior: 'smooth', block: 'center'})
	if (props.ticketId !== undefined) {
		return
	}
	if (entry.ticket_id > 0) {
		selectedProject.value = null
		selectedTicket.value = entry.ticket ?? null
		containerLoaded.value = selectedTicket.value !== null
	} else if (entry.project_id > 0) {
		selectedTicket.value = null
		selectedProject.value = projectList.projects[entry.project_id] ?? null
		containerLoaded.value = selectedProject.value !== null
	} else {
		selectedTicket.value = null
		selectedProject.value = null
		containerLoaded.value = true
	}
}, {immediate: true})

// Omitting both keys keeps the server-side container; sending 0 for both detaches it.
function applyContainerChange(payload: UpdateTimeEntryInput, entry: ITimeEntry) {
	if (props.ticketId !== undefined) {
		return
	}
	const ticketId = selectedTicket.value?.id ?? 0
	const projectId = selectedProject.value?.id ?? 0
	const unchanged = ticketId === entry.ticket_id && projectId === entry.project_id
	if (unchanged || (!containerLoaded.value && ticketId === 0 && projectId === 0)) {
		return
	}
	payload.ticket_id = ticketId
	payload.project_id = projectId
}

function draftIdentity() {
	return JSON.stringify([
		props.entry?.id,
		props.ticketId,
		selectedTicket.value?.id,
		selectedProject.value?.id,
		from.value,
		to.value,
		comment.value,
	])
}

async function submit(includeEnd: boolean) {
	if (isSaving.value) {
		return
	}
	isSaving.value = true
	const draft = draftIdentity()
	try {
		const payload = buildPayload(includeEnd)
		// An untouched start would otherwise be when the form loaded, not click time.
		if (!includeEnd && !start.value.chosen) {
			payload.start_time = new Date().toISOString()
		}
		await createMutation.mutateAsync(payload)
		if (draftIdentity() !== draft) return
		reset()
		emit('saved')
	} catch {
		return
	} finally {
		isSaving.value = false
	}
}

async function submitUpdate() {
	const entry = props.entry
	if (isSaving.value || entry == null) {
		return
	}
	isSaving.value = true
	const draft = draftIdentity()
	try {
		const payload: UpdateTimeEntryInput = {
			id: entry.id,
			comment: comment.value,
			start_time: from.value?.toISOString() ?? entry.start_time,
			// A running entry stays running (null); a completed one can't be reopened,
			// so keep its end if "To" was cleared (the API rejects clearing it).
			end_time: to.value?.toISOString() ?? entry.end_time,
		}
		applyContainerChange(payload, entry)
		await updateMutation.mutateAsync(payload)
		if (draftIdentity() !== draft) return
		emit('saved')
	} catch {
		return
	} finally {
		isSaving.value = false
	}
}

const saveEntry = () => (isEditing.value ? submitUpdate() : submit(true))
const startTimer = () => submit(false)
function cancelEdit() {
	emit('cancel')
}
</script>

<style lang="scss" scoped>
.time-entry-form {
	display: flex;
	flex-direction: column;
	gap: var(--space-4, 1rem);

	:deep(.field) {
		margin-block-end: 0;
	}

	:deep(.label) {
		color: var(--text-secondary, var(--grey-500));
		font-size: var(--text-meta, 0.8125rem);
		font-weight: 600;
	}

	:deep(.input) {
		border-radius: var(--radius-md, $radius);
	}
}

.time-entry-form__hint {
	margin: 0;
	color: var(--text-secondary, var(--grey-500));
	font-size: var(--text-meta, 0.8125rem);
	line-height: var(--leading-normal, 1.5);
}

.field-columns {
	display: flex;
	gap: var(--space-4, 1rem);

	> .field {
		flex: 1;
		min-inline-size: 0;
	}
}

.from-to-row {
	align-items: flex-end;
}

.smart-fill {
	display: inline-flex;
	align-items: center;
	justify-content: center;
	block-size: 2.5em;
	inline-size: 2.5em;
	border-radius: var(--radius-md, $radius);
	color: var(--primary);
	transition: background-color var(--transition-base, $transition);

	&:hover {
		background-color: var(--surface-elevated, var(--grey-100));
	}
}

.form-actions {
	display: flex;
	flex-wrap: wrap;
	gap: var(--space-2, 0.5rem);
}
</style>
