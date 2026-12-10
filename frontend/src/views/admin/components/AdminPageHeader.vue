<template>
	<header class="admin-page-header">
		<div class="admin-page-header__main">
			<div
				v-if="$slots.back"
				class="admin-page-header__back"
			>
				<slot name="back" />
			</div>
			<div class="admin-page-header__title-row">
				<h2 class="admin-page-header__title">
					{{ title }}
				</h2>
				<span
					v-if="count !== undefined"
					class="admin-page-header__count"
				>{{ count }}</span>
			</div>
			<p
				v-if="description"
				class="admin-page-header__description"
			>
				{{ description }}
			</p>
		</div>
		<div
			v-if="$slots.actions"
			class="admin-page-header__actions"
		>
			<slot name="actions" />
		</div>
	</header>
</template>

<script setup lang="ts">
withDefaults(defineProps<{
	title: string
	description?: string
	count?: number
}>(), {
	description: '',
	count: undefined,
})
</script>

<style lang="scss" scoped>
.admin-page-header {
	display: flex;
	flex-wrap: wrap;
	align-items: flex-start;
	justify-content: space-between;
	gap: var(--space-4);
	margin-block-end: var(--space-5);
}

.admin-page-header__main {
	flex: 1 1 auto;
	min-inline-size: 0;
}

.admin-page-header__back {
	margin-block-end: var(--space-2);

	:deep(a) {
		color: var(--text-secondary);
		font-size: var(--text-meta);
		text-decoration: none;

		&:hover {
			color: var(--accent-primary);
		}
	}
}

.admin-page-header__title-row {
	display: flex;
	flex-wrap: wrap;
	align-items: center;
	gap: var(--space-2);
}

.admin-page-header__title {
	margin: 0;
	font-size: var(--text-page-title);
	font-weight: 700;
	line-height: var(--leading-tight);
	letter-spacing: -0.01em;
	color: var(--text-primary);
}

.admin-page-header__count {
	display: inline-flex;
	align-items: center;
	justify-content: center;
	min-inline-size: 1.5rem;
	padding-block: 0.1rem;
	padding-inline: 0.45rem;
	border: 1px solid var(--border-subtle);
	border-radius: var(--radius-full);
	background: var(--surface-elevated);
	color: var(--text-secondary);
	font-size: var(--text-meta-xs);
	font-weight: 600;
	line-height: var(--leading-normal);
}

.admin-page-header__description {
	max-inline-size: 34rem;
	margin-block: var(--space-2) 0;
	margin-inline: 0;
	color: var(--text-secondary);
	font-size: var(--text-body);
	line-height: var(--leading-normal);
}

.admin-page-header__actions {
	display: flex;
	flex-wrap: wrap;
	align-items: center;
	justify-content: flex-end;
	gap: var(--space-2);
	margin-inline-start: auto;
}

@media screen and (max-width: $tablet) {
	.admin-page-header {
		flex-direction: column;
		align-items: stretch;
	}

	.admin-page-header__actions {
		justify-content: flex-start;
		margin-inline-start: 0;
	}
}
</style>
