<script setup lang="ts">
import BaseButton from '@/components/base/BaseButton.vue'
import {useBaseStore} from '@/stores/base'
import {onBeforeUnmount, onMounted} from 'vue'
import {eventToShortcutString} from '@/helpers/shortcut'
import {isAppleDevice} from '@/helpers/isAppleDevice'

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
	</BaseButton>
</template>

<style lang="scss" scoped>
.search-pill-button {
	display: inline-flex;
	align-items: center;
	gap: var(--space-2);
	block-size: 2rem;
	inline-size: 100%;
	justify-content: flex-start;
	padding-inline: var(--space-3);
	border-radius: var(--radius-md);
	border: 1px solid var(--border-subtle);
	background-color: var(--surface-primary);
	color: var(--text-secondary);
	font-family: var(--font-sans);
	font-size: 0.875rem;
	font-weight: 400;
	line-height: var(--leading-tight);
	letter-spacing: normal;
	transition: border-color var(--transition-fast), color var(--transition-fast);

	&:hover {
		border-color: var(--text-secondary);
		color: var(--text-primary);
	}

	&:focus-visible {
		outline: 1px solid var(--text-secondary);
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

</style>
