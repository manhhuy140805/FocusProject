<template>
	<div class="project-settings-shell">
		<div class="project-settings-shell__top">
			<RouterLink
				:to="{name: 'project.index', params: {projectId}}"
				class="project-settings-shell__back"
				:aria-label="t('project.settings.backToProject')"
			>
				<Icon
					icon="arrow-left"
					aria-hidden="true"
				/>
			</RouterLink>
			<span class="project-settings-shell__heading">{{ t('project.settings.title') }}</span>
		</div>

		<SideNavShell
			:navigation-items="navigationItems"
			:label="t('project.settings.title')"
			:section-title="sectionTitle"
			:section-icon="sectionIcon"
		>
			<template #nav-header>
				<div
					v-if="project"
					class="project-settings-shell__identity"
				>
					<span
						class="project-settings-shell__avatar"
						aria-hidden="true"
					>{{ projectInitial }}</span>
					<div class="project-settings-shell__identity-text">
						<p class="project-settings-shell__project-title">
							{{ project.title }}
						</p>
						<p class="project-settings-shell__role">
							{{ roleLabel }}
						</p>
					</div>
				</div>
			</template>
		</SideNavShell>
	</div>
</template>

<script setup lang="ts">
import {computed} from 'vue'
import {useI18n} from 'vue-i18n'
import {useQuery} from '@tanstack/vue-query'
import {useRoute} from 'vue-router'

import SideNavShell, {type SideNavItem} from '@/components/misc/SideNavShell.vue'
import {projectQuery} from '@/client/queries/projects'
import {useConfigStore} from '@/stores/config'
import {useTitle} from '@/composables/useTitle'
import {PERMISSIONS} from '@/constants/permissions'

const props = defineProps<{
	projectId: number
}>()

const {t} = useI18n({useScope: 'global'})
const route = useRoute()
const configStore = useConfigStore()

const {data: project} = useQuery(computed(() => ({...projectQuery(props.projectId), enabled: props.projectId > 0})))

useTitle(() => project.value?.title
	? t('project.settings.titleFor', {project: project.value.title})
	: t('project.settings.title'))

const projectInitial = computed(() => (project.value?.title ?? '').slice(0, 1).toUpperCase() || '?')

const roleLabel = computed(() => {
	switch (project.value?.max_permission) {
		case PERMISSIONS.ADMIN:
			return t('project.share.permission.admin')
		case PERMISSIONS.READ_WRITE:
			return t('project.share.permission.readWrite')
		default:
			return t('project.share.permission.read')
	}
})

const SECTIONS: Record<string, {title: string, icon: string}> = {
	'project.settings.edit': {title: t('project.settings.general'), icon: 'cog'},
	'project.settings.share': {title: t('project.settings.members'), icon: 'users'},
	'project.settings.background': {title: t('project.settings.background'), icon: 'image'},
	'project.settings.views': {title: t('project.settings.views'), icon: 'layer-group'},
	'project.settings.webhooks': {title: t('project.settings.webhooks'), icon: 'bolt'},
	'project.settings.duplicate': {title: t('project.settings.duplicate'), icon: 'paste'},
}

const currentSection = computed(() => SECTIONS[route.name as string])
const sectionTitle = computed(() => currentSection.value?.title ?? '')
const sectionIcon = computed(() => currentSection.value?.icon ?? '')

const navigationItems = computed<SideNavItem[]>(() => {
	const params = {projectId: props.projectId}
	const items: SideNavItem[] = [
		{title: t('project.settings.general'), routeName: 'project.settings.edit', params, icon: 'cog'},
		{title: t('project.settings.members'), routeName: 'project.settings.share', params, icon: 'users'},
		{title: t('project.settings.background'), routeName: 'project.settings.background', params, icon: 'image', group: t('project.settings.groupFeatures')},
		{title: t('project.settings.views'), routeName: 'project.settings.views', params, icon: 'layer-group', group: t('project.settings.groupFeatures')},
	]
	if (configStore.webhooks_enabled) {
		items.push({title: t('project.settings.webhooks'), routeName: 'project.settings.webhooks', params, icon: 'bolt', group: t('project.settings.groupDeveloper')})
	}
	items.push({title: t('project.settings.duplicate'), routeName: 'project.settings.duplicate', params, icon: 'paste', group: t('project.settings.groupOther')})
	return items
})
</script>

<style lang="scss" scoped>
.project-settings-shell {
	display: flex;
	flex-direction: column;
	gap: var(--space-4, 1rem);
	inline-size: 100%;

	// Bound the whole settings frame to the viewport so only the right content
	// pane scrolls (the SideNavShell child fills the rest and scrolls internally).
	@media screen and (min-width: $tablet) {
		block-size: calc(100dvh - var(--shell-topbar-height) - 2 * var(--space-6));

		:deep(.side-nav-shell) {
			flex: 1 1 auto;
			// Fill the space left by this wrapper's heading row instead of using its
			// own viewport calc, which would overflow by that row's height.
			block-size: auto;
			min-block-size: 0;
		}
	}
}

.project-settings-shell__top {
	display: flex;
	align-items: center;
	gap: var(--space-2, 0.5rem);
}

.project-settings-shell__back {
	display: inline-flex;
	align-items: center;
	justify-content: center;
	inline-size: 2rem;
	block-size: 2rem;
	border-radius: var(--radius-md, 8px);
	border: 1px solid var(--border-subtle, var(--border));
	background: var(--surface-primary, var(--white));
	color: var(--text-secondary, var(--text));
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
}

.project-settings-shell__heading {
	font-size: var(--text-body, 0.9375rem);
	font-weight: 600;
	color: var(--text-primary, var(--text-strong));
}

.project-settings-shell__identity {
	display: flex;
	align-items: center;
	gap: var(--space-3, 0.75rem);
	padding: var(--space-3) var(--space-3) var(--space-2);
	margin-block-end: var(--space-2, 0.5rem);
	border-block-end: 1px solid var(--border-subtle, var(--border));

	@media screen and (max-width: $tablet) {
		display: none;
	}
}

.project-settings-shell__avatar {
	display: inline-flex;
	align-items: center;
	justify-content: center;
	inline-size: 2.5rem;
	block-size: 2.5rem;
	border-radius: var(--radius-md, 8px);
	background: color-mix(in srgb, var(--accent-primary, var(--primary)) 14%, transparent);
	color: var(--accent-primary, var(--primary));
	font-weight: 700;
	flex-shrink: 0;
}

.project-settings-shell__identity-text {
	min-inline-size: 0;
}

.project-settings-shell__project-title {
	margin: 0;
	font-weight: 600;
	color: var(--text-primary, var(--text-strong));
	overflow: hidden;
	text-overflow: ellipsis;
	white-space: nowrap;
}

.project-settings-shell__role {
	margin: 0;
	font-size: var(--text-xs, 0.75rem);
	color: var(--text-muted, var(--text-secondary));
}
</style>
