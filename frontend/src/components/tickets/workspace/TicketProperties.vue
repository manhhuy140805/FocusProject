<template>
	<section
		class="ticket-properties"
		:class="{'is-readonly': !canWrite}"
	>
		<dl
			v-if="canWrite || hasAnyProperty"
			class="property-list"
		>
			<TicketPropertyRow
				name="assignees"
				icon="users"
				:label="$t('ticket.attributes.assignees')"
				:is-set="isSet.assignees"
				:can-write="canWrite"
			>
				<EditAssignees
					v-if="canWrite"
					:ref="e => registerField('assignees', e)"
					:model-value="ticket.assignees ?? undefined"
					:project-id="ticket.project_id"
					:ticket-id="ticket.id ?? 0"
					@update:modelValue="assignees => updateTicket({assignees})"
				/>
				<AssigneeList
					v-else
					:assignees="ticket.assignees ?? []"
				/>
			</TicketPropertyRow>

			<!-- Labels double as the work package type and are managed through
				the type combobox in the header, so there is no separate row here. -->

			<!-- On the row because FormSelect's fragment root leaves PrioritySelect without an $el. -->
			<TicketPropertyRow
				:ref="e => registerField('priority', e)"
				name="priority"
				icon="exclamation-circle"
				:label="$t('ticket.attributes.priority')"
				:is-set="isSet.priority"
				:can-write="canWrite"
			>
				<PrioritySelect
					:model-value="ticket.priority ?? PRIORITIES.UNSET"
					:disabled="!canWrite"
					@update:modelValue="priority => savePatch({priority})"
				/>
			</TicketPropertyRow>

			<TicketPropertyRow
				name="percent-done"
				icon="percent"
				:label="$t('ticket.attributes.percentDone')"
				:is-set="isSet.percentDone"
				:can-write="canWrite"
			>
				<PercentDoneSelect
					:model-value="ticket.percent_done ?? 0"
					:disabled="!canWrite"
					@update:modelValue="percentDone => savePatch({percent_done: percentDone})"
				/>
			</TicketPropertyRow>

			<TicketPropertyRow
				name="due-date"
				icon="calendar"
				:label="$t('ticket.detail.properties.dueDate')"
				:is-set="isSet.dueDate"
				:can-write="canWrite"
				:remove-label="$t('ticket.detail.removeDueDate')"
				@remove="updateTicket({due_date: ''}); save()"
			>
				<Datepicker
					:ref="e => registerField('dueDate', e)"
					v-model="dueDateInput"
					aria-labelledby="ticket-property-due-date-label"
					:choose-date-label="$t('ticket.detail.chooseDueDate')"
					:empty-label="$t('misc.notSet')"
					:title="$t('ticket.detail.properties.dueDate')"
					:disabled="ticketBusy || !canWrite"
					@closeOnChange="save()"
				/>
			</TicketPropertyRow>

			<TicketPropertyRow
				name="start-date"
				icon="play"
				:label="$t('ticket.detail.properties.startDate')"
				:is-set="isSet.startDate"
				:can-write="canWrite"
				:remove-label="$t('ticket.detail.removeStartDate')"
				@remove="updateTicket({start_date: ''}); save()"
			>
				<Datepicker
					:ref="e => registerField('startDate', e)"
					v-model="startDateInput"
					aria-labelledby="ticket-property-start-date-label"
					:choose-date-label="$t('ticket.detail.chooseStartDate')"
					:empty-label="$t('misc.notSet')"
					:title="$t('ticket.detail.properties.startDate')"
					:disabled="ticketBusy || !canWrite"
					@closeOnChange="save()"
				/>
			</TicketPropertyRow>

			<TicketPropertyRow
				name="end-date"
				icon="stop"
				:label="$t('ticket.detail.properties.endDate')"
				:is-set="isSet.endDate"
				:can-write="canWrite"
				:remove-label="$t('ticket.detail.removeEndDate')"
				@remove="updateTicket({end_date: ''}); save()"
			>
				<Datepicker
					v-model="endDateInput"
					aria-labelledby="ticket-property-end-date-label"
					:choose-date-label="$t('ticket.detail.chooseEndDate')"
					:empty-label="$t('misc.notSet')"
					:title="$t('ticket.detail.properties.endDate')"
					:disabled="ticketBusy || !canWrite"
					@closeOnChange="save()"
				/>
			</TicketPropertyRow>

			<TicketPropertyRow
				name="reminders"
				:icon="['far', 'clock']"
				:label="$t('ticket.attributes.reminders')"
				:is-set="isSet.reminders"
				:can-write="canWrite"
			>
				<Reminders
					:ref="e => registerField('reminders', e)"
					:model-value="ticket.reminders ?? undefined"
					:default-relative-to="remindersDefaultRelativeTo"
					:disabled="!canWrite"
					@update:modelValue="reminders => savePatch({reminders})"
				/>
			</TicketPropertyRow>

			<TicketPropertyRow
				name="repeat"
				icon="history"
				:label="$t('ticket.attributes.repeat')"
				:is-set="isSet.repeatAfter"
				:can-write="canWrite"
				:remove-label="$t('ticket.detail.removeRepeat')"
				:class="{'is-expanded': repeatEditorOpen}"
				@remove="removeRepeat"
			>
				<BaseButton
					id="ticket-property-repeat-value"
					aria-labelledby="ticket-property-repeat-label ticket-property-repeat-value"
					class="property-value-button"
					:class="{'property-empty': !isSet.repeatAfter}"
					:disabled="!canWrite"
					:aria-expanded="canWrite ? repeatEditorOpen : undefined"
					@click="repeatEditorOpen = !repeatEditorOpen"
				>
					{{ repeatSummary }}
					<Icon
						v-if="canWrite"
						icon="chevron-down"
						class="chevron"
					/>
				</BaseButton>
				<template #editor>
					<div
						v-if="repeatEditorOpen && canWrite"
						class="property-editor"
					>
						<RepeatAfter
							:model-value="ticket"
							@update:modelValue="newTicket => emit('save', newTicket)"
						/>
					</div>
				</template>
			</TicketPropertyRow>

			<TicketPropertyRow
				name="color"
				icon="fill-drip"
				:label="$t('ticket.attributes.color')"
				:is-set="isSet.color"
				:can-write="canWrite"
				:remove-label="$t('ticket.detail.removeColor')"
				@remove="applyColor('')"
			>
				<ColorPicker
					v-if="canWrite"
					:ref="e => registerField('color', e)"
					:model-value="color"
					:resettable="false"
					@update:modelValue="applyColor"
				/>
				<ColorBubble
					v-else
					:color="color"
				/>
			</TicketPropertyRow>
		</dl>

		<div
			v-if="canWrite && !authStore.isLinkShareAuth"
			class="property-actions d-print-none"
		>
			<Subscription
				entity="ticket"
				:entity-id="ticket.id ?? 0"
				:model-value="ticket.subscription ?? null"
				@toggle="subscribed => emit('toggleSubscription', subscribed)"
			/>
		</div>

		<!-- Move Ticket -->
		<div
			v-if="canWrite && sections.moveProject"
			class="content details property-move-project"
		>
			<h2 class="ticket-section-title">
				<span class="icon is-grey">
					<Icon icon="list" />
				</span>
				{{ $t('ticket.detail.move') }}
			</h2>
			<div class="field has-addons">
				<div class="control is-expanded">
					<ProjectSearch
						:ref="e => registerField('moveProject', e)"
						:filter="project => project.id !== ticket.project_id"
						@update:modelValue="project => emit('changeProject', project)"
					/>
				</div>
			</div>
		</div>

		<CreatedUpdated :ticket="ticket" />
		<slot name="time-tracking" />
	</section>
</template>

<script lang="ts">
import type {Ticket as TicketModel} from '@/client/generated'
import {parseDateOrNull as parsePropertyDate} from '@/helpers/parseDateOrNull'

export type TicketPropertyField =
	| 'assignees'
	| 'color'
	| 'dueDate'
	| 'labels'
	| 'moveProject'
	| 'priority'
	| 'reminders'
	| 'startDate'

// If no end date is being set, but a start date and due date, use the due date
// as the end date. Kept beside the date properties so the rule has one owner.
export function withAutoEndDate(ticket: TicketModel): TicketModel {
	if (
		!parsePropertyDate(ticket.end_date) &&
		Boolean(parsePropertyDate(ticket.start_date)) &&
		Boolean(parsePropertyDate(ticket.due_date))
	) {
		return {
			...ticket,
			end_date: ticket.due_date,
		}
	}

	return ticket
}
</script>

<script setup lang="ts">
import {computed, nextTick, reactive, ref, watch, type ComponentPublicInstance} from 'vue'
import {useI18n} from 'vue-i18n'

import type {Ticket as ITicket} from '@/client/generated'
import type {ProjectResponse} from '@/client/queries/projects'

import {PRIORITIES} from '@/constants/priorities'
import {TICKET_REPEAT_MODES} from '@/types/IRepeatMode'
import {REMINDER_PERIOD_RELATIVE_TO_TYPES} from '@/types/IReminderPeriodRelativeTo'
import {getHexColor, parseRepeatAfter} from '@/helpers/ticket'
import {parseDateOrNull} from '@/helpers/parseDateOrNull'
import {scrollIntoView} from '@/helpers/scrollIntoView'
import {useAuthStore} from '@/stores/auth'

import BaseButton from '@/components/base/BaseButton.vue'
import AssigneeList from '@/components/tickets/partials/AssigneeList.vue'
import ColorBubble from '@/components/misc/ColorBubble.vue'
import ColorPicker from '@/components/input/ColorPicker.vue'
import CreatedUpdated from '@/components/tickets/partials/CreatedUpdated.vue'
import Datepicker from '@/components/input/Datepicker.vue'
import EditAssignees from '@/components/tickets/partials/EditAssignees.vue'
import PercentDoneSelect from '@/components/tickets/partials/PercentDoneSelect.vue'
import PrioritySelect from '@/components/tickets/partials/PrioritySelect.vue'
import ProjectSearch from '@/components/tickets/partials/ProjectSearch.vue'
import Reminders from '@/components/tickets/partials/Reminders.vue'
import RepeatAfter from '@/components/tickets/partials/RepeatAfter.vue'
import Subscription from '@/components/misc/Subscription.vue'
import TicketPropertyRow from '@/components/tickets/partials/TicketPropertyRow.vue'

interface DatepickerInstance extends ComponentPublicInstance {
	open: () => void,
}

const props = defineProps<{
	modelValue: ITicket,
	canWrite: boolean,
	ticketBusy: boolean,
	sections: {
		moveProject: boolean,
		timeTracking: boolean,
	},
	color: string,
}>()

const emit = defineEmits<{
	'update:modelValue': [ticket: ITicket],
	'update:color': [color: string],
	'save': [ticket?: ITicket],
	removeRepeat: [],
	changeProject: [project: ProjectResponse | null],
	toggleSubscription: [subscribed: boolean],
	fieldRef: [name: TicketPropertyField, target: Element | ComponentPublicInstance | null],
}>()

const {t} = useI18n({useScope: 'global'})
const authStore = useAuthStore()

const ticket = computed(() => props.modelValue)

const isSet = computed(() => ({
	assignees: (ticket.value.assignees?.length ?? 0) > 0,
	priority: ticket.value.priority !== PRIORITIES.UNSET,
	percentDone: (ticket.value.percent_done ?? 0) > 0,
	dueDate: Boolean(parseDateOrNull(ticket.value.due_date)),
	startDate: Boolean(parseDateOrNull(ticket.value.start_date)),
	endDate: Boolean(parseDateOrNull(ticket.value.end_date)),
	reminders: (ticket.value.reminders?.length ?? 0) > 0,
	repeatAfter: (ticket.value.repeat_after ?? 0) > 0
		|| ticket.value.repeat_mode !== TICKET_REPEAT_MODES.REPEAT_MODE_DEFAULT,
	color: Boolean(getHexColor(props.color)),
}))

const hasAnyProperty = computed(() => Object.values(isSet.value).some(Boolean))

const remindersDefaultRelativeTo = computed(() => {
	if (parseDateOrNull(ticket.value.due_date)) {
		return REMINDER_PERIOD_RELATIVE_TO_TYPES.DUEDATE
	}
	if (parseDateOrNull(ticket.value.start_date)) {
		return REMINDER_PERIOD_RELATIVE_TO_TYPES.STARTDATE
	}
	if (parseDateOrNull(ticket.value.end_date)) {
		return REMINDER_PERIOD_RELATIVE_TO_TYPES.ENDDATE
	}
	return null
})

const repeatEditorOpen = ref(false)
watch(() => ticket.value.id, () => {
	repeatEditorOpen.value = false
})
const repeatSummary = computed(() => {
	if (!isSet.value.repeatAfter) {
		return t('misc.notSet')
	}
	if (ticket.value.repeat_mode === TICKET_REPEAT_MODES.REPEAT_MODE_MONTH) {
		return t('ticket.repeat.monthly')
	}
	const fromCurrentDate = ticket.value.repeat_mode === TICKET_REPEAT_MODES.REPEAT_MODE_FROM_CURRENT_DATE
	const {amount, type} = parseRepeatAfter(ticket.value.repeat_after ?? 0)
	if (amount === 0) {
		return t('ticket.repeat.fromCurrentDate')
	}
	const interval = t(`ticket.repeat.summary.${type}`, {count: amount}, amount)
	return fromCurrentDate
		? t('ticket.repeat.summary.fromCurrentDate', {interval})
		: interval
})

function updateTicket(patch: Partial<ITicket>) {
	emit('update:modelValue', {
		...ticket.value,
		...patch,
	})
}

function save(ticket?: ITicket) {
	emit('save', ticket)
}

function savePatch(patch: Partial<ITicket>) {
	updateTicket(patch)
	save()
}

function removeRepeat() {
	repeatEditorOpen.value = false
	emit('removeRepeat')
}

function setColor(color: string) {
	emit('update:color', color)
}

// The ticket color lives in its own value (see TicketDetailView), so persist it right away.
function applyColor(color: string) {
	setColor(color)
	save()
}

function dateInput(field: 'due_date' | 'start_date' | 'end_date') {
	return computed({
		get: () => parseDateOrNull(ticket.value[field]),
		set: (date: Date | string | null) => {
			updateTicket({[field]: parseDateOrNull(date)?.toISOString() ?? ''})
		},
	})
}

const dueDateInput = dateInput('due_date')
const startDateInput = dateInput('start_date')
const endDateInput = dateInput('end_date')

const fieldElements = reactive<Record<TicketPropertyField, HTMLElement | null>>({
	assignees: null,
	color: null,
	dueDate: null,
	labels: null,
	moveProject: null,
	priority: null,
	reminders: null,
	startDate: null,
})

const datepicker = ref<DatepickerInstance | null>(null)

function registerField(name: TicketPropertyField, e: Element | ComponentPublicInstance | null) {
	const element = e instanceof Element ? e : e?.$el
	fieldElements[name] = element instanceof HTMLElement ? element : null
	if (name === 'dueDate' && e !== null && !(e instanceof Element)) {
		datepicker.value = e as DatepickerInstance
	}
	emit('fieldRef', name, e)
}

const FOCUSABLE = 'input, select, textarea, button, [tabindex]:not([tabindex="-1"])'

function focusField(name: TicketPropertyField) {
	nextTick(() => {
		const picker = name === 'dueDate' ? datepicker.value : null
		const el: HTMLElement | null = picker?.$el instanceof HTMLElement ? picker.$el : fieldElements[name]

		if (!el) {
			return
		}

		// Multiselect's tabindex=-1 root forwards focus to its search input.
		const focusable = el.matches(`[tabindex], ${FOCUSABLE}`) ? el : el.querySelector<HTMLElement>(FOCUSABLE)
		focusable?.focus()

		// Finish scrolling before the datepicker sheet locks the page.
		scrollIntoView(el, picker ? 'instant' : 'smooth')

		picker?.open()
	})
}

defineExpose({focusField})
</script>

<style lang="scss" scoped>
.ticket-properties {
	container: ticket-properties / inline-size;
	display: flex;
	flex-direction: column;
	gap: .75rem;
	min-inline-size: 0;
	margin-block-end: 1rem;
}

.property-list {
	margin: 0;
	padding-inline: .75rem;
	border: 1px solid var(--border-subtle);
	border-radius: $radius;
	background: var(--surface-primary);
	font-size: .9375rem;
}

.property-empty,
.property:not(.is-set) > :deep(dd select) {
	color: var(--grey-600);
	font-style: italic;
}

.property-value-button {
	display: inline-flex;
	align-items: center;
	gap: .375rem;
	flex: 1;
	min-block-size: 2rem;
	border-radius: $radius;
	text-align: start;
	color: var(--text);
	transition: background-color $transition;

	.chevron {
		inline-size: .625rem;
		color: var(--grey-400);
		transition: transform 200ms ease;
	}

	&:not(:disabled):hover {
		background: var(--surface-elevated);
	}

	.is-expanded & .chevron {
		transform: rotate(180deg);
	}
}

.property-editor {
	grid-column: 1 / -1;
	padding: .25rem 0 .25rem .5rem;
	border-inline-start: 2px solid var(--grey-200);
	margin-block-start: .25rem;

	// Bulma addons don't shrink, which pushes the unit select out of the narrow column.
	:deep(.field.has-addons) {
		min-inline-size: 0;

		.control:first-child {
			flex: 1 1 auto;
			min-inline-size: 0;
		}
	}
}

.property-actions {
	display: flex;
	flex-wrap: wrap;
	gap: .5rem;
}

.property > dd {
	.multiselect {
		inline-size: 100%;
		min-inline-size: 0;

		:deep(input) {
			flex: 1 1 5rem;
			min-inline-size: 5rem;
			inline-size: auto;
			text-overflow: ellipsis;
		}

		:deep(.tag) {
			max-inline-size: 100%;

			> span {
				min-inline-size: 0;
				overflow: hidden;
				text-overflow: ellipsis;
			}
		}

		:deep(.input-wrapper:not(:focus-within)) {
			// Beats Multiselect's !important hover border.
			border-color: transparent !important;

			&:not(:hover) {
				background: transparent;
			}
		}
	}

	.user-is-tabbing & .multiselect :deep(.input-wrapper:focus-within) {
		@include focus-ring;

		.input {
			box-shadow: none;
		}
	}

	.datepicker {
		flex: 1;
		min-inline-size: 0;

		:deep(.show) {
			color: var(--text);
			transition: background-color $transition;
			border-radius: $radius;
			display: block;
			inline-size: 100%;
			min-block-size: 2rem;
			text-align: start;

			i {
				color: var(--grey-600);
			}

			&:hover:not(:disabled) {
				background: var(--surface-elevated);
			}
		}
	}

	// The selects' border, so keyboard focus looks the same without moving the text.
	.datepicker :deep(.show),
	.reminders :deep(.simple-button:not(.option-button)),
	.property-value-button {
		border: 1px solid transparent;
		padding: calc(.25rem - 1px) calc(.5rem - 1px);

		&:not(:disabled):focus-visible {
			border-color: var(--primary);
			background: var(--surface-elevated);
		}
	}

	.reminders {
		inline-size: 100%;

		:deep(.reminder-input:last-child) {
			margin-block-end: 0;
		}
	}

	.color-picker-container {
		justify-content: flex-start;
		min-block-size: 2rem;
		margin-block: .1rem;
		padding-inline-start: .5rem;

		:deep(.picker:has(:focus-visible)) {
			border-color: var(--primary);
			@include focus-ring;
		}
	}

	.color-bubble {
		inline-size: 1.25rem;
		block-size: 1.25rem;
		margin: calc(.375rem + .1rem) .5rem;
	}
}

.property-assignees > dd {
	// 1px border + .25rem padding + 1.375rem avatar = the other rows' 2rem controls.
	.edit-assignees {
		:deep(.input-wrapper) {
			gap: .25rem;
			margin-block: .1rem;
			padding: .25rem .5rem;
		}

		:deep(input) {
			block-size: 1.375rem;
			padding: 0;
		}
	}

	// The placeholder alone keeps the other rows' text inset.
	.edit-assignees.has-assignees :deep(.input-wrapper) {
		padding-inline-start: .25rem;
	}

	// Read-only list, without the Multiselect wrapper.
	> .assignees-list {
		min-block-size: 2rem;
		margin-block: .1rem;
		// The editable field's border + padding.
		padding-inline: calc(.25rem + 1px);
		align-items: center;
	}
}

.property-assignees > :deep(dd .assignees-list) {
	flex-wrap: wrap;
	gap: .25rem;
	transition: margin-inline-start $transition;

	// Otherwise the wrapper's gap still pushes the input away.
	&:empty {
		display: none;
	}

	.assignee {
		// The ticket view's `*` opacity transition overrides AssigneeList's.
		transition: margin-inline-start $transition;

		&:not(:first-child) {
			margin-inline-start: 0;
		}
	}

	.avatar-wrapper {
		margin-inline-end: 0;
	}

	.avatar {
		inline-size: 1.375rem;
		block-size: 1.375rem;
	}

	.remove-assignee {
		inset-block-start: -.25rem;
		inset-inline: auto -.25rem;
		inline-size: .75rem;
		block-size: .75rem;
		padding: 0;
		font-size: .5rem;
		box-shadow: var(--shadow-sm);
	}

	.user {
		margin: 0;
	}

	.username {
		display: none;
	}

	// A single assignee reads better with the name visible; several assignees
	// stay avatar-only so the row keeps its compact avatar-stack look.
	// Weighted like the other property values so the name never blends into
	// the multiselect placeholder next to it.
	.assignee:first-child:nth-last-child(1) .username {
		display: inline;
		font-size: .875rem;
		font-weight: 600;
		color: var(--text-primary);
		// Breathing room between the name and the "assign another" input.
		margin-inline-end: .375rem;
	}
}

@media (hover: hover) {
	// The list's margin offsets the avatars', so a wrapped line doesn't start outside the field.
	.property-assignees:not(:hover, :focus-within) > :deep(dd .assignees-list) {
		margin-inline-start: calc(.4375rem + .25rem);

		.assignee {
			margin-inline-start: calc(-.4375rem - .25rem);
		}
	}
}

:deep(.created) {
	margin-block-start: .25rem;
	font-size: .8125rem;
	color: var(--grey-500);
	text-align: start;
}

@media print {
	.property:not(.is-set),
	.chevron,
	:deep(.multiselect input),
	:deep(.remove-assignee),
	:deep(.tag .delete),
	:deep(.reminders .remove),
	:deep(.reminders > :not(.reminder-input)) {
		display: none;
	}
}
</style>
