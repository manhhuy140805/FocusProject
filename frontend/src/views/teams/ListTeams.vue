<template>
	<div
		class="content teams-directory loader-container"
		:class="{ 'is-loading': loading}"
	>
		<header class="teams-header">
			<div>
				<h1 class="teams-title text-page-title">
					{{ $t('team.title') }}
				</h1>
				<p class="teams-subtitle">
					{{ $t('team.subtitle') }}
				</p>
			</div>
			<XButton
				:to="{name:'teams.create'}"
				variant="primary"
				icon="plus"
			>
				{{ $t('team.create.title') }}
			</XButton>
		</header>

		<Card
			v-if="teams.length > 0"
			:padding="false"
			:has-content="false"
			class="teams-table-card"
		>
			<div class="teams-table">
				<table class="table has-actions is-hoverable is-fullwidth">
					<thead>
						<tr>
							<th>{{ $t('project.share.userTeam.team') }}</th>
							<th>{{ $t('team.attributes.description') }}</th>
							<th>{{ $t('team.attributes.members') }}</th>
							<th>{{ $t('team.attributes.created') }}</th>
							<th><span class="is-sr-only">{{ $t('misc.actions') }}</span></th>
						</tr>
					</thead>
					<tbody>
						<tr
							v-for="team in teams"
							:key="team.id"
						>
							<td class="teams-table__name">
								<RouterLink :to="{name: 'teams.edit', params: {id: team.id}}">
									{{ team.name }}
								</RouterLink>
							</td>
							<td class="teams-table__description">
								{{ team.description || '—' }}
							</td>
							<td class="teams-table__members">
								{{ team.members?.length ?? 0 }}
							</td>
							<td class="teams-table__created">
								<TimeDisplay :date="team.created" />
							</td>
							<td class="actions teams-table__actions">
								<XButton
									variant="secondary"
									:to="{name: 'teams.edit', params: {id: team.id}}"
								>
									{{ $t('misc.open') }}
								</XButton>
							</td>
						</tr>
					</tbody>
				</table>
			</div>
		</Card>
		<EmptyState
			v-else-if="!isFetching"
			icon="users"
			:title="$t('team.noTeams')"
		>
			<template #actions>
				<XButton
					:to="{name:'teams.create'}"
					variant="primary"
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
import TimeDisplay from '@/components/misc/TimeDisplay.vue'
import XButton from '@/components/input/Button.vue'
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

.teams-subtitle {
	margin: var(--space-1, 0.25rem) 0 0;
	color: var(--text-secondary, var(--text));
	font-size: var(--text-sm, 0.875rem);
}

.teams-table-card {
	overflow: hidden;

	:deep(.card-content) {
		padding: 0;
	}
}

.teams-table {
	overflow-x: auto;

	table {
		margin-block-end: 0;
	}

	th {
		font-size: var(--text-xs, 0.75rem);
		font-weight: 600;
		text-transform: uppercase;
		letter-spacing: 0.04em;
		color: var(--text-muted, var(--text-secondary));
		white-space: nowrap;
	}
}

.teams-table__name a {
	font-weight: 600;
	color: var(--text-primary, var(--text-strong));

	&:hover {
		color: var(--accent-primary, var(--primary));
	}
}

.teams-table__description {
	max-inline-size: 30rem;
	color: var(--text-secondary, var(--text));
}

.teams-table__members,
.teams-table__created {
	white-space: nowrap;
	color: var(--text-secondary, var(--text));
}

.teams-table__actions {
	text-align: end;
	white-space: nowrap;
}

// Table rows become cards on mobile.
@media screen and (max-width: $mobile) {
	.teams-table {
		table,
		tbody,
		tr,
		td {
			display: block;
			inline-size: 100%;
		}

		thead {
			display: none;
		}

		tbody tr {
			padding: var(--space-3, 0.75rem);
			border-block-end: 1px solid var(--border-subtle, var(--border));
		}

		td {
			padding: 0;
			border: none;
		}

		.teams-table__description {
			margin-block: var(--space-1, 0.25rem);
			max-inline-size: none;
		}

		.teams-table__actions {
			text-align: start;
			margin-block-start: var(--space-2, 0.5rem);
		}
	}
}
</style>
