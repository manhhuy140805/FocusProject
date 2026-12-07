<template>
	<div
		class="no-auth-wrapper"
		:class="{'is-split': isSplit}"
	>
		<aside
			v-if="isSplit"
			class="brand-panel"
			aria-hidden="true"
		>
			<div class="brand-panel__glow" />
			<div class="brand-panel__content">
				<div class="brand-panel__plate">
					<img
						:src="taglineAsset"
						alt=""
						class="auth-tagline"
						width="1005"
						height="252"
						decoding="async"
					>
				</div>
			</div>
		</aside>

		<div class="auth-column">
			<div class="noauth-container">
				<Logo
					v-if="!isSplit"
					class="logo"
					width="180"
					height="52"
				/>
				<Logo
					v-else
					class="logo auth-mobile-logo"
					width="156"
					height="45"
				/>
				<main
					id="main-content"
					tabindex="-1"
					class="content"
				>
					<div>
						<header
							v-if="title || subtitle"
							class="auth-heading"
						>
							<h2
								v-if="title"
								class="title"
							>
								{{ title }}
							</h2>
							<p
								v-if="subtitle"
								class="auth-subtitle"
							>
								{{ subtitle }}
							</p>
						</header>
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
		layout?: 'centered' | 'split';
	}>(),
	{
		showApiConfig: false,
		layout: 'centered',
	},
)

const isSplit = computed(() => props.layout === 'split')
const taglineAsset = '/images/logo-focus-project/focus-project-logo-tagline.png'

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
const subtitle = computed(() =>
	route.meta?.subtitle ? t(route.meta.subtitle as string) : '',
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

	&.is-split {
		display: grid;
		grid-template-columns: minmax(0, 5fr) minmax(0, 7fr);
		align-items: stretch;
		padding: 0;
		background-color: var(--surface-primary, var(--white));
	}
}

.brand-panel {
	position: relative;
	isolation: isolate;
	overflow: hidden;
	display: flex;
	flex-direction: column;
	justify-content: center;
	gap: var(--space-8, 2rem);
	padding: clamp(2rem, 5vw, 4.5rem);
	background:
		radial-gradient(circle at 20% 15%, hsla(var(--primary-hsl, 217, 98%, 53%), 0.55), transparent 55%),
		linear-gradient(155deg, #221c4d 0%, #171331 55%, #0d0b1d 100%);
	color: #ffffff;

	&::before,
	&::after {
		content: '';
		position: absolute;
		border-radius: 50%;
		filter: blur(10px);
		pointer-events: none;
		z-index: -1;
	}

	&::before {
		inline-size: 28rem;
		block-size: 28rem;
		inset-block-start: -12rem;
		inset-inline-start: -10rem;
		background: radial-gradient(circle, hsla(var(--primary-hsl, 217, 98%, 53%), 0.35), transparent 70%);
	}

	&::after {
		inline-size: 24rem;
		block-size: 24rem;
		inset-block-end: -10rem;
		inset-inline-end: -8rem;
		background: radial-gradient(circle, rgba(247, 152, 52, 0.28), transparent 70%);
	}
}

.brand-panel__glow {
	position: absolute;
	inset: 0;
	z-index: -1;
	background-image:
		linear-gradient(rgba(255, 255, 255, 0.05) 1px, transparent 1px),
		linear-gradient(90deg, rgba(255, 255, 255, 0.05) 1px, transparent 1px);
	background-size: 4rem 4rem;
	mask-image: linear-gradient(to bottom, rgba(0, 0, 0, 0.9), transparent 85%);
}

.brand-panel__content {
	display: flex;
	flex-direction: column;
	gap: var(--space-6, 1.5rem);
}

.brand-panel__plate {
	padding: clamp(1.25rem, 2.4vw, 2rem);
	border-radius: var(--radius-xl, 16px);
	background: #ffffff;
	box-shadow: var(--shadow-lg);
	max-inline-size: 32rem;
}

.auth-tagline {
	display: block;
	inline-size: 100%;
	block-size: auto;
}

.auth-column {
	display: flex;
	align-items: center;
	justify-content: center;
	padding: clamp(1.5rem, 4vw, 3rem) clamp(1.25rem, 5vw, 4.5rem);
	min-inline-size: 0;
}

.auth-column .noauth-container {
	max-inline-size: 26rem;
	inline-size: 100%;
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

.is-split {
	.auth-column {
		min-block-size: 100vh;
	}

	.noauth-container {
		background: transparent;
		border: 0;
		border-radius: 0;
		box-shadow: none;
	}
}

.auth-mobile-logo {
	display: none;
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

.is-split .content {
	padding: 0;
}

.auth-heading {
	display: flex;
	flex-direction: column;
	gap: var(--space-2, 0.5rem);
	margin-block-end: var(--space-6, 1.5rem);

	.title {
		margin-block-end: 0;
		font-size: clamp(1.5rem, 1.35rem + 0.6vw, 1.875rem);
		line-height: var(--leading-tight);
		// Overrides the global `h2 { font-weight: 400 !important }` in theme.scss
		font-weight: 700 !important;
	}

	.auth-subtitle {
		margin: 0;
		color: var(--text-secondary, var(--text-light));
		font-size: 1.0625rem;
		line-height: var(--leading-normal);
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

@media (width < 1024px) {
	.no-auth-wrapper.is-split {
		display: flex;
		flex-direction: column;
		align-items: stretch;
		justify-content: flex-start;
		min-block-size: 100vh;
	}

	.is-split {
		.brand-panel {
			display: none;
		}

		.auth-column {
			min-block-size: 100vh;
			padding: var(--space-8, 2rem) var(--space-5, 1.25rem);
		}
	}

	.auth-mobile-logo {
		display: block;
	}
}
</style>
