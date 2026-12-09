<template>
	<div class="notifications-inbox">
		<header class="notifications-inbox__header">
			<div class="notifications-inbox__heading">
				<h1 class="notifications-inbox__title">
					{{ $t('notification.inbox') }}
				</h1>
				<span
					v-if="unreadCount > 0"
					class="notifications-inbox__unread"
				>
					<span class="notifications-inbox__unread-count">{{ unreadCount }}</span>
					<span class="is-sr-only">{{ $t('notification.unread') }}</span>
				</span>
			</div>

			<div class="notifications-inbox__actions">
				<button
					type="button"
					class="inbox-action inbox-mark-all"
					:disabled="unreadCount === 0"
					@click="markAllRead"
				>
					<Icon icon="check-double" />
					<span>{{ $t('notification.markAllRead') }}</span>
				</button>
				<RouterLink
					:to="{name: 'user.settings.feeds'}"
					class="inbox-action inbox-feed"
				>
					<Icon icon="rss" />
					<span>{{ $t('notification.subscribeFeed') }}</span>
				</RouterLink>
				<button
					v-if="rows.length > 0"
					type="button"
					class="inbox-action inbox-clear"
					@click="clearAll"
				>
					<Icon icon="trash-alt" />
					<span>{{ $t('notification.clearAll') }}</span>
				</button>
			</div>
		</header>

		<nav
			class="inbox-filters"
			:aria-label="$t('notification.title')"
		>
			<button
				type="button"
				class="inbox-filter__tab"
				:class="{'is-active': filter === 'all'}"
				:aria-pressed="filter === 'all'"
				@click="filter = 'all'"
			>
				{{ $t('notification.all') }}
			</button>
			<button
				type="button"
				class="inbox-filter__tab"
				:class="{'is-active': filter === 'unread'}"
				:aria-pressed="filter === 'unread'"
				@click="filter = 'unread'"
			>
				{{ $t('notification.unread') }}
			</button>
		</nav>

		<div
			v-if="inbox.isPending.value"
			class="inbox-loading"
			role="status"
		>
			<div
				v-for="index in 4"
				:key="index"
				class="inbox-loading__row"
			>
				<Skeleton
					width="2rem"
					height="2rem"
				/>
				<Skeleton
					width="60%"
					height="0.875rem"
				/>
			</div>
		</div>

		<EmptyState
			v-else-if="visibleRows.length === 0"
			icon="bell"
			:title="$t('notification.none')"
			:description="$t('notification.explainer')"
			class="inbox-empty"
		/>

		<ul
			v-else
			class="inbox-list"
		>
			<li
				v-for="row in visibleRows"
				:key="row.id"
				class="inbox-list__item"
			>
				<button
					type="button"
					class="inbox-row"
					:class="{'is-unread': !row.read}"
					:aria-label="$t('notification.open')"
					@click="openRow(row)"
				>
					<span
						class="inbox-row__read"
						aria-hidden="true"
					>
						<span
							v-if="!row.read"
							class="inbox-row__dot"
						/>
					</span>
					<User
						v-if="row.doer"
						:user="row.doer"
						:show-username="false"
						:avatar-size="28"
						class="inbox-row__avatar"
					/>
					<span class="inbox-row__body">
						<span class="inbox-row__headline">
							<span
								v-if="row.doer"
								class="inbox-row__doer"
							>{{ row.doerName }}</span>
							<span class="inbox-row__text">{{ row.text }}</span>
						</span>
						<span
							v-if="row.target !== null"
							class="inbox-row__target"
						>
							<span
								v-if="row.target.identifier !== ''"
								class="inbox-row__identifier"
							>{{ row.target.identifier }}</span>
							<span class="inbox-row__target-title">{{ row.target.title }}</span>
						</span>
					</span>
					<time
						v-tooltip="formatDateLong(row.created)"
						class="inbox-row__time"
						:datetime="row.created"
					>
						{{ formatDateSince(row.created) }}
					</time>
				</button>
			</li>
		</ul>

		<button
			v-if="inbox.hasNextPage.value"
			type="button"
			class="inbox-load-more"
			:disabled="inbox.isFetchingNextPage.value"
			@click="inbox.fetchNextPage()"
		>
			{{ $t('notification.loadMore') }}
		</button>
	</div>
</template>

<script setup lang="ts">
import {computed, ref} from 'vue'
import {useI18n} from 'vue-i18n'
import {useRouter} from 'vue-router'
import {useInfiniteQuery} from '@tanstack/vue-query'

import EmptyState from '@/components/misc/EmptyState.vue'
import Icon from '@/components/misc/Icon'
import Skeleton from '@/components/misc/Skeleton.vue'
import User from '@/components/misc/User.vue'

import {
	notificationsQuery,
	useMarkNotificationReadMutation,
	useMarkAllNotificationsReadMutation,
	useClearNotificationsMutation,
} from '@/client/queries/notifications'

import {
	notificationDoer,
	notificationRoute,
	notificationTarget,
	notificationText,
	type NotificationTarget,
} from '@/helpers/notification'
import {parseDateOrNull} from '@/helpers/parseDateOrNull'
import {getDisplayName} from '@/helpers/user'
import {formatDateLong, formatDateSince} from '@/helpers/time/formatDate'
import {useTitle} from '@/composables/useTitle'
import {useAuthStore} from '@/stores/auth'

type NotificationFilter = 'all' | 'unread'

interface InboxRow {
	id: number
	created: string | undefined
	doer: ReturnType<typeof notificationDoer>
	doerName: string
	text: string
	target: NotificationTarget | null
	route: ReturnType<typeof notificationRoute>
	read: boolean
}

const {t} = useI18n({useScope: 'global'})
const router = useRouter()
const authStore = useAuthStore()

useTitle(() => t('notification.inbox'))

const inbox = useInfiniteQuery(notificationsQuery())
const readMutation = useMarkNotificationReadMutation()
const readAllMutation = useMarkAllNotificationsReadMutation()
const clearMutation = useClearNotificationsMutation()

// A notification arriving between page loads shifts the offsets and repeats a row on the next page.
const loadedNotifications = computed(() => [...new Map((inbox.data.value?.pages ?? [])
	.flatMap(page => page.items)
	.map(notification => [notification.id, notification] as const)).values()])

const rows = computed<InboxRow[]>(() => loadedNotifications.value.flatMap(notification => {
	if (!notification.name || !notification.id) {
		return []
	}

	const doer = notificationDoer(notification)
	return [{
		id: notification.id,
		created: notification.created,
		doer,
		doerName: getDisplayName(doer),
		text: notificationText(notification, authStore.info),
		target: notificationTarget(notification),
		route: notificationRoute(notification),
		read: parseDateOrNull(notification.read_at) !== null,
	}]
}))

const filter = ref<NotificationFilter>('all')
const unreadCount = computed(() => rows.value.filter(row => !row.read).length)
const visibleRows = computed(() => filter.value === 'unread'
	? rows.value.filter(row => !row.read)
	: rows.value)

async function openRow(row: InboxRow) {
	if (!row.read) {
		readMutation.mutate(row.id)
	}

	if (row.route === null) {
		return
	}

	if (typeof row.route === 'string') {
		await router.push(row.route)
		return
	}

	const opensSidePeek = 'name' in row.route && row.route.name === 'task.detail'
	const state = opensSidePeek
		? {backdropView: router.currentRoute.value.fullPath, sidePeek: true}
		: undefined
	await router.push(state === undefined ? row.route : {...row.route, state})
}

function markAllRead() {
	readAllMutation.mutate()
}

function clearAll() {
	clearMutation.mutate()
}
</script>

<style lang="scss" scoped>
.notifications-inbox {
	inline-size: 100%;
	max-inline-size: 60rem;
	text-align: start;
}

.notifications-inbox__header {
	display: flex;
	flex-wrap: wrap;
	align-items: flex-start;
	justify-content: space-between;
	gap: var(--space-3);
	margin-block-end: var(--space-4);
}

.notifications-inbox__heading {
	display: flex;
	align-items: center;
	gap: var(--space-2);
	min-inline-size: 0;
}

.notifications-inbox__title {
	margin: 0;
	font-family: var(--font-display);
	font-size: var(--text-page-title);
	font-weight: 700;
	color: var(--text-primary);
	line-height: var(--leading-tight);
}

.notifications-inbox__unread {
	display: inline-flex;
	align-items: center;
	justify-content: center;
	min-inline-size: 1.5rem;
	block-size: 1.5rem;
	padding-inline: var(--space-2);
	border-radius: var(--radius-full);
	background: color-mix(in srgb, var(--accent-primary) 14%, transparent);
	color: var(--accent-primary);
	font-size: var(--text-meta-xs);
	font-weight: 700;
}

.notifications-inbox__unread-count {
	font-variant-numeric: tabular-nums;
}

.notifications-inbox__actions {
	display: flex;
	flex-wrap: wrap;
	align-items: center;
	gap: var(--space-1);
}

.inbox-action {
	display: inline-flex;
	align-items: center;
	gap: var(--space-2);
	padding: var(--space-1) var(--space-3);
	border: 1px solid var(--border-subtle);
	border-radius: var(--radius-md);
	background: var(--surface-primary);
	color: var(--text-secondary);
	font-family: var(--font-sans);
	font-size: var(--text-meta-xs);
	font-weight: 600;
	text-decoration: none;
	cursor: pointer;
	transition: border-color var(--transition-fast), color var(--transition-fast), background-color var(--transition-fast);

	&:hover:not(:disabled),
	&:focus-visible {
		border-color: var(--accent-primary);
		color: var(--text-primary);
	}

	&:disabled {
		opacity: 0.5;
		cursor: default;
	}

	&:focus-visible {
		outline: 2px solid var(--accent-primary);
		outline-offset: 2px;
	}
}

.inbox-clear:hover:not(:disabled) {
	border-color: var(--danger);
	color: var(--danger);
}

.inbox-filters {
	display: flex;
	align-items: center;
	gap: var(--space-1);
	margin-block-end: var(--space-2);
	border-block-end: 1px solid var(--border-subtle);
}

.inbox-filter__tab {
	position: relative;
	padding: var(--space-2) var(--space-3);
	border: 0;
	background: transparent;
	color: var(--text-secondary);
	font-family: var(--font-sans);
	font-size: var(--text-meta);
	font-weight: 600;
	cursor: pointer;

	&:hover,
	&:focus-visible {
		color: var(--text-primary);
	}

	&.is-active {
		color: var(--text-primary);

		&::after {
			content: '';
			position: absolute;
			inset-block-end: -1px;
			inset-inline: var(--space-2);
			block-size: 2px;
			border-radius: var(--radius-full);
			background-color: var(--accent-primary);
		}
	}

	&:focus-visible {
		outline: 2px solid var(--accent-primary);
		outline-offset: -2px;
	}
}

.inbox-list {
	display: flex;
	flex-direction: column;
	gap: var(--space-1);
	margin: 0;
	padding: 0;
	list-style: none;
}

.inbox-list__item {
	margin: 0;
}

.inbox-row {
	display: flex;
	align-items: flex-start;
	gap: var(--space-3);
	inline-size: 100%;
	padding: var(--space-3);
	border: 1px solid transparent;
	border-radius: var(--radius-lg);
	background: var(--surface-primary);
	color: var(--text-primary);
	font-family: var(--font-sans);
	text-align: start;
	cursor: pointer;
	transition: border-color var(--transition-fast), background-color var(--transition-fast);

	&:hover,
	&:focus-visible {
		border-color: var(--border-subtle);
		background: var(--surface-elevated);
	}

	&:focus-visible {
		outline: 2px solid var(--accent-primary);
		outline-offset: 2px;
	}

	&.is-unread {
		background: color-mix(in srgb, var(--accent-primary) 4%, var(--surface-primary));
	}
}

.inbox-row__read {
	display: inline-flex;
	align-items: center;
	justify-content: center;
	flex: 0 0 auto;
	inline-size: 0.5rem;
	block-size: 1.5rem;
}

.inbox-row__dot {
	inline-size: 0.5rem;
	block-size: 0.5rem;
	border-radius: var(--radius-full);
	background: var(--accent-primary);
}

.inbox-row__avatar {
	flex: 0 0 auto;
}

.inbox-row__body {
	display: flex;
	flex-direction: column;
	gap: var(--space-1);
	flex: 1;
	min-inline-size: 0;
}

.inbox-row__headline {
	font-size: var(--text-body);
	line-height: var(--leading-normal);
	color: var(--text-primary);
}

.inbox-row__doer {
	font-weight: 700;
	margin-inline-end: var(--space-1);
}

.inbox-row__target {
	display: inline-flex;
	align-items: center;
	gap: var(--space-2);
	min-inline-size: 0;
	color: var(--text-secondary);
	font-size: var(--text-meta);
}

.inbox-row__identifier {
	flex: 0 0 auto;
	font-variant-numeric: tabular-nums;
	font-weight: 600;
}

.inbox-row__target-title {
	min-inline-size: 0;
	overflow: hidden;
	text-overflow: ellipsis;
	white-space: nowrap;
}

.inbox-row__time {
	flex: 0 0 auto;
	color: var(--text-secondary);
	font-size: var(--text-meta-xs);
	white-space: nowrap;
}

.inbox-loading {
	display: flex;
	flex-direction: column;
	gap: var(--space-2);
}

.inbox-loading__row {
	display: flex;
	align-items: center;
	gap: var(--space-3);
	padding: var(--space-3);
	border: 1px solid var(--border-subtle);
	border-radius: var(--radius-lg);
	background: var(--surface-primary);
}

.inbox-load-more {
	inline-size: 100%;
	margin-block-start: var(--space-3);
	padding: var(--space-2);
	border: 1px solid var(--border-subtle);
	border-radius: var(--radius-md);
	background: var(--surface-primary);
	color: var(--text-secondary);
	font-family: var(--font-sans);
	font-size: var(--text-meta);
	font-weight: 600;
	cursor: pointer;

	&:hover:not(:disabled),
	&:focus-visible {
		border-color: var(--accent-primary);
		color: var(--text-primary);
	}

	&:disabled {
		opacity: 0.5;
	}
}

.inbox-empty {
	margin-block-start: var(--space-4);
}

@media screen and (max-width: $tablet) {
	.inbox-row__time {
		display: none;
	}
}
</style>
