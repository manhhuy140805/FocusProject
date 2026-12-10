<template>
	<div class="admin-empty-state">
		<span class="admin-empty-state__icon-wrap">
			<Icon
				v-if="icon"
				:icon="icon"
				class="admin-empty-state__icon"
				aria-hidden="true"
			/>
		</span>
		<p class="admin-empty-state__title">
			{{ title }}
		</p>
		<p
			v-if="description"
			class="admin-empty-state__description"
		>
			{{ description }}
		</p>
	</div>
</template>

<script setup lang="ts">
import type {PropType} from 'vue'
import type {IconProp} from '@fortawesome/fontawesome-svg-core'
import Icon from '@/components/misc/Icon'

// Runtime props avoid vue-tsc TS2590 when combining IconProp with withDefaults.
defineProps({
	title: {type: String, required: true},
	description: {type: String, default: ''},
	icon: {type: [String, Array, Object] as PropType<IconProp>, default: undefined},
})
</script>

<style lang="scss" scoped>
.admin-empty-state {
	display: flex;
	flex-direction: column;
	align-items: center;
	justify-content: center;
	gap: var(--space-2);
	padding-block: var(--space-10);
	padding-inline: var(--space-6);
	border: 1px solid var(--border-subtle);
	border-radius: var(--radius-lg);
	background: var(--surface-primary);
	text-align: center;
}

.admin-empty-state__icon-wrap {
	display: inline-flex;
	align-items: center;
	justify-content: center;
	inline-size: 2.5rem;
	block-size: 2.5rem;
	margin-block-end: var(--space-1);
	border-radius: var(--radius-md);
	background: var(--surface-elevated);
	color: var(--text-secondary);
}

.admin-empty-state__icon {
	font-size: 1rem;
}

.admin-empty-state__title {
	margin: 0;
	color: var(--text-primary);
	font-size: var(--text-card-title);
	font-weight: 600;
}

.admin-empty-state__description {
	max-inline-size: 32rem;
	margin: 0;
	color: var(--text-secondary);
	font-size: var(--text-meta);
	line-height: var(--leading-normal);
}
</style>
