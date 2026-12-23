<template>
	<div
		class="ticket-property-chips"
		:class="{'is-readonly': !canWrite}"
	>
		<!-- Status lives in the prominent status control under the title; the
			breadcrumb already shows the current kanban bucket. -->

		<component
			:is="canWrite ? BaseButton : 'span'"
			v-if="isSet.priority || canWrite"
			class="ticket-property-chip ticket-property-chip--priority"
			:class="{'is-set': isSet.priority}"
			:disabled="canWrite ? undefined : false"
			@click="activate('priority')"
		>
			<PriorityLabel
				v-if="isSet.priority"
				:priority="ticket.priority ?? 0"
				:done="ticket.done"
			/>
			<span
				v-else-if="canWrite"
				class="ticket-property-chip__label"
			>{{ $t('ticket.attributes.priority') }}</span>
		</component>

		<component
			:is="canWrite ? BaseButton : 'span'"
			v-if="isSet.assignees || canWrite"
			class="ticket-property-chip ticket-property-chip--assignees"
			:class="{'is-set': isSet.assignees}"
			:disabled="canWrite ? undefined : false"
			@click="activate('assignees')"
		>
			<AssigneeList
				v-if="isSet.assignees"
				:assignees="ticket.assignees ?? []"
				:avatar-size="20"
				inline
			/>
			<span
				v-else-if="canWrite"
				class="ticket-property-chip__label"
			>{{ $t('ticket.attributes.assignees') }}</span>
		</component>

		<component
			:is="canWrite ? BaseButton : 'span'"
			v-if="isSet.dueDate || canWrite"
			class="ticket-property-chip ticket-property-chip--due-date"
			:class="{'is-set': isSet.dueDate}"
			:disabled="canWrite ? undefined : false"
			@click="activate('dueDate')"
		>
			<template v-if="isSet.dueDate">
				<Icon icon="calendar" />
				{{ formatDisplayDate(ticket.due_date) }}
			</template>
			<template v-else>
				<span class="ticket-property-chip__label">{{ $t('ticket.detail.properties.dueDate') }}</span>
			</template>
		</component>

		<component
			:is="canWrite ? BaseButton : 'span'"
			v-if="isSet.startDate || canWrite"
			class="ticket-property-chip ticket-property-chip--start-date"
			:class="{'is-set': isSet.startDate}"
			:disabled="canWrite ? undefined : false"
			@click="activate('startDate')"
		>
			<template v-if="isSet.startDate">
				<Icon icon="play" />
				{{ formatDisplayDate(ticket.start_date) }}
			</template>
			<template v-else>
				<span class="ticket-property-chip__label">{{ $t('ticket.detail.properties.startDate') }}</span>
			</template>
		</component>
	</div>
</template>

<script lang="ts" setup>
import {computed} from 'vue'

import type {Ticket as ITicket} from '@/client/generated'

import {PRIORITIES} from '@/constants/priorities'
import {parseDateOrNull} from '@/helpers/parseDateOrNull'
import {formatDisplayDate} from '@/helpers/time/formatDate'

import BaseButton from '@/components/base/BaseButton.vue'
import AssigneeList from '@/components/tickets/partials/AssigneeList.vue'
import PriorityLabel from '@/components/tickets/partials/PriorityLabel.vue'

export type TicketChipField = 'assignees' | 'dueDate' | 'priority' | 'startDate'

const props = defineProps<{
	ticket: ITicket,
	canWrite: boolean,
}>()

const emit = defineEmits<{
	activate: [field: TicketChipField],
}>()

const isSet = computed(() => ({
	priority: (props.ticket.priority ?? PRIORITIES.UNSET) !== PRIORITIES.UNSET,
	assignees: (props.ticket.assignees?.length ?? 0) > 0,
	dueDate: Boolean(parseDateOrNull(props.ticket.due_date)),
	startDate: Boolean(parseDateOrNull(props.ticket.start_date)),
}))

function activate(field: TicketChipField) {
	if (!props.canWrite) {
		return
	}

	emit('activate', field)
}
</script>

<style lang="scss" scoped>
.ticket-property-chips {
	display: flex;
	flex-wrap: wrap;
	align-items: center;
	gap: var(--space-2, .5rem);
	min-inline-size: 0;
}

.ticket-property-chip {
	display: inline-flex;
	align-items: center;
	gap: var(--space-1, .25rem);
	min-block-size: 1.75rem;
	padding-inline: var(--space-2, .5rem);
	border: 1px solid var(--border-subtle);
	border-radius: $radius;
	background: var(--surface-primary);
	color: var(--text-secondary);
	font-size: .8125rem;
	white-space: nowrap;

	&:not(.is-set) {
		color: var(--text-muted);
	}

	&__label {
		color: inherit;
	}

	&--state {
		padding-inline: 0;
		border-color: transparent;
		background: transparent;
	}
}

.is-readonly .ticket-property-chip {
	border-color: transparent;
	background: transparent;
	padding-inline: 0;
}

button.ticket-property-chip {
	cursor: pointer;
	transition: border-color $transition, background-color $transition, color $transition;

	&:hover,
	&:focus-visible {
		border-color: var(--grey-300);
		background: var(--surface-elevated);
		color: var(--text-primary);
	}
}
</style>
