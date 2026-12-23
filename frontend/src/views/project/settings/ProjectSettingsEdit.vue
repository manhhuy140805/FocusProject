<template>
	<div class="project-settings-edit">
		<ErrorMessage v-if="loadError" />
		<template v-else>
			<Card
				class="project-settings-edit__card"
				:title="$t('project.settings.details')"
			>
				<div class="project-settings-edit__fields">
					<FormField
						id="title"
						v-model="project.title"
						v-focus
						:label="$t('project.title')"
						:disabled="isLoading"
						:placeholder="$t('project.edit.titlePlaceholder')"
						type="text"
						@keyup.enter="save"
					/>
					<FormField :label="$t('project.edit.description')">
						<Editor
							id="projectdescription"
							v-model="project.description"
							:class="{ 'disabled': isLoading}"
							:disabled="isLoading"
							:placeholder="$t('project.edit.descriptionPlaceholder')"
						/>
					</FormField>

					<div class="project-settings-edit__row">
						<FormField
							id="identifier"
							v-model="project.identifier"
							v-tooltip="$t('project.edit.identifierTooltip')"
							:label="$t('project.edit.identifier')"
							:disabled="isLoading"
							:placeholder="$t('project.edit.identifierPlaceholder')"
							type="text"
							maxlength="10"
							@keyup.enter="save"
						/>

						<FormField :label="$t('project.edit.color')">
							<ColorPicker v-model="project.hex_color" />
						</FormField>
					</div>

					<FormField :label="$t('project.parent')">
						<ProjectSearch
							:model-value="parentProject"
							@update:modelValue="setParentProject"
						/>
					</FormField>
				</div>

				<template #footer>
					<span class="project-settings-edit__created">
						{{ $t('project.settings.createdOn') }}
						<TimeDisplay :date="project.created" />
					</span>
					<XButton
						variant="primary"
						:loading="loadingModel"
						:disabled="Boolean(loadError)"
						@click="save"
					>
						{{ $t('misc.save') }}
					</XButton>
				</template>
			</Card>

			<Card
				v-if="isAdmin"
				class="project-settings-edit__card project-settings-edit__card--danger"
				:title="$t('project.settings.dangerZone')"
			>
				<div class="project-settings-edit__danger-row">
					<div>
						<p class="project-settings-edit__danger-title">
							{{ $t('project.settings.archiveSection') }}
						</p>
						<p class="project-settings-edit__danger-description">
							{{ $t('project.settings.archiveDescription') }}
						</p>
					</div>
					<XButton
						variant="secondary"
						:to="{name: 'project.settings.archive', params: {projectId}}"
					>
						{{ project.is_archived ? $t('project.archive.unarchive') : $t('project.archive.archive') }}
					</XButton>
				</div>

				<div class="project-settings-edit__danger-row">
					<div>
						<p class="project-settings-edit__danger-title">
							{{ $t('project.settings.deleteSection') }}
						</p>
						<p class="project-settings-edit__danger-description">
							{{ $t('project.settings.deleteDescription') }}
						</p>
					</div>
					<XButton
						variant="secondary"
						:danger="true"
						:to="{name: 'project.settings.delete', params: {projectId}}"
					>
						{{ $t('project.settings.deleteProject') }}
					</XButton>
				</div>
			</Card>
		</template>
	</div>
</template>

<script setup lang="ts">
import {computed, ref, watch} from 'vue'
import {useI18n} from 'vue-i18n'

import Editor from '@/components/input/AsyncEditor'
import ColorPicker from '@/components/input/ColorPicker.vue'
import Card from '@/components/misc/Card.vue'
import FormField from '@/components/input/FormField.vue'
import ProjectSearch from '@/components/tickets/partials/ProjectSearch.vue'
import ErrorMessage from '@/components/misc/Error.vue'
import TimeDisplay from '@/components/misc/TimeDisplay.vue'
import XButton from '@/components/input/Button.vue'

import type {ProjectResponse} from '@/client/queries/projects'
import {useUpdateProjectMutation} from '@/client/queries/projects'

import {useBaseStore} from '@/stores/base'
import {useProjects} from '@/composables/useProjects'
import {useProject} from '@/composables/useProject'
import {useGoBack} from '@/composables/useGoBack'

import {useTitle} from '@/composables/useTitle'
import {PERMISSIONS} from '@/constants/permissions'

const props = defineProps<{
	projectId: number,
}>()

defineOptions({name: 'ProjectSettingEdit'})

const goBack = useGoBack()
const projectList = useProjects()

const {t} = useI18n({useScope: 'global'})

const {project, isLoaded, isLoading, error: loadError} = useProject(() => props.projectId)
const updateProject = useUpdateProjectMutation(t('project.edit.success'))

const parentProject = ref<ProjectResponse | null>(null)
const parentProjectChanged = ref(false)
const isSaving = ref(false)
const isAdmin = computed(() => project.value.max_permission === PERMISSIONS.ADMIN)

const loadingModel = computed({
	get: () => isSaving.value || isLoading.value,
	set(value: boolean) {
		isSaving.value = value
	},
})
watch(
	() => [
		props.projectId,
		project.value.id,
		projectList.projects[project.value.parent_project_id],
	] as const,
	([projectId, loadedProjectId, parent], previous) => {
		if (projectId !== previous?.[0] || projectId !== loadedProjectId) {
			parentProjectChanged.value = false
			parentProject.value = null
		}
		if (projectId !== loadedProjectId) {
			return
		}
		if (!parentProjectChanged.value) {
			parentProject.value = parent ?? null
		}
	},
	{immediate: true},
)

function setParentProject(parent: ProjectResponse | null) {
	parentProject.value = parent
	parentProjectChanged.value = true
}

useTitle(() => project.value.title ? t('project.edit.title', {project: project.value.title}) : '')

async function save() {
	if (isSaving.value || !isLoaded.value) {
		return
	}

	isSaving.value = true

	try {
		if (parentProjectChanged.value) {
			project.value.parent_project_id = parentProject.value?.id ?? 0
		}
		await updateProject.mutateAsync(project.value)
		useBaseStore().setCurrentProject(project.value)
		goBack()
	} finally {
		isSaving.value = false
	}
}
</script>

<style lang="scss" scoped>
.project-settings-edit {
	display: flex;
	flex-direction: column;
	gap: var(--space-4, 1rem);
}

.project-settings-edit__card {
	margin-block-end: 0;
}

.project-settings-edit__fields {
	display: flex;
	flex-direction: column;
	gap: var(--space-4, 1rem);

	:deep(.field) {
		margin-block-end: 0;
	}
}

.project-settings-edit__row {
	display: grid;
	grid-template-columns: repeat(2, minmax(0, 1fr));
	gap: var(--space-4, 1rem);

	@media screen and (max-width: $mobile) {
		grid-template-columns: 1fr;
	}
}

.project-settings-edit__created {
	margin-inline-end: auto;
	align-self: center;
	font-size: var(--text-xs, 0.75rem);
	color: var(--text-muted, var(--text-secondary));
}

.project-settings-edit__card--danger {
	border-color: color-mix(in srgb, var(--danger, #c0392b) 35%, var(--border-subtle, var(--border)));
}

.project-settings-edit__danger-row {
	display: flex;
	flex-wrap: wrap;
	align-items: center;
	justify-content: space-between;
	gap: var(--space-3, 0.75rem);
	padding-block: var(--space-3, 0.75rem);

	&:not(:last-child) {
		border-block-end: 1px solid var(--border-subtle, var(--border));
	}
}

.project-settings-edit__danger-title {
	margin: 0;
	font-weight: 600;
	color: var(--text-primary, var(--text-strong));
}

.project-settings-edit__danger-description {
	margin: var(--space-1, 0.25rem) 0 0;
	max-inline-size: 48rem;
	font-size: var(--text-sm, 0.875rem);
	color: var(--text-secondary, var(--text));
}
</style>
