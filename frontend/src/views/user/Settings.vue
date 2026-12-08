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
			group: t('user.settings.nav.profile'),
		},
		{
			title: t('user.settings.appearancePage.title'),
			routeName: 'user.settings.appearance',
			icon: 'sun',
			group: t('user.settings.nav.profile'),
		},
		{
			title: t('user.settings.newPasswordTitle'),
			routeName: 'user.settings.password-update',
			condition: isLocalUser.value,
			icon: 'lock',
			group: t('user.settings.nav.security'),
		},
		{
			title: t('user.settings.updateEmailTitle'),
			routeName: 'user.settings.email-update',
			condition: isLocalUser.value,
			icon: 'user-edit',
			group: t('user.settings.nav.security'),
		},
		{
			title: t('user.settings.avatar.title'),
			routeName: 'user.settings.avatar',
			icon: 'image',
			group: t('user.settings.nav.security'),
		},
		{
			title: t('user.settings.totp.title'),
			routeName: 'user.settings.totp',
			condition: configStore.totp_enabled && isLocalUser.value,
			icon: 'check-double',
			group: t('user.settings.nav.security'),
		},
		{
			title: t('user.settings.linkedAccounts.title'),
			routeName: 'user.settings.linked-accounts',
			condition: canLinkAccounts(configStore.auth.openid_connect, authStore.currentAccount),
			icon: 'link',
			group: t('user.settings.nav.security'),
		},
		{
			title: t('user.settings.sessions.title'),
			routeName: 'user.settings.sessions',
			icon: 'clock',
			group: t('user.settings.nav.security'),
		},
		{
			title: t('user.deletion.title'),
			routeName: 'user.settings.deletion',
			condition: configStore.user_deletion_enabled,
			icon: 'trash-alt',
			group: t('user.settings.nav.security'),
		},
		{
			title: t('user.settings.apiTokens.title'),
			routeName: 'user.settings.apiTokens',
			icon: 'lock',
			group: t('user.settings.nav.developer'),
		},
		{
			title: t('user.settings.webhooks.title'),
			routeName: 'user.settings.webhooks',
			condition: configStore.webhooks_enabled,
			icon: 'bolt',
			group: t('user.settings.nav.developer'),
		},
		{
			title: 'MCP',
			routeName: 'user.settings.mcp',
			icon: 'code',
			group: t('user.settings.nav.developer'),
		},
		{
			title: t('user.export.title'),
			routeName: 'user.settings.data-export',
			icon: 'download',
			group: t('user.settings.nav.other'),
		},
		{
			title: t('user.settings.feeds.title'),
			routeName: 'user.settings.feeds',
			icon: 'rss',
			group: t('user.settings.nav.other'),
		},
		{
			title: t('user.settings.caldav.title'),
			routeName: 'user.settings.caldav',
			condition: configStore.caldav_enabled,
			icon: 'calendar',
			group: t('user.settings.nav.other'),
		},
		{
			title: t('user.settings.bots.title'),
			routeName: 'user.settings.bots',
			icon: 'users',
			group: t('user.settings.nav.other'),
		},
		{
			title: t('migrate.title'),
			routeName: 'migrate.start',
			activeRouteNames: ['migrate.service', 'migrate.csv'],
			condition: migratorsEnabled.value,
			icon: 'cloud-download-alt',
			group: t('user.settings.nav.other'),
		},
	]

	return items.filter(({condition}) => condition !== false)
})

const extraSettingsLinks = computed(() => Object.values(authStore.settings.extra_settings_links ?? {}))
</script>
