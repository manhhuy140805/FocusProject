<template>
	<Popup
		placement="bottom-end"
		:anchor="triggerEl"
	>
		<template #trigger="{toggle, isOpen}">
			<XButton
				ref="trigger"
				variant="secondary"
				icon="table-list"
				class="display-pill"
				:class="{'is-active': activeCount > 0}"
				aria-haspopup="dialog"
				:aria-expanded="isOpen"
				@click.prevent.stop="toggle()"
			>
				{{ $t('display.title') }}
				<span
					v-if="activeCount > 0"
					class="display-pill__count"
					aria-hidden="true"
				>
					{{ activeCount }}
				</span>
			</XButton>
		</template>
		<template #content="{close}">
			<Card class="display-popup">
				<p class="display-popup__label">
					{{ $t('display.properties') }}
				</p>
				<div
					class="display-popup__grid"
					role="group"
					:aria-label="$t('display.properties')"
				>
					<XButton
						v-for="property in properties"
						:key="property.key"
						:data-display-property="property.key"
						:aria-pressed="!modelValue.hiddenProperties.includes(property.key)"
						:variant="modelValue.hiddenProperties.includes(property.key) ? 'secondary' : 'tertiary'"
						class="display-popup__toggle"
						@click.prevent.stop="toggleProperty(property.key)"
					>
						{{ $t(property.label) }}
					</XButton>
				</div>

				<div
					v-if="showOrder"
					class="display-popup__field"
				>
					<label
						class="display-popup__label"
						for="display-order"
					>
						{{ $t('display.orderBy') }}
					</label>
					<div class="select display-popup__select">
						<select
							id="display-order"
							data-display-order
							:value="modelValue.orderBy"
							@change="changeOrder(($event.target as HTMLSelectElement).value)"
						>
							<option
								v-for="option in orders"
								:key="option.value"
								:value="option.value"
							>
								{{ $t(option.label) }}
							</option>
						</select>
					</div>
				</div>

				<div class="display-popup__actions">
					<XButton
						variant="tertiary"
						@click="close()"
					>
						{{ $t('misc.close') }}
					</XButton>
				</div>
			</Card>
		</template>
	</Popup>
</template>

<script setup lang="ts">
import {computed, ref, type ComponentPublicInstance} from 'vue'

import XButton from '@/components/input/Button.vue'
import Popup from '@/components/misc/Popup.vue'
import Card from '@/components/misc/Card.vue'

import {type DisplayOptions, type DisplayProperty} from '@/composables/useDisplayOptions'

const props = withDefaults(defineProps<{
	modelValue: DisplayOptions
	showOrder?: boolean
}>(), {
	showOrder: true,
})
const emit = defineEmits<{
	'update:modelValue': [value: DisplayOptions]
	'order': [value: string]
}>()

const trigger = ref<ComponentPublicInstance | null>(null)
const triggerEl = computed<HTMLElement | null>(() => (trigger.value?.$el as HTMLElement | undefined) ?? null)

const properties: {key: DisplayProperty, label: string}[] = [
	{key: 'priority', label: 'display.priority'},
	{key: 'dueDate', label: 'display.dueDate'},
	{key: 'labels', label: 'display.labels'},
	{key: 'assignees', label: 'display.assignees'},
]

const orders = [
	{value: 'manual', label: 'display.order.manual'},
	{value: 'created:desc', label: 'display.order.createdDesc'},
	{value: 'updated:desc', label: 'display.order.updatedDesc'},
	{value: 'priority:desc', label: 'display.order.priorityDesc'},
	{value: 'due_date:asc', label: 'display.order.dueDateAsc'},
	{value: 'title:asc', label: 'display.order.titleAsc'},
]

const activeCount = computed(() => props.modelValue.hiddenProperties.length)

function toggleProperty(property: DisplayProperty) {
	const hiddenProperties = props.modelValue.hiddenProperties.includes(property)
		? props.modelValue.hiddenProperties.filter(item => item !== property)
		: [...props.modelValue.hiddenProperties, property]

	emit('update:modelValue', {...props.modelValue, hiddenProperties})
}

function changeOrder(orderBy: string) {
	emit('order', orderBy)
	emit('update:modelValue', {...props.modelValue, orderBy})
}
</script>

<style scoped lang="scss">
.display-pill {
	border-radius: var(--radius-full, 9999px);
	gap: 0.25rem;

	&.is-active {
		border-color: var(--accent-primary, var(--primary));
		background-color: color-mix(in srgb, var(--accent-primary, var(--primary)) 12%, var(--surface-primary, var(--white)));
		color: var(--text-primary, var(--grey-900));
		box-shadow: var(--shadow-xs);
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
}

.display-popup {
	margin: 0;
	min-inline-size: 18rem;
	background-color: var(--surface-elevated, var(--white));
	border-color: var(--border-subtle, var(--border));
	border-radius: var(--radius-xl, var(--radius-lg, 1rem));
	box-shadow: var(--shadow-md);

	&__label {
		margin-block: 0 0.5rem;
		color: var(--text-secondary, var(--grey-700));
		font-size: 0.8125rem;
		font-weight: 600;
	}

	&__grid {
		display: flex;
		flex-wrap: wrap;
		gap: 0.375rem;
		margin-block-end: 1rem;
	}

	&__toggle {
		border-radius: var(--radius-full, 9999px);
	}

	&__field {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 1rem;
		margin-block-end: 1rem;

		.display-popup__label {
			margin: 0;
		}
	}

	&__select {
		select {
			padding-block: 0.375rem;
			padding-inline: 0.625rem;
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

	&__actions {
		display: flex;
		justify-content: flex-end;
	}
}
</style>
