<template>
	<SharingList
		v-model:search="search"
		:project-id="projectId"
		:user-is-admin="userIsAdmin"
		:shares="shares"
		:candidates="candidates"
		:search-loading="isFetching"
		search-label="username"
		:is-mutating="createShare.isPending.value || updateShare.isPending.value || deleteShare.isPending.value"
		:type-name="$t('project.share.userTeam.typeUser', 1)"
		:type-names="$t('project.share.userTeam.typeUser', 2)"
		:columns="[$t('project.share.userTeam.name'), $t('project.share.userTeam.username'), $t('project.share.userTeam.email')]"
		:description="$t('project.share.userTeam.usersDescription')"
		:share-name="getDisplayName"
		:add="(projectId, user) => createShare.mutateAsync({projectId, username: user.username})"
		:update-permission="(projectId, share, permission) => updateShare.mutateAsync({projectId, username: share.username, permission})"
		:remove="(projectId, share) => deleteShare.mutateAsync({projectId, username: share.username})"
	>
		<template #candidate="{candidate}">
			<User
				:avatar-size="24"
				:show-username="true"
				:user="candidate"
			/>
		</template>
		<template #share="{share}">
			<td class="member-section__name">
				<div class="member-section__person">
					<User
						:avatar-size="28"
						:user="share"
					/>
					<span
						v-if="share.id === authStore.info?.id"
						class="member-section__you"
					>{{ $t('project.share.userTeam.you') }}</span>
				</div>
			</td>
			<td class="member-section__detail">
				{{ share.username }}
			</td>
			<td class="member-section__detail is-breakable">
				{{ share.email }}
			</td>
		</template>
	</SharingList>
</template>

<script setup lang="ts">
import {computed, ref} from 'vue'
import {useQuery} from '@tanstack/vue-query'
import {projectUserSharesQuery, useCreateProjectUserShareMutation, useUpdateProjectUserShareMutation, useDeleteProjectUserShareMutation} from '@/client/queries/projectShares'
import {useUserSearch} from '@/composables/useUserSearch'
import {getDisplayName} from '@/helpers/user'
import {useAuthStore} from '@/stores/auth'
import SharingList from '@/components/sharing/SharingList.vue'
import User from '@/components/misc/User.vue'

const props = defineProps<{
	projectId: number
	userIsAdmin: boolean
}>()

const authStore = useAuthStore()

function hasUsername<T extends {username?: string}>(user: T): user is T & {username: string} {
	return Boolean(user.username)
}

const {data} = useQuery(computed(() => ({...projectUserSharesQuery(props.projectId), enabled: props.projectId > 0})))
const shares = computed(() => (data.value ?? []).filter(hasUsername))
const search = ref('')
const {users, isFetching} = useUserSearch(search)
const candidates = computed(() => users.value.filter(hasUsername).filter(user => user.id !== authStore.info?.id))

const createShare = useCreateProjectUserShareMutation()
const updateShare = useUpdateProjectUserShareMutation()
const deleteShare = useDeleteProjectUserShareMutation()
</script>

<style lang="scss" scoped>
.member-section__person {
	display: flex;
	align-items: center;
	gap: var(--space-2, 0.5rem);
}

.member-section__you {
	font-size: var(--text-xs, 0.75rem);
	font-weight: 600;
	color: var(--accent-primary, var(--primary));
}

.member-section__detail {
	color: var(--text-secondary, var(--text));
	font-size: var(--text-sm, 0.875rem);

	&.is-breakable {
		overflow-wrap: break-word;
	}
}
</style>
