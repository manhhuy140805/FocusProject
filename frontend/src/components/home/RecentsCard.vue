<template>
	<section
		class="recents"
		:aria-label="$t('home.recentsTitle')"
	>
		<header class="recents__header">
			<h2 class="recents__title">
				{{ $t('home.recentsTitle') }}
			</h2>
			<RouterLink
				:to="{name: 'projects.index'}"
				class="recents__link"
			>
				{{ $t('home.allProjects') }}
			</RouterLink>
		</header>

		<ul class="recents__list">
			<li
				v-for="project in projects"
				:key="project.id"
				class="recents__item"
			>
				<RouterLink
					:to="{name: 'project.index', params: {projectId: project.id}}"
					class="recents__row"
				>
					<span
						class="recents__dot"
						:style="{backgroundColor: project.hex_color || undefined}"
						aria-hidden="true"
					/>
					<span
						v-if="project.identifier"
						class="recents__identifier"
					>
						{{ project.identifier }}
					</span>
					<span class="recents__name">
						{{ project.title }}
					</span>
					<span
						class="recents__chevron"
						aria-hidden="true"
					>
						<Icon icon="angle-right" />
					</span>
				</RouterLink>
			</li>
		</ul>
	</section>
</template>

<script setup lang="ts">
import Icon from '@/components/misc/Icon'
import type {ProjectResponse} from '@/client/queries/projects'

defineProps<{
	projects: ProjectResponse[],
}>()
</script>

<style lang="scss" scoped>
.recents {
	background-color: var(--surface-primary);
	border: 1px solid var(--border-subtle);
	border-radius: var(--radius-lg);
	box-shadow: var(--shadow-sm);
	padding-block: var(--space-4);
	padding-inline: var(--space-5);
}

.recents__header {
	display: flex;
	align-items: baseline;
	justify-content: space-between;
	gap: var(--space-3);
	margin-block-end: var(--space-3);
}

.recents__title {
	margin: 0;
	font-family: var(--font-display);
	font-size: var(--text-card-title, 1.0625rem);
	font-weight: 700;
	color: var(--text-primary);
	line-height: var(--leading-tight);
}

.recents__link {
	font-size: var(--text-body, 0.875rem);
	font-weight: 600;
	color: var(--accent-primary);
	text-decoration: none;

	&:hover,
	&:focus-visible {
		text-decoration: underline;
	}
}

.recents__list {
	margin: 0;
	padding: 0;
	list-style: none;
	display: flex;
	flex-direction: column;
	gap: var(--space-1);
}

.recents__row {
	display: flex;
	align-items: center;
	gap: var(--space-3);
	padding-block: var(--space-2);
	padding-inline: var(--space-2);
	border-radius: var(--radius-md);
	color: var(--text-primary);
	text-decoration: none;
	transition: background-color 0.15s ease;

	&:hover,
	&:focus-visible {
		background-color: var(--surface-elevated);
	}
}

.recents__dot {
	flex-shrink: 0;
	inline-size: 0.625rem;
	block-size: 0.625rem;
	border-radius: var(--radius-full);
	background-color: var(--accent-primary);
}

.recents__identifier {
	flex-shrink: 0;
	font-size: var(--text-meta, 0.75rem);
	font-weight: 600;
	color: var(--text-secondary);
	font-variant-numeric: tabular-nums;
}

.recents__name {
	flex: 1;
	min-inline-size: 0;
	overflow: hidden;
	text-overflow: ellipsis;
	white-space: nowrap;
	font-size: var(--text-body, 0.875rem);
	font-weight: 500;
}

.recents__chevron {
	flex-shrink: 0;
	color: var(--text-secondary);
	font-size: 0.625rem;
}

@media (prefers-reduced-motion: reduce) {
	.recents__row {
		transition: none;
	}
}
</style>
