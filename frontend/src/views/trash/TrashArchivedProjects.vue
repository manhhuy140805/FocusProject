<template>
	<div class="trash-tab">
		<div class="trash-section-header">
			<h2 class="trash-section-title">
				{{ $t('trash.allArchivedProjects') }}
			</h2>
			<Badge
				v-if="!isLoading"
				size="sm"
				variant="neutral"
			>
				{{ projects.length }}
			</Badge>
		</div>

		<div
			v-if="isLoading && projects.length === 0"
			v-cy="'archivedProjectsLoading'"
			class="trash-loading"
			aria-busy="true"
		>
			<span
				v-for="row in 3"
				:key="row"
				class="trash-loading__row"
			/>
		</div>

		<Card
			v-else-if="projects.length > 0"
			:padding="false"
			:has-content="false"
		>
			<ul class="trashed-projects">
				<li
					v-for="project in projects"
					:key="project.id"
					v-cy="'archivedProject'"
					:data-archived-row="project.id"
					class="trashed-project"
				>
					<ColorBubble
						v-if="getHexColor(project.hex_color)"
						:color="getHexColor(project.hex_color)"
					/>
					<span class="trashed-project__identifier">{{ project.identifier }}</span>
					<RouterLink
						:to="{name: 'project.index', params: {projectId: project.id}}"
						class="trashed-project__title"
					>
						{{ project.title }}
					</RouterLink>
					<span
						v-if="parentLabel(project)"
						class="trashed-project__parent"
					>
						{{ parentLabel(project) }}
					</span>
					<span
						v-tooltip="formatDateLong(project.updated)"
						class="trashed-project__meta"
					>
						{{ updatedLabel(project) }}
					</span>
					<BaseButton
						v-if="canUnarchive(project)"
						v-tooltip="$t('trash.unarchive')"
						v-cy="'unarchiveProject'"
						class="trash-action"
						:aria-label="$t('trash.unarchive')"
						:aria-disabled="isPending(project.id) || undefined"
						@click="unarchive(project)"
					>
						<Icon icon="undo" />
					</BaseButton>
				</li>
			</ul>
		</Card>

		<div
			v-else
			v-cy="'archivedProjectsEmpty'"
			class="trash-empty"
		>
			<EmptyState
				compact
				icon="archive"
				:title="$t('trash.noArchivedProjects')"
				:description="$t('trash.archivedProjectsHint')"
			/>
		</div>
	</div>
</template>

<script setup lang="ts">
import {computed, reactive} from 'vue'
import {useI18n} from 'vue-i18n'

import BaseButton from '@/components/base/BaseButton.vue'
import Badge from '@/components/misc/Badge.vue'
import Card from '@/components/misc/Card.vue'
import ColorBubble from '@/components/misc/ColorBubble.vue'
import EmptyState from '@/components/misc/EmptyState.vue'

import {useProjects} from '@/composables/useProjects'
import {useDateDisplay} from '@/composables/useDateDisplay'
import {useTimeFormat} from '@/composables/useTimeFormat'
import {useUpdateProjectMutation} from '@/client/queries/projects'
import {PERMISSIONS} from '@/constants/permissions'
import {getHexColor} from '@/helpers/ticket'
import {formatDateLong, formatDisplayDateFormat} from '@/helpers/time/formatDate'

import type {ProjectResponse} from '@/client/queries/projects'

const {t} = useI18n({useScope: 'global'})
const projectList = useProjects()
const updateMutation = useUpdateProjectMutation(t('trash.unarchiveSuccess'))
const dateDisplay = useDateDisplay()
const timeFormat = useTimeFormat()
const {store: dateDisplayFormat} = dateDisplay
const {store: timeFormatValue} = timeFormat

const projects = computed(() => projectList.projectsArray
	.filter(project => project.is_archived)
	.sort((a, b) => a.title.localeCompare(b.title)))
const isLoading = computed(() => projectList.isLoading)

const pending = reactive(new Set<number>())
function isPending(projectId: number) {
	return pending.has(projectId)
}

function canUnarchive(project: ProjectResponse): boolean {
	return (project.max_permission ?? PERMISSIONS.ADMIN) >= PERMISSIONS.READ_WRITE
}

function updatedLabel(project: ProjectResponse): string {
	return t('trash.updatedAt', {
		date: formatDisplayDateFormat(project.updated, dateDisplayFormat.value, timeFormatValue.value),
	})
}

function parentLabel(project: ProjectResponse): string {
	const ancestors = projectList.getAncestors(project)
	return ancestors
		.slice(0, -1)
		.map(ancestor => ancestor.title)
		.join(' › ')
}

async function unarchive(project: ProjectResponse) {
	if (!canUnarchive(project) || pending.has(project.id)) {
		return
	}
	pending.add(project.id)
	try {
		await updateMutation.mutateAsync({...project, is_archived: false})
	} catch {
		// The mutation's onError already toasted it
	} finally {
		pending.delete(project.id)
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

.trash-loading {
	display: flex;
	flex-direction: column;
	gap: var(--space-2, 0.5rem);
	padding: var(--space-4, 1rem);
	border: 1px solid var(--border-subtle, var(--border));
	border-radius: var(--radius-lg, 12px);
	background-color: var(--surface-primary, var(--white));
}

.trash-loading__row {
	block-size: 2.25rem;
	border-radius: var(--radius-md, 8px);
	background: linear-gradient(90deg, var(--surface-elevated) 25%, var(--border-subtle) 50%, var(--surface-elevated) 75%);
	background-size: 200% 100%;
	animation: trash-loading 1.4s ease-in-out infinite;
}

@keyframes trash-loading {
	from {
		background-position: 200% 0;
	}

	to {
		background-position: -200% 0;
	}
}

@media (prefers-reduced-motion: reduce) {
	.trash-loading__row {
		animation: none;
	}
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
	border-radius: var(--radius-md, 8px);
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
	text-decoration: none;

	&:hover {
		color: var(--link, var(--primary));
		text-decoration: underline;
	}
}

.trashed-project__parent {
	color: var(--text-muted, var(--grey-500));
	font-size: var(--text-meta, 0.8125rem);
}

.trashed-project__meta {
	margin-inline-start: auto;
	padding-inline: var(--space-1, 0.25rem) var(--space-2, 0.5rem);
	color: var(--text-secondary, var(--grey-500));
	font-size: var(--text-meta, 0.8125rem);
	white-space: nowrap;
}

.trash-action {
	display: inline-flex;
	align-items: center;
	justify-content: center;
	inline-size: 2rem;
	block-size: 2rem;
	border-radius: var(--radius-md, $radius);
	color: var(--text-secondary, var(--grey-500));
	transition:
		color var(--transition-base, $transition),
		background-color var(--transition-base, $transition);

	&:hover {
		color: var(--primary);
		background-color: var(--surface-elevated, var(--grey-200));
	}
}
</style>
