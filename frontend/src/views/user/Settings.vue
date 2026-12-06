<template>
	<SideNavShell
		:navigation-items="navigationItems"
		:extra-links="extraSettingsLinks"
		:label="t('user.settings.title')"
	/>
</template>

<script setup lang="ts">
import {computed} from 'vue'
import {useI18n} from 'vue-i18n'
import {useTitle} from '@/composables/useTitle'
import {useConfigStore} from '@/stores/config'
import {useAuthStore} from '@/stores/auth'
import {canLinkAccounts} from '@/helpers/canLinkAccounts'

import SideNavShell, {type SideNavItem} from '@/components/misc/SideNavShell.vue'

const {t} = useI18n({useScope: 'global'})
useTitle(() => t('user.settings.title'))

const configStore = useConfigStore()
const authStore = useAuthStore()

const migratorsEnabled = computed(() => configStore.migratorsEnabled)
const isLocalUser = computed(() => authStore.info?.is_local_user)

const navigationItems = computed<SideNavItem[]>(() => {
	const items: Array<SideNavItem & {condition?: boolean}> = [
		{
			title: t('user.settings.general.title'),
			routeName: 'user.settings.general',
			icon: 'cog',
		},
		{
			title: t('user.settings.newPasswordTitle'),
			routeName: 'user.settings.password-update',
			condition: isLocalUser.value,
			icon: 'lock',
		},
		{
			title: t('user.settings.updateEmailTitle'),
			routeName: 'user.settings.email-update',
			condition: isLocalUser.value,
			icon: 'user-edit',
		},
		{
			title: t('user.settings.avatar.title'),
			routeName: 'user.settings.avatar',
			icon: 'image',
		},
		{
			title: t('user.settings.totp.title'),
			routeName: 'user.settings.totp',
			condition: configStore.totp_enabled && isLocalUser.value,
			icon: 'check-double',
		},
		{
			title: t('user.settings.linkedAccounts.title'),
			routeName: 'user.settings.linked-accounts',
			condition: canLinkAccounts(configStore.auth.openid_connect, authStore.currentAccount),
			icon: 'link',
		},
		{
			title: t('user.export.title'),
			routeName: 'user.settings.data-export',
			icon: 'download',
		},
		{
			title: t('migrate.title'),
			routeName: 'migrate.start',
			activeRouteNames: ['migrate.service', 'migrate.csv'],
			condition: migratorsEnabled.value,
			icon: 'cloud-download-alt',
		},
		{
			title: t('user.settings.caldav.title'),
			routeName: 'user.settings.caldav',
			condition: configStore.caldav_enabled,
			icon: 'calendar',
		},
		{
			title: 'MCP',
			routeName: 'user.settings.mcp',
			icon: 'code',
		},
		{
			title: t('user.settings.feeds.title'),
			routeName: 'user.settings.feeds',
			icon: 'rss',
		},
		{
			title: t('user.settings.apiTokens.title'),
			routeName: 'user.settings.apiTokens',
			icon: 'lock',
		},
		{
			title: t('user.settings.sessions.title'),
			routeName: 'user.settings.sessions',
			icon: 'clock',
		},
		{
			title: t('user.settings.webhooks.title'),
			routeName: 'user.settings.webhooks',
			condition: configStore.webhooks_enabled,
			icon: 'bolt',
		},
		{
			title: t('user.settings.bots.title'),
			routeName: 'user.settings.bots',
			icon: 'users',
		},
		{
			title: t('user.deletion.title'),
			routeName: 'user.settings.deletion',
			condition: configStore.user_deletion_enabled,
			icon: 'trash-alt',
		},
	]

	return items.filter(({condition}) => condition !== false)
})

const extraSettingsLinks = computed(() => Object.values(authStore.settings.extra_settings_links ?? {}))
</script>
