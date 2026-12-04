import {computed, readonly, ref, watch} from 'vue'
import {createSharedComposable, tryOnMounted, usePreferredColorScheme} from '@vueuse/core'
import type {BasicColorSchema} from '@vueuse/core'
import {useUpdateFrontendSettingsMutation} from '@/client/queries/account'
import {useAuthStore} from '@/stores/auth'

const DEFAULT_COLOR_SCHEME_SETTING: BasicColorSchema = 'light'
const THEME_PREFERENCE_STORAGE_KEY = 'vikunja-theme-preference'

const CLASS_DARK = 'dark'
const CLASS_LIGHT = 'light'

function isBasicColorSchema(value: unknown): value is BasicColorSchema {
	return value === 'light' || value === 'dark' || value === 'auto'
}

function readLocalPreference(): BasicColorSchema | null {
	try {
		const value = window.localStorage.getItem(THEME_PREFERENCE_STORAGE_KEY)
		return isBasicColorSchema(value) ? value : null
	} catch {
		return null
	}
}

function writeLocalPreference(mode: BasicColorSchema): void {
	try {
		window.localStorage.setItem(THEME_PREFERENCE_STORAGE_KEY, mode)
	} catch {
		// Ignore storage errors in restricted environments.
	}
}

// This is built upon the vueuse useDark
// Main differences:
// - usePreferredColorScheme
// - doesn't allow setting via the `isDark` ref.
// - instead the store and setColorScheme are exposed
// - value is synced via `createSharedComposable`
// https://github.com/vueuse/vueuse/blob/main/packages/core/useDark/index.ts
export const useColorScheme = createSharedComposable(() => {
	const authStore = useAuthStore()
	const updateFrontendSettings = useUpdateFrontendSettingsMutation()
	const localPreference = ref<BasicColorSchema | null>(readLocalPreference())

	const store = computed<BasicColorSchema>(() => {
		if (authStore.authUser) {
			return authStore.settings.frontend_settings.color_schema
		}
		return localPreference.value ?? authStore.settings.frontend_settings.color_schema
	})

	const preferredColorScheme = usePreferredColorScheme()

	const isDark = computed<boolean>(() => {
		if (store.value !== 'auto') {
			return store.value === 'dark'
		}

		const autoColorScheme = preferredColorScheme.value === 'no-preference'
			? DEFAULT_COLOR_SCHEME_SETTING
			: preferredColorScheme.value
		return autoColorScheme === 'dark'
	})

	function onChanged(v: boolean) {
		const el = typeof window !== 'undefined' ? window.document?.documentElement : undefined
		if (!el) return
		el.classList.toggle(CLASS_DARK, v)
		el.classList.toggle(CLASS_LIGHT, !v)
		el.style.colorScheme = v ? CLASS_DARK : CLASS_LIGHT
	}

	// Re-sync after identity switches (e.g. logout clears localStorage after setSession).
	watch(() => authStore.identityKey, () => {
		localPreference.value = readLocalPreference()
	})

	watch(isDark, onChanged, {immediate: true, flush: 'sync'})

	tryOnMounted(() => onChanged(isDark.value))

	async function setColorScheme(mode: BasicColorSchema): Promise<void> {
		if (!authStore.authUser) {
			localPreference.value = mode
			writeLocalPreference(mode)
			return
		}

		const session = authStore.session
		if (!session) {
			return
		}

		try {
			await updateFrontendSettings.mutateAsync({
				id: session.id,
				type: session.type,
				frontendSettings: {color_schema: mode},
			})
		} catch {
			return
		}
	}

	return {
		store,
		isDark: readonly(isDark),
		setColorScheme,
	}
})
