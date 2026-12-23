<template>
	<div
		class="ticket"
		:data-is-overdue="isOverdue() || undefined"
	>
		<span class="ticket__title-line">
			<span
				v-if="ticketCode"
				class="ticket-code"
			>{{ ticketCode }}</span>
			<span class="ticket__title-text">
				<!-- Show any parent tickets to make it clear this ticket is a sub ticket of something -->
				<span
					v-if="typeof ticket.related_tickets?.parentticket !== 'undefined'"
					class="parent-tickets"
				>
					<template v-for="(pt, i) in ticket.related_tickets.parentticket">
						{{ pt.title }}<template v-if="(i + 1) < (ticket.related_tickets.parentticket?.length ?? 0)">,&nbsp;</template>
					</template>
					&rsaquo;
				</span>
				{{ ticket.title }}
			</span>
		</span>

		<span class="ticket__meta-line">
			<span
				v-if="showProject && typeof project !== 'undefined'"
				v-tooltip="$t('ticket.detail.belongsToProject', {project: project.title})"
				class="ticket-project"
			>
				<ColorBubble
					v-if="ticket.hex_color !== ''"
					:color="getHexColor(ticket.hex_color)"
				/>
				{{ project.title }}
			</span>

			<PriorityLabel
				:priority="ticket.priority ?? 0"
				:done="ticket.done"
			/>

			<Labels
				v-if="(ticket.labels?.length ?? 0) > 0"
				class="labels"
				:labels="ticket.labels ?? []"
			/>

			<AssigneeList
				v-if="(ticket.assignees?.length ?? 0) > 0"
				:assignees="ticket.assignees ?? []"
				:avatar-size="20"
				:inline="true"
			/>

			<span
				v-if="dueDate"
				v-tooltip="formatDateLong(ticket.due_date)"
				class="dueDate"
			>
				<OverdueIndicator
					v-if="isOverdue()"
				/>
				<time
					:datetime="formatISO(ticket.due_date)"
				>
					{{ $t('ticket.detail.due', {at: formatDisplayDate(ticket.due_date)}) }}
				</time>
			</span>

			<span
				v-if="(ticket.attachments?.length ?? 0) > 0"
				class="project-ticket-icon"
				role="img"
				:aria-label="$t('ticket.attributes.attachment', (ticket.attachments?.length ?? 0))"
			>
				<Icon icon="paperclip" />
			</span>
			<span
				v-if="ticket.description"
				class="project-ticket-icon"
			>
				<Icon icon="align-left" />
			</span>
			<span
				v-if="(ticket.repeat_after ?? 0) > 0"
				class="project-ticket-icon"
			>
				<Icon icon="history" />
			</span>

			<ChecklistSummary :ticket="ticket" />

			<progress
				v-if="(ticket.percent_done ?? 0) > 0"
				class="progress is-small"
				:value="(ticket.percent_done ?? 0) * 100"
				max="100"
			>
				{{ (ticket.percent_done ?? 0) * 100 }}%
			</progress>
		</span>
	</div>
</template>

<script setup lang="ts">
import {computed} from 'vue'
import {parseDateOrNull} from '@/helpers/parseDateOrNull'

import {getHexColor, ticketAddressCode} from '@/helpers/ticket'
import type {Ticket as ITicket} from '@/client/generated'

import PriorityLabel from '@/components/tickets/partials/PriorityLabel.vue'
import Labels from '@/components/tickets/partials/Labels.vue'
import ChecklistSummary from '@/components/tickets/partials/ChecklistSummary.vue'
import OverdueIndicator from '@/components/tickets/partials/OverdueIndicator.vue'

import ColorBubble from '@/components/misc/ColorBubble.vue'

import {formatDisplayDate, formatISO, formatDateLong} from '@/helpers/time/formatDate'

import {useProjects} from '@/composables/useProjects'
import AssigneeList from '@/components/tickets/partials/AssigneeList.vue'

const props = withDefaults(defineProps<{
	ticket: ITicket,
	showProject?: boolean,
}>(), {
	showProject: false,
})

const projectList = useProjects()

const dueDate = computed(() => parseDateOrNull(props.ticket.due_date))

// The ticket code mirrors the canonical ticket address (see Heading), so the
// chip and the detail page name the ticket the same way.
const ticketCode = computed(() => ticketAddressCode(props.ticket)
	?? (props.ticket.index ? `#${props.ticket.index}` : ''))
// Not a computed: `new Date()` is no reactive dependency, so it would never refresh.
function isOverdue() {
	return dueDate.value !== null && dueDate.value <= new Date() && !props.ticket.done
}
const project = computed(() => projectList.projects[props.ticket.project_id ?? 0])
</script>

<style lang="scss" scoped>
// Two-line chip: the title line carries the ticket code and the title, the
// meta line carries project, priority, labels, assignees and dates. The card
// chrome (border, background) is added by the embedding view, so lists like
// the trash stay borderless.
.ticket {
	display: flex;
	flex-direction: column;
	gap: .25rem;
	min-inline-size: 0;
	padding: .375rem .625rem;
	cursor: pointer;
	overflow: hidden;

	&[data-is-overdue] .dueDate {
		color: var(--danger-text);
	}
}

.ticket__title-line {
	display: flex;
	align-items: baseline;
	gap: .5rem;
	min-inline-size: 0;
}

.ticket-code {
	flex: 0 0 auto;
	padding: .1rem .4rem;
	border-radius: var(--radius-full);
	background: color-mix(in srgb, var(--accent-primary) 10%, transparent);
	color: var(--accent-primary);
	font-family: var(--font-mono, monospace);
	font-size: var(--text-meta-xs, .75rem);
	font-weight: 600;
	letter-spacing: .02em;
	line-height: 1.4;
	white-space: nowrap;
}

.ticket__title-text {
	min-inline-size: 0;
	overflow: hidden;
	color: var(--text-primary, var(--text));
	font-size: var(--text-body);
	font-weight: 500;
	line-height: 1.4;
	text-overflow: ellipsis;
	white-space: nowrap;

	span.parent-tickets {
		color: var(--grey-500);
		font-weight: 400;
		margin-inline-end: .25rem;
	}
}

.ticket__meta-line {
	display: flex;
	align-items: center;
	gap: .5rem;
	flex-wrap: wrap;
	min-inline-size: 0;
	color: var(--text-secondary, var(--grey-500));
	font-size: var(--text-meta);

	.ticket-project {
		display: inline-flex;
		align-items: center;
		gap: .25rem;
		color: var(--text-secondary, var(--grey-500));
		font-weight: 500;
		white-space: nowrap;
	}

	.dueDate {
		display: inline-flex;
		align-items: center;
		gap: .25rem;
		white-space: nowrap;
	}

	.avatar {
		border-radius: 50%;
		block-size: 20px;
		inline-size: 20px;
	}

	.project-ticket-icon {
		color: var(--text-secondary, var(--grey-500));
		font-size: .85rem;
	}

	a {
		color: var(--text);
		transition: color ease $transition-duration;

		&:hover {
			color: var(--grey-900);
		}
	}

	.tickettext.done {
		text-decoration: line-through;
		color: var(--grey-500);
	}

	.progress {
		flex: 1 1 6rem;
		min-inline-size: 4rem;
	}
}
</style>
