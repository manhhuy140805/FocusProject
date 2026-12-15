<template>
	<div
		ref="panelRef"
		class="activity-panel"
	>
		<div
			class="activity-panel__tabs"
			role="tablist"
			:aria-label="tFallback('task.detail.activityPanel', 'Task activity panel')"
		>
			<button
				v-for="tab in tabs"
				:id="`activity-tab-${tab.id}`"
				:key="tab.id"
				type="button"
				role="tab"
				class="activity-panel__tab"
				:class="{'is-active': activeTab === tab.id}"
				:aria-selected="activeTab === tab.id"
				:aria-controls="`activity-panel-${tab.id}`"
				:tabindex="activeTab === tab.id ? 0 : -1"
				@click="activeTab = tab.id"
				@keydown.left.prevent="moveTab(-1)"
				@keydown.right.prevent="moveTab(1)"
			>
				<Icon
					:icon="tab.icon"
					class="activity-panel__tab-icon"
					aria-hidden="true"
				/>
				<span class="activity-panel__tab-label">{{ tab.label }}</span>
				<span
					v-if="tab.count"
					class="activity-panel__count"
				>
					{{ tab.count }}
				</span>
			</button>
		</div>

		<div class="activity-panel__panels">
			<section
				v-show="activeTab === 'activity'"
				id="activity-panel-activity"
				role="tabpanel"
				aria-labelledby="activity-tab-activity"
				class="activity-panel__section activity-panel__section--activity"
			>
				<div class="activity-timeline">
					<div
						v-if="commentsEnabled"
						class="activity-toolbar"
					>
						<div class="activity-toolbar__filter">
							<span class="activity-toolbar__filter-label">
								{{ tFallback('task.detail.activityShowEverything', 'Show everything') }}
							</span>
							<div
								class="activity-subtabs"
								role="group"
								:aria-label="tFallback('task.detail.activityView', 'Activity view')"
							>
								<button
									v-for="view in activityViews"
									:key="view.id"
									type="button"
									class="activity-subtab"
									:class="{'is-active': activityView === view.id}"
									:data-activity-view="view.id"
									:aria-pressed="activityView === view.id"
									@click="activityView = view.id"
								>
									{{ view.label }}
								</button>
							</div>
						</div>
						<button
							type="button"
							class="activity-toolbar__sort"
							:aria-label="sortLabel"
							:aria-pressed="activitySortDesc"
							@click="activitySortDesc = !activitySortDesc"
						>
							{{ sortLabel }}
							<Icon
								icon="chevron-down"
								class="activity-toolbar__sort-icon"
								:class="{'is-ascending': !activitySortDesc}"
								aria-hidden="true"
							/>
						</button>
					</div>

					<div
						v-if="activityView !== 'comments'"
						class="activity-feed-wrap"
					>
						<ol
							v-if="sortedMilestones.length > 0"
							class="activity-feed"
						>
							<li
								v-for="milestone in sortedMilestones"
								:key="milestone.key"
								class="activity-feed__item"
							>
								<span
									v-if="milestone.initials"
									class="activity-feed__avatar"
									aria-hidden="true"
								>{{ milestone.initials }}</span>
								<span
									v-else
									class="activity-feed__icon"
									aria-hidden="true"
								>
									<Icon :icon="milestone.icon" />
								</span>
								<div class="activity-feed__body">
									<time
										:datetime="milestone.datetime"
										:title="milestone.tooltip"
										class="activity-feed__text"
									>
										{{ milestone.label }}
									</time>
									<span class="activity-feed__time">
										{{ milestone.relative }}
									</span>
								</div>
								<span
									v-if="task.is_unread"
									class="activity-feed__unread"
									:title="tFallback('task.detail.activityUnread', 'Unread')"
									aria-hidden="true"
								/>
							</li>
						</ol>
						<p class="activity-panel__note">
							{{ tFallback('task.detail.activityNote', 'Detailed field-change history is not provided by this FocusProject server.') }}
						</p>
					</div>
					<Comments
						v-if="commentsEnabled && activityView !== 'activity'"
						:can-write="canWrite"
						:task-id="task.id ?? 0"
						:project-id="task.project_id ?? 0"
						class="activity-panel__comments"
					/>
				</div>
			</section>

			<section
				v-show="activeTab === 'files'"
				id="activity-panel-files"
				role="tabpanel"
				aria-labelledby="activity-tab-files"
				class="activity-panel__section"
			>
				<div
					v-if="attachmentsEnabled"
					class="attachments activity-panel__attachments"
				>
					<Attachments
						ref="attachmentsRef"
						:edit-enabled="canWrite"
						:task="task"
					/>
				</div>
			</section>

			<section
				v-show="activeTab === 'relations'"
				id="activity-panel-relations"
				role="tabpanel"
				aria-labelledby="activity-tab-relations"
				class="activity-panel__section"
			>
				<RelatedTasks
					:edit-enabled="canWrite"
					:initial-related-tasks="task.related_tasks"
					:project-id="task.project_id ?? 0"
					:show-no-relations-notice="true"
					:task-id="task.id ?? 0"
					mode="relations"
				/>
			</section>

			<section
				v-show="activeTab === 'ai-agent'"
				id="activity-panel-ai-agent"
				role="tabpanel"
				aria-labelledby="activity-tab-ai-agent"
				class="activity-panel__section"
			>
				<EmptyState
					icon="circle-info"
					:title="tFallback('task.detail.aiAgentUnavailable', 'AI Agent integration is not available')"
					:description="tFallback(
						'task.detail.aiAgentUnavailableDescription',
						'This FocusProject server does not provide a native AI Agent execution API, so there are no runs, branches, pull requests, or logs to show. Connect an MCP client to use external agents with your own tooling.',
					)"
				>
					<template #actions>
						<RouterLink
							class="activity-panel__link"
							:to="{name: 'user.settings.mcp'}"
						>
							{{ tFallback('task.detail.aiAgentMcpSettings', 'Open MCP settings') }}
						</RouterLink>
					</template>
				</EmptyState>
			</section>
		</div>
	</div>
</template>

<script setup lang="ts">
import {computed, nextTick, ref, watch} from 'vue'
import {useI18n} from 'vue-i18n'

import type {IconProp} from '@fortawesome/fontawesome-svg-core'
import type {Task as ITask} from '@/client/generated'

import Attachments from '@/components/tasks/partials/Attachments.vue'
import Comments from '@/components/tasks/partials/Comments.vue'
import RelatedTasks from '@/components/tasks/partials/RelatedTasks.vue'
import EmptyState from '@/components/misc/EmptyState.vue'
import Icon from '@/components/misc/Icon'

import {formatDateLong, formatDateSince, formatISO} from '@/helpers/time/formatDate'
import {getDisplayName} from '@/helpers/user'
import {useConfigStore} from '@/stores/config'

type ActivityTab = 'activity' | 'files' | 'relations' | 'ai-agent'
type ActivityView = 'all' | 'activity' | 'comments'

interface TabDefinition {
	id: ActivityTab,
	label: string,
	icon: IconProp,
	count?: number,
}

interface Milestone {
	key: string,
	label: string,
	relative: string,
	datetime: string,
	tooltip: string,
	icon: IconProp,
	initials?: string,
}

const props = defineProps<{
	task: ITask,
	canWrite: boolean,
}>()

const {t, te} = useI18n({useScope: 'global'})
const configStore = useConfigStore()

const panelRef = ref<HTMLElement | null>(null)
const attachmentsRef = ref<InstanceType<typeof Attachments> | null>(null)
const activeTab = ref<ActivityTab>('activity')
const activityView = ref<ActivityView>('all')
// false keeps the reference's oldest-first order ("Newest at the bottom").
const activitySortDesc = ref(false)

const commentsEnabled = computed(() => configStore.task_comments_enabled)
const attachmentsEnabled = computed(() => configStore.task_attachments_enabled)

const attachmentCount = computed(() => props.task.attachments?.length ?? 0)
// Subtasks appear in the Related Tasks tab as well, so they count towards
// the tab badge like any other relation kind.
const relationCount = computed(() => Object.values(props.task.related_tasks ?? {})
	.reduce((total, tasks) => total + (tasks?.length ?? 0), 0))

function tFallback(key: string, fallback: string) {
	return te(key) ? t(key) : fallback
}

const activityViews = computed<{id: ActivityView, label: string}[]>(() => [
	{id: 'all', label: tFallback('task.detail.all', 'All')},
	{id: 'activity', label: tFallback('task.detail.activity', 'Activity')},
	{id: 'comments', label: t('task.comment.title')},
])

const tabs = computed<TabDefinition[]>(() => {
	const items: TabDefinition[] = [{
		id: 'activity',
		label: tFallback('task.detail.activity', 'Activity'),
		icon: 'history',
	}]

	if (attachmentsEnabled.value) {
		items.push({
			id: 'files',
			label: tFallback('task.detail.files', 'Files'),
			icon: 'paperclip',
			count: attachmentCount.value,
		})
	}

	items.push({
		id: 'relations',
		label: t('task.attributes.relatedTasks'),
		icon: 'sitemap',
		count: relationCount.value,
	})

	items.push({
		id: 'ai-agent',
		label: tFallback('task.detail.aiAgent', 'AI Agent'),
		icon: 'circle-info',
	})

	return items
})

const milestones = computed<Milestone[]>(() => {
	const items: Milestone[] = []
	const {created, created_by, updated, done_at} = props.task
	const isRealDate = (value?: string | null) => Boolean(value) && new Date(value as string).getFullYear() > 1

	if (isRealDate(created)) {
		const author = getDisplayName(created_by)
		const initials = author
			.split(/\s+/)
			.filter(Boolean)
			.slice(0, 2)
			.map(part => part[0]?.toUpperCase() ?? '')
			.join('')

		items.push({
			key: 'created',
			label: t('task.detail.activityCreated', [author]),
			relative: formatDateSince(created as string),
			datetime: formatISO(created as string),
			tooltip: formatDateLong(created as string),
			icon: 'plus',
			initials: initials || undefined,
		})
	}

	if (isRealDate(updated)) {
		items.push({
			key: 'updated',
			label: t('task.detail.activityUpdated'),
			relative: formatDateSince(updated as string),
			datetime: formatISO(updated as string),
			tooltip: formatDateLong(updated as string),
			icon: 'pen',
		})
	}

	// A task that is not done can still carry the API's zero-value done_at, which is not an event.
	if (props.task.done && isRealDate(done_at)) {
		items.push({
			key: 'done',
			label: t('task.detail.activityDone'),
			relative: formatDateSince(done_at as string),
			datetime: formatISO(done_at as string),
			tooltip: formatDateLong(done_at as string),
			icon: 'check',
		})
	}

	return items
})

watch(attachmentsEnabled, enabled => {
	if (!enabled && activeTab.value === 'files') {
		activeTab.value = 'activity'
	}
})

const sortedMilestones = computed(() => activitySortDesc.value
	? [...milestones.value].reverse()
	: milestones.value)

const sortLabel = computed(() => activitySortDesc.value
	? tFallback('task.detail.activitySortNewestTop', 'Newest at the top')
	: tFallback('task.detail.activitySortNewestBottom', 'Newest at the bottom'))

watch(() => props.task.id, () => {
	activeTab.value = 'activity'
	activityView.value = 'all'
	activitySortDesc.value = false
})

function moveTab(direction: number) {
	const available = tabs.value
	const currentIndex = available.findIndex(tab => tab.id === activeTab.value)
	const next = available[(currentIndex + direction + available.length) % available.length]
	if (!next) {
		return
	}
	activeTab.value = next.id
	nextTick(() => {
		panelRef.value?.querySelector<HTMLElement>(`#activity-tab-${next.id}`)?.focus()
	})
}

async function openFiles() {
	if (!attachmentsEnabled.value) {
		return
	}
	activeTab.value = 'files'
	await nextTick()
	attachmentsRef.value?.openFilePicker()
}

async function openRelations() {
	activeTab.value = 'relations'
	await nextTick()
	panelRef.value?.querySelector<HTMLElement>('#showRelatedTasksFormButton')?.click()
	// The search field's v-focus runs on mount and does not take focus here: it stays on the action menu item that opened the panel.
	await nextTick()
	panelRef.value?.querySelector<HTMLInputElement>('.task-relation-search-field input')?.focus()
}

defineExpose({
	openFiles,
	openRelations,
})
</script>

<style lang="scss" scoped>
.activity-panel {
	display: flex;
	flex-direction: column;
	min-inline-size: 0;
	min-block-size: 0;
	padding-inline-end: var(--space-4);
}

.activity-panel__tabs {
	display: flex;
	flex-wrap: nowrap;
	gap: var(--space-4);
	padding-block-end: 0;
	border-block-end: 1px solid var(--grey-200);
	margin-block-end: var(--space-3);
	min-inline-size: 0;
	overflow-x: auto;
	scrollbar-width: none;

	&::-webkit-scrollbar {
		display: none;
	}
}

.activity-panel__tab {
	display: inline-flex;
	align-items: center;
	gap: var(--space-1);
	padding: .55rem .35rem;
	border: 0;
	border-block-end: 2px solid transparent;
	border-radius: var(--radius-sm) var(--radius-sm) 0 0;
	margin-block-end: -1px;
	background: transparent;
	// OpenProject tab labels: uppercase, small, semibold.
	color: var(--text-secondary);
	font-size: .8125rem;
	font-weight: 600;
	letter-spacing: .02em;
	line-height: 1.25;
	text-transform: uppercase;
	cursor: pointer;
	white-space: nowrap;
	transition: color var(--transition-fast), border-color var(--transition-fast), background-color var(--transition-fast);

	&:hover,
	&:focus-visible {
		color: var(--text);
		background-color: var(--grey-100);
	}

	&.is-active {
		color: var(--primary);
		background-color: transparent;
		border-block-end-color: var(--primary);
	}
}

.activity-panel__tab-icon {
	font-size: .75rem;
}

.activity-panel__count {
	padding-inline: .35rem;
	border-radius: var(--radius-full);
	background-color: var(--grey-200);
	color: var(--text-muted);
	font-size: var(--text-meta-xs);
	font-weight: 700;
	line-height: 1.4;
}

.activity-panel__tab.is-active .activity-panel__count {
	background-color: var(--primary);
	color: var(--white);
}

.activity-panel__panels {
	flex: 1 1 auto;
	min-inline-size: 0;
	min-block-size: 0;
	display: flex;
	flex-direction: column;
}

.activity-panel__section {
	min-inline-size: 0;
	// Each tab fills the panel and scrolls on its own, so the pinned
	// comment composer never scrolls away.
	flex: 1 1 auto;
	min-block-size: 0;
	overflow-y: auto;
	overscroll-behavior: contain;
}

.activity-panel__section--activity {
	display: flex;
	flex-direction: column;
	overflow: hidden;
}

.activity-timeline {
	flex: 1 1 auto;
	min-block-size: 0;
	display: flex;
	flex-direction: column;
	min-inline-size: 0;
}

.activity-toolbar {
	flex-shrink: 0;
	display: flex;
	flex-wrap: wrap;
	align-items: center;
	justify-content: space-between;
	gap: var(--space-2);
	padding-block-end: var(--space-2);
	margin-block-end: var(--space-1);
	border-block-end: 1px solid var(--border-subtle);
}

.activity-toolbar__filter {
	display: flex;
	flex-wrap: wrap;
	align-items: center;
	gap: var(--space-2);
	min-inline-size: 0;
}

.activity-toolbar__filter-label {
	display: inline-flex;
	align-items: center;
	padding: .125rem .375rem;
	border: 0;
	border-radius: var(--radius-sm);
	background: transparent;
	color: var(--text-muted);
	font-size: var(--text-meta-xs);
	font-weight: 600;
	white-space: nowrap;
}

.activity-toolbar__sort {
	display: inline-flex;
	align-items: center;
	gap: var(--space-1);
	margin-inline-start: auto;
	padding: var(--space-1) var(--space-2);
	border: 1px solid transparent;
	border-radius: var(--radius-md);
	background: transparent;
	color: var(--text-muted);
	font: inherit;
	font-size: var(--text-meta-xs);
	white-space: nowrap;
	cursor: pointer;
	transition: color var(--transition-fast), background-color var(--transition-fast), border-color var(--transition-fast);

	&:hover,
	&:focus-visible {
		color: var(--text);
		background-color: var(--grey-100);
		border-color: var(--border-subtle);
	}
}

.activity-toolbar__sort-icon {
	font-size: .625rem;
	transition: transform var(--transition-fast);

	&.is-ascending {
		transform: rotate(180deg);
	}
}

.activity-subtabs {
	display: inline-flex;
	align-items: center;
	gap: var(--space-1);
	padding: .125rem;
	border: 1px solid var(--border);
	border-radius: var(--radius-full);
	background-color: var(--grey-100);
}

.activity-subtab {
	padding: .125rem var(--space-2);
	border: 0;
	border-radius: var(--radius-full);
	background: transparent;
	color: var(--text-muted);
	font: inherit;
	font-size: var(--text-meta-xs);
	font-weight: 600;
	line-height: 1.4;
	cursor: pointer;
	transition: color var(--transition-fast), background-color var(--transition-fast), box-shadow var(--transition-fast);

	&:hover,
	&:focus-visible {
		color: var(--text);
	}

	&.is-active {
		background-color: var(--surface-primary);
		color: var(--text);
		box-shadow: var(--shadow-xs);
	}
}

.activity-feed-wrap {
	// The activity feed yields space to the comments and scrolls on its
	// own when it grows too tall.
	flex: 0 1 auto;
	min-block-size: 0;
	min-inline-size: 0;
	overflow-y: auto;
}

.activity-feed {
	list-style: none;
	margin: 0;
	padding: 0;
}

.activity-feed__item {
	position: relative;
	display: flex;
	align-items: flex-start;
	gap: var(--space-2);
	padding-block-end: var(--space-2);

	// Timeline rail, drawn between the icon centres.
	&:not(:last-child)::before {
		position: absolute;
		inset-block-start: 1.6rem;
		inset-block-end: 0;
		inset-inline-start: .8rem;
		inline-size: 1px;
		background-color: var(--border);
		content: '';
	}
}

.activity-feed__avatar {
	display: inline-flex;
	align-items: center;
	justify-content: center;
	inline-size: 1.6rem;
	block-size: 1.6rem;
	flex: 0 0 auto;
	border-radius: var(--radius-full);
	background-color: var(--primary);
	color: var(--white);
	font-size: .625rem;
	font-weight: 700;
	letter-spacing: .02em;
	line-height: 1;
	z-index: 1;
}

.activity-feed__unread {
	inline-size: .5rem;
	block-size: .5rem;
	flex: 0 0 auto;
	margin-block-start: .45rem;
	border-radius: var(--radius-full);
	background-color: var(--primary);
}

.activity-feed__icon {
	display: inline-flex;
	align-items: center;
	justify-content: center;
	inline-size: 1.6rem;
	block-size: 1.6rem;
	flex: 0 0 auto;
	border: 1px solid var(--border);
	border-radius: var(--radius-full);
	background-color: var(--surface-primary);
	color: var(--text-muted);
	font-size: .6875rem;
	z-index: 1;
}

.activity-feed__body {
	display: flex;
	flex: 1 1 auto;
	flex-wrap: wrap;
	align-items: baseline;
	gap: var(--space-1) var(--space-2);
	min-inline-size: 0;
	padding-block-start: .15rem;
}

.activity-feed__text {
	color: var(--text);
	font-size: var(--text-meta);
	line-height: var(--leading-normal);
}

.activity-feed__time {
	color: var(--text-muted);
	font-size: var(--text-meta-xs);
	white-space: nowrap;
}

.activity-panel__note {
	margin-block: var(--space-3);
	margin-inline: 0;
	padding: var(--space-2) var(--space-3);
	border-inline-start: 2px solid var(--grey-300);
	border-radius: var(--radius-sm);
	background-color: var(--grey-100);
	color: var(--text-muted);
	font-size: var(--text-meta-xs);
	line-height: var(--leading-normal);
}

.activity-panel__comments {
	padding-block-start: var(--space-2);
}

// The section heading inside the shared comments component acts as a small
// group label in the single activity timeline.
.activity-panel :deep(.comments-heading) {
	margin-block: var(--space-3) var(--space-2);
	color: var(--text-muted);
	font-size: var(--text-meta);
	font-weight: 600;
}

.activity-panel__link {
	display: inline-flex;
	align-items: center;
	padding: var(--space-1) var(--space-3);
	border: 1px solid var(--grey-300);
	border-radius: var(--radius-md);
	color: var(--text);
	font-size: var(--text-meta);
	font-weight: 600;
	text-decoration: none;
	transition: border-color var(--transition-fast), background-color var(--transition-fast);

	&:hover,
	&:focus-visible {
		border-color: var(--primary);
		background-color: var(--grey-100);
	}
}

@media screen and (max-width: $bp-tablet) {
	.activity-panel__tabs {
		gap: var(--space-3);
	}

	.activity-panel__tab {
		padding-block: .5rem;
	}
}

@media screen and (width <= 480px) {
	.activity-panel__tabs {
		flex-wrap: wrap;
		overflow-x: visible;
	}
}
</style>
