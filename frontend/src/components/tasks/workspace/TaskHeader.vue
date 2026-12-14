<template>
	<header class="task-header">
		<div class="task-header__bar">
			<BaseButton
				class="back-button"
				@click="$emit('back')"
			>
				<Icon icon="arrow-left" />
				<span class="back-button__label">{{ $t('task.detail.back') }}</span>
			</BaseButton>

			<nav
				v-if="project?.id"
				aria-label="Breadcrumb"
				class="subtitle task-header__breadcrumb"
			>
				<template
					v-for="p in projectList.getAncestors(project)"
					:key="p.id"
				>
					<a
						v-if="typeof router.options.history.state.back === 'string' && router.options.history.state.back.includes('/projects/'+p.id+'/')"
						v-shortcut="p.id === project?.id ? SHORTCUTS.taskDetail.openProject : ''"
						@click="router.back()"
					>
						{{ getProjectTitle(p) }}
					</a>
					<RouterLink
						v-else
						v-shortcut="p.id === project?.id ? SHORTCUTS.taskDetail.openProject : ''"
						:to="{ name: 'project.index', params: { projectId: p.id } }"
					>
						{{ getProjectTitle(p) }}
					</RouterLink>
					<span
						v-if="p.id !== project?.id"
						class="breadcrumb-separator"
					> &gt; </span>
				</template>
				<span
					v-if="parentTask"
					class="breadcrumb-separator"
				> &gt; </span>
				<RouterLink
					v-if="parentTask"
					:to="{ name: 'task.detail', params: { id: parentTask.id } }"
					class="task-header__parent"
				>
					{{ parentTask.title }}
				</RouterLink>
				<BucketSelect
					:task="task"
					:can-write="canWrite"
				/>
			</nav>

			<div class="header-tools task-header__actions">
				<BaseButton
					v-tooltip="$t('task.detail.copyLink')"
					v-cy="'taskDetail.copyLink'"
					class="toolbar-icon-button copy-link"
					:aria-label="$t('task.detail.copyLink')"
					@click="copyLink"
				>
					<Icon icon="link" />
				</BaseButton>
				<BaseButton
					v-tooltip="panelCollapsed ? $t('task.detail.expandPanel') : $t('task.detail.collapsePanel')"
					v-cy="'taskDetail.togglePanel'"
					class="toolbar-icon-button panel-toggle"
					:aria-label="panelCollapsed ? $t('task.detail.expandPanel') : $t('task.detail.collapsePanel')"
					:aria-expanded="!panelCollapsed"
					@click="$emit('togglePanel')"
				>
					<Icon :icon="panelCollapsed ? 'angle-right' : 'angle-left'" />
				</BaseButton>
			</div>
		</div>

		<div class="task-title-block">
			<Heading
				:task="task"
				:can-write="canWrite"
				@update:task="newTask => $emit('updateTask', newTask)"
			/>
		</div>

		<!-- OpenProject-style status row: the state control on the left, the
			metadata on the right, all on one vertically centered line. -->
		<div
			v-if="canWrite || createdMeta || updatedMeta"
			class="task-header__status-row"
		>
			<div
				v-if="canWrite"
				class="action-buttons header-toolbar task-header__toolbar d-print-none"
			>
				<XButton
					v-shortcut="SHORTCUTS.taskDetail.done"
					:class="{'is-pending': !task.done}"
					class="button--mark-done"
					icon="check-double"
					variant="secondary"
					@click="$emit('toggleDone')"
				>
					{{ task.done ? $t('task.detail.undone') : $t('task.detail.done') }}
				</XButton>
			</div>

			<p
				v-if="task.id"
				class="task-meta"
			>
				<span class="task-meta__id">#{{ task.id }}</span>
				<span
					v-if="createdMeta"
					class="task-meta__separator"
					aria-hidden="true"
				>·</span>
				<span
					v-if="createdMeta"
					class="task-meta__created"
				>
					{{ createdMeta }}
				</span>
				<span
					v-if="updatedMeta"
					class="task-meta__separator"
					aria-hidden="true"
				>·</span>
				<span
					v-if="updatedMeta"
					class="task-meta__updated"
				>
					{{ updatedMeta }}
				</span>
			</p>

			<div
				v-if="canWrite"
				class="task-header__quick-actions"
			>
				<BaseButton
					v-shortcut="SHORTCUTS.taskDetail.favorite"
					v-tooltip="favoriteLabel"
					class="toolbar-icon-button favorite-button"
					:class="{'is-favorite': task.is_favorite}"
					:aria-label="favoriteLabel"
					:aria-pressed="Boolean(task.is_favorite)"
					@click="$emit('toggleFavorite')"
				>
					<Icon :icon="task.is_favorite ? 'star' : ['far', 'star']" />
				</BaseButton>
				<Dropdown
					class="task-actions-menu"
					:trigger-label="$t('task.detail.moreActions')"
				>
					<template #trigger="{toggleOpen, open}">
						<BaseButton
							v-tooltip="$t('task.detail.moreActions')"
							v-cy="'taskDetail.moreActions'"
							class="toolbar-icon-button"
							:aria-label="$t('task.detail.moreActions')"
							:aria-expanded="open"
							@click="toggleOpen"
						>
							<Icon icon="ellipsis-h" />
						</BaseButton>
					</template>
					<template #default="{close}">
						<div @click="close">
							<TaskSubscription
								entity="task"
								type="dropdown"
								:entity-id="task.id ?? 0"
								:model-value="task.subscription ?? null"
								@toggle="subscribed => $emit('toggleSubscription', subscribed)"
							/>
							<DropdownItem
								icon="paperclip"
								@click="$emit('openAttachments')"
							>
								{{ $t('task.detail.actions.attachments') }}
							</DropdownItem>
							<DropdownItem
								icon="sitemap"
								@click="$emit('openRelatedTasks')"
							>
								{{ $t('task.detail.actions.relatedTasks') }}
							</DropdownItem>
							<DropdownItem
								v-if="timeTrackingEnabled"
								v-cy="'taskTrackTimeAction'"
								:icon="['far', 'clock']"
								@click="$emit('openTimeTracking')"
							>
								{{ $t('task.detail.actions.timeTracking') }}
							</DropdownItem>
							<DropdownItem
								icon="list"
								@click="$emit('openMoveProject')"
							>
								{{ $t('task.detail.actions.moveProject') }}
							</DropdownItem>
							<DropdownItem
								icon="copy"
								@click="$emit('duplicate')"
							>
								{{ $t('task.detail.actions.duplicate') }}
							</DropdownItem>
							<hr class="dropdown-divider">
							<DropdownItem
								icon="trash-alt"
								icon-class="has-text-danger"
								class="has-text-danger"
								@click="$emit('delete')"
							>
								{{ $t('task.detail.actions.delete') }}
							</DropdownItem>
						</div>
					</template>
				</Dropdown>
			</div>
		</div>

		<ChecklistSummary :task="task" />
	</header>
</template>

<script setup lang="ts">
import {computed} from 'vue'
import {useRouter} from 'vue-router'
import {useI18n} from 'vue-i18n'

import type {Task as ITask} from '@/client/generated'

import {SHORTCUTS} from '@/constants/shortcuts'
import {useProjects} from '@/composables/useProjects'
import {useCopyToClipboard} from '@/composables/useCopyToClipboard'
import {getProjectTitle} from '@/helpers/getProjectTitle'
import {getDisplayName} from '@/helpers/user'
import {formatDateSince} from '@/helpers/time/formatDate'
import {success} from '@/message'

import BaseButton from '@/components/base/BaseButton.vue'
import XButton from '@/components/input/Button.vue'
import Dropdown from '@/components/misc/Dropdown.vue'
import DropdownItem from '@/components/misc/DropdownItem.vue'
import TaskSubscription from '@/components/misc/Subscription.vue'
import BucketSelect from '@/components/tasks/partials/BucketSelect.vue'
import ChecklistSummary from '@/components/tasks/partials/ChecklistSummary.vue'
import Heading from '@/components/tasks/partials/Heading.vue'

const props = defineProps<{
	task: ITask,
	canWrite: boolean,
	panelCollapsed: boolean,
	timeTrackingEnabled: boolean,
}>()

defineEmits<{
	back: [],
	toggleDone: [],
	toggleFavorite: [],
	togglePanel: [],
	toggleSubscription: [subscribed: boolean],
	openAttachments: [],
	openRelatedTasks: [],
	openTimeTracking: [],
	openMoveProject: [],
	duplicate: [],
	delete: [],
	updateTask: [task: ITask],
}>()

const router = useRouter()
const {t} = useI18n({useScope: 'global'})
const projectList = useProjects()
const copy = useCopyToClipboard()

const project = computed(() => projectList.projects[props.task.project_id ?? 0])
const favoriteLabel = computed(() => props.task.is_favorite
	? t('task.detail.actions.unfavorite')
	: t('task.detail.actions.favorite'))

const parentTask = computed<ITask | null>(() => props.task.related_tasks?.parenttask?.[0] ?? null)

function isRealDate(value?: string | null): boolean {
	return Boolean(value) && new Date(value as string).getFullYear() > 1
}

const createdMeta = computed(() => isRealDate(props.task.created)
	? t('task.detail.created', [
		formatDateSince(props.task.created),
		getDisplayName(props.task.created_by),
	])
	: '')
const updatedMeta = computed(() => isRealDate(props.task.updated)
	? t('task.detail.updated', [formatDateSince(props.task.updated)])
	: '')

async function copyLink() {
	const resolved = router.resolve({name: 'task.detail', params: {id: props.task.id ?? 0}})
	const absoluteURL = new URL(resolved.href, window.location.origin).href

	await copy(absoluteURL)
	success({message: t('task.detail.linkCopied')})
}
</script>

<style lang="scss" scoped>
.task-header {
	display: flex;
	flex-direction: column;
	gap: var(--space-3, .75rem);
	min-inline-size: 0;
}

// OpenProject-style status row: done/state control left, metadata center,
// quick actions right, all vertically centered on one line.
.task-header__status-row {
	display: flex;
	flex-wrap: wrap;
	align-items: center;
	gap: var(--space-2, .5rem) var(--space-4, 1rem);
	min-inline-size: 0;
	padding-block: .125rem;
}

.task-header__quick-actions {
	display: flex;
	align-items: center;
	gap: .375rem;
	margin-inline-start: auto;
}

.task-header__bar {
	grid-area: bar;
	display: flex;
	flex-wrap: wrap;
	align-items: center;
	gap: var(--space-2, .5rem);
	min-inline-size: 0;
	padding-block-end: var(--space-2, .5rem);
}

.back-button {
	display: inline-flex;
	align-items: center;
	gap: var(--space-1, .25rem);
	min-inline-size: 0;
	padding-inline: var(--space-2, .5rem);
	color: var(--text-secondary);

	&:hover,
	&:focus-visible {
		color: var(--text-primary);
	}
}

@media screen and (max-width: $tablet) {
	.back-button__label {
		display: none;
	}
}

.subtitle {
	display: flex;
	flex-wrap: wrap;
	align-items: center;
	gap: var(--space-1, .25rem);
	flex: 1 1 18rem;
	min-inline-size: 0;
	margin-block-end: 0;
	color: var(--text-muted);
	font-size: var(--text-meta);
	line-height: var(--leading-normal);

	a {
		color: var(--text-secondary);
		font-weight: 500;

		&:hover,
		&:focus-visible {
			color: var(--primary);
		}
	}

	.breadcrumb-separator {
		color: var(--text-muted);
	}
}

.task-header__parent {
	font-weight: 600;
}

.header-tools {
	display: flex;
	gap: .375rem;
	margin-inline-start: auto;
}

.task-title-block {
	display: flex;
	flex-direction: column;
	gap: var(--space-2, .5rem);
	min-inline-size: 0;
}

.task-meta {
	display: flex;
	flex-wrap: wrap;
	align-items: center;
	gap: var(--space-1, .25rem) var(--space-2, .5rem);
	margin: 0;
	color: var(--text-muted);
	font-size: var(--text-meta);
	line-height: var(--leading-normal);
}

.task-meta__id {
	font-variant-numeric: tabular-nums;
	font-weight: 600;
	color: var(--text-secondary);
}

.task-meta__separator {
	color: var(--border);
}

.task-meta__created,
.task-meta__updated {
	min-inline-size: 0;
}

.task-header__toolbar {
	align-items: center;
}

.task-header :deep(.checklist-summary) {
	align-self: flex-start;
}

@media screen and (max-width: $tablet) {
	// Keep the stacked title block compact: one meta row that truncates
	// instead of pushing the rest of the page down on phones.
	.task-meta {
		flex-wrap: nowrap;
		overflow: hidden;
		white-space: nowrap;
	}

	.task-meta__created,
	.task-meta__updated {
		overflow: hidden;
		text-overflow: ellipsis;
	}
}

.header-toolbar {
	display: flex;
	flex-wrap: wrap;
	align-items: stretch;
	gap: .375rem;

	.button--mark-done {
		flex: 0 1 auto;
		line-height: 1.25;
		padding-block: .25rem;
		text-transform: none;
		justify-content: flex-start;
		text-align: start;
		background-color: transparent;
		box-shadow: none;

		// bright brand green with fixed dark text passes contrast in both themes
		&.is-pending {
			background-color: var(--success);
			color: hsl(215, 27.9%, 16.9%);

			&:hover,
			&:focus {
				filter: brightness(1.05);
			}
		}
	}
}

.toolbar-icon-button {
	display: inline-flex;
	align-items: center;
	justify-content: center;
	inline-size: 2.5rem;
	min-block-size: $button-height;
	border-radius: $radius;
	border: 1px solid var(--grey-300);
	color: var(--grey-600);
	background: var(--scheme-main);
	transition: color $transition, background-color $transition, border-color $transition, transform 100ms ease;

	&:hover,
	&:focus-visible {
		color: var(--text);
		border-color: var(--grey-400);
	}

	&:active {
		transform: scale(.95);
	}

	&.is-favorite {
		color: var(--warning);
		border-color: color-mix(in srgb, var(--warning) 40%, transparent);
		background: color-mix(in srgb, var(--warning) 10%, var(--scheme-main));
	}
}

.checklist-summary {
	padding-inline-start: .25rem;
}
</style>
