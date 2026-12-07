import {VueQueryPlugin} from '@tanstack/vue-query'
import {queryClient} from '@/client/queryClient'
import {accountKeys} from '@/client/queries/account'
import {describe, it, expect, beforeEach, afterEach, vi} from 'vitest'
import {mount, flushPromises, type VueWrapper} from '@vue/test-utils'
import {setActivePinia, createPinia} from 'pinia'
import {createI18n} from 'vue-i18n'
import {createRouter, createMemoryHistory} from 'vue-router'
import Appearance from './Appearance.vue'
import {AUTH_TYPES} from '@/constants/auth'
import {removeToken, saveToken} from '@/helpers/auth'
import testid from '@/directives/testid'
import {useAuthStore} from '@/stores/auth'
import en from '@/i18n/lang/en.json'

const sdk = vi.hoisted(() => ({
	userTimezones: vi.fn(async () => ({data: []})),
	patchUserSettingsRead: vi.fn(),
	userShow: vi.fn(),
	userGetAvatarProvider: vi.fn(),
}))

vi.mock('@/client/generated', () => sdk)

vi.mock('@/message', () => ({
	success: vi.fn(),
	error: vi.fn(),
}))

const i18n = createI18n({legacy: false, locale: 'en', messages: {en}})

let wrapper: VueWrapper | undefined
let errors: unknown[] = []

async function mountComponent() {
	const router = createRouter({
		history: createMemoryHistory(),
		routes: [{path: '/user/settings/appearance', name: 'user.settings.appearance', component: Appearance}],
	})
	await router.push('/user/settings/appearance')
	await router.isReady()

	return mount(Appearance, {
		global: {
			plugins: [i18n, router, [VueQueryPlugin, {queryClient}]],
			directives: {cy: testid, focus: () => {}},
			stubs: {
				Card: {template: '<div><slot /></div>'},
				ProjectSearch: true,
				Multiselect: true,
				FormCheckbox: true,
				ShortcutRecorder: true,
				Reminders: true,
				CustomTransition: {template: '<div><slot /></div>'},
				XButton: {template: '<button @click="$emit(\'click\', $event)"><slot /></button>', emits: ['click']},
			},
			config: {
				errorHandler(err) {
					errors.push(err)
				},
			},
		},
	})
}

describe('Appearance user settings', () => {
	beforeEach(() => {
		vi.clearAllMocks()
		queryClient.clear()
		setActivePinia(createPinia())
		removeToken()
		errors = []
	})

	afterEach(() => {
		wrapper?.unmount()
		wrapper = undefined
	})

	it('renders without a logged in user', async () => {
		useAuthStore().setSession(null)

		wrapper = await mountComponent()
		await flushPromises()

		expect(errors).toEqual([])
	})

	it('renders the localization and appearance fields but no profile fields', async () => {
		seedAccount()
		wrapper = await mountComponent()
		await flushPromises()

		expect(errors).toEqual([])
		expect(wrapper.find('select[data-cy=weekStartSelect]').exists()).toBe(true)
		expect(wrapper.find('input[placeholder="The new name"]').exists()).toBe(false)
	})

	it('saves only the settings changed on this page', async () => {
		seedAccount()
		sdk.patchUserSettingsRead.mockResolvedValue({
			data: {},
			response: {status: 200},
		})
		wrapper = await mountComponent()
		await flushPromises()

		await wrapper.find('select[data-cy=weekStartSelect]').setValue('1')
		await wrapper.find('.sticky-save button').trigger('click')
		await flushPromises()

		expect(sdk.patchUserSettingsRead).toHaveBeenCalledOnce()
		expect(sdk.patchUserSettingsRead.mock.calls[0][0].body).toStrictEqual({week_start: 1})
		expect(errors).toEqual([])
	})
})

function seedAccount() {
	saveToken(`header.${btoa(JSON.stringify({id: 1, type: AUTH_TYPES.USER}))}.signature`, false)
	useAuthStore().setSession({
		id: 1,
		type: AUTH_TYPES.USER,
		exp: 0,
	})
	queryClient.setQueryData(accountKeys.user(1), {
		id: 1,
		username: 'user1',
		name: 'Old User',
		email: 'old@example.com',
		is_local_user: true,
		settings: {
			name: 'Old User',
			week_start: 0,
			frontend_settings: {sidebar_width: 376},
		},
	})
	sdk.userShow.mockResolvedValue({
		data: {
			id: 1,
			username: 'user1',
			name: 'Old User',
			email: 'old@example.com',
			is_local_user: true,
			settings: {name: 'Old User', week_start: 0},
		},
	})
}
