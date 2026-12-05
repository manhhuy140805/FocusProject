<template>
	<div
		class="loader-container"
		:class="{
			'is-loading': isLoadingProject,
			'is-archived': currentProject.is_archived,
		}"
	>
		<h1 class="project-title-print">
			{{ getProjectTitle(currentProject) }}
		</h1>

		<header
			v-if="currentProject.id !== 0"
			class="project-header d-print-none"
		>
			<div class="project-header__identity">
				<span
					class="project-header__badge"
					:class="{
						'is-saved-filter': isSavedFilter,
						'is-favorites-pseudo': isFavoritesPseudo,
					}"
					:style="projectIconStyle"
					aria-hidden="true"
				>
					<Icon :icon="projectIcon" />
				</span>

				<h1 class="project-header__title">
					{{ getProjectTitle(currentProject) }}
				</h1>

				<span
					v-if="currentProject.identifier"
					class="project-header__identifier"
				>
					{{ currentProject.identifier }}
				</span>
			</div>

			<div class="project-header__actions">
				<BaseButton
					v-if="hasDescription"
					v-tooltip="$t('project.description')"
					:to="{name: 'project.info', params: {projectId: currentProject.id}}"
					class="project-header__action-button project-info-button"
					:aria-label="$t('project.description')"
				>
					<Icon icon="circle-info" />
				</BaseButton>

				<BaseButton
					v-if="canAddView"
					:to="{name: 'project.settings.views', params: {projectId: currentProject.id}}"
					class="project-header__add-view-button"
				>
					<Icon
						icon="plus"
						aria-hidden="true"
					/>
					<span>{{ $t('project.views.create') }}</span>
				</BaseButton>

				<ProjectSettingsDropdown
					v-if="canManageProject"
					:project="currentProject"
					class="project-header__settings"
				/>
			</div>
		</header>

		<div
			ref="switchViewContainerRef"
			class="switch-view-container d-print-none"
			:class="{'is-justify-content-flex-end': views.length === 1}"
		>
			<!-- Dropdown mode when buttons overflow -->
			<Dropdown
				v-if="isOverflowing && views.length > 1"
				class="switch-view-dropdown"
			>
				<template #trigger="{ toggleOpen, open }">
					<SwitchView
						:is="BaseButton"
						class="switch-view-dropdown-trigger"
						:aria-expanded="open"
						@click="toggleOpen"
					>
						<Icon
							v-if="activeViewIcon"
							:icon="activeViewIcon"
							class="switch-view-icon"
							aria-hidden="true"
						/>
						<span>{{ activeViewTitle }}</span>
						<Icon
							icon="chevron-down"
							class="dropdown-icon"
							aria-hidden="true"
						/>
					</SwitchView>
				</template>
				<template #default="{ close }">
					<div @click="close">
						<DropdownItem
							v-for="view in views"
							:key="view.id"
							:to="getViewRoute(view)"
							:class="{'is-active': view.id === viewId}"
							v-bind="getViewIcon(view) ? {icon: getViewIcon(view)!} : {}"
						>
							{{ getViewTitle(view) }}
						</DropdownItem>
					</div>
				</template>
			</Dropdown>

			<!-- Inline buttons, hidden when overflowing but kept in DOM for width measurement -->
			<SwitchView
				v-if="views.length > 1"
				ref="switchViewRef"
				:class="{'switch-view--hidden': isOverflowing || !overflowChecked}"
				:aria-hidden="isOverflowing || undefined"
			>
				<BaseButton
					v-for="view in views"
					:key="view.id"
					class="switch-view-button"
					:class="{'is-active': view.id === viewId}"
					:to="getViewRoute(view)"
					:tabindex="isOverflowing ? -1 : undefined"
				>
					<Icon
						v-if="getViewIcon(view)"
						:icon="getViewIcon(view)!"
						class="switch-view-icon"
						aria-hidden="true"
					/>
					<span>{{ getViewTitle(view) }}</span>
				</BaseButton>
			</SwitchView>

			<div class="switch-view-actions">
				<slot name="header" />
			</div>
		</div>

		<CustomTransition name="fade">
			<Message
				v-if="currentProject.is_archived"
				variant="warning"
				class="project-archived-banner mbe-4"
			>
				{{ $t('project.archivedMessage') }}
			</Message>
		</CustomTransition>

		<slot v-if="!isLoadingProject" />
	</div>
</template>

<script setup lang="ts">
import {computed, ref, watch, nextTick, onMounted} from 'vue'
import {unrefElement, useResizeObserver} from '@vueuse/core'
import {useI18n} from 'vue-i18n'
import type {IconProp} from '@fortawesome/fontawesome-svg-core'

import BaseButton from '@/components/base/BaseButton.vue'
import Dropdown from '@/components/misc/Dropdown.vue'
import DropdownItem from '@/components/misc/DropdownItem.vue'
import Icon from '@/components/misc/Icon'
import Message from '@/components/misc/Message.vue'
import CustomTransition from '@/components/misc/CustomTransition.vue'
import SwitchView from '@/components/misc/SwitchView.vue'
import ProjectSettingsDropdown from '@/components/project/ProjectSettingsDropdown.vue'

import {getProjectTitle} from '@/helpers/getProjectTitle'
import {isEditorContentEmpty} from '@/helpers/editorContentEmpty'
import {useTitle} from '@/composables/useTitle'
import {PERMISSIONS} from '@/constants/permissions'

import {useViewFiltersStore} from '@/stores/viewFilters'
import {useCurrentProject} from '@/composables/useCurrentProject'

import type {ProjectView} from '@/client/generated'
import {
	isFavoritesPseudoProject,
	isSavedFilterProject,
	normalizeProject,
} from '@/client/queries/projects'

const props = defineProps<{
	isLoadingProject: boolean,
	projectId: number,
	viewId: number,
}>()

const VIEW_KIND_ICONS: Record<string, IconProp> = {
	list: 'list',
	gantt: 'align-left',
	table: 'table',
	kanban: 'th',
}

const {t} = useI18n()

const viewFiltersStore = useViewFiltersStore()
const {currentProject: queriedProject} = useCurrentProject()

const switchViewContainerRef = ref<HTMLElement>()
const switchViewRef = ref<InstanceType<typeof SwitchView>>()
const isOverflowing = ref(false)
const overflowChecked = ref(false)

function checkOverflow() {
	const switchView = unrefElement(switchViewRef)
	if (!switchView || !switchViewContainerRef.value) {
		return
	}
	const buttonsWidth = switchView.scrollWidth
	const containerWidth = switchViewContainerRef.value.clientWidth
	isOverflowing.value = buttonsWidth > containerWidth
	overflowChecked.value = true
}

onMounted(() => {
	checkOverflow()
})

useResizeObserver(switchViewContainerRef, () => {
	requestAnimationFrame(() => checkOverflow())
})

const currentProject = computed(() => queriedProject.value ?? normalizeProject({id: 0}))
useTitle(() => currentProject.value?.id ? getProjectTitle(currentProject.value) : '')

const isFavoritesPseudo = computed(() => isFavoritesPseudoProject(currentProject.value))
const isSavedFilter = computed(() => isSavedFilterProject(currentProject.value))

const projectIcon = computed<IconProp>(() => {
	if (isFavoritesPseudo.value) {
		return 'star'
	}
	if (isSavedFilter.value) {
		return 'filter'
	}
	return 'layer-group'
})

const projectIconStyle = computed(() => {
	if (!currentProject.value.hex_color || isFavoritesPseudo.value || isSavedFilter.value) {
		return undefined
	}
	return {color: currentProject.value.hex_color}
})

const hasDescription = computed(() => !isEditorContentEmpty(currentProject.value.description ?? ''))

const canManageProject = computed(() => (
	currentProject.value.id !== 0 &&
	!isFavoritesPseudo.value &&
	(
		isSavedFilter.value ||
		(
			typeof currentProject.value.max_permission === 'number' &&
			currentProject.value.max_permission > PERMISSIONS.READ
		)
	)
))

const canAddView = computed(() => (
	currentProject.value.id > 0 &&
	!currentProject.value.is_archived &&
	currentProject.value.max_permission === PERMISSIONS.ADMIN
))

const views = computed(() => currentProject.value.views)

const activeView = computed(() => {
	return views.value.find((view: ProjectView) => view.id === props.viewId)
})

const activeViewTitle = computed(() => {
	return activeView.value ? getViewTitle(activeView.value) : ''
})

const activeViewIcon = computed(() => {
	return activeView.value ? getViewIcon(activeView.value) : undefined
})

// Re-check overflow when views change
watch(views, () => {
	nextTick(() => checkOverflow())
})

function getViewIcon(view: ProjectView): IconProp | undefined {
	if (!view.view_kind) {
		return undefined
	}
	return VIEW_KIND_ICONS[view.view_kind]
}

function getViewTitle(view: ProjectView) {
	switch (view.title) {
		case 'List':
			return t('project.list.title')
		case 'Gantt':
			return t('project.gantt.title')
		case 'Table':
			return t('project.table.title')
		case 'Kanban':
			return t('project.kanban.title')
	}

	return view.title ?? ''
}

function getViewRoute(view: ProjectView) {
	const viewId = view.id ?? 0
	const storedQuery = viewFiltersStore.getViewQuery(viewId)
	return {
		name: 'project.view',
		params: {projectId: props.projectId, viewId},
		query: storedQuery,
	}
}
</script>

<style lang="scss" scoped>
.project-header {
	display: flex;
	align-items: center;
	justify-content: space-between;
	gap: var(--space-3, 0.75rem);
	flex-wrap: wrap;
	margin-block-end: var(--space-3, 0.75rem);
	padding-block-end: var(--space-3, 0.75rem);
	border-block-end: 1px solid var(--border-light);
}

.project-header__identity {
	display: flex;
	align-items: center;
	gap: var(--space-2, 0.5rem);
	min-inline-size: 0;
	flex: 1 1 auto;
}

.project-header__badge {
	display: inline-flex;
	align-items: center;
	justify-content: center;
	flex-shrink: 0;
	inline-size: 2rem;
	block-size: 2rem;
	border-radius: var(--radius-md, 8px);
	background: var(--scheme-main-bis);
	color: var(--primary);
	font-size: 0.9375rem;

	&.is-favorites-pseudo {
		color: var(--warning);
	}

	&.is-saved-filter {
		color: var(--info);
	}
}

.project-header__title {
	margin: 0;
	font-family: var(--font-display);
	font-size: var(--text-section-title, 1.25rem);
	font-weight: 700;
	line-height: var(--leading-tight, 1.25);
	color: var(--text-strong);
	overflow: hidden;
	text-overflow: ellipsis;
	white-space: nowrap;
}

.project-header__identifier {
	flex-shrink: 0;
	padding: 0.125rem var(--space-2, 0.5rem);
	border-radius: var(--radius-sm, 6px);
	background: var(--scheme-main-ter);
	color: var(--text-light);
	font-family: var(--font-mono);
	font-size: var(--text-meta-xs, 0.75rem);
	font-weight: 600;
	letter-spacing: 0.02em;
}

.project-header__actions {
	display: flex;
	align-items: center;
	gap: var(--space-2, 0.5rem);
	flex-shrink: 0;
}

.project-header__action-button {
	display: inline-flex;
	align-items: center;
	justify-content: center;
	inline-size: 2rem;
	block-size: 2rem;
	padding: 0;
	border-radius: var(--radius-md, 8px);
	color: var(--text-light);
	transition: background var(--transition-fast, 120ms ease), color var(--transition-fast, 120ms ease);

	&:hover {
		background: var(--scheme-main-ter);
		color: var(--text-strong);
	}
}

.project-header__add-view-button {
	display: inline-flex;
	align-items: center;
	gap: var(--space-1, 0.25rem);
	padding: 0.375rem var(--space-3, 0.75rem);
	border-radius: var(--radius-md, 8px);
	border: 1px solid var(--border-light);
	background: var(--white);
	color: var(--text);
	font-size: var(--text-meta, 0.8125rem);
	font-weight: 600;
	white-space: nowrap;
	transition: background var(--transition-fast, 120ms ease), border-color var(--transition-fast, 120ms ease), color var(--transition-fast, 120ms ease);

	&:hover {
		background: var(--scheme-main-bis);
		border-color: var(--border-hover);
		color: var(--text-strong);
	}
}

.switch-view-container {
	position: relative;
	min-block-size: $switch-view-height;
	margin-block-end: var(--space-4, 1rem);

	display: flex;
	justify-content: space-between;
	align-items: center;
	flex-wrap: wrap;
	gap: var(--space-3, 0.75rem);

	@media screen and (max-width: $tablet) {
		justify-content: flex-start;
	}
}

.switch-view--hidden {
	position: absolute;
	visibility: hidden;
	pointer-events: none;
	white-space: nowrap;
	inset-inline-start: 0;
	inset-inline-end: 0;
	overflow: hidden;
}

:deep(.switch-view-button) {
	display: inline-flex;
	align-items: center;
	gap: var(--space-2, 0.5rem);
}

.switch-view-icon {
	font-size: 0.85em;
	opacity: 0.85;
}

.switch-view-actions {
	display: flex;
	align-items: center;
	gap: var(--space-2, 0.5rem);
	flex-wrap: wrap;
	margin-inline-start: auto;

	@media screen and (max-width: $tablet) {
		margin-inline-start: 0;
		inline-size: 100%;
	}
}

.switch-view-dropdown-trigger {
	cursor: pointer;
	display: inline-flex;
	align-items: center;
	gap: var(--space-2, 0.5rem);
	font-weight: 700;
	color: var(--switch-view-color);
	background: var(--switch-view-active-background);
}

.dropdown-icon {
	font-size: 0.65rem;
}

.project-archived-banner {
	margin-block-end: var(--space-4, 1rem);
}

.project-title-print {
	display: none;
	font-size: 1.75rem;
	text-align: center;
	margin-block-end: 0.5rem;

	@media print {
		display: block;
	}
}
</style>
