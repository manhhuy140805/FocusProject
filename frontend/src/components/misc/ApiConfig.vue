<template>
	<!-- Everything is teleported to body so the button and its popover pin to the
	     real viewport corner: ancestors with overflow-x: clip (see .app-content) or
	     route-transition transforms would otherwise clip/hijack fixed positioning. -->
	<Teleport to="body">
		<div
			ref="popoverRoot"
			class="api-config__floating"
			v-bind="$attrs"
		>
			<ButtonLink
				class="api-config__change-button"
				aria-haspopup="dialog"
				:aria-expanded="popoverOpen"
				@click="togglePopover"
			>
				<Icon icon="cog" />
				<span>{{ $t('apiConfig.change') }}</span>
			</ButtonLink>

			<!-- Popover opens right below the button, anchored to its corner. -->
			<Transition name="api-config-pop">
				<div
					v-if="popoverOpen"
					class="api-config__popover"
					role="dialog"
					:aria-label="$t('apiConfig.url')"
					@keydown.esc.stop="closePopover"
				>
					<label
						class="label"
						for="api-url"
					>{{ $t('apiConfig.url') }}</label>
					<input
						id="api-url"
						v-model="apiUrl"
						v-focus
						class="input"
						:placeholder="$t('apiConfig.urlPlaceholder')"
						required
						type="url"
						@keyup.enter="setApiUrl"
					>
					<XButton
						:disabled="apiUrl === ''"
						class="api-config__save-button"
						@click="setApiUrl"
					>
						{{ $t('apiConfig.change') }}
					</XButton>

					<Message
						v-if="errorMsg !== ''"
						variant="danger"
						class="mbs-2"
					>
						{{ errorMsg }}
					</Message>
				</div>
			</Transition>
		</div>
	</Teleport>
</template>

<script setup lang="ts">
import {ref, computed, watch, onBeforeUnmount} from 'vue'
import {useI18n} from 'vue-i18n'
import {parseURL} from 'ufo'

import {checkAndSetApiUrl} from '@/helpers/checkAndSetApiUrl'
import {success} from '@/message'

import Message from '@/components/misc/Message.vue'
import ButtonLink from '@/components/misc/ButtonLink.vue'

const props = withDefaults(defineProps<{
	configureOpen?: boolean
}>(), {
	configureOpen: false,
})

const emit = defineEmits<{
	'foundApi': [url: string],
}>()

// The component root is a <Teleport>, so Vue cannot auto-inherit fallthrough
// attributes (e.g. class="mbe-4" from NoAuthWrapper). Bind them manually.
defineOptions({inheritAttrs: false})

const apiUrl = ref(window.API_URL)
const popoverOpen = ref(window.API_URL === '')

const popoverRoot = ref<HTMLElement | null>(null)

// Because we're only using this to parse the hostname, it should be fine to just prefix with http:// 
// regardless of whether the url is actually reachable under http.
const apiDomain = computed(() => parseURL(apiUrl.value, 'http://').host || parseURL(window.location.href).host)

watch(() => props.configureOpen, (value) => {
	popoverOpen.value = value
}, {immediate: true})

function togglePopover() {
	popoverOpen.value = !popoverOpen.value
	if (popoverOpen.value) {
		// Fresh start on every open
		errorMsg.value = ''
	}
}

function closePopover() {
	popoverOpen.value = false
}

// Close when clicking outside of the button + popover pair.
function onClickOutside(e: MouseEvent) {
	const root = popoverRoot.value
	if (root && !root.contains(e.target as Node)) {
		popoverOpen.value = false
	}
}

watch(popoverOpen, (open) => {
	if (typeof document === 'undefined') return
	if (open) {
		document.addEventListener('mousedown', onClickOutside, true)
	} else {
		document.removeEventListener('mousedown', onClickOutside, true)
	}
})

onBeforeUnmount(() => {
	document.removeEventListener('mousedown', onClickOutside, true)
})

const {t} = useI18n({useScope: 'global'})

const errorMsg = ref('')

async function setApiUrl() {
	if (apiUrl.value === '') {
		// Don't try to check and set an empty url
		errorMsg.value = t('apiConfig.urlRequired')
		return
	}

	try {
		const url = await checkAndSetApiUrl(apiUrl.value)

		if (url === '') {
			// If the config setter function could not figure out a url
			throw new Error('URL cannot be empty.')
		}

		// Set it + save it to local storage to save us the hoops
		errorMsg.value = ''
		apiUrl.value = url
		success({message: t('apiConfig.success', {domain: apiDomain.value})})
		popoverOpen.value = false
		emit('foundApi', apiUrl.value)
	} catch (_e) {
		// Still not found, url is still invalid
		errorMsg.value = t('apiConfig.error', {domain: apiDomain.value})
	}
}
</script>

<style lang="scss" scoped>
.api-config__floating {
	// Both children are position: fixed themselves; the wrapper only groups them
	// for outside-click detection.
	position: static;
	// The root is teleported to <body>; stray margin/utility classes on it would
	// add phantom space below the 100vh auth pages and cause a scrollbar.
	margin: 0;
}

.api-config__change-button {
	position: fixed;
	inset-block-start: var(--space-4, 1rem);
	inset-inline-end: calc(var(--space-4, 1rem) + 3rem);
	z-index: 100;
	block-size: 2.25rem;
	padding-inline: 0.75rem;
	gap: 0.375rem;
	background: var(--scheme-main, var(--white, #ffffff));
	border: 1px solid var(--border-subtle, var(--border));
	border-radius: var(--radius-md, $radius);
	box-shadow: var(--shadow-xs, 0 1px 2px rgb(0 0 0 / 6%));
	color: var(--text, var(--grey-800));
	font-size: 0.875rem;
	font-weight: 500;
	transition:
		background-color var(--transition-fast, 120ms ease),
		border-color var(--transition-fast, 120ms ease),
		box-shadow var(--transition-fast, 120ms ease);

	&:hover {
		background: var(--surface-elevated, var(--grey-100));
		border-color: var(--border, var(--grey-500));
		box-shadow: var(--shadow-sm, 0 1px 3px rgb(0 0 0 / 10%));
	}
}

.api-config__popover {
	position: fixed;
	// Right below the button row, anchored to the button's edge.
	inset-block-start: calc(var(--space-4, 1rem) + 2.25rem + 0.5rem);
	inset-inline-end: calc(var(--space-4, 1rem) + 3rem);
	z-index: 100;
	inline-size: min(22rem, calc(100vw - 2 * var(--space-4, 1rem)));
	padding: var(--space-4, 1rem);
	display: flex;
	flex-direction: column;
	gap: 0.75rem;
	background: var(--scheme-main, var(--white, #ffffff));
	border: 1px solid var(--border-subtle, var(--border));
	border-radius: var(--radius-lg, var(--radius-md, 0.5rem));
	box-shadow: var(--shadow-lg, 0 10px 15px -3px rgb(0 0 0 / 10%), 0 4px 6px -4px rgb(0 0 0 / 10%));

	.input {
		border-radius: var(--radius-md, $radius);
	}
}

.api-config__save-button {
	align-self: flex-end;
}

.api-config-pop-enter-active,
.api-config-pop-leave-active {
	transition:
		opacity var(--transition-fast, 120ms ease),
		transform var(--transition-fast, 120ms ease);
	transform-origin: top;
}

.api-config-pop-enter-from,
.api-config-pop-leave-to {
	opacity: 0;
	transform: translateY(-0.25rem) scale(0.98);
}
</style>
