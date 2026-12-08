import {describe, expect, it, vi} from 'vitest'
import {mount} from '@vue/test-utils'
import {createI18n} from 'vue-i18n'
import {createMemoryHistory, createRouter} from 'vue-router'
import {ref} from 'vue'
import {createPinia, setActivePinia} from 'pinia'

import EditTeam from './EditTeam.vue'
import en from '@/i18n/lang/en.json'
import {PERMISSIONS} from '@/constants/permissions'

const team = vi.hoisted(() => ({value: undefined as unknown}))
const userInfo = vi.hoisted(() => ({value: {id: 1, username: 'sam'}}))

vi.mock('@/composables/useTeams', async () => {
	const {computed} = await import('vue')
	return {useTeam: () => ({data: computed(() => team.value), isFetching: computed(() => false)})}
})
vi.mock('@/composables/useTitle', () => ({useTitle: vi.fn()}))
vi.mock('@/composables/useUserSearch', () => ({
	useUserSearch: () => ({users: ref([]), isFetching: ref(false)}),
}))
vi.mock('@/stores/auth', () => ({
	useAuthStore: () => ({info: userInfo.value}),
}))
vi.mock('@/client/queries/teams', () => {
	const mutation = () => ({mutate: vi.fn(), mutateAsync: vi.fn(), isPending: {value: false}})
	return {
		useUpdateTeamMutation: mutation,
		useDeleteTeamMutation: mutation,
		useAddTeamMemberMutation: mutation,
		useRemoveTeamMemberMutation: mutation,
		useLeaveTeamMutation: mutation,
		useToggleTeamMemberAdminMutation: mutation,
	}
})

const i18n = createI18n({legacy: false, locale: 'en', messages: {en}})

async function mountTeam() {
	setActivePinia(createPinia())
	const router = createRouter({
		history: createMemoryHistory(),
		routes: [
			{path: '/teams/:id', name: 'teams.edit', component: EditTeam},
			{path: '/teams', name: 'teams.index', component: {template: '<div />'}},
			{path: '/', name: 'home', component: {template: '<div />'}},
		],
	})
	await router.push('/teams/4')
	await router.isReady()

	return mount(EditTeam, {
		global: {
			plugins: [i18n, router],
			directives: {tooltip: {}},
			stubs: {
				Card: {template: '<div><slot /><slot name="footer" /></div>'},
				EditTeamForm: {template: '<div class="team-edit-form" />'},
				Multiselect: true,
				User: {props: ['user'], template: '<span class="user">{{ user.username }}</span>'},
				XButton: {template: '<button type="button" v-bind="$attrs"><slot /></button>'},
				Icon: true,
				Modal: true,
				ProjectAccessCleanupList: true,
			},
		},
	})
}

describe('EditTeam', () => {
	it('keeps external teams read-only while still listing members', async () => {
		team.value = {
			id: 4,
			name: 'LDAP Engineering',
			external_id: 'ldap-eng',
			max_permission: PERMISSIONS.ADMIN,
			members: [{id: 2, username: 'alex', admin: true}],
		}
		const wrapper = await mountTeam()

		expect(wrapper.text()).toContain('LDAP Engineering')
		expect(wrapper.find('.team-edit-form').exists()).toBe(false)
		expect(wrapper.find('form').exists()).toBe(false)
		expect(wrapper.text()).toContain('alex')
		expect(wrapper.text()).not.toContain('Leave team')
	})

	it('shows the edit form and controls for a local team when the user is admin', async () => {
		team.value = {
			id: 4,
			name: 'Design',
			max_permission: PERMISSIONS.ADMIN,
			members: [{id: 1, username: 'sam'}],
		}
		const wrapper = await mountTeam()

		expect(wrapper.find('.team-edit-form').exists()).toBe(true)
		expect(wrapper.find('form').exists()).toBe(true)
	})
})
