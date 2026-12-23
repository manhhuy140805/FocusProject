<template>
	<form
		class="create-ticket"
		@submit.prevent="createTicket"
	>
		<header class="create-ticket__header">
			<h2 class="create-ticket__title">
				{{ $t('ticket.create.title') }}
			</h2>
		</header>

		<div
			v-if="writableProjects.length === 0"
			class="create-ticket__empty"
			role="status"
		>
			<Icon icon="lock" />
			<p>{{ $t('ticket.create.noProjects') }}</p>
		</div>

		<template v-else>
			<label class="create-ticket__project-field">
				<span class="is-sr-only">{{ $t('ticket.create.project') }}</span>
				<select
					v-model.number="selectedProjectId"
					class="create-ticket__project"
					:aria-label="$t('ticket.create.project')"
					:disabled="isSubmitting"
				>
					<option
						v-for="project in writableProjects"
						:key="project.id"
						:value="project.id"
					>
						{{ project.title }}
					</option>
				</select>
				<Icon
					icon="chevron-down"
					class="create-ticket__project-chevron"
				/>
			</label>

			<input
				ref="titleInput"
				v-model="title"
				class="create-ticket__title-input"
				type="text"
				:maxlength="MaxTicketTitleLength"
				:placeholder="$t('ticket.create.titlePlaceholder')"
				:aria-label="$t('ticket.create.titlePlaceholder')"
				:disabled="isSubmitting"
				data-cy="createTicket.title"
				@keydown.esc="emit('close')"
			>

			<div class="create-ticket__description">
				<Editor
					v-model="description"
					:placeholder="$t('ticket.create.descriptionPlaceholder')"
					:is-edit-enabled="true"
				/>
			</div>

			<div
				class="create-ticket__properties"
				role="group"
				:aria-label="$t('ticket.create.properties')"
			>
				<button
					v-for="chip in chips"
					:key="chip.id"
					type="button"
					class="create-ticket__chip"
					:class="{'is-set': chip.isSet, 'is-active': activePicker === chip.id}"
					:aria-label="chip.isSet && chip.value !== '' ? `${chip.label}: ${chip.value}` : chip.label"
					:aria-expanded="activePicker === chip.id"
					:aria-controls="`create-ticket-picker-${chip.id}`"
					@click="togglePicker(chip.id)"
				>
					<Icon :icon="chip.icon" />
					<span class="create-ticket__chip-label">{{ chip.isSet && chip.value !== '' ? chip.value : chip.label }}</span>
				</button>
			</div>

			<div
				v-if="activePicker !== null"
				:id="`create-ticket-picker-${activePicker}`"
				class="create-ticket__picker"
			>
				<div
					v-if="activePicker === 'priority'"
					class="create-ticket__picker-field"
				>
					<PrioritySelect
						v-model="priority"
						:disabled="isSubmitting"
					/>
				</div>

				<div
					v-else-if="activePicker === 'bucket'"
					class="create-ticket__picker-field"
				>
					<template v-if="buckets.length > 0">
						<label
							class="create-ticket__picker-label"
							for="create-ticket-bucket"
						>{{ $t('ticket.create.bucket') }}</label>
						<select
							id="create-ticket-bucket"
							v-model.number="bucketId"
							class="create-ticket__bucket"
							:disabled="isSubmitting"
						>
							<option
								v-for="bucket in buckets"
								:key="bucket.id"
								:value="bucket.id"
							>
								{{ bucket.title }}
							</option>
						</select>
					</template>
					<p
						v-else
						class="create-ticket__picker-empty"
					>
						{{ $t('ticket.create.noBuckets') }}
					</p>
				</div>

				<div
					v-else-if="activePicker === 'assignees'"
					class="create-ticket__picker-field"
				>
					<EditAssignees
						v-model="assignees"
						:project-id="selectedProjectId"
						:placeholder="$t('ticket.create.assigneesPlaceholder')"
						:disabled="isSubmitting"
					/>
				</div>

				<div
					v-else-if="activePicker === 'labels'"
					class="create-ticket__picker-field"
				>
					<EditLabels
						v-model="labels"
						:creatable="false"
						:placeholder="$t('ticket.create.labelsPlaceholder')"
						:disabled="isSubmitting"
					/>
				</div>

				<div
					v-else-if="activePicker === 'startDate'"
					class="create-ticket__picker-field"
				>
					<Datepicker
						v-model="startDate"
						:choose-date-label="$t('ticket.create.chooseStartDate')"
						:empty-label="$t('misc.notSet')"
						:title="$t('ticket.attributes.startDate')"
						:disabled="isSubmitting"
					/>
				</div>

				<div
					v-else-if="activePicker === 'dueDate'"
					class="create-ticket__picker-field"
				>
					<Datepicker
						v-model="dueDate"
						:choose-date-label="$t('ticket.create.chooseDueDate')"
						:empty-label="$t('misc.notSet')"
						:title="$t('ticket.attributes.dueDate')"
						:disabled="isSubmitting"
					/>
				</div>
			</div>

			<p
				v-if="errorMessage !== ''"
				class="create-ticket__error"
				role="alert"
			>
				{{ errorMessage }}
			</p>
		</template>

		<footer class="create-ticket__footer">
			<label class="create-ticket__create-more">
				<input
					v-model="createMore"
					type="checkbox"
					:disabled="isSubmitting"
				>
				<span>{{ $t('ticket.create.createMore') }}</span>
			</label>

			<div class="create-ticket__actions">
				<XButton
					variant="tertiary"
					class="create-ticket__discard"
					:disabled="isSubmitting"
					@click="emit('close')"
				>
					{{ $t('ticket.create.discard') }}
				</XButton>
				<XButton
					variant="primary"
					class="create-ticket__submit"
					:shadow="false"
					:loading="isSubmitting"
					:aria-disabled="isSubmitting || !canCreate || undefined"
					:disabled="!canCreate"
					type="submit"
				>
					{{ $t('ticket.create.action') }}
				</XButton>
			</div>
		</footer>
	</form>
</template>

<script setup lang="ts">
import {computed, nextTick, onMounted, ref, watch} from 'vue'
import {useI18n} from 'vue-i18n'
import {useQuery} from '@tanstack/vue-query'

import type {Bucket, Label, ProjectView, Ticket as ITicket, User} from '@/client/generated'
import {bucketsQuery} from '@/client/queries/kanban'
import {PERMISSIONS} from '@/constants/permissions'
import {PROJECT_VIEW_KINDS} from '@/constants/projectView'
import {getDefaultBucketId} from '@/helpers/ticket'
import {formatDisplayDate} from '@/helpers/time/formatDate'
import {getErrorText, success} from '@/message'

import XButton from '@/components/input/Button.vue'
import Editor from '@/components/input/AsyncEditor'
import Datepicker from '@/components/input/Datepicker.vue'
import PrioritySelect from '@/components/tickets/partials/PrioritySelect.vue'
import EditAssignees from '@/components/tickets/partials/EditAssignees.vue'
import EditLabels from '@/components/tickets/partials/EditLabels.vue'

import {useAuthStore} from '@/stores/auth'
import {useBaseStore} from '@/stores/base'
import {useProjects} from '@/composables/useProjects'
import {useQuickAddTicket} from '@/composables/useQuickAddTicket'

const props = withDefaults(defineProps<{
	projectId?: number,
	defaultTitle?: string,
	defaultDescription?: string,
}>(), {
	projectId: 0,
	defaultTitle: '',
	defaultDescription: '',
})

const emit = defineEmits<{
	close: [],
	created: [ticket: ITicket],
}>()

type Picker = 'priority' | 'bucket' | 'assignees' | 'labels' | 'startDate' | 'dueDate'

const {t} = useI18n({useScope: 'global'})
const authStore = useAuthStore()
const baseStore = useBaseStore()
const projectList = useProjects()
const {createNewTicket, isLoading} = useQuickAddTicket()

// Matches MaxTicketTitleLength in pkg/models/tickets.go; the API rejects longer titles.
const MaxTicketTitleLength = 1000

const titleInput = ref<HTMLInputElement | null>(null)
const title = ref('')
const description = ref('')
const priority = ref(0)
const dueDate = ref<Date | null>(null)
const startDate = ref<Date | null>(null)
const assignees = ref<User[]>([])
const labels = ref<Label[]>([])
const bucketId = ref(0)
const createMore = ref(false)
const activePicker = ref<Picker | null>(null)
const errorMessage = ref('')
const isSubmitting = ref(false)

const writableProjects = computed(() => projectList.projectsArray.filter(project =>
	project.id > 0
	&& !project.is_archived
	&& typeof project.max_permission === 'number'
	&& project.max_permission > PERMISSIONS.READ,
))

function defaultProjectId(): number {
	if (props.projectId > 0) {
		return props.projectId
	}
	const current = projectList.projects[baseStore.currentProjectId]
	if (current && writableProjects.value.some(project => project.id === current.id)) {
		return current.id
	}
	if (authStore.settings.default_project_id > 0) {
		return authStore.settings.default_project_id
	}
	return writableProjects.value[0]?.id ?? 0
}

const selectedProjectId = ref(defaultProjectId())

watch(writableProjects, projects => {
	if (projects.length === 0) {
		selectedProjectId.value = 0
		return
	}
	if (!projects.some(project => project.id === selectedProjectId.value)) {
		selectedProjectId.value = projects[0].id
	}
}, {immediate: true, flush: 'sync'})

const selectedProject = computed(() => projectList.projects[selectedProjectId.value])

// Only a manual kanban view carries buckets a new ticket can be placed into.
const activeKanbanView = computed<ProjectView | null>(() => {
	const views = (selectedProject.value?.views ?? []).filter(view =>
		view.view_kind === PROJECT_VIEW_KINDS.KANBAN
		&& view.bucket_configuration_mode === 'manual',
	)
	if (views.length === 0) {
		return null
	}
	const current = views.find(view => view.id === baseStore.currentProjectViewId)
	if (current) {
		return current
	}
	return views.length === 1 ? views[0] : null
})

const activeViewId = computed(() => activeKanbanView.value?.id ?? 0)
const bucketsResult = useQuery(computed(() => bucketsQuery(selectedProjectId.value, activeViewId.value)))
const buckets = computed<Bucket[]>(() => activeViewId.value === 0 ? [] : bucketsResult.data.value ?? [])

watch(buckets, list => {
	if (list.length === 0) {
		bucketId.value = 0
		return
	}
	if (!list.some(bucket => bucket.id === bucketId.value)) {
		bucketId.value = activeKanbanView.value
			? getDefaultBucketId(activeKanbanView.value, list) ?? list[0]?.id ?? 0
			: list[0]?.id ?? 0
	}
}, {immediate: true})

const canCreate = computed(() => writableProjects.value.length > 0 && selectedProjectId.value > 0)

const priorityLabels = computed<Record<number, string>>(() => ({
	0: t('ticket.priority.unset'),
	1: t('ticket.priority.low'),
	2: t('ticket.priority.medium'),
	3: t('ticket.priority.high'),
	4: t('ticket.priority.urgent'),
	5: t('ticket.priority.doNow'),
}))

const chips = computed(() => [
	{id: 'priority' as const, label: t('ticket.attributes.priority'), icon: 'flag-checkered' as const, isSet: priority.value > 0, value: priority.value > 0 ? priorityLabels.value[priority.value] : ''},
	{id: 'bucket' as const, label: t('ticket.create.state'), icon: 'table-list' as const, isSet: bucketId.value > 0, value: buckets.value.find(bucket => bucket.id === bucketId.value)?.title ?? ''},
	{id: 'assignees' as const, label: t('ticket.attributes.assignees'), icon: 'users' as const, isSet: assignees.value.length > 0, value: assignees.value.length > 1 ? t('ticket.create.assigneeCount', {count: assignees.value.length}) : assignees.value[0]?.name ?? assignees.value[0]?.username ?? ''},
	{id: 'labels' as const, label: t('ticket.attributes.labels'), icon: 'tags' as const, isSet: labels.value.length > 0, value: labels.value.length > 1 ? t('ticket.create.labelCount', {count: labels.value.length}) : labels.value[0]?.title ?? ''},
	{id: 'startDate' as const, label: t('ticket.attributes.startDate'), icon: 'play' as const, isSet: startDate.value !== null, value: startDate.value ? formatDisplayDate(startDate.value) : ''},
	{id: 'dueDate' as const, label: t('ticket.attributes.dueDate'), icon: 'calendar' as const, isSet: dueDate.value !== null, value: dueDate.value ? formatDisplayDate(dueDate.value) : ''},
])

function togglePicker(picker: Picker) {
	activePicker.value = activePicker.value === picker ? null : picker
}

function resetForCreateMore() {
	title.value = ''
	description.value = ''
	priority.value = 0
	dueDate.value = null
	startDate.value = null
	assignees.value = []
	labels.value = []
	activePicker.value = null
	errorMessage.value = ''
	bucketId.value = activeKanbanView.value && buckets.value.length > 0
		? getDefaultBucketId(activeKanbanView.value, buckets.value) ?? buckets.value[0]?.id ?? 0
		: 0
	nextTick(() => titleInput.value?.focus())
}

async function createTicket() {
	if (isSubmitting.value || isLoading.value) {
		return
	}

	const trimmedTitle = title.value.trim()
	if (!trimmedTitle) {
		errorMessage.value = t('ticket.create.titleRequired')
		titleInput.value?.focus()
		return
	}
	if (trimmedTitle.length > MaxTicketTitleLength) {
		errorMessage.value = t('error.2002')
		return
	}
	if (!canCreate.value) {
		errorMessage.value = t('ticket.create.noProjects')
		return
	}

	errorMessage.value = ''
	isSubmitting.value = true
	try {
		const ticket = await createNewTicket({
			title: trimmedTitle,
			description: description.value,
			project_id: selectedProjectId.value,
			priority: priority.value > 0 ? priority.value : undefined,
			due_date: dueDate.value ? dueDate.value.toISOString() : undefined,
			start_date: startDate.value ? startDate.value.toISOString() : undefined,
			bucket_id: bucketId.value > 0 ? bucketId.value : undefined,
			assignees: assignees.value.length > 0 ? assignees.value : undefined,
			labels: labels.value.length > 0 ? labels.value : undefined,
		})
		success({message: t('ticket.createSuccess')})
		emit('created', ticket)

		if (createMore.value) {
			resetForCreateMore()
			return
		}
		emit('close')
	} catch (e) {
		errorMessage.value = getErrorText(e)
	} finally {
		isSubmitting.value = false
	}
}

onMounted(() => {
	// The modal remounts the form on every open, so the props are the initial values.
	title.value = props.defaultTitle
	description.value = props.defaultDescription
	nextTick(() => titleInput.value?.focus())
})
</script>

<style lang="scss" scoped>
.create-ticket {
	display: flex;
	flex-direction: column;
	gap: var(--space-4);
	padding: var(--space-6);
	background: var(--surface-primary);
	color: var(--text-primary);
}

.create-ticket__header {
	display: flex;
	align-items: center;
	justify-content: space-between;
}

.create-ticket__title {
	margin: 0;
	font-family: var(--font-display);
	font-size: var(--text-lg);
	font-weight: 600;
	color: var(--text-primary);
}

.create-ticket__project-field {
	position: relative;
	display: inline-flex;
	align-items: center;
	align-self: flex-start;
}

.create-ticket__project {
	appearance: none;
	block-size: 2rem;
	padding-inline: var(--space-3) 2rem;
	border: 1px solid var(--border-subtle);
	border-radius: var(--radius-md);
	background: var(--surface-elevated);
	color: var(--text-primary);
	font-family: var(--font-sans);
	font-size: var(--text-meta);
	font-weight: 500;
	cursor: pointer;

	&:hover,
	&:focus-visible {
		border-color: var(--accent-primary);
		outline: none;
	}
}

.create-ticket__project-chevron {
	position: absolute;
	inset-inline-end: var(--space-2);
	pointer-events: none;
	font-size: 0.7rem;
	color: var(--text-secondary);
}

.create-ticket__title-input {
	inline-size: 100%;
	block-size: 2.75rem;
	padding-inline: var(--space-4);
	border: 1px solid var(--accent-primary);
	border-radius: var(--radius-md);
	background: var(--surface-primary);
	color: var(--text-primary);
	font-family: var(--font-sans);
	font-size: var(--text-base);
	box-shadow: 0 0 0 1px var(--accent-primary);

	&::placeholder {
		color: var(--text-secondary);
	}

	&:focus,
	&:focus-visible {
		outline: 2px solid var(--accent-primary);
		outline-offset: 1px;
	}
}

.create-ticket__description {
	:deep(.tiptap__wrapper-is-editing) {
		border: 1px solid var(--border-subtle);
		border-radius: var(--radius-md);
		background: var(--surface-primary);
	}

	// Plane's create modal keeps the description as a plain writing surface; the
	// formatting bubble menu stays available once text is selected.
	:deep(.editor-toolbar) {
		display: none;
	}

	:deep(.tiptap__editor.tiptap__editor-is-edit-enabled) {
		min-block-size: 8.5rem;
	}

	:deep(.ProseMirror) {
		padding: var(--space-3) var(--space-4);
	}
}

.create-ticket__properties {
	display: flex;
	flex-wrap: wrap;
	gap: var(--space-2);
}

.create-ticket__chip {
	display: inline-flex;
	align-items: center;
	gap: var(--space-2);
	block-size: 1.875rem;
	padding-inline: var(--space-3);
	border: 1px dashed var(--border-subtle);
	border-radius: var(--radius-full);
	background: var(--surface-primary);
	color: var(--text-secondary);
	font-family: var(--font-sans);
	font-size: var(--text-meta-xs);
	font-weight: 500;
	cursor: pointer;
	transition:
		border-color var(--transition-fast, 120ms ease),
		background-color var(--transition-fast, 120ms ease),
		color var(--transition-fast, 120ms ease);

	> svg {
		font-size: 0.75rem;
	}

	&:hover,
	&:focus-visible {
		border-color: var(--accent-primary);
		color: var(--text-primary);
		outline: none;
	}

	&.is-set {
		border-style: solid;
		color: var(--text-primary);
	}

	&.is-active {
		border-style: solid;
		border-color: var(--accent-primary);
		background: color-mix(in srgb, var(--accent-primary) 8%, var(--surface-primary));
	}
}

.create-ticket__chip-label {
	max-inline-size: 12rem;
	overflow: hidden;
	text-overflow: ellipsis;
	white-space: nowrap;
}

.create-ticket__picker {
	padding: var(--space-3);
	border: 1px solid var(--border-subtle);
	border-radius: var(--radius-md);
	background: var(--surface-elevated);
}

.create-ticket__picker-field {
	display: flex;
	flex-direction: column;
	gap: var(--space-2);
	inline-size: 100%;
}

.create-ticket__picker-label {
	color: var(--text-secondary);
	font-size: var(--text-meta-xs);
	font-weight: 600;
}

.create-ticket__bucket {
	block-size: 2.25rem;
	padding-inline: var(--space-3);
	border: 1px solid var(--border-subtle);
	border-radius: var(--radius-md);
	background: var(--surface-primary);
	color: var(--text-primary);
}

.create-ticket__picker-empty {
	margin: 0;
	color: var(--text-secondary);
	font-size: var(--text-meta);
}

.create-ticket__error {
	margin: 0;
	padding: var(--space-2) var(--space-3);
	border-radius: var(--radius-md);
	background: color-mix(in srgb, var(--danger) 10%, var(--surface-primary));
	color: var(--danger-text, var(--danger));
	font-size: var(--text-meta);
}

.create-ticket__empty {
	display: flex;
	align-items: center;
	gap: var(--space-3);
	padding: var(--space-4);
	border: 1px dashed var(--border-subtle);
	border-radius: var(--radius-md);
	color: var(--text-secondary);

	p {
		margin: 0;
		font-size: var(--text-meta);
	}
}

.create-ticket__footer {
	display: flex;
	align-items: center;
	justify-content: space-between;
	gap: var(--space-4);
	padding-block-start: var(--space-2);

	@media screen and (max-width: $tablet) {
		flex-direction: column;
		align-items: stretch;
	}
}

.create-ticket__create-more {
	display: inline-flex;
	align-items: center;
	gap: var(--space-2);
	color: var(--text-secondary);
	font-size: var(--text-meta);
	cursor: pointer;

	input {
		appearance: none;
		inline-size: 2rem;
		block-size: 1.125rem;
		margin: 0;
		border-radius: var(--radius-full);
		background: var(--border-subtle);
		cursor: pointer;
		transition: background-color var(--transition-fast, 120ms ease);

		&::before {
			display: block;
			inline-size: 0.875rem;
			block-size: 0.875rem;
			margin: 0.125rem;
			border-radius: var(--radius-full);
			background: var(--surface-primary);
			content: '';
			transition: transform var(--transition-fast, 120ms ease);
		}

		&:checked {
			background: var(--accent-primary);

			&::before {
				transform: translateX(0.875rem);
			}
		}

		&:focus-visible {
			outline: 2px solid var(--accent-primary);
			outline-offset: 2px;
		}
	}
}

.create-ticket__actions {
	display: flex;
	align-items: center;
	gap: var(--space-2);
	margin-inline-start: auto;

	@media screen and (max-width: $tablet) {
		inline-size: 100%;

		> * {
			flex: 1;
		}
	}
}
</style>
