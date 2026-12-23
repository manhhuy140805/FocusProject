<template>
	<Modal
		:enabled="active"
		:overflow="isNewTicketCommand"
		variant="top"
		:aria-label="$t('quickActions.title')"
		@close="closeQuickActions"
	>
		<div
			ref="quickActionsCard"
			class="card quick-actions"
			:class="{'is-quick-add-mode': isQuickAddMode}"
			:style="isQuickAddMode ? {maxHeight: quickEntryMaxHeight + 'px', overflowY: 'auto'} : undefined"
		>
			<div
				class="action-input"
				:class="{'has-active-cmd': selectedCmd !== null}"
			>
				<div
					v-if="selectedCmd !== null"
					class="active-cmd"
				>
					{{ selectedCmd.title }}
				</div>
				<Icon
					v-else-if="!isQuickAddMode"
					icon="search"
					class="action-input-icon"
				/>
				<input
					ref="searchInput"
					v-focus
					:value="query"
					class="input"
					:class="{'is-loading': loading}"
					:placeholder="placeholder"
					@input="updateQuery"
					@keyup="search"
					@keydown.down.prevent="focusFirstResult"
					@keydown.up.prevent="focusLastResult"
					@keyup.prevent.delete="unselectCmd"
					@keydown.prevent.enter="onEnter"
					@keydown.prevent.esc="closeQuickActions"
				>
				<QuickAddMagic
					v-if="isNewTicketCommand"
				/>
				<BaseButton
					:aria-label="$t('misc.closeQuickActions')"
					class="close"
					@click="closeQuickActions"
				>
					<Icon icon="times" />
				</BaseButton>
			</div>

			<div
				v-if="showFilters"
				class="filter-chips"
				role="group"
				:aria-label="$t('quickActions.filters.label')"
			>
				<button
					v-for="chip in filterChips"
					:key="chip.mode"
					type="button"
					class="filter-chip"
					:class="{'is-active': activeFilter === chip.mode}"
					:aria-pressed="activeFilter === chip.mode"
					@click="selectFilter(chip.mode)"
				>
					{{ chip.label }}
				</button>
			</div>

			<div
				v-if="isNewTicketCommand && prefillDescription !== null"
				class="prefill-description"
			>
				<Icon icon="link" />
				<span class="prefill-description-title">{{ prefillDescription.url || prefillDescription.description }}</span>
				<BaseButton
					:aria-label="$t('quickActions.removePrefillDescription')"
					class="prefill-description-remove"
					@click="removePrefillDescription"
				>
					<Icon icon="times" />
				</BaseButton>
			</div>

			<div
				v-if="hintText !== '' && !isNewTicketCommand"
				class="help quick-actions-hint"
			>
				{{ hintText }}
			</div>

			<div
				class="is-sr-only"
				role="status"
				aria-live="polite"
			>
				{{ resultAnnouncement }}
			</div>

			<div
				v-if="selectedCmd === null"
				class="results"
			>
				<div
					v-if="searchSummary !== ''"
					class="search-summary"
				>
					{{ searchSummary }}
				</div>
				<div
					v-for="(r, k) in visibleResults"
					:key="k"
					class="result"
				>
					<span
						class="result-title"
						:class="{'command-group-title': r.type === ACTION_TYPE.CMD}"
					>
						{{ r.title }}
					</span>
					<div class="result-items">
						<BaseButton
							v-for="(i, key) in r.items"
							:key="key"
							:ref="(el: Element | ComponentPublicInstance | null) => setResultRefs(el, k, key)"
							class="result-item-button"
							:class="{'is-strikethrough': isDone(i)}"
							:aria-current="r.type === ACTION_TYPE.CMD && isActiveCommand(i as Command) ? 'true' : undefined"
							@keydown.up.prevent="select(k, key - 1)"
							@keydown.down.prevent="select(k, key + 1)"
							@click.prevent.stop="doAction(r.type, i)"
							@keyup.prevent.enter="doAction(r.type, i)"
							@keydown.prevent.esc="searchInput?.focus()"
						>
							<template v-if="r.type === ACTION_TYPE.LABELS">
								<XLabel :label="i" />
							</template>
							<template v-else-if="r.type === ACTION_TYPE.TICKET">
								<SingleTicketInlineReadonly
									:ticket="i as ITicket"
									:show-project="true"
								/>
								<span
									v-if="isDone(i)"
									class="is-sr-only"
								>{{ $t('ticket.attributes.done') }}</span>
							</template>
							<template v-else-if="r.type === ACTION_TYPE.CMD">
								<Icon
									v-if="(i as Command).icon"
									:icon="(i as Command).icon!"
									class="result-item-icon"
								/>
								<span class="result-item-label">{{ i.title }}</span>
								<Icon
									v-if="isActiveCommand(i as Command)"
									icon="check"
									class="result-item-active-icon"
								/>
							</template>
							<template v-else>
								<span
									v-if="isSavedFilterProject(i as Partial<ProjectResponse>)"
									class="saved-filter-icon icon"
								>
									<Icon icon="filter" />
								</span>
								{{ i.title }}
							</template>
							<span class="is-sr-only">{{ r.typeLabel }}</span>
						</BaseButton>
					</div>
				</div>
				<div
					v-if="visibleResults.length === 0"
					class="no-results"
				>
					{{ $t('quickActions.noResults') }}
				</div>
			</div>

			<div
				v-if="!isQuickAddMode"
				class="shortcut-hints"
			>
				<span class="shortcut-hint">
					<kbd>↑</kbd><kbd>↓</kbd>
					{{ $t('quickActions.shortcuts.navigate') }}
				</span>
				<span class="shortcut-hint">
					<kbd>↵</kbd>
					{{ $t('quickActions.shortcuts.select') }}
				</span>
				<span class="shortcut-hint">
					<kbd>Esc</kbd>
					{{ $t('quickActions.shortcuts.close') }}
				</span>
			</div>
		</div>
	</Modal>
</template>

<script setup lang="ts">
import {type ComponentPublicInstance, computed, ref, watch, watchEffect, onBeforeUnmount} from 'vue'
import {useQuickAddMode} from '@/composables/useQuickAddMode'
import {useI18n} from 'vue-i18n'
import {useRouter} from 'vue-router'
import {parseTicketAddress, ticketRoute} from '@/helpers/ticket'

import {useTickets} from '@/composables/useTickets'
import {useQueries, useQuery} from '@tanstack/vue-query'
import {teamSearchQuery, useCreateTeamMutation} from '@/client/queries/teams'
import type {Team as ITeam} from '@/client/generated'
import {refDebounced} from '@vueuse/core'

import BaseButton from '@/components/base/BaseButton.vue'
import QuickAddMagic from '@/components/tickets/partials/QuickAddMagic.vue'
import XLabel from '@/components/tickets/partials/Label.vue'
import SingleTicketInlineReadonly from '@/components/tickets/partials/SingleTicketInlineReadonly.vue'

import {useBaseStore} from '@/stores/base'
import {useProjects} from '@/composables/useProjects'
import {useCurrentProject} from '@/composables/useCurrentProject'
import {useQuickAddTicket} from '@/composables/useQuickAddTicket'
import {useAuthStore} from '@/stores/auth'
import {useConfigStore} from '@/stores/config'
import {useColorScheme} from '@/composables/useColorScheme'
import {useLabels} from '@/composables/useLabels'
import {useDelayedLoading} from '@/composables/useDelayedLoading'
import {PRO_FEATURE} from '@/constants/proFeatures'
import {quickAddPrefillDescription, type QuickAddPrefill} from '@/helpers/quickAddPrefill'

import {getHistory} from '@/modules/projectHistory'
import {parseTicketText, PREFIXES, PrefixMode} from '@/modules/quickAddMagic'
import {success} from '@/message'

import type {Ticket as ITicket, Label} from '@/client/generated'
import type {IconProp} from '@fortawesome/fontawesome-svg-core'
import {ticketByIndexQuery, type TicketFilterParams} from '@/client/queries/tickets'
import {
	createProjectDraft,
	isSavedFilterProject,
	useCreateProjectMutation,
	type ProjectResponse,
} from '@/client/queries/projects'

const {t} = useI18n({useScope: 'global'})
const router = useRouter()

const baseStore = useBaseStore()
const projectList = useProjects()
const createProjectMutation = useCreateProjectMutation()
const {currentProject: selectedProject} = useCurrentProject()
const {filterLabelsByQuery, getLabelsByExactTitles} = useLabels()
const {createNewTicket} = useQuickAddTicket()
const authStore = useAuthStore()
const configStore = useConfigStore()
const {store: colorScheme, setColorScheme} = useColorScheme()

const {isQuickAddMode} = useQuickAddMode()

type QuickActionItem = Command | ITicket | ProjectResponse | (ITeam & {title: string}) | Label

enum ACTION_TYPE {
	CMD = 'cmd',
	TICKET = 'ticket',
	PROJECT = 'project',
	TEAM = 'team',
	LABELS = 'labels',
}

enum COMMAND_TYPE {
	NEW_TICKET = 'newTicket',
	NEW_PROJECT = 'newProject',
	NEW_TEAM = 'newTeam',
	NAVIGATE = 'navigate',
	THEME = 'theme',
}

enum SEARCH_MODE {
	ALL = 'all',
	TICKETS = 'tickets',
	PROJECTS = 'projects',
	TEAMS = 'teams',
}

const query = ref('')
const selectedCmd = ref<Command | null>(null)
const prefillDescription = ref<Pick<QuickAddPrefill, 'url' | 'description'> | null>(null)
const activeFilter = ref<SEARCH_MODE>(SEARCH_MODE.ALL)

const ticketSearchParams = ref<TicketFilterParams | null>(null)
const ticketQuery = useTickets(
	() => ({params: ticketSearchParams.value ?? {}}),
	{enabled: () => ticketSearchParams.value !== null},
)
const foundTickets = computed(() => ticketSearchParams.value
	? ticketQuery.tickets.value
	: [])

const createTeamMutation = useCreateTeamMutation()

const active = computed(() => baseStore.quickActionsActive)

// A query shaped like a ticket code (CNF-126) resolves directly through the
// by-index endpoint, so the exact ticket can be opened even though the text
// search would never find the identifier inside a title.
const ticketAddress = computed(() => {
	const address = parseTicketAddress(query.value.trim())
	return address?.kind === 'code' ? address : null
})
const ticketTicketQuery = useQuery(computed(() => ({
	...ticketByIndexQuery(
		ticketAddress.value?.projectKey ?? '',
		ticketAddress.value?.index ?? 0,
	),
	enabled: active.value && ticketAddress.value !== null && selectedCmd.value === null,
	meta: {handlesError: true},
})))
const foundTicketTicket = computed(() => ticketTicketQuery.data.value ?? null)


watchEffect(() => {
	if (!active.value) {
		reset()
	}
})

let focusRafId: number | null = null

function closeQuickActions() {
	baseStore.setQuickActionsActive(false)
}

function removePrefillDescription() {
	prefillDescription.value = null
	searchInput.value?.focus()
}

const foundProjects = computed(() => {
	const {project, text, labels, assignees} = parsedQuery.value

	if (project !== null) {
		return projectList.searchProjectAndFilter(project ?? text)
			.filter(p => Boolean(p))
	}

	if (labels.length > 0 || assignees.length > 0) {
		return []
	}

	if (text === '') {
		const history = getHistory()
		return history.map((p) => projectList.projects[p.id])
			.filter(p => Boolean(p))
	}

	return projectList.searchProjectAndFilter(project ?? text)
		.filter(p => Boolean(p))
})

const foundLabels = computed(() => {
	const {labels, text} = parsedQuery.value
	if (text === '' && labels.length === 0) {
		return []
	}

	if (labels.length > 0) {
		return filterLabelsByQuery([], labels[0])
	}

	return filterLabelsByQuery([], text)
})

// FIXME: use fuzzysearch
const foundCommands = computed(() => availableCmds.value.filter((a) =>
	a.title.toLowerCase().includes(query.value.toLowerCase()),
))

interface Result {
	type: ACTION_TYPE
	title: string
	// singular, unlike the plural group heading in `title`: it is announced per item
	typeLabel: string
	items: QuickActionItem[]
}

const commandGroups = computed<Result[]>(() => {
	const createTypes: COMMAND_TYPE[] = [
		COMMAND_TYPE.NEW_TICKET,
		COMMAND_TYPE.NEW_PROJECT,
		COMMAND_TYPE.NEW_TEAM,
	]

	return [
		{
			type: ACTION_TYPE.CMD,
			title: t('quickActions.groups.create'),
			typeLabel: t('quickActions.resultTypes.command'),
			items: foundCommands.value.filter(cmd => createTypes.includes(cmd.type)),
		},
		{
			type: ACTION_TYPE.CMD,
			title: t('quickActions.groups.navigate'),
			typeLabel: t('quickActions.resultTypes.command'),
			items: foundCommands.value.filter(cmd => cmd.type === COMMAND_TYPE.NAVIGATE),
		},
		{
			type: ACTION_TYPE.CMD,
			title: t('quickActions.groups.appearance'),
			typeLabel: t('quickActions.resultTypes.command'),
			items: foundCommands.value.filter(cmd => cmd.type === COMMAND_TYPE.THEME),
		},
	].filter((group) => group.items.length > 0)
})

const results = computed<Result[]>(() => {
	return [
		...commandGroups.value,
		{
			type: ACTION_TYPE.PROJECT,
			title: t('quickActions.projects'),
			typeLabel: t('quickActions.resultTypes.project'),
			items: foundProjects.value,
		},
		{
			type: ACTION_TYPE.TICKET,
			title: t('quickActions.tickets'),
			typeLabel: t('quickActions.resultTypes.ticket'),
			items: foundTicketTicket.value ? [foundTicketTicket.value, ...foundTickets.value] : foundTickets.value,
		},
		{
			type: ACTION_TYPE.LABELS,
			title: t('quickActions.labels'),
			typeLabel: t('quickActions.resultTypes.label'),
			items: foundLabels.value,
		},
		{
			type: ACTION_TYPE.TEAM,
			title: t('quickActions.teams'),
			typeLabel: t('quickActions.resultTypes.team'),
			items: foundTeams.value,
		},
	].filter((i) => i.items.length > 0)
})

const visibleResults = computed<Result[]>(() => results.value.filter((group) => {
	switch (activeFilter.value) {
		case SEARCH_MODE.TICKETS:
			return group.type === ACTION_TYPE.TICKET
		case SEARCH_MODE.PROJECTS:
			return group.type === ACTION_TYPE.PROJECT
		case SEARCH_MODE.TEAMS:
			return group.type === ACTION_TYPE.TEAM
		default:
			return true
	}
}))

function isDone(item: QuickActionItem): boolean {
	return 'done' in item && Boolean(item.done)
}

type CreateCommandType =
	| COMMAND_TYPE.NEW_TICKET
	| COMMAND_TYPE.NEW_PROJECT
	| COMMAND_TYPE.NEW_TEAM

interface Command {
	type: COMMAND_TYPE
	title: string
	placeholder?: string
	icon?: IconProp
	mode?: 'light' | 'dark' | 'auto'
	action: () => Promise<void> | void
}

const commands = computed<Record<CreateCommandType, Command>>(() => ({
	newTicket: {
		type: COMMAND_TYPE.NEW_TICKET,
		title: t('quickActions.cmds.newTicket'),
		placeholder: t('quickActions.newTicket'),
		icon: 'tickets',
		action: newTicket,
	},
	newProject: {
		type: COMMAND_TYPE.NEW_PROJECT,
		title: t('quickActions.cmds.newProject'),
		placeholder: t('quickActions.newProject'),
		icon: 'layer-group',
		action: newProject,
	},
	newTeam: {
		type: COMMAND_TYPE.NEW_TEAM,
		title: t('quickActions.cmds.newTeam'),
		placeholder: t('quickActions.newTeam'),
		icon: 'users',
		action: newTeam,
	},
}))

const canAccessAdmin = computed(() => (
	authStore.info?.is_admin === true &&
	configStore.isProFeatureEnabled(PRO_FEATURE.ADMIN_PANEL)
))

async function navigateTo(name: string) {
	await router.push({name})
}

async function applyTheme(mode: 'light' | 'dark' | 'auto') {
	await setColorScheme(mode)
}

const navCommands = computed<Command[]>(() => {
	const items: Command[] = [
		{
			type: COMMAND_TYPE.NAVIGATE,
			title: t('quickActions.cmds.navigateDashboard'),
			icon: 'calendar',
			action: () => navigateTo('home'),
		},
		{
			type: COMMAND_TYPE.NAVIGATE,
			title: t('quickActions.cmds.navigateUpcoming'),
			icon: 'calendar-alt',
			action: () => navigateTo('tickets.range'),
		},
		{
			type: COMMAND_TYPE.NAVIGATE,
			title: t('quickActions.cmds.navigateProjects'),
			icon: 'layer-group',
			action: () => navigateTo('projects.index'),
		},
		{
			type: COMMAND_TYPE.NAVIGATE,
			title: t('quickActions.cmds.navigateSettings'),
			icon: 'cog',
			action: () => navigateTo('user.settings'),
		},
	]

	if (canAccessAdmin.value) {
		items.push({
			type: COMMAND_TYPE.NAVIGATE,
			title: t('quickActions.cmds.navigateAdmin'),
			icon: 'user',
			action: () => navigateTo('admin.overview'),
		})
	}

	return items
})

const themeCommands = computed<Command[]>(() => [
	{
		type: COMMAND_TYPE.THEME,
		title: t('quickActions.cmds.themeDark'),
		mode: 'dark',
		action: () => applyTheme('dark'),
	},
	{
		type: COMMAND_TYPE.THEME,
		title: t('quickActions.cmds.themeLight'),
		mode: 'light',
		action: () => applyTheme('light'),
	},
	{
		type: COMMAND_TYPE.THEME,
		title: t('quickActions.cmds.themeAuto'),
		mode: 'auto',
		action: () => applyTheme('auto'),
	},
])

function isActiveCommand(cmd: Command): boolean {
	return cmd.type === COMMAND_TYPE.THEME && cmd.mode === colorScheme.value
}

const filterChips = computed<{mode: SEARCH_MODE, label: string}[]>(() => [
	{mode: SEARCH_MODE.ALL, label: t('quickActions.filters.all')},
	{mode: SEARCH_MODE.TICKETS, label: t('quickActions.filters.tickets')},
	{mode: SEARCH_MODE.PROJECTS, label: t('quickActions.filters.projects')},
	{mode: SEARCH_MODE.TEAMS, label: t('quickActions.filters.teams')},
])

const showFilters = computed(() => !isQuickAddMode && selectedCmd.value === null)

function selectFilter(mode: SEARCH_MODE) {
	activeFilter.value = mode
	searchInput.value?.focus()
}

const placeholder = computed(() => selectedCmd.value?.placeholder || t('quickActions.placeholder'))

watch(active, isActive => {
	const prefill = baseStore.quickAddPrefill
	if (!isActive || prefill === null) {
		return
	}
	selectedCmd.value = commands.value.newTicket
	// Quoted so quick add magic leaves a page title like "Plan for tomorrow" alone.
	query.value = prefill.title === '' ? '' : `"${prefill.title}"`
	prefillDescription.value = prefill.url === '' && prefill.description === '' ? null : {url: prefill.url, description: prefill.description}
}, {immediate: true})

const currentProject = computed(() => {
	if (!selectedProject.value || isSavedFilterProject(selectedProject.value)) {
		return null
	}

	return selectedProject.value
})

const searchSummary = computed(() => {
	const searchText = query.value.trim()
	if (searchText === '' || selectedCmd.value !== null || isQuickAddMode) {
		return ''
	}

	const project = currentProject.value?.title
	return project
		? t('quickActions.searchResultsInProject', {query: searchText, project})
		: t('quickActions.searchResults', {query: searchText})
})

const hintText = computed(() => {
	if (selectedCmd.value !== null && currentProject.value !== null) {
		switch (selectedCmd.value.type) {
			case COMMAND_TYPE.NEW_TICKET:
				return t('quickActions.createTicket', {
					title: currentProject.value.title,
				})
			case COMMAND_TYPE.NEW_PROJECT:
				return t('quickActions.createProject')
		}
	}
	const prefixes =
		PREFIXES[authStore.settings.frontend_settings.quick_add_magic_mode] ?? PREFIXES[PrefixMode.Default]
	return t('quickActions.hint', {...prefixes})
})

const availableCmds = computed(() => {
	const createCommands = [
		commands.value.newTicket,
		commands.value.newProject,
		commands.value.newTeam,
	]

	if (isQuickAddMode) {
		return createCommands
	}

	return [
		...createCommands,
		...navCommands.value,
		...themeCommands.value,
	]
})

const parsedQuery = computed(() => parseTicketText(query.value, authStore.settings.frontend_settings.quick_add_magic_mode))

const searchMode = computed(() => {
	if (query.value === '') {
		return SEARCH_MODE.ALL
	}

	const {text, project, labels, assignees} = parsedQuery.value
	if (assignees.length === 0 && text !== '') {
		return SEARCH_MODE.TICKETS
	}

	if (
		assignees.length === 0 &&
		project !== null &&
		text === '' &&
		labels.length === 0
	) {
		return SEARCH_MODE.PROJECTS
	}

	if (
		assignees.length > 0 &&
		project === null &&
		text === '' &&
		labels.length === 0
	) {
		return SEARCH_MODE.TEAMS
	}

	return SEARCH_MODE.ALL
})

const isNewTicketCommand = computed(() => (
	selectedCmd.value !== null &&
	selectedCmd.value.type === COMMAND_TYPE.NEW_TICKET
))

const ticketSearchTimeout = ref<ReturnType<typeof setTimeout> | null>(null)

function searchTickets() {
	if (
		searchMode.value !== SEARCH_MODE.ALL &&
		searchMode.value !== SEARCH_MODE.TICKETS &&
		searchMode.value !== SEARCH_MODE.PROJECTS
	) {
		ticketSearchParams.value = null
		return
	}

	if (selectedCmd.value !== null) {
		return
	}

	if (ticketSearchTimeout.value !== null) {
		clearTimeout(ticketSearchTimeout.value)
		ticketSearchTimeout.value = null
	}

	const {text, project: projectName, labels} = parsedQuery.value

	let filter = ''

	if (projectName !== null) {
		const project = projectList.findProjectByExactname(projectName)
		if (project !== null) {
			filter += ' project = ' + project.id
		}
	}

	if (labels.length > 0) {
		const labelIds = getLabelsByExactTitles(labels)
			.map(label => label.id)
			.filter((id): id is number => typeof id === 'number')
		if (labelIds.length > 0) {
			filter += 'labels in ' + labelIds.join(', ')
		}
	}

	const params: Partial<TicketFilterParams> = {
		q: text,
		// undone tickets first, most relevant first within each group (relevance is
		// only honored on backends that can score the search, see the API docs)
		sort_by: ['done', 'relevance'],
		filter,
	}

	ticketSearchTimeout.value = setTimeout(async () => {
		ticketSearchParams.value = params
	}, 150)
}

const teamSearches = refDebounced(computed(() => parsedQuery.value.assignees), 150)
const teamQueries = useQueries({
	queries: computed(() => active.value && query.value !== '' && selectedCmd.value === null &&
		(searchMode.value === SEARCH_MODE.ALL || searchMode.value === SEARCH_MODE.TEAMS)
		? teamSearches.value.map(search => teamSearchQuery(search)) : []),
})
const foundTeams = computed(() => teamQueries.value.flatMap(result => result.data ?? []).map(team => ({...team, title: team.name ?? ''})))
const teamSearchLoading = computed(() => teamQueries.value.some(result => result.isFetching))
const loading = useDelayedLoading(() =>
	ticketQuery.isFetching.value ||
	ticketTicketQuery.isFetching.value ||
	projectList.isLoading ||
	teamSearchLoading.value || createTeamMutation.isPending.value,
)

// Not v-model: it ignores input during IME composition, and Android keyboards
// compose every word. The query would lag behind and the results re-render
// under the finger once tapping one commits the composition.
function updateQuery(event: Event) {
	query.value = (event.target as HTMLInputElement).value
}

function search() {
	searchTickets()
}

const searchInput = ref<HTMLElement | null>(null)

watchEffect(() => {
	if (active.value) {
		if (isQuickAddMode) {
			selectedCmd.value = commands.value.newTicket
		}

		// The input may not be focusable yet due to:
		// 1. Modal mounts the <dialog> via v-if and then calls showModal() in a
		//    follow-up flush, so v-focus fires while the dialog is still closed
		//    and the focus() call is dropped.
		// 2. In quick-add mode the Electron window isn't visible until
		//    did-finish-load.
		// Retry with rAF until focus actually lands on the input.
		const tryFocus = () => {
			if (!active.value) {
				focusRafId = null
				return
			}
			if (searchInput.value) {
				searchInput.value.focus()
				if (document.activeElement === searchInput.value) {
					focusRafId = null
					return
				}
			}
			focusRafId = requestAnimationFrame(tryFocus)
		}
		focusRafId = requestAnimationFrame(tryFocus)
	} else if (focusRafId !== null) {
		cancelAnimationFrame(focusRafId)
		focusRafId = null
	}
})
const quickActionsCard = ref<HTMLElement | null>(null)

const QUICK_ENTRY_WIDTH = 680
const quickEntryMaxHeight = Math.round(window.screen.availHeight * 0.7)
let resizeObserver: ResizeObserver | null = null

if (isQuickAddMode) {
	watch(quickActionsCard, (el) => {
		resizeObserver?.disconnect()
		if (!el) return
		resizeObserver = new ResizeObserver((entries) => {
			for (const entry of entries) {
				const height = Math.min(
					Math.ceil(entry.borderBoxSize[0].blockSize),
					quickEntryMaxHeight,
				)
				window.quickEntry?.resize?.(QUICK_ENTRY_WIDTH, height)
			}
		})
		resizeObserver.observe(el)
	})

	onBeforeUnmount(() => {
		resizeObserver?.disconnect()
	})
}

async function doAction(type: ACTION_TYPE, item: QuickActionItem) {
	switch (type) {
		case ACTION_TYPE.PROJECT:
			closeQuickActions()
			if (!isQuickAddMode) {
				await router.push({
					name: 'project.index',
					params: {projectId: (item as ProjectResponse).id},
				})
			}
			break
		case ACTION_TYPE.TICKET:
			if (isQuickAddMode) {
				const channel = new BroadcastChannel('vikunja-ticket-updates')
				channel.postMessage({type: 'ticket-created-open', ticketId: (item as ITicket).id})
				channel.close()
				window.quickEntry?.showMainWindow()
			} else {
				await router.push(ticketRoute(item as ITicket))
			}
			closeQuickActions()
			break
		case ACTION_TYPE.TEAM:
			closeQuickActions()
			if (!isQuickAddMode) {
				await router.push({
					name: 'teams.edit',
					params: {id: (item as ITeam).id},
				})
			}
			break
		case ACTION_TYPE.CMD: {
			const cmd = item as Command
			if (
				cmd.type !== COMMAND_TYPE.NEW_TICKET &&
				cmd.type !== COMMAND_TYPE.NEW_PROJECT &&
				cmd.type !== COMMAND_TYPE.NEW_TEAM
			) {
				closeQuickActions()
				await cmd.action()
				break
			}
			query.value = ''
			selectedCmd.value = cmd
			searchInput.value?.focus()
			break
		}
		case ACTION_TYPE.LABELS: {
			const title = item.title ?? ''
			if (/\s/.test(title)) {
				query.value = '*"' + title + '"'
			} else {
				query.value = '*' + title
			}
			searchInput.value?.focus()
			searchTickets()
			break
		}
	}
}

let openTicketAfterCreate = false

function onEnter(event: KeyboardEvent) {
	openTicketAfterCreate = event.ctrlKey || event.metaKey
	doCmd()
}

async function doCmd() {
	if (selectedCmd.value === null && visibleResults.value.length === 1 && visibleResults.value[0].items.length === 1) {
		const result = visibleResults.value[0]
		doAction(result.type, result.items[0])
		openTicketAfterCreate = false
		return
	}

	if (selectedCmd.value === null || query.value === '') {
		openTicketAfterCreate = false
		return
	}

	if (!isQuickAddMode) {
		closeQuickActions()
	}
	await selectedCmd.value.action()
}

async function newTicket() {
	if (!isQuickAddMode) {
		// The global quick actions shortcut is the entry point for the full
		// create-work-item modal; only the Electron quick-add window keeps the
		// one-line inline create.
		baseStore.setCreateTicketActive(true, {
			title: query.value,
			url: prefillDescription.value?.url ?? '',
			description: prefillDescription.value?.description ?? '',
		})
		closeQuickActions()
		return
	}

	let projectId = authStore.settings.default_project_id
	if (currentProject.value?.id && currentProject.value.id > 0) {
		projectId = currentProject.value.id
	}
	const ticket = await createNewTicket({
		title: query.value,
		project_id: projectId,
		description: prefillDescription.value === null ? undefined : quickAddPrefillDescription(prefillDescription.value),
	})
	success({message: t('ticket.createSuccess')})

	const channel = new BroadcastChannel('vikunja-ticket-updates')
	const type = openTicketAfterCreate ? 'ticket-created-open' : 'ticket-created'
	channel.postMessage({type, ticketId: ticket.id})
	channel.close()

	if (openTicketAfterCreate) {
		window.quickEntry?.showMainWindow()
	}

	closeQuickActions()
	openTicketAfterCreate = false
}

async function newProject() {
	const parentProjectId = currentProject.value?.id ?? 0
	const created = await createProjectMutation.mutateAsync(createProjectDraft({
		title: query.value,
		parent_project_id: Math.max(parentProjectId, 0),
	}))
	await router.push({name: 'project.index', params: {projectId: created.id}})
}

async function newTeam() {
	let team
	try {
		team = await createTeamMutation.mutateAsync({name: query.value})
	} catch {
		return
	}
	await router.push({
		name: 'teams.edit',
		params: {id: team.id},
	})
}

type BaseButtonInstance = InstanceType<typeof BaseButton>
const resultRefs = ref<(BaseButtonInstance | null)[][]>([])

function setResultRefs(el: Element | ComponentPublicInstance | null, index: number, key: number) {
	if (resultRefs.value[index] === undefined) {
		resultRefs.value[index] = []
	}

	resultRefs.value[index][key] = el as (BaseButtonInstance | null)
}

function select(parentIndex: number, index: number) {
	if (visibleResults.value.length === 0) {
		return
	}
	if (index < 0 && parentIndex === 0) {
		searchInput.value?.focus()
		return
	}
	if (index < 0) {
		parentIndex--
		if (parentIndex < 0) {
			searchInput.value?.focus()
			return
		}
		index = visibleResults.value[parentIndex].items.length - 1
	}
	let elems: BaseButtonInstance | null | undefined = resultRefs.value[parentIndex]?.[index]
	if (visibleResults.value[parentIndex].items.length === index) {
		elems = resultRefs.value[parentIndex + 1] ? resultRefs.value[parentIndex + 1][0] : undefined
	}
	if (
		typeof elems === 'undefined'
		/* || elems.length === 0 */
	) {
		return
	}
	if (Array.isArray(elems)) {
		elems[0].focus()
		return
	}
	elems?.focus()
}

function focusFirstResult() {
	if (selectedCmd.value !== null) {
		return
	}
	select(0, 0)
}

function focusLastResult() {
	if (selectedCmd.value !== null) {
		return
	}
	const lastGroupIndex = visibleResults.value.length - 1
	if (lastGroupIndex < 0) {
		return
	}
	select(lastGroupIndex, visibleResults.value[lastGroupIndex].items.length - 1)
}

function unselectCmd() {
	if (query.value !== '') {
		return
	}
	selectedCmd.value = null
}

function reset() {
	query.value = ''
	selectedCmd.value = null
	prefillDescription.value = null
	activeFilter.value = SEARCH_MODE.ALL
}

const resultCount = computed(() => visibleResults.value.reduce((total, group) => total + group.items.length, 0))

// Announce the result count to assistive technology, debounced so it doesn't
// fire on every keystroke while the user is still typing.
const resultAnnouncement = ref('')
let announceTimeout: ReturnType<typeof setTimeout> | null = null
watch(resultCount, count => {
	if (!active.value || selectedCmd.value !== null) {
		return
	}
	if (announceTimeout !== null) {
		clearTimeout(announceTimeout)
	}
	announceTimeout = setTimeout(() => {
		resultAnnouncement.value = t('quickActions.results', count)
	}, 300)
})
watch(active, isActive => {
	if (!isActive) {
		resultAnnouncement.value = ''
	}
})
onBeforeUnmount(() => {
	if (announceTimeout !== null) {
		clearTimeout(announceTimeout)
	}
})
</script>

<style lang="scss" scoped>
.quick-actions {
	display: flex;
	flex-direction: column;
	background-color: var(--surface-elevated);
	border: 1px solid var(--border-subtle);
	border-radius: var(--radius-xl);
	box-shadow: var(--shadow-lg);
	color: var(--text-primary);
	overflow: hidden;
	justify-content: flex-start !important;

	&.is-quick-add-mode {
		padding: 0;
		margin: 0;
		border: none;
		border-radius: 0;
		box-shadow: none;
		background-color: var(--surface-primary);
	}
}

.action-input {
	display: flex;
	align-items: center;
	gap: var(--space-2);
	padding-inline: var(--space-4);
	min-block-size: 4rem;
	border-block-end: 1px solid var(--border-subtle);

	.action-input-icon {
		flex: 0 0 auto;
		color: var(--text-secondary);
		font-size: 1.05rem;
	}

	.input {
		flex: 1;
		min-inline-size: 0;
		border: 0;
		background: transparent;
		box-shadow: none;
		padding-inline: 0;
		font-size: 1.25rem;

		&:focus {
			box-shadow: none;
		}

		&::placeholder {
			color: var(--text-secondary);
		}

		@media screen and (max-width: $tablet) {
			padding-inline-end: .25rem;
		}
	}

	&.has-active-cmd .input {
		padding-inline-start: 0;
	}

	.close {
		flex: 0 0 auto;
		padding: 0 1rem 0 .5rem;
		font-size: 1.25rem;

		@media screen and (min-width: $tablet + 1) {
			display: none;
		}
	}
}

.is-quick-add-mode .action-input {
	border-block-end: 0;
}

.active-cmd {
	display: inline-flex;
	flex: 0 0 auto;
	align-items: center;
	max-inline-size: 45%;
	padding: var(--space-1) var(--space-3);
	overflow: hidden;
	border-radius: var(--radius-full);
	background: color-mix(in srgb, var(--accent-primary) 12%, var(--surface-primary));
	color: var(--accent-primary);
	font-size: var(--text-meta);
	font-weight: 600;
	text-overflow: ellipsis;
	white-space: nowrap;
}

.filter-chips {
	display: flex;
	gap: var(--space-1);
	padding: var(--space-2) var(--space-3);
	overflow-x: auto;
	border-block-end: 1px solid var(--border-subtle);
	// Never shrink vertically: the overflow-x above would let the flex column
	// squeeze this row and clip the chips when the dialog hits its height cap.
	flex-shrink: 0;
}

.filter-chip {
	flex: 0 0 auto;
	block-size: 2rem;
	padding-inline: var(--space-4);
	border: 1px solid transparent;
	border-radius: var(--radius-full);
	background: transparent;
	color: var(--text-secondary);
	font-size: var(--text-meta);
	font-weight: 500;
	white-space: nowrap;
	cursor: pointer;
	transition:
		color var(--transition-fast, 120ms ease),
		background-color var(--transition-fast, 120ms ease),
		border-color var(--transition-fast, 120ms ease);

	&:hover {
		background: color-mix(in srgb, var(--accent-primary) 7%, var(--surface-primary));
		color: var(--text-primary);
	}

	&.is-active {
		border-color: color-mix(in srgb, var(--accent-primary) 30%, transparent);
		background: color-mix(in srgb, var(--accent-primary) 14%, var(--surface-primary));
		color: var(--accent-primary);
	}

	&:focus-visible {
		outline: 2px solid var(--accent-primary);
		outline-offset: 1px;
	}
}

.prefill-description {
	display: flex;
	align-items: center;
	gap: .5rem;
	padding: .25rem .5rem .5rem 1rem;
	color: var(--text-secondary);
	font-size: var(--text-meta);
}

.prefill-description-title {
	flex: 1;
	min-inline-size: 0;
	overflow: hidden;
	text-overflow: ellipsis;
	white-space: nowrap;
}

.prefill-description-remove {
	padding: 0 .5rem;
}

.quick-actions-hint {
	padding: var(--space-2) var(--space-4);
	border-block-start: 1px solid var(--border-subtle);
	color: var(--text-secondary);
	font-size: var(--text-meta-xs);
}

.results {
	// On desktop the capped dialog leaves the space and this list scrolls
	// internally, so the outer scrollbar (on the modal layer) never appears.
	// The mobile layout flows uncapped in the page container, so the list
	// keeps its own height bound there.
	flex: 1 1 auto;
	min-block-size: 0;
	inline-size: 100%;
	overflow-y: auto;
	text-align: start;
	color: var(--text-primary);

	@media screen and (min-width: $tablet) {
		max-block-size: none;
	}

	@media screen and (max-width: $tablet) {
		max-block-size: min(60vh, 32rem);
	}
}

.search-summary {
	padding: var(--space-3) var(--space-4) var(--space-1);
	color: var(--text-secondary);
	font-size: var(--text-meta);
	border-block-end: 1px solid var(--border-subtle);
}

.result-title {
	position: sticky;
	inset-block-start: 0;
	z-index: 1;
	display: block;
	padding: var(--space-2) var(--space-4) var(--space-1);
	background: var(--surface-elevated);
	color: var(--text-secondary);
	font-size: var(--text-meta-xs);
	font-weight: 600;
	letter-spacing: .04em;
	text-transform: uppercase;
}

.result-item-button {
	display: flex;
	align-items: center;
	gap: var(--space-2);
	inline-size: 100%;
	border: none;
	border-radius: 0;
	background: transparent;
	box-shadow: none;
	color: var(--text-primary);
	font-family: $family-sans-serif;
	font-size: var(--text-meta);
	font-weight: normal;
	text-align: start;
	text-transform: none;
	padding: .625rem var(--space-4);
	cursor: pointer;

	// Ticket results are chip cards: the chip itself (SingleTicketInlineReadonly)
	// carries the border and the row only frames it.
	&:has(.ticket) {
		padding-block: .375rem;
		padding-inline: var(--space-3);

		:deep(.ticket) {
			inline-size: 100%;
			border: 1px solid var(--border-subtle);
			border-radius: var(--radius-md);
			background: var(--surface-primary);
			transition: border-color var(--transition-fast, 120ms ease);
		}

		&:hover :deep(.ticket),
		&:focus :deep(.ticket),
		&[aria-current='true'] :deep(.ticket) {
			border-color: color-mix(in srgb, var(--accent-primary) 35%, transparent);
		}
	}

	&:focus,
	&:hover {
		background: color-mix(in srgb, var(--accent-primary) 8%, var(--surface-primary));
		box-shadow: none !important;
	}

	&:active {
		background: color-mix(in srgb, var(--accent-primary) 12%, var(--surface-primary));
	}

	.result-item-icon {
		flex: 0 0 auto;
		inline-size: 1rem;
		color: var(--text-secondary);
		font-size: .85rem;
	}

	.result-item-label {
		flex: 1;
		min-inline-size: 0;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}

	.result-item-active-icon {
		flex: 0 0 auto;
		color: var(--accent-primary);
		font-size: .85rem;
	}

	.saved-filter-icon {
		font-size: .75rem;
		inline-size: .75rem;
		margin-inline-end: .25rem;
		color: var(--grey-400)
	}

	&:has(.saved-filter-icon) {
		display: inline-flex;
		align-items: center;
	}
}

.no-results {
	padding: var(--space-6) var(--space-4);
	color: var(--text-secondary);
	font-size: var(--text-meta);
	text-align: center;
}

.shortcut-hints {
	flex-shrink: 0;

	display: flex;
	flex-wrap: wrap;
	gap: var(--space-3);
	padding: var(--space-2) var(--space-4);
	border-block-start: 1px solid var(--border-subtle);
	color: var(--text-secondary);
	font-size: var(--text-meta-xs);
}

.shortcut-hint {
	display: inline-flex;
	align-items: center;
	gap: .35rem;
}

.shortcut-hints kbd {
	display: inline-flex;
	align-items: center;
	justify-content: center;
	min-inline-size: 1.25rem;
	block-size: 1.25rem;
	padding-inline: var(--space-1);
	border: 1px solid var(--border-subtle);
	border-radius: var(--radius-sm);
	background: var(--surface-primary);
	color: var(--text-secondary);
	font-family: var(--font-mono);
	font-size: var(--text-meta-xs);
	line-height: 1;
}
</style>
