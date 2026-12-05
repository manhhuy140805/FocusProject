<template>
	<span
		v-if="hasProgress"
		class="checklist-summary"
	>
		<svg
			width="12"
			height="12"
			:class="{'is-all-done': allDone}"
		>
			<circle
				stroke-width="2"
				fill="transparent"
				cx="50%"
				cy="50%"
				r="5"
			/>
			<circle
				stroke-width="2"
				stroke-dasharray="31"
				:stroke-dashoffset="progressCircleDone"
				stroke-linecap="round"
				fill="transparent"
				cx="50%"
				cy="50%"
				r="5"
			/>
		</svg>
		<span
			v-if="hasChecklist"
			class="checklist-summary__label"
		>{{ checklistLabel }}</span>
		<span
			v-else
			class="checklist-summary__label"
		>{{ subtaskLabel }}</span>
		<span
			v-if="hasChecklist && hasSubtasks"
			class="checklist-summary__subtasks"
		>
			<Icon icon="list" />
			{{ subtaskLabel }}
		</span>
	</span>
</template>

<script setup lang="ts">
import {computed} from 'vue'
import {useI18n} from 'vue-i18n'

import {getChecklistStatistics} from '@/helpers/checklistFromText'
import type {Task as ITask} from '@/client/generated'

const props = defineProps<{
	task: ITask
}>()

const checklist = computed(() => getChecklistStatistics(props.task.description ?? ''))
const subtasks = computed(() => props.task.related_tasks?.subtask ?? [])

// Only real data may drive the summary: description checkboxes or actual related subtasks.
const hasChecklist = computed(() => checklist.value.total > 0)
const hasSubtasks = computed(() => subtasks.value.length > 0)
const hasProgress = computed(() => hasChecklist.value || hasSubtasks.value)

const subtaskProgress = computed(() => ({
	done: subtasks.value.filter(subtask => subtask.done === true).length,
	total: subtasks.value.length,
}))

const progress = computed(() => {
	if (hasChecklist.value) {
		return {done: checklist.value.checked, total: checklist.value.total}
	}

	return subtaskProgress.value
})

const progressCircleDone = computed(() => {
	if (progress.value.total === 0) {
		return 31
	}

	const r = 5
	const c = Math.PI * (r * 2)
	const percentage = progress.value.done / progress.value.total * 100

	return ((100 - percentage) / 100) * c
})

const allDone = computed(() => progress.value.total > 0 && progress.value.done === progress.value.total)

const {t} = useI18n({useScope: 'global'})

const checklistLabel = computed(() => {
	return allDone.value
		? t('task.checklistAllDone', {...checklist.value})
		: t('task.checklistTotal', {...checklist.value})
})

const subtaskLabel = computed(() => {
	const {done, total} = subtaskProgress.value
	return `${done}/${total} ${t('task.relation.kinds.subtask', total)}`
})
</script>

<style scoped lang="scss">
.checklist-summary {
	color: var(--text-muted);
	display: inline-flex;
	align-items: center;
	flex-wrap: wrap;
	gap: .25rem;
	padding-inline-start: .5rem;
	font-size: .9rem;
}

svg {
	transform: rotate(-90deg);
	transition: stroke-dashoffset 0.35s;
	margin-inline-end: .15rem;
}

circle {
	stroke: var(--border-subtle);

	&:last-child {
		stroke: var(--accent-primary);
	}
}

svg.is-all-done circle {
	&:last-child {
		stroke: var(--status-success);
	}
}

.checklist-summary__subtasks {
	display: inline-flex;
	align-items: center;
	gap: .2rem;
	padding-inline-start: .4rem;
	border-inline-start: 1px solid var(--border-subtle);

	.icon {
		font-size: .75rem;
	}
}
</style>
