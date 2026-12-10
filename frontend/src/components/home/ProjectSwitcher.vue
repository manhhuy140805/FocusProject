<template>
	<Dropdown
		class="project-switcher"
		:trigger-label="$t('navigation.switcher.label')"
	>
		<template #trigger="{ toggleOpen, open }">
			<BaseButton
				class="project-switcher__trigger"
				:aria-label="$t('navigation.switcher.label')"
				:aria-expanded="open"
				@click="toggleOpen"
			>
				<span
					class="project-switcher__badge"
					:style="{backgroundColor: contextColor}"
					aria-hidden="true"
				>{{ monogram }}</span>
				<span class="project-switcher__context">
					<span class="project-switcher__title">{{ contextTitle }}</span>
					<span class="project-switcher__subtitle">{{ contextSubtitle }}</span>
				</span>
				<Icon
					icon="chevron-down"
					class="project-switcher__chevron"
				/>
			</BaseButton>
		</template>

		<template #default="{ close }">
			<div class="project-switcher__panel">
				<div
					class="project-switcher__current"
					:class="{'is-current': currentProject !== null}"
				>
					<span
						class="project-switcher__badge project-switcher__badge--large"
						:style="{backgroundColor: contextColor}"
						aria-hidden="true"
					>{{ monogram }}</span>
					<div class="project-switcher__current-text">
						<span class="project-switcher__current-title">{{ contextTitle }}</span>
						<span class="project-switcher__current-subtitle">
							{{ currentProject !== null ? $t('navigation.switcher.current') : projectCountText }}
						</span>
					</div>
					<Icon
						v-if="currentProject !== null"
						icon="check"
						class="project-switcher__check"
					/>
				</div>

				<div class="project-switcher__actions">
					<RouterLink
						:to="{name: 'project.create'}"
						class="project-switcher__action dropdown-item"
						@click="close"
					>
						<Icon
							icon="plus"
							class="project-switcher__action-icon"
						/>
						<span class="project-switcher__action-label">{{ $t('project.create.header') }}</span>
					</RouterLink>
					<RouterLink
						:to="{name: 'user.settings'}"
						class="project-switcher__action dropdown-item"
						@click="close"
					>
						<Icon
							icon="cog"
							class="project-switcher__action-icon"
						/>
						<span class="project-switcher__action-label">{{ $t('user.settings.title') }}</span>
					</RouterLink>
				</div>

				<template v-if="favoriteProjects.length > 0">
					<p class="project-switcher__section-title">
						{{ $t('project.pseudo.favorites.title') }}
					</p>
					<RouterLink
						v-for="project in favoriteProjects"
						:key="`favorite-${project.id}`"
						:to="{name: 'project.index', params: {projectId: project.id}}"
						class="project-switcher__project dropdown-item"
						:class="{'is-current': project.id === currentProject?.id}"
						@click="close"
					>
						<Icon
							icon="star"
							class="project-switcher__project-icon"
						/>
						<span class="project-switcher__project-title">{{ getProjectTitle(project) }}</span>
					</RouterLink>
				</template>

				<p class="project-switcher__section-title">
					{{ $t('project.projects') }}
				</p>
				<div class="project-switcher__projects">
					<RouterLink
						v-for="project in projects"
						:key="project.id"
						:to="{name: 'project.index', params: {projectId: project.id}}"
						class="project-switcher__project dropdown-item"
						:class="{'is-current': project.id === currentProject?.id}"
						@click="close"
					>
						<span
							class="project-switcher__dot"
							:style="{backgroundColor: project.hex_color || 'var(--accent-primary)'}"
							aria-hidden="true"
						/>
						<span class="project-switcher__project-title">{{ getProjectTitle(project) }}</span>
					</RouterLink>
					<p
						v-if="projects.length === 0 && favoriteProjects.length === 0"
						class="project-switcher__empty"
					>
						{{ $t('navigation.switcher.empty') }}
					</p>
				</div>

				<div class="project-switcher__footer">
					<RouterLink
						:to="{name: 'projects.index'}"
						class="project-switcher__action project-switcher__action--footer dropdown-item"
						@click="close"
					>
						<Icon
							icon="layer-group"
							class="project-switcher__action-icon"
						/>
						<span class="project-switcher__action-label">{{ $t('project.projects') }}</span>
					</RouterLink>
				</div>
			</div>
		</template>
	</Dropdown>
</template>

<script setup lang="ts">
import {computed} from 'vue'
import {useI18n} from 'vue-i18n'

import Dropdown from '@/components/misc/Dropdown.vue'
import BaseButton from '@/components/base/BaseButton.vue'
import Icon from '@/components/misc/Icon'

import {useProjects} from '@/composables/useProjects'
import {useCurrentProject} from '@/composables/useCurrentProject'

import {getProjectTitle} from '@/helpers/getProjectTitle'

const {t} = useI18n({useScope: 'global'})

const projectList = useProjects()
const {currentProject} = useCurrentProject()

const favoriteProjects = computed(() => projectList.favoriteProjects ?? [])
const projects = computed(() => {
	const favoriteIds = new Set(favoriteProjects.value.map(project => project.id))
	return (projectList.notArchivedRootProjects ?? []).filter(project => !favoriteIds.has(project.id))
})

const totalProjects = computed(() => favoriteProjects.value.length + projects.value.length)
const projectCountText = computed(() =>
	t('navigation.switcher.projectCount', {count: totalProjects.value}, totalProjects.value),
)

const contextTitle = computed(() =>
	currentProject.value !== null ? getProjectTitle(currentProject.value) : t('navigation.dashboard'),
)
const contextSubtitle = computed(() =>
	currentProject.value !== null ? t('navigation.switcher.current') : projectCountText.value,
)
const monogram = computed(() => contextTitle.value.trim().charAt(0).toUpperCase() || 'V')
const contextColor = computed(() => (
	currentProject.value?.hex_color || 'var(--accent-primary)'
))
</script>

<style lang="scss" scoped>
.project-switcher {
	max-inline-size: 16rem;

	@media screen and (max-width: $tablet) {
		max-inline-size: 9rem;
	}
}

.project-switcher__trigger {
	display: inline-flex;
	align-items: center;
	gap: var(--space-2);
	max-inline-size: 100%;
	min-inline-size: 0;
	padding: var(--space-1) var(--space-2);
	border-radius: var(--radius-md);
	color: var(--text-primary);
	transition: background-color var(--transition-fast);

	&:hover {
		background-color: var(--surface-elevated);
	}

	&:focus-visible {
		outline: 2px solid var(--accent-primary);
		outline-offset: 2px;
	}
}

.project-switcher__badge {
	display: inline-flex;
	align-items: center;
	justify-content: center;
	flex: 0 0 auto;
	inline-size: 1.75rem;
	block-size: 1.75rem;
	border-radius: var(--radius-md);
	background-color: var(--accent-primary);
	color: #ffffff;
	font-family: var(--font-display);
	font-size: var(--text-meta);
	font-weight: 700;
	text-transform: uppercase;
}

.project-switcher__badge--large {
	inline-size: 2.25rem;
	block-size: 2.25rem;
	border-radius: var(--radius-lg);
	font-size: var(--text-body);
}

.project-switcher__context {
	display: flex;
	flex-direction: column;
	min-inline-size: 0;
	text-align: start;

	@media screen and (max-width: $tablet) {
		display: none;
	}
}

.project-switcher__title {
	font-family: var(--font-display);
	font-size: var(--text-meta);
	font-weight: 700;
	line-height: var(--leading-tight);
	white-space: nowrap;
	overflow: hidden;
	text-overflow: ellipsis;
}

.project-switcher__subtitle {
	font-size: var(--text-meta-xs);
	color: var(--text-secondary);
	line-height: var(--leading-tight);
	white-space: nowrap;
	overflow: hidden;
	text-overflow: ellipsis;
}

.project-switcher__chevron {
	flex: 0 0 auto;
	font-size: var(--text-meta-xs);
	color: var(--text-secondary);
}

.project-switcher__panel {
	inline-size: 20rem;
	max-inline-size: calc(100vw - 2rem);
	padding: var(--space-1);
	text-align: start;
}

.project-switcher__current {
	display: flex;
	align-items: center;
	gap: var(--space-3);
	padding: var(--space-2);
	border: 1px solid var(--border-subtle);
	border-radius: var(--radius-md);
	background-color: var(--surface-primary);
}

.project-switcher__current-text {
	display: flex;
	flex-direction: column;
	min-inline-size: 0;
	flex: 1;
}

.project-switcher__current-title {
	font-family: var(--font-display);
	font-size: var(--text-meta);
	font-weight: 700;
	color: var(--text-primary);
	white-space: nowrap;
	overflow: hidden;
	text-overflow: ellipsis;
}

.project-switcher__current-subtitle {
	font-size: var(--text-meta-xs);
	color: var(--text-secondary);
}

.project-switcher__check {
	color: var(--accent-primary);
	font-size: var(--text-meta);
}

.project-switcher__actions {
	display: grid;
	grid-template-columns: repeat(2, minmax(0, 1fr));
	gap: var(--space-1);
	padding-block: var(--space-2);
	border-block-end: 1px solid var(--border-subtle);
	margin-block-end: var(--space-1);
}

.project-switcher__action {
	display: flex;
	align-items: center;
	gap: var(--space-2);
	padding: var(--space-2);
	border-radius: var(--radius-md);
	color: var(--text-secondary);
	font-size: var(--text-meta-xs);
	font-weight: 600;
	text-decoration: none;
	white-space: nowrap;

	&:hover,
	&:focus-visible {
		background-color: var(--surface-elevated);
		color: var(--text-primary);
	}
}

.project-switcher__action-icon {
	flex: 0 0 auto;
	font-size: var(--text-meta-xs);
}

.project-switcher__action-label {
	min-inline-size: 0;
	overflow: hidden;
	text-overflow: ellipsis;
}

.project-switcher__section-title {
	margin: 0;
	padding: var(--space-1) var(--space-2);
	font-size: var(--text-meta-xs);
	font-weight: 700;
	letter-spacing: 0.04em;
	text-transform: uppercase;
	color: var(--text-secondary);
}

.project-switcher__projects {
	display: flex;
	flex-direction: column;
}

.project-switcher__project {
	display: flex;
	align-items: center;
	gap: var(--space-2);
	inline-size: 100%;
	padding: var(--space-2);
	border-radius: var(--radius-md);
	color: var(--text-primary);
	font-size: var(--text-meta);
	text-decoration: none;

	&:hover,
	&:focus-visible {
		background-color: var(--surface-elevated);
	}

	&.is-current {
		background-color: color-mix(in srgb, var(--accent-primary) 10%, transparent);
		color: var(--accent-primary);
		font-weight: 600;
	}
}

.project-switcher__project-icon {
	flex: 0 0 auto;
	font-size: var(--text-meta-xs);
	color: var(--text-secondary);
}

.project-switcher__dot {
	flex: 0 0 auto;
	inline-size: 0.75rem;
	block-size: 0.75rem;
	border-radius: var(--radius-sm);
	background-color: var(--accent-primary);
}

.project-switcher__project-title {
	min-inline-size: 0;
	overflow: hidden;
	text-overflow: ellipsis;
	white-space: nowrap;
}

.project-switcher__empty {
	margin: 0;
	padding: var(--space-3) var(--space-2);
	color: var(--text-secondary);
	font-size: var(--text-meta-xs);
}

.project-switcher__footer {
	margin-block-start: var(--space-1);
	padding-block-start: var(--space-1);
	border-block-start: 1px solid var(--border-subtle);
}

.project-switcher__action--footer {
	font-size: var(--text-meta-xs);
}
</style>
