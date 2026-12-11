<template>
	<div class="admin-user-settings">
		<AdminPageHeader
			:title="data ? $t('admin.users.settingsTitle', {username: data.user?.username}) : $t('admin.labels.users')"
			:description="$t('admin.users.settingsDescription')"
		>
			<template #back>
				<RouterLink :to="{name: 'admin.users'}">
					{{ $t('admin.users.backToUsers') }}
				</RouterLink>
			</template>
		</AdminPageHeader>
		<Message
			v-if="data && data.user?.id !== authStore.info?.id"
			variant="warning"
			class="admin-user-settings__warning"
		>
			{{ $t('admin.users.settingsEditingOther', {username: data.user?.username}) }}
		</Message>

		<p
			v-if="isPending"
			class="admin-state admin-state--loading"
		>
			{{ $t('misc.loading') }}
		</p>
		<div
			v-else-if="isError"
			class="admin-state admin-state--error"
		>
			<ErrorMessage />
		</div>
		<!-- The form seeds its draft once, so it may only mount with the settings loaded. -->
		<div
			v-else-if="data"
			class="admin-user-settings__form"
		>
			<GeneralSettingsForm
				ref="form"
				:key="userId"
				:initial-settings="data.settings"
				:is-external-user="!!data.user?.auth_provider"
				:auth-provider="data.user?.auth_provider"
				:saving="isSaving"
				:own-account="false"
				@save="save"
			/>
		</div>
	</div>
</template>

<script setup lang="ts">
import {computed, useTemplateRef} from 'vue'
import {useI18n} from 'vue-i18n'
import {useQuery} from '@tanstack/vue-query'

import Message from '@/components/misc/Message.vue'
import ErrorMessage from '@/components/misc/Error.vue'
import AdminPageHeader from './components/AdminPageHeader.vue'
import GeneralSettingsForm from '@/views/user/settings/GeneralSettingsForm.vue'
import type {UserSettingsEdits} from '@/client/queries/account'
import type {UserSettings} from '@/helpers/userSettings'
import {adminUserSettingsQuery, useUpdateAdminUserSettingsMutation} from '@/client/queries/admin'
import {useTitle} from '@/composables/useTitle'
import {useAuthStore} from '@/stores/auth'

const props = defineProps<{userId: number}>()

defineOptions({name: 'AdminUserSettings'})

const {t} = useI18n({useScope: 'global'})
const authStore = useAuthStore()

const {data, isPending, isError} = useQuery(computed(() => adminUserSettingsQuery(props.userId)))
useTitle(() => data.value && t('admin.users.settingsTitle', {username: data.value.user?.username}))
const {mutate: updateSettings, isPending: isSaving} = useUpdateAdminUserSettingsMutation()
const form = useTemplateRef('form')

function save(edits: UserSettingsEdits, submitted: UserSettings) {
	// Captured now: a re-keyed form must not adopt this baseline.
	const target = form.value
	updateSettings({id: props.userId, edits}, {
		onSuccess: () => target?.markSaved(submitted),
	})
}
</script>

<style lang="scss" scoped>
.admin-state {
	padding-block: var(--space-6);
	color: var(--text-secondary);
}

// Not inside the header: sticky only sticks within its parent.
.admin-user-settings__warning {
	position: sticky;
	inset-block-start: $navbar-height;
	z-index: 5;
	margin-block-end: var(--space-4, 1rem);
}

.admin-user-settings__form {
	:deep(.card) {
		margin-block-end: var(--space-4);
		border: 1px solid var(--border-subtle);
		border-radius: var(--radius-lg);
		background: var(--surface-primary);
		box-shadow: none;
	}

	:deep(.card-header) {
		border-block-end: 1px solid var(--border-subtle);
	}

	:deep(.card-header-title) {
		padding-block: var(--space-3);
		padding-inline: var(--space-5);
		color: var(--text-primary);
		font-size: var(--text-card-title);
		font-weight: 600;
	}

	:deep(.card-content) {
		padding-block: var(--space-4);
		padding-inline: var(--space-5);
	}

	:deep(.field-group) {
		gap: var(--space-3);
	}

	:deep(.sticky-save) {
		padding: var(--space-3) var(--space-5);
		border: 1px solid var(--border-subtle);
		border-radius: var(--radius-lg);
		background: var(--surface-primary);
		box-shadow: var(--shadow-md);
	}
}
</style>
