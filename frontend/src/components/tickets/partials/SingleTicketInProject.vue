<template>
	<div
		:data-ticket-id="ticket.id"
		class="single-ticket-wrapper"
	>
		<div
			ref="ticketRoot"
			:class="{'is-loading': isLoading}"
			class="ticket loader-container single-ticket"
			tabindex="-1"
			:data-is-overdue="isOverdue || undefined"
			@click="openTicketDetail"
			@keyup.enter="openTicketDetail"
		>
			<span
				v-tooltip="!canMarkAsDone ? $t('ticket.readOnlyCheckbox') : ''"
				class="ticket-checkbox is-inline-flex is-align-items-center"
			>
				<FancyCheckbox
					:model-value="ticket.done ?? false"
					:disabled="isArchived || disabled || !canMarkAsDone"
					:aria-label="$t('ticket.detail.markAsDone', {ticket: ticket.title})"
					@update:modelValue="markAsDone"
					@click.stop
				/>
			</span>

			<ColorBubble
				v-if="!showProjectSeparately && projectColor !== '' && currentProject?.id !== ticket.project_id"
				:color="projectColor"
				class="mie-1"
			/>

			<div
				:class="{ 'done': ticket.done, 'show-project': showProject && project}"
				class="tickettext"
			>
				<span class="ticket-primary">
					<span
						v-if="ticket.identifier || ticket.index"
						class="ticket-identifier"
						:title="getTicketIdentifier(ticket)"
					>
						{{ getTicketIdentifier(ticket) }}
					</span>

					<RouterLink
						v-if="showProject && typeof project !== 'undefined'"
						v-tooltip="$t('ticket.detail.belongsToProject', {project: project.title})"
						:to="{ name: 'project.index', params: { projectId: ticket.project_id } }"
						class="ticket-project ticket-project-badge"
						@click.stop
					>
						<ColorBubble
							v-if="projectColor !== ''"
							:color="projectColor"
						/>
						{{ project.title }}
					</RouterLink>

					<ColorBubble
						v-if="ticket.hex_color !== ''"
						:color="getHexColor(ticket.hex_color)"
						class="mie-1"
					/>

					<PriorityLabel
						v-if="showPriority"
						:priority="ticket.priority ?? 0"
						:done="ticket.done"
						class="pis-2 mie-1"
					/>

					<Labels
						v-if="showLabels && (ticket.labels?.length ?? 0) > 0"
						class="labels mie-1"
						:labels="ticket.labels ?? []"
						:max="3"
					/>

					<TicketGlanceTooltip :ticket="ticket">
						<RouterLink
							ref="ticketLinkRef"
							:to="ticketDetailRoute"
							class="ticket-link"
						>
							{{ ticket.title }}
						</RouterLink>
					</TicketGlanceTooltip>
				</span>

				<span class="ticket-meta">
					<span
						v-if="ticket.done"
						class="ticket-state-badge is-done"
					>
						<Icon
							icon="check-circle"
							aria-hidden="true"
						/>
						<span>{{ $t('ticket.attributes.done') }}</span>
					</span>

					<AssigneeList
						v-if="showAssignees && (ticket.assignees?.length ?? 0) > 0"
						:assignees="ticket.assignees ?? []"
						:avatar-size="25"
						:inline="true"
					/>

					<Popup
						v-if="showDueDate && ticket.due_date && +new Date(ticket.due_date) > 0"
						placement="bottom-start"
						:anchor="dueDateTriggerEl"
						sheet-on-mobile
						:sheet-title="$t('ticket.deferDueDate.title')"
					>
						<template #trigger="{toggle, isOpen}">
							<BaseButton
								ref="dueDateTrigger"
								v-tooltip="formatDateLong(ticket.due_date)"
								class="dueDate"
								@click.prevent.stop="toggle()"
							>
								<OverdueIndicator
									v-if="isOverdue"
									class="mie-1"
								/>
								<time
									:datetime="formatISO(ticket.due_date)"
									:aria-expanded="isOpen ? 'true' : 'false'"
								>
									{{ $t('ticket.detail.due', {at: dueDateFormatted}) }}
								</time>
							</BaseButton>
						</template>
						<template #content="{isOpen}">
							<DeferTicket
								v-if="isOpen"
								:model-value="ticket"
							/>
						</template>
					</Popup>

					<span class="ticket-icons">
						<span
							v-if="(ticket.attachments?.length ?? 0) > 0"
							class="project-ticket-icon"
							role="img"
							:aria-label="$t('ticket.attributes.attachment', (ticket.attachments?.length ?? 0))"
						>
							<Icon icon="paperclip" />
						</span>
						<span
							v-if="!isEditorContentEmpty((ticket.description ?? ''))"
							class="project-ticket-icon is-mirrored-rtl"
						>
							<Icon icon="align-left" />
						</span>
						<span
							v-if="isRepeating"
							class="project-ticket-icon"
						>
							<Icon icon="history" />
						</span>
						<CommentCount
							:ticket="ticket"
							class="project-ticket-icon"
						/>
					</span>

					<ChecklistSummary :ticket="ticket" />
				</span>
			</div>

			<ProgressBar
				v-if="(ticket.percent_done ?? 0) > 0"
				:value="(ticket.percent_done ?? 0) * 100"
				is-small
			/>

			<ColorBubble
				v-if="showProjectSeparately && projectColor !== '' && currentProject?.id !== ticket.project_id"
				:color="projectColor"
				class="mie-1"
			/>

			<RouterLink
				v-if="showProjectSeparately && project"
				v-tooltip="$t('ticket.detail.belongsToProject', {project: project.title})"
				:to="{ name: 'project.index', params: { projectId: ticket.project_id } }"
				class="ticket-project ticket-project-badge"
				@click.stop
			>
				{{ project.title }}
			</RouterLink>

			<BaseButton
				:class="{'is-favorite': ticket.is_favorite}"
				class="favorite"
				@click.stop="toggleFavorite"
			>
				<span class="is-sr-only">{{
					ticket.is_favorite ? $t('ticket.detail.actions.unfavorite') : $t('ticket.detail.actions.favorite')
				}}</span>
				<Icon
					v-if="ticket.is_favorite"
					icon="star"
				/>
				<Icon
					v-else
					:icon="['far', 'star']"
				/>
			</BaseButton>
			<slot />
		</div>
		<template v-if="expandsSubtickets && typeof ticket.related_tickets?.subticket !== 'undefined'">
			<template v-for="subticket in ticket.related_tickets.subticket">
				<template v-if="getTicketById(subticket.id)">
					<single-ticket-in-project
						:key="subticket.id"
						:the-ticket="getTicketById(subticket.id)!"
						:disabled="disabled"
						:can-mark-as-done="canMarkAsDone"
						:all-tickets="allTickets"
						class="subticket-nested"
					/>
				</template>
			</template>
		</template>
	</div>
</template>

<script lang="ts">
import type {InjectionKey} from 'vue'

// Subtickets form a DAG: without dedup, a ticket shared by several parents renders once per path.
const MAX_SUBTICKET_DEPTH = 5
const subticketTreeKey: InjectionKey<{expandedTicketIds: Set<number>, depth: number}> = Symbol('subticketTree')
</script>

<script setup lang="ts">
import {ref, watch, onMounted, onBeforeUnmount, computed, inject, provide} from 'vue'
import {useI18n} from 'vue-i18n'

import {getHexColor, getTicketIdentifier, ticketRoute} from '@/helpers/ticket'
import type {Ticket as ITicket} from '@/client/generated'

import PriorityLabel from '@/components/tickets/partials/PriorityLabel.vue'
import Labels from '@/components/tickets/partials/Labels.vue'
import TicketGlanceTooltip from '@/components/tickets/partials/TicketGlanceTooltip.vue'
import DeferTicket from '@/components/tickets/partials/DeferTicket.vue'
import OverdueIndicator from '@/components/tickets/partials/OverdueIndicator.vue'
import ChecklistSummary from '@/components/tickets/partials/ChecklistSummary.vue'
import CommentCount from '@/components/tickets/partials/CommentCount.vue'

import ProgressBar from '@/components/misc/ProgressBar.vue'
import BaseButton from '@/components/base/BaseButton.vue'
import FancyCheckbox from '@/components/input/FancyCheckbox.vue'
import ColorBubble from '@/components/misc/ColorBubble.vue'
import Popup from '@/components/misc/Popup.vue'


import {formatDisplayDate, formatISO, formatDateLong} from '@/helpers/time/formatDate'
import {success} from '@/message'

import {useProjects} from '@/composables/useProjects'
import {useCurrentProject} from '@/composables/useCurrentProject'
import {useUpdateTicketMutation, useFavoriteTicketMutation} from '@/client/queries/ticketMutations'
import AssigneeList from '@/components/tickets/partials/AssigneeList.vue'
import {useIntervalFn} from '@vueuse/core'
import {playPopSound} from '@/helpers/playPop'
import {isEditorContentEmpty} from '@/helpers/editorContentEmpty'
import {TICKET_REPEAT_MODES} from '@/types/IRepeatMode'
import {useGlobalNow} from '@/composables/useGlobalNow'
import {useDelayedLoading} from '@/composables/useDelayedLoading'

const props = withDefaults(defineProps<{
	theTicket: ITicket,
	isArchived?: boolean,
	showProject?: boolean,
	showPriority?: boolean,
	showDueDate?: boolean,
	showLabels?: boolean,
	showAssignees?: boolean,
	disabled?: boolean,
	canMarkAsDone?: boolean,
	allTickets?: ITicket[],
}>(), {
	isArchived: false,
	showProject: false,
	showPriority: true,
	showDueDate: true,
	showLabels: true,
	showAssignees: true,
	disabled: false,
	canMarkAsDone: true,
	allTickets: () => [],
})

const emit = defineEmits<{
	'ticketUpdated': [ticket: ITicket],
}>()

function getTicketById(ticketId: number | undefined): ITicket | undefined {
	if (typeof props.allTickets === 'undefined' || props.allTickets.length === 0) {
		return undefined
	}

	return props.allTickets.find(t => t.id === ticketId)
}

const {t} = useI18n({useScope: 'global'})

const ticket = computed(() => props.theTicket)

const parentTree = inject(subticketTreeKey, null)
const subticketTree = {
	expandedTicketIds: parentTree?.expandedTicketIds ?? new Set<number>(),
	depth: parentTree ? parentTree.depth + 1 : 0,
}
provide(subticketTreeKey, subticketTree)

// Claimed once at setup, which runs in depth-first render order, so re-renders keep the first occurrence expanded.
function claimSubticketExpansion(ticketId: number | undefined): boolean {
	if (ticketId === undefined || subticketTree.depth >= MAX_SUBTICKET_DEPTH || subticketTree.expandedTicketIds.has(ticketId)) {
		return false
	}
	subticketTree.expandedTicketIds.add(ticketId)
	onBeforeUnmount(() => subticketTree.expandedTicketIds.delete(ticketId))
	return true
}
// eslint-disable-next-line vue/no-setup-props-reactivity-loss -- claim is intentionally fixed per instance
const expandsSubtickets = claimSubticketExpansion(props.theTicket.id)

const isRepeating = computed(() => (ticket.value.repeat_after ?? 0) > 0
	|| ((ticket.value.repeat_after ?? 0) === 0
		&& ticket.value.repeat_mode === TICKET_REPEAT_MODES.REPEAT_MODE_MONTH))

const projectList = useProjects()
const updateTicket = useUpdateTicketMutation(true)
const favoriteTicket = useFavoriteTicketMutation()
const isLoading = useDelayedLoading(() => updateTicket.isPending.value || favoriteTicket.isPending.value)

const project = computed(() => projectList.projects[ticket.value.project_id ?? 0])
const projectColor = computed(() => project.value?.hex_color ?? '')

const showProjectSeparately = computed(() => !props.showProject
	&& currentProject.value?.id !== ticket.value.project_id
	&& project.value)

const {currentProject} = useCurrentProject()

const ticketDetailRoute = computed(() => ticketRoute(ticket.value))

function updateDueDate() {
	if (!ticket.value.due_date) {
		return
	}

	dueDateFormatted.value = formatDisplayDate(ticket.value.due_date)
}

const dueDateFormatted = ref('')
useIntervalFn(updateDueDate, 60_000, {
	immediateCallback: true,
})
onMounted(updateDueDate)

watch(() => ticket.value.due_date, updateDueDate)

const {now} = useGlobalNow()
const isOverdue = computed(() => (
	!ticket.value.done &&
	ticket.value.due_date !== null &&
	new Date(ticket.value.due_date ?? 0).getTime() > 0 &&
	new Date(ticket.value.due_date ?? 0).getTime() <= now.value.getTime()
))

let oldTicket: ITicket

async function markAsDone(checked: boolean, wasReverted: boolean = false) {
	if (!wasReverted) oldTicket = {...ticket.value}

	// Fire the request immediately and with the intended done value snapshotted, so a re-render or
	// teardown during the animation delay can neither drop the save nor make it send a stale state.
	const source = wasReverted && isRepeating.value ? oldTicket : ticket.value
	const updatePromise = updateTicket.mutateAsync({
		...source,
		id: source.id!,
		done: checked,
	}).catch(() => undefined)

	const finish = async () => {
		const newTicket = await updatePromise
		if (!newTicket) return

		updateDueDate()

		if (wasReverted) {
			return
		}

		if (checked) {
			playPopSound()
		}
		emit('ticketUpdated', newTicket)

		let message = t('ticket.doneSuccess')
		if (!ticket.value.done && !isRepeating.value) {
			message = t('ticket.undoneSuccess')
		}

		success({message}, [{
			title: t('ticket.undo'),
			callback: () => undoDone(checked),
		}])
	}

	if (checked) {
		setTimeout(finish, 300) // Delay only the follow-up to show the animation when marking a ticket as done
	} else {
		await finish() // Don't delay it when un-marking it as it doesn't have an animation the other way around
	}
}

function undoDone(checked: boolean) {
	markAsDone(!checked, true)
}

async function toggleFavorite() {
	const updated = await favoriteTicket.mutateAsync({...ticket.value, id: ticket.value.id!})
	emit('ticketUpdated', updated)
}

const ticketRoot = ref<HTMLElement | null>(null)
const dueDateTrigger = ref<InstanceType<typeof BaseButton> | null>(null)
const dueDateTriggerEl = computed<HTMLElement | null>(() => dueDateTrigger.value?.$el ?? null)
const ticketLinkRef = ref<InstanceType<typeof BaseButton> | null>(null)

function hasTextSelected() {
	const isTextSelected = window.getSelection()?.toString()
	return !(typeof isTextSelected === 'undefined' || isTextSelected === '' || isTextSelected === '\n')
}

function openTicketDetail(event: MouseEvent | KeyboardEvent) {
	if (event.target instanceof HTMLElement) {
		const isInteractiveElement = event.target.closest('a, button, label, input[type="checkbox"], .favorite, [role="button"]')
		if (isInteractiveElement || hasTextSelected()) {
			return
		}
	}

	ticketLinkRef.value?.$el.click()
}

defineExpose({
	focus: () => ticketRoot.value?.focus(),
	click: (e: MouseEvent | KeyboardEvent) => openTicketDetail(e),
})
</script>

<style lang="scss" scoped>
.ticket {
	display: flex;
	flex-wrap: wrap;
	align-items: center;
	gap: var(--space-2, .5rem);
	padding: var(--space-2, .5rem) var(--space-3, .75rem);
	position: relative;
	cursor: pointer;
	background-color: var(--surface-primary, var(--white));
	border: 1px solid var(--border-subtle, var(--grey-200));
	border-radius: var(--radius-md, #{$radius});
	transition:
		background-color $transition,
		border-color $transition,
		box-shadow $transition;

	&:hover {
		background-color: var(--surface-elevated, var(--grey-100));
		border-color: var(--grey-300);
	}

	&:has(*:focus-visible), &:focus, &:focus-visible {
		outline: none;
		border-color: var(--primary);
		box-shadow: 0 0 0 2px hsla(var(--primary-hsl), .5);

		a.ticket-link {
			box-shadow: none;
		}
	}

	.ticket-checkbox {
		flex: 0 0 auto;
	}

	.tickettext {
		display: flex;
		flex-direction: row;
		align-items: center;
		gap: var(--space-3, .75rem);
		flex: 1 1 auto;
		min-inline-size: 0;
		overflow: hidden;

		&.done .ticket-link {
			text-decoration: line-through;
			color: var(--text-muted);
		}

		@media screen and (max-width: $tablet) {
			flex-direction: column;
			align-items: flex-start;
			gap: 2px;
		}
	}

	.ticket-primary {
		display: flex;
		flex-wrap: nowrap;
		align-items: center;
		gap: .375rem;
		flex: 1 1 auto;
		min-inline-size: 0;
		line-height: var(--leading-normal, 1.5);

		@media screen and (max-width: $tablet) {
			flex-wrap: wrap;
			inline-size: 100%;
		}
	}

	.ticket-identifier {
		display: inline-flex;
		align-items: center;
		flex: 0 0 auto;
		padding: .0625rem .375rem;
		border-radius: var(--radius-sm, #{$radius});
		background-color: var(--surface-elevated, var(--grey-100));
		color: var(--text-muted);
		font-family: var(--font-mono, monospace);
		font-size: var(--text-meta-xs, .75rem);
		font-weight: 600;
		letter-spacing: .02em;
		line-height: 1.4;
	}

	.ticket-meta {
		display: flex;
		flex-wrap: nowrap;
		align-items: center;
		justify-content: flex-end;
		gap: var(--space-2, .5rem);
		flex: 0 1 auto;
		min-inline-size: 0;
		max-inline-size: 60%;
		overflow: hidden;
		font-size: var(--text-meta, .8125rem);
		color: var(--text-secondary);

		&:empty {
			display: none;
		}

		@media screen and (max-width: $tablet) {
			flex-wrap: wrap;
			justify-content: flex-start;
			max-inline-size: 100%;
			inline-size: 100%;
		}
	}

	.ticket-icons {
		display: inline-flex;
		align-items: center;
		gap: var(--space-1, .25rem);
		color: var(--text-muted);
	}

	.ticket-state-badge {
		display: inline-flex;
		align-items: center;
		gap: .25rem;
		flex: 0 0 auto;
		padding: .0625rem .375rem;
		border: 1px solid var(--border-subtle);
		border-radius: var(--radius-full, 9999px);
		background-color: var(--surface-elevated, var(--grey-100));
		color: var(--text-secondary);
		font-size: var(--text-meta-xs, .75rem);
		font-weight: 600;
		line-height: 1.4;
		white-space: nowrap;

		svg {
			inline-size: .75rem;
			block-size: .75rem;
		}

		&.is-done {
			border-color: color-mix(in srgb, var(--status-success) 35%, var(--border-subtle));
			background-color: color-mix(in srgb, var(--status-success) 14%, transparent);
			color: var(--success-text, var(--status-success));
		}
	}

	.dueDate {
		display: inline-flex;
		align-items: center;
		gap: .125rem;
		padding: .0625rem .25rem;
		margin: 0;
		border-radius: var(--radius-sm, #{$radius});
		color: var(--text-secondary);
		font-size: var(--text-meta, .8125rem);
		transition: background-color $transition, color $transition;

		&:hover {
			background-color: var(--surface-elevated, var(--grey-100));
			color: var(--text-primary);
		}

		time {
			white-space: nowrap;
		}

		&:focus-visible {
			box-shadow: none;

			time {
				box-shadow: 0 0 0 1px hsla(var(--primary-hsl), .5);
				border-radius: 3px;
			}
		}
	}

	&[data-is-overdue] .dueDate {
		color: var(--danger-text);
	}

	.ticket-project {
		inline-size: auto;
		color: var(--text-secondary);
		font-size: var(--text-meta, .8125rem);
		white-space: nowrap;
	}

	.ticket-project-badge {
		display: inline-flex;
		align-items: center;
		gap: var(--space-1, .25rem);
		flex: 0 0 auto;
		max-inline-size: 16rem;
		padding: .0625rem .375rem;
		border: 1px solid var(--border-subtle);
		border-radius: var(--radius-full, 9999px);
		background-color: var(--surface-elevated, var(--grey-100));
		color: var(--text-secondary);
		font-size: var(--text-meta-xs, .75rem);
		overflow: hidden;
		text-overflow: ellipsis;

		&:hover {
			color: var(--text-primary);
			border-color: var(--grey-300);
		}
	}

	.tickettext :deep(.color-bubble),
	.tickettext :deep(.avatar-wrapper),
	.tickettext :deep(.labels .tag) {
		vertical-align: middle;
	}

	.avatar {
		border-radius: 50%;
		vertical-align: bottom;
		margin-inline-start: 5px;
		block-size: 27px;
		inline-size: 27px;
	}

	.project-ticket-icon {
		display: inline-flex;
		align-items: center;
		color: var(--text-muted);
	}

	a {
		color: var(--text);
		transition: color ease $transition-duration;

		&:hover {
			color: var(--grey-900);
		}
	}

	.ticket-link {
		display: block;
		flex: 0 1 auto;
		min-inline-size: 0;
		max-inline-size: 100%;
		overflow: hidden;
		overflow-wrap: anywhere;
		text-overflow: ellipsis;
		white-space: nowrap;
		font-weight: 600;
		line-height: var(--leading-normal, 1.5);
	}

	.favorite {
		opacity: 1;
		display: inline-flex;
		align-items: center;
		justify-content: center;
		flex: 0 0 auto;
		text-align: center;
		inline-size: 27px;
		block-size: 27px;
		padding: 0;
		transition: opacity $transition, color $transition;
		border-radius: var(--radius-sm, #{$radius});
		color: var(--text-muted);

		&:hover {
			color: var(--warning);
			background-color: var(--surface-elevated);
		}

		&.is-favorite {
			opacity: 1;
			color: var(--warning);
		}
	}

	@media(hover: hover) and (pointer: fine) {
		& .favorite {
			opacity: 0;
		}

		&:hover .favorite {
			opacity: 1;
		}
	}

	.favorite:focus,
	.favorite:focus-visible {
		opacity: 1;
	}

	:deep(.fancy-checkbox) {
		block-size: 18px;
		padding-block-start: 0;
		padding-inline-end: .5rem;

		span {
			display: none;
		}

		// Extend the hit target to >=44x44 without affecting layout (WCAG 2.5.5).
		.base-checkbox__label {
			position: relative;

			&::before {
				content: '';
				position: absolute;
				inset-block-start: 50%;
				inset-inline-start: 50%;
				min-block-size: 44px;
				min-inline-size: 44px;
				block-size: 100%;
				inline-size: 100%;
				transform: translate(-50%, -50%);
			}
		}
	}

	&.loader-container.is-loading:after {
		inset-block-start: calc(50% - 1rem);
		inset-inline-start: calc(50% - 1rem);
		inline-size: 2rem;
		block-size: 2rem;
		border-inline-start-color: var(--grey-300);
		border-block-end-color: var(--grey-300);
	}
}

.subticket-nested {
	position: relative;
	margin-inline-start: 1.75rem;

	&::before {
		content: '';
		position: absolute;
		inset-block: .5rem;
		inset-inline-start: -.875rem;
		border-inline-start: 1px solid var(--border-subtle);
	}
}

:deep(.popup) {
	border-radius: var(--radius-lg, #{$radius});
	background-color: var(--surface-primary, var(--white));
	box-shadow: var(--shadow-lg);
	color: var(--text-primary, var(--text));

	&.is-open {
		padding: 1rem;
		border: 1px solid var(--border-subtle, var(--grey-200));
	}
}
</style>
