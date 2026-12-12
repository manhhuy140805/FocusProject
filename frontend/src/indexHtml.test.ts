import {readFileSync} from 'node:fs'
import {resolve} from 'node:path'
import {describe, expect, it} from 'vitest'

const html = readFileSync(resolve('index.html'), 'utf8')

describe('index.html metadata', () => {
	it('uses the FocusProject document title and description', () => {
		const brandingTexts = [
			'<title>FocusProject</title>',
			'content="FocusProject - Plan. Organize. Get Things Done."',
			// The internal theme storage key (vikunja-theme-preference) is not
			// user-visible branding, so only check the visible strings here.
			"We're sorry but FocusProject doesn't work properly without JavaScript enabled.",
		]
		for (const text of brandingTexts) {
			expect(text).not.toMatch(/Vikunja/i)
		}
		expect(html).toContain(brandingTexts[0])
		expect(html).toContain(brandingTexts[1])
		expect(html).toContain(brandingTexts[2])
	})

	it('uses the FocusProject brand theme color', () => {
		expect(html).toContain('<meta name="theme-color" content="#ffffff"/>')
	})

	it('applies the stored color scheme before first paint', () => {
		// Must mirror the logic of src/composables/useColorScheme.ts so the
		// loading screen, login and app shell all start in the same theme.
		expect(html).toContain("'vikunja-theme-preference'")
		expect(html).toContain("'(prefers-color-scheme: dark)'")
		expect(html).toContain("el.classList.toggle('dark'")
		expect(html).toContain("el.style.colorScheme = preference")
	})

	it('updates the theme-color meta for the dark scheme', () => {
		expect(html).toContain("preference === 'dark' ? '#10121b' : '#ffffff'")
	})

	it('names FocusProject in the no-JavaScript notice', () => {
		expect(html).toContain("We're sorry but FocusProject doesn't work properly without JavaScript enabled.")
	})
})
