<template>
	<div class="side-nav-shell">
		<nav
			class="settings-nav"
			:aria-label="label || undefined"
		>
			<slot name="nav-header" />
			<ul class="settings-nav__list">
				<template
					v-for="(item, index) in navigationItems"
					:key="`nav-${index}`"
				>
					<li
						v-if="startsGroup(index)"
						class="settings-nav__group"
					>
						{{ item.group }}
					</li>
					<li>
						<RouterLink
							v-slot="{href, navigate, isActive, isExactActive}"
							:to="{name: item.routeName, params: item.params}"
							custom
						>
							<a
								:href="href"
								class="settings-nav__link"
								:class="{'is-active': (exact ? isExactActive : isActive) || isAliasActive(item)}"
								@click="navigate"
							>
								<Icon
									v-if="item.icon"
									:icon="item.icon"
									class="settings-nav__icon"
									aria-hidden="true"
								/>
								<span class="settings-nav__label">{{ item.title }}</span>
							</a>
						</RouterLink>
					</li>
				</template>
				<li
					v-for="({url, text}, index) in extraLinks"
					:key="`extra-${index}`"
				>
					<BaseButton
						class="settings-nav__link settings-nav__link--external"
						:href="url"
					>
						<span class="settings-nav__label">{{ text }}</span>
						<Icon
							icon="arrow-up-right-from-square"
							class="settings-nav__external"
							aria-hidden="true"
						/>
					</BaseButton>
				</li>
			</ul>
		</nav>
		<section class="settings-view">
			<header
				v-if="sectionTitle"
				class="settings-view__header"
			>
				<Icon
					v-if="sectionIcon"
					:icon="sectionIconProp"
					class="settings-view__icon"
					aria-hidden="true"
				/>
				<h1 class="settings-view__title">
					{{ sectionTitle }}
				</h1>
			</header>
			<RouterView />
		</section>
	</div>
</template>

<script setup lang="ts">
import {computed} from 'vue'
import {useRoute} from 'vue-router'
import type {IconProp} from '@fortawesome/fontawesome-svg-core'

import BaseButton from '@/components/base/BaseButton.vue'

export interface SideNavItem {
	title: string
	routeName: string
	params?: Record<string, string | number>
	activeRouteNames?: string[]
	icon?: IconProp
	// Items sharing a group render under one heading; a change of group starts a new one.
	group?: string
}

export interface SideNavExtraLink {
	url: string
	text: string
}

const props = withDefaults(defineProps<{
	navigationItems: SideNavItem[]
	extraLinks?: SideNavExtraLink[]
	exact?: boolean
	label?: string
	sectionTitle?: string
	sectionIcon?: string
}>(), {
	extraLinks: () => [],
	exact: false,
	label: '',
	sectionTitle: '',
})

const sectionIconProp = computed<IconProp>(() => (props.sectionIcon as IconProp) || 'cog')

const route = useRoute()

function startsGroup(index: number) {
	const group = props.navigationItems[index].group
	if (!group) return false
	return index === 0 || props.navigationItems[index - 1].group !== group
}

function isAliasActive(item: SideNavItem) {
	return item.activeRouteNames?.includes(route.name as string) ?? false
}
</script>

<style lang="scss" scoped>
.side-nav-shell {
	display: grid;
	grid-template-columns: minmax(14rem, 18rem) minmax(0, 1fr);
	gap: var(--space-6);
	inline-size: 100%;

	@media screen and (min-width: $tablet) {
		// The outer frame (topbar + sidebar) stays put: the shell is bounded to the
		// viewport (minus .app-content's top padding) and only .settings-view scrolls.
		// The single minmax(0, 1fr) row keeps the grid from growing past the bound.
		align-items: stretch;
		grid-template-rows: minmax(0, 1fr);
		block-size: calc(100dvh - var(--shell-topbar-height) - 2 * var(--space-6));
	}

	@media screen and (max-width: $tablet) {
		grid-template-columns: minmax(0, 1fr);
		gap: var(--space-4);
	}
}

.settings-nav {
	padding: var(--space-2);
	background: var(--surface-primary, var(--white));
	border: 1px solid var(--border-subtle, var(--border));
	border-radius: var(--radius-lg, $radius);
	box-shadow: var(--shadow-sm);

	// The shell no longer scrolls on desktop, so the nav itself scrolls when its
	// list is longer than the viewport instead of relying on position: sticky.
	@media screen and (min-width: $tablet) {
		min-block-size: 0;
		overflow-y: auto;
	}

	@media screen and (max-width: $tablet) {
		position: static;
		padding: var(--space-1);
		overflow-x: auto;
		overscroll-behavior-inline: contain;
	}
}

.settings-nav__list {
	display: flex;
	flex-direction: column;
	gap: var(--space-1);
	margin: 0;
	padding: 0;
	list-style: none;

	@media screen and (max-width: $tablet) {
		flex-direction: row;
		gap: var(--space-1);
		inline-size: max-content;
		min-inline-size: 100%;
	}
}

.settings-nav__group {
	padding: var(--space-2) var(--space-3) var(--space-1);
	margin-block-start: var(--space-2);
	font-size: var(--text-xs, 0.75rem);
	font-weight: 600;
	letter-spacing: 0.04em;
	text-transform: uppercase;
	color: var(--text-muted, var(--text-secondary));

	@media screen and (max-width: $tablet) {
		display: none;
	}
}

.settings-nav__link {
	display: flex;
	align-items: center;
	gap: var(--space-3);
	inline-size: 100%;
	padding-block: var(--space-2);
	padding-inline: var(--space-3);
	border-radius: var(--radius-md, $radius);
	color: var(--text-secondary, var(--text));
	font-size: var(--text-body, 0.9375rem);
	font-weight: 500;
	text-align: start;
	white-space: nowrap;
	transition:
		color var(--transition-fast, 120ms ease),
		background-color var(--transition-fast, 120ms ease);

	&:hover {
		color: var(--text-primary, var(--text-strong));
		background: var(--surface-elevated, var(--grey-100));
	}

	&:focus-visible {
		outline: 2px solid var(--accent-primary, var(--primary));
		outline-offset: 2px;
	}

	&.is-active {
		color: var(--accent-primary, var(--primary));
		background: color-mix(in srgb, var(--accent-primary, var(--primary)) 12%, transparent);
		font-weight: 600;
	}

	@media screen and (max-width: $tablet) {
		inline-size: auto;
		padding-block: var(--space-2);
	}
}

.settings-nav__icon {
	inline-size: 1rem;
	font-size: 0.875rem;
	text-align: center;
	color: currentcolor;
	flex-shrink: 0;
}

.settings-nav__label {
	overflow: hidden;
	text-overflow: ellipsis;
}

.settings-nav__link--external {
	justify-content: space-between;
}

.settings-nav__external {
	font-size: 0.6875rem;
	color: var(--text-muted, var(--text-secondary));
}

.settings-view {
	min-inline-size: 0;
	inline-size: 100%;

	// Only the right content pane scrolls; the outer frame stays fixed.
	@media screen and (min-width: $tablet) {
		min-block-size: 0;
		overflow-y: auto;
		padding-inline-end: var(--space-2);
	}
}

.settings-view__header {
	display: flex;
	align-items: center;
	gap: var(--space-2, 0.5rem);
	margin-block-end: var(--space-5, 1.25rem);
}

.settings-view__icon {
	color: var(--text-secondary, var(--text));
	font-size: 1.125rem;
}

.settings-view__title {
	margin: 0;
	font-size: var(--text-page-title, 1.5rem);
	font-weight: 700;
	line-height: var(--leading-tight, 1.25);
	color: var(--text-primary, var(--text-strong));
}
</style>
