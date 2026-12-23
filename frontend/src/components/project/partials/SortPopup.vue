<template>
	<div class="sort-pill">
		<Popup
			placement="bottom-end"
			:anchor="triggerEl"
		>
			<template #trigger="{toggle, isOpen}">
				<XButton
					ref="trigger"
					variant="secondary"
					icon="sort"
					class="sort-pill__button"
					:class="{'is-active': isActive}"
					:aria-label="$t('project.list.sort')"
					aria-haspopup="dialog"
					:aria-expanded="isOpen"
					@click.prevent.stop="toggle()"
				>
					{{ $t('project.list.sort') }}
					<template v-if="isActive">
						<span
							class="sort-pill__field"
							aria-hidden="true"
						>
							{{ activeFieldLabel }}
						</span>
						<Icon
							:icon="directionIcon"
							class="sort-pill__direction"
							aria-hidden="true"
						/>
					</template>
				</XButton>
			</template>
			<template #content="{close}">
				<Card class="sort-popup">
					<p class="sort-description">
						{{ $t('sorting.description') }}
					</p>
					<div class="field">
						<div class="select is-fullwidth sort-popup__select">
							<select
								v-model="selected"
								:aria-label="$t('misc.sortBy')"
							>
								<option
									v-for="o in options"
									:key="o.value"
									:value="o.value"
								>
									{{ o.label }}
								</option>
							</select>
						</div>
					</div>
					<div class="actions">
						<XButton
							variant="tertiary"
							@click="close()"
						>
							{{ $t('misc.cancel') }}
						</XButton>
						<XButton
							variant="primary"
							@click="applySort(close)"
						>
							{{ $t('sorting.apply') }}
						</XButton>
					</div>
				</Card>
			</template>
		</Popup>
	</div>
</template>

<script setup lang="ts">
import {ref, computed, watch} from 'vue'
import {useI18n} from 'vue-i18n'
import XButton from '@/components/input/Button.vue'
import Popup from '@/components/misc/Popup.vue'
import Card from '@/components/misc/Card.vue'
import Icon from '@/components/misc/Icon'
import type {SortBy} from '@/composables/useTicketList'

const props = defineProps<{ modelValue: SortBy }>()
const emit = defineEmits<{ 'update:modelValue': [value: SortBy] }>()

const {t} = useI18n({useScope: 'global'})

const trigger = ref<InstanceType<typeof XButton> | null>(null)
const triggerEl = computed<HTMLElement | null>(() => trigger.value?.$el ?? null)

const MANUAL = 'position:asc'
const selected = ref<string>(MANUAL)

watch(() => props.modelValue, (val) => {
	const key = Object.keys(val)[0]
	// `id` is the implicit default sort, so it reads as manual here.
	if (!key || key === 'position' || key === 'id') {
		selected.value = MANUAL
		return
	}
	const order = (val as Record<string, 'asc' | 'desc'>)[key] ?? 'asc'
	selected.value = `${key}:${order}`
}, {immediate: true})

const options = computed(() => {
	const manual = {value: MANUAL, label: t('sorting.manually')}
	const rest = [
		{value: 'title:asc', label: t('sorting.options.titleAsc')},
		{value: 'title:desc', label: t('sorting.options.titleDesc')},
		{value: 'priority:desc', label: t('sorting.options.priorityDesc')},
		{value: 'priority:asc', label: t('sorting.options.priorityAsc')},
		{value: 'due_date:asc', label: t('sorting.options.dueDateAsc')},
		{value: 'due_date:desc', label: t('sorting.options.dueDateDesc')},
		{value: 'start_date:asc', label: t('sorting.options.startDateAsc')},
		{value: 'start_date:desc', label: t('sorting.options.startDateDesc')},
		{value: 'end_date:asc', label: t('sorting.options.endDateAsc')},
		{value: 'end_date:desc', label: t('sorting.options.endDateDesc')},
		{value: 'percent_done:desc', label: t('sorting.options.percentDoneDesc')},
		{value: 'percent_done:asc', label: t('sorting.options.percentDoneAsc')},
		{value: 'created:desc', label: t('sorting.options.createdDesc')},
		{value: 'created:asc', label: t('sorting.options.createdAsc')},
		{value: 'updated:desc', label: t('sorting.options.updatedDesc')},
		{value: 'updated:asc', label: t('sorting.options.updatedAsc')},
	].sort((a, b) => a.label.localeCompare(b.label))

	return [manual, ...rest]
})

const isActive = computed(() => selected.value !== MANUAL)
const activeOption = computed(() => options.value.find(option => option.value === selected.value))
// The full option label carries the direction, which the arrow icon already shows.
const activeFieldLabel = computed(() => activeOption.value?.label.replace(/\s*\(.*\)$/, '') ?? '')
const directionIcon = computed(() => selected.value.endsWith(':desc') ? 'arrow-down-short-wide' : 'arrow-up-short-wide')

function applySort(close: () => void) {
	const [field, order] = selected.value.split(':') as [string, 'asc' | 'desc']
	const sort: SortBy = {} as SortBy
	;(sort as Record<string, 'asc' | 'desc'>)[field] = order
	emit('update:modelValue', sort)
	close()
}
</script>

<style scoped lang="scss">
.sort-pill {
	display: inline-flex;
	align-items: center;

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

	&__field {
		color: var(--text-secondary, var(--grey-700));
		font-weight: 500;
	}

	&__direction {
		font-size: 0.75em;
		color: var(--accent-primary, var(--primary));
	}
}

.sort-popup {
	margin: 0;
	min-inline-size: 18rem;
	background-color: var(--surface-elevated, var(--white));
	border-color: var(--border-subtle, var(--border));
	border-radius: var(--radius-xl, var(--radius-lg, 1rem));
	box-shadow: var(--shadow-md);

	:deep(.card-content .content) {
		display: flex;
		flex-direction: column;
	}

	.sort-description {
		margin-block-end: 1rem;
		color: var(--text-secondary, var(--grey-700));
		font-size: 0.8125rem;
		line-height: 1.4;
	}

	.field {
		margin-block-end: 1rem;
	}

	&__select {
		select {
			inline-size: 100%;
			padding-block: 0.5rem;
			padding-inline: 0.75rem;
			border: 1px solid var(--border-subtle, var(--border));
			border-radius: var(--radius-md, 6px);
			background-color: var(--surface-primary, var(--white));
			color: var(--text-primary, var(--grey-900));

			&:focus-visible {
				outline: 2px solid var(--accent-primary, var(--primary));
				outline-offset: 1px;
			}
		}
	}

	.actions {
		display: flex;
		justify-content: flex-end;
		gap: 0.5rem;
	}
}
</style>
