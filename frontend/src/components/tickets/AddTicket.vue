<template>
	<div
		ref="ticketAdd"
		class="ticket-add"
	>
		<div class="add-ticket__field field">
			<p class="control ticket-input-wrapper">
				<label
					class="is-sr-only"
					:for="textareaId"
				>
					{{ $t('project.list.addPlaceholder') }}
				</label>
				<span class="icon is-small ticket-icon">
					<Icon icon="tickets" />
				</span>
				<textarea
					:id="textareaId"
					ref="newTicketInput"
					v-model="newTicketTitle"
					v-focus="autofocus"
					class="add-ticket-textarea input"
					:class="{'textarea-empty': newTicketTitle === ''}"
					:placeholder="$t('project.list.addPlaceholder')"
					:maxlength="MaxTicketTitleLength"
					:aria-describedby="errorMessage !== '' ? errorId : undefined"
					rows="1"
					@keydown="resetEmptyTitleError"
					@keydown.enter="handleEnter"
					@keydown.esc="blurTicketInput"
				/>
				<QuickAddMagic
					:highlight-hint-icon="ticketAddHovered"
				/>
			</p>
			<p class="control">
				<XButton
					class="add-ticket-button"
					:aria-disabled="showLoading || isSubmitting || undefined"
					icon="plus"
					:loading="showLoading"
					:aria-label="$t('project.list.add')"
					@click="addTicket()"
				>
					<span class="button-text">
						{{ $t('project.list.add') }}
					</span>
				</XButton>
			</p>
		</div>
		<Expandable :open="errorMessage !== ''">
			<p
				v-if="errorMessage !== ''"
				:id="errorId"
				class="pbs-3 mbs-0 help is-danger add-ticket-error"
				role="alert"
			>
				{{ errorMessage }}
			</p>
		</Expandable>
	</div>
</template>

<script setup lang="ts">
import {assertClientRequestContext, captureClientRequestContext} from '@/client/requestContext'
import {useCreateTicketRelationMutation} from '@/client/queries/ticketMutations'
import {computed, ref} from 'vue'
import {useI18n} from 'vue-i18n'
import {useElementHover} from '@vueuse/core'
import {useRouter} from 'vue-router'

import {RELATION_KIND} from '@/types/IRelationKind'
import type {Ticket as ITicket} from '@/client/generated'

import Expandable from '@/components/base/Expandable.vue'
import QuickAddMagic from '@/components/tickets/partials/QuickAddMagic.vue'
import {parseSubticketsViaIndention, type TicketWithParent} from '@/helpers/parseSubticketsViaIndention'
import {getLabelsFromPrefix} from '@/modules/quickAddMagic'
import {runWrites} from '@/helpers/runWrites'
import {error} from '@/message'

import {useAuthStore} from '@/stores/auth'
import {useConfigStore} from '@/stores/config'
import {reportSkippedLabels, useQuickAddTicket} from '@/composables/useQuickAddTicket'

import {useAutoHeightTextarea} from '@/composables/useAutoHeightTextarea'
import {useDelayedLoading} from '@/composables/useDelayedLoading'

const {autofocus = true} = defineProps<{
	autofocus?: boolean,
}>()

const emit = defineEmits<{
	ticketsAdded: [tickets: ITicket[]],
}>()

const textareaId = computed(() => `ticket-add-textarea-${Math.random().toString(36).substr(2, 9)}`)
const errorId = computed(() => `${textareaId.value}-error`)

// Matches MaxTicketTitleLength in pkg/models/tickets.go; the API rejects longer titles.
const MaxTicketTitleLength = 1000

const newTicketTitle = ref('')
const {textarea: newTicketInput} = useAutoHeightTextarea(newTicketTitle)
const isSubmitting = ref(false)

const {t} = useI18n({useScope: 'global'})
const authStore = useAuthStore()
const configStore = useConfigStore()
const {createNewTicketsBulk, findProjectId, ensureLabelsExist, isLoading: loading} = useQuickAddTicket()
const showLoading = useDelayedLoading(loading)
const createRelationMutation = useCreateTicketRelationMutation()
const router = useRouter()

// enable only if we don't have a modal
// onStartTyping(() => {
// 	if (newTicketInput.value === null || document.activeElement === newTicketInput.value) {
// 		return
// 	}
// 	newTicketInput.value.focus()
// })

const ticketAdd = ref<HTMLElement | null>(null)
const ticketAddHovered = useElementHover(ticketAdd)

const errorMessage = ref('')

function resetEmptyTitleError() {
	if (!newTicketTitle.value.trim()) {
		errorMessage.value = ''
	}
}

async function addTicket() {
	if (isSubmitting.value) {
		return
	}

	const title = newTicketTitle.value.trim()
	if (title === '') {
		errorMessage.value = t('project.create.addTitleRequired')
		return
	}

	if (title.length > MaxTicketTitleLength) {
		errorMessage.value = t('error.2002')
		return
	}

	errorMessage.value = ''
	isSubmitting.value = true

	try {
		const context = captureClientRequestContext()
		const ticketTitleBackup = newTicketTitle.value
		// Keyed by the title the ticket had before quick add magic parsed it. A Map,
		// because a user-entered `__proto__` would corrupt plain-object lookups.
		const createdTickets = new Map<ITicket['title'], ITicket>()
		const ticketsToCreate = parseSubticketsViaIndention(title, authStore.settings.frontend_settings.quick_add_magic_mode)

		// We ensure all labels exist prior to passing them down to the create ticket method
		// In the store it will only ever see one ticket at a time so there's no way to reliably 
		// check if a new label was created before (because everything happens async).
		const allLabels = ticketsToCreate.map(({title}) => getLabelsFromPrefix(title, authStore.settings.frontend_settings.quick_add_magic_mode) ?? [])
		const requestedLabels = [...new Set(allLabels.flat())]
		const {skipped} = await ensureLabelsExist(requestedLabels, context)
		assertClientRequestContext(context)

		// Skipped labels (e.g. link shares may not create them) don't block ticket creation; just tell the user.
		reportSkippedLabels(skipped)

		let currentProjectId = authStore.settings.default_project_id
		if (typeof router.currentRoute.value.params.projectId !== 'undefined') {
			currentProjectId = Number(router.currentRoute.value.params.projectId)
		}

		try {
			if (newTicketTitle.value === ticketTitleBackup) {
				newTicketTitle.value = ''
			}

			const entries = await Promise.all(ticketsToCreate
				.filter(({title}) => title !== '')
				.map(async ({title, project}) => ({
					title,
					project_id: (project !== null
						? await findProjectId({project, projectId: 0})
						: currentProjectId) || authStore.settings.default_project_id || 0,
				})))

			// Input like a lone bullet passes the empty check but parses to nothing.
			if (entries.length === 0) {
				newTicketTitle.value = ticketTitleBackup
				errorMessage.value = t('project.create.addTitleRequired')
				return
			}

			// Separate from createdTickets: duplicate lines create two tickets but collapse
			// into a single map entry.
			const allCreated: ITicket[] = []

			assertClientRequestContext(context)
			const bulk = await createNewTicketsBulk(entries)
			entries.forEach(({title}, index) => {
				const ticket = bulk.tickets[index]
				if (ticket === null) {
					return
				}
				createdTickets.set(title, ticket)
				allCreated.push(ticket)
			})

			const allParentTickets = ticketsToCreate.filter(t => t.parent !== null).map(t => t.parent)
			const createRelation = async (t: TicketWithParent) => {
				const createdTicket = createdTickets.get(t.title)
				if (typeof createdTicket === 'undefined') {
					return
				}

				const isParent = allParentTickets.includes(t.title)
				if (t.parent === null && !isParent) {
					return
				}

				const createdParentTicket = createdTickets.get(t.parent ?? '')
				if (typeof createdTicket === 'undefined' || typeof createdParentTicket === 'undefined') {
					return
				}

				assertClientRequestContext(context)
				const rel = await createRelationMutation.mutateAsync({
					ticketId: createdTicket.id!,
					other_ticket_id: createdParentTicket.id,
					relation_kind: RELATION_KIND.PARENTTICKET,
				})

				return rel
			}

			try {
				await runWrites(ticketsToCreate, createRelation, configStore.concurrent_writes)
			} catch (e) {
				// The tickets themselves exist by now — reporting and moving on beats
				// restoring the input and letting the user duplicate all of them.
				error(e)
			}

			assertClientRequestContext(context)
			if (allCreated.length > 0) {
				emit('ticketsAdded', allCreated)
			}

			if (bulk.error !== null) {
				newTicketTitle.value = ticketTitleBackup
				error(bulk.error)
			}
		} catch (e) {
			newTicketTitle.value = ticketTitleBackup
			if (e instanceof Error && e.message === 'NO_PROJECT') {
				errorMessage.value = t('project.create.addProjectRequired')
				return
			}
			throw e
		}
	} finally {
		isSubmitting.value = false
	}
}

function handleEnter(e: KeyboardEvent) {
	// when pressing shift + enter we want to continue as we normally would. Otherwise, we want to create 
	// the new ticket(s). The vue event modifier don't allow this, hence this method.
	if (e.shiftKey) {
		return
	}

	if (e.isComposing) {
		return
	}

	e.preventDefault()
	addTicket()
}

function focusTicketInput() {
	newTicketInput.value?.focus()
}

function blurTicketInput() {
	newTicketInput.value?.blur()
}

defineExpose({
	focusTicketInput,
})
</script>

<style lang="scss" scoped>
.ticket-add,
	// overwrite bulma styles
.ticket-add .add-ticket__field {
	margin-block-end: 0;
}

.ticket-add .add-ticket__field {
	display: flex;
	justify-content: flex-start;
	align-items: stretch;
	gap: .75rem;

	.control {
		flex-shrink: 0;
		margin-block-end: 0;
	}
}

.ticket-input-wrapper {
	position: relative;
	flex-shrink: 1;
	flex-grow: 1;

	textarea {
		padding-inline: 2.75rem;
		background-color: var(--surface-elevated, var(--scheme-main-bis));
		border: 1px solid var(--border-subtle, var(--border));
		border-radius: var(--radius-md, $radius);
		color: var(--text-primary, var(--text));
		box-shadow: none;

		&::placeholder {
			color: var(--text-secondary, var(--grey-500));
		}

		&:hover {
			border-color: var(--border, var(--grey-300));
		}

		&:focus,
		&:focus-visible {
			border-color: var(--accent-primary, var(--primary));
			outline: 2px solid var(--accent-primary, var(--primary));
			outline-offset: 1px;
			box-shadow: none;
		}
	}

	.icon {
		color: var(--text-secondary, var(--grey-300));
	}

	.ticket-icon, 
	:deep(.quick-add-magic-trigger-btn) {
		position: absolute;
		inset-block-start: .625rem;
	}

	:deep(.quick-add-magic-trigger-btn) {
		inset-inline-end: .625rem;
	}

	.ticket-icon {
		inset-inline-start: 1rem;
	}
}

.add-ticket-button {
	block-size: 100% !important;
	white-space: nowrap;

	@media screen and (max-width: $tablet) {
		.button-text {
			display: none;
		}

		:deep(.icon) {
			margin: 0 !important;
		}
	}
}

.add-ticket-textarea {
	transition: border-color $transition, outline-color $transition;
	resize: none;
	min-block-size: 2.75rem;
}

// Adding this class when the textarea has no text prevents the textarea from wrapping the placeholder.
.textarea-empty {
	white-space: nowrap;
	text-overflow: ellipsis;
}

.control .icon {
	transition: all $transition;
	z-index: 4;
}

.add-ticket-error {
	color: var(--danger-text, var(--danger));
	font-size: .85rem;
}

</style>

<style>
button.show-helper-text {
	inset-inline-end: 0;
}
</style>
