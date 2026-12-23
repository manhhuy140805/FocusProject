<template>
	<div class="trash-tab">
		<Teleport
			defer
			to="#trash-actions"
		>
			<XButton
				v-cy="'emptyProjectTrash'"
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
				{{ $t('trash.allTrashedProjects') }}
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
				:has-content="false"
				:loading="isFetching"
			>
				<ul class="trashed-projects">
					<li
						v-for="project in items"
						:key="project.id"
						v-cy="'trashedProject'"
						:data-trash-row="project.id"
					>
						<div class="trashed-project">
							<ColorBubble
								v-if="getHexColor(project.hex_color)"
								:color="getHexColor(project.hex_color)"
							/>
							<span class="trashed-project__identifier">{{ project.identifier }}</span>
							<span class="trashed-project__title">{{ project.title }}</span>
							<BaseButton
								v-if="project.trashed_sub_projects?.length"
								v-cy="'toggleTrashedSubProjects'"
								class="trashed-project__toggle"
								:aria-expanded="expanded.has(project.id)"
								@click="toggle(project.id)"
							>
								<Icon
									icon="chevron-down"
									class="trashed-project__chevron"
									:class="{'is-collapsed': !expanded.has(project.id)}"
								/>
								{{ $t('trash.subProjects', project.trashed_sub_projects.length) }}
							</BaseButton>
							<span
								v-tooltip="formatDateLong(project.deleted_at)"
								class="trashed-project__meta"
							>
								{{ deletedLabel(project) }} ·
								{{ $t('trash.daysLeftShort', trashDaysLeft(project.deleted_at ?? '')) }}
							</span>
							<TrashRowActions
								:pending="isPending(project.id)"
								can-delete-forever
								restore-cy="restoreProject"
								delete-forever-cy="deleteProjectForever"
								@restore="restore(project.id)"
								@deleteForever="confirmDeleteForever(project)"
							/>
						</div>
						<ul
							v-if="expanded.has(project.id)"
							v-cy="'trashedSubProjects'"
							class="trashed-sub-projects"
						>
							<li
								v-for="sub in project.trashed_sub_projects"
								:key="sub.id"
								:style="{paddingInlineStart: `${(sub.depth ?? 1) * 1.25}rem`}"
							>
								{{ sub.title }}
							</li>
						</ul>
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
					:title="$t('trash.noProjects')"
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
				<span>{{ $t('trash.deleteProjectForeverModal.header') }}</span>
			</template>
			<template #text>
				<p class="tw:text-balance">
					{{ $t('trash.deleteProjectForeverModal.text', {project: itemToDelete?.title}) }}
				</p>
			</template>
		</Modal>

		<EmptyTrashModal
			v-model:include-others="includeOthers"
			:enabled="showEmptyModal"
			:count="emptyCount"
			:texts="{text: 'trash.emptyProjectsModal.text', byOthers: 'trash.emptyProjectsModal.byOthers', includeOthers: 'trash.emptyProjectsModal.includeOthers'}"
			@close="closeEmptyModal()"
			@submit="emptyTrash()"
		/>
	</div>
</template>

<script setup lang="ts">
import {computed, reactive} from 'vue'
import {useQuery} from '@tanstack/vue-query'

import BaseButton from '@/components/base/BaseButton.vue'
import Card from '@/components/misc/Card.vue'
import Badge from '@/components/misc/Badge.vue'
import ColorBubble from '@/components/misc/ColorBubble.vue'
import EmptyState from '@/components/misc/EmptyState.vue'
import Modal from '@/components/misc/Modal.vue'
import PaginationEmit from '@/components/misc/PaginationEmit.vue'
import EmptyTrashModal from '@/components/trash/EmptyTrashModal.vue'
import TrashRowActions from '@/components/trash/TrashRowActions.vue'

import {
	projectTrashCountQuery,
	trashDaysLeft,
	trashedProjectsQuery,
	useDeleteProjectPermanentlyMutation,
	useEmptyProjectTrashMutation,
	useRestoreProjectMutation,
} from '@/client/queries/trash'
import {useDeletedLabel} from '@/composables/useDeletedLabel'
import {useTrashList} from '@/composables/useTrashList'
import {getHexColor} from '@/helpers/ticket'
import {formatDateLong} from '@/helpers/time/formatDate'

const deletedLabel = useDeletedLabel({
	unknown: 'trash.deleted',
	by: 'trash.deletedBy',
	byYou: 'trash.deletedByYou',
})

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
	query: page => useQuery(computed(() => trashedProjectsQuery(page.value))),
	restore: useRestoreProjectMutation(),
	deleteForever: useDeleteProjectPermanentlyMutation(),
	count: enabled => useQuery(computed(() => ({...projectTrashCountQuery(), enabled: enabled.value}))),
	empty: useEmptyProjectTrashMutation(),
})

const expanded = reactive(new Set<number>())
function toggle(projectId: number) {
	if (!expanded.delete(projectId)) {
		expanded.add(projectId)
	}
}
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

.trashed-projects {
	list-style: none;
	margin: 0;
	padding: var(--space-1, 0.25rem);
}

.trashed-project {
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
}

.trashed-project__identifier {
	color: var(--text-secondary, var(--grey-500));
	font-family: var(--font-mono);
	font-size: var(--text-meta-xs, 0.75rem);
	letter-spacing: 0.02em;
	white-space: nowrap;
}

.trashed-project__title {
	min-inline-size: 0;
	overflow-wrap: anywhere;
	color: var(--text-primary, var(--text-strong));
	font-weight: 600;
}

.trashed-project__toggle {
	display: inline-flex;
	align-items: center;
	gap: var(--space-1, 0.25rem);
	color: var(--text-secondary, var(--grey-500));
	font-size: var(--text-meta, 0.8125rem);

	&:hover {
		color: var(--primary);
	}
}

.trashed-project__chevron {
	font-size: 0.7rem;
	transition: transform var(--transition-base, $transition);

	&.is-collapsed {
		transform: rotate(-90deg);
	}
}

.trashed-project__meta {
	margin-inline-start: auto;
	padding-inline: var(--space-1, 0.25rem) var(--space-2, 0.5rem);
	color: var(--text-secondary, var(--grey-500));
	font-size: var(--text-meta, 0.8125rem);
	white-space: nowrap;
}

.trashed-sub-projects {
	list-style: none;
	margin: 0 0 var(--space-2, 0.5rem);
	padding: 0 var(--space-2, 0.5rem);
	color: var(--text-secondary, var(--grey-600));
	font-size: var(--text-body, 0.875rem);

	li {
		padding-block: 0.15rem;
	}
}
</style>
