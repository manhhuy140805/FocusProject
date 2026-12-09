import {readFileSync} from 'node:fs'
import {resolve} from 'node:path'
import {describe, expect, it} from 'vitest'

const html = readFileSync(resolve('index.html'), 'utf8')

describe('index.html metadata', () => {
	it('uses the FocusProject document title and description', () => {
		expect(html).toContain('<title>FocusProject</title>')
		expect(html).toContain('content="FocusProject - Plan. Organize. Get Things Done."')
		expect(html).not.toMatch(/Vikunja/i)
	})

	it('uses the FocusProject brand theme color', () => {
		expect(html).toContain('<meta name="theme-color" content="#5B3DF5"/>')
	})

	it('names FocusProject in the no-JavaScript notice', () => {
		expect(html).toContain("We're sorry but FocusProject doesn't work properly without JavaScript enabled.")
	})
})
