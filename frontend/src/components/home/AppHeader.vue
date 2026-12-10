<template>
	<header
		:class="{ 'has-background': background, 'menu-active': menuActive }"
		aria-label="main navigation"
		class="navbar d-print-none"
	>
		<div class="navbar-start">
			<MenuButton class="menu-button" />
			<ProjectSwitcher class="header-switcher" />

			<nav
				aria-label="Breadcrumb"
				class="breadcrumbs"
			>
				<ol class="breadcrumb-list">
					<li
						v-for="(crumb, index) in breadcrumbs"
						:key="`${crumb.label}-${index}`"
						class="breadcrumb-item"
						:class="{'is-secondary-crumb': !crumb.isCurrent}"
					>
						<span
							v-if="index > 0"
							class="breadcrumb-separator is-secondary-crumb"
							aria-hidden="true"
						>
							/
						</span>
						<RouterLink
							v-if="crumb.to && !crumb.isCurrent"
							:to="crumb.to"
							class="breadcrumb-link"
							:title="crumb.label"
						>
							{{ crumb.label }}
						</RouterLink>
						<span
							v-else
							class="breadcrumb-current"
							:aria-current="crumb.isCurrent ? 'page' : undefined"
							:title="crumb.label"
						>
							{{ crumb.label }}
						</span>
					</li>
				</ol>
			</nav>
		</div>

		<div class="navbar-center">
			<OpenQuickActions />
		</div>

		<div class="navbar-end">
			<div
				v-if="currentProject?.id"
				class="project-actions"
			>
				<BaseButton
					v-if="!isEditorContentEmpty(currentProject.description)"
					:to="{ name: 'project.info', params: { projectId: currentProject.id } }"
					class="project-title-button"
					:aria-label="$t('project.description')"
				>
					<Icon icon="circle-info" />
				</BaseButton>

				<ProjectSettingsDropdown
					v-if="canWriteCurrentProject && currentProject.id !== -1"
					class="project-title-dropdown"
					:project="currentProject"
				>
					<template #trigger="{ toggleOpen, open }">
						<BaseButton
							class="project-title-button"
							:aria-label="$t('project.openSettingsMenu')"
							:aria-expanded="open"
							@click="toggleOpen"
						>
							<Icon
								icon="ellipsis-h"
								class="icon"
							/>
						</BaseButton>
					</template>
				</ProjectSettingsDropdown>
			</div>
			<BaseButton
				v-tooltip="$t('project.kanban.addTask')"
				class="topbar-icon-button quick-create-button"
				:aria-label="$t('project.kanban.addTask')"
				@click="openQuickCreate"
			>
				<Icon icon="plus" />
			</BaseButton>
			<TimerBadge />
			<BaseButton
				v-tooltip="isDark ? $t('user.settings.appearance.colorScheme.light') : $t('user.settings.appearance.colorScheme.dark')"
				class="topbar-icon-button theme-toggle-button"
				:aria-label="isDark ? $t('user.settings.appearance.colorScheme.light') : $t('user.settings.appearance.colorScheme.dark')"
				@click="toggleColorScheme"
			>
				<Icon :icon="['far', 'sun']" />
			</BaseButton>
			<Notifications />
			<Dropdown>
				<template #trigger="{ toggleOpen, open }">
					<BaseButton
						class="username-dropdown-trigger"
						variant="secondary"
						:shadow="false"
						:aria-label="authStore.userDisplayName"
						:aria-expanded="open"
						@click="toggleOpen"
					>
						<UserAvatar
							:user="authStore.info"
							:size="32"
							class="avatar"
						/>
						<span class="username">{{ authStore.userDisplayName }}</span>
						<span
							class="mis-1 dropdown-icon icon is-small"
							:style="{
								transform: open ? 'rotate(180deg)' : 'rotate(0)',
							}"
						>
							<Icon icon="chevron-down" />
						</span>
					</BaseButton>
				</template>

				<DropdownItem :to="{ name: 'user.settings' }">
					{{ $t('user.settings.title') }}
				</DropdownItem>
				<DropdownItem
					v-if="adminPanelEnabled && authStore.info?.is_admin"
					:to="{ name: 'admin.overview' }"
				>
					{{ $t('admin.title') }}
				</DropdownItem>
				<DropdownItem
					v-for="(link, index) in legalLinks"
					:key="index"
					:href="link.url"
				>
					{{ link.text }}
				</DropdownItem>
				<DropdownItem @click="baseStore.setKeyboardShortcutsActive(true)">
					{{ $t('keyboardShortcuts.title') }}
				</DropdownItem>
				<DropdownItem :to="{ name: 'about' }">
					{{ $t('about.title') }}
				</DropdownItem>
				<DropdownItem @click="authStore.logout()">
					{{ $t('user.auth.logout') }}
				</DropdownItem>
			</Dropdown>
		</div>
	</header>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useRoute, type RouteLocationRaw } from 'vue-router'
import { useI18n } from 'vue-i18n'

import { PERMISSIONS as Permissions } from '@/constants/permissions'
import { PRO_FEATURE } from '@/constants/proFeatures'

import ProjectSettingsDropdown from '@/components/project/ProjectSettingsDropdown.vue'
import Dropdown from '@/components/misc/Dropdown.vue'
import DropdownItem from '@/components/misc/DropdownItem.vue'
import Notifications from '@/components/notifications/Notifications.vue'
import TimerBadge from '@/components/time-tracking/TimerBadge.vue'
import BaseButton from '@/components/base/BaseButton.vue'
import MenuButton from '@/components/home/MenuButton.vue'
import ProjectSwitcher from '@/components/home/ProjectSwitcher.vue'
import OpenQuickActions from '@/components/misc/OpenQuickActions.vue'
import UserAvatar from '@/components/misc/UserAvatar.vue'

import { getProjectTitle } from '@/helpers/getProjectTitle'
import { isEditorContentEmpty } from '@/helpers/editorContentEmpty'

import { useBaseStore } from '@/stores/base'
import { useConfigStore } from '@/stores/config'
import { useAuthStore } from '@/stores/auth'
import { useCurrentProject } from '@/composables/useCurrentProject'
import { useProjects } from '@/composables/useProjects'
import { useLegalLinks } from '@/composables/useLegalLinks'
import { useColorScheme } from '@/composables/useColorScheme'

interface BreadcrumbItem {
	label: string,
	to?: RouteLocationRaw,
	isCurrent?: boolean,
}

const baseStore = useBaseStore()
const projectList = useProjects()
const { currentProject } = useCurrentProject()
const background = computed(() => baseStore.background)
const canWriteCurrentProject = computed(() =>
	currentProject.value?.max_permission !== null &&
	currentProject.value?.max_permission !== undefined &&
	currentProject.value.max_permission > Permissions.READ,
)
const menuActive = computed(() => baseStore.menuActive)

const route = useRoute()
const { t } = useI18n()
const pageTitle = computed(() => {
	const title = route.meta.title as string | undefined
	return title ? t(title) : ''
})

const breadcrumbs = computed<BreadcrumbItem[]>(() => {
	const project = currentProject.value
	if (project?.id) {
		if (project.id < 0) {
			return [
				{
					label: getProjectTitle(project),
					to: { name: 'project.index', params: { projectId: project.id } },
					isCurrent: true,
				},
			]
		}

		const chain = projectList.getAncestors(project)
		const nodes = chain.length > 0 ? chain : [project]
		return [
			{
				label: t('project.projects'),
				to: { name: 'projects.index' },
			},
			...nodes.map((node, index) => ({
				label: node.title === '' ? t('misc.loading') : getProjectTitle(node),
				to: { name: 'project.index', params: { projectId: node.id } },
				isCurrent: index === nodes.length - 1,
			})),
		]
	}

	const routeName = route.name?.toString() ?? ''
	if (routeName === 'task.detail') {
		return [
			{
				label: t('navigation.overview'),
				to: { name: 'home' },
			},
			{
				label: `#${route.params.id}`,
				isCurrent: true,
			},
		]
	}

	if (routeName.startsWith('user.settings')) {
		const settingsLabel = t('user.settings.title')
		if (pageTitle.value && pageTitle.value !== settingsLabel) {
			return [
				{
					label: settingsLabel,
					to: { name: 'user.settings' },
				},
				{
					label: pageTitle.value,
					isCurrent: true,
				},
			]
		}
		return [
			{
				label: settingsLabel,
				isCurrent: true,
			},
		]
	}

	if (routeName.startsWith('admin')) {
		const adminLabel = t('admin.title')
		if (pageTitle.value && pageTitle.value !== adminLabel) {
			return [
				{
					label: adminLabel,
					to: { name: 'admin.overview' },
				},
				{
					label: pageTitle.value,
					isCurrent: true,
				},
			]
		}
		return [
			{
				label: adminLabel,
				isCurrent: true,
			},
		]
	}

	if (pageTitle.value) {
		return [
			{
				label: pageTitle.value,
				isCurrent: true,
			},
		]
	}

	return [
		{
			label: t('navigation.overview'),
			isCurrent: true,
		},
	]
})

function openQuickCreate() {
	baseStore.setCreateTaskActive(true)
}

const { isDark, setColorScheme } = useColorScheme()
function toggleColorScheme() {
	setColorScheme(isDark.value ? 'light' : 'dark')
}

const authStore = useAuthStore()
const configStore = useConfigStore()
const legalLinks = useLegalLinks()
const adminPanelEnabled = computed(() => configStore.isProFeatureEnabled(PRO_FEATURE.ADMIN_PANEL))
</script>

<style lang="scss" scoped>
.navbar {
	--navbar-button-min-width: 36px;
	--navbar-gap-width: var(--space-2);
	--navbar-icon-size: 1.125rem;

	position: fixed;
	inset-block-start: 0;
	inset-inline: 0;
	z-index: var(--z-topbar, 30);

	display: flex;
	align-items: center;
	justify-content: space-between;
	gap: var(--navbar-gap-width);
	min-block-size: var(--topbar-height, #{$navbar-height});
	padding-inline: var(--space-3);

	background: var(--surface-primary);
	border-block-end: 1px solid var(--border-subtle);

	@media screen and (min-width: $tablet) {
		padding-inline: var(--space-4);
	}

	&.menu-active {
		@media screen and (max-width: $tablet) {
			z-index: 0;
		}
	}

	:deep() {
		.trigger-button {
			color: var(--text-secondary);
			font-size: var(--navbar-icon-size);
		}
	}
}

.navbar-start {
	display: flex;
	align-items: center;
	gap: var(--space-2);
	flex: 0 1 auto;
}

.navbar-center {
	display: flex;
	align-items: center;
	justify-content: center;
	flex: 0 1 24rem;
	max-inline-size: 100%;
	min-inline-size: 0;
}

.menu-button,
.header-switcher {
	flex: 0 0 auto;
}

// Desktop uses the sidebar collapse toggle; the header button stays only for mobile, where that toggle is hidden.
.menu-button {
	flex-shrink: 0;

	@media screen and (min-width: $tablet) {
		display: none;
	}
}

.breadcrumbs {
	min-inline-size: 0;
	flex: 1 1 auto;

	@media screen and (max-width: $tablet) {
		display: none;
	}
}

.breadcrumb-list {
	display: flex;
	align-items: center;
	gap: var(--space-1);
	list-style: none;
	margin: 0;
	padding: 0;
	min-inline-size: 0;
}

.breadcrumb-item {
	display: inline-flex;
	align-items: center;
	gap: var(--space-1);
	min-inline-size: 0;

	&.is-secondary-crumb {
		@media screen and (max-width: $tablet) {
			display: none;
		}
	}
}

.breadcrumb-separator {
	color: var(--text-secondary);
	font-size: var(--text-meta);
	user-select: none;

	&.is-secondary-crumb {
		@media screen and (max-width: $tablet) {
			display: none;
		}
	}
}

.breadcrumb-link,
.breadcrumb-current {
	display: inline-block;
	max-inline-size: 16rem;
	overflow: hidden;
	text-overflow: ellipsis;
	white-space: nowrap;
	font-size: var(--text-body);

	@media screen and (max-width: $tablet) {
		max-inline-size: 9rem;
	}
}

.breadcrumb-link {
	color: var(--text-secondary);
	text-decoration: none;
	border-radius: var(--radius-sm);
	padding-inline: var(--space-1);
	transition: color var(--transition-fast);

	&:hover {
		color: var(--text-primary);
	}

	&:focus-visible {
		outline: 2px solid var(--accent-primary);
		outline-offset: 2px;
	}
}

.breadcrumb-current {
	color: var(--text-primary);
	font-weight: 500;
}

.project-actions {
	display: flex;
	align-items: center;
	gap: var(--space-2);
	flex: 0 0 auto;

	// The project page header has the same actions, so the header copy is desktop only.
	@media screen and (max-width: $tablet) {
		display: none;
	}

	.project-title-button {
		min-inline-size: 2rem;
		min-block-size: 2rem;
		padding-inline: var(--space-2);
		border: 1px solid var(--border-subtle);
		border-radius: var(--radius-md);
		background-color: var(--surface-primary);
		color: var(--text-secondary);
		font-size: 0.875rem;

		&:hover {
			border-color: var(--text-secondary);
			color: var(--text-primary);
			background-color: var(--surface-primary);
		}
	}
}

.project-title-dropdown {
	display: inline-flex;
	align-items: center;
}

.project-title-button,
.topbar-icon-button {
	min-inline-size: var(--navbar-button-min-width);
	min-block-size: var(--navbar-button-min-width);
	display: inline-flex;
	align-items: center;
	justify-content: center;
	border-radius: var(--radius-sm);
	font-size: var(--navbar-icon-size);
	color: var(--text-secondary);
	transition: color var(--transition-fast), background-color var(--transition-fast);

	&:hover {
		color: var(--text-primary);
		background-color: var(--surface-elevated);
	}

	&:focus-visible {
		outline: 2px solid var(--accent-primary);
		outline-offset: 2px;
	}
}

.navbar-end {
	flex: 0 0 auto;
	display: flex;
	align-items: center;
	justify-content: flex-end;
	gap: var(--space-1);

	> * {
		min-inline-size: var(--navbar-button-min-width);

		// On desktop the header has room, so keep the actions from squeezing the timer badge.
		@media screen and (min-width: $tablet) {
			flex-shrink: 0;
		}
	}
}

.username-dropdown-trigger {
	padding-inline: var(--space-2);
	display: inline-flex;
	align-items: center;
	font-size: var(--text-meta);
	font-weight: 500;
	gap: var(--space-2);

	:deep(.avatar) {
		margin-inline-end: 0;
	}

	[dir="rtl"] & {
		flex-direction: row-reverse;
	}

	&:focus-visible {
		outline: 2px solid var(--accent-primary);
		outline-offset: 2px;
	}
}

.username {
	font-family: var(--font-sans);

	@media screen and (max-width: $tablet) {
		display: none;
	}
}

.dropdown-icon {
	transition: transform var(--transition-fast);
}

.avatar {
	border-radius: var(--radius-full);
	vertical-align: middle;
	block-size: 32px;
}
</style>
