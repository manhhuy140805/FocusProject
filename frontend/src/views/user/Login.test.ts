import {QueryClient, VueQueryPlugin} from '@tanstack/vue-query'
import {afterEach, beforeEach, describe, expect, it, vi} from 'vitest'
import {mount, flushPromises} from '@vue/test-utils'
import {createI18n} from 'vue-i18n'
import {nextTick, reactive} from 'vue'

import Login from './Login.vue'
import en from '@/i18n/lang/en.json'

const {authState, configStore, router, redirectIfSaved, route} = vi.hoisted(() => ({
	authState: {
		isLoading: false,
		needsTotpPasscode: false,
		authenticated: false,
		authUser: null,
		settings: {frontend_settings: {color_schema: 'light'}},
		verifyEmail: vi.fn(),
		login: vi.fn(),
		setNeedsTotpPasscode: vi.fn(),
	},
	configStore: {
		auth: {
			local: {enabled: true, registration_enabled: true},
			ldap: {enabled: false},
			openid_connect: {enabled: false, providers: []},
		},
	},
	router: {push: vi.fn()},
	redirectIfSaved: vi.fn(),
	route: {hash: ''},
}))

vi.mock('@/stores/auth', async () => {
	const {reactive} = await import('vue')
	return {
		useAuthStore: () => reactive(authState),
		JUST_LOGGED_OUT_KEY: 'justLoggedOut',
	}
})

vi.mock('@/stores/config', () => ({
	useConfigStore: () => configStore,
}))

import {useAuthStore} from '@/stores/auth'

const authStore = useAuthStore() as unknown as {
	isLoading: boolean,
	needsTotpPasscode: boolean,
	authenticated: boolean,
	verifyEmail: ReturnType<typeof vi.fn>,
	login: ReturnType<typeof vi.fn>,
	setNeedsTotpPasscode: ReturnType<typeof vi.fn>,
}

vi.mock('vue-router', () => ({
	useRoute: () => route,
	useRouter: () => router,
}))

vi.mock('@/composables/useRedirectToLastVisited', () => ({
	useRedirectToLastVisited: () => ({redirectIfSaved}),
}))

vi.mock('@/helpers/redirectToProvider', () => ({
	getAutoRedirectProvider: () => null,
	redirectToProvider: vi.fn(),
}))

vi.mock('@/helpers/desktopAuth', () => ({
	isDesktopApp: () => false,
}))

vi.mock('@/message', () => ({
	getErrorText: (error: Error) => error.message,
}))

const i18n = createI18n({legacy: false, locale: 'en', messages: {en}})

const XButtonStub = {
	props: ['loading'],
	template: '<button class="button" :class="{\'is-loading\': loading}"><slot /></button>',
}

function mountLogin() {
	return mount(Login, {
		global: {
			plugins: [i18n, [VueQueryPlugin, {queryClient: new QueryClient({defaultOptions: {queries: {retry: false}}})}]],
			stubs: {
				DesktopLogin: true,
				XButton: XButtonStub,
				RouterLink: {props: ['to'], template: '<a class="router-link"><slot /></a>'},
			},
			components: {
				// Registered globally in main.ts; provide a minimal stub for the theme toggle.
				Icon: {template: '<i />'},
			},
			directives: {focus: {}, tooltip: {}},
		},
	})
}

async function fillCredentials(wrapper: ReturnType<typeof mountLogin>) {
	await wrapper.find('#username').setValue('test')
	await wrapper.find('#password').setValue('secret-password')
}

describe('Login', () => {
	beforeEach(() => {
		authStore.isLoading = false
		authStore.needsTotpPasscode = false
		authStore.authenticated = false
		authStore.verifyEmail.mockReset().mockResolvedValue(false)
		authStore.login.mockReset().mockResolvedValue(undefined)
		authStore.setNeedsTotpPasscode.mockReset()
		redirectIfSaved.mockReset()
		router.push.mockReset()
	})

	afterEach(() => {
		vi.clearAllMocks()
	})

	it('never offers public registration, even when the server enables it', () => {
		expect(configStore.auth.local.registration_enabled).toBe(true)

		const wrapper = mountLogin()

		expect(wrapper.text()).not.toContain('Create account')
		expect(wrapper.html()).not.toContain('user.register')
	})

	it('does not render the forgot-password link', () => {
		const wrapper = mountLogin()

		// The link was intentionally removed from the redesigned login form.
		expect(wrapper.text()).not.toContain('Forgot your password?')
	})

	it('keeps the local login form and submits the credentials', async () => {
		const wrapper = mountLogin()
		await fillCredentials(wrapper)
		await wrapper.find('form#loginform').trigger('submit')
		await flushPromises()

		expect(authStore.login).toHaveBeenCalledWith({
			username: 'test',
			password: 'secret-password',
			longToken: false,
		})
		expect(redirectIfSaved).toHaveBeenCalledOnce()
	})

	it('shows the error banner when the credentials are rejected', async () => {
		authStore.login.mockRejectedValue(new Error('Wrong username or password.'))
		const wrapper = mountLogin()
		await fillCredentials(wrapper)
		await wrapper.find('form#loginform').trigger('submit')
		await flushPromises()

		expect(wrapper.find('.message.danger').text()).toContain('Wrong username or password.')
	})

	it('shows the TOTP field only when the server asks for a passcode', async () => {
		const wrapper = mountLogin()
		expect(wrapper.find('#totpPasscode').exists()).toBe(false)

		authStore.needsTotpPasscode = true
		await nextTick()

		expect(wrapper.find('#totpPasscode').exists()).toBe(true)
	})

	it('reflects the loading state on the submit button', async () => {
		authStore.isLoading = true
		const wrapper = mountLogin()
		await nextTick()

		expect(wrapper.find('.button.is-loading').exists()).toBe(true)
	})
})
