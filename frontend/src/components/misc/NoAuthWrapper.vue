<template>
	<div
		class="no-auth-wrapper"
		:class="{'is-split': isSplit}"
	>
		<template v-if="isSplit">
			<div
				class="auth-backdrop"
				aria-hidden="true"
			>
				<div class="auth-backdrop__glow auth-backdrop__glow--primary" />
				<div class="auth-backdrop__glow auth-backdrop__glow--secondary" />
				<div class="auth-backdrop__ring auth-backdrop__ring--large" />
				<div class="auth-backdrop__ring auth-backdrop__ring--small" />
			</div>
		</template>

		<div class="auth-card">
			<aside
				v-if="isSplit"
				class="brand-panel"
				aria-hidden="true"
			>
				<!-- Decorative layers: gradients, geometry, contour lines, dots. -->
				<div class="brand-panel__aurora" />
				<div class="brand-panel__orb brand-panel__orb--top" />
				<div class="brand-panel__orb brand-panel__orb--bottom" />

				<svg
					class="brand-panel__decor brand-panel__decor--contour-top"
					viewBox="0 0 220 220"
					fill="none"
					aria-hidden="true"
				>
					<path d="M-20 150 C 40 130, 70 60, 40 -20" />
					<path d="M20 170 C 80 150, 110 80, 80 -20" />
					<path d="M60 190 C 120 170, 150 100, 120 -20" />
					<path d="M100 210 C 160 190, 190 120, 160 -20" />
				</svg>

				<svg
					class="brand-panel__decor brand-panel__decor--dots"
					viewBox="0 0 120 120"
					fill="none"
					aria-hidden="true"
				>
					<circle
						cx="8"
						cy="8"
						r="1.5"
					/>
					<circle
						cx="28"
						cy="8"
						r="1.5"
					/>
					<circle
						cx="48"
						cy="8"
						r="1.5"
					/>
					<circle
						cx="68"
						cy="8"
						r="1.5"
					/>
					<circle
						cx="88"
						cy="8"
						r="1.5"
					/>
					<circle
						cx="108"
						cy="8"
						r="1.5"
					/>
					<circle
						cx="8"
						cy="28"
						r="1.5"
					/>
					<circle
						cx="28"
						cy="28"
						r="1.5"
					/>
					<circle
						cx="48"
						cy="28"
						r="1.5"
					/>
					<circle
						cx="68"
						cy="28"
						r="1.5"
					/>
					<circle
						cx="88"
						cy="28"
						r="1.5"
					/>
					<circle
						cx="108"
						cy="28"
						r="1.5"
					/>
					<circle
						cx="8"
						cy="48"
						r="1.5"
					/>
					<circle
						cx="28"
						cy="48"
						r="1.5"
					/>
					<circle
						cx="48"
						cy="48"
						r="1.5"
					/>
					<circle
						cx="68"
						cy="48"
						r="1.5"
					/>
					<circle
						cx="88"
						cy="48"
						r="1.5"
					/>
					<circle
						cx="108"
						cy="48"
						r="1.5"
					/>
				</svg>

				<svg
					class="brand-panel__decor brand-panel__decor--symbols"
					viewBox="0 0 140 140"
					fill="none"
					aria-hidden="true"
				>
					<circle
						cx="112"
						cy="28"
						r="16"
					/>
					<path d="M24 84 v20 M14 94 h20" />
				</svg>

				<svg
					class="brand-panel__decor brand-panel__decor--contour-bottom"
					viewBox="0 0 320 200"
					fill="none"
					aria-hidden="true"
				>
					<path d="M-20 40 C 80 10, 140 90, 240 60 S 340 110, 360 90" />
					<path d="M-20 80 C 80 50, 140 130, 240 100 S 340 150, 360 130" />
					<path d="M-20 120 C 80 90, 140 170, 240 140 S 340 190, 360 170" />
					<path d="M-20 160 C 80 130, 140 210, 240 180 S 340 230, 360 210" />
				</svg>

				<div class="brand-panel__content">
					<div class="brand-panel__brand">
						<img
							:src="brandIconAsset"
							alt=""
							class="brand-panel__icon"
							width="212"
							height="212"
							decoding="async"
						>
						<span class="brand-panel__name">FocusProject</span>
					</div>

					<h2 class="brand-panel__heading">
						Welcome back!
					</h2>
					<p class="brand-panel__text">
						Manage your projects, organize your tickets, and keep your team moving forward.
					</p>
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
const brandIconAsset = '/images/logo-focus-project/focus-project-app-icon-gradient.png'

// Only show the change-server control when an API URL was explicitly stored
// (user-configured or desktop setup). Otherwise the app auto-resolves the URL
// (same origin in production, the dev default locally) and the control would
// be dead weight. The error screen in Ready.vue keeps its own instance.
const hasStoredApiUrl = localStorage.getItem('API_URL') !== null
const shouldShowApiConfig = computed(() => props.showApiConfig && hasStoredApiUrl)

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
// Shared base (centered layout) — unchanged behavior for register, error, …
.no-auth-wrapper {
	background-color: var(--bg-app, var(--site-background));
	min-block-size: 100vh;
	min-block-size: 100dvh;
	display: flex;
	flex-direction: column;
	align-items: center;
	justify-content: center;
	padding: var(--space-6, 1.5rem) var(--space-4, 1rem);
}

// ==========================================================================
// Split layout: full-viewport edge-to-edge interface
// (banner left ~60%, form right ~40%, no floating card)
// ==========================================================================
.no-auth-wrapper.is-split {
	position: relative;
	display: flex;
	flex-direction: column;
	padding: 0;
	// Decorative shapes must never cause horizontal scrollbars.
	overflow-x: clip;
}

.auth-backdrop {
	position: absolute;
	inset: 0;
	overflow: hidden;
	pointer-events: none;
}

.auth-backdrop__glow {
	position: absolute;
	border-radius: 50%;
	filter: blur(90px);
}

.auth-backdrop__glow--primary {
	inline-size: 38rem;
	block-size: 38rem;
	inset-block-start: -12rem;
	inset-inline-end: -8rem;
	background: radial-gradient(circle, rgba(79, 57, 252, 0.16), transparent 70%);
}

.auth-backdrop__glow--secondary {
	inline-size: 30rem;
	block-size: 30rem;
	inset-block-end: -10rem;
	inset-inline-start: -6rem;
	background: radial-gradient(circle, rgba(124, 92, 252, 0.12), transparent 70%);
}

.auth-backdrop__ring {
	position: absolute;
	border: 1px solid rgba(79, 57, 252, 0.1);
	border-radius: 50%;
}

.auth-backdrop__ring--large {
	inline-size: 46rem;
	block-size: 46rem;
	inset-block-end: -18rem;
	inset-inline-end: -14rem;
}

.auth-backdrop__ring--small {
	inline-size: 24rem;
	block-size: 24rem;
	inset-block-start: -10rem;
	inset-inline-start: -8rem;
}

.auth-card {
	position: relative;
	display: grid;
	grid-template-columns: minmax(0, 1fr) minmax(0, 1fr); // 50 / 50
	align-items: stretch;
	inline-size: 100%;
	min-block-size: 100vh;
	min-block-size: 100dvh;
	overflow: hidden;
}

// Centered layout (register, error, …) keeps the original flat structure:
// the card wrapper must not add its own box around the form.
.no-auth-wrapper:not(.is-split) .auth-card {
	display: contents;
}

// --------------------------------------------------------------------------
// Left banner
// --------------------------------------------------------------------------
.brand-panel {
	position: relative;
	isolation: isolate;
	overflow: hidden;
	display: flex;
	flex-direction: column;
	justify-content: center;
	padding: clamp(3rem, 6vw, 7rem);
	color: #ffffff;
	background:
		linear-gradient(155deg, #221c4d 0%, #171331 55%, #0d0b1d 100%);
}

// Gradient layer: brand indigo light sweeping through the navy base.
.brand-panel__aurora {
	position: absolute;
	inset: 0;
	z-index: -1;
	background:
		radial-gradient(72rem 56rem at 88% -16%, rgba(79, 57, 252, 0.5), transparent 64%),
		radial-gradient(60rem 48rem at -16% 118%, rgba(124, 92, 252, 0.3), transparent 60%);
}

// Geometric layer: large translucent orbs bleeding past the banner edges.
.brand-panel__orb {
	position: absolute;
	z-index: -1;
	border-radius: 50%;
	pointer-events: none;
}

.brand-panel__orb--top {
	inline-size: 44rem;
	block-size: 44rem;
	inset-block-start: -22rem;
	inset-inline-end: -16rem;
	background: radial-gradient(circle at 32% 32%, rgba(148, 128, 255, 0.26), rgba(148, 128, 255, 0) 70%);
}

.brand-panel__orb--bottom {
	inline-size: 48rem;
	block-size: 48rem;
	inset-block-end: -26rem;
	inset-inline-start: -18rem;
	background: radial-gradient(circle at 60% 40%, rgba(79, 57, 252, 0.3), rgba(79, 57, 252, 0) 72%);
}

// Decorative layer: thin contours, dot grid, outlined symbols.
.brand-panel__decor {
	position: absolute;
	pointer-events: none;
	fill: none;
	stroke: rgba(255, 255, 255, 0.14);
	stroke-width: 1.25;
	stroke-linecap: round;
}

.brand-panel__decor--dots {
	stroke: none;
	fill: rgba(255, 255, 255, 0.22);
	inset-block-start: 12%;
	inset-inline-start: 8%;
	inline-size: clamp(8rem, 12vw, 14rem);
}

.brand-panel__decor--contour-top {
	inset-block-start: -2rem;
	inset-inline-end: 6%;
	inline-size: clamp(12rem, 18vw, 22rem);
}

.brand-panel__decor--symbols {
	inset-block-end: 24%;
	inset-inline-end: 12%;
	inline-size: clamp(7rem, 10vw, 12rem);
	stroke: rgba(255, 255, 255, 0.2);
}

.brand-panel__decor--contour-bottom {
	inset-block-end: -3rem;
	inset-inline-start: -2.5rem;
	inline-size: clamp(18rem, 30vw, 34rem);
}

// Main content.
.brand-panel__content {
	display: flex;
	flex-direction: column;
	gap: var(--space-6, 1.5rem);
	max-inline-size: 32rem;
}

.brand-panel__brand {
	display: flex;
	align-items: center;
	gap: 0.75rem;
}

.brand-panel__icon {
	inline-size: 3.25rem;
	block-size: 3.25rem;
	border-radius: var(--radius-lg, 12px);
}

.brand-panel__name {
	font-family: var(--font-display, inherit);
	font-size: 1.5rem;
	font-weight: 700;
	letter-spacing: 0.01em;
	color: rgba(255, 255, 255, 0.95);
}

.brand-panel__heading {
	margin: 0;
	font-family: var(--font-display, inherit);
	font-size: clamp(2.25rem, 1.7rem + 2.4vw, 3.5rem);
	font-weight: 700;
	line-height: var(--leading-tight);
	letter-spacing: -0.02em;
	color: #ffffff;
}

.brand-panel__text {
	margin: 0;
	max-inline-size: 26rem;
	font-size: clamp(1.0625rem, 1rem + 0.3vw, 1.25rem);
	line-height: var(--leading-relaxed);
	color: rgba(255, 255, 255, 0.78);
}

// --------------------------------------------------------------------------
// Right column (form)
// --------------------------------------------------------------------------
.auth-column {
	display: flex;
	align-items: center;
	justify-content: center;
	min-inline-size: 0;
	padding: clamp(3rem, 6vw, 5rem) clamp(2rem, 5vw, 4.5rem);
	background-color: var(--surface-primary, var(--white));
}

.auth-column .noauth-container {
	max-inline-size: 26rem;
	inline-size: 100%;
}

// --------------------------------------------------------------------------
// Shared bits (both layouts)
// --------------------------------------------------------------------------
.noauth-container {
	max-inline-size: 28rem;
	inline-size: 100%;
	background-color: var(--surface-primary, var(--white));
	border: 1px solid var(--border-subtle, var(--border));
	border-radius: var(--radius-lg, $radius);
	box-shadow: var(--shadow-sm);
	overflow: hidden;
}

.is-split .noauth-container {
	background: transparent;
	border: 0;
	border-radius: 0;
	box-shadow: none;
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

// --------------------------------------------------------------------------
// Responsive: tablet & mobile
// --------------------------------------------------------------------------
@media (width < 1024px) {
	.no-auth-wrapper.is-split {
		display: flex;
		flex-direction: column;
		align-items: stretch;
		justify-content: flex-start;
		padding: var(--space-8, 2rem) var(--space-5, 1.25rem);
	}

	.no-auth-wrapper.is-split .auth-backdrop__ring,
	.brand-panel {
		display: none;
	}

	.no-auth-wrapper.is-split .auth-card {
		display: block;
		inline-size: 100%;
		min-block-size: 100vh;
		min-block-size: 100dvh;
		overflow: visible;
	}

	.no-auth-wrapper.is-split .auth-column {
		padding: var(--space-6, 1.5rem) 0;
		background: transparent;
	}

	.auth-mobile-logo {
		display: block;
	}
}

// Tablet: keep the full-screen split, tighten proportions.
@media (width >= 1024px) and (width < 1280px) {
	.no-auth-wrapper.is-split .auth-card {
		grid-template-columns: minmax(0, 11fr) minmax(0, 9fr);
	}

	.brand-panel {
		padding: clamp(2.5rem, 4.5vw, 4rem);
	}
}
</style>
