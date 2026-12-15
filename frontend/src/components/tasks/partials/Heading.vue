<template>
	<div class="heading">
		<!-- Compact OpenProject/Linear-style title line: ticket code, work
			package type and title share one row. -->
		<div class="heading__title-line task-properties">
			<ColorBubble
				v-if="task.hex_color !== ''"
				:color="getHexColor(task.hex_color)"
			/>
			<BaseButton
				class="task-id-button"
				@click="copyUrl"
			>
				<span class="title task-id">
					{{ textIdentifier }}
				</span>
			</BaseButton>
			<Done
				:is-done="task.done"
			/>
			<h1
				ref="titleElement"
				class="title input"
				:class="{'disabled': !canWrite, 'is-editable': canWrite && !editing, 'is-editing': editing}"
				:contenteditable="editing ? 'true' : undefined"
				:tabindex="canWrite ? 0 : undefined"
				:aria-label="canWrite ? $t('task.attributes.title') : undefined"
				:spellcheck="false"
				@click="startEditing"
				@input="handleTitleInput"
				@blur="finishEditing($event.target as HTMLElement)"
				@keydown.enter.prevent.stop="handleEnter($event)"
				@keydown.esc.prevent.stop="cancel($event)"
			>
				<template v-if="!editing && typePrefix !== ''">
					<span class="task-type">{{ typePrefix }}</span>{{ titleWithoutType }}
				</template>
				<template v-else>
					{{ (task.title ?? '').trim() }}
				</template>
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
import {useRouter} from 'vue-router'
import {useI18n} from 'vue-i18n'

import {error} from '@/message'
import BaseButton from '@/components/base/BaseButton.vue'
import CustomTransition from '@/components/misc/CustomTransition.vue'
import ColorBubble from '@/components/misc/ColorBubble.vue'
import Done from '@/components/misc/Done.vue'

import {useCopyToClipboard} from '@/composables/useCopyToClipboard'
import {useDelayedLoading} from '@/composables/useDelayedLoading'
import {useUpdateTaskMutation} from '@/client/queries/taskMutations'

import type {Task as ITask} from '@/client/generated'
import {getHexColor, getTaskIdentifier, taskRoute} from '@/helpers/task'

const props = defineProps<{
	task: ITask,
	canWrite: boolean,
}>()

const emit = defineEmits<{
	'update:task': [task: ITask],
}>()

const router = useRouter()
const copy = useCopyToClipboard()
const {t} = useI18n({useScope: 'global'})

async function copyUrl() {
	const route = router.resolve(taskRoute(props.task))
	const absoluteURL = new URL(route.href, window.location.origin).href

	await copy(absoluteURL)
}

const updateTask = useUpdateTaskMutation()
const loading = useDelayedLoading(updateTask.isPending)

const textIdentifier = computed(() => getTaskIdentifier(props.task))

// A leading "[EPIC]"/"[FEATURE]"/… tag in the title doubles as the work
// package type: shown as a bold blue uppercase token while the title is
// read-only, and edited as plain text once the title is being edited.
const TYPE_PREFIX_RE = /^\[[^\]]+\]\s*/
const typePrefix = computed(() => (props.task.title ?? '').trim().match(TYPE_PREFIX_RE)?.[0]?.trim() ?? '')
const titleWithoutType = computed(() => (props.task.title ?? '').trim().replace(TYPE_PREFIX_RE, ''))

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

// Reset titleHasChanges when the task changes
watch(() => props.task.id, () => {
	titleHasChanges.value = false
	editing.value = false
})

function handleTitleInput(event: Event) {
	const target = event.target as HTMLInputElement
	titleHasChanges.value = target.textContent !== (props.task.title ?? '')
}

async function save(element: HTMLElement) {
	const title = element.textContent ?? ''

	// An empty title would be discarded by the api, so revert and tell the user instead of failing silently.
	if (title.trim() === '') {
		element.textContent = props.task.title ?? ''
		titleHasChanges.value = false
		error({message: t('task.detail.titleRequired')})
		return
	}

	// We only want to save if the title was actually changed.
	// so we only continue if the task title changed.
	if (title === props.task.title) {
		return
	}

	try {
		saving.value = true
		const newTask = await updateTask.mutateAsync({
			...props.task,
			id: props.task.id!,
			title,
		})
		emit('update:task', newTask)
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
	element.textContent = props.task.title ?? ''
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

// One compact row: color bubble, ticket code, done indicator and title.
.heading__title-line {
	display: flex;
	align-items: center;
	gap: .5rem;
	min-inline-size: 0;
	flex-wrap: wrap;

	.color-bubble {
		flex-shrink: 0;
	}

	// The title takes the remaining space of the row and wraps inside
	// itself, so code, type and title start on one shared line.
	.title.input {
		flex: 1 1 20rem;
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
	min-block-size: $task-title-height;
	margin-inline-end: 0;

	// OpenProject-style work package title: prominent but compact. The
	// weight beats the global heading rule, which pins headings to 400.
	font-size: 1.5rem;
	font-weight: 600 !important;
	line-height: 1.3;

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

.title.task-id {
	// Compact ticket code, same size as the title but quiet.
	font-size: 1.5rem;
	font-weight: 500;
	line-height: 1.2;
	letter-spacing: .01em;
	color: var(--grey-400);
	white-space: nowrap;
}

.task-id-button {
	padding: 0;
	border: 0;
	background: transparent;
	box-shadow: none;

	&:hover,
	&:focus-visible {
		background: transparent;
		color: var(--grey-500);
	}
}

.task-type {
	// The [EPIC]/[FEATURE] tag in the title, styled like a work package
	// type. A fixed blue keeps it readable in both theme variants, since the
	// theme's --primary follows the project accent (monochrome here).
	color: #2563eb;
	font-weight: 700;
	text-transform: uppercase;
	letter-spacing: .02em;
}

.color-bubble {
	block-size: .75rem;
	inline-size: .75rem;
}

.task-properties {
	display: flex;
	flex-direction: row;
	align-items: center;
	align-self: flex-start;
	gap: .5rem;
}
</style>
