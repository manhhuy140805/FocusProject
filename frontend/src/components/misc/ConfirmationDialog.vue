<template>
	<Modal
		:enabled="enabled"
		:title="title"
		@close="onCancel"
		@submit="onConfirm"
	>
		<template #header>
			{{ title }}
		</template>
		<template #text>
			<slot>
				<p class="ui-confirmation-dialog__message">
					{{ message }}
				</p>
			</slot>
		</template>
		<template #actions>
			<XButton
				variant="tertiary"
				:aria-disabled="loading || undefined"
				@click="onCancel"
			>
				{{ cancelLabel || $t('misc.cancel') }}
			</XButton>
			<XButton
				v-cy="'confirmationDialogConfirm'"
				variant="primary"
				:danger="danger"
				:loading="loading"
				:aria-disabled="loading || undefined"
				:shadow="false"
				@click="onConfirm"
			>
				{{ confirmLabel || $t('misc.confirm') }}
			</XButton>
		</template>
	</Modal>
</template>

<script setup lang="ts">
const props = withDefaults(defineProps<{
	enabled: boolean,
	title: string,
	message?: string,
	confirmLabel?: string,
	cancelLabel?: string,
	danger?: boolean,
	loading?: boolean,
}>(), {
	message: '',
	confirmLabel: '',
	cancelLabel: '',
	danger: true,
	loading: false,
})

const emit = defineEmits<{
	'confirm': [],
	'cancel': [],
	'close': [],
}>()

function onCancel() {
	if (props.loading) {
		return
	}
	emit('cancel')
	emit('close')
}

function onConfirm() {
	if (props.loading) {
		return
	}
	emit('confirm')
}
</script>

<style lang="scss" scoped>
.ui-confirmation-dialog__message {
	margin: 0;
	color: var(--text-secondary, var(--text));
	font-size: var(--text-body, 0.9375rem);
	line-height: var(--leading-normal, 1.5);
}
</style>
