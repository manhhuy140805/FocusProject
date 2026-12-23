<script setup lang="ts">
import {computed, ref, watch} from 'vue'
import {useNow} from '@vueuse/core'
import {useI18n} from 'vue-i18n'
import XButton from '@/components/input/Button.vue'
import {useQuery} from '@tanstack/vue-query'
import {apiTokenRoutesQuery, useCreateApiTokenMutation} from '@/client/queries/apiTokens'
import type {ApiTokenWritable} from '@/client/generated'
import FancyCheckbox from '@/components/input/FancyCheckbox.vue'
import {MILLISECONDS_A_DAY} from '@/constants/date'
import Datepicker from '@/components/input/Datepicker.vue'
import FormField from '@/components/input/FormField.vue'
import Dropdown from '@/components/misc/Dropdown.vue'
import DropdownItem from '@/components/misc/DropdownItem.vue'
import Icon from '@/components/misc/Icon'
import type {ApiToken as IApiToken} from '@/client/generated'
import type {ApiTokenRoutes, ApiTokenPreset} from '@/helpers/apiToken'
import {parseScopesFromQuery} from '@/helpers/parseScopesFromQuery'

type IApiPermission = NonNullable<IApiToken['permissions']>
type ApiTokenDraft = ApiTokenWritable & {
	title: string,
	permissions: IApiPermission,
}

const props = withDefaults(defineProps<{
	ownerId?: number,
	initialTitle?: string,
	initialScopes?: string,
	routes?: ApiTokenRoutes,
	presets?: ApiTokenPreset[],
	lockedScopes?: IApiPermission,
	// Drops the form's own card chrome when it already sits inside a dialog.
	plain?: boolean,
}>(), {
	ownerId: undefined,
	initialTitle: '',
	initialScopes: '',
	routes: undefined,
	presets: undefined,
	lockedScopes: () => ({}),
	plain: false,
})

const emit = defineEmits<{
	created: [token: IApiToken]
	cancel: []
}>()

const createMutation = useCreateApiTokenMutation()
const {data: routesData} = useQuery(computed(() => ({...apiTokenRoutesQuery(), enabled: props.routes === undefined})))
const now = useNow({interval: 60_000})

const DEFAULT_EXPIRY_DAYS = 30

function expiryDateIn(days: number) {
	return new Date(Date.now() + days * MILLISECONDS_A_DAY)
}

function otherGroupLast<T>([a]: [string, T], [b]: [string, T]): number {
	if (a === 'other') return 1
	if (b === 'other') return -1
	return 0
}

const availableRoutes = computed<ApiTokenRoutes>(() => Object.fromEntries(
	Object.entries(props.routes ?? routesData.value ?? {}).sort(otherGroupLast),
))

function groupHasCheckedPermissions(group: string): boolean {
	const selected = Object.values(newTokenPermissions.value[group] ?? {})
	return selected.some(Boolean) || Object.keys(availableRoutes.value[group] ?? {}).some(p => isLocked(group, p))
}

// Tick-to-top at group level: groups whose permissions are ticked (by a quick
// preset or manually) float above the untouched ones, stable otherwise.
const orderedAvailableRoutes = computed<ApiTokenRoutes>(() => Object.fromEntries(
	Object.entries(availableRoutes.value).sort(([a], [b]) => {
		const aChecked = groupHasCheckedPermissions(a)
		const bChecked = groupHasCheckedPermissions(b)
		return aChecked === bChecked ? 0 : aChecked ? -1 : 1
	}),
))

function emptyDraft(): ApiTokenDraft {
	return {
		title: '',
		permissions: {},
	}
}

const newToken = ref(emptyDraft())
const newTokenExpiry = ref<string | number>(DEFAULT_EXPIRY_DAYS)
const newTokenExpiryCustom = ref<Date | null>(expiryDateIn(DEFAULT_EXPIRY_DAYS))

watch(newTokenExpiry, (value, oldValue) => {
	if (value === 'custom' && !isNaN(Number(oldValue))) {
		newTokenExpiryCustom.value = expiryDateIn(Number(oldValue))
	}
})
const newTokenPermissions = ref<Record<string, Record<string, boolean>>>({})
const newTokenPermissionsGroup = ref<Record<string, boolean>>({})
const newTokenTitleValid = ref(true)
const newTokenExpiryValid = ref(true)
const newTokenPermissionValid = ref(true)
const apiTokenTitle = ref()

const {t} = useI18n({useScope: 'global'})

const expiryOptions: Array<{value: number | string, label: string}> = [
	{value: 30, label: 'user.settings.apiTokens.30d'},
	{value: 60, label: 'user.settings.apiTokens.60d'},
	{value: 90, label: 'user.settings.apiTokens.90d'},
	{value: 'custom', label: 'misc.custom'},
]

const selectedExpiryLabel = computed(() => {
	const option = expiryOptions.find(option => option.value === newTokenExpiry.value)
	return option ? t(option.label) : ''
})

function selectExpiry(value: string | number, close: () => void) {
	newTokenExpiry.value = value
	// Selecting any preset expiry invalidates a previously chosen custom date.
	newTokenExpiryValid.value = true
	close()
}

const defaultPresets: ApiTokenPreset[] = [
	{
		id: 'readOnly',
		groups: {
			'*': ['read_one', 'read_all'],
		},
	},
	{
		id: 'tickets',
		groups: {
			'tickets': '*',
			'tickets_attachments': '*',
			'tickets_assignees': '*',
			'tickets_labels': '*',
			'tickets_comments': '*',
			'tickets_relations': '*',
			'labels': ['read_one', 'read_all', 'create'],
			'projects': ['read_one', 'read_all', 'views_buckets_tickets_update'],
			'projects_views': ['read_one', 'read_all'],
			'projects_views_tickets': ['read_one', 'read_all'],
		},
	},
	{
		id: 'projects',
		groups: {
			'projects': '*',
			'projects_views': '*',
			'projects_teams': '*',
			'projects_users': '*',
			'projects_shares': '*',
			'projects_webhooks': '*',
			'projects_buckets': '*',
			'projects_views_tickets': '*',
			'tickets': ['read_one', 'read_all'],
			'teams': ['read_one', 'read_all'],
		},
	},
	{
		// Keep in sync with PermissionsForBot in veans/internal/client/routes.go.
		id: 'veans',
		label: 'Veans',
		groups: {
			tickets: ['read_one', 'read_all', 'create', 'update', 'position', 'read', 'update_bulk'],
			projects: [
				'read_one', 'read_all', 'tickets_by_index', 'tickets_by-index',
				'views_buckets', 'views_buckets_create', 'views_buckets_update', 'views_buckets_delete',
				'views_buckets_tickets', 'views_buckets_tickets_update',
				'views_buckets_put', 'views_buckets_post', 'views_buckets_tickets_put',
			],
			projects_views: ['read_one', 'read_all'],
			labels: ['read_one', 'read_all', 'create', 'update', 'delete'],
			tickets_comments: ['read_one', 'read_all', 'create', 'update', 'delete'],
			tickets_relations: ['create', 'delete'],
			tickets_assignees: ['read_all', 'create', 'delete', 'update_bulk'],
			tickets_labels: ['create', 'delete', 'read_all', 'update_bulk'],
			tickets_attachments: ['read_one', 'read_all', 'create'],
		},
	},
	{
		id: 'fullAccess',
		groups: {
			'*': '*',
		},
	},
]

const presets = computed(() => props.presets ?? defaultPresets)

let initialized = false
watch(availableRoutes, routes => {
	if (initialized || Object.keys(routes).length === 0) return
	initialized = true
	resetPermissions()

	// Apply initial values from props (e.g. from query parameters)
	if (props.initialTitle) {
		newToken.value.title = props.initialTitle
		newTokenTitleValid.value = true
	}

	if (props.initialScopes) {
		const requestedScopes = parseScopesFromQuery(props.initialScopes)
		for (const [group, permissions] of Object.entries(requestedScopes)) {
			if (newTokenPermissions.value[group]) {
				for (const permission of permissions) {
					if (newTokenPermissions.value[group][permission] !== undefined) {
						newTokenPermissions.value[group][permission] = true
					}
				}
				toggleGroupPermissionsFromChild(group, true)
			}
		}
	}
}, {immediate: true})

function resetPermissions() {
	newTokenPermissions.value = {}
	newTokenPermissionsGroup.value = {}
	newTokenPermissionValid.value = true
	Object.entries(availableRoutes.value).forEach(entry => {
		const [group, routes] = entry
		newTokenPermissions.value[group] = {}
		newTokenPermissionsGroup.value[group] = false
		Object.keys(routes).forEach(r => {
			newTokenPermissions.value[group][r] = isLocked(group, r)
		})
		toggleGroupPermissionsFromChild(group, true)
	})
}

function isLocked(group: string, permission: string) {
	return props.lockedScopes[group]?.includes(permission) ?? false
}

function isGroupLocked(group: string) {
	return Object.keys(availableRoutes.value[group]).every(permission => isLocked(group, permission))
}

function applyPreset(preset: ApiTokenPreset) {
	resetPermissions()

	for (const [groupKey, permissions] of Object.entries(preset.groups)) {
		if (groupKey === '*') {
			for (const group of Object.keys(availableRoutes.value)) {
				applyPermissionsToGroup(group, permissions)
			}
		} else if (availableRoutes.value[groupKey]) {
			applyPermissionsToGroup(groupKey, permissions)
		}
	}
}

function applyPermissionsToGroup(group: string, permissions: string[] | '*') {
	if (permissions === '*') {
		selectPermissionGroup(group, true)
		newTokenPermissionsGroup.value[group] = true
	} else {
		for (const perm of permissions) {
			if (newTokenPermissions.value[group]?.[perm] !== undefined) {
				newTokenPermissions.value[group][perm] = true
			}
		}
		toggleGroupPermissionsFromChild(group, true)
	}
}

function selectPermissionGroup(group: string, checked: boolean) {
	Object.entries(availableRoutes.value[group]).forEach(entry => {
		const [key] = entry
		newTokenPermissions.value[group][key] = checked || isLocked(group, key)
	})
	if (checked) {
		newTokenPermissionValid.value = true
	}
}

function toggleGroupPermissionsFromChild(group: string, checked: boolean) {
	if (checked) {
		newTokenPermissionValid.value = true
		let allChecked = true
		Object.entries(availableRoutes.value[group]).forEach(entry => {
			const [key] = entry
			if (!newTokenPermissions.value[group][key]) {
				allChecked = false
			}
		})

		if (allChecked) {
			newTokenPermissionsGroup.value[group] = true
		}
	} else {
		newTokenPermissionsGroup.value[group] = false
	}
}

function formatPermissionTitle(title: string): string {
	return title.replace(/_/g, ' ')
}

// Tick-to-top: checked (or locked) permissions sort above unchecked ones so
// the current selection is always visible first inside a group.
function orderedGroupPermissions(group: string, groupRoutes: ApiTokenRoutes[string]): string[] {
	return Object.keys(groupRoutes).sort((a, b) => {
		const aChecked = Boolean(newTokenPermissions.value[group]?.[a]) || isLocked(group, a)
		const bChecked = Boolean(newTokenPermissions.value[group]?.[b]) || isLocked(group, b)
		return aChecked === bChecked ? 0 : aChecked ? -1 : 1
	})
}

// Per-group counters shown on the permission card headers.
function groupTotal(group: string): number {
	return Object.keys(availableRoutes.value[group] ?? {}).length
}

function groupSelected(group: string): number {
	return Object.entries(newTokenPermissions.value[group] ?? {}).filter(([, selected]) => selected).length
}

async function createToken() {
	newTokenTitleValid.value = newToken.value.title.trim() !== ''
	if (!newTokenTitleValid.value) {
		apiTokenTitle.value?.focus()
		return
	}

	let hasPermissions = false

	newToken.value.permissions = {}
	Object.entries(newTokenPermissions.value).forEach(([key, ps]) => {
		const all = Object.entries(ps)
			.filter(([permission, selected]) => selected || isLocked(key, permission))
			.map(p => p[0])
		if (all.length > 0) {
			newToken.value.permissions[key] = all
			hasPermissions = true
		}
	})

	if (!hasPermissions) {
		newTokenPermissionValid.value = false
		return
	}

	const expiry = Number(newTokenExpiry.value)
	if (!isNaN(expiry)) {
		newToken.value.expires_at = expiryDateIn(expiry).toISOString()
	} else {
		const customExpiry = newTokenExpiryCustom.value === null ? null : new Date(newTokenExpiryCustom.value)
		if (customExpiry === null || isNaN(customExpiry.getTime()) || customExpiry <= new Date()) {
			newTokenExpiryValid.value = false
			return
		}
		newTokenExpiryValid.value = true
		newToken.value.expires_at = customExpiry.toISOString()
	}

	if (props.ownerId !== undefined) {
		newToken.value.owner_id = props.ownerId
	}

	let token: IApiToken
	try {
		token = await createMutation.mutateAsync(newToken.value)
	} catch { return }

	// Reset before emitting: parents hide the form in their `created` handler, so
	// anything after the emit would write to a component that's already unmounting.
	newToken.value = emptyDraft()
	newTokenExpiry.value = DEFAULT_EXPIRY_DAYS
	newTokenExpiryCustom.value = expiryDateIn(DEFAULT_EXPIRY_DAYS)
	newTokenExpiryValid.value = true
	resetPermissions()

	emit('created', token)
}
</script>

<template>
	<form
		class="token-form"
		:class="{'token-form--plain': plain}"
		@submit.prevent="createToken"
	>
		<!-- Title & Expiry -->
		<div class="token-form-grid">
			<FormField
				id="apiTokenTitle"
				ref="apiTokenTitle"
				v-model="newToken.title"
				v-focus
				:label="$t('user.settings.apiTokens.attributes.title')"
				type="text"
				:placeholder="$t('user.settings.apiTokens.attributes.titlePlaceholder')"
				:error="newTokenTitleValid ? null : $t('user.settings.apiTokens.titleRequired')"
				@keyup="() => newTokenTitleValid = newToken.title !== ''"
			/>
			<FormField
				id="apiTokenExpiry"
				:label="$t('user.settings.apiTokens.attributes.expiresAt')"
				:error="newTokenExpiryValid ? null : $t('user.settings.apiTokens.expiryInvalid')"
			>
				<template #default="{id}">
					<div class="token-expiry-controls">
						<Dropdown class="token-expiry-combobox">
							<template #trigger="{toggleOpen, open}">
								<button
									:id="id"
									type="button"
									class="combobox-trigger"
									:aria-expanded="open"
									aria-haspopup="listbox"
									@click="toggleOpen"
								>
									<span class="combobox-value">{{ selectedExpiryLabel }}</span>
									<Icon
										icon="chevron-down"
										class="combobox-chevron"
									/>
								</button>
							</template>
							<template #default="{close}">
								<DropdownItem
									v-for="option in expiryOptions"
									:key="option.value"
									role="option"
									:aria-selected="newTokenExpiry === option.value"
									:class="{'is-selected': newTokenExpiry === option.value}"
									@click="selectExpiry(option.value, close)"
								>
									<Icon
										icon="check"
										class="combobox-check"
										:class="{'is-visible': newTokenExpiry === option.value}"
									/>
									<span>{{ $t(option.label) }}</span>
								</DropdownItem>
							</template>
						</Dropdown>
						<Datepicker
							v-if="newTokenExpiry === 'custom'"
							v-model="newTokenExpiryCustom"
							:choose-date-label="$t('user.settings.apiTokens.attributes.expiresAt')"
							:show-shortcuts="false"
							:min-date="now"
							@update:modelValue="newTokenExpiryValid = true"
						/>
					</div>
				</template>
			</FormField>
		</div>

		<!-- Permissions -->
		<div class="field token-permissions">
			<div class="token-permissions-header">
				<label class="label">{{ $t('user.settings.apiTokens.attributes.permissions') }}</label>
				<p class="token-permissions-hint">
					{{ $t('user.settings.apiTokens.permissionExplanation') }}
				</p>
			</div>

			<!-- Presets -->
			<div class="preset-row">
				<span class="preset-row-label">{{ $t('user.settings.apiTokens.presets.title') }}</span>
				<div class="preset-list">
					<XButton
						v-for="preset in presets"
						:key="preset.id"
						variant="secondary"
						type="button"
						@click="applyPreset(preset)"
					>
						{{ preset.label ?? $t(`user.settings.apiTokens.presets.${preset.id}`) }}
					</XButton>
				</div>
			</div>

			<div class="permission-groups">
				<div
					v-for="(groupRoutes, group) in orderedAvailableRoutes"
					:key="group"
					class="permission-group"
				>
					<template
						v-if="Object.keys(groupRoutes).length >= 1"
					>
						<div class="permission-group-header">
							<FancyCheckbox
								v-model="newTokenPermissionsGroup[group]"
								:disabled="isGroupLocked(group)"
								class="is-capitalized has-text-weight-bold"
								@update:modelValue="checked => selectPermissionGroup(group, checked)"
							>
								{{ formatPermissionTitle(group) }}
							</FancyCheckbox>
							<span class="permission-group-count">{{ groupSelected(group) }}/{{ groupTotal(group) }}</span>
						</div>
						<div class="permission-group-list">
							<FancyCheckbox
								v-for="permission in orderedGroupPermissions(group, groupRoutes)"
								:key="group+'-'+permission"
								v-model="newTokenPermissions[group][permission]"
								:disabled="isLocked(group, permission)"
								class="is-capitalized"
								@update:modelValue="checked => toggleGroupPermissionsFromChild(group, checked)"
							>
								{{ formatPermissionTitle(permission) }}
							</FancyCheckbox>
						</div>
					</template>
				</div>
			</div>
		</div>

		<p
			v-if="!newTokenPermissionValid"
			class="help is-danger"
		>
			{{ $t('user.settings.apiTokens.permissionRequired') }}
		</p>
		<div class="token-form-actions">
			<XButton
				:loading="createMutation.isPending.value"
				type="submit"
			>
				{{ $t('user.settings.apiTokens.createToken') }}
			</XButton>
			<XButton
				variant="tertiary"
				type="button"
				@click="emit('cancel')"
			>
				{{ $t('misc.cancel') }}
			</XButton>
		</div>
	</form>
</template>

<style lang="scss" scoped>
.token-form {
	margin-block-start: var(--space-4);
	padding: var(--space-4);
	border: 1px solid var(--border-subtle, var(--border));
	border-radius: var(--radius-lg, $radius);
	background: var(--surface-elevated, var(--grey-50));

	// The centered modal content rule is for tiny confirm dialogs; a form reads
	// better with its labels and headings flush to the left edge.
	text-align: start;
}

.token-form--plain {
	margin-block-start: 0;
	padding: 0;
	border: 0;
	background: transparent;
}

.token-form-grid {
	display: grid;
	grid-template-columns: minmax(0, 2fr) minmax(0, 1fr);
	gap: var(--space-4);

	@media screen and (max-width: $tablet) {
		grid-template-columns: minmax(0, 1fr);
	}
}

.token-expiry-controls {
	display: flex;
	gap: var(--space-2);
	flex-wrap: wrap;

	.token-expiry-combobox {
		flex: 1 1 auto;
		min-inline-size: 0;

		:deep(.dropdown-menu) {
			min-inline-size: 100%;
		}
	}
}

.combobox-trigger {
	display: flex;
	align-items: center;
	justify-content: space-between;
	gap: var(--space-2);
	inline-size: 100%;
	min-block-size: var(--input-height, 2.5rem);
	padding: var(--space-2) var(--space-3);
	background: var(--surface-primary, var(--white));
	border: 1px solid var(--border-subtle, var(--border));
	border-radius: var(--radius-md, $radius);
	color: var(--text-primary, var(--text));
	font-size: var(--text-body, 0.9375rem);
	text-align: start;
	cursor: pointer;
	transition:
		border-color var(--transition-fast, 120ms ease),
		background-color var(--transition-fast, 120ms ease);

	&:hover {
		background: var(--surface-elevated, var(--grey-50));
	}

	&:focus-visible,
	&[aria-expanded='true'] {
		border-color: var(--accent-primary, var(--primary));
	}

	&:focus-visible {
		outline: 2px solid var(--accent-primary, var(--primary));
		outline-offset: 2px;
	}
}

.combobox-chevron {
	flex-shrink: 0;
	color: var(--text-muted, var(--text-secondary));
	transition: transform var(--transition-fast, 120ms ease);

	[aria-expanded='true'] & {
		transform: rotate(180deg);
	}
}

.combobox-check {
	visibility: hidden;
	margin-inline-end: var(--space-1);
	color: var(--accent-primary, var(--primary));

	&.is-visible {
		visibility: visible;
	}
}

.combobox-option.is-selected {
	background: color-mix(in srgb, var(--accent-primary, var(--primary)) 12%, transparent);
}

.token-permissions-hint {
	margin: 0;
	font-size: var(--text-sm, 0.875rem);
	color: var(--text-muted, var(--text-secondary));
}

.preset-row {
	display: flex;
	align-items: center;
	flex-wrap: wrap;
	gap: var(--space-2);
	margin-block-end: var(--space-3);
}

.preset-row-label {
	font-size: var(--text-sm, 0.875rem);
	font-weight: 600;
	color: var(--text-muted, var(--text-secondary));
}

.preset-list {
	display: flex;
	flex-wrap: wrap;
	gap: var(--space-2);
}

.permission-groups {
	display: grid;
	grid-template-columns: repeat(auto-fill, minmax(20rem, 1fr));
	gap: var(--space-2);
	align-items: start;
	// The only scrolling region of the dialog: cap it so the whole panel fits
	// the viewport and the outer scrollbar never appears.
	max-block-size: min(24rem, max(8rem, calc(100dvh - 26rem)));
	overflow-y: auto;
	padding: var(--space-3);
	border: 1px solid var(--border-subtle, var(--border));
	border-radius: var(--radius-md, $radius);
	background: var(--surface-primary, var(--white));
}

.permission-group {
	// One step elevated above the container's --surface-primary so the cards
	// read as separate surfaces in both themes (dark: #222738 on #1b1f2d).
	padding: var(--space-2) var(--space-3);
	border: 1px solid var(--border-subtle, var(--border));
	border-radius: var(--radius-md, $radius);
	background: var(--surface-elevated, var(--grey-50));
}

.permission-group-header {
	display: flex;
	align-items: center;
	justify-content: space-between;
	gap: var(--space-2);
	padding-block-end: var(--space-1);
	border-block-end: 1px solid var(--border-subtle, var(--border));
	margin-block-end: var(--space-2);
}

.permission-group-count {
	flex-shrink: 0;
	padding: var(--space-1) var(--space-2);
	font-size: var(--text-xs, 0.75rem);
	font-variant-numeric: tabular-nums;
	color: var(--text-muted, var(--text-secondary));
	// Inverted against the elevated card background for contrast in dark mode.
	background: var(--surface-primary, var(--white));
	border: 1px solid var(--border-subtle, var(--border));
	border-radius: var(--radius-sm, 4px);
}

.permission-group-list {
	display: grid;
	grid-template-columns: repeat(auto-fill, minmax(10rem, 1fr));
	gap: var(--space-1) var(--space-3);
}

.token-form-actions {
	display: flex;
	flex-wrap: wrap;
	gap: var(--space-2);
	margin-block-start: var(--space-4);
}
</style>
