<template>
	<Dropdown
		class="task-type-combobox"
		@close="close"
	>
		<template #trigger="{toggleOpen, open}">
			<BaseButton
				class="task-type-trigger"
				:aria-label="t('task.detail.type')"
				:aria-expanded="open"
				:disabled="!canWrite || isSaving"
				@click="toggleOpen"
			>
				<span
					class="task-type"
					:class="{'is-empty': currentType === null}"
				>
					{{ currentType ?? t('task.detail.type') }}
				</span>
				<Icon
					icon="chevron-down"
					class="task-type-chevron"
				/>
			</BaseButton>
		</template>
		<template #default="{close}">
			<ul
				class="task-type-options"
				role="listbox"
				:aria-label="t('task.detail.type')"
			>
				<li
					v-for="typeName in TASK_TYPE_LABELS"
					:key="typeName"
				>
					<button
						type="button"
						role="option"
						class="task-type-option"
						:class="{'is-selected': isSelected(typeName)}"
						:aria-selected="isSelected(typeName)"
						@click="selectType(typeName, close)"
					>
						<span class="task-type-option__check">
							<Icon
								v-if="isSelected(typeName)"
								icon="check"
							/>
						</span>
						<span>{{ typeName }}</span>
					</button>
				</li>
			</ul>
		</template>
	</Dropdown>
</template>

<script setup lang="ts">
import {computed} from 'vue'
import {useI18n} from 'vue-i18n'
import {useQuery} from '@tanstack/vue-query'

import type {Task as ITask} from '@/client/generated'

import Dropdown from '@/components/misc/Dropdown.vue'
import BaseButton from '@/components/base/BaseButton.vue'
import Icon from '@/components/misc/Icon.ts'

import {
	TASK_TYPE_COLOR,
	TASK_TYPE_LABELS,
	getTaskTypeLabel,
	getTaskTypeTitle,
	stripTitleTypePrefix,
} from '@/helpers/taskType'
import {labelsQuery, getLabelByExactTitle, useCreateLabelMutation} from '@/client/queries/labels'
import {useAddTaskLabelMutation, useUpdateTaskMutation} from '@/client/queries/taskMutations'
import {error, success} from '@/message'

const props = defineProps<{
	task: ITask,
	canWrite: boolean,
}>()

const {t} = useI18n({useScope: 'global'})

const labelsQueryResult = useQuery(labelsQuery())
const createLabelMutation = useCreateLabelMutation()
const addLabelMutation = useAddTaskLabelMutation()
const updateTask = useUpdateTaskMutation()

// The current work package type: the task's type label, or the legacy
// "[EPIC]" style title prefix for tasks that predate the combobox.
const currentType = computed(() => getTaskTypeTitle(props.task))

function isSelected(typeName: string): boolean {
	return currentType.value !== null
		&& currentType.value.toLowerCase() === typeName.toLowerCase()
}

const isSaving = computed(() => createLabelMutation.isPending.value
	|| addLabelMutation.isPending.value
	|| updateTask.isPending.value)

// The type label may not exist yet for this account: create it once,
// tinted with the accent blue so every type token renders the same.
async function resolveTypeLabel(typeName: string) {
	const existing = getLabelByExactTitle(labelsQueryResult.data.value ?? [], typeName)
	if (existing) {
		return existing
	}

	return createLabelMutation.mutateAsync({
		title: typeName,
		hex_color: TASK_TYPE_COLOR,
	})
}

async function selectType(typeName: string, close: () => void) {
	const hasLegacyPrefix = (props.task.title ?? '').trim().startsWith('[')
	if (!props.canWrite || props.task.id === undefined || (isSelected(typeName) && !hasLegacyPrefix)) {
		return
	}

	try {
		const label = await resolveTypeLabel(typeName)

		// A task carries a single label: adding one replaces the previous
		// one, which is exactly the type change.
		if (getTaskTypeLabel(props.task)?.id !== label.id) {
			await addLabelMutation.mutateAsync({
				taskId: props.task.id,
				label: {...label, id: label.id!},
			})
		}

		// Tasks created before the combobox carried the type as a "[EPIC]"
		// title prefix; drop it once it names the selected type so the type
		// is not shown twice.
		const strippedTitle = stripTitleTypePrefix(props.task.title ?? '', typeName)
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
	// The [EPIC]/[FEATURE] tag, now a selectable work package type. A fixed
	// blue keeps it readable in both theme variants, since the theme's
	// --primary follows the project accent (monochrome here).
	color: #2563eb;
	font-weight: 700;
	text-transform: uppercase;
	letter-spacing: .02em;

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
}
</style>
