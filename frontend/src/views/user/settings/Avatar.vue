<template>
	<Card :title="$t('user.settings.avatar.title')">
		<Message v-if="avatarProvider === 'ldap'">
			{{ $t('user.settings.avatar.ldap') }}
		</Message>

		<Message v-else-if="avatarProvider === 'openid'">
			{{ $t('user.settings.avatar.openid', {provider: authStore.info?.auth_provider}) }}
		</Message>

		<template v-else>
			<fieldset class="avatar-providers">
				<legend class="is-sr-only">
					{{ $t('user.settings.avatar.title') }}
				</legend>
				<label
					v-for="(label, providerId) in AVATAR_PROVIDERS"
					:key="providerId"
					class="avatar-provider"
					:class="{'is-selected': avatarProvider === providerId}"
				>
					<input
						v-model="avatarProvider"
						name="avatarProvider"
						type="radio"
						:value="providerId"
					>
					<span>{{ label }}</span>
				</label>
			</fieldset>

			<template v-if="avatarProvider === 'upload'">
				<input
					ref="avatarUploadInput"
					accept="image/*"
					class="is-hidden"
					type="file"
					@change="cropAvatar"
				>

				<XButton
					v-if="!isCropAvatar"
					class="is-fullwidth"
					:loading="saving || loading"
					@click="avatarUploadInput.click()"
				>
					{{ $t('user.settings.avatar.uploadAvatar') }}
				</XButton>
				<template v-else>
					<Cropper
						ref="cropper"
						:src="avatarToCrop"
						:stencil-props="{aspectRatio: 1}"
						class="mbe-4 cropper"
						@ready="() => loading = false"
					/>
					<XButton
						v-cy="'uploadAvatar'"
						class="is-fullwidth"
						:loading="saving || loading"
						@click="uploadAvatar"
					>
						{{ $t('user.settings.avatar.uploadAvatar') }}
					</XButton>
				</template>
			</template>

			<div
				v-else
				class="mbs-4"
			>
				<XButton
					:loading="saving || loading"
					class="is-fullwidth"
					@click="updateAvatarStatus()"
				>
					{{ $t('misc.save') }}
				</XButton>
			</div>
		</template>
	</Card>
</template>


<script setup lang="ts">
import {computed, ref} from 'vue'
import {useI18n} from 'vue-i18n'
import {Cropper} from 'vue-advanced-cropper'
import 'vue-advanced-cropper/dist/style.css'

import {useQuery} from '@tanstack/vue-query'
import {avatarProviderQuery, useUpdateAvatarProviderMutation, useUploadAvatarMutation} from '@/client/queries/avatars'
import {useTitle} from '@/composables/useTitle'
import {useAuthStore} from '@/stores/auth'
import Message from '@/components/misc/Message.vue'

defineOptions({name: 'UserSettingsAvatar'})

const {t} = useI18n({useScope: 'global'})
const authStore = useAuthStore()

const AVATAR_PROVIDERS = computed(() => ({
	default: t('misc.default'),
	initials: t('user.settings.avatar.initials'),
	gravatar: t('user.settings.avatar.gravatar'),
	marble: t('user.settings.avatar.marble'),
	upload: t('user.settings.avatar.upload'),
}))

useTitle(() => `${t('user.settings.avatar.title')} - ${t('user.settings.title')}`)

const providerQuery = useQuery(avatarProviderQuery())
const updateProvider = useUpdateAvatarProviderMutation()
const upload = useUploadAvatarMutation()
const saving = computed(() => updateProvider.isPending.value || upload.isPending.value)
const loading = ref(false)
const pickedProvider = ref<string>()
const avatarProvider = computed({
	get: () => pickedProvider.value ?? providerQuery.data.value?.avatar_provider ?? 'default',
	set: (provider: string) => pickedProvider.value = provider,
})

function updateAvatarStatus() {
	const username = authStore.info?.username
	if (!username || (pickedProvider.value === undefined && providerQuery.data.value === undefined)) return
	updateProvider.mutate({username, provider: avatarProvider.value})
}

const cropper = ref()
const isCropAvatar = ref(false)

async function uploadAvatar() {
	const username = authStore.info?.username
	if (!username) return
	loading.value = true
	const {canvas} = cropper.value.getResult()

	if (!canvas) {
		loading.value = false
		return
	}

	try {
		const blob = await new Promise<Blob | null>(resolve => canvas.toBlob(resolve))
		if (blob) await upload.mutateAsync({username, blob}).catch(() => undefined)
	} finally {
		loading.value = false
		isCropAvatar.value = false
	}
}

const avatarToCrop = ref()
const avatarUploadInput = ref()

function cropAvatar() {
	const avatar = avatarUploadInput.value.files

	if (avatar.length === 0) {
		return
	}

	loading.value = true
	const reader = new FileReader()
	reader.onload = () => {
		avatarToCrop.value = reader.result
		isCropAvatar.value = true
		// Note: loading stays true until Cropper's @ready event fires
		// This ensures the canvas is ready before allowing upload
	}
	reader.onerror = () => loading.value = false
	reader.readAsDataURL(avatar[0])
}
</script>

<style lang="scss">
.cropper {
	block-size: 80vh;
	background: transparent;
}

.vue-advanced-cropper__background {
	background: var(--white);
}
</style>

<style lang="scss" scoped>
.avatar-providers {
	display: grid;
	grid-template-columns: repeat(auto-fit, minmax(9rem, 1fr));
	gap: var(--space-2);
	margin-block: 0 var(--space-4);
	margin-inline: 0;
	padding: 0;
	border: 0;
}

.avatar-provider {
	position: relative;
	display: flex;
	align-items: center;
	gap: var(--space-2);
	padding: var(--space-2) var(--space-3);
	border: 1px solid var(--border-subtle, var(--border));
	border-radius: var(--radius-md, $radius);
	background: var(--surface-elevated, var(--grey-50));
	color: var(--text-secondary, var(--text));
	cursor: pointer;
	transition:
		border-color var(--transition-fast, 120ms ease),
		background-color var(--transition-fast, 120ms ease),
		color var(--transition-fast, 120ms ease);

	&:hover {
		border-color: color-mix(in srgb, var(--accent-primary, var(--primary)) 45%, transparent);
		color: var(--text-primary, var(--text-strong));
	}

	&.is-selected {
		border-color: var(--accent-primary, var(--primary));
		background: color-mix(in srgb, var(--accent-primary, var(--primary)) 10%, transparent);
		color: var(--accent-primary, var(--primary));
		font-weight: 600;
	}

	input {
		cursor: pointer;
	}

	input[disabled] {
		cursor: not-allowed;
	}
}
</style>
