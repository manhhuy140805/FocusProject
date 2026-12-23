<script setup lang="ts">
import CreateEdit from '@/components/misc/CreateEdit.vue'
import {computed, watch, ref} from 'vue'
import type {ProjectView} from '@/client/generated'
import type {IconProp} from '@fortawesome/fontawesome-svg-core'
import {
	createProjectViewDraft,
	createProjectViewUpdate,
	useCreateProjectViewMutation,
	useDeleteProjectViewMutation,
	useUpdateProjectViewMutation,
	type ProjectViewDraft,
} from '@/client/queries/projectViews'
import ViewEditForm from '@/components/project/views/ViewEditForm.vue'
import Icon from '@/components/misc/Icon'
import XButton from '@/components/input/Button.vue'
import {PERMISSIONS} from '@/constants/permissions'
import Message from '@/components/misc/Message.vue'
import {draggableFor} from '@/components/base/Draggable'
import {calculateItemPosition} from '@/helpers/calculateItemPosition'
import {useProject} from '@/composables/useProject'
import {useProjectViews} from '@/composables/useProjectViews'
import ErrorMessage from '@/components/misc/Error.vue'

const props = defineProps<{
	projectId: number
}>()

const draggable = draggableFor<ProjectView>()

const query = useProjectViews(() => props.projectId)
// useProject snapshots its project, which suits the permission check but would freeze the table.
const {project, error: projectError} = useProject(() => props.projectId)
const loadError = computed(() => projectError.value ?? query.error.value)

const views = ref<ProjectView[]>([])
watch(
	query.views,
	allViews => {
		views.value = [...allViews]
	},
	{
		deep: true,
		immediate: true,
	},
)

const showCreateForm = ref(false)

type EditableProjectView = ProjectViewDraft & Pick<ProjectView, 'id' | 'project_id'>
const createNewView = (): EditableProjectView => ({
	...createProjectViewDraft(),
	project_id: props.projectId,
})
const newView = ref<EditableProjectView>(createNewView())
const viewIdToDelete = ref<number | null>(null)
const showDeleteModal = ref(false)
const viewToEdit = ref<ProjectView | null>(null)

const isCurrentProject = ({projectId}: {projectId: number}) => props.projectId === projectId
const create = useCreateProjectViewMutation(isCurrentProject)
const update = useUpdateProjectViewMutation(undefined, isCurrentProject)
const remove = useDeleteProjectViewMutation(isCurrentProject)

const isSaving = computed(() => update.isPending.value)
const isLoading = computed(() => query.isPending.value || create.isPending.value)

watch(() => props.projectId, () => {
	showCreateForm.value = false
	newView.value = createNewView()
	viewIdToDelete.value = null
	showDeleteModal.value = false
	viewToEdit.value = null
})

const isAdmin = computed(() => project.value?.max_permission === PERMISSIONS.ADMIN)

const VIEW_ICONS: Record<string, IconProp> = {
	list: 'list',
	table: 'table-list',
	kanban: 'th',
	gantt: 'tickets',
}
const VIEW_KIND_LABELS: Record<string, string> = {
	list: 'project.list.title',
	table: 'project.table.title',
	kanban: 'project.kanban.title',
	gantt: 'project.gantt.title',
}

function viewIcon(kind: string | undefined): IconProp {
	return VIEW_ICONS[kind ?? ''] ?? 'list'
}

function viewKindLabel(kind: string | undefined): string {
	return VIEW_KIND_LABELS[kind ?? ''] ?? 'project.views.kind'
}

async function createView() {
	if (!showCreateForm.value) {
		showCreateForm.value = true
		return
	}

	if (newView.value.title === '') {
		return
	}

	const projectId = props.projectId
	try {
		newView.value.bucket_configuration_mode = newView.value.view_kind === 'kanban'
			? newView.value.bucket_configuration_mode
			: 'none'

		await create.mutateAsync({projectId, view: newView.value})
		if (props.projectId !== projectId) {
			return
		}
		showCreateForm.value = false
		newView.value = createNewView()
	} catch {
		// Mutation callbacks report errors for the current project.
	}
}

async function deleteView(viewId: number | null) {
	if (!viewId) {
		return
	}

	const projectId = props.projectId
	try {
		await remove.mutateAsync({projectId, viewId})
		if (props.projectId !== projectId) {
			return
		}
		showDeleteModal.value = false
	} catch {
		// Keep the delete dialog open when the request fails.
	}
}

async function saveView(view: ProjectView) {
	if (!view.id) {
		return
	}
	const updated = createProjectViewUpdate(view)
	if (updated.view_kind !== 'kanban') {
		updated.bucket_configuration_mode = 'none'
	}

	const projectId = props.projectId
	try {
		await update.mutateAsync({
			projectId,
			viewId: view.id,
			view: updated,
		})
		if (props.projectId !== projectId) {
			return
		}
		viewToEdit.value = null
	} catch {
		// Keep the edit form open when the request fails.
	}
}

async function saveViewPosition(e: {newIndex: number}) {
	const view = views.value[e.newIndex]
	if (!view?.id) {
		return
	}
	const viewBefore = views.value[e.newIndex - 1]
	const viewAfter = views.value[e.newIndex + 1]

	const position = calculateItemPosition(
		viewBefore?.position,
		viewAfter?.position,
	)

	const projectId = props.projectId
	try {
		await update.mutateAsync({
			projectId,
			viewId: view.id,
			view: createProjectViewUpdate({...view, position}),
		})
	} catch {
		// Mutation callbacks report errors for the current project.
	}
}
</script>

<template>
	<CreateEdit
		inline
		:title="$t('project.views.header')"
		:primary-label="$t('misc.save')"
		:has-primary-action="false"
	>
		<ErrorMessage v-if="loadError" />
		<template v-else>
			<ViewEditForm
				v-if="showCreateForm"
				v-model="newView"
				class="mbe-4"
			/>
			<div
				v-if="isAdmin"
				class="views-toolbar"
			>
				<XButton
					:loading="isLoading"
					:disabled="showCreateForm && newView.title === ''"
					@click="createView"
				>
					{{ $t('project.views.create') }}
				</XButton>
			</div>

			<Message v-if="!isAdmin">
				{{ $t('project.views.onlyAdminsCanEdit') }}
			</Message>

			<div
				v-if="views?.length > 0"
				class="views-list"
			>
				<draggable
					v-model="views"
					tag="ul"
					item-key="id"
					handle=".handle"
					:animation="100"
					@end="saveViewPosition"
				>
					<template #item="{element: v}">
						<li
							class="views-list__item"
							:class="{'is-editing': viewToEdit !== null && viewToEdit.id === v.id}"
						>
							<template v-if="viewToEdit !== null && viewToEdit.id === v.id">
								<ViewEditForm
									v-model="viewToEdit"
									class="mbe-2"
									:loading="isSaving"
									:show-save-buttons="true"
									@cancel="viewToEdit = null"
									@update:modelValue="saveView"
								/>
							</template>
							<template v-else>
								<span
									v-tooltip="$t('project.views.reorder')"
									class="handle"
								>
									<Icon icon="grip-lines" />
								</span>
								<span class="views-list__icon">
									<Icon :icon="viewIcon(v.view_kind)" />
								</span>
								<span class="views-list__title">{{ v.title }}</span>
								<span class="views-list__kind">{{ $t(viewKindLabel(v.view_kind)) }}</span>
								<span class="views-list__actions">
									<XButton
										v-if="isAdmin"
										class="is-danger"
										:aria-label="$t('project.views.delete')"
										icon="trash-alt"
										@click="() => {
											viewIdToDelete = v.id ?? null
											showDeleteModal = true
										}"
									/>
									<XButton
										v-if="isAdmin"
										icon="pen"
										:aria-label="$t('project.views.edit')"
										@click="viewToEdit = {...v}"
									/>
								</span>
							</template>
						</li>
					</template>
				</draggable>
			</div>
			<p
				v-else-if="!isLoading"
				class="views-empty"
			>
				{{ $t('project.views.empty') }}
			</p>
		</template>
	</CreateEdit>

	<Modal
		:enabled="showDeleteModal"
		@close="showDeleteModal = false"
		@submit="deleteView(viewIdToDelete)"
	>
		<template #header>
			<span>{{ $t('project.views.delete') }}</span>
		</template>

		<template #text>
			<p>{{ $t('project.views.deleteText') }}</p>
		</template>
	</Modal>
</template>

<style scoped lang="scss">
.views-toolbar {
	display: flex;
	justify-content: flex-end;
	margin-block-end: var(--space-4, 1rem);
}

.views-list {
	margin: 0;
	padding: 0;
	list-style: none;
	border: 1px solid var(--border-subtle, var(--border));
	border-radius: var(--radius-lg, $radius);
	overflow: hidden;

	&__item {
		display: flex;
		align-items: center;
		gap: var(--space-2, 0.5rem);
		padding: var(--space-2, 0.5rem) var(--space-3, 0.75rem);
		background-color: var(--surface-primary, var(--white));
		border-block-end: 1px solid var(--border-subtle, var(--grey-200));

		&:last-child {
			border-block-end: 0;
		}

		&:hover {
			background-color: var(--surface-elevated, var(--grey-100));
		}

		&.is-editing {
			display: block;

			> * {
				inline-size: 100%;
			}
		}
	}

	&__icon {
		display: inline-flex;
		align-items: center;
		justify-content: center;
		inline-size: 1.25rem;
		color: var(--text-secondary, var(--grey-700));
	}

	&__title {
		flex: 1 1 auto;
		min-inline-size: 0;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
		color: var(--text-primary, var(--grey-900));
		font-weight: 500;
	}

	&__kind {
		flex: 0 0 auto;
		padding-block: 0.0625rem;
		padding-inline: 0.5rem;
		border: 1px solid var(--border-subtle, var(--border));
		border-radius: var(--radius-full, 9999px);
		background-color: var(--surface-elevated, var(--grey-100));
		color: var(--text-secondary, var(--grey-700));
		font-size: var(--text-meta-xs, 0.75rem);
		font-weight: 600;
	}

	&__actions {
		display: flex;
		align-items: center;
		justify-content: flex-end;
		gap: var(--space-1, 0.25rem);
		flex: 0 0 auto;
	}
}

.views-empty {
	margin: 0;
	padding: var(--space-4, 1rem);
	border: 1px dashed var(--border-subtle, var(--border));
	border-radius: var(--radius-lg, $radius);
	color: var(--text-secondary, var(--grey-700));
	text-align: center;
}

.handle {
	cursor: grab;
	color: var(--text-secondary, var(--text-muted));
}
</style>
