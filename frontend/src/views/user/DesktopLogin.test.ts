import {readFileSync} from 'node:fs'
import {resolve} from 'node:path'
import {describe, expect, it} from 'vitest'

const source = readFileSync(resolve('src/views/user/DesktopLogin.vue'), 'utf8')

describe('DesktopLogin', () => {
	it('does not point FocusProject users at upstream Vikunja cloud presets', () => {
		expect(source).not.toContain('app.vikunja.cloud')
		expect(source).not.toContain('try.vikunja.io')
		expect(source).not.toContain('Vikunja Cloud')
	})

	it('still lets users connect to their own server', () => {
		expect(source).toContain("$t('user.auth.desktopCustomServer')")
		expect(source).toContain('showCustomServerInput')
	})
})
