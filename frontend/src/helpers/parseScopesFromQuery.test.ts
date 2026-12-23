import {describe, it, expect} from 'vitest'
import {parseScopesFromQuery} from './parseScopesFromQuery'

describe('parseScopesFromQuery', () => {
	it('returns empty object for null input', () => {
		expect(parseScopesFromQuery(null)).toEqual({})
	})

	it('returns empty object for undefined input', () => {
		expect(parseScopesFromQuery(undefined)).toEqual({})
	})

	it('returns empty object for empty string', () => {
		expect(parseScopesFromQuery('')).toEqual({})
	})

	it('parses a single scope', () => {
		expect(parseScopesFromQuery('tickets:read')).toEqual({
			tickets: ['read'],
		})
	})

	it('parses multiple scopes in the same group', () => {
		expect(parseScopesFromQuery('tickets:read,tickets:write')).toEqual({
			tickets: ['read', 'write'],
		})
	})

	it('parses scopes across different groups', () => {
		expect(parseScopesFromQuery('tickets:read,projects:write,labels:read')).toEqual({
			tickets: ['read'],
			projects: ['write'],
			labels: ['read'],
		})
	})

	it('handles whitespace around commas', () => {
		expect(parseScopesFromQuery('tickets:read , projects:write')).toEqual({
			tickets: ['read'],
			projects: ['write'],
		})
	})

	it('handles whitespace around colons', () => {
		expect(parseScopesFromQuery('tickets : read')).toEqual({
			tickets: ['read'],
		})
	})

	it('ignores malformed entries without colons', () => {
		expect(parseScopesFromQuery('tickets:read,invalidentry,projects:write')).toEqual({
			tickets: ['read'],
			projects: ['write'],
		})
	})

	it('ignores entries with empty group', () => {
		expect(parseScopesFromQuery(':read,tickets:write')).toEqual({
			tickets: ['write'],
		})
	})

	it('ignores entries with empty permission', () => {
		expect(parseScopesFromQuery('tickets:,projects:write')).toEqual({
			projects: ['write'],
		})
	})

	it('handles trailing commas', () => {
		expect(parseScopesFromQuery('tickets:read,')).toEqual({
			tickets: ['read'],
		})
	})

	it('handles leading commas', () => {
		expect(parseScopesFromQuery(',tickets:read')).toEqual({
			tickets: ['read'],
		})
	})
})
