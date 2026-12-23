<template>
	<div
		v-if="rows.length === 0"
		class="time-entry-list__empty"
	>
		<EmptyState
			compact
			:icon="['far', 'clock']"
			:title="emptyText"
		/>
	</div>
	<component
		:is="card ? Card : 'div'"
		v-else
		v-bind="card ? {padding: false, hasContent: false} : {}"
	>
		<div class="has-horizontal-overflow time-entry-list__table">
			<table class="table has-actions is-hoverable is-fullwidth mbe-0">
				<thead>
					<tr>
						<th v-if="!hideLabelColumn">
							{{ $t('ticket.attributes.project') }}
						</th>
						<th v-if="!hideLabelColumn">
							{{ $t('timeTracking.form.ticket') }}
						</th>
						<th>{{ $t('misc.user') }}</th>
						<th>{{ $t('timeTracking.commentLabel') }}</th>
						<th class="nowrap">
							{{ $t('timeTracking.list.time') }}
						</th>
						<th class="nowrap has-text-right">
							{{ $t('timeTracking.list.duration') }}
						</th>
						<th />
					</tr>
				</thead>
				<tbody>
					<tr
						v-for="row in rows"
						:key="row.entry.id"
						v-cy="'timeEntry'"
					>
						<td v-if="!hideLabelColumn">
							<span
								v-if="isPrivateEntry(row.entry)"
								v-cy="'timeEntryNoProject'"
								class="is-italic time-entry-list__muted"
							>
								{{ $t('timeTracking.noProject') }}
							</span>
							<template
								v-for="(project, i) in row.projectChain"
								:key="project.id"
							>
								<RouterLink :to="{ name: 'project.index', params: { projectId: project.id } }">
									{{ project.title }}
								</RouterLink>
								<span
									v-if="i < row.projectChain.length - 1"
									class="time-entry-list__muted"
								> &gt; </span>
							</template>
						</td>
						<td v-if="!hideLabelColumn">
							<RouterLink
								v-if="row.entry.ticket_id > 0 && !row.entry.in_trash"
								:to="{ name: 'ticket.detail', params: { id: row.entry.ticket_id } }"
							>
								{{ row.ticketIdentifier }}{{ row.ticketTitle ? ` - ${row.ticketTitle}` : '' }}
							</RouterLink>
							<span
								v-else-if="row.entry.in_trash"
								v-cy="'timeEntryInTrash'"
								class="tag"
							>
								{{ $t('trash.inTrash') }}
							</span>
						</td>
						<td class="nowrap">
							<User
								:user="row.entry.user"
								:avatar-size="20"
								is-inline
							/>
						</td>
						<td class="time-entry-list__muted">
							{{ row.entry.comment }}
						</td>
						<td class="nowrap time-entry-list__muted">
							{{ timeRange(row.entry) }}
						</td>
						<td class="nowrap has-text-right has-text-weight-semibold">
							{{ row.seconds === null ? '' : formatDuration(row.seconds) }}
						</td>
						<td class="nowrap has-text-right">
							<template v-if="row.entry.user.id === currentUserId && !row.entry.in_trash">
								<BaseButton
									v-tooltip="$t('menu.edit')"
									v-cy="'editTimeEntry'"
									class="entry-action"
									:aria-label="$t('menu.edit')"
									@click="emit('edit', row.entry)"
								>
									<Icon icon="pen" />
								</BaseButton>
								<BaseButton
									v-tooltip="$t('misc.delete')"
									v-cy="'deleteTimeEntry'"
									class="entry-action entry-delete"
									:aria-label="$t('misc.delete')"
									@click="emit('delete', row.entry)"
								>
									<Icon icon="trash-alt" />
								</BaseButton>
							</template>
						</td>
					</tr>
				</tbody>
				<tfoot>
					<tr>
						<td
							:colspan="hideLabelColumn ? 3 : 5"
							class="has-text-weight-bold"
						>
							{{ $t(paged ? 'timeTracking.list.pageTotal' : 'timeTracking.list.total') }}
						</td>
						<td class="nowrap has-text-right has-text-weight-bold">
							{{ formatDuration(totalSeconds) }}
						</td>
						<td />
					</tr>
				</tfoot>
			</table>
		</div>
	</component>
</template>

<script setup lang="ts">
import {computed} from 'vue'

import Card from '@/components/misc/Card.vue'
import BaseButton from '@/components/base/BaseButton.vue'
import EmptyState from '@/components/misc/EmptyState.vue'
import User from '@/components/misc/User.vue'

import {useProjects} from '@/composables/useProjects'
import {useAuthStore} from '@/stores/auth'
import {getProjectTitle} from '@/helpers/getProjectTitle'
import {formatTimeRange} from '@/helpers/time/formatTimeRange'
import {parseDateOrNull} from '@/helpers/parseDateOrNull'
import {useTimeFormat} from '@/composables/useTimeFormat'
import {isPrivateEntry} from '@/client/queries/timeEntries'

import type {TimeEntryResponse as ITimeEntry} from '@/client/queries/timeEntries'

const props = withDefaults(defineProps<{
	entries: ITimeEntry[]
	// Drop the project + ticket columns when every entry belongs to the same ticket
	// (e.g. the ticket-detail page).
	hideLabelColumn?: boolean
	// Wrap the table in a Card box; set false to render it inline (no card background).
	card?: boolean
	// Override the empty-state message (defaults to the per-day wording).
	emptyText?: string
	// The entries are one page of a longer list, so the footer sum is page-local.
	paged?: boolean
}>(), {
	hideLabelColumn: false,
	card: true,
	emptyText: '',
	paged: false,
})

const emit = defineEmits<{
	delete: [entry: ITimeEntry]
	edit: [entry: ITimeEntry]
}>()

const projectList = useProjects()
const {store: timeFormat} = useTimeFormat()

// Only the author can update/delete (enforced server-side); shared lists include
// others' entries, so hide the controls on rows the current user doesn't own.
const authStore = useAuthStore()
const currentUserId = computed(() => authStore.authUser ? authStore.info?.id : undefined)

// null when the entry has no settled duration: still running, or unusable timestamps.
function entrySeconds(entry: ITimeEntry): number | null {
	const start = parseDateOrNull(entry.start_time)
	const end = parseDateOrNull(entry.end_time)
	if (start === null || end === null) {
		return null
	}
	return Math.floor((end.getTime() - start.getTime()) / 1000)
}

const rows = computed(() => props.entries.map(entry => {
	const ticket = entry.ticket
	const projectId = ticket?.project_id ?? (entry.project_id > 0 ? entry.project_id : 0)
	const project = projectId > 0 ? projectList.projects[projectId] : undefined
	const ancestors = project ? projectList.getAncestors(project) : []

	return {
		entry,
		// Full ancestor chain (root → leaf), each link-able.
		projectChain: ancestors.map(p => ({id: p.id, title: getProjectTitle(p)})),
		ticketIdentifier: ticket ? (ticket.identifier || `#${ticket.index}`) : (entry.ticket_id > 0 ? `#${entry.ticket_id}` : ''),
		ticketTitle: ticket?.title ?? '',
		seconds: entrySeconds(entry),
	}
}))

const totalSeconds = computed(() => rows.value.reduce((sum, row) => sum + (row.seconds ?? 0), 0))

function formatDuration(seconds: number): string {
	const hours = Math.floor(seconds / 3600)
	const minutes = Math.floor((seconds % 3600) / 60)
	return hours > 0 ? `${hours}h ${minutes}m` : `${minutes}m`
}

function timeRange(entry: ITimeEntry): string {
	const start = parseDateOrNull(entry.start_time)
	return start === null ? '' : formatTimeRange(start, parseDateOrNull(entry.end_time), timeFormat.value)
}
</script>

<style lang="scss" scoped>
.nowrap {
	white-space: nowrap;
}

.time-entry-list__empty {
	padding-block: var(--space-2, 0.5rem);
}

.time-entry-list__table {
	border: 1px solid var(--border-subtle, var(--border));
	border-radius: var(--radius-lg, $radius);
	overflow: hidden;

	table {
		margin-block-end: 0;
	}

	thead {
		background-color: var(--surface-elevated, var(--grey-100));
	}

	thead th {
		border-block-end: 1px solid var(--border-subtle, var(--border));
		color: var(--text-secondary, var(--grey-500));
		font-size: var(--text-meta-xs, 0.75rem);
		font-weight: 700;
		letter-spacing: 0.02em;
		text-transform: uppercase;
		white-space: nowrap;
	}

	tbody tr {
		transition: background-color var(--transition-base, $transition);

		&:hover {
			background-color: var(--surface-elevated, var(--grey-100));
		}

		& + tr td {
			border-block-start: 1px solid var(--border-subtle, var(--border));
		}
	}

	tfoot td {
		border-block-start: 1px solid var(--border-subtle, var(--border));
		background-color: var(--surface-elevated, var(--grey-100));
		color: var(--text-primary, var(--text-strong));
	}
}

.time-entry-list__muted {
	color: var(--text-secondary, var(--grey-500));
}

.entry-action {
	color: var(--text-muted, var(--grey-400));
	transition: color var(--transition-base, $transition);

	& + & {
		margin-inline-start: var(--space-2, 0.5rem);
	}

	&:hover {
		color: var(--primary);
	}
}

.entry-delete:hover {
	color: var(--danger);
}
</style>
