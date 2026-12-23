import {ref, onMounted, onBeforeUnmount} from 'vue'
import {eventToShortcutString} from '@/helpers/shortcut'
import {SHORTCUTS} from '@/constants/shortcuts'

import {getTicketIdentifier} from '@/helpers/ticket'
import type {Ticket as ITicket} from '@/client/generated'

interface UseTicketDetailShortcutsOptions {
	ticket: () => ITicket
	ticketTitle: () => string
	onSave: () => void
	onToggleDone: () => void
	onDoneAndBack: () => void
}

async function copySavely(value: string) {

	try {
		await navigator.clipboard.writeText(value)
	} catch(e) {
		console.error('could not write to clipboard', e)
	}
}

export function useTicketDetailShortcuts({
	ticket,
	ticketTitle,
	onSave,
	onToggleDone,
	onDoneAndBack,
}: UseTicketDetailShortcutsOptions) {
	const dotKeyPressedTimes = ref(0)
	const dotKeyCopyValue = ref('')
	let dotKeyPressedTimeout: ReturnType<typeof setTimeout> | null = null

	function resetDotKeyPressed() {
		dotKeyPressedTimes.value = 0
		dotKeyCopyValue.value = ''
		if (dotKeyPressedTimeout !== null) {
			clearTimeout(dotKeyPressedTimeout)
			dotKeyPressedTimeout = null
		}
	}

	// See https://github.com/github/hotkey/discussions/85#discussioncomment-5214660
	async function handleTicketHotkey(event: KeyboardEvent) {
		const shortcutString = eventToShortcutString(event)
		if (!shortcutString) return

		if (shortcutString === 'Control+KeyS' || shortcutString === 'Meta+KeyS') {
			event.preventDefault()
			onSave()
			return
		}

		const target = event.target as HTMLElement

		if (
			target.tagName.toLowerCase() === 'input' ||
			target.tagName.toLowerCase() === 'textarea' ||
			target.contentEditable === 'true'
		) {
			return
		}

		if (shortcutString === SHORTCUTS.ticketDetail.done) {
			event.preventDefault()
			onToggleDone()
			return
		}

		if (shortcutString === SHORTCUTS.ticketDetail.doneAndBack) {
			event.preventDefault()
			onDoneAndBack()
			return
		}

		if (shortcutString === 'Control+Period') {
			await copySavely(window.location.href)
			return
		}

		if (shortcutString === 'Period') {
			dotKeyPressedTimes.value++
			if (dotKeyPressedTimeout !== null) {
				clearTimeout(dotKeyPressedTimeout)
			}
			dotKeyPressedTimeout = setTimeout(async () => {
				await copySavely(dotKeyCopyValue.value)
				resetDotKeyPressed()
			}, 300)

			switch (dotKeyPressedTimes.value) {
				case 1:
					dotKeyCopyValue.value = getTicketIdentifier(ticket())
					break
				case 2:
					dotKeyCopyValue.value += ' - ' + ticketTitle()
					break
				case 3:
					dotKeyCopyValue.value += ' - ' + window.location.href
					break
				default:
					resetDotKeyPressed()
			}
		}
	}

	onMounted(() => {
		document.addEventListener('keydown', handleTicketHotkey)
	})

	onBeforeUnmount(() => {
		document.removeEventListener('keydown', handleTicketHotkey)
		resetDotKeyPressed()
	})
}
