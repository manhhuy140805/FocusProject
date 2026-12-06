<template>
	<form
		class="add-new-task"
		@submit.prevent="createTask"
	>
		<CustomTransition name="width">
			<input
				v-if="newTaskFieldActive"
				ref="newTaskTitleField"
				v-model="newTaskTitle"
				class="input"
				type="text"
				:maxlength="MaxTaskTitleLength"
				:aria-label="$t('task.new')"
				@blur="hideCreateNewTask"
				@keyup.esc="newTaskFieldActive = false"
			>
		</CustomTransition>
		<XButton
			:shadow="false"
			:aria-disabled="isSubmitting || undefined"
			:loading="isSubmitting"
			icon="plus"
			@click="showCreateTaskOrCreate"
		>
			{{ $t('task.new') }}
		</XButton>
	</form>
</template>

<script setup lang="ts">
import {nextTick, ref} from 'vue'
import type {Task as ITask} from '@/client/generated'

import CustomTransition from '@/components/misc/CustomTransition.vue'

const emit = defineEmits<{
	(e: 'createTask', title: string): Promise<ITask>
}>()

const newTaskFieldActive = ref(false)
const newTaskTitleField = ref()
const newTaskTitle = ref('')
const isSubmitting = ref(false)

// Matches MaxTaskTitleLength in pkg/models/tasks.go; the API rejects longer titles.
const MaxTaskTitleLength = 1000

function showCreateTaskOrCreate() {
	if (isSubmitting.value) {
		return
	}

	if (!newTaskFieldActive.value) {
		// Timeout to not send the form if the field isn't even shown
		setTimeout(() => {
			newTaskFieldActive.value = true
			nextTick(() => newTaskTitleField.value.focus())
		}, 100)
	} else {
		createTask()
	}
}

function hideCreateNewTask() {
	if (newTaskTitle.value.trim() === '') {
		nextTick(() => (newTaskFieldActive.value = false))
	}
}

async function createTask() {
	if (isSubmitting.value || !newTaskFieldActive.value) {
		return
	}

	const title = newTaskTitle.value.trim()
	if (title === '') {
		return
	}

	isSubmitting.value = true
	try {
		await emit('createTask', title)
		newTaskTitle.value = ''
		hideCreateNewTask()
	} finally {
		isSubmitting.value = false
	}
}
</script>

<style scoped lang="scss">
.add-new-task {
	padding: 1rem .7rem .4rem;
	display: flex;
	align-items: stretch;
	max-inline-size: 450px;
	gap: .7rem;

	.input {
		flex-grow: 1;
		font-size: .8rem;
		background-color: var(--surface-elevated, var(--scheme-main-bis));
		border: 1px solid var(--border-subtle, var(--border));
		border-radius: var(--radius-md, $radius);
		color: var(--text-primary, var(--text));
		box-shadow: none;
		transition: border-color $transition, outline-color $transition;

		&::placeholder {
			color: var(--text-secondary, var(--grey-500));
		}

		&:focus,
		&:focus-visible {
			border-color: var(--accent-primary, var(--primary));
			outline: 2px solid var(--accent-primary, var(--primary));
			outline-offset: 1px;
			box-shadow: none;
		}
	}

	.button {
		font-size: .68rem;
		white-space: nowrap;
	}
}
</style>
