<template>
	<div
		class="project-card"
		:class="{
			'has-background': hasBackground,
			'is-light-background': backgroundIsLight,
			'is-archived-card': project.is_archived,
		}"
	>
		<div
			class="project-card__cover"
			:class="{'is-active': hasBackground}"
			:style="[accentStyle, coverStyle]"
		>
			<div
				class="project-background background-fade-in"
				:class="{'is-visible': background}"
				:style="backgroundStyle"
			/>
			<span
				class="project-card__badge"
				:class="{
					'is-saved-filter': isSavedFilter,
					'is-favorites-pseudo': isFavoritesPseudo,
				}"
				:style="projectIconStyle"
				aria-hidden="true"
			>
				<Icon :icon="projectIcon" />
			</span>
		</div>

		<BaseButton
			class="project-button"
			:aria-label="buttonLabel"
			:title="textOnlyDescription || undefined"
			:to="{
				name: 'project.index',
				params: {projectId: project.id},
			}"
		/>

		<div class="project-card__body">
			<p
				v-if="parentTitle"
				class="project-parent"
			>
				<span class="project-parent__name">{{ parentTitle }}</span>
				<span
					class="project-parent__separator"
					aria-hidden="true"
				>›</span>
			</p>

			<div class="project-card__header">
				<div
					class="project-title"
					aria-hidden="true"
				>
					<span class="project-title-text">
						{{ titleParts.head }}<span :class="{'title-tail': project.is_shared}">{{ titleParts.tail }}<span
							v-if="project.is_shared"
							v-tooltip="$t('project.sharedWithOthers')"
							class="shared-icon"
						><Icon icon="users" /></span></span>
					</span>
				</div>

				<div class="project-actions">
					<Badge
						v-if="project.is_archived"
						variant="warning"
						size="sm"
						class="is-archived"
					>
						{{ $t('project.archived') }}
					</Badge>
					<BaseButton
						v-if="!project.is_archived && project.id > -1"
						class="favorite"
						:aria-label="project.is_favorite ? $t('project.unfavorite') : $t('project.favorite')"
						:class="{'is-favorite': project.is_favorite}"
						@click.prevent.stop="toggleProjectFavorite"
					>
						<Icon :icon="project.is_favorite ? 'star' : ['far', 'star']" />
					</BaseButton>
					<ProjectSettingsDropdown
						v-if="canManageProject"
						class="settings-dropdown"
						:project="project"
					/>
				</div>
			</div>

			<div
				v-if="project.identifier"
				class="project-card__identity"
			>
				<span class="project-identifier">
					<Icon
						icon="lock"
						aria-hidden="true"
					/>
					{{ project.identifier }}
				</span>
			</div>

			<p
				v-if="textOnlyDescription"
				class="project-description"
			>
				{{ textOnlyDescription }}
			</p>

			<div
				v-if="hasFooterMeta"
				class="project-card__footer"
			>
				<span
					v-if="project.owner?.username"
					class="project-owner"
					:title="ownerLabel"
				>
					<UserAvatar
						:user="project.owner"
						:size="22"
						:alt="ownerLabel"
						class="project-owner-avatar"
					/>
					<span class="project-owner-name">{{ ownerLabel }}</span>
				</span>

				<div class="project-card__footer-end">
					<time
						v-if="updatedRelative"
						class="project-updated"
						:datetime="project.updated"
						:title="updatedFull"
					>
						{{ updatedRelative }}
					</time>

					<div
						v-if="project.views.length > 0"
						class="project-views"
					>
						<span
							v-for="view in displayedViews"
							:key="view.id ?? view.view_kind"
							class="project-view-pill"
							:title="view.title || view.view_kind"
						>
							<Icon
								:icon="viewKindIcon(view.view_kind)"
								aria-hidden="true"
							/>
						</span>
						<span
							v-if="project.views.length > displayedViews.length"
							class="project-view-more"
						>
							+{{ project.views.length - displayedViews.length }}
						</span>
					</div>
				</div>
			</div>
		</div>
	</div>
</template>

<script lang="ts" setup>
import {computed} from 'vue'
import {useI18n} from 'vue-i18n'
import type {IconProp} from '@fortawesome/fontawesome-svg-core'
import {
	isFavoritesPseudoProject,
	isSavedFilterProject,
	usePatchProjectFavoriteMutation,
	type ProjectResponse,
} from '@/client/queries/projects'

import BaseButton from '@/components/base/BaseButton.vue'
import Badge from '@/components/misc/Badge.vue'
import UserAvatar from '@/components/misc/UserAvatar.vue'
import ProjectSettingsDropdown from '@/components/project/ProjectSettingsDropdown.vue'
import {PERMISSIONS} from '@/constants/permissions'

import {useProjectBackground} from '@/composables/useProjectBackground'
import {blurHashIsLight} from '@/helpers/color/blurHashIsLight'
import {getProjectTitle} from '@/helpers/getProjectTitle'
import {htmlToPreviewText} from '@/helpers/htmlToPreviewText'
import {dateIsValid, formatDateSince, formatDisplayDate} from '@/helpers/time/formatDate'

const props = withDefaults(defineProps<{
	project: ProjectResponse,
	parentProject?: ProjectResponse | null,
}>(), {
	parentProject: null,
})

const VIEW_KIND_ICONS: Record<string, IconProp> = {
	list: 'list',
	gantt: 'align-left',
	table: 'table',
	kanban: 'th',
}

const {background, blurHashUrl} = useProjectBackground(() => props.project)
const hasBackground = computed(() => Boolean(blurHashUrl.value || background.value))
const backgroundIsLight = computed(() => blurHashIsLight(props.project.background_blur_hash ?? ''))

const isFavoritesPseudo = computed(() => isFavoritesPseudoProject(props.project))
const isSavedFilter = computed(() => isSavedFilterProject(props.project))
const canManageProject = computed(() => (
	typeof props.project.max_permission === 'number' &&
	props.project.max_permission > PERMISSIONS.READ
))

const projectIcon = computed(() => {
	if (isFavoritesPseudo.value) {
		return 'star'
	}
	if (isSavedFilter.value) {
		return 'filter'
	}
	return 'layer-group'
})

const projectIconStyle = computed(() => {
	if (!props.project.hex_color || isFavoritesPseudo.value || isSavedFilter.value) {
		return undefined
	}
	return {color: props.project.hex_color}
})

// The card header uses the project color as a subtle wash, matching the
// reference cover band without inventing a cover image the project lacks.
const accentStyle = computed(() => {
	if (!props.project.hex_color || isFavoritesPseudo.value || isSavedFilter.value) {
		return undefined
	}
	return {'--project-accent': props.project.hex_color}
})

const coverStyle = computed(() => {
	const styles: Record<string, string> = {}
	if (blurHashUrl.value) {
		styles.backgroundImage = `url(${blurHashUrl.value})`
	}
	return styles
})

const backgroundStyle = computed(() => (
	background.value ? {backgroundImage: `url(${background.value})`} : undefined
))

const parentTitle = computed(() => {
	if (!props.parentProject || props.project.parent_project_id === 0) {
		return ''
	}
	return getProjectTitle(props.parentProject)
})

const favoriteMutation = usePatchProjectFavoriteMutation()

async function toggleProjectFavorite() {
	if (props.project.id <= 0 || props.project.is_archived) {
		return
	}
	await favoriteMutation.mutateAsync({
		id: props.project.id,
		isFavorite: !props.project.is_favorite,
	})
}

const {t} = useI18n()
// The title is aria-hidden, so the shared state has to be in the link label.
const buttonLabel = computed(() => props.project.is_shared
	? `${props.project.title}, ${t('project.sharedWithOthers')}`
	: props.project.title)

// Keeps the icon on the same line as the last word.
const titleParts = computed(() => {
	const title = getProjectTitle(props.project)
	const split = title.lastIndexOf(' ') + 1
	return {
		head: title.slice(0, split),
		tail: title.slice(split),
	}
})

const textOnlyDescription = computed(() => htmlToPreviewText(props.project.description ?? '').trim())

const ownerLabel = computed(() => (
	props.project.owner?.name || props.project.owner?.username || ''
))

const updatedRelative = computed(() => {
	if (!props.project.updated || !dateIsValid(props.project.updated)) {
		return ''
	}
	return formatDateSince(props.project.updated)
})

const updatedFull = computed(() => {
	if (!props.project.updated || !dateIsValid(props.project.updated)) {
		return ''
	}
	return formatDisplayDate(props.project.updated)
})

const displayedViews = computed(() => props.project.views.slice(0, 4))

const hasFooterMeta = computed(() => Boolean(
	props.project.owner?.username ||
	updatedRelative.value ||
	props.project.views.length > 0,
))

function viewKindIcon(viewKind?: string): IconProp {
	return (viewKind && VIEW_KIND_ICONS[viewKind]) || 'eye'
}
</script>

<style lang="scss" scoped>
.project-card {
	position: relative;
	display: flex;
	flex-direction: column;
	background-color: var(--surface-primary, var(--white));
	border: 1px solid var(--border-subtle, var(--border));
	border-radius: var(--radius-lg, 12px);
	box-shadow: var(--shadow-sm);
	transition:
		box-shadow var(--transition-base, 150ms ease),
		border-color var(--transition-base, 150ms ease),
		transform var(--transition-fast, 120ms ease);

	&:hover {
		border-color: var(--accent-primary, var(--primary));
		box-shadow: var(--shadow-md);
	}

	&:focus-within {
		border-color: var(--accent-primary, var(--primary));
		box-shadow: var(--shadow-md);
	}
}

.project-card__cover {
	position: relative;
	block-size: 5.75rem;
	border-start-start-radius: calc(var(--radius-lg, 12px) - 1px);
	border-start-end-radius: calc(var(--radius-lg, 12px) - 1px);
	background-color: var(--surface-elevated, var(--grey-100));
	background-image: linear-gradient(
		135deg,
		color-mix(in srgb, var(--project-accent, var(--surface-elevated)) 26%, transparent),
		color-mix(in srgb, var(--project-accent, var(--surface-elevated)) 7%, transparent)
	);
	background-size: cover;
	background-repeat: no-repeat;
	background-position: center;

	&.is-active {
		border-block-end: 1px solid var(--border-subtle, var(--border));
	}

	// No background image: fall back to a solid accent-tinted block so the
	// cover never reads as an empty grey strip.
	&:not(.is-active) {
		background-image: none;
		background-color: color-mix(
			in srgb,
			var(--project-accent, var(--grey-300)) 24%,
			var(--surface-elevated, var(--grey-100))
		);
	}
}

.project-background {
	position: absolute;
	inset: 0;
	border-start-start-radius: inherit;
	border-start-end-radius: inherit;
	background-size: cover;
	background-repeat: no-repeat;
	background-position: center;
}

.background-fade-in {
	opacity: 0;
	transition: opacity var(--transition-base, 150ms ease);

	&.is-visible {
		opacity: 1;
	}
}

.project-card__badge {
	position: absolute;
	inset-block-end: -1rem;
	inset-inline-start: var(--space-4, 1rem);
	z-index: 2;
	display: inline-flex;
	align-items: center;
	justify-content: center;
	inline-size: 2rem;
	block-size: 2rem;
	border: 2px solid var(--surface-primary, var(--white));
	border-radius: var(--radius-md, 8px);
	background-color: var(--surface-primary, var(--white));
	box-shadow: var(--shadow-sm);
	color: var(--accent-primary, var(--primary));
	font-size: 0.875rem;
	pointer-events: none;

	&.is-saved-filter {
		color: var(--text-secondary, var(--grey-500));
	}

	&.is-favorites-pseudo {
		color: var(--warning);
	}
}

.project-button {
	position: absolute;
	inset: 0;
	z-index: 1;
	border-radius: inherit;
}

.project-card__body {
	position: relative;
	display: flex;
	flex: 1;
	flex-direction: column;
	gap: var(--space-2, 0.5rem);
	padding: var(--space-4, 1rem);
	padding-block-start: var(--space-6, 1.5rem);
	pointer-events: none;
}

.project-parent {
	display: flex;
	align-items: center;
	gap: var(--space-1, 0.25rem);
	margin: 0;
	min-inline-size: 0;
	font-size: var(--text-meta-xs, 0.75rem);
	color: var(--text-secondary, var(--text-muted));
}

.project-parent__name {
	overflow: hidden;
	text-overflow: ellipsis;
	white-space: nowrap;
	max-inline-size: 12rem;
}

.project-parent__separator {
	flex-shrink: 0;
	font-size: 0.875rem;
	line-height: 1;
}

.project-card__header {
	display: flex;
	align-items: flex-start;
	justify-content: space-between;
	gap: var(--space-2, 0.5rem);
}

.project-title {
	flex: 1;
	min-inline-size: 0;
	font-family: var(--font-display, $vikunja-font);
	font-weight: 700;
	font-size: var(--text-card-title, 1rem);
	line-height: var(--leading-tight, 1.25);
	color: var(--text-primary, var(--text-strong));
}

.project-title-text {
	overflow: hidden;
	text-overflow: ellipsis;
	word-break: break-word;
	display: -webkit-box;
	-webkit-line-clamp: 2;
	-webkit-box-orient: vertical;
}

.title-tail {
	white-space: nowrap;
}

.shared-icon {
	position: relative;
	z-index: 2;
	pointer-events: auto;
	margin-inline-start: 0.375rem;
	font-size: 0.8125rem;
	color: var(--text-secondary, var(--text-muted));
}

.project-card__identity {
	display: flex;
	align-items: center;
	gap: var(--space-2, 0.5rem);
	min-inline-size: 0;
}

.project-identifier {
	display: inline-flex;
	align-items: center;
	gap: 0.3125rem;
	flex-shrink: 0;
	color: var(--text-secondary, var(--text-muted));
	font-family: var(--font-mono);
	font-size: var(--text-meta-xs, 0.75rem);
	font-weight: 600;
	line-height: 1.2;

	i,
	:deep(svg) {
		font-size: 0.6875rem;
		opacity: 0.75;
	}
}

.project-actions {
	position: relative;
	z-index: 2;
	display: flex;
	align-items: center;
	gap: var(--space-1, 0.25rem);
	flex-shrink: 0;
	pointer-events: auto;
}

.favorite,
.settings-dropdown {
	transition: opacity var(--transition-fast, 120ms ease), color var(--transition-fast, 120ms ease);
	opacity: 1;
	color: var(--text-secondary, var(--text-muted));

	&:hover {
		color: var(--warning);
	}

	&.is-favorite {
		opacity: 1;
		color: var(--warning);
	}
}

@media (hover: hover) and (pointer: fine) {
	.project-card .favorite:not(.is-favorite),
	.project-card .settings-dropdown {
		opacity: 0;
	}

	.project-card:hover .favorite,
	.project-card:hover .settings-dropdown,
	.project-card:focus-within .favorite,
	.project-card:focus-within .settings-dropdown,
	.settings-dropdown:has([aria-expanded="true"]) {
		opacity: 1;
	}
}

.project-description {
	margin: 0;
	font-size: var(--text-meta, 0.8125rem);
	line-height: var(--leading-normal, 1.5);
	color: var(--text-secondary, var(--text-muted));
	overflow: hidden;
	text-overflow: ellipsis;
	display: -webkit-box;
	-webkit-line-clamp: 2;
	-webkit-box-orient: vertical;
}

.project-card__footer {
	margin-block-start: auto;
	padding-block-start: var(--space-3, 0.75rem);
	border-block-start: 1px solid var(--border-subtle, var(--border));
	display: flex;
	align-items: center;
	justify-content: space-between;
	gap: var(--space-2, 0.5rem);
}

.project-owner {
	display: inline-flex;
	align-items: center;
	gap: var(--space-2, 0.5rem);
	min-inline-size: 0;
}

.project-owner-avatar {
	flex-shrink: 0;
	border-radius: var(--radius-full, 9999px);
	object-fit: cover;
}

.project-owner-name {
	overflow: hidden;
	text-overflow: ellipsis;
	white-space: nowrap;
	font-size: var(--text-meta-xs, 0.75rem);
	font-weight: 600;
	color: var(--text-secondary, var(--text-muted));
}

.project-card__footer-end {
	display: inline-flex;
	align-items: center;
	gap: var(--space-2, 0.5rem);
	min-inline-size: 0;
}

.project-updated {
	font-size: var(--text-meta-xs, 0.75rem);
	color: var(--text-secondary, var(--text-muted));
	white-space: nowrap;
	overflow: hidden;
	text-overflow: ellipsis;
}

.project-views {
	display: inline-flex;
	align-items: center;
	gap: var(--space-1, 0.25rem);
	flex-shrink: 0;
}

.project-view-pill {
	display: inline-flex;
	align-items: center;
	justify-content: center;
	inline-size: 1.375rem;
	block-size: 1.375rem;
	border-radius: var(--radius-sm, 6px);
	background-color: var(--surface-elevated, var(--grey-100));
	color: var(--text-secondary, var(--text-muted));
	font-size: 0.6875rem;
}

.project-view-more {
	font-size: var(--text-meta-xs, 0.75rem);
	font-weight: 600;
	color: var(--text-secondary, var(--text-muted));
}
</style>
