<template>
	<div
		class="content teams-directory loader-container"
		:class="{ 'is-loading': loading}"
	>
		<header class="teams-header">
			<h1 class="teams-title text-page-title">
				{{ $t('team.title') }}
			</h1>
			<XButton
				:to="{name:'teams.create'}"
				icon="plus"
			>
				{{ $t('team.create.title') }}
			</XButton>
		</header>

		<Card
			v-if="teams.length > 0"
			:padding="false"
			:has-content="false"
		>
			<ul class="teams">
				<li
					v-for="team in teams"
					:key="team.id"
				>
					<RouterLink :to="{name: 'teams.edit', params: {id: team.id}}">
						<p>
							{{ team.name }}
						</p>
					</RouterLink>
				</li>
			</ul>
		</Card>
		<EmptyState
			v-else-if="!isFetching"
			icon="users"
			:title="$t('team.noTeams')"
		>
			<template #actions>
				<XButton
					:to="{name:'teams.create'}"
					icon="plus"
				>
					{{ $t('team.create.title') }}
				</XButton>
			</template>
		</EmptyState>
		<Pagination
			:total-pages="totalPages"
			:current-page="page"
		/>
	</div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import {useRouteQuery} from '@vueuse/router'

import Card from '@/components/misc/Card.vue'
import EmptyState from '@/components/misc/EmptyState.vue'
import Pagination from '@/components/misc/Pagination.vue'
import {normalizePageNumber} from '@/client/queries/pagination'
import {useClampedPage} from '@/composables/useClampedPage'
import {useTeamsPage} from '@/composables/useTeams'
import { useTitle } from '@/composables/useTitle'
import {useDelayedLoading} from '@/composables/useDelayedLoading'

const { t } = useI18n({useScope: 'global'})
useTitle(() => t('team.title'))

const page = useRouteQuery('page', '1', {transform: normalizePageNumber})
const teamsPage = useTeamsPage(page)
const {teams, totalPages, isFetching} = teamsPage
useClampedPage(page, teamsPage)
const loading = useDelayedLoading(isFetching)
</script>

<style lang="scss" scoped>
.teams-directory {
	inline-size: 100%;
}

.teams-header {
	display: flex;
	flex-wrap: wrap;
	align-items: center;
	justify-content: space-between;
	gap: var(--space-4, 1rem);
	margin-block-end: var(--space-5, 1.25rem);
}

.teams-title {
	margin: 0;
	color: var(--text-primary, var(--text-strong));
}

ul.teams {
	padding: 0;
	margin-block: 0;
	margin-inline: 0;
	border-radius: var(--radius-lg, $radius);
	overflow: hidden;

	li {
		list-style: none;
		margin: 0;
		border-block-end: 1px solid var(--border-subtle, var(--border));

		a {
			color: var(--text-primary, var(--text));
			display: block;
			padding: var(--space-3, 0.75rem) var(--space-4, 1rem);
			transition: background-color var(--transition-base, $transition);

			&:hover {
				background: var(--surface-elevated, var(--grey-100));
			}
		}
	}

	li:last-child {
		border-block-end: none;
	}
}
</style>
