<template>
	<div class="no-auth-wrapper">
		<Logo
			class="logo"
			width="180"
			height="52"
		/>
		<div class="noauth-container">
			<main
				id="main-content"
				tabindex="-1"
				class="content"
			>
				<div>
					<h2
						v-if="title"
						class="title"
					>
						{{ title }}
					</h2>
					<ApiConfig
						v-if="shouldShowApiConfig"
						class="mbe-4"
					/>
					<Message
						v-if="motd !== ''"
						class="mbe-4"
					>
						{{ motd }}
					</Message>
					<slot />
				</div>
				<Legal class="noauth-legal" />
			</main>
		</div>
	</div>
</template>

<script lang="ts" setup>
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'

import Logo from '@/components/home/Logo.vue'
import Message from '@/components/misc/Message.vue'
import Legal from '@/components/misc/Legal.vue'
import ApiConfig from '@/components/misc/ApiConfig.vue'

import { useTitle } from '@/composables/useTitle'
import { useConfigStore } from '@/stores/config'
import { isDesktopApp } from '@/helpers/desktopAuth'

const props = withDefaults(
	defineProps<{
		showApiConfig?: boolean;
	}>(),
	{
		showApiConfig: false,
	},
)

const isDesktop = isDesktopApp()
const hasStoredApiUrl = isDesktop && localStorage.getItem('API_URL') !== null
const shouldShowApiConfig = computed(() => props.showApiConfig && (!isDesktop || hasStoredApiUrl))

const configStore = useConfigStore()
const motd = computed(() => configStore.motd)

const route = useRoute()
const { t } = useI18n({ useScope: 'global' })
const title = computed(() =>
	route.meta?.title ? t(route.meta.title as string) : '',
)
useTitle(() => title.value)
</script>

<style lang="scss" scoped>
.no-auth-wrapper {
	background-color: var(--bg-app, var(--site-background));
	min-block-size: 100vh;
	display: flex;
	flex-direction: column;
	align-items: center;
	justify-content: center;
	padding: var(--space-6, 1.5rem) var(--space-4, 1rem);
}

.noauth-container {
	max-inline-size: 28rem;
	inline-size: 100%;
	background-color: var(--surface-primary, var(--white));
	border: 1px solid var(--border-subtle, var(--border));
	border-radius: var(--radius-lg, $radius);
	box-shadow: var(--shadow-sm);
	overflow: hidden;
}

.content {
	display: flex;
	flex-direction: column;
	gap: var(--space-5, 1.25rem);
	padding: var(--space-6, 1.5rem);

	.title {
		color: var(--text-primary, var(--text-strong));
		font-size: 1.5rem;
		font-weight: 600;
		margin-block-end: var(--space-4, 1rem);
	}
}

.noauth-legal {
	border-block-start: 1px solid var(--border-subtle, var(--border));
	padding-block-start: var(--space-4, 1rem);
	color: var(--text-secondary, var(--text-light));
}

.logo {
	max-inline-size: 100%;
	margin-block-end: var(--space-5, 1.25rem);
}
</style>
