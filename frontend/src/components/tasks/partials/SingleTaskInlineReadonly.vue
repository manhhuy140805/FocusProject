<template>
	<div
		class="task"
		:data-is-overdue="isOverdue() || undefined"
	>
		<span class="task__title-line">
			<span
				v-if="ticketCode"
				class="task-code"
			>{{ ticketCode }}</span>
			<span class="task__title-text">
				<!-- Show any parent tasks to make it clear this task is a sub task of something -->
				<span
					v-if="typeof task.related_tasks?.parenttask !== 'undefined'"
					class="parent-tasks"
				>
					<template v-for="(pt, i) in task.related_tasks.parenttask">
						{{ pt.title }}<template v-if="(i + 1) < (task.related_tasks.parenttask?.length ?? 0)">,&nbsp;</template>
					</template>
					&rsaquo;
				</span>
				{{ task.title }}
			</span>
		</span>

		<span class="task__meta-line">
			<span
				v-if="showProject && typeof project !== 'undefined'"
				v-tooltip="$t('task.detail.belongsToProject', {project: project.title})"
				class="task-project"
			>
				<ColorBubble
					v-if="task.hex_color !== ''"
					:color="getHexColor(task.hex_color)"
				/>
				{{ project.title }}
			</span>

			<PriorityLabel
				:priority="task.priority ?? 0"
				:done="task.done"
			/>

			<Labels
				v-if="(task.labels?.length ?? 0) > 0"
				class="labels"
				:labels="task.labels ?? []"
			/>

			<AssigneeList
				v-if="(task.assignees?.length ?? 0) > 0"
				:assignees="task.assignees ?? []"
				:avatar-size="20"
				:inline="true"
			/>

			<span
				v-if="dueDate"
				v-tooltip="formatDateLong(task.due_date)"
				class="dueDate"
			>
				<OverdueIndicator
					v-if="isOverdue()"
				/>
				<time
					:datetime="formatISO(task.due_date)"
				>
					{{ $t('task.detail.due', {at: formatDisplayDate(task.due_date)}) }}
				</time>
			</span>

			<span
				v-if="(task.attachments?.length ?? 0) > 0"
				class="project-task-icon"
				role="img"
				:aria-label="$t('task.attributes.attachment', (task.attachments?.length ?? 0))"
			>
				<Icon icon="paperclip" />
			</span>
			<span
				v-if="task.description"
				class="project-task-icon"
			>
				<Icon icon="align-left" />
			</span>
			<span
				v-if="(task.repeat_after ?? 0) > 0"
				class="project-task-icon"
			>
				<Icon icon="history" />
			</span>

			<ChecklistSummary :task="task" />

			<progress
				v-if="(task.percent_done ?? 0) > 0"
				class="progress is-small"
				:value="(task.percent_done ?? 0) * 100"
				max="100"
			>
				{{ (task.percent_done ?? 0) * 100 }}%
			</progress>
		</span>
	</div>
</template>

<script setup lang="ts">
import {computed} from 'vue'
import {parseDateOrNull} from '@/helpers/parseDateOrNull'

import {getHexColor, taskAddressCode} from '@/helpers/task'
import type {Task as ITask} from '@/client/generated'

import PriorityLabel from '@/components/tasks/partials/PriorityLabel.vue'
import Labels from '@/components/tasks/partials/Labels.vue'
import ChecklistSummary from '@/components/tasks/partials/ChecklistSummary.vue'
import OverdueIndicator from '@/components/tasks/partials/OverdueIndicator.vue'

import ColorBubble from '@/components/misc/ColorBubble.vue'

import {formatDisplayDate, formatISO, formatDateLong} from '@/helpers/time/formatDate'

import {useProjects} from '@/composables/useProjects'
import AssigneeList from '@/components/tasks/partials/AssigneeList.vue'

const props = withDefaults(defineProps<{
	task: ITask,
	showProject?: boolean,
}>(), {
	showProject: false,
})

const projectList = useProjects()

const dueDate = computed(() => parseDateOrNull(props.task.due_date))

// The ticket code mirrors the canonical task address (see Heading), so the
// chip and the detail page name the task the same way.
const ticketCode = computed(() => taskAddressCode(props.task)
	?? (props.task.index ? `#${props.task.index}` : ''))
// Not a computed: `new Date()` is no reactive dependency, so it would never refresh.
function isOverdue() {
	return dueDate.value !== null && dueDate.value <= new Date() && !props.task.done
}
const project = computed(() => projectList.projects[props.task.project_id ?? 0])
</script>

<style lang="scss" scoped>
// Two-line chip: the title line carries the ticket code and the title, the
// meta line carries project, priority, labels, assignees and dates. The card
// chrome (border, background) is added by the embedding view, so lists like
// the trash stay borderless.
.task {
	display: flex;
	flex-direction: column;
	gap: .25rem;
	min-inline-size: 0;
	padding: .375rem .625rem;
	cursor: pointer;
	overflow: hidden;

	&[data-is-overdue] .dueDate {
		color: var(--danger-text);
	}
}

.task__title-line {
	display: flex;
	align-items: baseline;
	gap: .5rem;
	min-inline-size: 0;
}

.task-code {
	flex: 0 0 auto;
	padding: .1rem .4rem;
	border-radius: var(--radius-full);
	background: color-mix(in srgb, var(--accent-primary) 10%, transparent);
	color: var(--accent-primary);
	font-family: var(--font-mono, monospace);
	font-size: var(--text-meta-xs, .75rem);
	font-weight: 600;
	letter-spacing: .02em;
	line-height: 1.4;
	white-space: nowrap;
}

.task__title-text {
	min-inline-size: 0;
	overflow: hidden;
	color: var(--text-primary, var(--text));
	font-size: var(--text-body);
	font-weight: 500;
	line-height: 1.4;
	text-overflow: ellipsis;
	white-space: nowrap;

	span.parent-tasks {
		color: var(--grey-500);
		font-weight: 400;
		margin-inline-end: .25rem;
	}
}

.task__meta-line {
	display: flex;
	align-items: center;
	gap: .5rem;
	flex-wrap: wrap;
	min-inline-size: 0;
	color: var(--text-secondary, var(--grey-500));
	font-size: var(--text-meta);

	.task-project {
		display: inline-flex;
		align-items: center;
		gap: .25rem;
		color: var(--text-secondary, var(--grey-500));
		font-weight: 500;
		white-space: nowrap;
	}

	.dueDate {
		display: inline-flex;
		align-items: center;
		gap: .25rem;
		white-space: nowrap;
	}

	.avatar {
		border-radius: 50%;
		block-size: 20px;
		inline-size: 20px;
	}

	.project-task-icon {
		color: var(--text-secondary, var(--grey-500));
		font-size: .85rem;
	}

	a {
		color: var(--text);
		transition: color ease $transition-duration;

		&:hover {
			color: var(--grey-900);
		}
	}

	.tasktext.done {
		text-decoration: line-through;
		color: var(--grey-500);
	}

	.progress {
		flex: 1 1 6rem;
		min-inline-size: 4rem;
	}
}
</style>
