<template>
	<section class="settings-page">
		<div
			v-if="account"
			class="profile-summary"
		>
			<UserAvatar
				:user="account"
				:size="64"
				:alt="displayName"
				class="profile-summary__avatar"
			/>
			<div class="profile-summary__identity">
				<p class="profile-summary__name">
					{{ displayName }}
				</p>
				<p class="profile-summary__meta">
					{{ account.username }}
				</p>
				<p
					v-if="account.email"
					class="profile-summary__meta"
				>
					{{ account.email }}
				</p>
			</div>
			<XButton
				v-if="isLocalUser"
				variant="secondary"
				@click="router.push({name: 'user.settings.email-update'})"
			>
				{{ t('user.settings.profile.updateEmail') }}
			</XButton>
		</div>

		<!-- The form seeds its draft once, so it may only mount with the account already loaded. -->
		<GeneralSettingsForm
			v-if="identity"
			ref="form"
			:key="identity.id"
			:initial-settings="authStore.settings"
			:is-external-user="authStore.info?.is_local_user === false"
			:auth-provider="authStore.info?.auth_provider"
			:saving="isSaving"
			:sections="sections"
			own-account
			@save="save"
		/>

		<section
			v-if="deletionEnabled"
			class="danger-zone"
		>
			<div class="danger-zone__text">
				<h3 class="danger-zone__title">
					{{ t('user.settings.profile.deactivateTitle') }}
				</h3>
				<p class="danger-zone__description">
					{{ t('user.settings.profile.deactivateText') }}
				</p>
			</div>
			<XButton
				variant="secondary"
				danger
				@click="router.push({name: 'user.settings.deletion'})"
			>
				{{ t('user.settings.profile.deactivateAction') }}
			</XButton>
		</section>
	</section>
</template>

<script setup lang="ts">
import {computed, useTemplateRef} from 'vue'
import {useRouter} from 'vue-router'
import {useI18n} from 'vue-i18n'

import GeneralSettingsForm from './GeneralSettingsForm.vue'
import {useUpdateSettingsMutation, type UserSettingsEdits} from '@/client/queries/account'
import {useTitle} from '@/composables/useTitle'
import {getDisplayName} from '@/helpers/user'
import type {UserSettings} from '@/helpers/userSettings'
import {setLanguage} from '@/i18n'
import {error} from '@/message'
import {useAuthStore} from '@/stores/auth'
import {useConfigStore} from '@/stores/config'
import UserAvatar from '@/components/misc/UserAvatar.vue'
import type {SettingsSection} from './settingsSections'

defineOptions({name: 'UserSettingsGeneral'})

const {t} = useI18n({useScope: 'global'})
useTitle(() => `${t('user.settings.general.title')} - ${t('user.settings.title')}`)

const authStore = useAuthStore()
const configStore = useConfigStore()
const router = useRouter()
const {mutate: updateUserSettings, isPending: isSaving} = useUpdateSettingsMutation()
const form = useTemplateRef('form')

const sections: SettingsSection[] = ['personal', 'tickets', 'privacy']
const account = computed(() => authStore.info)
const displayName = computed(() => getDisplayName(authStore.info))
const isLocalUser = computed(() => authStore.info?.is_local_user === true)
const deletionEnabled = computed(() => configStore.user_deletion_enabled)

const identity = computed(() => {
	const session = authStore.session
	if (!session || !authStore.currentAccount) return null
	return {
		id: session.id,
		type: session.type,
	}
})

function save(edits: UserSettingsEdits, submitted: UserSettings) {
	if (!identity.value) return
	if (configStore.demo_mode_enabled) delete edits.language
	// Captured now: a re-keyed form must not adopt this baseline.
	const target = form.value
	updateUserSettings({...identity.value, edits}, {
		onSuccess: () => {
			target?.markSaved(submitted)
			if (configStore.demo_mode_enabled) setLanguage(submitted.language).catch(error)
		},
	})
}
</script>

<style lang="scss" scoped>
.profile-summary {
	display: flex;
	align-items: center;
	gap: var(--space-4);
	padding: var(--space-4);
	margin-block-end: var(--space-4);
	background: var(--surface-primary, var(--white));
	border: 1px solid var(--border-subtle, var(--border));
	border-radius: var(--radius-lg, $radius);
	box-shadow: var(--shadow-sm);

	@media screen and (max-width: $tablet) {
		flex-wrap: wrap;
	}
}

.profile-summary__avatar {
	flex-shrink: 0;
}

.profile-summary__identity {
	display: flex;
	flex-direction: column;
	gap: var(--space-1);
	min-inline-size: 0;
	flex-grow: 1;
}

.profile-summary__name {
	margin: 0;
	font-size: var(--text-lg, 1.125rem);
	font-weight: 700;
	color: var(--text-primary, var(--text-strong));
}

.profile-summary__meta {
	margin: 0;
	color: var(--text-secondary, var(--text-muted));
	font-size: var(--text-body, 0.875rem);
	overflow-wrap: anywhere;
}

.danger-zone {
	display: flex;
	align-items: center;
	justify-content: space-between;
	gap: var(--space-4);
	padding: var(--space-4);
	margin-block-start: var(--space-4);
	background: var(--surface-primary, var(--white));
	border: 1px solid var(--border-subtle, var(--border));
	border-radius: var(--radius-lg, $radius);
	box-shadow: var(--shadow-sm);

	@media screen and (max-width: $tablet) {
		flex-direction: column;
		align-items: flex-start;
	}
}

.danger-zone__title {
	margin: 0 0 var(--space-1);
	font-size: var(--text-card-title, 1rem);
	font-weight: 700;
	color: var(--text-primary, var(--text-strong));
}

.danger-zone__description {
	margin: 0;
	color: var(--text-secondary, var(--text-muted));
	font-size: var(--text-body, 0.875rem);
	max-inline-size: 60ch;
}
</style>
