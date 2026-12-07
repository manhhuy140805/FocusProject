<template>
	<div>
		<Message
			v-if="errorMsg"
			variant="danger"
			class="mbe-4"
		>
			{{ errorMsg }}
		</Message>
		<div
			v-if="isSuccess"
			class="has-text-centered mbe-4"
		>
			<Message variant="success">
				{{ $t('user.auth.resetPasswordSuccess') }}
			</Message>
			<XButton
				:to="{ name: 'user.login' }"
				class="mbs-4"
			>
				{{ $t('user.auth.login') }}
			</XButton>
		</div>
		<form
			v-if="!isSuccess"
			@submit.prevent="requestPasswordReset"
		>
			<FormField
				id="email"
				v-model="email"
				v-focus
				:label="$t('user.auth.email')"
				name="email"
				:placeholder="$t('user.auth.emailPlaceholder')"
				required
				type="email"
				autocomplete="email"
			/>

			<div class="auth-actions">
				<XButton
					type="submit"
					:loading="passwordResetMutation.isPending.value"
					class="is-fullwidth"
				>
					{{ $t('user.auth.resetPasswordAction') }}
				</XButton>
				<RouterLink
					:to="{ name: 'user.login' }"
					class="auth-back-link"
				>
					{{ $t('user.auth.backToSignIn') }}
				</RouterLink>
			</div>
		</form>
	</div>
</template>

<script setup lang="ts">
import {ref} from 'vue'

import {useRequestPasswordResetMutation} from '@/client/queries/passwords'
import {isRequestContextAbort} from '@/client/requestContext'
import Message from '@/components/misc/Message.vue'
import {getErrorText} from '@/message'
import FormField from '@/components/input/FormField.vue'

const passwordResetMutation = useRequestPasswordResetMutation()
const email = ref('')
const errorMsg = ref('')
const isSuccess = ref(false)

async function requestPasswordReset() {
	errorMsg.value = ''
	try {
		await passwordResetMutation.mutateAsync({email: email.value})
		isSuccess.value = true
	} catch (e) {
		if (isRequestContextAbort(e)) return
		errorMsg.value = getErrorText(e)
	}
}
</script>

<style lang="scss" scoped>
.auth-actions {
	display: flex;
	flex-direction: column;
	align-items: stretch;
	gap: var(--space-3, 0.75rem);
}

.auth-back-link {
	align-self: center;
	padding-block: var(--space-1, 0.25rem);
	color: var(--text-secondary);
	font-size: 0.9rem;
	text-decoration: underline;
	text-underline-offset: 0.15em;

	&:hover {
		color: var(--primary);
	}
}
</style>
