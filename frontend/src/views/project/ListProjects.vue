<template>
	<div
		v-cy="'projects-list'"
		class="content projects-directory loader-container"
		:class="{'is-loading': loading}"
	>
		<header class="project-header">
			<div class="project-header__heading">
				<h1 class="projects-title text-page-title">
					{{ $t('project.projects') }}
				</h1>
				<Badge
					size="sm"
					variant="neutral"
					class="projects-count"
				>
					{{ filteredProjects.length }}
				</Badge>
			</div>

			<div class="action-buttons">
				<XButton
					:to="{name: 'filters.create'}"
					icon="filter"
				>
					{{ $t('filters.create.title') }}
				</XButton>
				<XButton
					v-cy="'new-project'"
					:to="{name: 'project.create'}"
					icon="plus"
				>
					{{ $t('project.create.header') }}
				</XButton>
			</div>
		</header>

		<div class="projects-toolbar">
			<div class="projects-search">
				<Icon
					icon="search"
					class="projects-search__icon"
					aria-hidden="true"
				/>
				<input
					v-model="searchQuery"
					type="search"
					class="input projects-search__input"
					:placeholder="tFallback('project.search', 'Type to search for a project…')"
					:aria-label="tFallback('project.searchProjects', 'Search projects')"
				>
				<BaseButton
					v-if="searchQuery"
					class="projects-search__clear"
					:aria-label="tFallback('project.clearSearch', 'Clear search')"
					@click="searchQuery = ''"
				>
					<Icon icon="times" />
				</BaseButton>
			</div>

			<div class="projects-toolbar__actions">
				<FancyCheckbox
					v-model="showArchived"
					v-cy="'show-archived-check'"
				>
					{{ $t('project.showArchived') }}
				</FancyCheckbox>
				<XButton
					v-cy="'open-archives'"
					variant="secondary"
					icon="archive"
					:to="{name: 'trash.archived'}"
				>
					{{ $t('trash.tabs.archivedProjects') }}
				</XButton>
			</div>
		</div>

		<ProjectCardGrid
			v-if="filteredProjects.length > 0"
			:projects="filteredProjects"
			:show-archived="showArchived"
			:parent-projects="projectList.projects"
		/>
		<EmptyState
			v-else-if="!projectList.isLoading && hasActiveSearch"
			icon="search"
			:title="tFallback('project.searchEmptyTitle', 'No matching projects')"
			:description="tFallback('project.searchEmptyDescription', 'Try a different search term or clear your filter.')"
		>
			<template #actions>
				<XButton @click="searchQuery = ''">
					{{ tFallback('project.clearSearch', 'Clear search') }}
				</XButton>
			</template>
		</EmptyState>
		<EmptyState
			v-else-if="!projectList.isLoading"
			icon="layer-group"
			:title="tFallback('project.emptyTitle', 'No projects yet')"
			:description="tFallback('project.emptyDescription', 'Create your first project to organize tickets and collaborate.')"
		>
			<template #actions>
				<XButton
					:to="{name: 'project.create'}"
					icon="plus"
				>
					{{ $t('project.create.header') }}
				</XButton>
			</template>
		</EmptyState>
	</div>
</template>

<script setup lang="ts">
import {computed, ref} from 'vue'
import {useI18n} from 'vue-i18n'
import {useStorage} from '@vueuse/core'

import BaseButton from '@/components/base/BaseButton.vue'
import FancyCheckbox from '@/components/input/FancyCheckbox.vue'
import Badge from '@/components/misc/Badge.vue'
import EmptyState from '@/components/misc/EmptyState.vue'
import ProjectCardGrid from '@/components/project/partials/ProjectCardGrid.vue'

import {useDelayedLoading} from '@/composables/useDelayedLoading'
import {useProjects} from '@/composables/useProjects'
import {useTitle} from '@/composables/useTitle'

const {t, te} = useI18n({useScope: 'global'})
const projectList = useProjects()

function tFallback(key: string, fallback: string): string {
	return te(key) ? t(key) : fallback
}

useTitle(() => t('project.projects'))
const showArchived = useStorage('showArchived', false)
const searchQuery = ref('')

const loading = useDelayedLoading(() => projectList.isLoading)

const archivedFilteredProjects = computed(() => (
	showArchived.value
		? projectList.projectsArray
		: projectList.projectsArray.filter(({is_archived}) => !is_archived)
))

const normalizedSearch = computed(() => searchQuery.value.trim().toLowerCase())
const hasActiveSearch = computed(() => normalizedSearch.value.length > 0)

const filteredProjects = computed(() => {
	if (!hasActiveSearch.value) {
		return archivedFilteredProjects.value
	}
	const query = normalizedSearch.value
	return archivedFilteredProjects.value.filter(project => (
		project.title.toLowerCase().includes(query) ||
		project.identifier.toLowerCase().includes(query)
	))
})
</script>

<style lang="scss" scoped>
.projects-directory {
	inline-size: 100%;
	display: flex;
	flex-direction: column;
	gap: var(--space-5, 1.25rem);
}

.project-header {
	display: flex;
	justify-content: space-between;
	align-items: center;
	gap: var(--space-4, 1rem);
	flex-wrap: wrap;
}

.project-header__heading {
	display: flex;
	align-items: center;
	gap: var(--space-3, 0.75rem);
}

.projects-title {
	margin: 0;
	font-family: var(--font-display, $vikunja-font);
	font-size: var(--text-page-title);
	color: var(--text-primary, var(--text-strong));
}

.action-buttons {
	display: flex;
	align-items: center;
	gap: var(--space-3, 0.75rem);
	flex-wrap: wrap;

	@media screen and (max-width: $tablet) {
		inline-size: 100%;
		flex-direction: column;
		align-items: stretch;
	}
}

.projects-toolbar {
	display: flex;
	align-items: center;
	justify-content: space-between;
	gap: var(--space-4, 1rem);
	flex-wrap: wrap;
}

.projects-toolbar__actions {
	display: flex;
	align-items: center;
	gap: var(--space-3, 0.75rem);
	flex-wrap: wrap;
}

.projects-search {
	position: relative;
	display: flex;
	align-items: center;
	flex: 1 1 260px;
	max-inline-size: 360px;
}

.projects-search__icon {
	position: absolute;
	inset-inline-start: var(--space-3, 0.75rem);
	color: var(--text-secondary, var(--text-muted));
	font-size: 0.875rem;
	pointer-events: none;
}

.projects-search__input {
	inline-size: 100%;
	padding-inline-start: 2.25rem;
	padding-inline-end: 2rem;
	background-color: var(--surface-primary, var(--white));
	border-color: var(--border-subtle, var(--border));
	border-radius: var(--radius-md, 8px);
}

.projects-search__clear {
	position: absolute;
	inset-inline-end: var(--space-2, 0.5rem);
	color: var(--text-secondary, var(--text-muted));
	padding: var(--space-1, 0.25rem);

	&:hover {
		color: var(--text-primary, var(--text-strong));
	}
}
</style>
