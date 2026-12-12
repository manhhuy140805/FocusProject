<script setup lang="ts">
import {computed, onActivated, watch, watchEffect} from 'vue'
import {useRoute, useRouter} from 'vue-router'
import {useQuery} from '@tanstack/vue-query'

import {useBaseStore} from '@/stores/base'
import {useAuthStore} from '@/stores/auth'

import {getDefaultProjectView, saveProjectView} from '@/helpers/projectView'
import {projectQuery} from '@/client/queries/projects'
import {projectInTrashFromError} from '@/client/queries/trash'

import ProjectList from '@/components/project/views/ProjectList.vue'
import ProjectGantt from '@/components/project/views/ProjectGantt.vue'
import ProjectTable from '@/components/project/views/ProjectTable.vue'
import ProjectKanban from '@/components/project/views/ProjectKanban.vue'
import ProjectInTrashNotice from '@/components/project/ProjectInTrashNotice.vue'
import Skeleton from '@/components/misc/Skeleton.vue'

import {saveProjectToHistory} from '@/modules/projectHistory'
import {useFocusAfterRemoval} from '@/composables/useFocusAfterRemoval'

const props = defineProps<{
	projectId: number,
	viewId: number,
}>()

defineOptions({
	// Matches <keep-alive :include="['project.view']"> in ContentAuth.vue
	// eslint-disable-next-line vue/multi-word-component-names, vue/component-definition-name-casing
	name: 'project.view',
})

const router = useRouter()
const route = useRoute()
const baseStore = useBaseStore()
const authStore = useAuthStore()
const project = useQuery(computed(() => projectQuery(props.projectId)))
const currentProject = computed(() => project.data.value)
const projectInTrash = computed(() => projectInTrashFromError(project.error.value))
useFocusAfterRemoval(() => projectInTrash.value !== null, () => document.getElementById('main-content'))

const currentView = computed(() => {
	return currentProject.value?.views.find(v => v.id === props.viewId)
})

const isLoadingProject = project.isPending

watch(
	() => [currentProject.value, props.viewId] as const,
	([newCurrentProject, newViewId]) => {
		if (!newCurrentProject) {
			baseStore.setCurrentProject(null)
			return
		}
		
		baseStore.setCurrentProject(newCurrentProject, newViewId)
	}, {
		deep: true,
		immediate: true,
	},
)

function redirectToDefaultViewIfNecessary() {
	if (props.viewId === 0 || !currentView.value) {
		// Project views may arrive after the router resolves.
		const view = getDefaultProjectView(
			currentProject.value?.views ?? [],
			authStore.settings.frontend_settings.default_view,
		)

		if (view) {
			router.replace({
				name: 'project.view',
				params: {
					projectId: props.projectId,
					viewId: view.id,
				},
			})
		}
	}
}

watch(
	() => props.viewId,
	redirectToDefaultViewIfNecessary,
	{immediate: true},
)

watch(
	currentProject,
	redirectToDefaultViewIfNecessary,
)

// <keep-alive> in ContentAuth.vue reuses this instance, so the immediate watch
// above does not run again when the user navigates away and back. Re-sync the
// store on reactivation, or the header and view switcher render empty.
onActivated(() => {
	if (currentProject.value) {
		baseStore.setCurrentProject(currentProject.value, props.viewId)
	} else {
		project.refetch()
	}
	redirectToDefaultViewIfNecessary()
})

watchEffect(() => {
	// Don't save to history if the user is not authenticated (e.g., during logout)
	if (authStore.authenticated) {
		saveProjectToHistory({id: props.projectId})
	}
})
watchEffect(() => saveProjectView(props.projectId, props.viewId))

watchEffect(() => baseStore.setCurrentProjectViewId(props.viewId))
</script>

<template>
	<div
		v-if="projectInTrash"
		class="content"
	>
		<ProjectInTrashNotice :in-trash="projectInTrash" />
	</div>
	<div
		v-else-if="isLoadingProject && !currentView"
		class="project-view-skeleton"
	>
		<div class="project-view-skeleton__header">
			<Skeleton
				width="14rem"
				height="2rem"
				radius="md"
				:label="$t('misc.loading')"
			/>
			<Skeleton
				width="18rem"
				height="2.25rem"
				radius="md"
			/>
		</div>
		<Skeleton
			width="100%"
			height="3.25rem"
			radius="lg"
			:lines="4"
		/>
	</div>
	<ProjectList
		v-else-if="currentView?.view_kind === 'list'"
		:project-id="projectId"
		:is-loading-project="isLoadingProject"
		:view-id
		:view="currentView"
	/>
	<ProjectGantt
		v-else-if="currentView?.view_kind === 'gantt'"
		:project-id="projectId"
		:route
		:is-loading-project="isLoadingProject"
		:view-id
		:view="currentView"
	/>
	<ProjectTable
		v-else-if="currentView?.view_kind === 'table'"
		:project-id="projectId"
		:is-loading-project="isLoadingProject"
		:view-id
		:view="currentView"
	/>
	<ProjectKanban
		v-else-if="currentView?.view_kind === 'kanban'"
		:project-id="projectId"
		:is-loading-project="isLoadingProject"
		:view-id
		:view="currentView"
	/>
</template>

<style lang="scss" scoped>
.project-view-skeleton {
	display: flex;
	flex-direction: column;
	gap: var(--space-5, 1.25rem);
	padding-block: var(--space-2, 0.5rem);
}

.project-view-skeleton__header {
	display: flex;
	flex-direction: column;
	gap: var(--space-3, 0.75rem);
}
</style>
