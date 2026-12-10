<template>
	<aside
		:class="{
			'is-active': baseStore.menuActive,
			'is-resizing': isResizing,
			'is-collapsed': effectiveCollapsed,
			'is-mobile': isMobile,
		}"
		class="menu-container"
		:style="{'--sidebar-width': effectiveCollapsed ? 'var(--sidebar-collapsed-width)' : sidebarWidthStyle}"
	>
		<div class="sidebar-header">
			<RouterLink
				v-tooltip="tooltipFor($t('navigation.home'))"
				:to="{name: 'home'}"
				class="logo"
				:aria-label="$t('navigation.home')"
			>
				<Logo :compact="effectiveCollapsed" />
			</RouterLink>
		</div>

		<div class="sidebar-create-task">
			<BaseButton
				v-tooltip="tooltipFor($t('task.create.sidebarAction'))"
				variant="secondary"
				class="sidebar-create-task-button"
				data-cy="sidebarCreateTask"
				:aria-label="$t('task.create.sidebarAction')"
				@click="baseStore.setCreateTaskActive(true)"
			>
				<Icon icon="plus" />
				<span v-if="!effectiveCollapsed">{{ $t('task.create.sidebarAction') }}</span>
			</BaseButton>
		</div>

		<nav
			class="menu top-menu"
			:aria-label="$t('navigation.main')"
		>
			<menu class="menu-list other-menu-items">
				<li>
					<RouterLink
						v-shortcut="SHORTCUTS.navigation.overview"
						v-tooltip="tooltipFor($t('navigation.overview'))"
						:to="{name: 'home'}"
						class="menu-item"
						:class="{'is-active': $route.name === 'home'}"
						:aria-label="$t('navigation.overview')"
					>
						<span class="menu-item-icon icon">
							<Icon icon="calendar" />
						</span>
						<span class="menu-item-label">{{ $t('navigation.overview') }}</span>
					</RouterLink>
				</li>
				<li>
					<RouterLink
						v-shortcut="SHORTCUTS.navigation.upcoming"
						v-tooltip="tooltipFor($t('navigation.upcoming'))"
						:to="{name: 'tasks.range'}"
						class="menu-item"
						:class="{'is-active': $route.name === 'tasks.range'}"
						:aria-label="$t('navigation.upcoming')"
					>
						<span class="menu-item-icon icon">
							<Icon :icon="['far', 'calendar-alt']" />
						</span>
						<span class="menu-item-label">{{ $t('navigation.upcoming') }}</span>
					</RouterLink>
				</li>
				<li>
					<RouterLink
						v-shortcut="SHORTCUTS.navigation.projects"
						v-tooltip="tooltipFor($t('project.projects'))"
						:to="{name: 'projects.index'}"
						class="menu-item"
						:class="{'is-active': $route.name === 'projects.index'}"
						:aria-label="$t('project.projects')"
					>
						<span class="menu-item-icon icon">
							<Icon icon="layer-group" />
						</span>
						<span class="menu-item-label">{{ $t('project.projects') }}</span>
					</RouterLink>
				</li>
				<li>
					<RouterLink
						v-shortcut="SHORTCUTS.navigation.labels"
						v-tooltip="tooltipFor($t('label.title'))"
						:to="{name: 'labels.index'}"
						class="menu-item"
						:class="{'is-active': $route.name === 'labels.index'}"
						:aria-label="$t('label.title')"
					>
						<span class="menu-item-icon icon">
							<Icon icon="tags" />
						</span>
						<span class="menu-item-label">{{ $t('label.title') }}</span>
					</RouterLink>
				</li>
				<li>
					<RouterLink
						v-shortcut="SHORTCUTS.navigation.teams"
						v-tooltip="tooltipFor($t('team.title'))"
						:to="{name: 'teams.index'}"
						class="menu-item"
						:class="{'is-active': $route.name === 'teams.index'}"
						:aria-label="$t('team.title')"
					>
						<span class="menu-item-icon icon">
							<Icon icon="users" />
						</span>
						<span class="menu-item-label">{{ $t('team.title') }}</span>
					</RouterLink>
				</li>
				<li v-if="timeTrackingEnabled">
					<RouterLink
						v-tooltip="tooltipFor($t('timeTracking.title'))"
						:to="{name: 'time-tracking'}"
						class="menu-item"
						:class="{'is-active': $route.name === 'time-tracking'}"
						:aria-label="$t('timeTracking.title')"
					>
						<span class="menu-item-icon icon">
							<Icon :icon="['far', 'clock']" />
						</span>
						<span class="menu-item-label">{{ $t('timeTracking.title') }}</span>
					</RouterLink>
				</li>
				<li>
					<RouterLink
						v-tooltip="tooltipFor($t('trash.title'))"
						:to="{name: 'trash'}"
						class="menu-item"
						:aria-label="$t('trash.title')"
						:class="{
							'router-link-exact-active': $route.name === 'trash.tasks' || $route.name === 'trash.projects' || $route.name === 'trash.archived',
							'is-active': $route.name === 'trash.tasks' || $route.name === 'trash.projects' || $route.name === 'trash.archived',
						}"
					>
						<span class="menu-item-icon icon">
							<Icon icon="trash-alt" />
						</span>
						<span class="menu-item-label">{{ $t('trash.title') }}</span>
					</RouterLink>
				</li>
			</menu>
		</nav>

		<div
			v-if="!effectiveCollapsed"
			class="sidebar-projects"
		>
			<Loading
				v-if="projectList.isLoading"
				variant="small"
			/>
			<template v-else>
				<nav
					v-if="savedFilterProjects.length"
					class="menu sidebar-section"
					:aria-label="$t('navigation.savedFilters')"
				>
					<div class="sidebar-section-header">
						<span class="sidebar-section-heading">{{ $t('navigation.savedFilters') }}</span>
					</div>
					<ProjectsNavigation
						:model-value="savedFilterProjects"
						:can-edit-order="false"
						:can-collapse="false"
					/>
				</nav>
			</template>
		</div>

		<div class="sidebar-footer">
			<nav
				class="menu footer-menu"
				:aria-label="$t('navigation.settings')"
			>
				<menu class="menu-list other-menu-items">
					<li>
						<RouterLink
							v-tooltip="tooltipFor($t('user.settings.title'))"
							:to="{name: 'user.settings'}"
							class="menu-item"
							:aria-label="$t('user.settings.title')"
						>
							<span class="menu-item-icon icon">
								<Icon icon="cog" />
							</span>
							<span class="menu-item-label">{{ $t('user.settings.title') }}</span>
						</RouterLink>
					</li>
					<li v-if="adminPanelEnabled && authStore.info?.is_admin">
						<RouterLink
							v-tooltip="tooltipFor($t('admin.title'))"
							:to="{name: 'admin.overview'}"
							class="menu-item"
							:aria-label="$t('admin.title')"
						>
							<span class="menu-item-icon icon">
								<Icon icon="lock" />
							</span>
							<span class="menu-item-label">{{ $t('admin.title') }}</span>
						</RouterLink>
					</li>
					<li>
						<BaseButton
							v-tooltip="tooltipFor($t('keyboardShortcuts.title'))"
							variant="text"
							class="menu-item footer-action-button"
							:aria-label="$t('keyboardShortcuts.title')"
							@click="baseStore.setKeyboardShortcutsActive(true)"
						>
							<span class="menu-item-icon icon">
								<Icon icon="keyboard" />
							</span>
							<span class="menu-item-label">{{ $t('keyboardShortcuts.title') }}</span>
						</BaseButton>
					</li>
				</menu>
			</nav>

			<div
				v-if="authStore.info"
				v-tooltip="tooltipFor(authStore.userDisplayName)"
				class="sidebar-user-profile"
			>
				<UserAvatar
					:user="authStore.info"
					:size="28"
					class="sidebar-user-avatar"
				/>
				<span
					v-if="!effectiveCollapsed"
					class="sidebar-user-name"
				>{{ authStore.userDisplayName }}</span>
			</div>

			<div class="sidebar-bottom-row">
				<PoweredByLink
					v-show="!effectiveCollapsed"
					utm-medium="navigation"
				/>
				<BaseButton
					v-if="!isMobile"
					v-tooltip="{
						content: effectiveCollapsed ? $t('misc.showMenu') : $t('misc.hideMenu'),
						placement: 'right',
					}"
					variant="text"
					class="sidebar-collapse-toggle"
					:aria-label="effectiveCollapsed ? $t('misc.showMenu') : $t('misc.hideMenu')"
					:aria-expanded="!effectiveCollapsed"
					@click="toggleCollapsed"
				>
					<svg
						viewBox="0 0 24 24"
						fill="none"
						stroke="currentColor"
						stroke-width="2"
						stroke-linecap="round"
						stroke-linejoin="round"
						aria-hidden="true"
					>
						<rect
							x="3"
							y="3"
							width="18"
							height="18"
							rx="2"
						/>
						<path d="M9 3v18" />
						<path :d="effectiveCollapsed ? 'm14 9 3 3-3 3' : 'm16 15-3-3 3-3'" />
					</svg>
				</BaseButton>
			</div>
		</div>

		<div
			v-if="!isMobile && !effectiveCollapsed"
			class="resize-handle"
			@mousedown="startResize"
			@touchstart="startResize"
		/>
	</aside>
</template>

<script setup lang="ts">
import {computed} from 'vue'
import {useLocalStorage} from '@vueuse/core'

import {SHORTCUTS} from '@/constants/shortcuts'
import {PRO_FEATURE} from '@/constants/proFeatures'
import BaseButton from '@/components/base/BaseButton.vue'
import PoweredByLink from '@/components/home/PoweredByLink.vue'
import ProjectsNavigation from '@/components/home/ProjectsNavigation.vue'
import Logo from '@/components/home/Logo.vue'
import Loading from '@/components/misc/Loading.vue'
import UserAvatar from '@/components/misc/UserAvatar.vue'

import {useBaseStore} from '@/stores/base'
import {useAuthStore} from '@/stores/auth'
import {useConfigStore} from '@/stores/config'
import {useProjects} from '@/composables/useProjects'
import {useSidebarResize} from '@/composables/useSidebarResize'

const baseStore = useBaseStore()
const authStore = useAuthStore()
const configStore = useConfigStore()
const projectList = useProjects()

const timeTrackingEnabled = computed(() => configStore.isProFeatureEnabled(PRO_FEATURE.TIME_TRACKING))
const adminPanelEnabled = computed(() => configStore.isProFeatureEnabled(PRO_FEATURE.ADMIN_PANEL))

const {sidebarWidthStyle, isResizing, startResize, isMobile} = useSidebarResize()

const isCollapsed = useLocalStorage('vikunja-sidebar-collapsed', false)
const effectiveCollapsed = computed(() => !isMobile.value && isCollapsed.value)

function toggleCollapsed() {
	isCollapsed.value = !isCollapsed.value
}

function tooltipFor(label?: string) {
	if (!label) return undefined
	return effectiveCollapsed.value
		? {
			content: label,
			placement: 'right' as const,
		}
		: undefined
}

const savedFilterProjects = computed(() => projectList.savedFilterProjects)
</script>

<style lang="scss" scoped>
.menu-container {
	--sidebar-width: var(--sidebar-expanded-width);

	display: flex;
	flex-direction: column;
	background: var(--bg-sidebar);
	color: var(--text-primary);
	border-inline-end: 1px solid var(--border-subtle);
	padding-block: var(--space-2);
	padding-inline: 0;
	transition: transform var(--transition-panel), inline-size var(--transition-panel);
	position: fixed;
	inset-block-start: var(--topbar-height, #{$navbar-height});
	inset-block-end: 0;
	inset-inline-start: 0;
	transform: translateX(-100%);
	inline-size: var(--sidebar-width);
	overflow-y: auto;
	overflow-x: hidden;
	z-index: var(--z-sidebar, 40);

	[dir="rtl"] & {
		transform: translateX(100%);
	}

	@media screen and (max-width: $tablet) {
		inset-block-start: 0;
		inline-size: 70vw;
		max-inline-size: 21rem;
		padding-block-start: var(--space-3);
		box-shadow: var(--shadow-lg);
		z-index: 20;
	}

	&.is-active {
		transform: translateX(0);
	}

	&.is-resizing {
		transition: none;
	}
}

.sidebar-header {
	display: flex;
	align-items: center;
	justify-content: space-between;
	gap: var(--space-2);
	padding-inline: var(--space-3);
	padding-block-end: var(--space-3);
	margin-block-end: var(--space-2);
	border-block-end: 1px solid var(--border-subtle);
}

.logo {
	display: flex;
	align-items: center;
	min-inline-size: 0;
	padding-inline: var(--space-1);
	border-radius: var(--radius-sm);

	&:focus-visible {
		outline: 2px solid var(--accent-primary);
		outline-offset: 2px;
	}
}

.sidebar-bottom-row {
	position: relative;
	display: flex;
	align-items: center;
	justify-content: center;
	min-block-size: 2rem;
	padding-inline: var(--space-3);
}

.sidebar-bottom-row .menu-bottom-link {
	flex: 0 1 auto;
	min-inline-size: 0;
}

.sidebar-collapse-toggle {
	position: absolute;
	inset-block-start: 50%;
	inset-inline-end: var(--space-3);
	transform: translateY(-50%);
	flex: 0 0 auto;
	display: inline-flex;
	align-items: center;
	justify-content: center;
	inline-size: 2rem;
	block-size: 2rem;
	padding: 0;
	border-radius: var(--radius-sm);
	color: var(--text-secondary);
	font-size: 1.25rem;
	transition: background-color var(--transition-fast), color var(--transition-fast);

	svg {
		inline-size: 1em;
		block-size: 1em;
	}

	&:hover {
		background-color: var(--surface-elevated);
		color: var(--text-primary);
	}

	&:focus-visible {
		box-shadow: none;
		outline: 1px solid var(--text-secondary);
		outline-offset: 1px;
	}
}

.sidebar-create-task {
	padding-inline: var(--space-3);
	padding-block-end: var(--space-3);
}

.sidebar-create-task-button {
	display: flex;
	align-items: center;
	justify-content: center;
	gap: var(--space-2);
	inline-size: 100%;
	block-size: 2.25rem;
	border: 1px solid var(--border-subtle);
	border-radius: var(--radius-md);
	background: var(--surface-elevated);
	color: var(--text-primary);
	font-family: var(--font-sans);
	font-size: var(--text-meta);
	font-weight: 600;
	box-shadow: none;

	&:hover,
	&:focus-visible {
		border-color: var(--accent-primary);
		background: color-mix(in srgb, var(--accent-primary) 8%, var(--surface-elevated));
	}
}

.menu-container.is-collapsed .sidebar-create-task-button {
	justify-content: center;
	padding-inline: 0;
}

.sidebar-projects {
	flex: 1 1 auto;
	min-block-size: 0;
	overflow-y: auto;
	overflow-x: hidden;
	padding-block-start: var(--space-2);
}

.sidebar-section {
	& + & {
		margin-block-start: var(--space-3);
	}
}

.sidebar-section-header {
	display: flex;
	align-items: center;
	justify-content: space-between;
	padding-inline: var(--space-4) var(--space-2);
	padding-block: var(--space-2) var(--space-1);
}

.sidebar-section-heading {
	font-size: var(--text-meta-xs);
	font-weight: 700;
	text-transform: uppercase;
	letter-spacing: 0.04em;
	color: var(--text-secondary);
}

.sidebar-add-project-button {
	display: inline-flex;
	align-items: center;
	justify-content: center;
	inline-size: 1.5rem;
	block-size: 1.5rem;
	padding: 0;
	border-radius: var(--radius-sm);
	color: var(--text-secondary);
	transition: background-color var(--transition-fast), color var(--transition-fast);

	&:hover {
		background-color: var(--surface-elevated);
		color: var(--accent-primary);
	}

	&:focus-visible {
		outline: 2px solid var(--accent-primary);
		outline-offset: 2px;
	}
}

.sidebar-footer {
	margin-block-start: auto;
	padding-block-start: var(--space-3);
	border-block-start: 1px solid var(--border-subtle);
	display: flex;
	flex-direction: column;
	gap: var(--space-2);
}

.footer-action-button {
	display: flex;
	align-items: center;
	justify-content: flex-start;
	inline-size: 100%;
	block-size: 100%;
	padding-block: var(--space-2);
	padding-inline: var(--space-4);
	color: var(--text-secondary);
	font-weight: 500;
	font-family: var(--font-sans);
	border-radius: var(--radius-sm);
	text-align: start;

	&:hover {
		color: var(--text-primary);
		background-color: var(--surface-elevated);
	}

	&:focus-visible {
		outline: 2px solid var(--accent-primary);
		outline-offset: -2px;
	}
}

.sidebar-user-profile {
	display: flex;
	align-items: center;
	gap: var(--space-2);
	padding-inline: var(--space-4);
	padding-block: var(--space-1);
	min-inline-size: 0;
}

.sidebar-user-avatar {
	flex: 0 0 auto;
	border-radius: var(--radius-full);
}

.sidebar-user-name {
	font-size: var(--text-meta);
	font-weight: 600;
	color: var(--text-primary);
	white-space: nowrap;
	overflow: hidden;
	text-overflow: ellipsis;
}

.resize-handle {
	position: absolute;
	inset-block-start: 0;
	inset-block-end: 0;
	inset-inline-end: 0;
	inline-size: 4px;
	cursor: ew-resize;
	background: transparent;
	transition: background-color var(--transition-fast);
	touch-action: none;

	&:hover,
	&:active {
		background-color: var(--accent-primary);
	}
}

.top-menu .menu-list,
.footer-menu .menu-list {
	li {
		font-size: 0.875rem;
		font-weight: 500;
		font-family: var(--font-display);
	}

	li > a,
	li > .footer-action-button {
		position: relative;
		display: flex;
		align-items: center;
		gap: var(--space-3);
		padding-inline: var(--space-4);
		padding-block: var(--space-3);
		border-radius: var(--radius-sm);
		margin-inline: var(--space-2);
		inline-size: calc(100% - var(--space-4));
		color: var(--text-secondary);
		transition: background-color var(--transition-fast), color var(--transition-fast);

		&:hover {
			background-color: var(--surface-elevated);
			color: var(--text-primary);
		}

		&:focus-visible {
			outline: 1px solid var(--text-secondary);
			outline-offset: -1px;
		}

		&.router-link-exact-active,
		&.is-active {
			color: var(--text-primary);
			font-weight: 600;
			background-color: color-mix(in srgb, var(--text-primary) 8%, transparent);

			.menu-item-icon {
				color: var(--text-primary);
			}
		}

		.menu-item-icon {
			display: inline-flex;
			align-items: center;
			justify-content: center;
			inline-size: 1.25rem;
			flex: 0 0 1.25rem;
			padding-inline-end: 0;
		}

		.menu-item-label {
			min-inline-size: 0;
			overflow: hidden;
			text-overflow: ellipsis;
			white-space: nowrap;
		}
	}
}

.menu-container.is-collapsed {
	.sidebar-collapse-toggle {
		position: static;
		transform: none;
	}

	.sidebar-header {
		flex-direction: column;
		padding-inline: var(--space-2);
		gap: var(--space-2);
	}

	.menu-item-label,
	.sidebar-user-name {
		display: none;
	}

	.top-menu .menu-list li > a,
	.footer-menu .menu-list li > a,
	.footer-menu .menu-list li > .footer-action-button {
		justify-content: center;
		padding-inline: 0;
		margin-inline: var(--space-2);
		inline-size: calc(100% - var(--space-4));
	}

	.sidebar-user-profile {
		justify-content: center;
		padding-inline: 0;
	}
}

.menu + .menu {
	padding-block-start: math.div($navbar-padding, 2);
}
</style>
