<template>
	<header class="task-header">
		<div class="header-top">
			<BaseButton
				v-if="!isModal"
				class="back-button"
				@click="$emit('back')"
			>
				<Icon icon="arrow-left" />
				{{ $t('task.detail.back') }}
			</BaseButton>

			<nav
				v-if="project?.id"
				aria-label="Breadcrumb"
				class="subtitle"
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
						class="has-text-grey-light"
					> &gt; </span>
				</template>
				<BucketSelect
					:task="task"
					:can-write="canWrite"
				/>
			</nav>

			<div class="header-tools">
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
					v-if="!isModal"
					v-tooltip="panelCollapsed ? $t('task.detail.expandPanel') : $t('task.detail.collapsePanel')"
					v-cy="'taskDetail.togglePanel'"
					class="toolbar-icon-button panel-toggle"
					:aria-label="panelCollapsed ? $t('task.detail.expandPanel') : $t('task.detail.collapsePanel')"
					:aria-expanded="!panelCollapsed"
					@click="$emit('togglePanel')"
				>
					<Icon :icon="panelCollapsed ? 'chevron-right' : 'chevron-left'" />
				</BaseButton>
			</div>
		</div>

		<Heading
			:task="task"
			:can-write="canWrite"
			:has-close="isModal"
			@update:task="newTask => $emit('updateTask', newTask)"
			@close="$emit('close')"
		/>

		<div
			v-if="canWrite"
			class="action-buttons header-toolbar d-print-none"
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
	isModal: boolean,
	panelCollapsed: boolean,
	timeTrackingEnabled: boolean,
}>()

defineEmits<{
	back: [],
	close: [],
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
	gap: .75rem;
	min-inline-size: 0;
}

.header-top {
	display: flex;
	flex-wrap: wrap;
	align-items: center;
	gap: .5rem;
	min-inline-size: 0;
}

.back-button {
	align-self: flex-start;
}

.subtitle {
	flex: 1 1 20rem;
	min-inline-size: 0;
	margin-block-end: 0;
	color: var(--grey-500);

	a {
		color: var(--grey-800);
	}
}

.header-tools {
	display: flex;
	gap: .375rem;
	margin-inline-start: auto;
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
