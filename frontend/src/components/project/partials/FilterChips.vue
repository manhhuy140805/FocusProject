<template>
	<div
		v-if="chips === null && modelValue"
		class="filter-chips__advanced"
	>
		{{ $t('filters.chips.advanced') }}
	</div>
	<div
		v-else-if="chips && chips.length > 0"
		class="filter-chips"
		role="list"
		:aria-label="$t('filters.chips.listLabel')"
	>
		<span
			v-for="chip in chips"
			:key="chip.key"
			:data-chip-key="chip.key"
			class="filter-chips__chip"
			role="listitem"
		>
			<span class="filter-chips__text">{{ chipLabel(chip) }}</span>
			<BaseButton
				v-if="!readonly"
				class="filter-chips__remove"
				:aria-label="$t('filters.chips.remove', {label: chipLabel(chip)})"
				@click.stop="remove(chip.key)"
			>
				<Icon icon="times" />
			</BaseButton>
		</span>
	</div>
</template>

<script setup lang="ts">
import {computed} from 'vue'
import {useI18n} from 'vue-i18n'

import BaseButton from '@/components/base/BaseButton.vue'
import Icon from '@/components/misc/Icon'

import {useLabels} from '@/composables/useLabels'
import {useProjects} from '@/composables/useProjects'

import {filterToChips, removeFilterChip, type FilterChip} from './filterChipHelpers'

const props = withDefaults(defineProps<{
	modelValue: string
	// Saved filters are edited from their settings page, so their chips are informational.
	readonly?: boolean
}>(), {
	readonly: false,
})
const emit = defineEmits<{'update:modelValue': [value: string]}>()

const {t} = useI18n({useScope: 'global'})
const {getLabelById} = useLabels()
const projectList = useProjects()

const chips = computed(() => filterToChips(props.modelValue))

function chipLabel(chip: FilterChip): string {
	switch (chip.field) {
		case 'done':
			return t('filters.chips.open')
		case 'dueFrom':
			return t('filters.chips.dueFrom', {date: chip.value})
		case 'dueUntil':
			return t('filters.chips.dueUntil', {date: chip.value})
		case 'label':
			return t('filters.chips.label', {name: getLabelById(Number(chip.value))?.title ?? `#${chip.value}`})
		case 'assignee':
			return t('filters.chips.assignee', {name: chip.value})
		case 'project':
			return t('filters.chips.project', {name: projectList.projects[Number(chip.value)]?.title ?? `#${chip.value}`})
		case 'priority':
			return t('filters.chips.priority', {value: chip.value})
	}
	return String(chip.value)
}

function remove(key: string) {
	emit('update:modelValue', removeFilterChip(props.modelValue, key))
}
</script>

<style scoped lang="scss">
.filter-chips {
	display: flex;
	flex-wrap: wrap;
	gap: var(--space-1, 0.25rem);

	&__chip {
		display: inline-flex;
		align-items: center;
		gap: 0.125rem;
		max-inline-size: 100%;
		padding-block: 0.125rem;
		padding-inline: 0.5rem 0.125rem;
		border: 1px solid var(--border-subtle, var(--border));
		border-radius: var(--radius-full, 9999px);
		background-color: var(--surface-elevated, var(--grey-100));
		color: var(--text-primary, var(--grey-900));
		font-size: var(--text-meta-xs, 0.75rem);
		line-height: 1.5;
	}

	&__text {
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}

	&__remove {
		display: inline-flex;
		align-items: center;
		justify-content: center;
		inline-size: 1.125rem;
		block-size: 1.125rem;
		padding: 0;
		border-radius: var(--radius-full, 9999px);
		color: var(--text-secondary, var(--grey-700));

		&:hover {
			background-color: var(--surface-primary, var(--white));
			color: var(--text-primary, var(--grey-900));
		}

		:deep(svg) {
			font-size: 0.625rem;
		}
	}
}

.filter-chips__advanced {
	margin: 0;
	color: var(--text-secondary, var(--grey-700));
	font-size: var(--text-meta-xs, 0.75rem);
	font-style: italic;
	line-height: 1.4;
}
</style>
