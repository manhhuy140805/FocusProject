<template>
	<SharingList
		v-model:search="search"
		:project-id="projectId"
		:user-is-admin="userIsAdmin"
		:shares="data ?? []"
		:candidates="teams"
		:search-loading="isFetching"
		search-label="name"
		:is-mutating="createShare.isPending.value || updateShare.isPending.value || deleteShare.isPending.value"
		:type-name="$t('project.share.userTeam.typeTeam', 1)"
		:type-names="$t('project.share.userTeam.typeTeam', 2)"
		:columns="[$t('project.share.userTeam.team'), $t('project.share.userTeam.teamDescription')]"
		:description="$t('project.share.userTeam.teamsDescription')"
		:read-only="team => Boolean(team.external_id)"
		:share-name="team => team.name ?? ''"
		:add="(projectId, team) => createShare.mutateAsync({projectId, teamId: team.id})"
		:update-permission="(projectId, share, permission) => updateShare.mutateAsync({projectId, teamId: share.id, permission})"
		:remove="(projectId, share) => deleteShare.mutateAsync({projectId, teamId: share.id})"
	>
		<template #candidate="{candidate}">
			<span class="search-result">{{ candidate.name }}</span>
		</template>
		<template #share="{share}">
			<td class="member-section__name">
				<RouterLink
					:to="{name: 'teams.edit', params: {id: share.id}}"
					class="member-section__team-link"
				>
					{{ share.name }}
				</RouterLink>
			</td>
			<td class="member-section__detail">
				{{ share.description }}
			</td>
		</template>
	</SharingList>
</template>

<script setup lang="ts">
import {computed, ref} from 'vue'
import {useQuery} from '@tanstack/vue-query'
import {projectTeamSharesQuery, useCreateProjectTeamShareMutation, useUpdateProjectTeamShareMutation, useDeleteProjectTeamShareMutation} from '@/client/queries/projectShares'
import {useTeamSearch} from '@/composables/useTeams'
import {useConfigStore} from '@/stores/config'
import SharingList from '@/components/sharing/SharingList.vue'

const props = defineProps<{
	projectId: number
	userIsAdmin: boolean
}>()

const configStore = useConfigStore()

const {data} = useQuery(computed(() => ({...projectTeamSharesQuery(props.projectId), enabled: props.projectId > 0})))
const search = ref('')
const {teams, isFetching} = useTeamSearch({search, includePublic: () => configStore.public_teams_enabled, enabled: () => search.value !== ''})

const createShare = useCreateProjectTeamShareMutation()
const updateShare = useUpdateProjectTeamShareMutation()
const deleteShare = useDeleteProjectTeamShareMutation()
</script>

<style lang="scss" scoped>
.member-section__team-link {
	font-weight: 500;
	color: var(--text-primary, var(--text-strong));

	&:hover {
		color: var(--accent-primary, var(--primary));
	}
}

.member-section__detail {
	color: var(--text-secondary, var(--text));
	font-size: var(--text-sm, 0.875rem);
	overflow-wrap: break-word;
}
</style>
