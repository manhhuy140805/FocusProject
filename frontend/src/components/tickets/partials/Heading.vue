<template>
	<div class="heading">
		<!-- A small ticket code above the title (e.g. PROJ-97), matching the
			canonical ticket address. Titles that carry the code inside their
			text keep rendering it there. -->
		<p
			v-if="ticketCode"
			class="heading__ticket-code"
		>
			{{ ticketCode }}
		</p>
		<div class="heading__title-line ticket-properties">
			<Done
				:is-done="ticket.done"
			/>
			<TicketTypeCombobox
				:ticket="ticket"
				:can-write="canWrite"
			/>
			<h1
				:key="ticketKey"
				ref="titleElement"
				class="title input"
				:class="{'disabled': !canWrite, 'is-editable': canWrite && !editing, 'is-editing': editing}"
				:contenteditable="editing ? 'true' : undefined"
				:tabindex="canWrite ? 0 : undefined"
				:aria-label="canWrite ? $t('ticket.attributes.title') : undefined"
				:spellcheck="false"
				@click="startEditing"
				@input="handleTitleInput"
				@blur="finishEditing($event.target as HTMLElement)"
				@keydown.enter.prevent.stop="handleEnter($event)"
				@keydown.esc.prevent.stop="cancel($event)"
			>
				<!-- Always rendered as spans from the title segments: one stable
					render path for editing and display. -->
				<span
					v-for="(segment, i) in titleSegments"
					:key="i"
					:class="{'nowrap-token': segment.nowrap}"
				>{{ segment.text }}</span>
			</h1>
		</div>
		<CustomTransition name="fade">
			<span
				v-if="loading && saving"
				class="save-status is-inline-flex is-align-items-center"
			>
				<span class="loader is-inline-block mie-2" />
				{{ $t('misc.saving') }}
			</span>
			<span
				v-else-if="!loading && showSavedMessage"
				class="save-status has-text-success is-inline-flex is-align-content-center"
			>
				<Icon
					icon="check"
					class="mie-2"
				/>
				{{ $t('misc.saved') }}
			</span>
		</CustomTransition>
	</div>
</template>

<script setup lang="ts">
import {ref, computed, nextTick, onMounted, onBeforeUnmount, watch} from 'vue'

import {useI18n} from 'vue-i18n'

import {error} from '@/message'
import {ticketAddressCode} from '@/helpers/ticket'
import CustomTransition from '@/components/misc/CustomTransition.vue'
import Done from '@/components/misc/Done.vue'
import TicketTypeCombobox from '@/components/tickets/workspace/TicketTypeCombobox.vue'

import {useDelayedLoading} from '@/composables/useDelayedLoading'
import {useUpdateTicketMutation} from '@/client/queries/ticketMutations'

import type {Ticket as ITicket} from '@/client/generated'

const props = defineProps<{
	ticket: ITicket,
	canWrite: boolean,
}>()

const emit = defineEmits<{
	'update:ticket': [ticket: ITicket],
}>()

const {t} = useI18n({useScope: 'global'})

const updateTicket = useUpdateTicketMutation()
const loading = useDelayedLoading(updateTicket.isPending)

// Remount the title element per ticket revision, so the contenteditable DOM
// never goes stale after edits.
const ticketKey = computed(() => `${props.ticket.id}-${props.ticket.updated ?? ''}`)

// The ticket code shown above the title mirrors the canonical address
// (identifier when usable, else "<project id>-<index>"), falling back to the
// bare #index when neither applies.
const ticketCode = computed(() => ticketAddressCode(props.ticket)
	?? (props.ticket.index ? `#${props.ticket.index}` : ''))

// Hyphenated compounds like "qa-admin" count as one word: they must not
// break across lines. CSS cannot stop the browser from breaking after a
// hyphen, so while the title is only displayed (not edited) each
// hyphenated token is wrapped in a no-wrap span. While editing the plain
// text is rendered so typing and the caret behave normally.
const titleSegments = computed(() => {
	const title = (props.ticket.title ?? '').trim()
	if (title === '') {
		return []
	}
	const segments: {text: string, nowrap: boolean}[] = []
	const hyphenated = /[\p{L}\p{N}]+(?:-[\p{L}\p{N}]+)+/gu
	let last = 0
	for (const match of title.matchAll(hyphenated)) {
		const start = match.index ?? 0
		if (start > last) {
			segments.push({text: title.slice(last, start), nowrap: false})
		}
		segments.push({text: match[0], nowrap: true})
		last = start + match[0].length
	}
	if (last < title.length) {
		segments.push({text: title.slice(last), nowrap: false})
	}
	return segments
})



// Since loading is global state, this variable ensures we're only showing the saving icon when saving the description.
const saving = ref(false)

const showSavedMessage = ref(false)

// Track if title has unsaved changes
const titleHasChanges = ref(false)

// Click-to-edit: the title is only contenteditable while the user is editing it.
const editing = ref(false)
const titleElement = ref<HTMLElement | null>(null)

async function startEditing() {
	if (!props.canWrite || editing.value) {
		return
	}

	editing.value = true
	await nextTick()

	const element = titleElement.value
	if (!element) {
		return
	}

	element.focus()

	// Put the caret at the end so typing appends instead of replacing the title.
	const range = document.createRange()
	range.selectNodeContents(element)
	range.collapse(false)
	const selection = window.getSelection()
	selection?.removeAllRanges()
	selection?.addRange(range)
}

function handleEnter(event: KeyboardEvent) {
	if (event.isComposing) {
		return
	}

	if (!editing.value) {
		void startEditing()
		return
	}

	titleElement.value?.blur()
}

async function finishEditing(element: HTMLElement) {
	if (!editing.value) {
		return
	}

	try {
		await save(element)
	} finally {
		editing.value = false
	}
}

function handleBeforeUnload(e: BeforeUnloadEvent) {
	if (titleHasChanges.value) {
		e.preventDefault()
		// Modern browsers ignore custom messages but this is still required
		e.returnValue = ''
		return ''
	}
}

onMounted(() => {
	window.addEventListener('beforeunload', handleBeforeUnload)
})

onBeforeUnmount(() => {
	window.removeEventListener('beforeunload', handleBeforeUnload)
})

// Reset titleHasChanges when the ticket changes
watch(() => props.ticket.id, () => {
	titleHasChanges.value = false
	editing.value = false
})

function handleTitleInput(event: Event) {
	const target = event.target as HTMLInputElement
	titleHasChanges.value = target.textContent !== (props.ticket.title ?? '')
}

async function save(element: HTMLElement) {
	const title = element.textContent ?? ''

	// An empty title would be discarded by the api, so revert and tell the user instead of failing silently.
	if (title.trim() === '') {
		element.textContent = props.ticket.title ?? ''
		titleHasChanges.value = false
		error({message: t('ticket.detail.titleRequired')})
		return
	}

	// We only want to save if the title was actually changed.
	// so we only continue if the ticket title changed.
	if (title === props.ticket.title) {
		return
	}

	try {
		saving.value = true
		const newTicket = await updateTicket.mutateAsync({
			...props.ticket,
			id: props.ticket.id!,
			title,
		})
		emit('update:ticket', newTicket)
		titleHasChanges.value = false
		showSavedMessage.value = true
		setTimeout(() => {
			showSavedMessage.value = false
		}, 2000)
	} finally {
		saving.value = false
	}
}

async function cancel(event: KeyboardEvent) {
	if (event.isComposing) {
		return
	}

	const element = event.target as HTMLElement
	element.textContent = props.ticket.title ?? ''
	titleHasChanges.value = false
	editing.value = false
	element.blur()
}
</script>

<style lang="scss" scoped>
.heading {
	position: relative;
	display: flex;
	flex-direction: column;
	align-items: stretch;
	gap: .25rem;
	text-transform: none;
}

.heading__ticket-code {
	margin-block: 0;
	font-size: var(--text-meta);
	font-weight: 600;
	letter-spacing: .02em;
	color: var(--grey-500);
}

// One compact row: color bubble, ticket code, done indicator and title.
.heading__title-line {
	display: flex;
	align-items: center;
	gap: .5rem;
	min-inline-size: 0;
	flex-wrap: wrap;

	// The title takes the remaining space of the row, so type and
	// title always share one line. A zero flex basis keeps the title from
	// dropping to its own row while the row still has free space.
	.title.input {
		flex: 1 1 0;
		min-inline-size: 0;
	}
}

.title {
	margin-block-end: 0;
}

// Out of flow so it doesn't squeeze the title while visible.
.save-status {
	position: absolute;
	inset-block-start: 100%;
	inset-inline-end: 0;
	font-size: .875rem;
}

.title.input {
	min-block-size: $ticket-title-height;
	margin-inline-end: 0;

	// The generic `.input` class (shared with real form inputs) resolves to
	// display: inline-flex, which turns the title's segment spans into
	// side-by-side flex "columns" instead of flowing text. The title must
	// lay out like a plain heading.
	display: block;

	// OpenProject-style work package title: prominent but compact. The
	// weight beats the global heading rule, which pins headings to 400.
	font-size: 1.3125rem;
	font-weight: 600 !important;
	line-height: 1.3;

	// Undo the global balanced heading wrap: the title must fill the full
	// input width before it wraps to the next line.
	text-wrap: initial;

	// Words only break at spaces and after hyphens between words — never
	// in the middle of a word.
	word-break: normal;
	overflow-wrap: break-word;

	.nowrap-token {
		white-space: nowrap;
	}

	// Plane-style inline title: looks like text until hovered or being edited.
	&.is-editable {
		cursor: text;
		border-color: transparent;
		background: transparent;

		&:hover,
		&:focus-visible {
			border-color: var(--grey-300);
			background: var(--surface-primary);
		}
	}

	&.is-editing {
		cursor: text;
	}

	@media screen and (max-width: $tablet) {
		margin: 0 -.3rem .5rem; // the title has 0.3rem padding - this make the text inside of it align with the rest
	}
}

.ticket-properties {
	display: flex;
	flex-direction: row;
	align-items: center;
	// Stretch to the full column width so the title can use all the
	// horizontal space instead of stopping at its content width.
	align-self: stretch;
	gap: .5rem;
}
</style>
