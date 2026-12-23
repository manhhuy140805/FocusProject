<template>
	<Card
		class="filters has-overflow"
		:class="{'is-active': hasActiveFilters}"
		:title="hasTitle ? $t('filters.title') : ''"
		role="search"
		:show-close="showClose"
		@close="$emit('close')"
	>
		<FilterEditor
			ref="filterInputRef"
			v-model="params.filter"
			v-model:search="params.s"
			:project-id="projectId"
			class="mbe-2"
			@change="editorChanged"
			@update:search="change('always')"
		>
			<template
				v-if="filterFromView"
				#hint
			>
				<div class="filters__view-hint">
					{{ $t('filters.fromView') }}
					<code>{{ filterFromView }}</code><br>
					{{ $t('filters.fromViewBoth') }}
				</div>
			</template>
		</FilterEditor>

		<FilterChips
			v-if="params.filter"
			:model-value="params.filter"
			class="mbe-2"
			@update:modelValue="changeChips"
		/>

		<div class="filters__options">
			<FancyCheckbox
				v-model="params.filter_include_nulls"
				@update:modelValue="change('always')"
			>
				{{ $t('filters.attributes.includeNulls') }}
			</FancyCheckbox>
			<FancyCheckbox
				v-if="showIncludeSubprojectsToggle"
				v-model="includeSubprojects"
				v-tooltip="includeSubprojectsFromView
					? $t('project.views.includeSubprojectsFromView')
					: $t('project.views.includeSubprojectsHint')"
				:disabled="includeSubprojectsFromView"
			>
				{{ $t('project.views.includeSubprojects') }}
			</FancyCheckbox>
		</div>

		<p
			v-if="filterTooLong"
			class="filters__validation"
			role="alert"
		>
			{{ $t('filters.tooLong') }}
		</p>

		<template
			v-if="hasFooter"
			#footer
		>
			<XButton
				variant="secondary"
				class="mie-2"
				:disabled="!hasActiveFilters"
				@click.prevent.stop="clearFiltersAndEmit"
			>
				{{ $t('filters.clear') }}
			</XButton>
			<XButton
				variant="primary"
				:aria-disabled="filterTooLong"
				@click.prevent.stop="changeAndEmitButton"
			>
				{{ $t('filters.showResults') }}
			</XButton>
		</template>
	</Card>
</template>

<script setup lang="ts" generic="T extends EditableTicketCollection">
import {computed, ref, watch, type DeepReadonly} from 'vue'
import FancyCheckbox from '@/components/input/FancyCheckbox.vue'
import {useRoute} from 'vue-router'
import type {EditableTicketCollection} from '@/types/EditableTicketCollection'
import {useIncludeSubprojects} from '@/composables/useIncludeSubprojects'
import type {ProjectView} from '@/client/generated'
import {hasFilterQuery} from '@/helpers/filters'
import FilterEditor from '@/components/input/filter/FilterEditor.vue'
import FilterChips from '@/components/project/partials/FilterChips.vue'

const props = withDefaults(defineProps<{
	modelValue: T,
	hasTitle?: boolean,
	hasFooter?: boolean,
	changeImmediately?: boolean,
	filterFromView?: string,
	showClose?: boolean,
	view?: ProjectView | DeepReadonly<ProjectView>,
}>(), {
	hasTitle: false,
	hasFooter: true,
	changeImmediately: false,
	filterFromView: undefined,
	showClose: false,
	view: undefined,
})

const emit = defineEmits<{
	'update:modelValue': [value: T],
	'showResults': [],
	'close': [],
}>()

const route = useRoute()
const projectId = computed(() => {
	if (typeof route.name === 'string' && route.name.startsWith('project.')) {
		return Number(route.params.projectId)
	}

	return undefined
})

const params = ref<EditableTicketCollection>({
	sort_by: [],
	order_by: [],
	filter: '',
	filter_include_nulls: false,
	s: '',
})

// A subproject's ticket has no bucket in a kanban view, so the api ignores the flag there.
const showIncludeSubprojectsToggle = computed(() => (props.view?.project_id ?? 0) > 0 && props.view?.view_kind !== 'kanban')

const {
	includeSubprojects,
	fromView: includeSubprojectsFromView,
	overridesView,
} = useIncludeSubprojects(() => props.view)

const hasActiveFilters = computed(() => params.value.filter !== ''
	|| params.value.s !== ''
	|| params.value.filter_include_nulls
	|| overridesView.value)

// The api rejects filters above 16KB (ErrFilterTooComplex); warn before the round-trip.
const MAX_FILTER_BYTES = 16 * 1024
const filterTooLong = computed(() => new TextEncoder().encode(params.value.filter ?? '').length > MAX_FILTER_BYTES)

const filterInputRef = ref()

watch(
	() => props.modelValue,
	(value: T) => {
		params.value = {...value}
	},
	{
		immediate: true,
		deep: true,
	},
)

function change(event: 'modelValue' | 'always') {
	if (event === 'modelValue' && !props.changeImmediately) {
		return
	}

	let filter = params.value.filter ?? ''
	let s = params.value.s ?? ''
	if (filter !== '' && !hasFilterQuery(filter)) {
		s = filter
		filter = ''
	}

	const newParams = {
		...props.modelValue,
		...params.value,
		filter,
		s,
	}

	if (JSON.stringify(props.modelValue) === JSON.stringify(newParams)) {
		return
	}

	emit('update:modelValue', newParams)
}

// The Advanced input shows `filter || s`, so it owns both.
function editorChanged(mode: 'simple' | 'advanced') {
	if (mode === 'advanced') {
		params.value.s = ''
	}
	change(mode === 'simple' ? 'always' : 'modelValue')
}

// Removing a chip rewrites the filter string through the existing simple grammar.
function changeChips(value: string) {
	params.value.filter = value
	change('always')
}

function changeAndEmitButton() {
	if (filterTooLong.value) {
		return
	}
	change('always')
	emit('showResults')
}

function clearFiltersAndEmit() {
	params.value.filter = ''
	params.value.s = ''
	params.value.filter_include_nulls = false
	if (overridesView.value) {
		includeSubprojects.value = false
	}
	changeAndEmitButton()
}

function focusFilterInput() {
	filterInputRef.value?.focus()
}

defineExpose({
	focusFilterInput,
})
</script>

<style lang="scss" scoped>
.filters {
	border-color: var(--border-subtle, var(--card-border-color));
	transition: border-color var(--transition, 150ms ease);

	&.is-active {
		border-color: color-mix(in srgb, var(--accent-primary, var(--primary)) 45%, var(--border-subtle, var(--border)));
	}

	&__view-hint {
		color: var(--text-secondary, var(--grey-700));
		font-size: var(--text-meta, 0.875rem);
		margin-block-end: 0.75rem;
	}

	&__options {
		display: flex;
		flex-direction: column;
		gap: 0.125rem;
	}

	&__validation {
		margin-block: 0.5rem 0;
		color: var(--danger-text, var(--danger));
		font-size: var(--text-meta, 0.8125rem);
	}
}
</style>
