<template>
	<template v-if="mode !== 'disabled' && prefixes !== undefined">
		<span
			v-if="isQuickAddMode"
			v-tooltip="$t('ticket.quickAddMagic.quickEntryHint')"
			class="icon is-small show-helper-text"
		>
			<Icon :icon="['far', 'circle-question']" />
		</span>
		<template v-else>
			<BaseButton
				v-tooltip="$t('ticket.quickAddMagic.hint')"
				class="icon is-small show-helper-text quick-add-magic-trigger-btn"
				:aria-label="$t('ticket.quickAddMagic.hint')"
				:class="{'is-highlighted': highlightHintIcon}"
				@click="open"
			>
				<Icon :icon="['far', 'circle-question']" />
			</BaseButton>
			<Modal
				:enabled="visible"
				:overflow="true"
				variant="hint-modal"
				@close="close"
			>
				<Card
					class="has-no-shadow quick-add-magic-help"
					:title="$t('ticket.quickAddMagic.title')"
					:show-close="true"
					@close="close"
				>
					<p>{{ $t('ticket.quickAddMagic.intro') }}</p>

					<h3>{{ $t('ticket.attributes.labels') }}</h3>
					<p>
						{{ $t('ticket.quickAddMagic.label1', {prefix: prefixes.label}) }}
						{{ $t('ticket.quickAddMagic.label2') }}
						{{ $t('ticket.quickAddMagic.multiple') }}
					</p>
					<p>
						{{ $t('ticket.quickAddMagic.label3') }}
						{{ $t('ticket.quickAddMagic.label4', {prefix: prefixes.label}) }}
					</p>

					<h3>{{ $t('ticket.attributes.priority') }}</h3>
					<p>
						{{ $t('ticket.quickAddMagic.priority1', {prefix: prefixes.priority}) }}
						{{ $t('ticket.quickAddMagic.priority2') }}
					</p>

					<h3>{{ $t('ticket.attributes.assignees') }}</h3>
					<p>
						{{ $t('ticket.quickAddMagic.assignees', {prefix: prefixes.assignee}) }}
						{{ $t('ticket.quickAddMagic.multiple') }}
					</p>

					<h3>{{ $t('quickActions.projects') }}</h3>
					<p>
						{{ $t('ticket.quickAddMagic.project1', {prefix: prefixes.project}) }}
						{{ $t('ticket.quickAddMagic.project2') }}
					</p>
					<p>
						{{ $t('ticket.quickAddMagic.project3') }}
						{{ $t('ticket.quickAddMagic.project4', {prefix: prefixes.project}) }}
					</p>

					<h3>{{ $t('ticket.quickAddMagic.dateAndTime') }}</h3>
					<p>
						{{ $t('ticket.quickAddMagic.date') }}
					</p>
					<ul>
						<!-- Not localized because these only work in english -->
						<li>Today</li>
						<li>Tonight</li>
						<li>Tomorrow</li>
						<li>Next monday</li>
						<li>This weekend</li>
						<li>Later this week</li>
						<li>Later next week</li>
						<li>Next week</li>
						<li>Next month</li>
						<li>End of month</li>
						<li>In 5 days [minutes/hours/weeks/months/years]</li>
						<li>In two weeks, in a month</li>
						<li>Tuesday ({{ $t('ticket.quickAddMagic.dateWeekday') }})</li>
						<li>02/17/2021</li>
						<li>2021-02-17</li>
						<li>17.02.2021</li>
						<li>Feb 17 ({{ $t('ticket.quickAddMagic.dateCurrentYear') }})</li>
						<li>17th ({{ $t('ticket.quickAddMagic.dateNth', {day: '17'}) }})</li>
					</ul>
					<p>{{ $t('ticket.quickAddMagic.dateTime', {time: 'at 17:00', timePM: '5pm'}) }}</p>

					<h3>{{ $t('ticket.quickAddMagic.repeats') }}</h3>
					<p>{{ $t('ticket.quickAddMagic.repeatsDescription', {suffix: 'every {amount} {type}'}) }}</p>
					<p>{{ $t('misc.forExample') }}</p>
					<ul>
						<!-- Not localized because these only work in english -->
						<li>Every day</li>
						<li>Every 3 days</li>
						<li>Every week</li>
						<li>Every 2 weeks</li>
						<li>Every month</li>
					</ul>
				</Card>
			</Modal>
		</template>
	</template>
</template>

<script setup lang="ts">
import {ref, computed} from 'vue'

import BaseButton from '@/components/base/BaseButton.vue'

import {PREFIXES} from '@/modules/quickAddMagic'
import {useAuthStore} from '@/stores/auth'
import {useQuickAddMode} from '@/composables/useQuickAddMode'

defineProps<{
	highlightHintIcon?: boolean,
}>()

const emit = defineEmits<{
	opened: []
	closed: []
}>()

const authStore = useAuthStore()
const {isQuickAddMode} = useQuickAddMode()

const visible = ref(false)
const mode = computed(() => authStore.settings.frontend_settings.quick_add_magic_mode)

const prefixes = computed(() => PREFIXES[mode.value])

function open() {
	visible.value = true
	emit('opened')
}

function close() {
	visible.value = false
	emit('closed')
}
</script>

<style lang="scss" scoped>
.show-helper-text {
	// Bulma adds pointer-events: none to the icon so we need to override it back here.
	pointer-events: auto !important;
}

.quick-add-magic-trigger-btn {
	display: inline-flex;
	align-items: center;
	justify-content: center;
	inline-size: 1.75rem;
	block-size: 1.75rem;
	padding: 0;
	background-color: transparent;
	border: 1px solid transparent;
	border-radius: var(--radius-sm, $radius);
	color: var(--text-secondary, var(--grey-500));
	transition:
		background-color $transition,
		border-color $transition,
		color $transition;

	&:hover {
		background-color: var(--surface-elevated, var(--grey-100));
		border-color: var(--border-subtle, var(--border));
		color: var(--text-primary, var(--text));
	}

	&:focus-visible {
		outline: 2px solid var(--accent-primary, var(--primary));
		outline-offset: 1px;
	}
}

.is-highlighted {
	color: var(--accent-primary, var(--primary)) !important;
}

.quick-add-magic-help {
	h3 {
		margin-block: 1.25rem .5rem;
		font-size: .9rem;
		font-weight: 700;
		color: var(--text-primary, var(--text));
	}

	h3:first-of-type {
		margin-block-start: .75rem;
	}

	p {
		margin-block-end: .5rem;
		color: var(--text-secondary, var(--text));
	}

	ul {
		margin-block-end: .75rem;
		padding-inline-start: 1.25rem;
		color: var(--text-secondary, var(--text));

		li + li {
			margin-block-start: .25rem;
		}
	}
}
</style>
