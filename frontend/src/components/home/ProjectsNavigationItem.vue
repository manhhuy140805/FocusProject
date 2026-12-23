<template>
	<li
		class="list-menu loader-container is-loading-small"
		:class="{
			'is-loading': showLoading,
			'is-drop-target': isDropTarget,
		}"
		:data-project-id="project.id"
	>
		<div
			class="navigation-item project-row"
			:class="{'is-active': currentProject?.id === project.id}"
		>
			<BaseButton
				v-if="canCollapse && childProjects?.length > 0"
				class="collapse-project-button"
				:aria-label="$t('navigation.toggleChildProjects')"
				@click="childProjectsOpen = !childProjectsOpen"
			>
				<Icon
					icon="chevron-down"
					:class="{ 'project-is-collapsed': !childProjectsOpen }"
				/>
			</BaseButton>
			<BaseButton
				:to="{ name: 'project.index', params: { projectId: project.id} }"
				class="list-menu-link"
				:class="{'router-link-exact-active': currentProject?.id === project.id}"
			>
				<span
					v-if="!canCollapse || childProjects?.length === 0"
					class="collapse-project-button-placeholder"
				/>
				<div class="color-bubble-wrapper">
					<ColorBubble
						v-if="project.id > 0 && project.hex_color"
						class="color-bubble"
						:color="getHexColor(project.hex_color)"
					/>
					<span
						v-else-if="project.id > 0"
						class="project-color-fallback"
						aria-hidden="true"
					/>
					<span
						v-if="project.id < -1"
						class="saved-filter-icon icon menu-item-icon"
					>
						<Icon icon="filter" />
					</span>
					<span
						v-else-if="isFavoritesPseudoProject(project)"
						class="saved-filter-icon icon menu-item-icon"
					>
						<Icon icon="star" />
					</span>
					<span
						v-if="canEditOrder && project.id > 0 && typeof project.max_permission === 'number' && project.max_permission > PERMISSIONS.READ"
						class="icon menu-item-icon handle drag-handle"
						@mousedown.stop
						@click.stop.prevent
						@touchstart.stop
					>
						<Icon icon="grip-lines" />
					</span>
				</div>
				<span
					class="project-menu-title"
					:title="getProjectTitle(project)"
				>{{ getProjectTitle(project) }}</span>
				<span
					v-if="project.is_shared"
					v-tooltip="$t('project.sharedWithOthers')"
					class="shared-icon"
				>
					<Icon icon="users" />
					<span class="is-sr-only">{{ $t('project.sharedWithOthers') }}</span>
				</span>
			</BaseButton>
			<div class="row-actions">
				<BaseButton
					v-if="canToggleFavorite"
					class="favorite"
					:class="{'is-favorite': project.is_favorite}"
					@click="toggleProjectFavorite"
				>
					<span class="is-sr-only">{{ project.is_favorite ? $t('project.unfavorite') : $t('project.favorite') }}</span>
					<Icon :icon="project.is_favorite ? 'star' : ['far', 'star']" />
				</BaseButton>
				<ProjectSettingsDropdown
					v-if="typeof project.max_permission === 'number' && project.max_permission > PERMISSIONS.READ"
					class="menu-list-dropdown"
					:project="project"
				>
					<template #trigger="{toggleOpen, open}">
						<BaseButton
							class="menu-list-dropdown-trigger"
							:aria-expanded="open"
							@click="toggleOpen"
						>
							<span class="is-sr-only">{{ $t('project.openSettingsMenu') }}</span>
							<Icon
								icon="ellipsis-h"
								class="icon"
							/>
						</BaseButton>
					</template>
				</ProjectSettingsDropdown>
			</div>
		</div>
		<ProjectsNavigation
			v-if="childProjectsOpen && canCollapse"
			:model-value="childProjects"
			:can-edit-order="true"
			:can-collapse="canCollapse"
		/>
	</li>
</template>

<script setup lang="ts">
import {computed, ref, onUnmounted, watch} from 'vue'
import {useProjects} from '@/composables/useProjects'
import {useCurrentProject} from '@/composables/useCurrentProject'
import {useTicketDragState} from '@/composables/useTicketDragState'
import {useDelayedLoading} from '@/composables/useDelayedLoading'
import {useStorage} from '@vueuse/core'

import type {ProjectResponse} from '@/client/queries/projects'

import BaseButton from '@/components/base/BaseButton.vue'
import ColorBubble from '@/components/misc/ColorBubble.vue'
import ProjectSettingsDropdown from '@/components/project/ProjectSettingsDropdown.vue'
import {getHexColor} from '@/helpers/ticket'
import {getProjectTitle} from '@/helpers/getProjectTitle'
import ProjectsNavigation from '@/components/home/ProjectsNavigation.vue'
import {PERMISSIONS} from '@/constants/permissions'
import {
	getSavedFilterIdFromProjectId,
	isFavoritesPseudoProject,
	isSavedFilterProject,
	usePatchProjectFavoriteMutation,
} from '@/client/queries/projects'
import {usePatchSavedFilterFavoriteMutation} from '@/client/queries/savedFilters'

const props = defineProps<{
	project: ProjectResponse,
	isLoading?: boolean,
	canCollapse?: boolean,
	canEditOrder?: boolean,
}>()

const showLoading = useDelayedLoading(() => props.isLoading)

const {draggedTicket} = useTicketDragState()
const isHoveredDuringDrag = ref(false)

// Track mouse position during drag to detect hover (mouseenter doesn't fire during drag)
function handleMouseMove(e: MouseEvent) {
	if (!draggedTicket.value) {
		isHoveredDuringDrag.value = false
		return
	}

	// Synthetic drag events carry no pointer position, and elementsFromPoint throws on NaN
	if (!Number.isFinite(e.clientX) || !Number.isFinite(e.clientY)) {
		return
	}

	const elementsUnderMouse = document.elementsFromPoint(e.clientX, e.clientY)
	const isOverThisProject = elementsUnderMouse.some(el => {
		const projectId = (el as HTMLElement).dataset?.projectId
		return projectId && parseInt(projectId, 10) === props.project.id
	})

	isHoveredDuringDrag.value = isOverThisProject
}

// Only add the listener when a ticket is being dragged
// Use capture phase to receive events before Sortable.js can prevent them
watch(draggedTicket, ticket => {
	if (ticket) {
		document.addEventListener('mousemove', handleMouseMove, true)
		document.addEventListener('dragover', handleMouseMove, true)
	} else {
		document.removeEventListener('mousemove', handleMouseMove, true)
		document.removeEventListener('dragover', handleMouseMove, true)
		isHoveredDuringDrag.value = false
	}
}, {immediate: true})

onUnmounted(() => {
	document.removeEventListener('mousemove', handleMouseMove, true)
	document.removeEventListener('dragover', handleMouseMove, true)
})

// Show drop target highlight when a ticket is being dragged and this project is hovered
const isDropTarget = computed(() => {
	if (!draggedTicket.value || !isHoveredDuringDrag.value) {
		return false
	}
	// Highlight any valid project (not a pseudo project, has write permission)
	// The actual drop logic will handle the case when it's the same project (no-op)
	return props.project.id > 0
		&& typeof props.project.max_permission === 'number'
		&& props.project.max_permission > PERMISSIONS.READ
})

const projectList = useProjects()
const projectFavoriteMutation = usePatchProjectFavoriteMutation()
const savedFilterFavoriteMutation = usePatchSavedFilterFavoriteMutation()
const {currentProject} = useCurrentProject()

// Persist open state across browser reloads. Using a separate ref for the state 
// allows us to use only one entry in local storage instead of one for every project id.
type OpenState = { [key: number]: boolean }
const childProjectsOpenState = useStorage<OpenState>('navigation-child-projects-open', {})
const childProjectsOpen = computed({
	get() {
		return childProjectsOpenState.value[props.project.id] ?? true
	},
	set(open) {
		childProjectsOpenState.value[props.project.id] = open
	},
})

const childProjects = computed(() => {
	return projectList.getChildProjects(props.project.id)
		.filter(p => !p.is_archived)
})

const canToggleFavorite = computed(() => {
	// Allow favorite toggle for:
	// 1. Regular projects (id > 0) with write permission
	// 2. Saved filters (id < -1) - user owns their own filters
	if (isFavoritesPseudoProject(props.project)) return false
	if (props.project.id > 0) {
		return typeof props.project.max_permission === 'number' &&
			props.project.max_permission > PERMISSIONS.READ
	}
	// Saved filters (negative IDs except -1)
	return isSavedFilterProject(props.project)
})

async function toggleProjectFavorite() {
	const project = props.project
	if (!canToggleFavorite.value || project.is_archived) {
		return
	}

	const isFavorite = !project.is_favorite
	if (isSavedFilterProject(project)) {
		await savedFilterFavoriteMutation.mutateAsync({
			id: getSavedFilterIdFromProjectId(project.id),
			isFavorite,
		})
		return
	}
	await projectFavoriteMutation.mutateAsync({id: project.id, isFavorite})
}
</script>

<style lang="scss" scoped>
.list-menu {
	transition: background-color $transition;
}

.project-is-collapsed {
	transform: rotate(-90deg);
}

.favorite {
	transition: opacity $transition, color $transition;
	opacity: 0;

	&:hover,
	&.is-favorite {
		opacity: 1;
		color: var(--text-secondary);
	}
}

.list-menu:hover .row-actions > .favorite {
	opacity: 1;
}

.list-menu:hover .color-bubble-wrapper > .drag-handle {
	opacity: 1;
}

.list-menu:hover .color-bubble-wrapper > .color-bubble,
.list-menu:hover .color-bubble-wrapper > .project-color-fallback {
	opacity: 0;
}

.color-bubble-wrapper {
	position: relative;
	inline-size: 1rem;
	block-size: 1rem;
	display: flex;
	align-items: center;
	justify-content: flex-start;
	margin-inline-end: .25rem;
	flex-shrink: 0;

	.color-bubble, .icon, .project-color-fallback {
		transition: all $transition;
		position: absolute;
		inline-size: 12px;
		margin: 0 !important;
		padding: 0 !important;
	}

	// Projects without a color still get a block so the row never looks bare.
	.project-color-fallback {
		block-size: 12px;
		background-color: color-mix(in srgb, var(--text-secondary) 25%, transparent);
	}

	// Square tiles with a soft radius, not circles.
	> .color-bubble,
	> .project-color-fallback {
		block-size: 12px;
		border-radius: 3px;
	}

	// Line up with the icons of the top menu, which start left of the color bubbles
	.saved-filter-icon {
		inline-size: 1rem;
		inset-inline-start: -.25rem;
	}
}

.project-color-fallback {
	position: absolute;
	inline-size: 10px;
	block-size: 10px;
	border-radius: var(--radius-full);
	background-color: var(--text-secondary);
	opacity: 0.45;
	transition: opacity var(--transition-fast);
}

.color-bubble-wrapper:has(.project-identifier) {
	inline-size: auto;
	min-inline-size: 1.5rem;
}

.project-identifier {
	display: inline-flex;
	align-items: center;
	justify-content: center;
	padding-inline: .25rem;
	border-radius: var(--radius-sm);
	background-color: color-mix(in srgb, var(--text-secondary) 12%, transparent);
	color: var(--text-secondary);
	font-size: .5625rem;
	font-weight: 700;
	letter-spacing: .04em;
	line-height: 1.2;
	text-transform: uppercase;
	white-space: nowrap;
}

.row-actions {
	display: flex;
	align-items: center;
	gap: var(--space-1);
	flex: 0 0 auto;
	padding-inline-end: var(--space-1);
}

.list-menu:hover .color-bubble-wrapper > .project-color-fallback {
	opacity: 0;
}

.drag-handle {
	opacity: 0;
	cursor: grab;
	transition: opacity $transition;
	position: absolute;
	inset: 0;
	display: flex;
	align-items: center;
	justify-content: center;

	&:active {
		cursor: grabbing;
	}
}

.project-menu-title {
	flex: 1 1 auto;
	font-size: 0.875rem;
	font-weight: 500;
	min-inline-size: 0;
	overflow: hidden;
	text-overflow: ellipsis;
	white-space: nowrap;
}

.shared-icon {
	display: none;
}

@media (pointer: coarse) {
	.drag-handle {
		display: none !important;
	}

	.color-bubble,
	.project-color-fallback {
		opacity: 1 !important;
	}
}

// The sidebar never collapses project rows, so the 2rem chevron placeholder
// is dead space — keep a narrow gutter and the rows sit closer to the edge.
// The extra specificity beats the generic menu theme's 2rem width.
.list-menu .navigation-item .list-menu-link .collapse-project-button-placeholder {
	inline-size: .75rem;
}

.navigation-item {
	position: relative;
	transition: background-color var(--transition-fast), box-shadow var(--transition-fast);

	&.is-active {
		background-color: color-mix(in srgb, var(--text-primary) 8%, transparent);
		border-radius: var(--radius-sm);

		.list-menu-link.router-link-exact-active {
			background-color: transparent;

			&::before {
				content: none;
			}
		}

		&::before {
			content: '';
			position: absolute;
			inset-inline-start: 0;
			inset-block: var(--space-1);
			inline-size: 3px;
			border-radius: var(--radius-full);
			display: none;
		}
	}
}

.navigation-item:has(*:focus-visible) {
	box-shadow: 0 0 0 1px var(--text-secondary);
	background-color: var(--surface-elevated);

	.favorite, .menu-list-dropdown {
		opacity: 1;
	}
}

.navigation-item a:focus-visible {
	// The focus ring is already added to the navigation-item, so we don't need to add it again.
	box-shadow: none;
}

.is-drop-target {
	background-color: color-mix(in srgb, var(--text-primary) 8%, transparent);
	border-radius: var(--radius-md);

	.navigation-item {
		background-color: color-mix(in srgb, var(--text-primary) 8%, transparent);
		box-shadow: inset 0 0 0 1px var(--text-secondary);
		border-radius: var(--radius-md);
	}
}
</style>
