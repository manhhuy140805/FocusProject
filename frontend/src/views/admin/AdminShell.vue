<template>
	<SideNavShell
		class="admin-shell"
		:navigation-items="navigationItems"
		:label="t('admin.title')"
		:section-title="sectionTitle"
		:section-icon="sectionIcon"
		exact
	/>
</template>

<script setup lang="ts">
import {computed} from 'vue'
import {useI18n} from 'vue-i18n'
import {useRoute} from 'vue-router'
import {useTitle} from '@/composables/useTitle'

import SideNavShell, {type SideNavItem} from '@/components/misc/SideNavShell.vue'
import {useConfigStore} from '@/stores/config'
import {PRO_FEATURE} from '@/constants/proFeatures'

const {t} = useI18n({useScope: 'global'})
useTitle(() => t('admin.title'))

const route = useRoute()
const configStore = useConfigStore()

const SECTIONS: Record<string, {title: string, icon: string}> = {
	'admin.overview': {title: t('navigation.overview'), icon: 'chart-line'},
	'admin.users': {title: t('admin.labels.users'), icon: 'users'},
	'admin.userSettings': {title: t('admin.labels.users'), icon: 'users'},
	'admin.projects': {title: t('project.projects'), icon: 'layer-group'},
	'admin.inviteLinks': {title: t('admin.inviteLinks.title'), icon: 'link'},
}

const sectionTitle = computed(() => SECTIONS[route.name as string]?.title ?? '')
const sectionIcon = computed(() => SECTIONS[route.name as string]?.icon ?? '')

const navigationItems = computed<SideNavItem[]>(() => {
	const items: SideNavItem[] = [
		{
			title: t('navigation.overview'),
			routeName: 'admin.overview',
			icon: 'cog',
			group: t('admin.title'),
		},
		{
			title: t('admin.labels.users'),
			routeName: 'admin.users',
			activeRouteNames: ['admin.userSettings'],
			icon: 'users',
			group: t('admin.title'),
		},
		{
			title: t('project.projects'),
			routeName: 'admin.projects',
			icon: 'layer-group',
			group: t('admin.title'),
		},
	]
	if (configStore.isProFeatureEnabled(PRO_FEATURE.USER_INVITES)) {
		items.push({
			title: t('admin.inviteLinks.title'),
			routeName: 'admin.inviteLinks',
			icon: 'link',
			group: t('admin.title'),
		})
	}
	return items
})
</script>

<style lang="scss" scoped>
.admin-shell {
	gap: var(--space-6);

	:deep(.settings-nav) {
		position: sticky;
		inset-block-start: calc(var(--shell-topbar-height, #{$navbar-height}) + var(--space-4));
		padding: var(--space-2);
		border: 1px solid var(--border-subtle);
		border-radius: var(--radius-lg);
		background: var(--surface-primary);
		box-shadow: none;
	}

	:deep(.settings-nav__group) {
		padding-block: var(--space-2) var(--space-1);
		padding-inline: var(--space-3);
		margin-block-start: 0;
		color: var(--text-secondary);
		font-size: var(--text-meta-xs);
		font-weight: 600;
		letter-spacing: 0.02em;
		text-transform: none;
	}

	:deep(.settings-nav__link) {
		min-block-size: 2.25rem;
		padding-block: var(--space-2);
		border-radius: var(--radius-md);
		color: var(--text-secondary);
		font-size: var(--text-body);
		font-weight: 500;
	}

	:deep(.settings-nav__link.is-active) {
		background: var(--surface-elevated);
		color: var(--text-primary);
		font-weight: 600;
	}

	:deep(.settings-view__header) {
		gap: var(--space-2);
		min-block-size: 2.75rem;
		margin-block-end: var(--space-5);
		padding-block-end: var(--space-3);
		padding-inline: var(--space-1);
		border-block-end: 1px solid var(--border-subtle);
	}

	:deep(.settings-view__icon) {
		font-size: 0.875rem;
		color: var(--text-secondary);
	}

	:deep(.settings-view__title) {
		font-size: var(--text-body);
		font-weight: 600;
		letter-spacing: 0;
		color: var(--text-primary);
	}
}

@media screen and (max-width: $tablet) {
	.admin-shell :deep(.settings-nav) {
		position: static;
		overflow-x: auto;
	}

	.admin-shell :deep(.settings-view__header) {
		padding-block-end: var(--space-2);
		margin-block-end: var(--space-4);
	}
}
</style>
