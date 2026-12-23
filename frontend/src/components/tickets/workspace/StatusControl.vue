<template>
	<Dropdown
		v-if="canWrite && hasMultipleStatuses"
		class="status-control-dropdown"
		:trigger-label="$t('ticket.detail.statusControlLabel')"
	>
		<template #trigger="{toggleOpen, open}">
			<BaseButton
				v-tooltip="$t('ticket.detail.statusControlLabel')"
				v-cy="'ticketDetail.statusControl'"
				class="status-control"
				:class="[`is-${statusKind}`, {'is-pending': isPending}]"
				:style="statusStyle"
				:aria-label="$t('ticket.detail.statusControlLabel')"
				:aria-expanded="open"
				:disabled="isPending"
				@click="toggleOpen"
			>
				<span
					class="status-control__icon"
					:style="iconColor ? {color: iconColor} : undefined"
					aria-hidden="true"
				>
					<Icon :icon="statusIcon" />
				</span>
				<span class="status-control__label">{{ statusLabel }}</span>
				<span
					v-if="isPending"
					class="loader is-inline-block status-control__loader"
					aria-label="loading"
				/>
				<Icon
					v-else
					icon="chevron-down"
					class="status-control__chevron"
					aria-hidden="true"
				/>
			</BaseButton>
		</template>
		<template #default="{close}">
			<div
				class="status-control__menu"
				@click="close"
			>
				<p class="status-control__menu-heading">
					{{ $t('ticket.detail.status') }}
				</p>
				<DropdownItem
					v-for="option in options"
					:key="option.id"
					:class="{'is-current': option.id === currentStatusId}"
					@click="changeStatus(option)"
				>
					<span
						class="status-control__option-icon"
						:style="option.color ? {color: option.color} : undefined"
						aria-hidden="true"
					>
						<Icon :icon="option.icon" />
					</span>
					<span class="status-control__option-label">{{ option.label }}</span>
					<Icon
						v-if="option.id === currentStatusId"
						icon="check"
						class="status-control__option-check"
						aria-hidden="true"
					/>
				</DropdownItem>
			</div>
		</template>
	</Dropdown>
	<!-- Read-only or single-status tickets render the current state as a static badge. -->
	<div
		v-else
		class="status-control is-static"
		:class="[`is-${statusKind}`]"
	>
		<span
			class="status-control__icon"
			:style="iconColor ? {color: iconColor} : undefined"
			aria-hidden="true"
		>
			<Icon :icon="statusIcon" />
		</span>
		<span class="status-control__label">{{ statusLabel }}</span>
	</div>
</template>

<script setup lang="ts">
import {computed} from 'vue'
import {useI18n} from 'vue-i18n'
import {useQuery} from '@tanstack/vue-query'

import type {IconProp} from '@fortawesome/fontawesome-svg-core'
import type {Ticket as ITicket} from '@/client/generated'

import BaseButton from '@/components/base/BaseButton.vue'
import Dropdown from '@/components/misc/Dropdown.vue'
import DropdownItem from '@/components/misc/DropdownItem.vue'
import Icon from '@/components/misc/Icon'

import {bucketsQuery} from '@/client/queries/kanban'
import {
	useMoveTicketMutation,
	useUpdateTicketMutation,
} from '@/client/queries/ticketMutations'
import {PROJECT_VIEW_KINDS} from '@/constants/projectView'

import {useProjects} from '@/composables/useProjects'
import {useBaseStore} from '@/stores/base'
import {error, success} from '@/message'
import {playPopSound} from '@/helpers/playPop'

interface StatusOption {
	id: number | string,
	label: string,
	icon: IconProp,
	color?: string,
	isDone: boolean,
	bucketId?: number,
}

const props = defineProps<{
	ticket: ITicket,
	canWrite: boolean,
}>()

const {t} = useI18n({useScope: 'global'})

const projectList = useProjects()
const moveMutation = useMoveTicketMutation()
const updateTicket = useUpdateTicketMutation()
const baseStore = useBaseStore()

const project = computed(() => projectList.projects[props.ticket.project_id ?? 0])

// The workflow configuration of a project is its manual kanban view: every
// bucket is one status. Tickets without such a view only have To-do / Done.
const kanbanView = computed(() => {
	if (!project.value?.views) {
		return null
	}

	const manualKanbanViews = project.value.views.filter(
		view => view.view_kind === PROJECT_VIEW_KINDS.KANBAN
			&& view.bucket_configuration_mode === 'manual',
	)

	if (manualKanbanViews.length === 1) {
		return manualKanbanViews[0]
	}

	if (manualKanbanViews.length > 1) {
		const activeViewId = baseStore.currentProjectViewId
		return manualKanbanViews.find(v => v.id === activeViewId) || null
	}

	return null
})

const bucketsQueryResult = useQuery(computed(() => bucketsQuery(props.ticket.project_id ?? 0, kanbanView.value?.id ?? 0)))
const buckets = computed(() => bucketsQueryResult.data.value ?? [])

const options = computed<StatusOption[]>(() => {
	if (kanbanView.value && buckets.value.length > 0) {
		const bucketOptions: StatusOption[] = buckets.value.map(bucket => {
			// The workflow's done bucket is marked on the view, not on the bucket.
			const isDone = bucket.id !== 0 && bucket.id === kanbanView.value?.done_bucket_id
				|| Boolean(props.ticket.done && bucket.id === currentBucket.value?.id)
			return {
				id: bucket.id ?? `bucket-${bucket.title}`,
				label: bucket.title ?? '',
				icon: isDone ? 'check' : 'circle',
				// The API stores hex colors without the leading '#'.
				color: bucket.hex_color ? `#${bucket.hex_color}` : undefined,
				isDone,
				bucketId: bucket.id,
			}
		})
		// A workflow without a done bucket still has the ticket's done flag as its
		// final status, so offer it as the last option.
		if (!bucketOptions.some(option => option.isDone)) {
			bucketOptions.push({
				id: 'done',
				label: t('ticket.attributes.done'),
				icon: 'check',
				isDone: true,
			})
		}
		return bucketOptions
	}

	return [
		{
			id: 'todo',
			label: t('ticket.detail.statusTodo'),
			icon: 'circle',
			isDone: false,
		},
		{
			id: 'done',
			label: t('ticket.attributes.done'),
			icon: 'check',
			isDone: true,
		},
	]
})

const currentBucket = computed(() => {
	if (!kanbanView.value) {
		return undefined
	}
	return props.ticket.buckets?.find(b => b.project_view_id === kanbanView.value?.id)
})

const currentStatusId = computed<number | 'done' | 'todo' | undefined>(() => {
	if (kanbanView.value && currentBucket.value) {
		return currentBucket.value.id
	}
	return props.ticket.done ? 'done' : 'todo'
})

const currentOption = computed(() => options.value.find(option => option.id === currentStatusId.value))

const statusLabel = computed(() => currentOption.value?.label ?? t('ticket.detail.statusTodo'))
const statusKind = computed(() => {
	if (props.ticket.done || currentOption.value?.isDone) return 'done'
	return currentOption.value?.bucketId ? 'open' : 'todo'
})
const statusIcon = computed<IconProp>(() => currentOption.value?.icon ?? 'circle')
const iconColor = computed(() => {
	if (statusKind.value === 'done') return undefined
	return currentOption.value?.color
})

// Tint the whole control with the bucket color so the status reads at a glance.
const statusStyle = computed(() => {
	const hex = currentOption.value?.color
	if (!hex || statusKind.value === 'done') return undefined
	return {
		'--status-color': hex,
		background: `color-mix(in srgb, ${hex} 14%, var(--scheme-main))`,
		borderColor: `color-mix(in srgb, ${hex} 45%, var(--border))`,
	}
})

const isPending = computed(() => moveMutation.isPending.value || updateTicket.isPending.value)
const hasMultipleStatuses = computed(() => options.value.length > 1)

async function changeStatus(option: StatusOption) {
	if (isPending.value || option.id === currentStatusId.value) {
		return
	}

	try {
		if (option.bucketId !== undefined && kanbanView.value) {
			const result = await moveMutation.mutateAsync({
				project: props.ticket.project_id!,
				view: kanbanView.value.id!,
				bucket: option.bucketId,
				ticket: props.ticket,
			})
			// Keep the done flag in sync with the semantic of the target bucket.
			const serverDone = result?.ticket?.done ?? props.ticket.done
			if (option.isDone && !serverDone) {
				await updateTicket.mutateAsync({...props.ticket, done: true, id: props.ticket.id!})
			} else if (!option.isDone && serverDone) {
				await updateTicket.mutateAsync({...props.ticket, done: false, id: props.ticket.id!})
			}
		} else {
			await updateTicket.mutateAsync({...props.ticket, done: option.isDone, id: props.ticket.id!})
		}

		if (option.isDone) {
			playPopSound()
		}
		success({message: t('ticket.detail.statusChangeSuccess')})
	} catch (e) {
		// The ticket state stays whatever the server cache holds; surface the failure.
		error(e)
	}
}
</script>

<style lang="scss" scoped>
.status-control {
	display: inline-flex;
	align-items: center;
	gap: .375rem;
	min-block-size: 2rem;
	padding-inline: .5rem;
	border: 1px solid var(--border);
	border-radius: var(--radius-md);
	background: var(--grey-100);
	color: var(--text);
	font-size: .8125rem;
	font-weight: 600;
	line-height: 1.25;
	white-space: nowrap;
	transition: background-color var(--transition-fast), border-color var(--transition-fast), box-shadow var(--transition-fast);

	&:hover:not(:disabled),
	&:focus-visible:not(:disabled) {
		border-color: var(--grey-400);
		background: var(--grey-200);
	}

	&:active:not(:disabled) {
		box-shadow: var(--shadow-xs);
	}

	&.is-static {
		cursor: default;

		&:hover {
			border-color: var(--border);
			background: var(--grey-100);
		}
	}

	&.is-pending {
		opacity: .7;
		cursor: progress;
	}

	&.is-done {
		border-color: color-mix(in srgb, var(--status-success) 35%, var(--border));
		background: color-mix(in srgb, var(--status-success) 10%, var(--scheme-main));
		color: var(--status-success);

		&:hover:not(:disabled) {
			border-color: color-mix(in srgb, var(--status-success) 50%, var(--border));
			background: color-mix(in srgb, var(--status-success) 14%, var(--scheme-main));
		}
	}

	&.is-open {
		// Without a custom bucket color, fall back to a primary tint.
		border-color: color-mix(in srgb, var(--primary) 35%, var(--border));
		background: color-mix(in srgb, var(--primary) 8%, var(--scheme-main));
	}

	// With a bucket color the inline style overrides these; the icon picks the color up.
	.status-control__icon {
		color: var(--status-color, inherit);
	}
}

.status-control__icon {
	display: inline-flex;
	font-size: .75rem;
}

.status-control__loader {
	inline-size: .875rem;
	block-size: .875rem;
}

.status-control__chevron {
	font-size: .75rem;
	color: var(--text-muted);
}

.status-control__menu {
	min-inline-size: 12rem;
}

.status-control__menu-heading {
	padding: var(--space-2) var(--space-3) var(--space-1);
	margin-block: 0;
	color: var(--text-muted);
	font-size: var(--text-meta-xs);
	font-weight: 600;
	letter-spacing: .03em;
	text-transform: uppercase;
}

.status-control__option-icon {
	display: inline-flex;
	justify-content: center;
	inline-size: 1.25rem;
	font-size: .75rem;
}

.status-control__option-label {
	flex: 1 1 auto;
	min-inline-size: 0;
}

.status-control__option-check {
	color: var(--primary);
	font-size: .75rem;
}

:deep(.dropdown-item.is-current) {
	background: var(--grey-100);
	font-weight: 600;
}
</style>
