import type {BasicColorSchema} from '@vueuse/core'

// localStorage key holding the color scheme for logged-out pages (e.g. the
// login page) and the last-used scheme carried across logout.
export const THEME_PREFERENCE_STORAGE_KEY = 'vikunja-theme-preference'

export function isColorScheme(value: unknown): value is BasicColorSchema {
	return value === 'light' || value === 'dark' || value === 'auto'
}

export function readThemePreference(): BasicColorSchema | null {
	try {
		const value = window.localStorage.getItem(THEME_PREFERENCE_STORAGE_KEY)
		return isColorScheme(value) ? value : null
	} catch {
		return null
	}
}

export function writeThemePreference(mode: BasicColorSchema): void {
	try {
		window.localStorage.setItem(THEME_PREFERENCE_STORAGE_KEY, mode)
	} catch {
		// Ignore storage errors in restricted environments.
	}
}
