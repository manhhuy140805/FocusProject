<template>
	<div
		class="task-property-chips"
		:class="{'is-readonly': !canWrite}"
	>
		<div class="task-property-chip task-property-chip--state">
			<BucketSelect
				:task="task"
				:can-write="canWrite"
			/>
		</div>

		<component
			:is="canWrite ? BaseButton : 'span'"
			v-if="isSet.priority || canWrite"
			class="task-property-chip task-property-chip--priority"
			:class="{'is-set': isSet.priority}"
			:disabled="canWrite ? undefined : false"
			@click="activate('priority')"
		>
			<PriorityLabel
				v-if="isSet.priority"
				:priority="task.priority ?? 0"
				:done="task.done"
			/>
			<span
				v-else-if="canWrite"
				class="task-property-chip__label"
			>{{ $t('task.attributes.priority') }}</span>
		</component>

		<component
			:is="canWrite ? BaseButton : 'span'"
			v-if="isSet.assignees || canWrite"
			class="task-property-chip task-property-chip--assignees"
			:class="{'is-set': isSet.assignees}"
			:disabled="canWrite ? undefined : false"
			@click="activate('assignees')"
		>
			<AssigneeList
				v-if="isSet.assignees"
				:assignees="task.assignees ?? []"
				:avatar-size="20"
				inline
			/>
			<span
				v-else-if="canWrite"
				class="task-property-chip__label"
			>{{ $t('task.attributes.assignees') }}</span>
		</component>

		<component
			:is="canWrite ? BaseButton : 'span'"
			v-if="isSet.dueDate || canWrite"
			class="task-property-chip task-property-chip--due-date"
			:class="{'is-set': isSet.dueDate}"
			:disabled="canWrite ? undefined : false"
			@click="activate('dueDate')"
		>
			<template v-if="isSet.dueDate">
				<Icon icon="calendar" />
				{{ formatDisplayDate(task.due_date) }}
			</template>
			<template v-else>
				<span class="task-property-chip__label">{{ $t('task.detail.properties.dueDate') }}</span>
			</template>
		</component>

		<component
			:is="canWrite ? BaseButton : 'span'"
			v-if="isSet.startDate || canWrite"
			class="task-property-chip task-property-chip--start-date"
			:class="{'is-set': isSet.startDate}"
			:disabled="canWrite ? undefined : false"
			@click="activate('startDate')"
		>
			<template v-if="isSet.startDate">
				<Icon icon="play" />
				{{ formatDisplayDate(task.start_date) }}
			</template>
			<template v-else>
				<span class="task-property-chip__label">{{ $t('task.detail.properties.startDate') }}</span>
			</template>
		</component>
	</div>
</template>

<script lang="ts" setup>
import {computed} from 'vue'

import type {Task as ITask} from '@/client/generated'

import {PRIORITIES} from '@/constants/priorities'
import {parseDateOrNull} from '@/helpers/parseDateOrNull'
import {formatDisplayDate} from '@/helpers/time/formatDate'

import BaseButton from '@/components/base/BaseButton.vue'
import AssigneeList from '@/components/tasks/partials/AssigneeList.vue'
import BucketSelect from '@/components/tasks/partials/BucketSelect.vue'
import PriorityLabel from '@/components/tasks/partials/PriorityLabel.vue'

export type TaskChipField = 'assignees' | 'dueDate' | 'priority' | 'startDate'

const props = defineProps<{
	task: ITask,
	canWrite: boolean,
}>()

const emit = defineEmits<{
	activate: [field: TaskChipField],
}>()

const isSet = computed(() => ({
	priority: (props.task.priority ?? PRIORITIES.UNSET) !== PRIORITIES.UNSET,
	assignees: (props.task.assignees?.length ?? 0) > 0,
	dueDate: Boolean(parseDateOrNull(props.task.due_date)),
	startDate: Boolean(parseDateOrNull(props.task.start_date)),
}))

function activate(field: TaskChipField) {
	if (!props.canWrite) {
		return
	}

	emit('activate', field)
}
</script>

<style lang="scss" scoped>
.task-property-chips {
	display: flex;
	flex-wrap: wrap;
	align-items: center;
	gap: var(--space-2, .5rem);
	min-inline-size: 0;
}

.task-property-chip {
	display: inline-flex;
	align-items: center;
	gap: var(--space-1, .25rem);
	min-block-size: 1.75rem;
	padding-inline: var(--space-2, .5rem);
	border: 1px solid var(--border-subtle);
	border-radius: $radius;
	background: var(--surface-primary);
	color: var(--text-secondary);
	font-size: .8125rem;
	white-space: nowrap;

	&:not(.is-set) {
		color: var(--text-muted);
	}

	&__label {
		color: inherit;
	}

	&--state {
		padding-inline: 0;
		border-color: transparent;
		background: transparent;
	}
}

.is-readonly .task-property-chip {
	border-color: transparent;
	background: transparent;
	padding-inline: 0;
}

button.task-property-chip {
	cursor: pointer;
	transition: border-color $transition, background-color $transition, color $transition;

	&:hover,
	&:focus-visible {
		border-color: var(--grey-300);
		background: var(--surface-elevated);
		color: var(--text-primary);
	}
}
</style>
