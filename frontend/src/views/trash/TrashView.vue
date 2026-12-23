<template>
	<div class="content trash-view">
		<header class="trash-header">
			<div class="trash-header__heading">
				<h1 class="text-page-title trash-header__title">
					{{ $t('trash.title') }}
				</h1>
				<p class="trash-header__description">
					{{ $t('trash.description') }}
				</p>
			</div>
		</header>

		<div class="trash-toolbar">
			<nav
				class="trash-tabs"
				:aria-label="$t('trash.tabs.label')"
			>
				<RouterLink
					:to="{name: 'trash.archived'}"
					class="trash-tab"
					:class="{'is-active': route.name === 'trash.archived'}"
				>
					{{ $t('trash.tabs.archivedProjects') }}
				</RouterLink>
				<RouterLink
					:to="{name: 'trash.tickets'}"
					class="trash-tab"
					:class="{'is-active': route.name === 'trash.tickets'}"
				>
					{{ $t('trash.tabs.trashedTickets') }}
				</RouterLink>
				<RouterLink
					:to="{name: 'trash.projects'}"
					class="trash-tab"
					:class="{'is-active': route.name === 'trash.projects'}"
				>
					{{ $t('trash.tabs.trashedProjects') }}
				</RouterLink>
			</nav>
			<!-- Each tab teleports its own actions here -->
			<div
				id="trash-actions"
				class="trash-header__actions"
			/>
		</div>

		<RouterView />
	</div>
</template>

<script setup lang="ts">
import {useRoute} from 'vue-router'
import {useI18n} from 'vue-i18n'

import {useTitle} from '@/composables/useTitle'

const route = useRoute()
const {t} = useI18n({useScope: 'global'})
useTitle(() => t('trash.title'))
</script>

<style lang="scss" scoped>
.trash-view {
	inline-size: 100%;
}

.trash-header {
	margin-block-end: var(--space-2, 0.5rem);
}

.trash-header__heading {
	display: flex;
	flex-direction: column;
	gap: var(--space-1, 0.25rem);
	min-inline-size: 0;
}

.trash-header__title {
	margin: 0;
	color: var(--text-primary, var(--text-strong));
}

.trash-header__description {
	margin: 0;
	max-inline-size: 70ch;
	color: var(--text-secondary, var(--grey-500));
	font-size: var(--text-body, 0.875rem);
	line-height: var(--leading-normal, 1.5);
}

.trash-toolbar {
	display: flex;
	flex-wrap: wrap;
	align-items: center;
	justify-content: space-between;
	gap: var(--space-3, 0.75rem);
	margin-block-end: var(--space-3, 0.75rem);
	border-block-end: 1px solid var(--border-subtle, var(--border));
}

.trash-tabs {
	display: flex;
	flex-wrap: wrap;
	gap: var(--space-1, 0.25rem);
}

.trash-tab {
	position: relative;
	padding: var(--space-2, 0.5rem) var(--space-3, 0.75rem);
	color: var(--text-secondary, var(--grey-500));
	font-size: var(--text-body, 0.875rem);
	font-weight: 600;
	text-decoration: none;
	white-space: nowrap;
	transition: color var(--transition-base, $transition);

	&::after {
		content: '';
		position: absolute;
		inset-block-end: -1px;
		inset-inline: var(--space-2, 0.5rem);
		block-size: 2px;
		border-radius: var(--radius-full, 9999px);
		background-color: transparent;
		transition: background-color var(--transition-base, $transition);
	}

	&:hover {
		color: var(--text-primary, var(--text-strong));
	}

	&.is-active {
		color: var(--text-primary, var(--text-strong));

		&::after {
			background-color: var(--primary);
		}
	}
}

.trash-header__actions {
	display: flex;
	align-items: center;
	gap: var(--space-2, 0.5rem);
	padding-block-end: var(--space-1, 0.25rem);

	&:empty {
		display: none;
	}
}
</style>
