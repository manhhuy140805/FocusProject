<template>
	<ul
		class="project-grid"
		:class="{'show-even-number-of-projects': showEvenNumberOfProjects}"
	>
		<li
			v-for="(item, index) in filteredProjects"
			:key="`project_${item.id}_${index}`"
			class="project-grid-item"
		>
			<ProjectCard
				:project="item"
				:parent-project="parentProjects[item.parent_project_id] ?? null"
			/>
		</li>
	</ul>
</template>

<script lang="ts" setup>
import {computed} from 'vue'
import type {ProjectResponse} from '@/client/queries/projects'

import ProjectCard from './ProjectCard.vue'

const props = withDefaults(defineProps<{
	projects: ProjectResponse[],
	showArchived?: boolean,
	itemLimit?: boolean,
	showEvenNumberOfProjects?: boolean,
	parentProjects?: Record<number, ProjectResponse>,
}>(), {
	showArchived: false,
	itemLimit: false,
	showEvenNumberOfProjects: false,
	parentProjects: () => ({}),
})

const filteredProjects = computed(() => {
	return props.showArchived
		? props.projects
		: props.projects.filter(project => !project.is_archived)
})
</script>

<style lang="scss" scoped>
.project-grid {
	--project-grid-gap: var(--space-4, 1rem);
	margin: 0;
	padding: 0;
	list-style-type: none;
	display: grid;
	grid-template-columns: repeat(auto-fill, minmax(260px, 1fr));
	grid-auto-rows: minmax(150px, auto);
	gap: var(--project-grid-gap);

	@media screen and (max-width: $mobile) {
		grid-template-columns: 1fr;
	}

	&.show-even-number-of-projects {
		@media screen and (min-width: $widescreen) {
			.project-grid-item:nth-child(5) {
				display: none;
			}
		}
	}
}

.project-grid-item {
	display: grid;
	margin-block-start: 0;
}
</style>
