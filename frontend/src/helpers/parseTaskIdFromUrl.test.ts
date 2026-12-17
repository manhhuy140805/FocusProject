import {describe, it, expect, beforeEach, afterEach, vi} from 'vitest'
import {createPinia, setActivePinia} from 'pinia'
import {useConfigStore} from '@/stores/config'
import {parseTaskAddressFromUrl} from './parseTaskIdFromUrl'

describe('parseTaskAddressFromUrl', () => {
	beforeEach(() => {
		setActivePinia(createPinia())
	})

	afterEach(() => {
		vi.unstubAllEnvs()
	})

	it('parses an absolute same-origin task url', () => {
		expect(parseTaskAddressFromUrl('http://localhost:3000/tasks/123')).toEqual({kind: 'id', id: 123})
	})

	it('parses a relative task url', () => {
		expect(parseTaskAddressFromUrl('/tasks/123')).toEqual({kind: 'id', id: 123})
	})

	it('parses the canonical ticket code form', () => {
		expect(parseTaskAddressFromUrl('/tasks/PROJ-97')).toEqual({kind: 'code', projectKey: 'PROJ', index: 97})
		expect(parseTaskAddressFromUrl('http://localhost:3000/tasks/3-97')).toEqual({kind: 'code', projectKey: '3', index: 97})
		expect(parseTaskAddressFromUrl('/tasks/WEB-APP-97')).toEqual({kind: 'code', projectKey: 'WEB-APP', index: 97})
	})

	it('parses the retired two-segment ticket address', () => {
		expect(parseTaskAddressFromUrl('/tasks/3/97')).toEqual({kind: 'code', projectKey: '3', index: 97})
		expect(parseTaskAddressFromUrl('/tasks/PROJ/97')).toEqual({kind: 'code', projectKey: 'PROJ', index: 97})
	})

	it('ignores query string and hash after the address', () => {
		expect(parseTaskAddressFromUrl('http://localhost:3000/tasks/42?foo=bar')).toEqual({kind: 'id', id: 42})
		expect(parseTaskAddressFromUrl('http://localhost:3000/tasks/42#comment-1')).toEqual({kind: 'id', id: 42})
		expect(parseTaskAddressFromUrl('/tasks/PROJ-42#comment-1')).toEqual({kind: 'code', projectKey: 'PROJ', index: 42})
	})

	it('rejects other origins', () => {
		expect(parseTaskAddressFromUrl('https://other.example.com/tasks/123')).toBeNull()
		expect(parseTaskAddressFromUrl('http://localhost:4000/tasks/123')).toBeNull()
	})

	it('rejects non-task routes and malformed addresses', () => {
		expect(parseTaskAddressFromUrl('/tasks/abc')).toBeNull()
		expect(parseTaskAddressFromUrl('/tasks/12abc')).toBeNull()
		expect(parseTaskAddressFromUrl('/tasks/12/edit')).toBeNull()
		expect(parseTaskAddressFromUrl('/tasks/')).toBeNull()
		expect(parseTaskAddressFromUrl('/tasks/0')).toBeNull()
		expect(parseTaskAddressFromUrl('/tasks/PROJ-0')).toBeNull()
		expect(parseTaskAddressFromUrl('/tasks/-5')).toBeNull()
		expect(parseTaskAddressFromUrl('/projects/5')).toBeNull()
		expect(parseTaskAddressFromUrl('/tasks/by/upcoming')).toBeNull()
		expect(parseTaskAddressFromUrl('not a url')).toBeNull()
		expect(parseTaskAddressFromUrl('')).toBeNull()
	})

	it('respects a non-root base path', () => {
		vi.stubEnv('BASE_URL', '/vikunja/')
		expect(parseTaskAddressFromUrl('http://localhost:3000/vikunja/tasks/7')).toEqual({kind: 'id', id: 7})
		expect(parseTaskAddressFromUrl('/vikunja/tasks/PROJ-7')).toEqual({kind: 'code', projectKey: 'PROJ', index: 7})
		expect(parseTaskAddressFromUrl('http://localhost:3000/tasks/7')).toBeNull()
	})

	it('accepts urls from the configured frontend url', () => {
		useConfigStore().frontend_url = 'https://vikunja.example.com/'

		expect(parseTaskAddressFromUrl('https://vikunja.example.com/tasks/9')).toEqual({kind: 'id', id: 9})
		expect(parseTaskAddressFromUrl('http://localhost:3000/tasks/9')).toEqual({kind: 'id', id: 9})
		expect(parseTaskAddressFromUrl('https://other.example.com/tasks/9')).toBeNull()
		expect(parseTaskAddressFromUrl('https://vikunja.example.com.evil.com/tasks/9')).toBeNull()
		expect(parseTaskAddressFromUrl('https://evil.vikunja.example.com/tasks/9')).toBeNull()
	})

	it('respects a path in the configured frontend url', () => {
		useConfigStore().frontend_url = 'https://example.com/vikunja/'

		expect(parseTaskAddressFromUrl('https://example.com/vikunja/tasks/9')).toEqual({kind: 'id', id: 9})
		expect(parseTaskAddressFromUrl('https://example.com/tasks/9')).toBeNull()
	})

	it('only accepts the current origin when no frontend url is configured', () => {
		expect(parseTaskAddressFromUrl('http://localhost:3000/tasks/9')).toEqual({kind: 'id', id: 9})
		expect(parseTaskAddressFromUrl('https://vikunja.example.com/tasks/9')).toBeNull()
	})

	it('falls back to the current origin when the configured frontend url is malformed', () => {
		useConfigStore().frontend_url = 'not a url'

		expect(parseTaskAddressFromUrl('http://localhost:3000/tasks/9')).toEqual({kind: 'id', id: 9})
		expect(parseTaskAddressFromUrl('https://vikunja.example.com/tasks/9')).toBeNull()
	})
})
