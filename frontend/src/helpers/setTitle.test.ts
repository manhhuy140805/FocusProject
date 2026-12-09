import {afterEach, describe, expect, it} from 'vitest'

import {setTitle} from './setTitle'

describe('setTitle', () => {
	afterEach(() => {
		document.title = ''
	})

	it('defaults to the FocusProject product name', () => {
		setTitle(undefined)
		expect(document.title).toBe('FocusProject')

		setTitle('')
		expect(document.title).toBe('FocusProject')
	})

	it('appends the FocusProject product name to page titles', () => {
		setTitle('Upcoming')
		expect(document.title).toBe('Upcoming | FocusProject')
	})
})
