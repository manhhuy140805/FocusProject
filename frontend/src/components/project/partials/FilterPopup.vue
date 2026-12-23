<template>
	<div class="filter-pill">
		<XButton
			variant="secondary"
			icon="filter"
			class="filter-pill__button"
			:class="{'is-active': hasFilters}"
			aria-haspopup="dialog"
			:aria-expanded="modalOpen"
			@click="modalOpen = true"
		>
			{{ $t('filters.title') }}
			<span
				v-if="hasFilters"
				class="filter-pill__count"
				aria-hidden="true"
			>
				{{ activeFilterCount }}
			</span>
		</XButton>
		<BaseButton
			v-if="hasFilters"
			v-tooltip="$t('filters.clear')"
			class="filter-pill__clear"
			type="button"
			:aria-label="$t('filters.clear')"
			@click.stop="clearFilters"
		>
			<Icon icon="times" />
		</BaseButton>
	</div>
	<Modal
		:enabled="modalOpen"
		:overflow="true"
		variant="hint-modal"
		:aria-label="$t('filters.title')"
		@close="() => modalOpen = false"
	>
		<Filters
			ref="filtersRef"
			v-model="value"
			:has-title="true"
			class="filter-popup"
			:change-immediately="false"
			:filter-from-view="filterFromView"
			:view
			show-close
			@close="modalOpen = false"
			@showResults="showResults"
			@update:modelValue="updateFilters"
		/>
	</Modal>
</template>

<script setup lang="ts">
import {computed, ref, watch, nextTick, type DeepReadonly} from 'vue'

import Filters from '@/components/project/partials/Filters.vue'
import BaseButton from '@/components/base/BaseButton.vue'
import Icon from '@/components/misc/Icon'

import type {EditableTicketCollection} from '@/types/EditableTicketCollection'
import {type TicketFilterParams} from '@/client/queries/tickets'
import type {ProjectView} from '@/client/generated'
import {useIncludeSubprojects} from '@/composables/useIncludeSubprojects'

const props = defineProps<{
	modelValue: TicketFilterParams,
	view?: ProjectView | DeepReadonly<ProjectView>,
}>()

const emit = defineEmits<{
	'update:modelValue': [value: TicketFilterParams]
}>()

const value = ref<EditableTicketCollection>({
	sort_by: [],
	order_by: [],
	filter: '',
	filter_include_nulls: false,
	s: '',
})
const filtersRef = ref()

const {
	includeSubprojects,
	overridesView,
} = useIncludeSubprojects(() => props.view)

watch(
	() => props.modelValue,
	(modelValue: TicketFilterParams) => {
		value.value = {
			sort_by: modelValue.sort_by ?? [],
			order_by: modelValue.order_by ?? [],
			filter: modelValue.filter ?? '',
			filter_include_nulls: modelValue.filter_include_nulls ?? false,
			s: modelValue.q ?? '',
		}
	},
	{
		immediate: true,
		deep: true,
	},
)

const activeFilterCount = computed(() => {
	let count = 0
	if (value.value.filter !== '' || value.value.s !== '') {
		count++
	}
	if (value.value.filter_include_nulls) {
		count++
	}
	if (overridesView.value) {
		count++
	}
	return count
})

const hasFilters = computed(() => activeFilterCount.value > 0)

const modalOpen = ref(false)

// Auto-focus filter input when modal opens
watch(modalOpen, (isOpen) => {
	if (isOpen) {
		nextTick(() => {
			filtersRef.value?.focusFilterInput()
		})
	}
})

function updateFilters() {
	const {s, ...rest} = value.value
	emit('update:modelValue', {...props.modelValue, ...rest, q: s})
}

function showResults() {
	updateFilters()
	modalOpen.value = false
}

function clearFilters() {
	value.value = {
		...value.value,
		filter: '',
		s: '',
		filter_include_nulls: false,
	}
	if (overridesView.value) {
		includeSubprojects.value = false
	}
	updateFilters()
}

const filterFromView = computed(() => props.view?.filter?.filter)
</script>

<style scoped lang="scss">
.filter-pill {
	display: inline-flex;
	align-items: center;
	gap: 0.25rem;

	&__button {
		border-radius: var(--radius-full, 9999px);
		gap: 0.25rem;

		&.is-active {
			border-color: var(--accent-primary, var(--primary));
			background-color: color-mix(in srgb, var(--accent-primary, var(--primary)) 12%, var(--surface-primary, var(--white)));
			color: var(--text-primary, var(--grey-900));
			box-shadow: var(--shadow-xs);
		}
	}

	&__count {
		display: inline-flex;
		align-items: center;
		justify-content: center;
		min-inline-size: 1.125rem;
		block-size: 1.125rem;
		padding-inline: 0.25rem;
		border-radius: var(--radius-full, 9999px);
		background-color: var(--accent-primary, var(--primary));
		color: var(--white);
		font-size: 0.6875rem;
		font-weight: 700;
		line-height: 1;
	}

	&__clear {
		display: inline-flex;
		align-items: center;
		justify-content: center;
		inline-size: 1.75rem;
		block-size: 1.75rem;
		padding: 0;
		border-radius: var(--radius-full, 9999px);
		color: var(--text-secondary, var(--grey-700));
		background: transparent;
		border: 1px solid transparent;
		transition: background-color var(--transition, 150ms ease), color var(--transition, 150ms ease);

		&:hover {
			background-color: var(--surface-elevated, var(--grey-100));
			color: var(--text-primary, var(--grey-900));
		}
	}
}

.filter-popup {
	margin: 0;
	border-radius: var(--radius-xl, var(--radius-lg, 1rem));
	box-shadow: var(--shadow-md);
	background-color: var(--surface-elevated, var(--white));

	&.is-open {
		margin: 2rem 0 1rem;
	}

	:deep(.card-footer) {
		background-color: transparent;
		border-block-start-color: var(--border-subtle, var(--border));
	}
}
</style>
