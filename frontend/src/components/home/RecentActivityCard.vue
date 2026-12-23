<template>
	<section
		class="recent-activity-card"
		:aria-label="title"
	>
		<header class="recent-activity-card__header">
			<h2 class="recent-activity-card__title">
				{{ title }}
			</h2>
			<span
				v-if="unreadCount > 0"
				class="recent-activity-card__badge"
			>
				{{ unreadCount }}
			</span>
		</header>

		<ErrorState
			v-if="inbox.isError.value"
			:error="inbox.error.value"
			:retrying="inbox.isFetching.value"
			:message="tFallback('home.recentActivity.loadError', 'Could not load recent activity.')"
			compact
			class="recent-activity-card__error"
			@retry="inbox.refetch()"
		/>

		<ul
			v-else-if="inbox.isLoading.value"
			class="recent-activity-card__list recent-activity-card__list--skeleton"
			:aria-label="$t('misc.loading')"
		>
			<li
				v-for="index in 4"
				:key="index"
				class="activity-item activity-item--skeleton"
			>
				<Skeleton
					width="1.5rem"
					height="1.5rem"
					radius="full"
				/>
				<div class="activity-item__content">
					<Skeleton
						width="80%"
						height="0.875rem"
					/>
					<Skeleton
						width="35%"
						height="0.75rem"
					/>
				</div>
			</li>
		</ul>

		<EmptyState
			v-else-if="activities.length === 0"
			icon="bell"
			:title="tFallback('home.recentActivity.emptyTitle', 'No recent activity')"
			:description="$t('notification.explainer')"
			compact
			class="recent-activity-card__empty"
		/>

		<ul
			v-else
			class="recent-activity-card__list"
		>
			<li
				v-for="item in activities"
				:key="item.id"
				class="activity-item"
				:class="{'activity-item--unread': !item.read}"
			>
				<component
					:is="item.route ? 'RouterLink' : 'div'"
					:to="item.route || undefined"
					class="activity-item__row"
					:class="{'activity-item__row--link': Boolean(item.route)}"
					@click="handleItemClick(item)"
				>
					<span
						class="activity-item__status"
						:class="{'activity-item__status--read': item.read}"
					>
						<span class="is-sr-only">
							{{ item.read ? $t('notification.read') : $t('notification.unread') }}
						</span>
					</span>
					<span
						class="activity-item__icon"
						aria-hidden="true"
					>
						<Icon :icon="item.icon" />
					</span>
					<div class="activity-item__content">
						<p class="activity-item__summary">
							<strong
								v-if="item.doer"
								class="activity-item__doer"
							>
								{{ item.doerName }}
							</strong>
							{{ item.text }}
						</p>
						<time
							v-if="item.created"
							:datetime="formatISO(item.created)"
							:title="formatDateLong(item.created)"
							class="activity-item__time"
						>
							{{ formatDateSince(item.created) }}
						</time>
					</div>
				</component>
			</li>
		</ul>
	</section>
</template>

<script setup lang="ts">
import {computed} from 'vue'
import {useI18n} from 'vue-i18n'
import {useInfiniteQuery} from '@tanstack/vue-query'
import type {IconProp} from '@fortawesome/fontawesome-svg-core'
import EmptyState from '@/components/misc/EmptyState.vue'
import ErrorState from '@/components/misc/ErrorState.vue'
import Icon from '@/components/misc/Icon'
import Skeleton from '@/components/misc/Skeleton.vue'
import {
	notificationsQuery,
	useMarkNotificationReadMutation,
} from '@/client/queries/notifications'
import {
	NOTIFICATION_NAMES,
	notificationDoer,
	notificationRoute,
	notificationText,
} from '@/helpers/notification'
import {parseDateOrNull} from '@/helpers/parseDateOrNull'
import {formatDateLong, formatDateSince, formatISO} from '@/helpers/time/formatDate'
import {getDisplayName} from '@/helpers/user'
import {useAuthStore} from '@/stores/auth'
import {useWebSocket} from '@/composables/useWebSocket'

const MAX_ACTIVITY_ITEMS = 6

const ACTIVITY_ICONS: Record<string, IconProp> = {
	[NOTIFICATION_NAMES.TICKET_COMMENT]: ['far', 'comments'],
	[NOTIFICATION_NAMES.TICKET_ASSIGNED]: 'user',
	[NOTIFICATION_NAMES.TICKET_DELETED]: 'trash-alt',
	[NOTIFICATION_NAMES.TICKET_CREATED]: 'plus',
	[NOTIFICATION_NAMES.TICKET_REMINDER]: 'bell',
	[NOTIFICATION_NAMES.TICKET_MENTIONED]: 'exclamation-circle',
	[NOTIFICATION_NAMES.PROJECT_CREATED]: 'layer-group',
	[NOTIFICATION_NAMES.TEAM_MEMBER_ADDED]: 'users',
}

const authStore = useAuthStore()
const {t, te} = useI18n({useScope: 'global'})

function tFallback(key: string, fallback: string) {
	return te(key) ? t(key) : fallback
}

const title = computed(() => tFallback('home.recentActivity.title', 'Recent Activity'))

const {isAwaitingFirstConnection} = useWebSocket()
const inbox = useInfiniteQuery(computed(() => ({
	...notificationsQuery(),
	// A fetch before the socket subscribes would be refetched by the subscribe sweep.
	enabled: authStore.authenticated && !authStore.authLinkShare && !isAwaitingFirstConnection(),
})))

const readMutation = useMarkNotificationReadMutation()

const loadedNotifications = computed(() => [...new Map((inbox.data.value?.pages ?? [])
	.flatMap(page => page.items)
	.map(n => [n.id, n] as const)).values()])

const allActivities = computed(() => loadedNotifications.value.flatMap(n => {
	if (!n.name || !n.id) {
		return []
	}
	const doer = notificationDoer(n)
	return [{
		id: n.id,
		created: n.created,
		doer,
		doerName: getDisplayName(doer),
		text: notificationText(n, authStore.info),
		route: notificationRoute(n),
		read: parseDateOrNull(n.read_at) !== null,
		icon: ACTIVITY_ICONS[n.name] ?? 'history',
	}]
}))

type ActivityItem = typeof allActivities.value[number]

const activities = computed(() => allActivities.value.slice(0, MAX_ACTIVITY_ITEMS))
const unreadCount = computed(() => allActivities.value.filter(item => !item.read).length)

function handleItemClick(item: ActivityItem) {
	if (!item.read && item.route) {
		readMutation.mutate(item.id)
	}
}
</script>

<style scoped lang="scss">
.recent-activity-card {
	background-color: var(--surface-primary);
	border: 1px solid var(--border-subtle);
	border-radius: var(--radius-lg);
	box-shadow: var(--shadow-sm);
	padding-block: var(--space-4);
	padding-inline: var(--space-5);
}

.recent-activity-card__header {
	display: flex;
	align-items: center;
	justify-content: space-between;
	gap: var(--space-3);
	margin-block-end: var(--space-3);
}

.recent-activity-card__title {
	margin: 0;
	font-family: var(--font-display);
	font-size: var(--text-card-title, 1.0625rem);
	font-weight: 700;
	color: var(--text-primary);
	line-height: var(--leading-tight);
}

.recent-activity-card__badge {
	display: inline-flex;
	align-items: center;
	justify-content: center;
	min-inline-size: 1.375rem;
	block-size: 1.375rem;
	padding-inline: var(--space-2);
	border-radius: var(--radius-full);
	background-color: var(--accent-primary);
	color: var(--white);
	font-size: var(--text-meta, 0.75rem);
	font-weight: 700;
	font-variant-numeric: tabular-nums;
}

.recent-activity-card__list {
	margin: 0;
	padding: 0;
	list-style: none;
	display: flex;
	flex-direction: column;
	gap: var(--space-1);
}

.activity-item {
	margin: 0;
}

.activity-item--skeleton {
	display: flex;
	align-items: center;
	gap: var(--space-3);
	padding-block: var(--space-2);
	padding-inline: var(--space-2);
}

.activity-item__row {
	display: flex;
	align-items: flex-start;
	gap: var(--space-3);
	padding-block: var(--space-2);
	padding-inline: var(--space-2);
	border-radius: var(--radius-md);
	color: var(--text-primary);
	text-decoration: none;
	transition: background-color 0.15s ease;

	&--link:hover,
	&--link:focus-visible {
		background-color: var(--surface-elevated);
	}
}

.activity-item__status {
	flex-shrink: 0;
	inline-size: 0.5rem;
	block-size: 0.5rem;
	margin-block-start: 0.4375rem;
	border-radius: var(--radius-full);
	background-color: var(--accent-primary);

	&--read {
		background-color: transparent;
	}
}

.activity-item__icon {
	flex-shrink: 0;
	display: inline-flex;
	align-items: center;
	justify-content: center;
	inline-size: 1.5rem;
	block-size: 1.5rem;
	border-radius: var(--radius-full);
	background-color: var(--surface-elevated);
	color: var(--text-secondary);
	font-size: 0.75rem;
}

.activity-item__content {
	min-inline-size: 0;
	flex: 1;
	display: flex;
	flex-direction: column;
	gap: var(--space-1);
}

.activity-item__summary {
	margin: 0;
	font-size: var(--text-body, 0.875rem);
	line-height: var(--leading-normal);
	color: var(--text-primary);
	overflow-wrap: anywhere;
}

.activity-item__doer {
	font-weight: 600;
	margin-inline-end: var(--space-1);
}

.activity-item__time {
	font-size: var(--text-meta, 0.75rem);
	color: var(--text-secondary);
}
</style>
