<template>
	<div class="trash-tab">
		<Teleport
			defer
			to="#trash-actions"
		>
			<XButton
				v-cy="'emptyTaskTrash'"
				variant="secondary"
				icon="trash-alt"
				danger
				:aria-disabled="total === 0 || undefined"
				@click="openEmptyModal()"
			>
				{{ $t('trash.empty') }}
			</XButton>
		</Teleport>

		<div class="trash-section-header">
			<h2 class="trash-section-title">
				{{ $t('trash.allTrashedTasks') }}
			</h2>
			<Badge
				size="sm"
				variant="neutral"
			>
				{{ total }}
			</Badge>
		</div>

		<div
			ref="listElement"
			tabindex="-1"
		>
			<Card
				v-if="items.length > 0"
				:padding="false"
				class="has-overflow"
				:has-content="false"
				:loading="isFetching"
			>
				<ul class="trashed-tasks">
					<li
						v-for="task in items"
						:key="task.id"
						v-cy="'trashedTask'"
						:data-trash-row="task.id"
						class="trashed-task"
					>
						<span class="trashed-task__identifier">{{ identifier(task) }}</span>
						<SingleTaskInlineReadonly
							:task="task"
							show-project
						/>
						<span
							v-tooltip="formatDateLong(task.deleted_at)"
							class="trashed-task-meta"
						>
							{{ deletedLabel(task) }} ·
							{{ $t('trash.daysLeftShort', trashDaysLeft(task.deleted_at ?? '')) }}
						</span>
						<TrashRowActions
							:pending="isPending(task.id)"
							:can-delete-forever="task.can_delete_permanently"
							restore-cy="restoreTask"
							delete-forever-cy="deleteTaskForever"
							@restore="restore(task.id)"
							@deleteForever="confirmDeleteForever(task)"
						/>
					</li>
				</ul>
			</Card>
			<div
				v-else-if="showEmptyState"
				ref="emptyStateElement"
				tabindex="-1"
				class="trash-empty"
			>
				<EmptyState
					compact
					icon="trash-alt"
					:title="$t('trash.noTasks')"
				/>
			</div>
		</div>

		<PaginationEmit
			v-if="totalPages > 1"
			:total-pages="totalPages"
			:current-page="currentPage"
			@pageChanged="currentPage = $event"
		/>

		<Modal
			:enabled="itemToDelete !== null"
			@close="cancelDeleteForever()"
			@submit="deleteForever()"
		>
			<template #header>
				<span>{{ $t('trash.deleteForeverModal.header') }}</span>
			</template>
			<template #text>
				<p class="tw:text-balance">
					{{ $t('trash.deleteForeverModal.text', {task: itemToDelete?.title}) }}
				</p>
			</template>
		</Modal>

		<EmptyTrashModal
			v-model:include-others="includeOthers"
			:enabled="showEmptyModal"
			:count="emptyCount"
			:texts="{text: 'trash.emptyModal.text', byOthers: 'trash.emptyModal.byOthers', includeOthers: 'trash.emptyModal.includeOthers'}"
			@close="closeEmptyModal()"
			@submit="emptyTrash()"
		/>
	</div>
</template>

<script setup lang="ts">
import {computed} from 'vue'
import {useQuery} from '@tanstack/vue-query'

import Card from '@/components/misc/Card.vue'
import Badge from '@/components/misc/Badge.vue'
import EmptyState from '@/components/misc/EmptyState.vue'
import Modal from '@/components/misc/Modal.vue'
import PaginationEmit from '@/components/misc/PaginationEmit.vue'
import SingleTaskInlineReadonly from '@/components/tasks/partials/SingleTaskInlineReadonly.vue'
import EmptyTrashModal from '@/components/trash/EmptyTrashModal.vue'
import TrashRowActions from '@/components/trash/TrashRowActions.vue'

import {
	taskTrashCountQuery,
	trashDaysLeft,
	trashedTasksQuery,
	useDeleteTaskPermanentlyMutation,
	useEmptyTaskTrashMutation,
	useRestoreTaskMutation,
} from '@/client/queries/trash'
import {useDeletedLabel} from '@/composables/useDeletedLabel'
import {useTrashList} from '@/composables/useTrashList'
import {formatDateLong} from '@/helpers/time/formatDate'

const deletedLabel = useDeletedLabel({
	unknown: 'trash.deleted',
	by: 'trash.deletedBy',
	byYou: 'trash.deletedByYou',
})

function identifier(task: {identifier?: string, index?: number}): string {
	return task.identifier || `#${task.index ?? 0}`
}

const {
	currentPage,
	items,
	total,
	totalPages,
	isFetching,
	showEmptyState,
	listElement,
	emptyStateElement,
	isPending,
	itemToDelete,
	showEmptyModal,
	emptyCount,
	includeOthers,
	restore,
	confirmDeleteForever,
	cancelDeleteForever,
	deleteForever,
	openEmptyModal,
	closeEmptyModal,
	emptyTrash,
} = useTrashList({
	query: page => useQuery(computed(() => trashedTasksQuery(page.value))),
	restore: useRestoreTaskMutation(),
	deleteForever: useDeleteTaskPermanentlyMutation(),
	count: enabled => useQuery(computed(() => ({...taskTrashCountQuery(), enabled: enabled.value}))),
	empty: useEmptyTaskTrashMutation(),
})

</script>

<style lang="scss" scoped>
.trash-section-header {
	display: flex;
	align-items: center;
	gap: var(--space-2, 0.5rem);
	padding: var(--space-2, 0.5rem) var(--space-3, 0.75rem);
}

.trash-section-title {
	margin: 0;
	color: var(--text-secondary, var(--grey-500));
	font-size: var(--text-meta, 0.8125rem);
	font-weight: 700;
	letter-spacing: 0.01em;
}

.trash-empty {
	padding-block: var(--space-4, 1rem);
}

.trashed-tasks {
	list-style: none;
	margin: 0;
	padding: var(--space-1, 0.25rem);
}

.trashed-task {
	display: flex;
	flex-wrap: wrap;
	align-items: center;
	gap: var(--space-2, 0.5rem);
	min-block-size: 2.75rem;
	padding: var(--space-2, 0.5rem) var(--space-3, 0.75rem);
	border-radius: var(--radius-md, $radius);
	transition: background-color var(--transition-base, $transition);

	&:hover {
		background-color: var(--surface-elevated, var(--grey-100));
	}

	& + & {
		border-block-start: 1px solid var(--border-subtle, var(--border));
		border-start-start-radius: 0;
		border-start-end-radius: 0;
	}

	.task {
		flex: 1;
		min-inline-size: 0;
		cursor: default;
	}
}

.trashed-task__identifier {
	color: var(--text-secondary, var(--grey-500));
	font-family: var(--font-mono);
	font-size: var(--text-meta-xs, 0.75rem);
	letter-spacing: 0.02em;
	white-space: nowrap;
}

.trashed-task-meta {
	margin-inline-start: auto;
	padding-inline: var(--space-1, 0.25rem) var(--space-2, 0.5rem);
	color: var(--text-secondary, var(--grey-500));
	font-size: var(--text-meta, 0.8125rem);
	white-space: nowrap;
}
</style>
