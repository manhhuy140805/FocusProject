<template>
	<CreateEdit
		v-model:loading="loadingModel"
		:title="$t('project.duplicate.title')"
		primary-icon="paste"
		:primary-label="$t('project.duplicate.label')"
		:primary-disabled="Boolean(loadError)"
		inline
		@primary="duplicate"
	>
		<ErrorMessage v-if="loadError" />
		<div
			v-else
			class="project-duplicate__fields"
		>
			<p class="project-duplicate__text">
				{{ $t('project.duplicate.text') }}
			</p>
			<ProjectSearch v-model="parentProject" />
			<FancyCheckbox v-model="duplicateShares">
				{{ $t('project.duplicate.shares') }}
			</FancyCheckbox>
		</div>
	</CreateEdit>
</template>

<script setup lang="ts">
import {computed, ref, watch} from 'vue'
import {useRoute, useRouter} from 'vue-router'
import {useI18n} from 'vue-i18n'

import CreateEdit from '@/components/misc/CreateEdit.vue'
import ProjectSearch from '@/components/tickets/partials/ProjectSearch.vue'
import FancyCheckbox from '@/components/input/FancyCheckbox.vue'
import ErrorMessage from '@/components/misc/Error.vue'

import {useTitle} from '@/composables/useTitle'
import {useProject} from '@/composables/useProject'
import {useProjects} from '@/composables/useProjects'
import type {ProjectResponse} from '@/client/queries/projects'
import {useDuplicateProjectMutation} from '@/client/queries/projects'

const {t} = useI18n({useScope: 'global'})
useTitle(() => t('project.duplicate.title'))

const route = useRoute()
const router = useRouter()
const projectList = useProjects()

const {project, isLoading, isLoaded, error: loadError} = useProject(() => Number(route.params.projectId))
const duplicateProject = useDuplicateProjectMutation()

const parentProject = ref<ProjectResponse | null>(null)
const duplicateShares = ref(true)
const isDuplicating = ref(false)

const loadingModel = computed({
	get: () => isDuplicating.value || isLoading.value,
	set(value: boolean) {
		isDuplicating.value = value
	},
})
watch(
	() => projectList.projects[project.value.parent_project_id],
	parent => parentProject.value = parent ?? null,
	{immediate: true},
)

async function duplicate() {
	if (isDuplicating.value || !isLoaded.value) {
		return
	}
	isDuplicating.value = true

	try {
		const duplicated = await duplicateProject.mutateAsync({
			projectId: project.value.id,
			parentProjectId: parentProject.value?.id ?? 0,
			duplicateShares: duplicateShares.value,
		})
		await router.push({name: 'project.index', params: {projectId: duplicated.id}})
	} finally {
		isDuplicating.value = false
	}
}
</script>

<style lang="scss" scoped>
.project-duplicate__fields {
	display: flex;
	flex-direction: column;
	gap: var(--space-4, 1rem);
}

.project-duplicate__text {
	margin: 0;
	color: var(--text-secondary, var(--text));
	line-height: var(--leading-normal, 1.5);
}
</style>
