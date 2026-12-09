<template>
	<slot
		name="trigger"
		:is-open="openValue"
		:toggle="toggle"
		:close="close"
	/>
	<Modal
		v-if="asSheet && openValue"
		variant="sheet"
		:title="sheetTitle"
		@close="close"
	>
		<template
			v-if="$slots['header-action']"
			#header-action
		>
			<slot name="header-action" />
		</template>
		<slot
			name="content"
			:is-open="openValue"
			:toggle="toggle"
			:close="close"
		/>
	</Modal>
	<div
		v-else-if="!asSheet"
		ref="popup"
		popover="auto"
		class="popup"
		:class="{
			'is-open': openValue,
		}"
		:style="floatingStyle"
		@toggle="onToggle"
	>
		<slot
			name="content"
			:is-open="openValue"
			:toggle="toggle"
			:close="close"
		/>
	</div>
</template>

<script setup lang="ts">
import {computed, onScopeDispose, ref, watch, watchEffect} from 'vue'
import {onClickOutside, onKeyStroke} from '@vueuse/core'
import {autoUpdate, computePosition, flip, offset, shift, size, type Placement} from '@floating-ui/dom'

import Modal from '@/components/misc/Modal.vue'
import {useIsMobile} from '@/composables/useIsMobile'

const props = withDefaults(defineProps<{
	open?: boolean
	// Anchors the popup to `anchor` with floating-ui (flips and shifts to stay on screen).
	placement?: Placement
	anchor?: HTMLElement | null
	sheetOnMobile?: boolean
	sheetTitle?: string
}>(), {
	open: false,
	placement: undefined,
	anchor: null,
	sheetOnMobile: false,
	sheetTitle: '',
})

const emit = defineEmits<{
	'update:open': [open: boolean]
}>()

defineSlots<{
	trigger(props: {
		isOpen: boolean,
		toggle: () => boolean,
		close: () => void,
	}) : void
	content(props: {
		isOpen: boolean,
		toggle: () => boolean,
		close: () => void
	}): void
	'header-action'(): void
}>()

// eslint-disable-next-line vue/no-setup-props-reactivity-loss
const openValue = ref(props.open)
watchEffect(() => {
	openValue.value = props.open
})

function close() {
	if (!openValue.value) {
		return
	}
	openValue.value = false
	emit('update:open', false)
}

// A light dismiss closes the popup on pointerup, so a trigger click that is still to come would
// reopen what the same interaction closed.
let closedByLightDismiss = false

function toggle() {
	if (closedByLightDismiss) {
		closedByLightDismiss = false
		return false
	}
	openValue.value = !openValue.value
	emit('update:open', openValue.value)
	return openValue.value
}

const popup = ref<HTMLElement | null>(null)

const isMobile = useIsMobile()
const asSheet = computed(() => props.sheetOnMobile && isMobile.value)

// The Popover API shipped in Safari 17 and Firefox 125. Older browsers leave the box in the normal
// flow instead of the top layer, so CSS hides it while closed and the handlers below dismiss it.
function hasPopoverApi(el: HTMLElement) {
	return typeof el.showPopover === 'function'
}

let popoverShown = false
let escapeDismissal = false

function onToggle(event: Event) {
	const newState = (event as ToggleEvent).newState
	const el = popup.value

	// A reopen can happen before the browser reports the earlier dismissal (Escape closes the popup
	// in its default action but queues the event). Do not let that stale event close the reopened
	// popup.
	if (el && hasPopoverApi(el) && newState === 'closed' && el.matches(':popover-open')) {
		popoverShown = true
		return
	}

	popoverShown = newState === 'open'

	if (newState === 'open' || !openValue.value) {
		return
	}

	// Outside click or Escape: the browser closed the popover, so mirror it into our state.
	closedByLightDismiss = true
	setTimeout(() => {
		closedByLightDismiss = false
	})
	close()
}

// An effect, not a watch on openValue: a light dismiss followed by a reopen in the same tick leaves
// openValue unchanged, and only reconciling against the popover's real state shows it again.
watchEffect(() => {
	const el = popup.value
	// No box (the mobile sheet unmounts it) or no Popover API: nothing is showing.
	if (!el || !hasPopoverApi(el)) {
		popoverShown = false
		return
	}

	if (openValue.value && !asSheet.value) {
		if (!popoverShown) {
			el.showPopover()
			popoverShown = true
		}
		return
	}

	if (popoverShown) {
		// Escape leaves the native dismissal to the browser's default action; see dismissOnEscape.
		if (escapeDismissal) {
			return
		}
		el.hidePopover()
		popoverShown = false
	}
}, {flush: 'post'})

// Stands in for the light dismiss and the Escape handling a native popover gets from the browser.
function dismissWithoutPopoverApi() {
	if (!openValue.value || asSheet.value || !popup.value || hasPopoverApi(popup.value)) {
		return
	}

	closedByLightDismiss = true
	setTimeout(() => {
		closedByLightDismiss = false
	})
	close()
}

onClickOutside(popup, dismissWithoutPopoverApi)

// Escape must close the Vue state synchronously. The browser's native popover only reports the
// dismissal through the async `toggle` event, which leaves openValue true for a frame; a quick
// reopen (Escape, then Enter) then toggles the stale value and closes instead of reopening. The
// popover itself is left for the browser to dismiss: hiding it during the keydown would let the
// same Escape reach an enclosing dialog's cancel event and close that as well.
function dismissOnEscape() {
	if (!openValue.value) {
		return
	}

	escapeDismissal = true
	// The content is about to unmount, which would drop focus to the body. Move it back to the
	// anchor, as the browser does when it dismisses the popover natively.
	if (popup.value?.contains(document.activeElement)) {
		props.anchor?.focus?.()
	}
	close()

	// The Escape default action closes the popover right after this handler; its toggle event is
	// queued later. Mirror the native state now so an immediate reopen shows the popover again
	// instead of trusting the stale value.
	popoverShown = false

	// If nothing dismissed the popover natively, close it once the default action has run.
	setTimeout(() => {
		escapeDismissal = false
		if (openValue.value || !popup.value || !hasPopoverApi(popup.value)) {
			return
		}
		popup.value.hidePopover()
	}, 0)
}

onKeyStroke('Escape', dismissOnEscape)

const floatingStyle = ref<Record<string, string>>({})
// 4rem app header ($navbar-height) plus a small margin.
const VIEWPORT_PADDING = {top: 72, right: 8, bottom: 8, left: 8}

async function updatePosition() {
	if (!props.anchor || !popup.value || !props.placement) {
		return
	}
	let availableBlockSize = 0
	const {x, y} = await computePosition(props.anchor, popup.value, {
		placement: props.placement,
		strategy: 'fixed',
		// Top padding keeps a flipped popup out from under the fixed app header. When neither side fits
		// (short window, tall popup), crossAxis shift slides it over the anchor and size() caps it to the
		// viewport. Capping to the space below the anchor instead hid the confirm button in a tiny box.
		middleware: [
			offset(4),
			flip({padding: VIEWPORT_PADDING, fallbackStrategy: 'initialPlacement'}),
			shift({padding: VIEWPORT_PADDING, crossAxis: true}),
			size({
				padding: VIEWPORT_PADDING,
				apply: ({availableHeight}) => {
					availableBlockSize = availableHeight
				},
			}),
		],
	})
	floatingStyle.value = {
		left: `${x}px`,
		top: `${y}px`,
		maxBlockSize: `${Math.max(availableBlockSize, 0)}px`,
	}
}

let stopAutoUpdate: (() => void) | null = null
watch([openValue, asSheet, () => props.anchor, popup], ([open, sheet, anchor]) => {
	stopAutoUpdate?.()
	stopAutoUpdate = null
	if (!open || sheet || !props.placement || !anchor || !popup.value) {
		floatingStyle.value = {}
		return
	}
	stopAutoUpdate = autoUpdate(anchor, popup.value, updatePosition)
}, {flush: 'post'})

onScopeDispose(() => {
	stopAutoUpdate?.()
	stopAutoUpdate = null
})
</script>

<style scoped lang="scss">
// :where() keeps the popover reset at zero specificity so consumers can still style :deep(.popup).
:where(.popup) {
	position: fixed;
	inset: unset;
	margin: 0;
	border: 0;
	padding: 0;
	background: transparent;
	color: inherit;
	overflow-y: auto;
	opacity: 0;
	// Fade in only: the closing fade would need display/overlay allow-discrete, which paints badly
	// in Chromium (see Modal.vue).
	transition: opacity $transition;

	&:popover-open {
		opacity: 1;

		@starting-style {
			opacity: 0;
		}
	}

	// Without the Popover API the box neither hides itself while closed nor paints in the top layer,
	// so do both here. 40 clears the app header's 30.
	@supports not selector(:popover-open) {
		z-index: 40;
		display: none;

		&.is-open {
			display: block;
			opacity: 1;
		}
	}
}
</style>
