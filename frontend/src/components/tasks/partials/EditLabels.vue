<template>
	<Multiselect
		v-model="selectedLabel"
		:loading="loading"
		:placeholder="placeholder ?? $t('task.label.placeholder')"
		:search-results="foundLabels"
		label="title"
		:creatable="creatable"
		:confirm-create-on-enter="true"
		:creation-disabled-message="creationDisabledMessage"
		:create-placeholder="$t('task.label.createPlaceholder')"
		:search-delay="10"
		:disabled="disabled"
		@search="findLabel"
		@select="addLabel"
		@create="createAndAddLabel"
	>
		<template #searchResult="{option}">
			<span
				:style="getLabelStyles(option)"
				class="tag search-result"
			>
				<span>{{ option.title }}</span>
			</span>
		</template>
		<template #createOption="{query: newLabelTitle}">
			<span class="tag search-result">
				<span>{{ newLabelTitle }}</span>
			</span>
		</template>
	</Multiselect>
</template>

<script setup lang="ts">
import {ref, computed, watch} from 'vue'
import {useI18n} from 'vue-i18n'

import {success} from '@/message'

import Multiselect from '@/components/input/Multiselect.vue'
import type {Label} from '@/client/generated'
import {useCreateLabelMutation} from '@/client/queries/labels'
import {useAddTaskLabelMutation, useRemoveTaskLabelMutation} from '@/client/queries/taskMutations'
import {getRandomColorHex} from '@/helpers/color/randomColor'
import {useLabelStyles} from '@/composables/useLabelStyles'
import {useLabels} from '@/composables/useLabels'

const props = withDefaults(defineProps<{
	modelValue: Label[] | undefined
	taskId?: number
	disabled?: boolean
	creatable?: boolean
	creationDisabledMessage?: string
	placeholder?: string
}>(), {
	taskId: 0,
	disabled: false,
	creatable: true,
	creationDisabledMessage: '',
	placeholder: undefined,
})

const emit = defineEmits<{
	'update:modelValue': [labels: Label[]],
}>()

const {t} = useI18n({useScope: 'global'})

const selectedLabel = ref<Label | null>(null)
const query = ref('')

watch(
	() => props.modelValue,
	(value) => {
		selectedLabel.value = (value ?? [])[0] ?? null
	},
	{immediate: true},
)

// Clearing the combobox field removes the label from the task.
watch(selectedLabel, (newVal, oldVal) => {
	if (newVal === null && oldVal !== null) {
		removeLabel(oldVal)
	}
})

const addLabelMutation = useAddTaskLabelMutation()
const removeLabelMutation = useRemoveTaskLabelMutation()
const {filterLabelsByQuery, isPending} = useLabels()
const createLabelMutation = useCreateLabelMutation()
const {getLabelStyles} = useLabelStyles()

const foundLabels = computed(() => filterLabelsByQuery(selectedLabel.value ? [selectedLabel.value] : [], query.value))
const loading = computed(() => isPending.value
	|| createLabelMutation.isPending.value
	|| addLabelMutation.isPending.value
	|| removeLabelMutation.isPending.value)

function findLabel(newQuery: string) {
	query.value = newQuery
}

async function addLabel(label: Label, showNotification = true) {
	if (props.taskId === 0) {
		selectedLabel.value = label
		emit('update:modelValue', [label])
		return
	}

	await addLabelMutation.mutateAsync({label: {...label, id: label.id!}, taskId: props.taskId})
	selectedLabel.value = label
	emit('update:modelValue', [label])
	if (showNotification) {
		success({message: t('task.label.addSuccess')})
	}
}

async function removeLabel(label: Label) {
	if (props.taskId !== 0) {
		await removeLabelMutation.mutateAsync({label: {...label, id: label.id!}, taskId: props.taskId})
	}

	emit('update:modelValue', [])
	if (props.taskId !== 0) {
		success({message: t('task.label.removeSuccess')})
	}
}

async function createAndAddLabel(title: string) {
	if (props.taskId === 0) {
		return
	}

	const newLabel = await createLabelMutation.mutateAsync({
		title,
		hex_color: getRandomColorHex(),
	})
	await addLabel(newLabel, false)
	success({message: t('task.label.addCreateSuccess')})
}
</script>

<style lang="scss" scoped>
.tag {
	margin: .25rem !important;
}

.tag.search-result {
	margin: 0 !important;
}

:deep(.input-wrapper) {
	padding: .25rem !important;
}

:deep(input.input) {
	padding: 0 .5rem;
}
</style>
