<template>
	<div
		ref="ticketViewContainer"
		tabindex="-1"
		class="loader-container ticket-view-container"
		:class="{
			'is-loading': ticketBusy || (!visible && !hasTrashNotice),
		}"
	>
		<div
			v-if="hasTrashNotice"
			class="ticket-view"
		>
			<TicketInTrashNotice
				v-if="trashedTicket"
				:in-trash="trashedTicket"
			/>
			<ProjectInTrashNotice
				v-else-if="trashedProject"
				:in-trash="trashedProject"
			/>
		</div>
		<!-- Loading: skeleton mirroring the detail layout instead of a blank page. -->
		<div
			v-else-if="!visible"
			class="ticket-view ticket-view--skeleton"
			aria-hidden="true"
		>
			<div class="ticket-columns ticket-detail-layout mbs-2 ticket-workspace">
				<div class="workspace-center">
					<Skeleton
						width="11rem"
						height="0.9rem"
						radius="sm"
					/>
					<div class="ticket-view-skeleton__title">
						<Skeleton
							width="2rem"
							height="1.5rem"
							radius="full"
						/>
						<Skeleton
							width="55%"
							height="1.75rem"
							radius="md"
						/>
					</div>
					<div class="details content description">
						<Skeleton
							:lines="4"
							height="0.9rem"
							radius="sm"
						/>
					</div>
				</div>
				<div class="ticket-view-skeleton__side">
					<Skeleton
						v-for="field in 6"
						:key="field"
						height="1.5rem"
						radius="sm"
					/>
				</div>
			</div>
		</div>
		<!-- Removing everything until the ticket is loaded to prevent empty initialization of other components -->
		<div
			v-else
			class="ticket-view"
		>
			<div
				class="ticket-columns ticket-detail-layout mbs-2 ticket-workspace"
			>
				<div class="workspace-center">
					<TicketHeader
						:ticket="ticket"
						:can-write="canWrite"
						:time-tracking-enabled="timeTrackingEnabled"
						@back="goBack()"
						@toggleFavorite="toggleFavorite()"
						@openAttachments="openAttachments()"
						@openRelatedTickets="setRelatedTicketsActive()"
						@openTimeTracking="setFieldActive('timeTracking')"
						@openMoveProject="setFieldActive('moveProject')"
						@duplicate="duplicateCurrentTicket"
						@delete="deleteTicket()"
					/>

					<div
						ref="detailContent"
						class="detail-content"
					>
						<!-- Description -->
						<div class="details content description">
							<Description
								:model-value="ticket"
								:can-write="canWrite"
							/>
						</div>

						<!-- Reactions -->
						<Reactions
							:model-value="ticket.reactions"
							entity-kind="tickets"
							:entity-id="ticket.id"
							class="details d-print-none"
							:disabled="!canWrite"
						/>

						<!-- Subtickets are managed as relations in the right panel's Related Tickets tab. -->



						<!-- Marker element for scroll-to-bottom button visibility -->
						<div
							ref="contentBottomMarker"
							class="content-bottom-marker"
						/>

						<!-- Properties always sit with the description in the same block. -->
						<section class="properties-section">
							<div
								id="ticket-properties-body"
								class="properties-section__body"
							>
								<TicketProperties
									ref="ticketProperties"
									v-model="ticket"
									v-model:color="ticketColor"
									:can-write="canWrite"
									:ticket-busy="ticketBusy"
									:sections="activeSections"
									@save="saveTicket"
									@removeRepeat="removeRepeatAfter"
									@changeProject="changeProject"
									@toggleSubscription="toggleSubscription"
									@fieldRef="setFieldRef"
								>
									<template #time-tracking>
										<div
											v-if="timeTrackingEnabled && activeSections.timeTracking"
											:ref="e => setFieldRef('timeTracking', e)"
											class="content time-tracking"
										>
											<TicketTimeTracking :ticket-id="ticket.id" />
										</div>
									</template>
								</TicketProperties>
							</div>
						</section>
					</div>
				</div>

				<aside
					ref="sidebar"
					class="action-buttons ticket-sidebar"
					:class="{'is-resizing': panelResizing}"
					:style="{'--sidebar-height': `${sidebarHeight}px`, '--activity-panel-current-width': panelWidth ? `${panelWidth}px` : undefined}"
				>
					<div
						class="panel-resizer d-print-none"
						role="separator"
						:aria-orientation="'vertical'"
						:aria-valuenow="panelWidth"
						aria-label="Resize panel"
						@pointerdown="startPanelResize"
					/>
					<div
						class="panel-body"
					>
						<ActivityPanel
							ref="activityPanel"
							:can-write="canWrite"
							:ticket="ticket"
						/>
					</div>
				</aside>
			</div>
		</div>

		<BaseButton
			v-if="showScrollToCommentsButton"
			v-tooltip="$t('ticket.detail.scrollToBottom')"
			class="scroll-to-comments-button d-print-none"
			:aria-label="$t('ticket.detail.scrollToBottom')"
			@click="scrollToBottom"
		>
			<Icon icon="chevron-down" />
		</BaseButton>
	</div>
</template>

<script lang="ts" setup>
import {ref, reactive, computed, watch, nextTick, onBeforeUnmount, onMounted, type ComponentPublicInstance} from 'vue'
import {useRouter, useRoute, onBeforeRouteLeave} from 'vue-router'
import {useI18n} from 'vue-i18n'
import {useDebounceFn, useElementSize, useIntersectionObserver, useMutationObserver} from '@vueuse/core'
import {klona} from 'klona/lite'

import {useTicket} from '@/composables/useTicket'
import {fetchTicketIdByIndex, fetchTicketIdByLegacyIndex} from '@/client/queries/tickets'
import {findCachedTicketIdByKey} from '@/client/queries/ticketCache'
import {useQueryClient} from '@tanstack/vue-query'
import {createTicketDraft, mergeTicket, ticketRoute} from '@/helpers/ticket'

import type {Ticket as ITicket} from '@/client/generated'
import type {ProjectResponse} from '@/client/queries/projects'

import {PERMISSIONS} from '@/constants/permissions'
import {PRO_FEATURE} from '@/constants/proFeatures'
import {SHORTCUTS} from '@/constants/shortcuts'

import BaseButton from '@/components/base/BaseButton.vue'

// partials
import TicketTimeTracking from '@/components/time-tracking/TicketTimeTracking.vue'
import Description from '@/components/tickets/partials/Description.vue'
import ActivityPanel from '@/components/tickets/workspace/ActivityPanel.vue'
import TicketHeader from '@/components/tickets/workspace/TicketHeader.vue'
import TicketProperties, {withAutoEndDate} from '@/components/tickets/workspace/TicketProperties.vue'
import type {TicketPropertyField} from '@/components/tickets/workspace/TicketProperties.vue'
import Reactions from '@/components/input/Reactions.vue'

import {getDefaultProjectView, getProjectViewId} from '@/helpers/projectView'
import {scrollIntoView} from '@/helpers/scrollIntoView'
import {getScrollParent} from '@/helpers/getScrollParent'
import {TICKET_REPEAT_MODES} from '@/types/IRepeatMode'
import {playPopSound} from '@/helpers/playPop'
import {isTypingTarget, matchesKey, parseKey} from '@/helpers/shortcut'
import {ticketLoadErrorAction} from './ticketDetailError'
import TicketInTrashNotice from '@/components/tickets/partials/TicketInTrashNotice.vue'

import ProjectInTrashNotice from '@/components/project/ProjectInTrashNotice.vue'

import {
	useUpdateTicketMutation,
	useDeleteTicketMutation,
	useFavoriteTicketMutation,
	useDuplicateTicketMutation,
	useMarkTicketReadMutation,
} from '@/client/queries/ticketMutations'
import {useProjects} from '@/composables/useProjects'
import {useAuthStore} from '@/stores/auth'
import {useBaseStore} from '@/stores/base'
import {useConfigStore} from '@/stores/config'

import {useTitle} from '@/composables/useTitle'
import {useTicketDetailShortcuts} from '@/composables/useTicketDetailShortcuts'
import {useDelayedLoading} from '@/composables/useDelayedLoading'

import {error, success} from '@/message'
import type {Action as MessageAction} from '@/message'
import {useSetTicketSubscriptionMutation} from '@/client/queries/subscriptions'
import {useRestoreTicketMutation} from '@/client/queries/trash'
import {useFocusAfterRemoval} from '@/composables/useFocusAfterRemoval'
import Skeleton from '@/components/misc/Skeleton.vue'

const props = defineProps<{
	ticketId?: number,
	projectKey?: string,
	index?: number,
	legacy?: boolean,
}>()

const router = useRouter()
const route = useRoute()
const {t} = useI18n({useScope: 'global'})

const projectList = useProjects()
const updateTicket = useUpdateTicketMutation()
const deleteTicketMutation = useDeleteTicketMutation()
const restoreTicketMutation = useRestoreTicketMutation()
const favoriteTicket = useFavoriteTicketMutation()
const duplicateTicket = useDuplicateTicketMutation()
const markTicketRead = useMarkTicketReadMutation()
const subscriptionMutation = useSetTicketSubscriptionMutation()
const ticketMutating = computed(() => [
	updateTicket,
	deleteTicketMutation,
	favoriteTicket,
	duplicateTicket,
	markTicketRead,
].some(mutation => mutation.isPending.value))
const configStore = useConfigStore()
const authStore = useAuthStore()
const timeTrackingEnabled = computed(() => configStore.isProFeatureEnabled(PRO_FEATURE.TIME_TRACKING)
	&& !authStore.isLinkShareAuth)
const baseStore = useBaseStore()

// Tickets addressed by their per-project ticket code (project + index) resolve
// to the numeric id once; the ticket query then works as usual.
const resolvedTicketId = ref<number | null>(null)
const effectiveTicketId = computed(() => props.ticketId ?? resolvedTicketId.value ?? 0)

const ticketQuery = useTicket(
	() => effectiveTicketId.value,
	() => [
		'reactions',
		'is_unread',
		'buckets',
		...(timeTrackingEnabled.value ? ['time_entries_count' as const] : []),
	],
)
const ticket = ref(createTicketDraft())

// Only fields edited here stay local; the rest follows the cache.
function followServerFields(loaded: ITicket) {
	const {priority, percent_done, due_date, start_date, end_date, reminders, repeat_after, repeat_mode} = ticket.value
	ticket.value = {
		...createTicketDraft(klona(loaded)),
		priority,
		percent_done,
		due_date,
		start_date,
		end_date,
		reminders,
		repeat_after,
		repeat_mode,
	}
}

function seedTicket(loaded: ITicket) {
	ticket.value = createTicketDraft(klona(loaded))
	ticketColor.value = ticket.value.hex_color ?? ''
}

const ticketLoadError = computed(() => ticketQuery.error.value ? ticketLoadErrorAction(ticketQuery.error.value) : null)
const trashedTicket = computed(() => ticketLoadError.value?.action === 'inTrash'
	? ticketLoadError.value.inTrash
	: null)
const trashedProject = computed(() => ticketLoadError.value?.action === 'projectInTrash'
	? ticketLoadError.value.inTrash
	: null)
const hasTrashNotice = computed(() => trashedTicket.value !== null || trashedProject.value !== null)
const ticketNotFound = computed(() => hasTrashNotice.value || ticketLoadError.value?.action === 'notFound')
const ticketTitle = computed(() => {
	if (trashedProject.value) return t('trash.title')
	return trashedTicket.value ? t('trash.ticketInTrashTitle') : ticket.value.title
})
useTitle(ticketTitle)


const lastProject = computed(() => {
	const backRoute = router.options.history.state?.back
	if (!backRoute || typeof backRoute !== 'string') {
		return null
	}

	const projectMatch = backRoute.match(/\/projects\/(-?\d+)/)
	if (!projectMatch || !projectMatch[1]) {
		return null
	}

	const id = parseInt(projectMatch[1])

	return projectList.projects[id] ?? null
})

const lastProjectOrTicketProject = computed(() => lastProject.value ?? project.value)

onBeforeRouteLeave(async () => {
	if (ticketNotFound.value) {
		return
	}

	if (!lastProjectOrTicketProject.value) {
		await new Promise<void>((resolve) => {
			const timeout = setTimeout(() => {
				stop()
				resolve()
			}, 5000) // 5 second timeout

			const stop = watch(lastProjectOrTicketProject, (p) => {
				if (p) {
					clearTimeout(timeout)
					stop()
					resolve()
				}
			})
		})
	}

	if (lastProjectOrTicketProject.value) {
		baseStore.setCurrentProjectIfNotSet(lastProjectOrTicketProject.value)
	}
})

// We doubled the ticket color property here because verte does not have a real change property, leading
// to the color property change being triggered when the # is removed from it, leading to an update,
// which leads in turn to a change... This creates an infinite loop in which the ticket is updated, changed,
// updated, changed, updated and so on.
// To prevent this, we put the ticket color property in a separate value which is set to the ticket color
// when it is saved and loaded.
const ticketColor = ref('')

// Used to avoid flashing of empty elements if the ticket content is not yet loaded.
const visible = ref(false)

const project = computed(() => projectList.projects[ticket.value.project_id ?? 0])

const projectRoute = computed(() => ({
	name: 'project.index',
	params: {projectId: ticket.value.project_id},
	hash: route.hash,
}))

const canWrite = computed(() => (
	(ticketQuery.ticket.value?.max_permission ?? 0) > PERMISSIONS.READ
))

const PANEL_WIDTH_STORAGE_KEY = 'vikunja-ticket-panel-width'
const PANEL_WIDTH_MIN = 280
const PANEL_WIDTH_DEFAULT = 360

const panelWidth = ref<number | undefined>(readPanelWidth())
const panelResizing = ref(false)

function readPanelWidth() {
	try {
		const stored = Number(window.localStorage.getItem(PANEL_WIDTH_STORAGE_KEY))
		return Number.isFinite(stored) && stored >= PANEL_WIDTH_MIN ? stored : undefined
	} catch {
		return undefined
	}
}

function startPanelResize(event: PointerEvent) {
	const asideEl = sidebar.value
	if (!asideEl) return
	event.preventDefault()
	panelResizing.value = true
	const workspaceEl = asideEl.parentElement
	const workspaceRight = workspaceEl?.getBoundingClientRect().right ?? window.innerWidth
	const workspaceWidth = workspaceEl?.getBoundingClientRect().width ?? window.innerWidth

	function onMove(moveEvent: PointerEvent) {
		const width = workspaceRight - moveEvent.clientX
		// Keep a readable center column: never take more than half the row.
		const max = Math.max(PANEL_WIDTH_MIN, Math.floor(workspaceWidth / 2))
		panelWidth.value = Math.min(max, Math.max(PANEL_WIDTH_MIN, Math.round(width)))
	}

	function onEnd() {
		panelResizing.value = false
		window.removeEventListener('pointermove', onMove)
		window.removeEventListener('pointerup', onEnd)
		try {
			if (panelWidth.value && panelWidth.value !== PANEL_WIDTH_DEFAULT) {
				window.localStorage.setItem(PANEL_WIDTH_STORAGE_KEY, String(panelWidth.value))
			} else {
				window.localStorage.removeItem(PANEL_WIDTH_STORAGE_KEY)
			}
		} catch {
			// Persistence is a nice-to-have; private browsing disables localStorage
		}
	}

	window.addEventListener('pointermove', onMove)
	window.addEventListener('pointerup', onEnd)
}

async function scrollToHeading() {
	scrollIntoView(ticketViewContainer.value?.querySelector<HTMLElement>('.ticket-header'))
}

const activityPanel = ref<InstanceType<typeof ActivityPanel> | null>(null)

const ticketViewContainer = ref<HTMLElement | null>(null)
const detailContent = ref<HTMLElement | null>(null)
useFocusAfterRemoval(() => hasTrashNotice.value, () => ticketViewContainer.value)
const scrollContainer = ref<HTMLElement | null>(null)
const contentBottomMarker = ref<HTMLElement | null>(null)
const bottomMarkerVisible = ref(true)
const isScrollable = ref(false)

function resolveScrollContainer() {
	// Null after unmount; deferred callers must not fall back to `document` then.
	if (!ticketViewContainer.value) {
		return
	}

	// The redesigned layout scrolls inside the center column's content
	// region instead of the page, so track that element directly.
	scrollContainer.value = detailContent.value ?? getScrollParent(ticketViewContainer.value)
}

function updateScrollable() {
	const scroller = scrollContainer.value
	if (!scroller) {
		isScrollable.value = false
		return
	}

	isScrollable.value = scroller.scrollHeight > scroller.clientHeight + 1
}

const showScrollToCommentsButton = computed(() => {
	return isScrollable.value && !bottomMarkerVisible.value
})

function scrollToBottom() {
	if (!contentBottomMarker.value) {
		return
	}

	contentBottomMarker.value.scrollIntoView({
		behavior: 'smooth',
		block: 'end',
		inline: 'nearest',
	})
}

useIntersectionObserver(
	contentBottomMarker,
	([entry]) => {
		bottomMarkerVisible.value = entry?.isIntersecting ?? true
	},
	{threshold: 0.1},
)

const debouncedMutationHandler = useDebounceFn(async () => {
	await nextTick()
	resolveScrollContainer()
	updateScrollable()
}, 100)

useMutationObserver(
	ticketViewContainer,
	debouncedMutationHandler,
	{subtree: true, childList: true},
)
onBeforeUnmount(() => debouncedMutationHandler.cancel())

const {height: scrollContainerHeight} = useElementSize(scrollContainer)

const sidebar = ref<HTMLElement | null>(null)
const {height: sidebarHeight} = useElementSize(sidebar, undefined, {box: 'border-box'})
watch(scrollContainerHeight, () => updateScrollable())

onMounted(async () => {
	await nextTick()
	resolveScrollContainer()
	updateScrollable()
})

const queryClient = useQueryClient()

const ticketBusy = useDelayedLoading(() => ticketQuery.isFetching.value || ticketMutating.value)


type FieldType =
	| 'assignees'
	| 'color'
	| 'dueDate'
	| 'labels'
	| 'moveProject'
	| 'priority'
	| 'reminders'
	| 'startDate'
	| 'timeTracking'

type SectionType = 'moveProject' | 'timeTracking'

const activeSections: Record<SectionType, boolean> = reactive({
	moveProject: false,
	timeTracking: false,
})

// Only reveals sections: a save must not hide one the user just opened.
function revealSectionsWithData() {
	activeSections.timeTracking ||= (ticket.value.time_entries_count ?? 0) > 0
}

function resetSections() {
	for (const section of Object.keys(activeSections) as SectionType[]) {
		activeSections[section] = false
	}
	revealSectionsWithData()
}

// Resolution of ticket-code addresses (/tickets/PROJ-97). Re-runs whenever the
// address changes: navigating from one ticket to another reuses this
// component, so the id has to be resolved again. After the id is known the
// regular ticket query takes over; failures mirror the by-id error handling
// (missing tickets go to the not-found page).
watch(
	() => [props.projectKey, props.index, props.legacy] as const,
	async ([projectKey, index, legacy]) => {
		if (!projectKey || !index || props.ticketId) {
			return
		}
		// The caches come first for current addresses: a ticket opened right before
		// (for example a canonicalization replace away from its legacy numeric
		// address) is already known, and trashed projects' read endpoints 404 so the
		// API could not resolve those addresses at all. Legacy ticket-code addresses
		// must bypass the cache because indexes were renumbered and the same index
		// now points at a different ticket.
		if (!legacy) {
			const cachedId = findCachedTicketIdByKey(queryClient, projectKey, index)
			if (cachedId !== undefined) {
				resolvedTicketId.value = cachedId
				return
			}
		}
		try {
			resolvedTicketId.value = legacy
				? await fetchTicketIdByLegacyIndex(projectKey, index)
				: await fetchTicketIdByIndex(projectKey, index)
		} catch (e) {
			const action = ticketLoadErrorAction(e)
			if (action?.action === 'notFound') {
				router.replace({name: 'not-found'})
				return
			}
			error(e)
		}
	},
	{immediate: true},
)

// Every address canonicalizes to /projects/<projectId>/tickets/<ticketNumber>
// once the ticket is known, so copied or shared links always carry the
// unambiguous project-scoped form.
watch(
	() => ticketQuery.ticket.value,
	loaded => {
		if (!loaded?.id) {
			return
		}
		const target = ticketRoute(loaded)
		const targetParams = (target.params ?? {}) as Record<string, unknown>
		if (target.name === 'ticket.detail.project') {
			if (route.name === 'ticket.detail.project'
				&& String(route.params.projectId ?? '') === String(targetParams.projectId)
				&& String(route.params.index ?? '') === String(targetParams.index)) {
				return
			}
		} else if (route.name === target.name && String(route.params.id ?? '') === String(targetParams.id)) {
			return
		}
		router.replace({...target, query: route.query, hash: route.hash})
	},
)

watch(ticketQuery.ticket, async (loaded, previous) => {
	if (!loaded) return
	if (loaded.id !== previous?.id) {
		seedTicket(loaded)
		resetSections()
	} else {
		followServerFields(loaded)
		revealSectionsWithData()
	}
	if (loaded.is_unread) markTicketRead.mutateAsync(loaded.id).catch(() => {})
	if (lastProject.value) baseStore.setCurrentProjectIfNotSet(lastProject.value)
	await nextTick()
	if (loaded.id !== previous?.id) scrollToHeading()
	resolveScrollContainer()
	updateScrollable()
	visible.value = true
}, {immediate: true})
watch(ticketLoadError, loadError => {
	switch (loadError?.action) {
		case 'notFound':
			router.replace({name: 'not-found'})
			break
		case 'report':
			error(ticketQuery.error.value)
			visible.value = true
			break
	}
})

const ticketProperties = ref<InstanceType<typeof TicketProperties> | null>(null)

const activeFieldElements: { [id in FieldType]: HTMLElement | null } = reactive({
	assignees: null,
	color: null,
	dueDate: null,
	labels: null,
	moveProject: null,
	priority: null,
	reminders: null,
	startDate: null,
	timeTracking: null,
})

function setFieldRef(name: FieldType, e: Element | ComponentPublicInstance | null) {
	const element = e instanceof Element ? e : e?.$el
	activeFieldElements[name] = element instanceof HTMLElement ? element : null
}

const FOCUSABLE = 'input, select, textarea, button, [tabindex]:not([tabindex="-1"])'

const propertyFields: FieldType[] = [
	'assignees',
	'color',
	'dueDate',
	'labels',
	'moveProject',
	'priority',
	'reminders',
	'startDate',
]

function isPropertyField(name: FieldType): name is TicketPropertyField {
	return propertyFields.includes(name)
}

function setFieldActive(fieldName: FieldType) {
	// Labels double as the work package type: the keyboard shortcut jumps to
	// the type combobox in the header instead of a properties row.
	if (fieldName === 'labels') {
		nextTick(() => document.getElementById('ticket-detail-type-trigger')?.focus())
		return
	}

	if (fieldName in activeSections) {
		activeSections[fieldName as SectionType] = true
	}
	nextTick(() => {
		if (isPropertyField(fieldName)) {
			ticketProperties.value?.focusField(fieldName)
			return
		}

		const el: HTMLElement | null = activeFieldElements[fieldName]

		if (!el) {
			return
		}

		// Multiselect's tabindex=-1 root forwards focus to its search input.
		const focusable = el.matches(`[tabindex], ${FOCUSABLE}`) ? el : el.querySelector<HTMLElement>(FOCUSABLE)
		focusable?.focus()

		scrollIntoView(el)
	})
}

// v-shortcut only clicks; these need focus, or live in the closed actions menu.
const fieldShortcuts = ([
	[SHORTCUTS.ticketDetail.labels, () => setFieldActive('labels')],
	[SHORTCUTS.ticketDetail.priority, () => setFieldActive('priority')],
	[SHORTCUTS.ticketDetail.color, () => setFieldActive('color')],
	[SHORTCUTS.ticketDetail.assignees, () => setFieldActive('assignees')],
	[SHORTCUTS.ticketDetail.dueDate, () => setFieldActive('dueDate')],
	[SHORTCUTS.ticketDetail.reminder, () => setFieldActive('reminders')],
	[SHORTCUTS.ticketDetail.attachments, () => openAttachments()],
	[SHORTCUTS.ticketDetail.relatedTickets, () => setRelatedTicketsActive()],
	[SHORTCUTS.ticketDetail.moveProject, () => setFieldActive('moveProject')],
	[SHORTCUTS.ticketDetail.delete, () => deleteTicket()],
] as const).map(([key, run]) => [parseKey(key), run] as const)

function handleFieldShortcut(event: KeyboardEvent) {
	if (!canWrite.value || event.defaultPrevented || event.repeat || event.isComposing || isTypingTarget(event)) {
		return
	}
	for (const [parsed, run] of fieldShortcuts) {
		if (matchesKey(event, parsed)) {
			event.preventDefault()
			run()
			return
		}
	}
}

onMounted(() => document.addEventListener('keydown', handleFieldShortcut))
onBeforeUnmount(() => document.removeEventListener('keydown', handleFieldShortcut))

async function openAttachments() {
	await nextTick()
	await activityPanel.value?.openFiles()
}

async function saveTicket(
	currentTicket: ITicket | null = null,
	undoCallback?: () => void,
) {
	if (currentTicket === null) {
		currentTicket = klona(ticket.value)
	}

	if (!canWrite.value) {
		return
	}

	currentTicket.hex_color = ticketColor.value
	currentTicket = withAutoEndDate(currentTicket)

	seedTicket(mergeTicket(ticket.value, await updateTicket.mutateAsync({...currentTicket, id: currentTicket.id!})))
	revealSectionsWithData()

	let actions: MessageAction[] = []
	if (undoCallback) {
		actions = [{
			title: t('ticket.undo'),
			callback: undoCallback,
		}]
	}
	success({message: t('ticket.detail.updateSuccess')}, actions)
}

useTicketDetailShortcuts({
	ticket: () => ticket.value,
	ticketTitle: () => ticketTitle.value,
	onSave: saveTicket,
	onToggleDone: toggleTicketDone,
	onDoneAndBack: markDoneAndGoBack,
})

async function deleteTicket() {
	const id = ticket.value.id!
	const projectId = ticket.value.project_id
	let viewId: number | undefined
	try {
		const destinationProject = await projectList.loadProject(projectId)
		const view = destinationProject.views.find(view => view.id === getProjectViewId(projectId))
			?? getDefaultProjectView(destinationProject.views, authStore.settings.frontend_settings.default_view)
		viewId = view?.id
		await deleteTicketMutation.mutateAsync(id)
	} catch {
		return
	}
	await router.push(viewId
		? {
			name: 'project.view',
			params: {
				projectId,
				viewId,
			},
		}
		: {
			name: 'project.index',
			params: {projectId},
		})
	success({message: t('ticket.detail.deleteSuccess')}, [{
		title: t('ticket.undo'),
		callback: () => restoreTicketMutation.mutate(id),
	}], {takeFocus: true})
}

async function toggleTicketDone() {
	const newTicket = {
		...ticket.value,
		done: !ticket.value.done,
	}

	if (newTicket.done) {
		playPopSound()
	}

	await saveTicket(
		newTicket,
		toggleTicketDone,
	)
}

async function markDoneAndGoBack() {
	if (!canWrite.value || ticket.value.done) {
		return
	}

	// Keydown handlers bypass Vue's errorHandler, so surface save errors here.
	try {
		await toggleTicketDone()
	} catch (e) {
		error(e)
		return
	}
	goBack()
}

function goBack() {
	if (lastProject.value) {
		router.back()
		return
	}
	router.push(projectRoute.value)
}

async function changeProject(project: ProjectResponse | null) {
	if (project === null) {
		return
	}
	await saveTicket({
		...ticket.value,
		project_id: project.id,
	})
	baseStore.setCurrentProject(project)
}

function toggleSubscription(subscribed: boolean) {
	if (subscriptionMutation.isPending.value) return
	subscriptionMutation.mutate({ticketId: ticket.value.id!, subscribed})
}

async function toggleFavorite() {	await favoriteTicket.mutateAsync({...ticket.value, id: ticket.value.id!})
}

async function duplicateCurrentTicket() {
	const duplicatedTicket = await duplicateTicket.mutateAsync(ticket.value.id!)
	if (duplicatedTicket) {
		success({message: t('ticket.detail.duplicateSuccess')})
		router.push(ticketRoute(duplicatedTicket))
	}
}

async function removeRepeatAfter() {
	ticket.value.repeat_after = 0
	ticket.value.repeat_mode = TICKET_REPEAT_MODES.REPEAT_MODE_DEFAULT
	await saveTicket()
}

async function setRelatedTicketsActive() {
	await nextTick()
	await activityPanel.value?.openRelations()
}
</script>

<style lang="scss" scoped>
.ticket-view--skeleton {
	.ticket-view-skeleton__title {
		display: flex;
		align-items: center;
		gap: var(--space-3, .75rem);
		margin-block: var(--space-3, .75rem);
	}

	.ticket-view-skeleton__side {
		display: flex;
		flex-direction: column;
		gap: var(--space-3, .75rem);
	}

	.details.description {
		padding: 0;
	}

	// The skeleton mimics the workspace grid without the interactive panel.
	.ticket-workspace {
		@media screen and (min-width: $tablet) {
			grid-template-columns: calc(200% / 3 - .5rem) minmax(0, 1fr);
			grid-template-areas: 'center sidebar';
			column-gap: 1.5rem;
		}

		.ticket-view-skeleton__side {
			grid-area: sidebar;
		}
	}
}

.ticket-view-container {
	// simulate sass lighten($primary, 30) by increasing lightness 30% to 73%
	--primary-light: hsla(var(--primary-h), var(--primary-s), 73%, var(--primary-a));
	padding-block-end: 0;

	@media screen and (min-width: $desktop) {
		padding-block-end: 1rem;
	}

	// Full-page ticket detail on desktop becomes a fixed-height shell: the
	// global header and the project sidebar stay put while the work package
	// content and the detail panel scroll independently. contain: paint also
	// keeps floating editor popups from spilling into the page scroll area.
	@media screen and (min-width: $bp-laptop) {
		// Fill exactly the space below the global header (the app content's
		// top padding above is the header height itself), so the page itself
		// never scrolls.
		// Fill the space between the header-height top padding and the 20px
		// bottom padding, so the page itself never scrolls.
		block-size: calc(100dvh - var(--topbar-height, #{$navbar-height}) - 1.25rem);
		padding-block-end: 0;
		contain: paint;
	}
}

.ticket-view {
	padding-block-start: 1rem;
	padding-inline: .5rem;
	background-color: var(--site-background);

	// Breathe on the left from desktop up, matching the page-level
	// padding-inline of the other views; the right edge stays tight so the
	// detail panel keeps its full-bleed look.
	@media screen and (min-width: $desktop) {
		padding: 1rem;
		padding-inline-start: var(--space-6);
	}

	@media screen and (min-width: $bp-laptop) {
		block-size: 100%;
		display: flex;
		flex-direction: column;
		// The app content's header-height top padding is the only outer
		// spacing; the shell spans the full width and depth below the header.
		padding: 0;
		padding-inline-start: var(--space-6);
	}
}

.ticket-view * {
	transition: opacity 50ms ease;
}

.is-loading .ticket-view * {
	opacity: 0;
}

h2 .button {
	vertical-align: middle;
}

.icon.is-grey {
	color: var(--grey-400);
}

.details {
	padding-block-end: 0.75rem;
	margin-block-end: 0;
}

:deep(.details),
:deep(.heading) {
	.input:not(.has-defaults),
	.textarea,
	.select:not(.has-defaults) select {
		cursor: pointer;
		transition: all $transition-duration;

		&::placeholder {
			color: var(--text-light);
			opacity: 1;
			font-style: italic;
		}

		&:not(:disabled) {
			&:hover,
			&:active,
			&:focus {
				background: var(--scheme-main);
				border-color: var(--border);
				cursor: text;
			}

			&:hover,
			&:active {
				cursor: text;
				border-color: var(--link)
			}
		}
	}

	.select:not(.has-defaults):after {
		opacity: 0;
	}

	.select:not(.has-defaults):hover:after {
		opacity: 1;
	}
}


.ticket-columns {
	display: grid;
	grid-template-areas: "center" "sidebar";

	// The wrapper stays transparent, so the grid areas place its children
	// directly and the modal layout is unchanged.
	.workspace-center {
		grid-area: center;
		display: flex;
		flex-direction: column;
		min-inline-size: 0;
	}

	.panel-body {
		min-inline-size: 0;
	}

	&:not(.ticket-workspace) {
		@media screen and (min-width: $tablet) {
			// Same widths as Bulma's is-two-thirds / is-one-third columns.
			grid-template-columns: calc(200% / 3 - .5rem) minmax(0, 1fr);
			grid-template-areas: "center sidebar";
			column-gap: 1.5rem;
		}
	}
}

.ticket-header {
	min-inline-size: 0;
}

.detail-content {
	min-inline-size: 0;

	// Completes the header's 16px row rhythm: status row to description.
	padding-block-start: 1rem;
}

.properties-section {
	border-block-end: 1px solid var(--border-subtle);

	.ticket-section-title {
		margin-block-end: var(--space-2, .5rem);
	}
}

.properties-section__body {
	padding-block: var(--space-2, .5rem) var(--space-4, 1rem);
}

.ticket-sidebar {
	grid-area: sidebar;
	container: ticket-sidebar / inline-size;

	--sidebar-top: #{$navbar-height + 1.5rem};

	// A sidebar taller than the viewport gets a negative offset, so it sticks once its bottom is in view.
	// Full-page mode stacks the panel below the tablet breakpoint, where sticky would cover the content.
	.ticket-columns:not(.ticket-workspace) & {
		@media screen and (min-width: $tablet) {
			position: sticky;
			inset-block-start: min(var(--sidebar-top), calc(100dvh - var(--sidebar-height, 0px) - 1rem));
			align-self: flex-start;
		}
	}

	@media screen and (max-width: $tablet), print {
		padding-block: .75rem;
	}
}

// OpenProject-style detail shell: a wide reading column on the left and a
// tabbed collaboration panel on the right. Both columns can shrink, so nothing
// forces a horizontal scrollbar at narrow widths.
.ticket-detail-layout {
	min-inline-size: 0;
	overflow-x: clip;

	.workspace-center,
	.ticket-sidebar {
		min-inline-size: 0;
	}

	.detail-content {
		min-inline-size: 0;
	}
}

// Three-region Ticket Workspace for the full-page /tickets/:id view: the global
// Navigation (region 1) is rendered by ContentAuth, region 2 is the flexible
// center, region 3 the independently scrollable right panel.
// Below $bp-laptop the base single-column grid stacks the panel into the
// document flow, so only the desktop 3-region layout needs defining here.
.ticket-columns.ticket-workspace {
	@media screen and (min-width: $bp-laptop) {
		display: flex;
		align-items: stretch;
		gap: 1.5rem;
		// Fill the fixed-height shell; both columns scroll independently.
		flex: 1 1 auto;
		min-block-size: 0;

		.workspace-center {
			display: flex;
			flex-direction: column;
			flex: 1 1 0;
			min-inline-size: 0;
			min-block-size: 0;
			// No column-level scroll: the header stays put and each content
			// section below scrolls on its own instead.
			overflow: hidden;
			// A finite value so the 48rem collapsed state can transition smoothly.
			max-inline-size: 100%;
			transition: max-inline-size var(--transition-panel);
		}

		// The description, reactions and the always-open properties form one
		// block that scrolls on its own; inner paddings are untouched.
		.detail-content {
			flex: 1 1 auto;
			min-block-size: 0;
			overflow-y: auto;
			overscroll-behavior: contain;
		}

		.ticket-sidebar {
			position: relative;
			flex-grow: 0;
			flex-shrink: 0;
			flex-basis: var(--activity-panel-current-width, clamp(var(--activity-panel-min-width), 26vw, var(--activity-panel-max-width)));
			min-block-size: 0;
			max-block-size: none;
			display: flex;
			flex-direction: column;
			// OpenProject detail panel: a plain region separated from the reading
			// column by a single vertical divider instead of a floating card.
			padding: 0 0 0 var(--space-4);
			border: 0;
			border-inline-start: 1px solid var(--border);
			border-radius: 0;
			background-color: var(--scheme-main);
			box-shadow: none;
			transition: flex-basis var(--transition-panel);

			&.is-resizing {
				transition: none;
				user-select: none;
			}
		}

		// Drag handle on the panel's left edge: grab anywhere on the strip
		// to resize the panel to any width.
		.panel-resizer {
			position: absolute;
			inset-block: 0;
			inset-inline-start: calc(var(--space-4) * -1);
			inline-size: var(--space-4);
			z-index: 5;
			cursor: col-resize;
			background: transparent;
			transition: background-color var(--transition);

			&:hover,
			&:focus-visible {
				background: color-mix(in srgb, var(--primary) 18%, transparent);
			}
		}

		// The panel body is a fixed frame: each tab scrolls on its own and
		// the new-comment box stays pinned to the bottom edge.
		.ticket-sidebar > .panel-body {
			display: flex;
			flex-direction: column;
			flex-grow: 1;
			min-block-size: 0;
			overflow: hidden;

			.activity-panel {
				flex: 1 1 auto;
			}
		}

	}
}

.toolbar-icon-button {
	display: inline-flex;
	align-items: center;
	justify-content: center;
	inline-size: 2.5rem;
	min-block-size: $button-height;
	border-radius: $radius;
	border: 1px solid var(--grey-300);
	color: var(--grey-600);
	background: var(--scheme-main);
	transition: color $transition, background-color $transition, border-color $transition, transform 100ms ease;

	&:hover,
	&:focus-visible {
		color: var(--text);
		border-color: var(--grey-400);
	}

	&:active {
		transform: scale(.95);
	}

	&.is-favorite {
		color: var(--warning);
		border-color: color-mix(in srgb, var(--warning) 40%, transparent);
		background: color-mix(in srgb, var(--warning) 10%, var(--scheme-main));
	}
}

// At the narrowest supported width the right panel drops below the reading
// column as a full-width tab section and no element may exceed the viewport.
@media screen and (width <= 480px) {
	.ticket-view {
		padding-inline: .75rem;
	}

	.ticket-detail-layout .ticket-sidebar {
		padding: var(--space-3, .75rem);
	}

}

.scroll-to-comments-button {
	position: fixed;
	// Position above the keyboard shortcuts button (which is at bottom: calc(1rem - 4px))
	inset-block-end: calc(var(--bottom-banners-end-height, 0px) + 2.5rem);
	inset-inline-end: .75rem;
	z-index: 10;
	inline-size: 2rem;
	block-size: 2rem;
	border-radius: 100%;
	display: flex;
	align-items: center;
	justify-content: center;
	padding: 0;
	background-color: var(--site-background);
	border: 1px solid var(--grey-300);
	color: var(--grey-500);
	box-shadow: 0 2px 8px rgba(0, 0, 0, 0.15);
	transition: all $transition;

	&:hover {
		background-color: var(--grey-100);
		color: var(--grey-700);
	}

	@media screen and (max-width: $tablet) {
		// Hide on mobile since keyboard shortcuts button is also hidden
		display: none;
	}
}
</style>

<style lang="scss">
// The ticket detail page owns its spacing: the main content gives the shell
// the full width below the global header, keeping only the header's height
// as top padding instead of the generic page padding. This must stay
// unscoped: .app-content is an ancestor of this view.
@media (width >= 1024px) {
	.app-content:has(.ticket-view-container) {
		// Top padding equals the global header height; the other three sides
		// keep a slim 20px gutter.
		padding: var(--topbar-height, #{$navbar-height}) 1.25rem 1.25rem;
	}
}
// global style to override position when the modal ticket detail is active
.modal-content .scroll-to-comments-button {
	inset-block-end: .75rem;
	inset-inline-end: 1rem;
}

</style>
