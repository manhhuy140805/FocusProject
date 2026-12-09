<template>
	<div class="notifications">
		<slot
			name="trigger"
			toggle-open="() => showNotifications = !showNotifications"
			:has-unread-notifications="unreadNotifications > 0"
		>
			<BaseButton
				class="trigger-button"
				:aria-label="$t('notification.title')"
				:aria-expanded="showNotifications"
				@click.stop="showNotifications = !showNotifications"
			>
				<span class="is-sr-only">{{ $t('notification.title') }}</span>
				<span
					v-if="unreadNotifications > 0"
					class="unread-indicator"
				/>
				<Icon icon="bell" />
			</BaseButton>
		</slot>

		<CustomTransition name="fade">
			<div
				v-if="showNotifications"
				ref="popup"
				class="notifications-list"
			>
				<div class="head">
					<span>{{ $t('notification.title') }}</span>
					<div class="actions">
						<BaseButton
							v-if="notifications.length > 0"
							v-tooltip="$t('notification.clearAll')"
							class="action-link"
							:aria-label="$t('notification.clearAll')"
							@click="clearAll"
						>
							<Icon icon="check-double" />
						</BaseButton>
						<BaseButton
							v-tooltip="$t('notification.subscribeFeed')"
							class="action-link"
							:to="{name: 'user.settings.feeds'}"
							@click="showNotifications = false"
						>
							<span class="is-sr-only">{{ $t('notification.subscribeFeed') }}</span>
							<Icon icon="rss" />
						</BaseButton>
					</div>
				</div>
				<div class="notifications-scroll">
					<div
						v-for="n in notifications"
						:key="n.id"
						class="single-notification"
						:class="{'is-clickable': n.route}"
						@click="to(n)"
					>
						<div
							class="read-indicator"
							:class="{'read': n.read}"
						>
							<span class="is-sr-only">{{ n.read ? $t('notification.read') : $t('notification.unread') }}</span>
						</div>
						<User
							v-if="n.doer"
							:user="n.doer"
							:show-username="false"
							:avatar-size="16"
						/>
						<div class="detail">
							<div>
								<span
									v-if="n.doer"
									class="has-text-weight-bold mie-1"
								>
									{{ n.doerName }}
								</span>
								{{ n.text }}
							</div>
							<span
								v-tooltip="formatDateLong(n.created)"
								class="created"
							>
								{{ formatDisplayDate(n.created) }}
							</span>
						</div>
					</div>
					<XButton
						v-if="inbox.hasNextPage.value"
						variant="tertiary"
						class="mbs-2 is-fullwidth"
						:loading="inbox.isFetchingNextPage.value"
						@click="inbox.fetchNextPage()"
					>
						{{ $t('notification.loadMore') }}
					</XButton>
					<p
						v-if="inbox.isPending.value"
						class="nothing"
					>
						{{ $t('misc.loading') }}
					</p>
					<p
						v-else-if="notifications.length === 0"
						class="nothing"
					>
						{{ $t('notification.none') }}<br>
						<span class="explainer">
							{{ $t('notification.explainer') }}
						</span>
					</p>
				</div>
				<XButton
					v-if="notifications.length > 0 && unreadNotifications > 0"
					variant="tertiary"
					class="mbs-2 is-fullwidth"
					@click="markAllRead"
				>
					{{ $t('notification.markAllRead') }}
				</XButton>
				<RouterLink
					class="view-all"
					:to="{name: 'notifications.index'}"
					@click="showNotifications = false"
				>
					{{ $t('notification.viewAll') }}
				</RouterLink>
			</div>
		</CustomTransition>
	</div>
</template>

<script lang="ts" setup>
import {computed, onMounted, onUnmounted, ref} from 'vue'
import {useRouter, isNavigationFailure, NavigationFailureType} from 'vue-router'
import {useInfiniteQuery} from '@tanstack/vue-query'
import {
	notificationsQuery,
	useMarkNotificationReadMutation,
	useMarkAllNotificationsReadMutation,
	useClearNotificationsMutation,
} from '@/client/queries/notifications'
import {notificationDoer, notificationRoute, notificationText} from '@/helpers/notification'
import {parseDateOrNull} from '@/helpers/parseDateOrNull'
import BaseButton from '@/components/base/BaseButton.vue'
import CustomTransition from '@/components/misc/CustomTransition.vue'
import User from '@/components/misc/User.vue'
import {closeWhenClickedOutside} from '@/helpers/closeWhenClickedOutside'
import {formatDateLong, formatDisplayDate} from '@/helpers/time/formatDate'
import {getDisplayName} from '@/helpers/user'
import {useAuthStore} from '@/stores/auth'
import {useWebSocket} from '@/composables/useWebSocket'
import XButton from '@/components/input/Button.vue'

const {authenticated, isAwaitingFirstConnection} = useWebSocket()
const authStore = useAuthStore()
const router = useRouter()
const inbox = useInfiniteQuery(computed(() => ({
	...notificationsQuery(),
	// A fetch before the socket subscribes would be refetched by the subscribe sweep.
	enabled: !isAwaitingFirstConnection(),
	refetchInterval: authenticated.value ? false : 10_000,
})))
const readMutation = useMarkNotificationReadMutation()
const readAllMutation = useMarkAllNotificationsReadMutation()
const clearMutation = useClearNotificationsMutation()
// A notification arriving between page loads shifts the offsets and repeats a row on the next page.
const loadedNotifications = computed(() => [...new Map((inbox.data.value?.pages ?? [])
	.flatMap(page => page.items)
	.map(n => [n.id, n] as const)).values()])
const notifications = computed(() => loadedNotifications.value.flatMap(n => {
	if (!n.name || !n.id) return []
	const doer = notificationDoer(n)
	return [{
		id: n.id,
		created: n.created,
		doer,
		doerName: getDisplayName(doer),
		text: notificationText(n, authStore.info),
		route: notificationRoute(n),
		read: parseDateOrNull(n.read_at) !== null,
	}]
}))
type NotificationRow = typeof notifications.value[number]
const unreadNotifications = computed(() => notifications.value.filter(n => !n.read).length)
const showNotifications = ref(false)
const popup = ref<HTMLElement | null>(null)

onMounted(() => document.addEventListener('click', hidePopup))
onUnmounted(() => document.removeEventListener('click', hidePopup))

function hidePopup(e: MouseEvent) {
	if (showNotifications.value && popup.value !== null) {
		closeWhenClickedOutside(e, popup.value, () => showNotifications.value = false)
	}
}

async function to(n: NotificationRow) {
	if (!n.route) return
	readMutation.mutate(n.id)
	showNotifications.value = false
	const failure = await router.push(n.route)
	if (isNavigationFailure(failure, NavigationFailureType.duplicated)) router.go(0)
}

function markAllRead() { readAllMutation.mutate() }
function clearAll() { clearMutation.mutate() }
</script>

<style lang="scss" scoped>
.notifications {
	display: flex;

	.trigger-button {
		inline-size: 100%;
		position: relative;
		color: var(--text-secondary);
		border-radius: var(--radius-sm);
		transition: color var(--transition-fast), background-color var(--transition-fast);

		&:hover {
			color: var(--text-primary);
			background-color: var(--surface-elevated);
		}

		&:focus-visible {
			outline: 2px solid var(--accent-primary);
			outline-offset: 2px;
		}
	}

	.unread-indicator {
		position: absolute;
		inset-block-start: 0.75rem;
		inset-inline-end: 0.5rem;
		inline-size: 0.625rem;
		block-size: 0.625rem;

		background: var(--accent-primary);
		border-radius: var(--radius-full);
		border: 2px solid var(--surface-primary);
	}

	.notifications-list {
		position: absolute;
		inset-inline-end: var(--space-4);
		inset-block-start: calc(100% + var(--space-2));
		display: flex;
		flex-direction: column;
		max-block-size: 400px;
		overflow: hidden;

		background: var(--surface-primary);
		color: var(--text-primary);
		border: 1px solid var(--border-subtle);
		inline-size: 360px;
		max-inline-size: calc(100vw - 2rem);
		padding-block: var(--space-3);
		padding-inline: var(--space-2);
		border-radius: var(--radius-lg);
		box-shadow: var(--shadow-lg, var(--shadow-sm));
		font-size: var(--text-meta);
		z-index: var(--z-dropdown, 1000);

		@media screen and (max-width: $tablet) {
			max-block-size: calc(100dvh - 1rem - var(--topbar-height, #{$navbar-height}));
		}

		.notifications-scroll {
			flex: 1 1 auto;
			min-block-size: 0;
			overflow-y: auto;
		}

		.head {
			flex: 0 0 auto;
			font-family: var(--font-display);
			font-size: 1rem;
			font-weight: 700;
			padding-block: var(--space-2);
			padding-inline: var(--space-2);
			border-block-end: 1px solid var(--border-subtle);
			margin-block-end: var(--space-1);
			display: flex;
			align-items: center;
			justify-content: space-between;

			.actions {
				display: flex;
				align-items: center;
				gap: var(--space-2);
			}

			.action-link {
				color: var(--text-secondary);
				border-radius: var(--radius-sm);
				padding: var(--space-1);
				transition: color var(--transition-fast), background-color var(--transition-fast);

				&:hover,
				&:focus-visible {
					color: var(--accent-primary);
					background-color: var(--surface-elevated);
				}

				&:focus-visible {
					outline: 2px solid var(--accent-primary);
					outline-offset: 2px;
				}
			}
		}

		.single-notification {
			display: flex;
			align-items: center;
			padding-block: var(--space-2);
			padding-inline: var(--space-1);
			border-radius: var(--radius-sm);
			transition: background-color var(--transition-fast);

			&.is-clickable {
				cursor: pointer;
			}

			&:hover {
				background: var(--surface-elevated);
			}

			.read-indicator {
				inline-size: 0.375rem;
				block-size: 0.375rem;
				background: var(--accent-primary);
				border-radius: var(--radius-full);
				margin-inline: var(--space-2);
				flex-shrink: 0;

				&.read {
					background: transparent;
				}
			}

			.user {
				display: inline-flex;
				align-items: center;
				inline-size: auto;
				margin-inline: var(--space-2);

				span {
					font-family: var(--font-sans);
				}

				.avatar {
					block-size: 16px;
				}

				img {
					margin-inline-end: 0;
				}
			}

			.created {
				color: var(--text-secondary);
				font-size: var(--text-meta-xs);
			}

			&:last-child {
				margin-block-end: var(--space-1);
			}

			a {
				color: var(--text-primary);
			}
		}

		.view-all {
			flex: 0 0 auto;
			display: block;
			margin-block-start: var(--space-2);
			padding-block: var(--space-2);
			border-block-start: 1px solid var(--border-subtle);
			color: var(--text-secondary);
			font-size: var(--text-meta);
			font-weight: 600;
			text-align: center;
			text-decoration: none;

			&:hover,
			&:focus-visible {
				color: var(--accent-primary);
			}
		}

		.nothing {
			text-align: center;
			padding-block: var(--space-4);
			padding-inline: 0;
			color: var(--text-secondary);

			.explainer {
				font-size: var(--text-meta-xs);
			}
		}
	}
}
</style>
