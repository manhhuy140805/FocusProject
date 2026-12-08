import {describe, expect, it, vi, beforeEach} from 'vitest'
import {ref, computed} from 'vue'

const state = vi.hoisted(() => ({
	settings: {
		frontend_settings: {},
	},
	session: {id: 7, type: 'user'} as {id: number, type: string} | null,
}))

const mutateAsync = vi.hoisted(() => vi.fn())

vi.mock('@/stores/auth', () => ({
	useAuthStore: () => ({
		settings: state.settings,
		get session() {
			return state.session
		},
	}),
}))
vi.mock('@/client/queries/account', () => ({
	useUpdateFrontendSettingsMutation: () => ({mutateAsync}),
}))

import {useDisplayOptions, readDisplayOptions} from './useDisplayOptions'

describe('useDisplayOptions', () => {
	beforeEach(() => {
		state.settings.frontend_settings = {}
		state.session = {id: 7, type: 'user'}
		mutateAsync.mockReset().mockResolvedValue(undefined)
	})

	it('falls back to the defaults when nothing was saved yet', () => {
		expect(readDisplayOptions(state.settings.frontend_settings)).toEqual({
			hiddenProperties: [],
			orderBy: 'manual',
		})
	})

	it('reads the persisted display settings', () => {
		state.settings.frontend_settings = {
			project_display: {hidden_properties: ['labels'], order_by: 'created:desc'},
		}
		expect(useDisplayOptions().options.value).toEqual({
			hiddenProperties: ['labels'],
			orderBy: 'created:desc',
		})
	})

	it('persists toggled properties per user', async () => {
		const {options, toggle} = useDisplayOptions()

		await toggle('priority')

		expect(options.value.hiddenProperties).toEqual(['priority'])
		expect(mutateAsync).toHaveBeenCalledWith({
			id: 7,
			type: 'user',
			frontendSettings: {
				project_display: {hidden_properties: ['priority'], order_by: 'manual'},
			},
		})
	})

	it('persists the order by selection per user', async () => {
		const {options, setOrder} = useDisplayOptions()

		await setOrder('due_date:asc')

		expect(options.value.orderBy).toBe('due_date:asc')
		expect(mutateAsync).toHaveBeenCalledWith({
			id: 7,
			type: 'user',
			frontendSettings: {
				project_display: {hidden_properties: [], order_by: 'due_date:asc'},
			},
		})
	})

	it('does not call the api when logged out', async () => {
		state.session = null
		const {options, toggle} = useDisplayOptions()

		await toggle('labels')

		expect(options.value.hiddenProperties).toEqual(['labels'])
		expect(mutateAsync).not.toHaveBeenCalled()
	})
})
