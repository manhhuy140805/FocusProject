<template>
	<div class="edit-labels">
		<span
			v-if="combobox && currentLabel"
			:style="getLabelStyles(currentLabel)"
			class="tag current-label-tag"
		>
			<span>{{ currentLabel.title }}</span>
			<BaseButton
				v-if="!disabled"
				v-cy="'taskDetail.removeLabel'"
				:aria-label="$t('task.label.removeLabel', {label: currentLabel.title})"
				class="delete is-small"
				@click="removeLabel(currentLabel)"
			/>
		</span>
		<Multiselect
			v-if="combobox"
			:key="currentLabel?.id ?? 'none'"
			:model-value="null"
			:show-empty="true"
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
		<Multiselect
			v-else
			v-model="labels"
			:loading="loading"
			:placeholder="placeholder ?? $t('task.label.placeholder')"
			:multiple="true"
			:search-results="foundLabels"
			label="title"
			:creatable="creatable"
			:confirm-create-on-enter="true"
			:creation-disabled-message="creationDisabledMessage"
			:create-placeholder="$t('task.label.createPlaceholder')"
			:search-delay="10"
			:close-after-select="false"
			:disabled="disabled"
			@search="findLabel"
			@select="addLabel"
			@create="createAndAddLabel"
		>
			<template #tag="{item: label}">
				<span
					:style="getLabelStyles(label)"
					class="tag"
				>
					<span>{{ label.title }}</span>
					<BaseButton
						v-if="!disabled"
						v-cy="'taskDetail.removeLabel'"
						:aria-label="$t('task.label.removeLabel', {label: label.title})"
						class="delete is-small"
						@click="removeLabel(label)"
					/>
				</span>
			</template>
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
	</div>
</template>

<script setup lang="ts">
import {ref, computed, watch} from 'vue'
import {useI18n} from 'vue-i18n'

import {success} from '@/message'

import BaseButton from '@/components/base/BaseButton.vue'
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
	/** Render a single-label combobox (tag chip + search field) instead of the multi-tag multiselect. */
	combobox?: boolean
}>(), {
	taskId: 0,
	disabled: false,
	creatable: true,
	creationDisabledMessage: '',
	placeholder: undefined,
	combobox: true,
})

const emit = defineEmits<{
	'update:modelValue': [labels: Label[]],
}>()

const {t} = useI18n({useScope: 'global'})

const labels = ref<Label[]>([])
const query = ref('')

watch(
	() => props.modelValue,
	(value) => {
		// A task carries a single label: cap the display to one tag.
		labels.value = (value ?? []).slice(0, 1)
	},
	{immediate: true},
)

const currentLabel = computed(() => props.modelValue?.[0] ?? null)

const addLabelMutation = useAddTaskLabelMutation()
const removeLabelMutation = useRemoveTaskLabelMutation()
const {
	labels: allLabels,
	filterLabelsByQuery,
	isPending,
} = useLabels()
const createLabelMutation = useCreateLabelMutation()
const {getLabelStyles} = useLabelStyles()

// In combobox mode the field always starts empty: list every label except the
// one currently on the task (when no query is typed, show them all).
const foundLabels = computed(() => {
	const candidates = allLabels.value.filter(label => label.id !== currentLabel.value?.id)
	if (!props.combobox) {
		return filterLabelsByQuery(labels.value, query.value)
	}
	const q = query.value.trim().toLowerCase()
	if (q === '') {
		return candidates
	}
	return candidates.filter(label =>
		(label.title ?? '').toLowerCase().includes(q) ||
		(label.description ?? '').toLowerCase().includes(q))
})

const loading = computed(() => isPending.value
	|| createLabelMutation.isPending.value
	|| addLabelMutation.isPending.value
	|| removeLabelMutation.isPending.value)

function findLabel(newQuery: string) {
	query.value = newQuery
}

async function addLabel(label: Label, showNotification = true) {
	if (props.taskId === 0) {
		labels.value = [label]
		emit('update:modelValue', labels.value)
		return
	}

	// Optimistically show the new single label; the backend replaces the old one.
	labels.value = [label]
	emit('update:modelValue', labels.value)
	await addLabelMutation.mutateAsync({label: {...label, id: label.id!}, taskId: props.taskId})
	if (showNotification) {
		success({message: t('task.label.addSuccess')})
	}
}

async function removeLabel(label: Label) {
	if (props.taskId !== 0) {
		await removeLabelMutation.mutateAsync({label: {...label, id: label.id!}, taskId: props.taskId})
	}

	labels.value = []
	emit('update:modelValue', labels.value)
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
.edit-labels {
	display: flex;
	align-items: center;
	gap: .25rem;
	flex-wrap: wrap;

	.tag {
		margin: 0 !important;
	}

	:deep(.multiselect) {
		flex: 1 1 auto;
		min-inline-size: 0;
	}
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
