<template>
	<CreateEdit
		v-model:loading="isSubmitting"
		:title="$t('project.create.header')"
		:primary-label="$t('project.create.action')"
		primary-icon=""
		wide
		class="project-create"
		@create="createProject()"
	>
		<div
			class="project-create__cover"
			:style="accentStyle"
		>
			<span
				class="project-create__badge"
				:style="badgeStyle"
				aria-hidden="true"
			>
				<Icon icon="layer-group" />
			</span>
			<div class="project-create__color">
				<span class="project-create__color-label">{{ $t('project.color') }}</span>
				<ColorPicker
					v-model="project.hex_color"
					:resettable="false"
				/>
			</div>
		</div>

		<div class="project-create__fields">
			<div class="project-create__row">
				<FormField
					v-model="project.title"
					v-focus
					:label="$t('project.title')"
					:disabled="isSubmitting"
					:loading="isSubmitting"
					:placeholder="$t('project.create.titlePlaceholder')"
					:error="titleError"
					type="text"
					name="projectTitle"
					@keyup.enter="createProject()"
					@keyup.esc="goBack()"
				/>
				<FormField
					v-model="project.identifier"
					v-tooltip="$t('project.edit.identifierTooltip')"
					:label="$t('project.edit.identifier')"
					:disabled="isSubmitting"
					:placeholder="$t('project.edit.identifierPlaceholder')"
					:error="identifierError"
					type="text"
					name="projectIdentifier"
					autocomplete="off"
					@keyup.enter="createProject()"
					@keyup.esc="goBack()"
				/>
			</div>

			<FormField
				v-if="projectList.hasProjects"
				:label="$t('project.parent')"
			>
				<ProjectSearch
					:model-value="parentProject"
					@update:modelValue="setParentProject"
				/>
			</FormField>

			<FormField :label="$t('project.edit.description')">
				<Editor
					id="projectdescription"
					v-model="project.description"
					:class="{'disabled': isSubmitting}"
					:disabled="isSubmitting"
					:placeholder="$t('project.edit.descriptionPlaceholder')"
				/>
			</FormField>
		</div>
	</CreateEdit>
</template>

<script setup lang="ts">
import {computed, nextTick, ref, reactive, watch} from 'vue'
import {useI18n} from 'vue-i18n'
import {useRouter} from 'vue-router'

import CreateEdit from '@/components/misc/CreateEdit.vue'
import ColorPicker from '@/components/input/ColorPicker.vue'
import Editor from '@/components/input/AsyncEditor'
import FormField from '@/components/input/FormField.vue'
import ProjectSearch from '@/components/tickets/partials/ProjectSearch.vue'

import {useTitle} from '@/composables/useTitle'
import {useProjects} from '@/composables/useProjects'
import {useGoBack} from '@/composables/useGoBack'
import {
	createProjectDraft,
	useCreateProjectMutation,
	type ProjectResponse,
} from '@/client/queries/projects'

const props = defineProps<{
	parentProjectId?: number,
}>()

const {t} = useI18n({useScope: 'global'})
const router = useRouter()
const goBack = useGoBack()
const createMutation = useCreateProjectMutation()

useTitle(() => t('project.create.header'))

const showError = ref(false)
const project = reactive(createProjectDraft())
const projectList = useProjects()
const parentProject = ref<ProjectResponse | null>(null)
const parentProjectChanged = ref(false)
const isSubmitting = ref(false)

const titleError = computed(() => {
	if (project.title.trim() === '') {
		return showError.value ? t('project.create.addTitleRequired') : null
	}
	if (project.title.length > 250) {
		return t('project.create.titleTooLong')
	}
	return null
})

const identifierError = computed(() => (
	project.identifier.trim().length > 10 ? t('project.create.identifierTooLong') : null
))

const accentStyle = computed(() => (
	project.hex_color
		? {'--project-accent': project.hex_color}
		: undefined
))

const badgeStyle = computed(() => (
	project.hex_color ? {color: project.hex_color} : undefined
))

watch(
	[() => props.parentProjectId, () => projectList.projects] as const,
	([parentProjectId]) => {
		if (parentProjectChanged.value) {
			return
		}
		parentProject.value = projectList.projects[parentProjectId ?? 0] ?? null
	},
	{immediate: true},
)

function setParentProject(parent: ProjectResponse | null) {
	parentProject.value = parent
	parentProjectChanged.value = true
}

async function createProject() {
	showError.value = true

	if (titleError.value || identifierError.value) {
		// CreateEdit turns its loading state on after emitting create; wait for
		// that then clear it so the dialog stays usable after a validation error.
		await nextTick()
		isSubmitting.value = false
		return
	}

	if (isSubmitting.value) {
		return
	}

	isSubmitting.value = true

	project.title = project.title.trim()
	project.identifier = project.identifier.trim()
	project.parent_project_id = parentProject.value?.id ?? 0

	try {
		const created = await createMutation.mutateAsync(project)
		await router.push({name: 'project.index', params: {projectId: created.id}})
	} finally {
		isSubmitting.value = false
	}
}
</script>

<style lang="scss" scoped>
// The `wide` modal keeps a gutter on small screens; the create dialog should
// use the full viewport there like the default centered modals do.
:global(.modal-content.is-wide:has(.project-create__fields)) {
	@media screen and (max-width: $bp-mobile) {
		inline-size: 100%;
		max-inline-size: none;
	}
}

.project-create__cover {
	position: relative;
	display: flex;
	align-items: flex-end;
	justify-content: flex-end;
	min-block-size: 6.5rem;
	margin-block-end: var(--space-5, 1.25rem);
	padding: var(--space-3, 0.75rem);
	border: 1px solid var(--border-subtle, var(--border));
	border-radius: var(--radius-lg, 12px);
	background-color: var(--surface-elevated, var(--grey-100));
	background-image: linear-gradient(
		135deg,
		color-mix(in srgb, var(--project-accent, var(--surface-elevated)) 28%, transparent),
		color-mix(in srgb, var(--project-accent, var(--surface-elevated)) 8%, transparent)
	);
	overflow: hidden;
}

.project-create__badge {
	position: absolute;
	inset-block-start: var(--space-3, 0.75rem);
	inset-inline-start: var(--space-3, 0.75rem);
	display: inline-flex;
	align-items: center;
	justify-content: center;
	inline-size: 2rem;
	block-size: 2rem;
	border-radius: var(--radius-md, 8px);
	background-color: var(--surface-primary, var(--white));
	box-shadow: var(--shadow-sm);
	font-size: 0.875rem;
}

.project-create__color {
	display: inline-flex;
	align-items: center;
	gap: var(--space-2, 0.5rem);
	padding: var(--space-1, 0.25rem) var(--space-2, 0.5rem);
	border: 1px solid var(--border-subtle, var(--border));
	border-radius: var(--radius-full, 9999px);
	background-color: var(--surface-primary, var(--white));
	box-shadow: var(--shadow-sm);
}

.project-create__color-label {
	font-size: var(--text-meta-xs, 0.75rem);
	font-weight: 600;
	color: var(--text-secondary, var(--text-muted));
}

.project-create__fields {
	display: flex;
	flex-direction: column;
	gap: var(--space-4, 1rem);

	:deep(.field) {
		margin-block-end: 0;
	}
}

.project-create__row {
	display: grid;
	grid-template-columns: minmax(0, 2fr) minmax(0, 1fr);
	gap: var(--space-3, 0.75rem);

	@media screen and (max-width: $bp-mobile) {
		grid-template-columns: 1fr;
	}
}
</style>
