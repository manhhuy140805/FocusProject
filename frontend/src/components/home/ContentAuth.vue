<template>
	<div class="content-auth">
		<BaseButton
			v-show="menuActive"
			:aria-label="$t('navigation.closeSidebar')"
			class="menu-hide-button d-print-none"
			@click="baseStore.setMenuActive(false)"
		>
			<Icon icon="times" />
		</BaseButton>
		<div
			class="app-container"
			:class="{'has-background': background || blurHash}"
			:style="{'background-image': blurHash && `url(${blurHash})`}"
		>
			<div
				:class="{'is-visible': background}"
				class="app-container-background background-fade-in d-print-none"
				:style="{
					'background-image': background && `url(${background})`,
					'filter': backgroundBrightness ? `brightness(${backgroundBrightness}%)` : undefined
				}"
			/>
			<Navigation class="d-print-none" />
			<main
				id="main-content"
				tabindex="-1"
				class="app-content"
				:class="[
					{
						'is-menu-enabled': menuActive,
						'is-sidebar-collapsed': !menuActive,
						'is-full-bleed': isFullBleedRoute,
					},
					$route.name,
				]"
				:style="{'--sidebar-width': shellSidebarWidth}"
			>
				<BaseButton
					v-show="menuActive"
					:aria-label="$t('navigation.closeSidebar')"
					class="mobile-overlay d-print-none"
					@click="baseStore.setMenuActive(false)"
				/>

				<QuickActions />
				<CreateTaskModal
					:enabled="baseStore.createTaskActive"
					:default-title="baseStore.createTaskPrefill?.title ?? ''"
					:default-description="createTaskPrefillDescription"
					@close="baseStore.setCreateTaskActive(false)"
				/>

				<RouterView
					v-slot="{ Component }"
					:route="routeWithModal"
				>
					<keep-alive :include="['project.view']">
						<component :is="Component" />
					</keep-alive>
				</RouterView>

				<TaskSidePeek
					v-if="isTaskPeek"
					:label="$t('task.detail.title')"
					:task-id="peekTaskId"
					@close="closeModal()"
				>
					<component
						:is="currentModal"
						@close="closeModal()"
					/>
				</TaskSidePeek>

				<Modal
					v-else
					:enabled="typeof currentModal !== 'undefined'"
					variant="scrolling"
					class="task-detail-view-modal"
					:aria-label="$t('task.detail.title')"
					@close="closeModal()"
				>
					<component
						:is="currentModal"
						@close="closeModal()"
					/>
				</Modal>

				<BaseButton
					v-shortcut="SHORTCUTS.showKeyboardShortcuts"
					class="keyboard-shortcuts-button d-print-none"
					@click="showKeyboardShortcuts()"
				>
					<span class="is-sr-only">{{ $t('keyboardShortcuts.title') }}</span>
					<Icon icon="keyboard" />
				</BaseButton>
			</main>
		</div>
	</div>
</template>

<script lang="ts" setup>
import {watch, computed, onBeforeUnmount} from 'vue'
import {useLocalStorage} from '@vueuse/core'
import {useRoute, useRouter} from 'vue-router'

import {SHORTCUTS} from '@/constants/shortcuts'
import Navigation from '@/components/home/Navigation.vue'
import QuickActions from '@/components/quick-actions/QuickActions.vue'
import CreateTaskModal from '@/components/tasks/CreateTaskModal.vue'
import TaskSidePeek from '@/components/tasks/TaskSidePeek.vue'
import BaseButton from '@/components/base/BaseButton.vue'

import {useBaseStore} from '@/stores/base'

import {quickAddPrefillDescription} from '@/helpers/quickAddPrefill'

import {useRouteWithModal} from '@/composables/useRouteWithModal'
import {useRenewTokenOnFocus} from '@/composables/useRenewTokenOnFocus'
import {useSidebarResize} from '@/composables/useSidebarResize'
import {useWebSocket} from '@/composables/useWebSocket'
import {useServerCacheEvents} from '@/composables/useServerCacheEvents'
import {useAuthStore} from '@/stores/auth'

const authStore = useAuthStore()
const backgroundBrightness = computed(() =>
	authStore.settings?.frontend_settings?.background_brightness,
)

const {sidebarWidthStyle, isMobile} = useSidebarResize()
// Same key as Navigation.vue: when the sidebar is collapsed to the rail, the content must offset by the rail width.
const sidebarCollapsed = useLocalStorage('vikunja-sidebar-collapsed', false)
const shellSidebarWidth = computed(() =>
	!isMobile.value && sidebarCollapsed.value ? 'var(--sidebar-collapsed-width)' : sidebarWidthStyle.value,
)

const {routeWithModal, currentModal, closeModal, sidePeek} = useRouteWithModal()
const isFullBleedRoute = computed(() =>
	!currentModal.value && routeWithModal.value.name === 'task.detail',
)

const baseStore = useBaseStore()
const background = computed(() => baseStore.background)
const blurHash = computed(() => baseStore.blurHash)
const menuActive = computed(() => baseStore.menuActive)
const createTaskPrefillDescription = computed(() => {
	const prefill = baseStore.createTaskPrefill
	return prefill !== null && (prefill.url !== '' || prefill.description !== '')
		? quickAddPrefillDescription(prefill)
		: ''
})

function showKeyboardShortcuts() {
	baseStore.setKeyboardShortcutsActive(true)
}

const route = useRoute()
const router = useRouter()

// Task detail opened from a list or table row renders as a side peek instead of the dialog modal.
const isTaskPeek = computed(() => Boolean(currentModal.value) && route.name === 'task.detail' && sidePeek.value)
const peekTaskId = computed(() => {
	const id = Number(route.params.id)
	return Number.isFinite(id) && id > 0 ? id : undefined
})

// FIXME: this is really error prone
// Reset the current project highlight in menu if the current route is not project related.
watch(() => route.name as string, (routeName) => {
	if (
		routeName &&
		(
			[
				'home',
				'teams.index',
				'teams.edit',
				'tasks.range',
				'labels.index',
				'migrate.start',
				'projects.index',
			].includes(routeName) ||
			routeName.startsWith('user.settings')
		)
	) {
		baseStore.setCurrentProject(null)
	}
})

// TODO: Reset the title if the page component does not set one itself

useRenewTokenOnFocus()

useServerCacheEvents()
const {connect} = useWebSocket()
connect()

// Listen for task creation from the quick-entry window
const taskUpdateChannel = new BroadcastChannel('vikunja-task-updates')
taskUpdateChannel.onmessage = (event) => {
	if (event.data?.type === 'task-created-open' && event.data?.taskId) {
		router.push({name: 'task.detail', params: {id: event.data.taskId}})
	}
}

onBeforeUnmount(() => {
	taskUpdateChannel.close()
})
</script>

<style lang="scss" scoped>
.menu-hide-button {
	position: fixed;
	inset-block-start: var(--space-2);
	inset-inline-end: var(--space-2);
	z-index: 31;
	inline-size: 3rem;
	block-size: 3rem;
	display: flex;
	justify-content: center;
	align-items: center;
	font-size: 2rem;
	color: var(--text-secondary);
	line-height: 1;
	transition: color var(--transition-base);

	@media screen and (min-width: $tablet) {
		display: none;
	}

	&:hover,
	&:focus {
		color: var(--text-primary);
	}
}

.app-container {
	--shell-topbar-height: max(var(--topbar-height), #{$navbar-height});

	position: relative;
	flex: 1 1 auto;
	display: flex;
	flex-direction: column;
	min-inline-size: 0;
	min-block-size: calc(100dvh - var(--shell-topbar-height));
	background-color: var(--bg-app);

	@media screen and (max-width: $tablet) {
		padding-block-start: var(--shell-topbar-height);
	}
}

.app-content {
	--sidebar-width: var(--sidebar-expanded-width);
	--shell-sidebar-offset: 0px;

	display: flex;
	flex-direction: column;
	flex: 1 1 auto;
	min-inline-size: 0;
	z-index: 10;
	position: relative;
	padding-block: var(--space-6) 0;
	padding-inline: var(--space-4);
	margin-inline-start: var(--shell-sidebar-offset);
	overflow-x: clip;
	transition: margin-inline-start var(--transition-panel);

	@media screen and (max-width: $tablet) {
		margin-inline-start: 0;
		margin-inline-end: 0;
		min-block-size: calc(100dvh - var(--shell-topbar-height));
	}

	@media screen and (min-width: $tablet) {
		padding-block: calc(var(--shell-topbar-height) + var(--space-6)) 0;
		padding-inline: var(--space-6);
	}

	&.is-menu-enabled {
		@media screen and (min-width: $tablet) {
			--shell-sidebar-offset: var(--sidebar-width);
		}
	}

	&.is-full-bleed {
		padding-inline: 0;
		padding-block-end: 0;

		@media screen and (max-width: $tablet) {
			padding-block-start: 0;
		}

		@media screen and (min-width: $tablet) {
			padding-block-start: var(--shell-topbar-height);
		}
	}

	// Used to make sure the spinner is always in the middle while loading
	> .loader-container {
		min-block-size: calc(100dvh - var(--shell-topbar-height) - var(--space-10));
	}
}

.mobile-overlay {
	display: none;
	position: fixed;
	inset-block-start: 0;
	inset-block-end: 0;
	inset-inline-start: 0;
	inset-inline-end: 0;
	block-size: 100dvh;
	inline-size: 100%;
	background: hsla(var(--grey-100-hsl), 0.8);
	background: color-mix(in srgb, var(--bg-app) 80%, transparent);
	z-index: 5;
	opacity: 0;
	transition: opacity var(--transition-panel);

	@media screen and (max-width: $tablet) {
		display: block;
		opacity: 1;
	}
}

.keyboard-shortcuts-button {
	position: fixed;
	inset-block-end: calc(var(--bottom-banners-end-height, 0px) + var(--space-4) - 4px);
	inset-inline-end: var(--space-4);
	z-index: 4500; // The modal has a z-index of 4000
	color: var(--text-secondary);
	transition: color var(--transition-base);

	@media screen and (max-width: $tablet) {
		display: none;
	}
}

.content-auth {
	position: relative;
	z-index: 1;
	flex: 1 1 auto;
	display: flex;
	flex-direction: column;
	min-inline-size: 0;
}
</style>
