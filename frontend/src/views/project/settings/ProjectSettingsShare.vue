<template>
	<div class="project-share">
		<p class="project-share__intro">
			{{ $t('project.share.userTeam.pageDescription') }}
		</p>

		<template v-if="project">
			<UserSharing
				:project-id="project.id"
				:user-is-admin="userIsAdmin"
			/>
			<TeamSharing
				:project-id="project.id"
				:user-is-admin="userIsAdmin"
			/>
		</template>

		<div
			v-if="configStore.link_sharing_enabled && userIsAdmin"
			class="project-share__card"
		>
			<LinkSharing :project-id="projectId" />
		</div>
	</div>
</template>


<script lang="ts" setup>
import {computed, watchEffect} from 'vue'
import {useQuery} from '@tanstack/vue-query'
import {useRoute} from 'vue-router'
import {useI18n} from 'vue-i18n'

import {PERMISSIONS} from '@/constants/permissions'

import LinkSharing from '@/components/sharing/LinkSharing.vue'
import TeamSharing from '@/components/sharing/TeamSharing.vue'
import UserSharing from '@/components/sharing/UserSharing.vue'

import {useBaseStore} from '@/stores/base'
import {useConfigStore} from '@/stores/config'
import {projectQuery} from '@/client/queries/projects'
import {useTitle} from '@/composables/useTitle'

defineOptions({name: 'ProjectSettingShare'})

const {t} = useI18n({useScope: 'global'})

const route = useRoute()
const projectId = computed(() => Number(route.params.projectId))
const {data: project} = useQuery(computed(() => ({...projectQuery(projectId.value), enabled: projectId.value > 0})))

useTitle(() => project.value?.title
	? t('project.settings.membersFor', {project: project.value.title})
	: t('project.settings.members'),
)

const configStore = useConfigStore()

const userIsAdmin = computed(() => project.value?.max_permission === PERMISSIONS.ADMIN)

const baseStore = useBaseStore()
watchEffect(() => {
	if (project.value) baseStore.setCurrentProject(project.value)
})
</script>

<style lang="scss" scoped>
.project-share {
	display: flex;
	flex-direction: column;
	gap: var(--space-4, 1rem);
}

.project-share__intro {
	margin: 0;
	color: var(--text-secondary, var(--text));
	font-size: var(--text-sm, 0.875rem);
}

.project-share__card {
	background: var(--surface-primary, var(--white));
	border: 1px solid var(--border-subtle, var(--border));
	border-radius: var(--radius-lg, 12px);
	box-shadow: var(--shadow-sm);
	padding: var(--space-5, 1.25rem);
}
</style>
