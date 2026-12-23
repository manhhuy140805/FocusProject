<template>
	<div
		ref="editLabelsRoot"
		class="edit-labels"
		tabindex="-1"
		@focus="forwardFocus"
	>
		<!-- Combobox: tag chip + tự viết select, một label mỗi ticket -->
		<div
			v-if="combobox"
			class="label-combobox"
		>
			<span
				v-if="currentLabel"
				:style="getLabelStyles(currentLabel)"
				class="tag current-label-tag"
			>
				<span>{{ currentLabel.title }}</span>
				<BaseButton
					v-if="!disabled"
					v-cy="'ticketDetail.removeLabel'"
					:aria-label="$t('ticket.label.removeLabel', {label: currentLabel.title})"
					class="delete is-small"
					@click="removeLabel(currentLabel)"
				/>
			</span>

			<div
				v-if="!disabled"
				class="combo-field"
			>
				<input
					ref="comboInputRef"
					v-model="query"
					class="input"
					type="text"
					autocomplete="off"
					:placeholder="placeholder ?? $t('ticket.label.placeholder')"
					@focus="reopenList"
					@click="reopenList"
					@input="activeIndex = 0"
					@keydown="onKeydown"
					@blur="closeListSoon"
				>
			</div>

			<ul
				v-if="listOpen && !disabled"
				class="combo-list"
			>
				<li
					v-for="(label, index) in options"
					:key="label.id"
					:class="{active: index === activeIndex}"
					@mousedown.prevent="pick(label)"
				>
					<span
						:style="getLabelStyles(label)"
						class="tag search-result"
					>
						<span>{{ label.title }}</span>
					</span>
				</li>
				<li
					v-if="showCreate"
					class="combo-create"
					:class="{active: activeIndex >= options.length}"
					@mousedown.prevent="pickCreate()"
				>
					+ {{ $t('ticket.label.createPlaceholder') }} "{{ query.trim() }}"
				</li>
			</ul>
		</div>

		<!-- Bộ lọc và các chỗ cần chọn nhiều label giữ nguyên multiselect -->
		<Multiselect
			v-else
			v-model="labels"
			:aria-label="ariaLabel"
			:loading="loading"
			:placeholder="placeholder ?? $t('ticket.label.placeholder')"
			:multiple="true"
			:search-results="foundLabels"
			label="title"
			:creatable="creatable"
			:confirm-create-on-enter="true"
			:creation-disabled-message="creationDisabledMessage"
			:create-placeholder="$t('ticket.label.createPlaceholder')"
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
						:aria-label="$t('ticket.label.removeLabel', {label: label.title})"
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
import {ref, computed, watch, nextTick, useAttrs} from 'vue'
import {useI18n} from 'vue-i18n'

import {success} from '@/message'

import BaseButton from '@/components/base/BaseButton.vue'
import Multiselect from '@/components/input/Multiselect.vue'
import type {Label} from '@/client/generated'
import {useCreateLabelMutation} from '@/client/queries/labels'
import {useAddTicketLabelMutation, useRemoveTicketLabelMutation} from '@/client/queries/ticketMutations'
import {getRandomColorHex} from '@/helpers/color/randomColor'
import {useLabelStyles} from '@/composables/useLabelStyles'
import {useLabels} from '@/composables/useLabels'

const props = withDefaults(defineProps<{
	modelValue: Label[] | undefined
	ticketId?: number
	disabled?: boolean
	creatable?: boolean
	creationDisabledMessage?: string
	placeholder?: string
	/** Render a single-label combobox (tag chip + search field) instead of the multi-tag multiselect. */
	combobox?: boolean
}>(), {
	ticketId: 0,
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

// Before the combobox existed, this component's root was the Multiselect, so
// `aria-label` reached it through attribute fallthrough and named its input.
// The wrapper div now swallows it — forward it explicitly for the multiselect
// branch (filters, and everywhere multiple labels are still selectable).
const attrs = useAttrs()
const ariaLabel = computed(() => attrs['aria-label'] as string | undefined)

const labels = ref<Label[]>([])
const query = ref('')
const listOpen = ref(false)
const activeIndex = ref(0)
const comboInputRef = ref<HTMLInputElement | null>(null)
const editLabelsRoot = ref<HTMLElement | null>(null)

// TicketProperties' focusField focuses this component's root element; forward
// that focus to the active search input, like Multiselect does for its root.
function forwardFocus() {
	if (props.combobox) {
		comboInputRef.value?.focus()
		return
	}
	editLabelsRoot.value?.querySelector<HTMLInputElement>('.multiselect input')?.focus()
}

watch(
	() => props.modelValue,
	(value) => {
		// A ticket carries a single label: cap the display to one tag.
		labels.value = (value ?? []).slice(0, 1)
	},
	{immediate: true},
)

const currentLabel = computed(() => props.modelValue?.[0] ?? null)

const addLabelMutation = useAddTicketLabelMutation()
const removeLabelMutation = useRemoveTicketLabelMutation()
const {
	labels: allLabels,
	filterLabelsByQuery,
	isPending,
} = useLabels()
const createLabelMutation = useCreateLabelMutation()
const {getLabelStyles} = useLabelStyles()

const foundLabels = computed(() => filterLabelsByQuery(labels.value, query.value))
const loading = computed(() => isPending.value
	|| createLabelMutation.isPending.value
	|| addLabelMutation.isPending.value
	|| removeLabelMutation.isPending.value)

// Combobox options: every label except the one currently on the ticket.
const options = computed(() => {
	const q = query.value.trim().toLowerCase()
	const candidates = allLabels.value.filter(label => label.id !== currentLabel.value?.id)
	if (q === '') {
		return candidates
	}
	return candidates.filter(label =>
		(label.title ?? '').toLowerCase().includes(q) ||
		(label.description ?? '').toLowerCase().includes(q))
})

const showCreate = computed(() =>
	props.creatable
	&& query.value.trim() !== ''
	&& !options.value.some(label => (label.title ?? '').toLowerCase() === query.value.trim().toLowerCase()))

function reopenList() {
	listOpen.value = true
	activeIndex.value = 0
}

function closeListSoon() {
	setTimeout(() => {
		listOpen.value = false
	}, 120)
}

function pick(label: Label) {
	addLabel(label)
	query.value = ''
	listOpen.value = false
	nextTick(() => comboInputRef.value?.focus())
}

function pickCreate() {
	createAndAddLabel(query.value.trim())
	query.value = ''
	listOpen.value = false
	nextTick(() => comboInputRef.value?.focus())
}

function onKeydown(e: KeyboardEvent) {
	const totalCount = options.value.length + (showCreate.value ? 1 : 0)
	switch (e.key) {
		case 'ArrowDown':
			e.preventDefault()
			listOpen.value = true
			activeIndex.value = Math.min(activeIndex.value + 1, totalCount - 1)
			break
		case 'ArrowUp':
			e.preventDefault()
			activeIndex.value = Math.max(activeIndex.value - 1, 0)
			break
		case 'Enter': {
			if (!listOpen.value) return
			e.preventDefault()
			if (activeIndex.value < options.value.length && options.value[activeIndex.value]) {
				pick(options.value[activeIndex.value])
			} else if (showCreate.value) {
				pickCreate()
			}
			break
		}
		case 'Escape':
			e.preventDefault()
			listOpen.value = false
			break
	}
}

function findLabel(newQuery: string) {
	query.value = newQuery
}

async function addLabel(label: Label, showNotification = true) {
	if (props.ticketId === 0) {
		labels.value = [label]
		emit('update:modelValue', labels.value)
		return
	}

	// Optimistically show the new single label; the backend replaces the old one.
	labels.value = [label]
	emit('update:modelValue', labels.value)
	await addLabelMutation.mutateAsync({label: {...label, id: label.id!}, ticketId: props.ticketId})
	if (showNotification) {
		success({message: t('ticket.label.addSuccess')})
	}
}

async function removeLabel(label: Label) {
	if (props.ticketId !== 0) {
		await removeLabelMutation.mutateAsync({label: {...label, id: label.id!}, ticketId: props.ticketId})
	}

	labels.value = []
	emit('update:modelValue', labels.value)
	if (props.ticketId !== 0) {
		success({message: t('ticket.label.removeSuccess')})
	}
}

async function createAndAddLabel(title: string) {
	if (props.ticketId === 0) {
		return
	}

	const newLabel = await createLabelMutation.mutateAsync({
		title,
		hex_color: getRandomColorHex(),
	})
	await addLabel(newLabel, false)
	success({message: t('ticket.label.addCreateSuccess')})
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

.label-combobox {
	position: relative;
	display: flex;
	align-items: center;
	gap: .25rem;
	flex: 1 1 auto;
	min-inline-size: 0;

	.combo-field {
		flex: 1 1 auto;
		min-inline-size: 0;

		input {
			inline-size: 100%;
		}
	}

	.combo-list {
		position: absolute;
		inset-block-start: 100%;
		inset-inline: 0;
		z-index: 100;
		margin-block-start: 2px;
		padding: .25rem 0;
		background: var(--white);
		border: 1px solid var(--primary);
		border-radius: 0 0 var(--input-radius) var(--input-radius);
		box-shadow: 0 4px 8px rgb(0 0 0 / 12%);
		list-style: none;
		max-block-size: 40vh;
		overflow-y: auto;

		li {
			padding: .5rem .75rem;
			cursor: pointer;

			&:hover,
			&.active {
				background: var(--grey-100);
			}
		}

		.combo-create {
			color: var(--grey-500);
			font-size: .85rem;
		}
	}
}
</style>
