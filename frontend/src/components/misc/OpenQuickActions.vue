<script setup lang="ts">
import BaseButton from '@/components/base/BaseButton.vue'
import {useBaseStore} from '@/stores/base'
import {onBeforeUnmount, onMounted} from 'vue'
import {eventToShortcutString} from '@/helpers/shortcut'
import {isAppleDevice} from '@/helpers/isAppleDevice'
import {PRIMARY_MODIFIER_KEY} from '@/constants/shortcuts'

const baseStore = useBaseStore()

// See https://github.com/github/hotkey/discussions/85#discussioncomment-5214660
function openQuickActionsViaHotkey(event: KeyboardEvent) {
	const shortcutString = eventToShortcutString(event)
	if (!shortcutString) return

	// On macOS, use Cmd+K (Meta+K), on other platforms use Ctrl+K (Control+K)
	const expectedShortcut = isAppleDevice() ? 'Meta+KeyK' : 'Control+KeyK'
	if (shortcutString !== expectedShortcut) return

	event.preventDefault()

	openQuickActions()
}

onMounted(() => {
	document.addEventListener('keydown', openQuickActionsViaHotkey)
})

onBeforeUnmount(() => {
	document.removeEventListener('keydown', openQuickActionsViaHotkey)
})

function openQuickActions() {
	baseStore.setQuickActionsActive(true)
}
</script>

<template>
	<BaseButton
		class="trigger-button search-pill-button"
		:title="$t('keyboardShortcuts.quickSearch')"
		:aria-label="$t('keyboardShortcuts.quickSearch')"
		@click="openQuickActions"
	>
		<Icon
			icon="search"
			class="search-pill-icon"
		/>
		<span class="search-pill-label">{{ $t('filters.simple.search') }}</span>
		<kbd class="search-shortcut-hint">{{ PRIMARY_MODIFIER_KEY }} + K</kbd>
	</BaseButton>
</template>

<style lang="scss" scoped>
.search-pill-button {
	display: inline-flex;
	align-items: center;
	gap: var(--space-2);
	block-size: 2.125rem;
	padding-inline: var(--space-3);
	border-radius: var(--radius-md);
	border: 1px solid var(--border-subtle);
	background-color: var(--surface-elevated);
	color: var(--text-secondary);
	font-size: var(--text-meta);
	transition: border-color var(--transition-fast), background-color var(--transition-fast), color var(--transition-fast);

	&:hover {
		border-color: var(--accent-primary);
		color: var(--text-primary);
	}

	&:focus-visible {
		outline: 2px solid var(--accent-primary);
		outline-offset: 2px;
	}
}

.search-pill-icon {
	flex: 0 0 auto;
	font-size: 0.875rem;
}

.search-pill-label {
	white-space: nowrap;

	@media screen and (max-width: $tablet) {
		display: none;
	}
}

.search-shortcut-hint {
	display: inline-flex;
	align-items: center;
	padding-inline: var(--space-1);
	padding-block: 1px;
	border-radius: var(--radius-sm);
	border: 1px solid var(--border-subtle);
	background-color: var(--surface-primary);
	color: var(--text-secondary);
	font-family: var(--font-mono);
	font-size: var(--text-meta-xs);
	line-height: 1.25;
	white-space: nowrap;

	@media screen and (max-width: $tablet) {
		display: none;
	}
}
</style>
