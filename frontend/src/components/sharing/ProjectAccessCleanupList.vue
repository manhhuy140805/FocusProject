<template>
	<p>{{ intro }}</p>
	<!-- Keep in sync with cleanupAfterProjectAccessLoss. -->
	<ul class="cleanup-list">
		<li>{{ $t(`project.share.accessCleanup.${perspective}.assignments`) }}</li>
		<li>{{ $t(`project.share.accessCleanup.${perspective}.subscriptions`) }}</li>
		<li>{{ $t(`project.share.accessCleanup.${perspective}.webhooks`) }}</li>
	</ul>
</template>

<script setup lang="ts">
const {perspective = 'others'} = defineProps<{
	intro: string
	perspective?: 'self' | 'others'
}>()
</script>

<style lang="scss" scoped>
.cleanup-list {
	display: inline-block;
	text-align: start;
	margin-inline-start: 0;
	margin-block-start: var(--space-2, 0.5rem);
	padding-inline-start: var(--space-5, 1.25rem);
	color: var(--text-secondary, var(--text));
	font-size: var(--text-body, 0.875rem);
	line-height: var(--leading-normal, 1.5);
}
</style>
