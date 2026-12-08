import {computed, ref} from 'vue'

import {useAuthStore} from '@/stores/auth'
import {useUpdateFrontendSettingsMutation} from '@/client/queries/account'

export const DISPLAY_PROPERTIES = ['priority', 'dueDate', 'labels', 'assignees'] as const
export type DisplayProperty = typeof DISPLAY_PROPERTIES[number]

export interface DisplayOptions {
	hiddenProperties: string[]
	orderBy: string
}

export const DEFAULT_DISPLAY_OPTIONS: DisplayOptions = {
	hiddenProperties: [],
	orderBy: 'manual',
}

interface StoredDisplaySettings {
	project_display?: {
		hidden_properties?: readonly string[]
		order_by?: string
	}
}

export function readDisplayOptions(settings?: StoredDisplaySettings | null): DisplayOptions {
	return {
		hiddenProperties: [...(settings?.project_display?.hidden_properties ?? [])],
		orderBy: settings?.project_display?.order_by ?? DEFAULT_DISPLAY_OPTIONS.orderBy,
	}
}

/**
 * Reads and persists the per-user display preferences through the existing
 * frontend-settings endpoint, so the same account gets the same columns on
 * every device.
 */
export function useDisplayOptions() {
	const auth = useAuthStore()
	const updateSettings = useUpdateFrontendSettingsMutation()

	// Optimistic local copy: the auth store only refreshes after the request resolves.
	const local = ref<DisplayOptions | null>(null)
	const options = computed<DisplayOptions>(() => local.value ?? readDisplayOptions(auth.settings?.frontend_settings))

	async function save(next: DisplayOptions) {
		local.value = next
		const session = auth.session
		if (!session) {
			return
		}

		try {
			await updateSettings.mutateAsync({
				id: session.id,
				type: session.type,
				frontendSettings: {
					project_display: {
						hidden_properties: next.hiddenProperties,
						order_by: next.orderBy,
					},
				},
			})
		} catch {
			local.value = null
		}
	}

	function isVisible(property: DisplayProperty): boolean {
		return !options.value.hiddenProperties.includes(property)
	}

	function toggle(property: DisplayProperty) {
		const hiddenProperties = options.value.hiddenProperties.includes(property)
			? options.value.hiddenProperties.filter(item => item !== property)
			: [...options.value.hiddenProperties, property]
		return save({...options.value, hiddenProperties})
	}

	function setOrder(orderBy: string) {
		return save({...options.value, orderBy})
	}

	function setOptions(next: DisplayOptions) {
		return save(next)
	}

	return {options, isVisible, toggle, setOrder, setOptions}
}
