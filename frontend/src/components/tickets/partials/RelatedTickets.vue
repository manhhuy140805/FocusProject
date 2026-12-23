<template>
	<div
		class="ticket-relations"
		:class="{
			'ticket-relations--subtickets': isSubticketsMode,
			'ticket-relations--relations': isRelationsMode,
		}"
	>
		<div
			v-if="isSubticketsMode"
			class="ticket-relations-toolbar"
		>
			<div class="ticket-relations__title-group">
				<span class="ticket-relations__heading">
					{{ $t('ticket.relation.kinds.subticket', subtickets.length) }}
				</span>
				<span class="subticket-progress">
					{{ completedSubticketCount }} / {{ subtickets.length }}
				</span>
				<span
					v-if="subtickets.length > 0"
					class="subticket-progress-bar"
					role="progressbar"
					:aria-label="$t('ticket.relation.kinds.subticket', subtickets.length)"
					:aria-valuenow="completedSubticketCount"
					aria-valuemin="0"
					:aria-valuemax="subtickets.length"
				>
					<span
						class="subticket-progress-bar__value"
						:style="{inlineSize: `${completedSubticketCount / subtickets.length * 100}%`}"
					/>
				</span>
			</div>
			<XButton
				v-if="editEnabled"
				id="showSubticketFormButton"
				v-tooltip="$t('ticket.relation.kinds.subticket', 1)"
				:aria-label="$t('ticket.relation.kinds.subticket', 1)"
				class="add-ticket-relation-button"
				:class="{'is-active': showNewRelationForm}"
				variant="secondary"
				icon="plus"
				:shadow="false"
				@click="toggleNewRelationForm"
			>
				{{ $t('ticket.relation.kinds.subticket', 1) }}
			</XButton>
		</div>
		<div
			v-else-if="isRelationsMode"
			class="ticket-relations__header-row"
		>
			<p class="ticket-relations__intro">
				{{ tFallback('ticket.relation.intro', 'Add relations to other work items to create a link between them.') }}
			</p>
			<XButton
				v-if="editEnabled"
				id="showRelatedTicketsFormButton"
				v-tooltip="$t('ticket.relation.add')"
				:aria-label="$t('ticket.relation.add')"
				class="ticket-relation-add add-ticket-relation-button d-print-none"
				:class="{'is-active': showNewRelationForm}"
				variant="secondary"
				icon="plus"
				:shadow="false"
				@click="toggleNewRelationForm"
			>
				{{ $t('ticket.attributes.relatedTickets') }}
			</XButton>
		</div>
		<XButton
			v-else-if="editEnabled"
			id="showRelatedTicketsFormButton"
			v-tooltip="$t('ticket.relation.add')"
			:aria-label="$t('ticket.relation.add')"
			class="is-pulled-end add-ticket-relation-button d-print-none"
			:class="{'is-active': showNewRelationForm}"
			variant="secondary"
			icon="plus"
			:shadow="false"
			@click="toggleNewRelationForm"
		/>
		<transition-group name="fade">
			<template v-if="editEnabled && showCreate">
				<label
					key="label"
					class="label"
				>
					{{ isSubticketsMode ? $t('ticket.relation.kinds.subticket', 1) : $t('ticket.relation.new') }}
					<CustomTransition name="fade">
						<span
							v-if="isSaving"
							class="is-inline-flex"
						>
							<span class="loader is-inline-block mie-2" />
							{{ $t('misc.saving') }}
						</span>
						<span
							v-else-if="saved"
							class="has-text-success"
						>
							{{ $t('misc.saved') }}
						</span>
					</CustomTransition>
				</label>
				<div
					key="field-search"
					class="field ticket-relation-search-field"
				>
					<Multiselect
						v-model="newTicketRelation.ticket"
						v-focus
						:placeholder="$t('ticket.relation.searchPlaceholder')"
						:loading="isSearching"
						:search-results="mappedFoundTickets"
						:show-empty="true"
						label="title"
						:creatable="true"
						:create-placeholder="$t('ticket.relation.createPlaceholder')"
						@search="findTickets"
						@create="createAndRelateTicket"
						@focusin="suggestionsRequested = true"
					>
						<template #searchResult="{option: ticket}">
							<span
								class="search-result"
								:class="{'is-strikethrough': ticket.done}"
							>
								<span
									v-if="ticket.project_id !== projectId"
									class="different-project"
								>
									<span
										v-if="projectList.projects[ticket.project_id ?? 0]?.title"
										v-tooltip="$t('ticket.relation.differentProject')"
									>
										{{ projectList.projects[ticket.project_id ?? 0]?.title }} >
									</span>
								</span>
								<span class="ticket-identifier">{{ getTicketIdentifier(ticket) }}</span>
								{{ ticket.title }}
							</span>
						</template>
					</Multiselect>
					<QuickAddMagic />
				</div>
				<div
					v-if="!isSubticketsMode"
					key="field-kind"
					class="field has-addons mbe-4"
				>
					<div class="control is-expanded">
						<div class="select is-fullwidth has-defaults">
							<select
								v-model="newTicketRelation.kind"
								:aria-label="$t('ticket.relation.select')"
							>
								<option
									v-for="rk in SELECTABLE_RELATION_KINDS"
									:key="`option_${rk}`"
									:value="rk"
								>
									{{ $t(`ticket.relation.kinds.${rk}`, 1) }}
								</option>
							</select>
						</div>
					</div>
					<div class="control">
						<XButton @click="addTicketRelation()">
							{{ $t('ticket.relation.add') }}
						</XButton>
					</div>
				</div>
				<div
					v-else
					key="field-submit"
					class="field mbe-4"
				>
					<XButton @click="addTicketRelation()">
						{{ $t('misc.create') }}
					</XButton>
				</div>
			</template>
		</transition-group>

		<div
			v-for="rts in mappedRelatedTickets"
			:key="rts.kind"
			class="related-tickets"
			:class="{'relation-group-card': !isSubticketsMode}"
		>
			<div
				v-if="!isSubticketsMode"
				class="related-tickets__header"
			>
				<span class="title">{{ rts.title }}</span>
				<span class="related-tickets__count">{{ rts.tickets.length }}</span>
			</div>
			<div class="tickets">
				<div
					v-for="ticket in rts.tickets"
					:key="ticket.id"
					class="ticket related-ticket"
				>
					<div class="ticket-main">
						<!-- Row 1: ticket metadata, the same hierarchy the kanban cards use. -->
						<div class="related-ticket-meta">
							<FancyCheckbox
								:model-value="ticket.done ?? false"
								:disabled="!editEnabled"
								class="ticket-done-checkbox"
								@update:modelValue="toggleTicketDone({...ticket, done: $event})"
							/>
							<span class="ticket-identifier">{{ getTicketIdentifier(ticket) }}</span>
							<span
								v-if="ticket.project_id !== projectId && projectList.projects[ticket.project_id ?? 0]?.title"
								v-tooltip="$t('ticket.relation.differentProject')"
								class="different-project"
							>- {{ projectList.projects[ticket.project_id ?? 0]?.title }}</span>
						</div>
						<!-- Row 2: work package type + title in one inline text flow. -->
						<RouterLink
							:to="ticketRoute(ticket)"
							class="related-ticket-title-link"
							:class="{ 'is-strikethrough': ticket.done}"
						>
							<span
								v-if="getTicketTypeLabel(ticket)"
								class="related-ticket-type"
								:style="ticketTypeStyle(getTicketTypeLabel(ticket)!)"
							>{{ getTicketTypeLabel(ticket)!.title }}</span>{{ displayTitle(ticket) }}
						</RouterLink>
						<!-- Row 3: status, assignee avatars and due date. -->
						<div class="ticket-indicators">
							<RouterLink
								v-if="statusBucket(ticket) !== null"
								:to="ticketRoute(ticket)"
								class="status-tag"
								:style="bucketStyle(statusBucket(ticket) as Bucket)"
							>
								<Icon icon="columns" />
								{{ statusBucket(ticket)?.title }}
							</RouterLink>
							<template
								v-for="assignee in (ticket.assignees ?? [])"
								:key="assignee.id"
							>
								<!-- Same rule as the kanban cards: a single assignee
									shows their name, several assignees show avatars only. -->
								<User
									:user="assignee"
									:avatar-size="24"
									:show-username="(ticket.assignees?.length ?? 0) === 1"
								/>
							</template>
							<span
								v-if="hasValidDueDate(ticket)"
								v-tooltip="formatDateLong(ticket.due_date)"
								class="subticket-due"
							>
								<Icon icon="calendar-day" />
								<time :datetime="formatISO(ticket.due_date)">
									{{ formatDisplayDate(ticket.due_date) }}
								</time>
							</span>
						</div>
					</div>
					<BaseButton
						v-if="editEnabled"
						class="remove"
						:aria-label="$t('ticket.relation.delete')"
						@click="setRelationToDelete({
							relation_kind: rts.kind,
							other_ticket_id: ticket.id
						})"
					>
						<Icon icon="ellipsis-h" />
					</BaseButton>
				</div>
			</div>
		</div>
		<p
			v-if="showEmptyNotice"
			class="none"
		>
			{{ isSubticketsMode ? $t('ticket.relation.noSubticketsYet') : $t('ticket.relation.noneYet') }}
		</p>

		<ConfirmationDialog
			:enabled="relationToDelete !== undefined"
			:title="$t('ticket.relation.delete')"
			:message="$t('ticket.relation.deleteText1')"
			:loading="deleteRelation.isPending.value"
			@confirm="removeTicketRelation()"
			@cancel="relationToDelete = undefined"
		/>
	</div>
</template>

<script setup lang="ts">
import {ref, reactive, computed} from 'vue'
import {useI18n} from 'vue-i18n'

import {useTickets} from '@/composables/useTickets'
import {useDelayedLoading} from '@/composables/useDelayedLoading'
import {useCreateTicketRelationMutation, useDeleteTicketRelationMutation, useUpdateTicketMutation} from '@/client/queries/ticketMutations'
import {createTicketDraft, getTicketIdentifier, ticketRoute} from '@/helpers/ticket'
import type {Ticket as ITicket} from '@/client/generated'
import type {TicketRelation as ITicketRelation} from '@/client/generated'
import Icon from '@/components/misc/Icon.ts'
import User from '@/components/misc/User.vue'
import {getTicketTypeLabel, stripTitleTypePrefix} from '@/helpers/ticketType'
import {RELATION_KINDS} from '@/types/IRelationKind'
import type {Bucket} from '@/client/generated'
import {formatDateLong, formatDisplayDate, formatISO} from '@/helpers/time/formatDate'

import CustomTransition from '@/components/misc/CustomTransition.vue'
import BaseButton from '@/components/base/BaseButton.vue'
import Multiselect from '@/components/input/Multiselect.vue'
import FancyCheckbox from '@/components/input/FancyCheckbox.vue'
import QuickAddMagic from '@/components/tickets/partials/QuickAddMagic.vue'
import ConfirmationDialog from '@/components/misc/ConfirmationDialog.vue'

import {error, success} from '@/message'
import {useQuickAddTicket} from '@/composables/useQuickAddTicket'
import {PROJECT_VIEW_KINDS} from '@/constants/projectView'
import {useProjects} from '@/composables/useProjects'
import {useAuthStore} from '@/stores/auth'
import {playPopSound} from '@/helpers/playPop'

// RELATION_KINDS predates the API's duplicateof kind, so add it to the selector without
// introducing a parallel relation model: every value still maps to a native relation kind.
type RelationKind =
	| 'subticket'
	| 'parentticket'
	| 'related'
	| 'duplicates'
	| 'blocking'
	| 'blocked'
	| 'precedes'
	| 'follows'
	| 'copiedfrom'
	| 'copiedto'
	| 'duplicateof'

const props = withDefaults(defineProps<{
	ticketId: number,
	initialRelatedTickets?: ITicket['related_tickets'],
	showNoRelationsNotice?: boolean,
	projectId: number,
	editEnabled: boolean,
	mode?: 'all' | 'subtickets' | 'relations',
}>(), {
	initialRelatedTickets: () => ({}),
	showNoRelationsNotice: false,
	mode: 'all',
})

const SELECTABLE_RELATION_KINDS: readonly RelationKind[] = [
	...RELATION_KINDS,
	'duplicateof',
]

const {createNewTicket} = useQuickAddTicket()
const updateTicket = useUpdateTicketMutation()
const projectList = useProjects()
const authStore = useAuthStore()
const {t, te} = useI18n({useScope: 'global'})

function tFallback(key: string, fallback: string) {
	return te(key) ? t(key) : fallback
}

type TicketRelation = {kind: RelationKind, ticket: ITicket}

const createRelation = useCreateTicketRelationMutation()
const deleteRelation = useDeleteTicketRelationMutation()
const isSaving = useDelayedLoading(() => createRelation.isPending.value || deleteRelation.isPending.value)

const isSubticketsMode = computed(() => props.mode === 'subtickets')
const isRelationsMode = computed(() => props.mode === 'relations')

const relatedTickets = computed(() => props.initialRelatedTickets ?? {})
const subtickets = computed(() => relatedTickets.value.subticket ?? [])

// The status of a related ticket is the kanban bucket it currently sits in
// (the same workflow the ticket detail's status control uses). Tickets without
// a bucket embed fall back to the plain To-do / Done pair.
// The work package type renders as bold colored uppercase text inline
// before the title, like the kanban cards; no chip, no pill.
const ticketTypeStyle = (label: NonNullable<ReturnType<typeof getTicketTypeLabel>>) => {
	const hex = label.hex_color ? `#${label.hex_color.replace(/^#/, '')}` : ''
	return hex ? {color: hex} : undefined
}

// Never show the type twice: when the type token renders, a legacy
// "[FEATURE] " style prefix in the title is dropped.
const displayTitle = (ticket: ITicket) => {
	const label = getTicketTypeLabel(ticket)
	return label ? stripTitleTypePrefix(ticket.title ?? '', label.title ?? '') : ticket.title
}

const statusBucket = (ticket: ITicket): Bucket | null => {
	const buckets = ticket.buckets ?? []
	if (buckets.length === 0) {
		return null
	}

	const project = projectList.projects[ticket.project_id ?? 0]
	const manualKanbanViews = (project?.views ?? []).filter(
		view => view.view_kind === PROJECT_VIEW_KINDS.KANBAN
			&& view.bucket_configuration_mode === 'manual',
	)
	if (manualKanbanViews.length === 1) {
		const match = buckets.find(bucket => bucket.project_view_id === manualKanbanViews[0].id)
		if (match) {
			return match
		}
	}

	return buckets[0]
}

const bucketStyle = (bucket: Bucket) => {
	const hex = bucket.hex_color ? `#${bucket.hex_color.replace(/^#/, '')}` : ''
	return hex
		? {backgroundColor: hex, color: 'var(--scheme-main)'}
		: undefined
}
const completedSubticketCount = computed(() => subtickets.value.filter(ticket => ticket.done === true).length)

function defaultRelationKind(): RelationKind {
	if (isSubticketsMode.value) {
		return 'subticket'
	}
	return authStore.settings.frontend_settings.default_ticket_relation_type as RelationKind
}

const newTicketRelation: TicketRelation = reactive({
	kind: defaultRelationKind(),
	ticket: createTicketDraft(),
})

const showNewRelationForm = ref(false)

const query = ref('')
const ticketQuery = useTickets(() => ({params: {q: query.value, sort_by: ['done']}}), {enabled: () => query.value !== ''})
const foundTickets = ticketQuery.tickets
function findTickets(value: string) { query.value = value }

const SUGGESTION_COUNT = 10
const suggestionsRequested = ref(false)
const suggestionQuery = useTickets(() => ({
	project: props.projectId,
	params: {
		sort_by: ['updated'],
		order_by: ['desc'],
		// One extra so dropping the current ticket still leaves a full list.
		per_page: SUGGESTION_COUNT + 1,
	},
}), {enabled: () => suggestionsRequested.value && query.value === ''})
const suggestedTickets = computed(() => suggestionQuery.tickets.value
	.filter(t => t.id !== props.ticketId)
	.slice(0, SUGGESTION_COUNT))
const isSearching = computed(() => query.value === ''
	? suggestionQuery.isFetching.value
	: ticketQuery.isFetching.value)

function sortTicketsForRelationSearch(tickets: ITicket[]) {
	return [...tickets].sort((a, b) => {
		if (a.done !== b.done) {
			return a.done ? 1 : -1
		}

		const aIsCurrentProject = a.project_id === props.projectId
		const bIsCurrentProject = b.project_id === props.projectId

		if (aIsCurrentProject === bIsCurrentProject) {
			return 0
		}

		return aIsCurrentProject ? -1 : 1
	})
}

const RELATION_ORDER: RelationKind[] = [
	'parentticket',
	'blocking',
	'blocked',
	'related',
	'precedes',
	'follows',
	'duplicateof',
	'duplicates',
	'copiedfrom',
	'copiedto',
]

function relationTitle(kind: RelationKind, count: number): string {
	return t(`ticket.relation.kinds.${kind}`, count)
}

const mappedRelatedTickets = computed<{kind: RelationKind, title: string, tickets: ITicket[]}[]>(() => {
	if (isSubticketsMode.value) {
		return [{
			kind: 'subticket',
			title: relationTitle('subticket', subtickets.value.length),
			tickets: subtickets.value,
		}]
	}

	// Subtickets are a relation kind, too: the Related Tickets tab shows them
	// alongside the other groups.
	const entries = Object.entries(relatedTickets.value)
		.filter(([, tickets]) => (tickets ?? []).length > 0)
		.map(([kind, tickets]) => ({
			kind: kind as RelationKind,
			title: relationTitle(kind as RelationKind, (tickets ?? []).length),
			tickets: tickets ?? [],
		}))

	if (!isRelationsMode.value) {
		return entries
	}

	const rank = (kind: RelationKind) => {
		const index = RELATION_ORDER.indexOf(kind)
		return index === -1 ? RELATION_ORDER.length : index
	}
	return [...entries].sort((a, b) => rank(a.kind) - rank(b.kind))
})

const showCreate = computed(() => isSubticketsMode.value
	? showNewRelationForm.value
	: mappedRelatedTickets.value.length === 0 || showNewRelationForm.value)
const showEmptyNotice = computed(() => {
	if (isSubticketsMode.value) {
		return subtickets.value.length === 0
	}
	return props.showNoRelationsNotice && mappedRelatedTickets.value.length === 0
})

const mappedFoundTickets = computed(() => query.value === ''
	? suggestedTickets.value
	: sortTicketsForRelationSearch(foundTickets.value.filter(t => t.id !== props.ticketId)))

const saved = ref(false)

function toggleNewRelationForm() {
	showNewRelationForm.value = !showNewRelationForm.value
	if (showNewRelationForm.value) {
		newTicketRelation.kind = defaultRelationKind()
	}
}

function hasValidDueDate(ticket: ITicket) {
	return Boolean(ticket.due_date) && +new Date(ticket.due_date ?? 0) > 0
}

function flashSaved() {
	saved.value = true
	setTimeout(() => {
		saved.value = false
	}, 2000)
}

async function addTicketRelation() {
	if (newTicketRelation.ticket.id === 0 && query.value !== '') {
		return createAndRelateTicket(query.value)
	}

	if (!newTicketRelation.ticket.id) {
		error({message: t('ticket.relation.ticketRequired')})
		return
	}

	const selectedTicketId = newTicketRelation.ticket.id
	const relationKind = newTicketRelation.kind
	try {
		await createRelation.mutateAsync({
			ticketId: props.ticketId,
			other_ticket_id: selectedTicketId,
			relation_kind: relationKind,
		})
	} catch {
		// The mutation's onError already surfaces cycle/duplicate/self errors as a toast.
		return
	}

	if (newTicketRelation.ticket.id === selectedTicketId && newTicketRelation.kind === relationKind) {
		newTicketRelation.ticket = createTicketDraft()
		newTicketRelation.kind = defaultRelationKind()
		showNewRelationForm.value = false
	}
	flashSaved()
}

const relationToDelete = ref<Partial<ITicketRelation>>()

function setRelationToDelete(relation: Partial<ITicketRelation>) {
	relationToDelete.value = relation
}

async function removeTicketRelation() {
	const relation = relationToDelete.value
	if (!relation || !relation.relation_kind || !relation.other_ticket_id) {
		relationToDelete.value = undefined
		return
	}
	try {
		const relationKind = relation.relation_kind
		await deleteRelation.mutateAsync({relationKind, ticket: props.ticketId, otherTicket: relation.other_ticket_id})
		flashSaved()
	} catch {
		// The mutation's onError already surfaced the failure.
	} finally {
		if (relationToDelete.value === relation) {
			relationToDelete.value = undefined
		}
	}
}

async function createAndRelateTicket(title: string) {
	let newTicket: ITicket
	try {
		newTicket = await createNewTicket({title, project_id: props.projectId})
	} catch {
		return
	}
	newTicketRelation.ticket = newTicket
	await addTicketRelation()
}

async function toggleTicketDone(ticket: ITicket) {
	if (!props.editEnabled) {
		return
	}

	try {
		await updateTicket.mutateAsync({...ticket, id: ticket.id!})
	} catch {
		return
	}

	if (ticket.done) {
		playPopSound()
	}

	success({message: t('ticket.detail.updateSuccess')})
}
</script>

<style lang="scss" scoped>
.ticket-relations-toolbar {
	display: flex;
	align-items: center;
	justify-content: space-between;
	gap: .5rem .75rem;
	padding-block-end: .5rem;
	border-block-end: 1px solid var(--border);
	margin-block-end: .25rem;
}

.ticket-relations__title-group {
	display: flex;
	flex-wrap: wrap;
	align-items: center;
	gap: .35rem .6rem;
	min-inline-size: 0;
}

.ticket-relations__heading {
	color: var(--text);
	font-size: var(--text-card-title);
	font-weight: 600;
	line-height: var(--leading-tight);
}

.subticket-progress {
	color: var(--text-muted);
	font-size: var(--text-meta);
	font-variant-numeric: tabular-nums;
	font-weight: 600;
}

.subticket-progress-bar {
	display: inline-flex;
	align-items: center;
	inline-size: 4rem;
	block-size: .25rem;
	overflow: hidden;
	border-radius: var(--radius-full);
	background-color: var(--grey-200);
}

.subticket-progress-bar__value {
	display: block;
	block-size: 100%;
	border-radius: inherit;
	background-color: var(--primary);
	transition: inline-size var(--transition-fast);
}

.ticket-relations__header-row {
	display: flex;
	align-items: flex-start;
	justify-content: space-between;
	gap: var(--space-3, .75rem);
	margin-block-end: var(--space-3, .75rem);
}

.ticket-relations__intro {
	flex: 1 1 auto;
	margin: 0;
	color: var(--text-muted);
	font-size: var(--text-meta);
	line-height: var(--leading-normal);
}

.ticket-relation-add {
	flex: 0 0 auto;
}

.add-ticket-relation-button {
	svg {
		transition: transform $transition;
	}

	&.is-active svg {
		transform: rotate(45deg);
	}
}

.ticket-relations > .add-ticket-relation-button {
	margin-block-start: -3rem;
}

.different-project {
	color: var(--text-secondary);
	font-size: .75rem;
	font-style: italic;
	min-inline-size: 0;
	overflow: hidden;
	text-overflow: ellipsis;
	white-space: nowrap;
}

// Kanban-card-style related ticket row: metadata line, inline type + title,
// then status / avatars / due date.
.related-ticket-meta {
	display: flex;
	align-items: center;
	gap: .375rem;
	min-inline-size: 0;

	.ticket-identifier {
		color: var(--text-muted);
		font-weight: 500;
		font-size: .75rem;
		font-variant-numeric: tabular-nums;
	}
}

.ticket .related-ticket-title-link {
	display: block;
	margin-block-start: .125rem;
	color: var(--text);
	font-size: 1rem;
	font-weight: 400;
	line-height: 1.3;
	// Undo the global balanced heading wrap and mid-word breaks: the title
	// fills the line before it wraps, like the kanban cards.
	text-wrap: initial;
	word-break: normal;
	overflow-wrap: break-word;

	&:hover {
		color: var(--grey-900);
	}

	&.is-strikethrough {
		text-decoration: line-through;
	}
}

.related-ticket-type {
	font-weight: 700;
	text-transform: uppercase;
	letter-spacing: .01em;
	margin-inline-end: .375rem;
}

.related-tickets {
	margin-block-start: .5rem;

	& + & {
		margin-block-start: 1rem;
	}
}

.related-tickets__header {
	display: flex;
	align-items: center;
	gap: .4rem;
	padding-block-end: .4rem;

	// OpenProject group headers: small, uppercase, muted label + count badge.
	.title {
		text-transform: uppercase;
		font-size: var(--text-meta-xs);
		letter-spacing: .03em;
	}
}

// Relation kinds render as cards: a tinted header row with the count badge,
// then one compact row per related ticket.
.related-tickets.relation-group-card {
	overflow: hidden;
	border: 1px solid var(--border-subtle);
	border-radius: var(--radius-md);
	background: var(--surface-primary);

	.related-tickets__header {
		padding: .55rem .75rem;
		border-block-end: 1px solid var(--border-subtle);
		background: var(--grey-100);
	}

	.ticket {
		padding: .55rem .75rem;
	}
}

.related-tickets__count {
	padding-inline: .4rem;
	border-radius: var(--radius-full);
	background-color: var(--grey-200);
	color: var(--text-muted);
	font-size: var(--text-meta-xs);
	font-weight: 600;
	line-height: 1.5;
}

.title {
	color: var(--text-muted);
	font-size: var(--text-meta);
	font-weight: 600;
	letter-spacing: .01em;
	margin: 0;
}

.tickets {
	padding: 0;
}

.ticket {
	display: flex;
	align-items: flex-start;
	justify-content: space-between;
	gap: .25rem .5rem;
	padding: .5rem .25rem;
	border-block-end: 1px solid var(--border);
	transition: background-color $transition;
	position: relative;

	// The status sits in the item's top-right corner, outside the text flow.
	&:has(.status-tag) {
		padding-inline-end: 5.5rem;
	}

	&:last-child {
		border-block-end: 0;
	}

	&:hover {
		background-color: var(--grey-100);
	}

	a {
		transition: color ease $transition-duration;
	}
}

.status-tag {
	position: absolute;
	inset-block-start: .5rem;
	inset-inline-end: .375rem;
	display: inline-flex;
	align-items: center;
	gap: var(--space-1, .25rem);
	padding: .125rem .375rem;
	border: 1px solid var(--border-subtle);
	border-radius: var(--radius-sm);
	background: var(--grey-200);
	color: var(--scheme-main);
	font-size: .75rem;
	line-height: 1.2;
	white-space: nowrap;
	text-decoration: none;

	svg {
		inline-size: .75rem;
		block-size: .75rem;
	}

	&:hover,
	&:focus-visible {
		filter: brightness(.95);
		text-decoration: none;
	}
}

.ticket-main {
	min-inline-size: 0;
	flex: 1 1 12rem;
}

.ticket-indicators {
	display: inline-flex;
	flex-wrap: wrap;
	align-items: center;
	gap: .375rem;
	margin-block-start: .25rem;
	color: var(--grey-500);
	font-size: var(--text-meta-xs);

	// Assignees: avatar with the display name right next to it.
	:deep(.user) {
		display: inline-flex;
		align-items: center;
		gap: .25rem;
	}

	:deep(.user .username) {
		color: var(--text-secondary);
		font-size: .75rem;
		line-height: 1.2;
		white-space: nowrap;
	}

	:deep(.priority-label) {
		inline-size: auto;
		white-space: nowrap;
	}
}

.subticket-due {
	display: inline-flex;
	align-items: center;
	gap: .25rem;
	white-space: nowrap;
}

.remove {
	position: absolute;
	inset-block-end: .35rem;
	inset-inline-end: .375rem;
	display: inline-flex;
	align-items: center;
	justify-content: center;
	padding: var(--space-1);
	border-radius: var(--radius-sm);
	text-align: center;
	color: var(--text-muted);
	opacity: 0;
	transition: opacity $transition, color $transition, background-color $transition;

	&:hover,
	&:focus-visible {
		color: var(--danger);
		background: var(--grey-100);
	}
}

.ticket:hover .remove,
.ticket:focus-within .remove {
	opacity: 1;
}

@media (hover: none) {
	.ticket .remove {
		opacity: 1;
	}
}

.none {
	color: var(--text-muted);
	font-size: var(--text-meta);
	font-style: italic;
	text-align: start;
}

:deep(.multiselect .search-results button) {
	padding: 0.5rem;
}

.ticket-relation-search-field {
	position: relative;

	:deep(.quick-add-magic-trigger-btn) {
		position: absolute;
		inset-block-start: .75rem;
		inset-inline-end: .75rem;
		z-index: 4;
	}
}

// FIXME: The height of the actual checkbox in the <FancyCheckbox/> component is too much resulting in a
//  weired positioning of the checkbox. Setting the height here is a workaround until we fix the styling
//  of the component.
.ticket-done-checkbox {
	padding: 0;
	block-size: 18px; // The exact height of the checkbox in the container
	margin-inline-end: .75rem;
}
</style>
