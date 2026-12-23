<template>
	<FormSelect
		v-model.number="priority"
		:disabled="disabled"
		flat
		:aria-label="$t('ticket.attributes.priority')"
	>
		<option :value="PRIORITIES.UNSET">
			{{ $t('ticket.priority.unset') }}
		</option>
		<option :value="PRIORITIES.LOW">
			{{ $t('ticket.priority.low') }}
		</option>
		<option :value="PRIORITIES.MEDIUM">
			{{ $t('ticket.priority.medium') }}
		</option>
		<option :value="PRIORITIES.HIGH">
			{{ $t('ticket.priority.high') }}
		</option>
		<option :value="PRIORITIES.URGENT">
			{{ $t('ticket.priority.urgent') }}
		</option>
		<option :value="PRIORITIES.DO_NOW">
			{{ $t('ticket.priority.doNow') }}
		</option>
	</FormSelect>
</template>

<script setup lang="ts">
import FormSelect from '@/components/input/FormSelect.vue'
import {PRIORITIES} from '@/constants/priorities'

withDefaults(defineProps<{
	disabled?: boolean
}>(), {
	disabled: false,
})

const priority = defineModel<number>({
	required: true,
	default: 0,
})

</script>
