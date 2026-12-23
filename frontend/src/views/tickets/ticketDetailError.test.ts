import {describe, expect, it} from 'vitest'

import {ApiError} from '@/client/problem'
import {ticketLoadErrorAction} from './ticketDetailError'

describe('ticketLoadErrorAction', () => {
	it('ignores the request context fence abort', () => {
		const abort = new DOMException('Client request context changed', 'AbortError')
		expect(ticketLoadErrorAction(abort)).toEqual({action: 'ignore'})
	})

	it('keeps trashed tickets in place with their trash details', () => {
		const inTrash = {
			id: 1,
			project_id: 1,
			deleted_at: '2026-01-01T00:00:00Z',
			can_restore: true,
		}
		expect(ticketLoadErrorAction(new ApiError({
			status: 404,
			code: 4040,
			detail: 'in trash',
			details: inTrash,
		}))).toEqual({
			action: 'inTrash',
			inTrash,
		})
	})

	it('keeps tickets in trashed projects in place with the project trash details', () => {
		const inTrash = {
			id: 3,
			deleted_at: '2026-01-01T00:00:00Z',
			can_restore: true,
			trashed_root_id: 2,
			can_restore_root: false,
		}
		expect(ticketLoadErrorAction(new ApiError({
			status: 404,
			code: 3018,
			detail: 'project in trash',
			details: inTrash,
		}))).toEqual({
			action: 'projectInTrash',
			inTrash,
		})
	})

	it('sends 403 and 404 to not found', () => {
		expect(ticketLoadErrorAction({status: 403})).toEqual({action: 'notFound'})
		expect(ticketLoadErrorAction({status: 404})).toEqual({action: 'notFound'})
	})

	it('reports everything else', () => {
		expect(ticketLoadErrorAction({status: 500})).toEqual({action: 'report'})
		expect(ticketLoadErrorAction(new Error('boom'))).toEqual({action: 'report'})
	})
})
