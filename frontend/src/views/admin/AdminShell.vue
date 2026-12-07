<template>
	<SideNavShell
		:navigation-items="navigationItems"
		:label="t('admin.title')"
		exact
	/>
</template>

<script setup lang="ts">
import {computed} from 'vue'
import {useI18n} from 'vue-i18n'
import {useTitle} from '@/composables/useTitle'

import SideNavShell, {type SideNavItem} from '@/components/misc/SideNavShell.vue'
import {useConfigStore} from '@/stores/config'
import {PRO_FEATURE} from '@/constants/proFeatures'

const {t} = useI18n({useScope: 'global'})
useTitle(() => t('admin.title'))

const configStore = useConfigStore()

const navigationItems = computed<SideNavItem[]>(() => {
	const items: SideNavItem[] = [
		{
			title: t('navigation.overview'),
			routeName: 'admin.overview',
			icon: 'cog',
		},
		{
			title: t('admin.labels.users'),
			routeName: 'admin.users',
			activeRouteNames: ['admin.userSettings'],
			icon: 'users',
		},
		{
			title: t('project.projects'),
			routeName: 'admin.projects',
			icon: 'layer-group',
		},
	]
	if (configStore.isProFeatureEnabled(PRO_FEATURE.USER_INVITES)) {
		items.push({
			title: t('admin.inviteLinks.title'),
			routeName: 'admin.inviteLinks',
			icon: 'link',
		})
	}
	return items
})
</script>
