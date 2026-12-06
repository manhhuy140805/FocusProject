<script lang="ts" setup>
import {useI18n} from 'vue-i18n'
import Card from '@/components/misc/Card.vue'
import WebhookManager from '@/components/misc/WebhookManager.vue'
import {useTitle} from '@/composables/useTitle'

defineOptions({name: 'UserSettingsWebhooks'})
const {t} = useI18n({useScope: 'global'})
useTitle(() => `${t('user.settings.webhooks.title')} - ${t('user.settings.title')}`)
</script>

<template>
	<Card
		:title="$t('user.settings.webhooks.title')"
	>
		<p class="settings-description">
			{{ $t('user.settings.webhooks.description') }}
		</p>

		<WebhookManager :scope="{kind: 'user'}" />
	</Card>
</template>

<style lang="scss" scoped>
.settings-description {
	margin-block: 0 var(--space-4);
	color: var(--text-secondary, var(--text));
}
</style>
