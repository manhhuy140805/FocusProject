<template>
	<section class="member-section">
		<header class="member-section__header">
			<div class="member-section__heading">
				<div class="member-section__title-row">
					<h2 class="member-section__title">
						{{ heading || $t('project.share.userTeam.shared', {type: typeNames}) }}
					</h2>
					<span
						v-if="identifiedShares.length > 0"
						class="member-section__count"
					>{{ identifiedShares.length }}</span>
				</div>
				<p
					v-if="description"
					class="member-section__description"
				>
					{{ description }}
				</p>
			</div>

			<div
				v-if="userIsAdmin"
				class="member-section__toolbar"
			>
				<div
					class="member-section__search"
					:class="{'is-loading': showSearchLoading}"
				>
					<Multiselect
						v-model="selected"
						:loading="searchLoading"
						:placeholder="$t('misc.searchPlaceholder')"
						:aria-label="$t('project.share.userTeam.search', {type: typeName})"
						:search-results="unsharedCandidates"
						:label="searchLabel"
						@search="search = $event"
					>
						<template #searchResult="{option}">
							<slot
								name="candidate"
								:candidate="option"
							/>
						</template>
					</Multiselect>
				</div>
				<XButton
					variant="primary"
					:loading="isMutating"
					:aria-disabled="!selected || isMutating || undefined"
					@click="addSelected()"
				>
					{{ $t('project.share.userTeam.addMember') }}
				</XButton>
			</div>
		</header>

		<div
			v-if="identifiedShares.length > 0"
			class="member-section__table"
		>
			<table class="table has-actions is-hoverable is-fullwidth">
				<thead>
					<tr>
						<th
							v-for="column in columns"
							:key="column"
						>
							{{ column }}
						</th>
						<th>{{ $t('project.share.userTeam.role') }}</th>
						<th>{{ $t('project.share.userTeam.joined') }}</th>
						<th v-if="userIsAdmin">
							<span class="is-sr-only">{{ $t('project.share.userTeam.actions') }}</span>
						</th>
					</tr>
				</thead>
				<tbody>
					<tr
						v-for="share in identifiedShares"
						:key="share.id"
					>
						<slot
							name="share"
							:share="share"
						/>
						<td
							class="member-section__role"
							:data-label="$t('project.share.userTeam.role')"
						>
							<div
								v-if="userIsAdmin"
								class="select"
							>
								<select
									v-model="selectedPermission[share.id]"
									:aria-disabled="isMutating || undefined"
									:disabled="isReadOnly(share) || undefined"
									:aria-label="$t('project.share.userTeam.permissionFor', {sharable: shareName(share)})"
									@change="changePermission(share)"
								>
									<option :value="PERMISSIONS.READ">
										{{ $t('project.share.permission.read') }}
									</option>
									<option :value="PERMISSIONS.READ_WRITE">
										{{ $t('project.share.permission.readWrite') }}
									</option>
									<option :value="PERMISSIONS.ADMIN">
										{{ $t('project.share.permission.admin') }}
									</option>
								</select>
							</div>
							<span v-else>{{ permissionLabel(share) }}</span>
							<span
								v-if="isReadOnly(share)"
								class="member-section__readonly"
							>{{ $t('project.share.userTeam.readOnly') }}</span>
						</td>
						<td
							class="member-section__joined"
							:data-label="$t('project.share.userTeam.joined')"
						>
							<TimeDisplay :date="share.created" />
						</td>
						<td
							v-if="userIsAdmin"
							class="actions member-section__actions"
						>
							<XButton
								danger
								icon="trash-alt"
								:disabled="isReadOnly(share) || undefined"
								:aria-label="$t('project.share.userTeam.remove', {type: typeName})"
								@click="shareToDelete = share"
							/>
						</td>
					</tr>
				</tbody>
			</table>
		</div>

		<Nothing v-else>
			{{ $t('project.share.userTeam.notShared', {type: typeNames}) }}
		</Nothing>

		<Modal
			:enabled="shareToDelete !== null"
			@close="shareToDelete = null"
			@submit="removeShare()"
		>
			<template #header>
				<span>{{
					$t('project.share.userTeam.removeHeader', {type: typeName, sharable: $t('project.share.userTeam.sharable')})
				}}</span>
			</template>
			<template #text>
				<p>{{ $t('project.share.userTeam.removeText', {type: typeName, sharable: $t('project.share.userTeam.sharable')}) }}</p>
				<ProjectAccessCleanupList :intro="$t('project.share.userTeam.removeCleanupText')" />
			</template>
		</Modal>
	</section>
</template>

<script setup lang="ts" generic="Candidate extends Record<string, unknown> & {id?: number}, Share extends {id?: number, permission?: number, created?: string}">
import {computed, ref, watch, type Ref} from 'vue'
import {useI18n} from 'vue-i18n'
import {normalizeSharePermission} from '@/client/queries/projectShares'
import {PERMISSIONS, type Permission} from '@/constants/permissions'
import {useDelayedLoading} from '@/composables/useDelayedLoading'
import Multiselect from '@/components/input/Multiselect.vue'
import Nothing from '@/components/misc/Nothing.vue'
import TimeDisplay from '@/components/misc/TimeDisplay.vue'
import ProjectAccessCleanupList from '@/components/sharing/ProjectAccessCleanupList.vue'

type Identified<T extends {id?: number}> = T & {id: number}

const props = withDefaults(defineProps<{
	projectId: number
	userIsAdmin: boolean
	shares: Share[]
	candidates: Candidate[]
	searchLoading: boolean
	searchLabel: string
	isMutating: boolean
	typeName: string
	typeNames: string
	columns: string[]
	heading?: string
	description?: string
	readOnly?: (share: Identified<Share>) => boolean
	shareName: (share: Identified<Share>) => string
	add: (projectId: number, candidate: Identified<Candidate>) => Promise<unknown>
	updatePermission: (projectId: number, share: Identified<Share>, permission: Permission) => Promise<unknown>
	remove: (projectId: number, share: Identified<Share>) => Promise<unknown>
}>(), {
	heading: '',
	description: '',
	readOnly: () => false,
})

const {t} = useI18n({useScope: 'global'})

const showSearchLoading = useDelayedLoading(() => props.searchLoading)

const search = defineModel<string>('search', {required: true})

defineSlots<{
	candidate(props: {candidate: Identified<Candidate>}): unknown
	share(props: {share: Identified<Share>}): unknown
}>()

function hasId<T extends {id?: number}>(item: T): item is Identified<T> {
	return typeof item.id === 'number'
}

const identifiedShares = computed(() => props.shares.filter(hasId))
const unsharedCandidates = computed(() => props.candidates.filter(hasId).filter(candidate => !identifiedShares.value.some(share => share.id === candidate.id)))
const selected = ref(null) as Ref<Identified<Candidate> | null>
const selectedPermission = ref<Record<number, Permission>>({})
const shareToDelete = ref(null) as Ref<Identified<Share> | null>

function isReadOnly(share: Identified<Share>): boolean {
	return props.readOnly(share)
}

function permissionLabel(share: Identified<Share>): string {
	switch (normalizeSharePermission(share.permission)) {
		case PERMISSIONS.ADMIN:
			return t('project.share.permission.admin')
		case PERMISSIONS.READ_WRITE:
			return t('project.share.permission.readWrite')
		default:
			return t('project.share.permission.read')
	}
}

watch(identifiedShares, shares => {
	selectedPermission.value = Object.fromEntries(shares.map(share => [share.id, normalizeSharePermission(share.permission)]))
}, {immediate: true})
watch(() => props.projectId, () => {
	selected.value = null
	search.value = ''
	shareToDelete.value = null
})

async function addSelected() {
	const candidate = selected.value
	const projectId = props.projectId
	if (!candidate || props.isMutating) return
	try {
		await props.add(projectId, candidate)
	} catch {
		return
	}
	if (props.projectId === projectId && selected.value === candidate) {
		selected.value = null
		search.value = ''
	}
}

async function changePermission(share: Identified<Share>) {
	const projectId = props.projectId
	if (!props.isMutating && !isReadOnly(share)) {
		await props.updatePermission(projectId, share, normalizeSharePermission(selectedPermission.value[share.id])).catch(() => {})
	}
	if (props.projectId === projectId) {
		selectedPermission.value[share.id] = normalizeSharePermission(identifiedShares.value.find(item => item.id === share.id)?.permission)
	}
}

async function removeShare() {
	const share = shareToDelete.value
	if (!share || props.isMutating || isReadOnly(share)) return
	await props.remove(props.projectId, share).catch(() => {})
	if (shareToDelete.value === share) shareToDelete.value = null
}
</script>

<style lang="scss" scoped>
.member-section {
	display: flex;
	flex-direction: column;
	gap: var(--space-3, 0.75rem);
	background: var(--surface-primary, var(--white));
	border: 1px solid var(--border-subtle, var(--border));
	border-radius: var(--radius-lg, 12px);
	box-shadow: var(--shadow-sm);
	padding: var(--space-5, 1.25rem);
}

.member-section__header {
	display: flex;
	flex-wrap: wrap;
	align-items: flex-start;
	justify-content: space-between;
	gap: var(--space-3, 0.75rem);
}

.member-section__heading {
	min-inline-size: 0;
}

.member-section__title-row {
	display: flex;
	align-items: center;
	gap: var(--space-2, 0.5rem);
}

.member-section__title {
	margin: 0;
	font-size: var(--text-card-title, 1rem);
	font-weight: 600;
	color: var(--text-primary, var(--text-strong));
}

.member-section__count {
	display: inline-flex;
	align-items: center;
	justify-content: center;
	min-inline-size: 1.25rem;
	padding-inline: var(--space-1, 0.25rem);
	border-radius: var(--radius-full, 999px);
	background: var(--surface-elevated, var(--grey-100));
	color: var(--text-secondary, var(--text));
	font-size: var(--text-xs, 0.75rem);
	font-weight: 600;
}

.member-section__description {
	margin: var(--space-1, 0.25rem) 0 0;
	color: var(--text-secondary, var(--text));
	font-size: var(--text-sm, 0.875rem);
}

.member-section__toolbar {
	display: flex;
	flex-wrap: wrap;
	align-items: center;
	gap: var(--space-2, 0.5rem);
}

.member-section__search {
	min-inline-size: 14rem;
	flex: 1 1 14rem;

	@media screen and (max-width: $mobile) {
		min-inline-size: 0;
		inline-size: 100%;
	}
}

.member-section__table {
	overflow-x: auto;
	border: 1px solid var(--border-subtle, var(--border));
	border-radius: var(--radius-md, 8px);

	table {
		margin-block-end: 0;
	}

	th {
		font-size: var(--text-xs, 0.75rem);
		font-weight: 600;
		text-transform: uppercase;
		letter-spacing: 0.04em;
		color: var(--text-muted, var(--text-secondary));
		white-space: nowrap;
	}
}

.member-section__role select {
	min-inline-size: 8.5rem;
}

.member-section__readonly {
	display: block;
	font-size: var(--text-xs, 0.75rem);
	color: var(--text-muted, var(--text-secondary));
}

.member-section__joined {
	white-space: nowrap;
	color: var(--text-secondary, var(--text));
	font-size: var(--text-sm, 0.875rem);
}

.member-section__actions {
	text-align: end;
	white-space: nowrap;
}

// Tables become stacked cards on mobile.
@media screen and (max-width: $mobile) {
	.member-section__table {
		border: none;
		overflow: visible;

		table,
		tbody,
		tr,
		td {
			display: block;
			inline-size: 100%;
		}

		thead {
			display: none;
		}

		tbody tr {
			border: 1px solid var(--border-subtle, var(--border));
			border-radius: var(--radius-md, 8px);
			padding: var(--space-3, 0.75rem);
			margin-block-end: var(--space-2, 0.5rem);
		}

		td {
			padding: 0;
			border: none;
		}

		td[data-label] {
			display: flex;
			align-items: center;
			justify-content: space-between;
			gap: var(--space-2, 0.5rem);
			margin-block-start: var(--space-2, 0.5rem);
		}

		td[data-label]::before {
			content: attr(data-label);
			font-size: var(--text-xs, 0.75rem);
			font-weight: 600;
			text-transform: uppercase;
			letter-spacing: 0.04em;
			color: var(--text-muted, var(--text-secondary));
		}

		.member-section__actions {
			text-align: start;
		}
	}
}
</style>
