<template>
	<div class="content home-dashboard">
		<header class="dashboard-header">
			<h1
				v-if="salutation"
				class="dashboard-greeting text-page-title"
			>
				{{ salutation }}
			</h1>
			<p class="dashboard-date">
				{{ formattedCurrentDate }}
			</p>
		</header>

		<Message
			v-if="deletionScheduledAt !== null"
			variant="danger"
			class="dashboard-banner"
		>
			{{
				$t('user.deletion.scheduled', {
					date: formatDisplayDate(deletionScheduledAt),
					dateSince: formatDateSince(deletionScheduledAt),
				})
			}}
			<RouterLink :to="{name: 'user.settings.deletion'}">
				{{ $t('user.deletion.scheduledCancel') }}
			</RouterLink>
		</Message>

		<section
			v-if="hasWritableProject"
			class="dashboard-quick-create"
		>
			<AddTask @tasksAdded="updateTaskKey" />
			<ImportHint v-if="tasksLoaded" />
		</section>
		<ImportHint v-else-if="tasksLoaded" />

		<div
			v-if="authStore.settings.frontend_settings.show_last_viewed !== false && projectHistory.length > 0"
			class="is-max-width-desktop has-text-start mbs-4"
		>
			<h2>{{ $t('home.lastViewed') }}</h2>
			<ProjectCardGrid
				v-cy="'projectCardGrid'"
				:projects="projectHistory"
				:show-even-number-of-projects="true"
			/>
		</div>
		<ShowTasks
			v-if="projectList.hasProjects"
			:key="showTasksKey"
			:label-ids="labelIds"
			class="show-tasks"
			@tasksLoaded="tasksLoaded = true"
			@clearLabelFilter="handleClearLabelFilter"
		/>
	</div>
</template>

<script lang="ts" setup>
import dayjs from 'dayjs'
import {ref, computed, watch} from 'vue'
import {useRoute, useRouter} from 'vue-router'

import Message from '@/components/misc/Message.vue'
import ShowTasks from '@/views/tasks/ShowTasks.vue'
import ProjectCardGrid from '@/components/project/partials/ProjectCardGrid.vue'
import AddTask from '@/components/tasks/AddTask.vue'
import ImportHint from '@/components/home/ImportHint.vue'

import {PERMISSIONS} from '@/constants/permissions'
import {getHistory} from '@/modules/projectHistory'
import {parseDateOrNull} from '@/helpers/parseDateOrNull'
import {parseQuickAddPrefill, QUICK_ADD_PREFILL_PARAMS} from '@/helpers/quickAddPrefill'
import {formatDateSince, formatDisplayDate} from '@/helpers/time/formatDate'
import {useDayjsLanguageSync} from '@/i18n/useDayjsLanguageSync'
import {useDaytimeSalutation} from '@/composables/useDaytimeSalutation'
import {useGlobalNow} from '@/composables/useGlobalNow'

import {useProjects} from '@/composables/useProjects'
import {useAuthStore} from '@/stores/auth'
import {useBaseStore} from '@/stores/base'

const salutation = useDaytimeSalutation()
const dayjsLanguageLoading = useDayjsLanguageSync(dayjs)
const {now} = useGlobalNow()

const formattedCurrentDate = computed(() => {
	// Read dayjsLanguageLoading so the formatted date re-computes once the locale loads.
	void dayjsLanguageLoading.value
	return dayjs(now.value).format('dddd, LL')
})

const authStore = useAuthStore()
const projectList = useProjects()
const route = useRoute()
const router = useRouter()
const baseStore = useBaseStore()

const hasWritableProject = computed(() =>
	projectList.projectsArray.some(
		project =>
			project.id > 0
			&& typeof project.max_permission === 'number'
			&& project.max_permission > PERMISSIONS.READ,
	),
)

watch(() => route.query, query => {
	const prefill = parseQuickAddPrefill(query)
	if (prefill === null) {
		return
	}
	baseStore.setQuickActionsActive(true, prefill)
	// Stripped so a reload doesn't open the dialog again.
	const rest = {...query}
	QUICK_ADD_PREFILL_PARAMS.forEach(param => delete rest[param])
	router.replace({name: 'home', query: rest})
}, {immediate: true})

const projectHistory = computed(() => {
	// If we don't check this, it tries to load the project background right after logging out	
	if(!authStore.authenticated) {
		return []
	}
	
	return getHistory()
		.map(l => projectList.projects[l.id])
		.filter(l => Boolean(l))
})

const tasksLoaded = ref(false)

const deletionScheduledAt = computed(() => parseDateOrNull(authStore.info?.deletion_scheduled_at))

// Extract label IDs from query parameter
const labelIds = computed(() => {
	const labelsParam = route.query.labels
	if (!labelsParam) {
		return undefined
	}
	return Array.isArray(labelsParam) ? labelsParam.filter((id): id is string => id !== null) : [labelsParam]
})

// This is to reload the tasks list after adding a new task through the global task add.
// FIXME: Should use pinia (somehow?)
const showTasksKey = ref(0)

function updateTaskKey() {
	showTasksKey.value++
}

function handleClearLabelFilter() {
	const query = {...route.query}
	delete query.labels
	router.push({
		name: route.name as string,
		query,
	})
}
</script>

<style scoped lang="scss">
.home-dashboard {
	inline-size: 100%;
	max-inline-size: $desktop;
	margin-inline: auto;
	text-align: start;
}

.dashboard-header {
	margin-block-end: var(--space-6);
}

.dashboard-greeting {
	margin-block: 0 var(--space-1);
	color: var(--text-primary);
	font-family: var(--font-display);
	font-size: var(--text-page-title);
	font-weight: 700;
	line-height: var(--leading-tight);
}

.dashboard-date {
	margin-block: 0;
	color: var(--text-secondary);
	font-size: var(--text-body);
	line-height: var(--leading-normal);
}

.dashboard-banner {
	margin-block-end: var(--space-5);
}

.dashboard-quick-create {
	background-color: var(--surface-primary);
	border: 1px solid var(--border-subtle);
	border-radius: var(--radius-lg);
	padding-block: var(--space-4);
	padding-inline: var(--space-5);
	margin-block-end: var(--space-6);
	box-shadow: var(--shadow-sm);
}

.show-tasks {
	margin-block-start: var(--space-8);
}
</style>
