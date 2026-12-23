import {describe, it, expect, beforeEach, afterEach, vi} from 'vitest'
import {createPinia, setActivePinia} from 'pinia'
import {useConfigStore} from '@/stores/config'
import {parseTicketAddressFromUrl} from './parseTicketIdFromUrl'

describe('parseTicketAddressFromUrl', () => {
	beforeEach(() => {
		setActivePinia(createPinia())
	})

	afterEach(() => {
		vi.unstubAllEnvs()
	})

	it('parses the canonical project ticket address', () => {
		expect(parseTicketAddressFromUrl('/projects/3/tickets/97')).toEqual({kind: 'project', projectKey: '3', index: 97})
		expect(parseTicketAddressFromUrl('http://localhost:3000/projects/3/tickets/97?foo=bar#c')).toEqual({kind: 'project', projectKey: '3', index: 97})
		expect(parseTicketAddressFromUrl('/projects/3/tickets/0')).toBeNull()
		expect(parseTicketAddressFromUrl('/projects/3/tickets/abc')).toBeNull()
		expect(parseTicketAddressFromUrl('/projects/PROJ/tickets/97')).toBeNull()
		expect(parseTicketAddressFromUrl('/projects/3/tickets/97/edit')).toBeNull()
	})

	it('parses an absolute same-origin ticket url', () => {
		expect(parseTicketAddressFromUrl('http://localhost:3000/tickets/123')).toEqual({kind: 'id', id: 123})
	})

	it('parses a relative ticket url', () => {
		expect(parseTicketAddressFromUrl('/tickets/123')).toEqual({kind: 'id', id: 123})
	})

	it('parses the canonical ticket code form', () => {
		expect(parseTicketAddressFromUrl('/tickets/PROJ-97')).toEqual({kind: 'code', projectKey: 'PROJ', index: 97})
		expect(parseTicketAddressFromUrl('http://localhost:3000/tickets/3-97')).toEqual({kind: 'code', projectKey: '3', index: 97})
		expect(parseTicketAddressFromUrl('/tickets/WEB-APP-97')).toEqual({kind: 'code', projectKey: 'WEB-APP', index: 97})
	})

	it('parses the retired two-segment ticket address', () => {
		expect(parseTicketAddressFromUrl('/tickets/3/97')).toEqual({kind: 'code', projectKey: '3', index: 97})
		expect(parseTicketAddressFromUrl('/tickets/PROJ/97')).toEqual({kind: 'code', projectKey: 'PROJ', index: 97})
	})

	it('ignores query string and hash after the address', () => {
		expect(parseTicketAddressFromUrl('http://localhost:3000/tickets/42?foo=bar')).toEqual({kind: 'id', id: 42})
		expect(parseTicketAddressFromUrl('http://localhost:3000/tickets/42#comment-1')).toEqual({kind: 'id', id: 42})
		expect(parseTicketAddressFromUrl('/tickets/PROJ-42#comment-1')).toEqual({kind: 'code', projectKey: 'PROJ', index: 42})
	})

	it('rejects other origins', () => {
		expect(parseTicketAddressFromUrl('https://other.example.com/tickets/123')).toBeNull()
		expect(parseTicketAddressFromUrl('http://localhost:4000/tickets/123')).toBeNull()
	})

	it('rejects non-ticket routes and malformed addresses', () => {
		expect(parseTicketAddressFromUrl('/tickets/abc')).toBeNull()
		expect(parseTicketAddressFromUrl('/tickets/12abc')).toBeNull()
		expect(parseTicketAddressFromUrl('/tickets/12/edit')).toBeNull()
		expect(parseTicketAddressFromUrl('/tickets/')).toBeNull()
		expect(parseTicketAddressFromUrl('/tickets/0')).toBeNull()
		expect(parseTicketAddressFromUrl('/tickets/PROJ-0')).toBeNull()
		expect(parseTicketAddressFromUrl('/tickets/-5')).toBeNull()
		expect(parseTicketAddressFromUrl('/projects/5')).toBeNull()
		expect(parseTicketAddressFromUrl('/tickets/by/upcoming')).toBeNull()
		expect(parseTicketAddressFromUrl('not a url')).toBeNull()
		expect(parseTicketAddressFromUrl('')).toBeNull()
	})

	it('respects a non-root base path', () => {
		vi.stubEnv('BASE_URL', '/vikunja/')
		expect(parseTicketAddressFromUrl('http://localhost:3000/vikunja/tickets/7')).toEqual({kind: 'id', id: 7})
		expect(parseTicketAddressFromUrl('/vikunja/tickets/PROJ-7')).toEqual({kind: 'code', projectKey: 'PROJ', index: 7})
		expect(parseTicketAddressFromUrl('/vikunja/projects/3/tickets/7')).toEqual({kind: 'project', projectKey: '3', index: 7})
		expect(parseTicketAddressFromUrl('http://localhost:3000/tickets/7')).toBeNull()
	})

	it('accepts urls from the configured frontend url', () => {
		useConfigStore().frontend_url = 'https://vikunja.example.com/'

		expect(parseTicketAddressFromUrl('https://vikunja.example.com/tickets/9')).toEqual({kind: 'id', id: 9})
		expect(parseTicketAddressFromUrl('http://localhost:3000/tickets/9')).toEqual({kind: 'id', id: 9})
		expect(parseTicketAddressFromUrl('https://other.example.com/tickets/9')).toBeNull()
		expect(parseTicketAddressFromUrl('https://vikunja.example.com.evil.com/tickets/9')).toBeNull()
		expect(parseTicketAddressFromUrl('https://evil.vikunja.example.com/tickets/9')).toBeNull()
	})

	it('respects a path in the configured frontend url', () => {
		useConfigStore().frontend_url = 'https://example.com/vikunja/'

		expect(parseTicketAddressFromUrl('https://example.com/vikunja/tickets/9')).toEqual({kind: 'id', id: 9})
		expect(parseTicketAddressFromUrl('https://example.com/tickets/9')).toBeNull()
	})

	it('only accepts the current origin when no frontend url is configured', () => {
		expect(parseTicketAddressFromUrl('http://localhost:3000/tickets/9')).toEqual({kind: 'id', id: 9})
		expect(parseTicketAddressFromUrl('https://vikunja.example.com/tickets/9')).toBeNull()
	})

	it('falls back to the current origin when the configured frontend url is malformed', () => {
		useConfigStore().frontend_url = 'not a url'

		expect(parseTicketAddressFromUrl('http://localhost:3000/tickets/9')).toEqual({kind: 'id', id: 9})
		expect(parseTicketAddressFromUrl('https://vikunja.example.com/tickets/9')).toBeNull()
	})
})
