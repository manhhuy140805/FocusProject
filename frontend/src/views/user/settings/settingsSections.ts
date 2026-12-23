export const SETTINGS_SECTIONS = [
	'personal',
	'tickets',
	'localization',
	'appearance',
	'desktop',
	'privacy',
] as const

export type SettingsSection = typeof SETTINGS_SECTIONS[number]
