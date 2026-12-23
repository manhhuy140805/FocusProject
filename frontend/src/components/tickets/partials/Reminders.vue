<template>
	<div class="reminders">
		<div
			v-for="(r, index) in reminders"
			:key="index"
			:data-is-overdue="isOverdue(r) || undefined"
			class="reminder-input"
		>
			<OverdueIndicator
				v-if="isOverdue(r)"
				class="reminder-overdue mie-2"
			/>
			<ReminderDetail
				v-model="reminders[index]"
				class="reminder-detail"
				:disabled="disabled"
				:default-relative-to="defaultRelativeTo"
				:allow-absolute="allowAbsolute"
				@update:modelValue="updateData"
			/>
			<BaseButton
				v-if="!disabled"
				class="remove"
				:aria-label="$t('ticket.removeReminder')"
				@click="removeReminderByIndex(index)"
			>
				<Icon icon="times" />
			</BaseButton>
		</div>

		<ReminderDetail
			v-if="!disabled"
			:clear-after-update="true"
			:default-relative-to="defaultRelativeTo"
			:allow-absolute="allowAbsolute"
			@update:modelValue="addNewReminder"
		/>
	</div>
</template>

<script setup lang="ts">
import {ref, watch} from 'vue'

import type {TicketReminder as ITicketReminder} from '@/client/generated'
import type {IReminderPeriodRelativeTo} from '@/types/IReminderPeriodRelativeTo'

import {parseDateOrNull} from '@/helpers/parseDateOrNull'

import BaseButton from '@/components/base/BaseButton.vue'
import ReminderDetail from '@/components/tickets/partials/ReminderDetail.vue'
import OverdueIndicator from '@/components/tickets/partials/OverdueIndicator.vue'
import {useNow} from '@vueuse/core'

const props = withDefaults(defineProps<{
	modelValue?: ITicketReminder[],
	defaultRelativeTo?: IReminderPeriodRelativeTo | null,
	disabled?: boolean,
	allowAbsolute?: boolean,
}>(), {
	modelValue: () => [],
	defaultRelativeTo: null,
	disabled: false,
	allowAbsolute: true,
})

const emit = defineEmits<{
	'update:modelValue': [ITicketReminder[]]
}>()

const reminders = ref<ITicketReminder[]>([])

const now = useNow({interval: 1000})

function isOverdue(reminder: ITicketReminder): boolean {
	const date = parseDateOrNull(reminder.reminder)
	return date !== null && date < now.value
}

watch(
	() => props.modelValue,
	(newVal) => {
		reminders.value = [...(newVal ?? [])]
	},
	{immediate: true, deep: true}, // deep watcher so that we get the resolved date after updating the ticket
)

function updateData() {
	emit('update:modelValue', [...reminders.value])
}

function addNewReminder(newReminder: ITicketReminder | undefined) {
	if (!newReminder) {
		return
	}
	reminders.value.push(newReminder)
	updateData()
}

function removeReminderByIndex(index: number) {
	reminders.value.splice(index, 1)
	updateData()
}
</script>

<style lang="scss" scoped>
.reminder-input {
	display: flex;
	align-items: center;

	&[data-is-overdue] :deep(.datepicker .show),
	.reminder-overdue {
		color: var(--danger-text);
	}

	&:last-child {
		margin-block-end: 0.75rem;
	}
}

.reminder-detail {
	inline-size: 100%;
}

.remove {
	color: var(--danger);
	vertical-align: top;
	padding-inline-start: .5rem;
	line-height: 1;
}
</style>
