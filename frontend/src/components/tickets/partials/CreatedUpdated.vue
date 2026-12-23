<template>
	<p class="created ticket-meta">
		<span class="ticket-meta__row">
			<Icon
				icon="user"
				class="ticket-meta__icon"
				aria-hidden="true"
			/>
			<time
				v-tooltip="formatDateLong(ticket.created)"
				:datetime="formatISO(ticket.created)"
			>
				<i18n-t
					keypath="ticket.detail.created"
					scope="global"
				>
					<span>{{ formatDisplayDate(ticket.created) }}</span>
					{{ getDisplayName(ticket.created_by) }}
				</i18n-t>
			</time>
		</span>
		<span
			v-if="+new Date(ticket.created ?? 0) !== +new Date(ticket.updated ?? 0)"
			class="ticket-meta__row"
		>
			<Icon
				icon="pen"
				class="ticket-meta__icon"
				aria-hidden="true"
			/>
			<time
				v-tooltip="updatedFormatted"
				:datetime="formatISO(ticket.updated)"
			>
				<i18n-t
					keypath="ticket.detail.updated"
					scope="global"
				>
					<span>{{ updatedSince }}</span>
				</i18n-t>
			</time>
		</span>
		<span
			v-if="ticket.done"
			class="ticket-meta__row"
		>
			<Icon
				icon="check"
				class="ticket-meta__icon"
				aria-hidden="true"
			/>
			<time
				v-tooltip="doneFormatted"
				:datetime="formatISO(ticket.done_at)"
			>
				<i18n-t
					keypath="ticket.detail.doneAt"
					scope="global"
				>
					<span>{{ doneSince }}</span>
				</i18n-t>
			</time>
		</span>
	</p>
</template>

<script lang="ts" setup>
import {computed} from 'vue'
import type {Ticket as ITicket} from '@/client/generated'
import {formatISO, formatDateLong, formatDisplayDate} from '@/helpers/time/formatDate'
import {getDisplayName} from '@/helpers/user'

const props = defineProps<{
	ticket: ITicket,
}>()

// Computed properties to show the actual date every time it gets updated
const updatedSince = computed(() => formatDisplayDate(props.ticket.updated))
const updatedFormatted = computed(() => formatDateLong(props.ticket.updated))
const doneSince = computed(() => formatDisplayDate(props.ticket.done_at))
const doneFormatted = computed(() => formatDateLong(props.ticket.done_at))
</script>

<style lang="scss" scoped>
.created {
	display: flex;
	flex-direction: column;
	gap: .4rem;
	color: var(--text-muted);
	font-size: var(--text-meta-xs);
	line-height: var(--leading-normal);
	text-align: start;
}

.ticket-meta__row {
	display: flex;
	align-items: center;
	gap: .4rem;
	min-inline-size: 0;
}

.ticket-meta__icon {
	color: var(--grey-400);
	font-size: .7rem;
}
</style>
