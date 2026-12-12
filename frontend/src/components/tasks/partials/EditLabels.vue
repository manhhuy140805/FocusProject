<template>
	<div class="edit-labels">
		<template v-if="combobox">
			<span
				v-if="currentLabel"
				:style="getLabelStyles(currentLabel)"
				class="tag"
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
			<AutocompleteDropdown
				v-model="comboboxSelection"
				class="edit-labels-combobox"
				:options="comboboxOptions"
			>
				<template #input="{onUpdateField, onFocusField, onKeydown}">
					<input
						class="input"
						:placeholder="placeholder ?? $t('task.label.placeholder')"
						:disabled="disabled"
						:value="comboboxQuery"
						@input="onComboboxInput($event, onUpdateField)"
						@focus="onFocusField"
						@keydown="onComboboxKeydown($event, onKeydown)"
					>
				</template>
				<template #result="{item}">
					<span
						v-if="comboboxItem(item).label"
						:style="getLabelStyles(comboboxItem(item).label!)"
						class="tag search-result"
					>
						<span>{{ comboboxItem(item).label?.title }}</span>
					</span>
					<span
						v-else
						class="tag search-result"
					>
						<span>{{ $t('task.label.createPlaceholder') }} "{{ comboboxItem(item).createTitle }}"</span>
					</span>
				</template>
			</AutocompleteDropdown>
		</template>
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
import AutocompleteDropdown from '@/components/input/AutocompleteDropdown.vue'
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

const LABEL_PREFIX = 'label:'
const CREATE_PREFIX = 'create:'

const labels = ref<Label[]>([])
const query = ref('')
const comboboxQuery = ref('')
const comboboxSelection = ref('')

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
	getLabelById,
} = useLabels()
const createLabelMutation = useCreateLabelMutation()
const {getLabelStyles} = useLabelStyles()

const foundLabels = computed(() => filterLabelsByQuery(labels.value, query.value))
const loading = computed(() => isPending.value
	|| createLabelMutation.isPending.value
	|| addLabelMutation.isPending.value
	|| removeLabelMutation.isPending.value)

const comboboxOptions = computed(() => {
	if (props.disabled) return []
	const q = comboboxQuery.value.trim().toLowerCase()
	const candidates = allLabels.value.filter(label => label.id !== currentLabel.value?.id)
	const matches = q === ''
		? candidates
		: candidates.filter(label =>
			(label.title ?? '').toLowerCase().includes(q) ||
			(label.description ?? '').toLowerCase().includes(q))
	const opts = matches.map(label => `${LABEL_PREFIX}${label.id}`)
	if (props.creatable && q !== '' && !matches.some(label => (label.title ?? '').toLowerCase() === q)) {
		opts.push(`${CREATE_PREFIX}${comboboxQuery.value.trim()}`)
	}
	return opts
})

function comboboxItem(item: string): {label: Label | null, createTitle: string | null} {
	if (item.startsWith(LABEL_PREFIX)) {
		return {label: getLabelById(Number(item.slice(LABEL_PREFIX.length))) ?? null, createTitle: null}
	}
	return {label: null, createTitle: item.slice(CREATE_PREFIX.length)}
}

watch(comboboxSelection, (value) => {
	if (value.startsWith(LABEL_PREFIX)) {
		const label = getLabelById(Number(value.slice(LABEL_PREFIX.length)))
		if (label) addLabel(label)
		comboboxSelection.value = ''
		comboboxQuery.value = ''
		return
	}
	if (value.startsWith(CREATE_PREFIX)) {
		createAndAddLabel(value.slice(CREATE_PREFIX.length))
		comboboxSelection.value = ''
		comboboxQuery.value = ''
		return
	}
	comboboxQuery.value = value
})

function onComboboxInput(e: Event, onUpdateField: (e: Event) => void) {
	onUpdateField(e)
	comboboxQuery.value = (e.target as HTMLInputElement).value
}

function onComboboxKeydown(e: KeyboardEvent, componentKeydown: (e: KeyboardEvent) => void) {
	if (e.key === 'Enter') {
		const first = comboboxOptions.value[0]
		if (first !== undefined) {
			e.preventDefault()
			comboboxSelection.value = first
			;(e.target as HTMLInputElement).blur()
		}
		return
	}
	componentKeydown(e)
}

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

	:deep(.autocomplete) {
		flex: 1 1 auto;
		min-inline-size: 8rem;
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
