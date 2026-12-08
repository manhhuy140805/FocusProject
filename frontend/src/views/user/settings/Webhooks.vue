<script lang="ts" setup>
import {useI18n} from 'vue-i18n'
import WebhookManager from '@/components/misc/WebhookManager.vue'
import {useTitle} from '@/composables/useTitle'

defineOptions({name: 'UserSettingsWebhooks'})
const {t} = useI18n({useScope: 'global'})
useTitle(() => `${t('user.settings.webhooks.title')} - ${t('user.settings.title')}`)
</script>

<template>
	<section class="settings-page">
		<header class="settings-page__header">
			<div>
				<h2 class="settings-page__title">
					{{ $t('user.settings.webhooks.title') }}
				</h2>
				<p class="settings-page__description">
					{{ $t('user.settings.webhooks.description') }}
				</p>
			</div>
		</header>

		<WebhookManager :scope="{kind: 'user'}" />
	</section>
</template>

<style lang="scss" scoped>
.settings-page__header {
	margin-block-end: var(--space-4);
}

.settings-page__title {
	margin: 0 0 var(--space-1);
	font-size: var(--text-xl, 1.375rem);
	font-weight: 700;
	color: var(--text-primary, var(--text-strong));
}

.settings-page__description {
	margin: 0;
	color: var(--text-secondary, var(--text-muted));
	font-size: var(--text-body, 0.875rem);
	max-inline-size: 70ch;
}
</style>
