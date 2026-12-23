<template>
	<Dropdown
		class="ticket-type-combobox"
	>
		<template #trigger="{toggleOpen, open}">
			<BaseButton
				id="ticket-detail-type-trigger"
				class="ticket-type-trigger"
				:aria-label="t('ticket.detail.type')"
				:aria-expanded="open"
				:disabled="!canWrite || addLabelMutation.isPending.value"
				@click="toggleOpen"
			>
				<!-- The type token is the same label chip the label management
					page renders. -->
				<LabelChip
					v-if="currentLabel"
					:label="currentLabel"
					class="ticket-type"
				/>
				<span
					v-else-if="currentType"
					class="ticket-type"
				>
					{{ currentType }}
				</span>
				<span
					v-else
					class="ticket-type is-empty"
				>
					{{ t('ticket.detail.type') }}
				</span>
			</BaseButton>
		</template>
		<template #default="{close}">
			<ul
				class="ticket-type-options"
				role="listbox"
				:aria-label="t('ticket.detail.type')"
			>
				<li
					v-for="label in availableLabels"
					:key="label.id"
				>
					<button
						type="button"
						role="option"
						class="ticket-type-option"
						:class="{'is-selected': isSelected(label)}"
						:aria-selected="isSelected(label)"
						@click="selectLabel(label, close)"
					>
						<span class="ticket-type-option__check">
							<Icon
								v-if="isSelected(label)"
								icon="check"
							/>
						</span>
						<LabelChip
							:label="label"
							class="ticket-type-option__chip"
						/>
					</button>
				</li>
				<li
					v-if="availableLabels.length === 0"
					class="ticket-type-options__empty"
				>
					{{ t('ticket.detail.noTypeLabels') }}
				</li>
			</ul>
		</template>
	</Dropdown>
</template>

<script setup lang="ts">
import {computed} from 'vue'
import {useI18n} from 'vue-i18n'
import {useQuery} from '@tanstack/vue-query'

import type {Label, Ticket as ITicket} from '@/client/generated'

import Dropdown from '@/components/misc/Dropdown.vue'
import BaseButton from '@/components/base/BaseButton.vue'
import LabelChip from '@/components/tickets/partials/Label.vue'
import Icon from '@/components/misc/Icon.ts'

import {
	getTicketTypeLabel,
	getTicketTypeTitle,
	stripTitleTypePrefix,
} from '@/helpers/ticketType'
import {labelsQuery} from '@/client/queries/labels'
import {useAddTicketLabelMutation, useUpdateTicketMutation} from '@/client/queries/ticketMutations'
import {error, success} from '@/message'

const props = defineProps<{
	ticket: ITicket,
	canWrite: boolean,
}>()

const {t} = useI18n({useScope: 'global'})

const labelsQueryResult = useQuery(labelsQuery())
const addLabelMutation = useAddTicketLabelMutation()
const updateTicket = useUpdateTicketMutation()

// The dropdown offers the labels that already exist in the account — the
// work package type is one of them, not a freshly created label.
const availableLabels = computed<Label[]>(() => labelsQueryResult.data.value ?? [])

// The current work package type: the ticket's label, or the legacy "[EPIC]"
// style title prefix for tickets that predate the combobox.
const currentType = computed(() => getTicketTypeTitle(props.ticket))
const currentLabel = computed(() => getTicketTypeLabel(props.ticket))

function isSelected(label: Label): boolean {
	return getTicketTypeLabel(props.ticket)?.id === label.id
}

async function selectLabel(label: Label, close: () => void) {
	const hasLegacyPrefix = (props.ticket.title ?? '').trim().startsWith('[')
	if (!props.canWrite || props.ticket.id === undefined || (isSelected(label) && !hasLegacyPrefix)) {
		return
	}

	try {
		// A ticket carries a single label: adding one replaces the previous
		// one, which is exactly the type change.
		await addLabelMutation.mutateAsync({
			ticketId: props.ticket.id,
			label: {...label, id: label.id!},
		})

		// Tickets created before the combobox carried the type as a "[EPIC]"
		// title prefix; drop it once it names the selected type so the type
		// is not shown twice.
		const strippedTitle = stripTitleTypePrefix(props.ticket.title ?? '', label.title ?? '')
		if (strippedTitle !== (props.ticket.title ?? '')) {
			await updateTicket.mutateAsync({
				...props.ticket,
				id: props.ticket.id,
				title: strippedTitle,
			})
		}

		success({message: t('ticket.label.addSuccess')})
	} catch (e) {
		error(e)
	} finally {
		close()
	}
}
</script>

<style lang="scss" scoped>
// The shared Dropdown draws a hover-bridge pseudo element over its menu;
// here it would swallow every click on the type options.
.ticket-type-combobox :deep(.dropdown-menu::before) {
	display: none;
}

.ticket-type-trigger {
	display: inline-flex;
	align-items: baseline;
	gap: .25rem;
	padding: 0;
	border: 0;
	background: transparent;
	box-shadow: none;
	color: inherit;

	&:hover,
	&:focus-visible {
		background: transparent;

		.ticket-type {
			text-decoration: underline;
			text-decoration-color: color-mix(in srgb, #2563eb 50%, transparent);
		}
	}

	&[disabled] {
		cursor: default;
		opacity: 1;
	}
}

.ticket-type {
	// The work package type token in the title line. The colored chip look
	// comes from the shared Label component; plain text tokens (legacy
	// title prefix or placeholder) keep the accent blue.
	font-size: 1.0625rem;
	font-weight: 700;
	letter-spacing: .02em;

	// The chip variant keeps the same, slightly larger type size.
	&.tag {
		font-size: 1.0625rem;
	}

	&:not(.tag) {
		color: #2563eb;
		text-transform: uppercase;
	}

	&.is-empty {
		color: var(--grey-400);
	}
}

.ticket-type-chevron {
	color: #2563eb;
	font-size: .625rem;
	align-self: center;
}

.ticket-type-options {
	list-style: none;
	margin: 0;
	padding: .25rem;
	min-inline-size: 10rem;
	max-block-size: 16rem;
	overflow-y: auto;
}

.ticket-type-option {
	display: flex;
	align-items: center;
	gap: .5rem;
	inline-size: 100%;
	padding: .375rem .5rem;
	border: 0;
	border-radius: var(--radius-sm);
	background: transparent;
	color: var(--text);
	font: inherit;
	font-size: var(--text-meta);
	text-align: start;
	cursor: pointer;
	transition: background-color var(--transition-fast);

	&:hover,
	&:focus-visible {
		background: var(--grey-100);
	}

	&.is-selected {
		font-weight: 600;
	}

	.ticket-type-option__check {
		display: inline-flex;
		justify-content: center;
		inline-size: .875rem;
		color: var(--primary);
	}

	.ticket-type-option__chip {
		font-size: .875rem;
	}
}

.ticket-type-options__empty {
	padding: .375rem .5rem;
	color: var(--text-muted);
	font-size: var(--text-meta);
}
</style>
