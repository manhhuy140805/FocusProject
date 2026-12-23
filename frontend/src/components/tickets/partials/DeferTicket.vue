<template>
	<div
		:class="{ 'is-loading': updating }"
		class="defer-ticket loading-container"
		@click.stop
		@mousedown.stop
		@pointerdown.stop
		@touchstart.stop
	>
		<label class="label">{{ $t('ticket.deferDueDate.title') }}</label>
		<div class="defer-days">
			<XButton
				:shadow="false"
				variant="secondary"
				@click.prevent.stop="() => deferDays(1)"
			>
				{{ $t('ticket.deferDueDate.1day') }}
			</XButton>
			<XButton
				:shadow="false"
				variant="secondary"
				@click.prevent.stop="() => deferDays(3)"
			>
				{{ $t('ticket.deferDueDate.3days') }}
			</XButton>
			<XButton
				:shadow="false"
				variant="secondary"
				@click.prevent.stop="() => deferDays(7)"
			>
				{{ $t('ticket.deferDueDate.1week') }}
			</XButton>
		</div>
		<DatepickerInline
			v-model="dueDate"
			:show-shortcuts="false"
			@update:modelValue="onPickerUpdate"
		/>
	</div>
</template>

<script setup lang="ts">
import {parseDateOrNull} from '@/helpers/parseDateOrNull'
import {ref, watch, onBeforeUnmount} from 'vue'
import {useDebounceFn} from '@vueuse/core'

import DatepickerInline from '@/components/input/DatepickerInline.vue'

import {useUpdateTicketMutation} from '@/client/queries/ticketMutations'
import {useDelayedLoading} from '@/composables/useDelayedLoading'
import type {Ticket as ITicket} from '@/client/generated'

const props = defineProps<{
	modelValue: ITicket,
}>()

const emit = defineEmits<{
	'update:modelValue': [value: ITicket]
}>()

const update = useUpdateTicketMutation()
const updating = useDelayedLoading(update.isPending)
const ticket = ref<ITicket>()

// We're saving the due date separately to prevent null errors in very short periods where the ticket is null.
const dueDate = ref<Date | null>(null)
const lastValue = ref<Date | null>()

watch(
	() => props.modelValue,
	(value) => {
		ticket.value = { ...value }
		dueDate.value = parseDateOrNull(value.due_date)
		lastValue.value = dueDate.value
	},
	{immediate: true},
)

function deferDays(days: number) {
	debouncedUpdateDueDate.cancel()
	const deferred = new Date(dueDate.value ?? new Date())
	deferred.setDate(deferred.getDate() + days)
	dueDate.value = deferred
	updateDueDate()
}

const debouncedUpdateDueDate = useDebounceFn(updateDueDate, 500)

function onPickerUpdate() {
	debouncedUpdateDueDate()
}

onBeforeUnmount(() => debouncedUpdateDueDate.flush())

async function updateDueDate() {
	if (!dueDate.value) {
		return
	}

	if (lastValue.value != null && +new Date(dueDate.value) === +lastValue.value) {
		return
	}

	const newTicket = await update.mutateAsync({
		...ticket.value,
		id: ticket.value!.id!,
		due_date: new Date(dueDate.value).toISOString(),
	})
	lastValue.value = parseDateOrNull(newTicket.due_date)
	ticket.value = newTicket
	emit('update:modelValue', newTicket)
}
</script>

<style lang="scss" scoped>
// 100px is roughly the size the pane is pulled to the right
$defer-ticket-max-width: 350px + 100px;

.defer-ticket {
	inline-size: 100%;
	max-inline-size: $defer-ticket-max-width;

	.bottom-sheet & {
		max-inline-size: none;
		padding: 0 1rem 1rem;

		> .label {
			display: none;
		}
	}
}

.defer-days {
	justify-content: space-between;
	display: flex;
	gap: .5rem;
	margin: .5rem 0;

	.bottom-sheet & {
		margin-block-start: 0;

		> * {
			flex: 1;
		}
	}
}
</style>
