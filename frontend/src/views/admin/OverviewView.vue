<template>
	<div class="admin-overview">
		<AdminPageHeader
			:title="$t('navigation.overview')"
			:description="$t('admin.overview.description')"
		/>
		<p
			v-if="loading"
			class="admin-state admin-state--loading"
		>
			{{ $t('misc.loading') }}
		</p>
		<div
			v-else-if="isError"
			class="admin-state admin-state--error"
		>
			<ErrorMessage />
		</div>
		<div
			v-else-if="data"
			class="admin-overview__grid"
		>
			<div class="admin-overview__card">
				<h2 class="admin-overview__card-title">
					{{ $t('admin.labels.users') }}
				</h2>
				<p class="admin-overview__card-value">
					{{ data.users }}
				</p>
			</div>
			<div class="admin-overview__card">
				<h2 class="admin-overview__card-title">
					{{ $t('project.projects') }}
				</h2>
				<p class="admin-overview__card-value">
					{{ data.projects }}
				</p>
			</div>
			<div class="admin-overview__card">
				<h2 class="admin-overview__card-title">
					{{ $t('admin.labels.tickets') }}
				</h2>
				<p class="admin-overview__card-value">
					{{ data.tickets }}
				</p>
			</div>
			<div class="admin-overview__card">
				<h2 class="admin-overview__card-title">
					{{ $t('team.title') }}
				</h2>
				<p class="admin-overview__card-value">
					{{ data.teams }}
				</p>
			</div>
			<div class="admin-overview__card">
				<h2 class="admin-overview__card-title">
					{{ $t('admin.overview.shares') }}
				</h2>
				<p class="admin-overview__card-value">
					{{ totalShares }}
				</p>
				<p class="admin-overview__hint admin-overview__shares-breakdown">
					{{ data.shares?.link_shares }} {{ $t('admin.overview.linkSharesShort') }}
					<span aria-hidden="true">·</span>
					{{ data.shares?.team_shares }} {{ $t('admin.overview.teamSharesShort') }}
					<span aria-hidden="true">·</span>
					{{ data.shares?.user_shares }} {{ $t('admin.overview.userSharesShort') }}
				</p>
			</div>
			<div class="admin-overview__card admin-overview__card--version">
				<h2 class="admin-overview__card-title">
					{{ $t('admin.overview.version') }}
				</h2>
				<p class="admin-overview__card-value admin-overview__card-value--version">
					{{ configStore.version }}
				</p>
			</div>
			<div class="admin-overview__card admin-overview__card--wide">
				<h2 class="admin-overview__card-title">
					{{ $t('admin.overview.license') }}
				</h2>
				<dl class="admin-overview__kv">
					<dt>{{ $t('admin.overview.licenseValidUntil') }}</dt>
					<dd>
						<TimeDisplay :date="data.license?.expires_at" />
						<span
							v-if="expiresInDays !== null"
							class="admin-overview__hint"
						>
							({{ $t('admin.overview.licenseExpiresIn', {days: expiresInDays}) }})
						</span>
					</dd>
					<dt>{{ $t('admin.overview.licenseLastVerified') }}</dt>
					<dd>
						<TimeDisplay
							:date="data.license?.validated_at"
							mode="relative"
							:fallback="$t('admin.overview.licenseNever')"
						/>
						<span
							v-if="data.license?.last_check_failed"
							class="has-text-danger admin-overview__hint"
						>
							({{ $t('admin.overview.licenseLastCheckFailed') }})
						</span>
					</dd>
					<template v-if="data.license?.features?.length">
						<dt>{{ $t('admin.overview.licenseFeatures') }}</dt>
						<dd>{{ data.license?.features?.join(', ') }}</dd>
					</template>
					<template v-if="data.license?.instance_id">
						<dt>{{ $t('admin.overview.licenseInstance') }}</dt>
						<dd><code>{{ data.license?.instance_id }}</code></dd>
					</template>
				</dl>
				<p class="admin-overview__card-action">
					<a
						href="https://console.vikunja.io"
						target="_blank"
						rel="noopener noreferrer"
					>
						{{ $t('admin.overview.licenseManage') }}
						<Icon
							icon="arrow-up-right-from-square"
							class="admin-overview__external-icon"
						/>
					</a>
				</p>
			</div>
		</div>
	</div>
</template>

<script setup lang="ts">
import {computed} from 'vue'
import dayjs from 'dayjs'
import Icon from '@/components/misc/Icon'
import TimeDisplay from '@/components/misc/TimeDisplay.vue'
import ErrorMessage from '@/components/misc/Error.vue'
import AdminPageHeader from './components/AdminPageHeader.vue'
import {useQuery} from '@tanstack/vue-query'
import {adminOverviewQuery} from '@/client/queries/admin'
import {useConfigStore} from '@/stores/config'

const configStore = useConfigStore()

const {data, isPending: loading, isError} = useQuery(adminOverviewQuery())

const expiresInDays = computed<number | null>(() => {
	const expires_at = data.value?.license?.expires_at
	if (!expires_at) return null
	return Math.max(0, dayjs(expires_at).diff(dayjs(), 'day'))
})

const totalShares = computed<number>(() => {
	const shares = data.value?.shares
	if (!shares) return 0
	return (shares.link_shares ?? 0) + (shares.team_shares ?? 0) + (shares.user_shares ?? 0)
})

</script>

<style lang="scss" scoped>
.admin-state {
	padding-block: var(--space-6);
	color: var(--text-secondary);
}

.admin-overview__grid {
	display: grid;
	grid-template-columns: 1fr;
	gap: var(--space-4, 1rem);
}

@media screen and (min-width: $tablet) {
	.admin-overview__grid {
		grid-template-columns: repeat(2, minmax(0, 1fr));
	}
}

@media screen and (min-width: $desktop) {
	.admin-overview__grid {
		grid-template-columns: repeat(3, minmax(0, 1fr));
	}
}

.admin-overview__card {
	display: flex;
	flex-direction: column;
	background: var(--surface-elevated, var(--surface-primary));
	border: 1px solid var(--border-subtle, var(--border));
	border-radius: var(--radius-lg, 12px);
	box-shadow: var(--shadow-sm);
	padding: var(--space-5, 1.25rem);
}

.admin-overview__card:not(.admin-overview__card--wide) {
	min-block-size: 7.5rem;
}

.admin-overview__card--version {
	container-type: inline-size;
}

.admin-overview__card-title {
	font-size: 0.8125rem;
	font-weight: 600;
	color: var(--text-secondary);
	text-transform: uppercase;
	letter-spacing: 0.04em;
	margin-block-end: var(--space-2, 0.5rem);
}

.admin-overview__card-value {
	font-size: 1.75rem;
	font-weight: 700;
	color: var(--text-primary);
}

.admin-overview__card-value--version {
	font-size: clamp(0.9rem, 8cqi, 1.75rem);
	word-break: break-all;
	overflow-wrap: anywhere;
}

.admin-overview__card--wide {
	grid-column: 1 / -1;
}

.admin-overview__kv {
	display: grid;
	grid-template-columns: max-content 1fr;
	column-gap: var(--space-4, 1rem);
	row-gap: var(--space-1, 0.25rem);
	margin-block-start: var(--space-3, 0.75rem);
	font-size: 0.9rem;

	dt {
		font-weight: 600;
		color: var(--text-secondary);
	}

	dd {
		margin: 0;
		color: var(--text-primary);
	}
}

.admin-overview__hint {
	color: var(--text-muted, var(--text-secondary));
	margin-inline-start: 0.25rem;
}

.admin-overview__card-action {
	margin-block-start: var(--space-4, 1rem);
}

.admin-overview__shares-breakdown {
	margin-block-start: auto;
	padding-block-start: var(--space-2, 0.5rem);
	margin-inline: 0;
	font-size: 0.75rem;
	color: var(--text-muted, var(--text-secondary));
	text-align: end;
}

.admin-overview__external-icon {
	margin-inline-start: 0.35em;
	font-size: 0.85em;
	opacity: 0.7;
}
</style>
