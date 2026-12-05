<template>
	<RelatedTasks
		:task-id="taskId"
		:initial-related-tasks="initialRelatedTasks"
		:project-id="projectId"
		:edit-enabled="editEnabled"
		:show-no-relations-notice="showNoRelationsNotice"
		mode="subtasks"
	/>
</template>

<script setup lang="ts">
import type {Task as ITask} from '@/client/generated'

import RelatedTasks from '@/components/tasks/partials/RelatedTasks.vue'

withDefaults(defineProps<{
	taskId: number,
	initialRelatedTasks?: ITask['related_tasks'],
	showNoRelationsNotice?: boolean,
	projectId: number,
	editEnabled: boolean,
}>(), {
	initialRelatedTasks: () => ({}),
	showNoRelationsNotice: false,
})
</script>
