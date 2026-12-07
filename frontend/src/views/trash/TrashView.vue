<template>
	<div class="content trash-view">
		<header class="trash-header">
			<h1 class="text-page-title trash-header__title">
				{{ $t('trash.title') }}
			</h1>
			<div class="trash-header__controls">
				<SwitchView
					is="nav"
					:aria-label="$t('trash.tabs.label')"
				>
					<BaseButton
						class="switch-view-button"
						:class="{'is-active': route.name === 'trash.tasks'}"
						:to="{name: 'trash.tasks'}"
					>
						{{ $t('quickActions.tasks') }}
					</BaseButton>
					<BaseButton
						class="switch-view-button"
						:class="{'is-active': route.name === 'trash.projects'}"
						:to="{name: 'trash.projects'}"
					>
						{{ $t('quickActions.projects') }}
					</BaseButton>
				</SwitchView>
				<!-- Each tab teleports its own actions here -->
				<div
					id="trash-actions"
					class="trash-header__actions"
				/>
			</div>
		</header>
		<RouterView />
	</div>
</template>

<script setup lang="ts">
import {useRoute} from 'vue-router'
import {useI18n} from 'vue-i18n'

import BaseButton from '@/components/base/BaseButton.vue'
import SwitchView from '@/components/misc/SwitchView.vue'
import {useTitle} from '@/composables/useTitle'

const route = useRoute()
const {t} = useI18n({useScope: 'global'})
useTitle(() => t('trash.title'))
</script>

<style lang="scss" scoped>
.trash-view {
	inline-size: 100%;
}

.trash-header {
	display: flex;
	flex-wrap: wrap;
	align-items: center;
	justify-content: space-between;
	gap: var(--space-4, 1rem);
	margin-block-end: var(--space-5, 1.25rem);
	padding-block-end: var(--space-4, 1rem);
	border-block-end: 1px solid var(--border-subtle, var(--border));
}

.trash-header__title {
	margin: 0;
	color: var(--text-primary, var(--text-strong));
}

.trash-header__controls {
	display: flex;
	flex-wrap: wrap;
	align-items: center;
	gap: var(--space-3, 0.75rem);
}

.trash-header__actions {
	display: flex;
	align-items: center;
	gap: var(--space-2, 0.5rem);

	&:empty {
		display: none;
	}
}
</style>
