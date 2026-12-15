<template>
	<Dropdown
		class="task-type-combobox"
	>
		<template #trigger="{toggleOpen, open}">
			<BaseButton
				id="task-detail-type-trigger"
				class="task-type-trigger"
				:aria-label="t('task.detail.type')"
				:aria-expanded="open"
				:disabled="!canWrite || addLabelMutation.isPending.value"
				@click="toggleOpen"
			>
				<!-- The type token is the same label chip the label management
					page renders. -->
				<LabelChip
					v-if="currentLabel"
					:label="currentLabel"
					class="task-type"
				/>
				<span
					v-else-if="currentType"
					class="task-type"
				>
					{{ currentType }}
				</span>
				<span
					v-else
					class="task-type is-empty"
				>
					{{ t('task.detail.type') }}
				</span>
			</BaseButton>
		</template>
		<template #default="{close}">
			<ul
				class="task-type-options"
				role="listbox"
				:aria-label="t('task.detail.type')"
			>
				<li
					v-for="label in availableLabels"
					:key="label.id"
				>
					<button
						type="button"
						role="option"
						class="task-type-option"
						:class="{'is-selected': isSelected(label)}"
						:aria-selected="isSelected(label)"
						@click="selectLabel(label, close)"
					>
						<span class="task-type-option__check">
							<Icon
								v-if="isSelected(label)"
								icon="check"
							/>
						</span>
						<LabelChip
							:label="label"
							class="task-type-option__chip"
						/>
					</button>
				</li>
				<li
					v-if="availableLabels.length === 0"
					class="task-type-options__empty"
				>
					{{ t('task.detail.noTypeLabels') }}
				</li>
			</ul>
		</template>
	</Dropdown>
</template>

<script setup lang="ts">
import {computed} from 'vue'
import {useI18n} from 'vue-i18n'
import {useQuery} from '@tanstack/vue-query'

import type {Label, Task as ITask} from '@/client/generated'

import Dropdown from '@/components/misc/Dropdown.vue'
import BaseButton from '@/components/base/BaseButton.vue'
import LabelChip from '@/components/tasks/partials/Label.vue'
import Icon from '@/components/misc/Icon.ts'

import {
	getTaskTypeLabel,
	getTaskTypeTitle,
	stripTitleTypePrefix,
} from '@/helpers/taskType'
import {labelsQuery} from '@/client/queries/labels'
import {useAddTaskLabelMutation, useUpdateTaskMutation} from '@/client/queries/taskMutations'
import {error, success} from '@/message'

const props = defineProps<{
	task: ITask,
	canWrite: boolean,
}>()

const {t} = useI18n({useScope: 'global'})

const labelsQueryResult = useQuery(labelsQuery())
const addLabelMutation = useAddTaskLabelMutation()
const updateTask = useUpdateTaskMutation()

// The dropdown offers the labels that already exist in the account — the
// work package type is one of them, not a freshly created label.
const availableLabels = computed<Label[]>(() => labelsQueryResult.data.value ?? [])

// The current work package type: the task's label, or the legacy "[EPIC]"
// style title prefix for tasks that predate the combobox.
const currentType = computed(() => getTaskTypeTitle(props.task))
const currentLabel = computed(() => getTaskTypeLabel(props.task))

function isSelected(label: Label): boolean {
	return getTaskTypeLabel(props.task)?.id === label.id
}

async function selectLabel(label: Label, close: () => void) {
	const hasLegacyPrefix = (props.task.title ?? '').trim().startsWith('[')
	if (!props.canWrite || props.task.id === undefined || (isSelected(label) && !hasLegacyPrefix)) {
		return
	}

	try {
		// A task carries a single label: adding one replaces the previous
		// one, which is exactly the type change.
		await addLabelMutation.mutateAsync({
			taskId: props.task.id,
			label: {...label, id: label.id!},
		})

		// Tasks created before the combobox carried the type as a "[EPIC]"
		// title prefix; drop it once it names the selected type so the type
		// is not shown twice.
		const strippedTitle = stripTitleTypePrefix(props.task.title ?? '', label.title ?? '')
		if (strippedTitle !== (props.task.title ?? '')) {
			await updateTask.mutateAsync({
				...props.task,
				id: props.task.id,
				title: strippedTitle,
			})
		}

		success({message: t('task.label.addSuccess')})
	} catch (e) {
		error(e)
	} finally {
		close()
	}
}
</script>

<style lang="scss" scoped>
// The shared Dropdown draws a hover-bridge pseudo element over its menu;
// here it would swallow every click on the type options.
.task-type-combobox :deep(.dropdown-menu::before) {
	display: none;
}

.task-type-trigger {
	display: inline-flex;
	align-items: baseline;
	gap: .25rem;
	padding: 0;
	border: 0;
	background: transparent;
	box-shadow: none;
	color: inherit;

	&:hover,
	&:focus-visible {
		background: transparent;

		.task-type {
			text-decoration: underline;
			text-decoration-color: color-mix(in srgb, #2563eb 50%, transparent);
		}
	}

	&[disabled] {
		cursor: default;
		opacity: 1;
	}
}

.task-type {
	// The work package type token in the title line. The colored chip look
	// comes from the shared Label component; plain text tokens (legacy
	// title prefix or placeholder) keep the accent blue.
	font-size: 1.0625rem;
	font-weight: 700;
	letter-spacing: .02em;

	// The chip variant keeps the same, slightly larger type size.
	&.tag {
		font-size: 1.0625rem;
	}

	&:not(.tag) {
		color: #2563eb;
		text-transform: uppercase;
	}

	&.is-empty {
		color: var(--grey-400);
	}
}

.task-type-chevron {
	color: #2563eb;
	font-size: .625rem;
	align-self: center;
}

.task-type-options {
	list-style: none;
	margin: 0;
	padding: .25rem;
	min-inline-size: 10rem;
	max-block-size: 16rem;
	overflow-y: auto;
}

.task-type-option {
	display: flex;
	align-items: center;
	gap: .5rem;
	inline-size: 100%;
	padding: .375rem .5rem;
	border: 0;
	border-radius: var(--radius-sm);
	background: transparent;
	color: var(--text);
	font: inherit;
	font-size: var(--text-meta);
	text-align: start;
	cursor: pointer;
	transition: background-color var(--transition-fast);

	&:hover,
	&:focus-visible {
		background: var(--grey-100);
	}

	&.is-selected {
		font-weight: 600;
	}

	.task-type-option__check {
		display: inline-flex;
		justify-content: center;
		inline-size: .875rem;
		color: var(--primary);
	}

	.task-type-option__chip {
		font-size: .875rem;
	}
}

.task-type-options__empty {
	padding: .375rem .5rem;
	color: var(--text-muted);
	font-size: var(--text-meta);
}
</style>
