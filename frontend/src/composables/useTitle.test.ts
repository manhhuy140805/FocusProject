import {effectScope} from 'vue'
import {afterEach, describe, expect, it} from 'vitest'

import {useTitle} from './useTitle'

describe('useTitle', () => {
	afterEach(() => {
		document.title = ''
	})

	it('defaults to the FocusProject product name', () => {
		const scope = effectScope()
		scope.run(() => useTitle(() => ''))

		expect(document.title).toBe('FocusProject')
		scope.stop()
	})

	it('appends the FocusProject product name to page titles', () => {
		const scope = effectScope()
		scope.run(() => useTitle(() => 'Projects'))

		expect(document.title).toBe('Projects | FocusProject')
		scope.stop()
	})
})
