<template>
	<section
		v-cy="'timeTrackingLocked'"
		class="time-tracking-locked"
	>
		<div class="time-tracking-locked__icon">
			<Icon icon="lock" />
		</div>
		<Badge
			variant="accent"
			size="sm"
			class="time-tracking-locked__badge"
		>
			{{ $t('timeTracking.locked.badge') }}
		</Badge>
		<h2 class="time-tracking-locked__title">
			{{ $t('timeTracking.locked.title') }}
		</h2>
		<p class="time-tracking-locked__description">
			{{ $t('timeTracking.locked.description') }}
		</p>
	</section>
</template>

<script setup lang="ts">
import Badge from '@/components/misc/Badge.vue'
</script>

<style lang="scss" scoped>
.time-tracking-locked {
	display: flex;
	flex-direction: column;
	align-items: flex-start;
	gap: var(--space-2, 0.5rem);
	max-inline-size: 40rem;
	padding: var(--space-8, 2rem);
	border: 1px solid var(--border-subtle, var(--border));
	border-radius: var(--radius-lg, 12px);
	background-color: var(--surface-primary, var(--white));
	box-shadow: var(--shadow-sm);
	color: var(--text-primary, var(--text));
}

.time-tracking-locked__icon {
	display: inline-flex;
	align-items: center;
	justify-content: center;
	inline-size: 2.5rem;
	block-size: 2.5rem;
	margin-block-end: var(--space-1, 0.25rem);
	border-radius: var(--radius-full, 9999px);
	background-color: hsla(var(--primary-hsl), 0.12);
	color: var(--link, var(--primary));
	font-size: 1rem;
}

.time-tracking-locked__badge {
	margin-block-end: var(--space-1, 0.25rem);
}

.time-tracking-locked__title {
	margin: 0;
	font-family: var(--font-display, $vikunja-font);
	font-size: var(--text-section-title, 1.25rem);
	font-weight: 700;
	line-height: var(--leading-tight, 1.25);
	color: var(--text-primary, var(--text-strong));
}

.time-tracking-locked__description {
	margin: 0;
	max-inline-size: 55ch;
	font-size: var(--text-body, 0.875rem);
	line-height: var(--leading-normal, 1.5);
	color: var(--text-secondary, var(--text-muted));
}
</style>
