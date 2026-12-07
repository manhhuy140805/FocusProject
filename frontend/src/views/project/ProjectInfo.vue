<!-- eslint-disable vue/no-v-html -->
<template>
	<Modal
		@close="goBack()"
	>
		<Card
			:title="project?.title"
			class="project-info is-justify-content-start"
			:show-close="true"
			@close="goBack()"
		>
			<p
				v-if="project?.id === -1"
				class="project-info__text"
			>
				{{ $t('project.favoriteDescription') }}
			</p>
			<div
				v-else-if="htmlDescription !== ''"
				class="project-info__text"
				data-user-content
				v-html="htmlDescription"
			/>
			<p
				v-else
				class="project-info__empty"
			>
				{{ $t('project.noDescriptionAvailable') }}
			</p>
		</Card>
	</Modal>
</template>

<script lang="ts" setup>
import {computed} from 'vue'
import {useProjects} from '@/composables/useProjects'
import {useGoBack} from '@/composables/useGoBack'
import {sanitizeProjectDescription} from '@/helpers/sanitizeProjectDescription'

const props = defineProps<{
	projectId: number
}>()

const goBack = useGoBack()

const projectList = useProjects()
const project = computed(() => projectList.projects[props.projectId])
const htmlDescription = computed(() => {
	const description = project.value?.description || ''
	if (description === '') {
		return ''
	}

	return sanitizeProjectDescription(description)
})
</script>

<style lang="scss" scoped>
.project-info__text {
	text-align: start;
	color: var(--text-primary, var(--text));
	line-height: var(--leading-normal, 1.5);

	:deep(p:last-child) {
		margin-block-end: 0;
	}
}

.project-info__empty {
	margin: 0;
	color: var(--text-muted, var(--grey-500));
	font-style: italic;
	text-align: start;
}
</style>
