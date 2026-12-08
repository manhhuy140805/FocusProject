<template>
	<div class="created task-meta">
		<span class="task-meta__row">
			<Icon
				icon="user"
				class="task-meta__icon"
				aria-hidden="true"
			/>
			<time
				v-tooltip="formatDateLong(task.created)"
				:datetime="formatISO(task.created)"
			>
				<i18n-t
					keypath="task.detail.created"
					scope="global"
				>
					<span>{{ formatDisplayDate(task.created) }}</span>
					{{ getDisplayName(task.created_by) }}
				</i18n-t>
			</time>
		</span>
		<span
			v-if="+new Date(task.created ?? 0) !== +new Date(task.updated ?? 0)"
			class="task-meta__row"
		>
			<Icon
				icon="pen"
				class="task-meta__icon"
				aria-hidden="true"
			/>
			<time
				v-tooltip="updatedFormatted"
				:datetime="formatISO(task.updated)"
			>
				<i18n-t
					keypath="task.detail.updated"
					scope="global"
				>
					<span>{{ updatedSince }}</span>
				</i18n-t>
			</time>
		</span>
		<span
			v-if="task.done"
			class="task-meta__row"
		>
			<Icon
				icon="check"
				class="task-meta__icon"
				aria-hidden="true"
			/>
			<time
				v-tooltip="doneFormatted"
				:datetime="formatISO(task.done_at)"
			>
				<i18n-t
					keypath="task.detail.doneAt"
					scope="global"
				>
					<span>{{ doneSince }}</span>
				</i18n-t>
			</time>
		</span>
	</div>
</template>

<script lang="ts" setup>
import {computed} from 'vue'
import type {Task as ITask} from '@/client/generated'
import {formatISO, formatDateLong, formatDisplayDate} from '@/helpers/time/formatDate'
import {getDisplayName} from '@/helpers/user'

const props = defineProps<{
	task: ITask,
}>()

// Computed properties to show the actual date every time it gets updated
const updatedSince = computed(() => formatDisplayDate(props.task.updated))
const updatedFormatted = computed(() => formatDateLong(props.task.updated))
const doneSince = computed(() => formatDisplayDate(props.task.done_at))
const doneFormatted = computed(() => formatDateLong(props.task.done_at))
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

.task-meta__row {
	display: flex;
	align-items: center;
	gap: .4rem;
	min-inline-size: 0;
}

.task-meta__icon {
	color: var(--grey-400);
	font-size: .7rem;
}
</style>
