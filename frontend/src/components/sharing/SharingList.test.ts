import {describe, expect, it, vi} from 'vitest'
import {mount} from '@vue/test-utils'
import {createI18n} from 'vue-i18n'

import SharingList from './SharingList.vue'
import en from '@/i18n/lang/en.json'
import {PERMISSIONS} from '@/constants/permissions'

const i18n = createI18n({legacy: false, locale: 'en', messages: {en}})

const SlotStub = {template: '<div><slot /></div>'}
const ButtonStub = {
	props: ['ariaDisabled', 'disabled'],
	emits: ['click'],
	template: '<button type="button" v-bind="$attrs" :disabled="disabled || ariaDisabled"><slot /></button>',
}

const Sdk = {
	props: ['modelValue'],
	emits: ['update:modelValue', 'search'],
	template: '<div class="multiselect" />',
}

function makeShares() {
	return [
		{id: 1, username: 'sam', name: 'Sam Smith', email: 'sam@example.com', permission: PERMISSIONS.READ, created: '2026-01-02T00:00:00Z'},
		{id: 2, username: 'alex', name: 'Alex Doe', email: 'alex@example.com', permission: PERMISSIONS.ADMIN, created: '2026-01-03T00:00:00Z'},
	]
}

function mountList(overrides: Record<string, unknown> = {}) {
	return mount(SharingList, {
		props: {
			projectId: 7,
			search: '',
			userIsAdmin: true,
			shares: makeShares(),
			candidates: [],
			searchLoading: false,
			searchLabel: 'username',
			isMutating: false,
			typeName: 'user',
			typeNames: 'users',
			columns: ['Name', 'Username', 'Email'],
			shareName: (share: {id?: number, username?: string}) => share.username ?? '',
			add: vi.fn(),
			updatePermission: vi.fn(),
			remove: vi.fn(),
			...overrides,
		},
		slots: {
			share: '<td>{{ params.share.name }}</td><td>{{ params.share.username }}</td><td>{{ params.share.email }}</td>',
		},
		global: {
			plugins: [i18n],
			stubs: {
				Multiselect: Sdk,
				XButton: ButtonStub,
				TimeDisplay: {props: ['date'], template: '<time>{{ date }}</time>'},
				Icon: true,
				Modal: SlotStub,
				Nothing: SlotStub,
				ProjectAccessCleanupList: true,
			},
			directives: {tooltip: {}},
		},
	})
}

describe('SharingList', () => {
	it('renders the member table with columns, role selector and joined date', () => {
		const wrapper = mountList()

		expect(wrapper.findAll('thead th').map(th => th.text())).toEqual([
			'Name',
			'Username',
			'Email',
			'Role',
			'Joined',
			'Actions',
		])
		expect(wrapper.findAll('tbody tr')).toHaveLength(2)
		expect(wrapper.text()).toContain('Sam Smith')
		expect(wrapper.text()).toContain('sam@example.com')
		expect(wrapper.findAll('tbody tr time')).toHaveLength(2)

		const selects = wrapper.findAll('select')
		expect(selects).toHaveLength(2)
		expect((selects[0].element as HTMLSelectElement).value).toBe(String(PERMISSIONS.READ))
		expect((selects[1].element as HTMLSelectElement).value).toBe(String(PERMISSIONS.ADMIN))
	})

	it('persists a role change through the update handler', async () => {
		const updatePermission = vi.fn(async () => undefined)
		const wrapper = mountList({updatePermission})

		await wrapper.findAll('select')[0].setValue(String(PERMISSIONS.READ_WRITE))

		expect(updatePermission).toHaveBeenCalledWith(7, expect.objectContaining({username: 'sam'}), PERMISSIONS.READ_WRITE)
	})

	it('shows a read-only role and no management controls for non-admins', () => {
		const wrapper = mountList({userIsAdmin: false})

		expect(wrapper.findAll('select')).toHaveLength(0)
		expect(wrapper.text()).toContain('Read only')
		expect(wrapper.text()).toContain('Admin')
		expect(wrapper.find('.member-section__toolbar').exists()).toBe(false)
		expect(wrapper.findAll('tbody tr')[0].findAll('button')).toHaveLength(0)
	})

	it('disables role and remove controls for read-only shares such as external teams', () => {
		const wrapper = mountList({
			shares: [{id: 3, name: 'LDAP team', permission: PERMISSIONS.READ, external_id: 'ldap-team'}],
			columns: ['Team', 'Description'],
			readOnly: (share: {external_id?: string}) => Boolean(share.external_id),
		})

		expect(wrapper.findAll('select')[0].attributes('disabled')).toBeDefined()
		expect(wrapper.findAll('tbody tr')[0].findAll('button').at(-1)?.attributes('disabled')).toBeDefined()
	})

	it('shows the real empty state when nothing is shared', () => {
		const wrapper = mountList({shares: []})

		expect(wrapper.find('table').exists()).toBe(false)
		expect(wrapper.text()).toContain('Not shared with any users yet.')
	})
})
