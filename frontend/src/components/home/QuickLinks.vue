<template>
	<section
		class="quicklinks"
		:aria-label="$t('home.quickLinks.title')"
	>
		<header class="quicklinks__header">
			<h2 class="quicklinks__title">
				{{ $t('home.quickLinks.title') }}
			</h2>
		</header>

		<ul class="quicklinks__grid">
			<li>
				<button
					type="button"
					class="quicklink"
					data-quicklink="new-ticket"
					@click="openQuickAdd"
				>
					<span
						class="quicklink__icon"
						aria-hidden="true"
					>
						<Icon icon="plus" />
					</span>
					<span class="quicklink__label">
						{{ $t('home.quickLinks.newTicket') }}
					</span>
				</button>
			</li>
			<li>
				<RouterLink
					:to="{name: 'projects.index'}"
					class="quicklink"
					data-quicklink="projects"
				>
					<span
						class="quicklink__icon"
						aria-hidden="true"
					>
						<Icon icon="layer-group" />
					</span>
					<span class="quicklink__label">
						{{ $t('home.quickLinks.projects') }}
					</span>
				</RouterLink>
			</li>
			<li>
				<RouterLink
					:to="{name: 'yourWork'}"
					class="quicklink"
					data-quicklink="your-work"
				>
					<span
						class="quicklink__icon"
						aria-hidden="true"
					>
						<Icon icon="user" />
					</span>
					<span class="quicklink__label">
						{{ $t('home.quickLinks.yourWork') }}
					</span>
				</RouterLink>
			</li>
			<li>
				<RouterLink
					:to="{name: 'tickets.range'}"
					class="quicklink"
					data-quicklink="upcoming"
				>
					<span
						class="quicklink__icon"
						aria-hidden="true"
					>
						<Icon icon="calendar" />
					</span>
					<span class="quicklink__label">
						{{ $t('home.quickLinks.upcoming') }}
					</span>
				</RouterLink>
			</li>
		</ul>
	</section>
</template>

<script setup lang="ts">
import Icon from '@/components/misc/Icon'
import {useBaseStore} from '@/stores/base'

const baseStore = useBaseStore()

function openQuickAdd() {
	baseStore.setQuickActionsActive(true)
}
</script>

<style lang="scss" scoped>
.quicklinks {
	margin-block-end: var(--space-6);
}

.quicklinks__header {
	display: flex;
	align-items: baseline;
	justify-content: space-between;
	gap: var(--space-3);
	margin-block-end: var(--space-3);
}

.quicklinks__title {
	margin: 0;
	font-family: var(--font-display);
	font-size: var(--text-card-title, 1.0625rem);
	font-weight: 700;
	color: var(--text-primary);
	line-height: var(--leading-tight);
}

.quicklinks__grid {
	display: grid;
	grid-template-columns: repeat(4, minmax(0, 1fr));
	gap: var(--space-4);
	margin: 0;
	padding: 0;
	list-style: none;

	@media (width <= 900px) {
		grid-template-columns: repeat(2, minmax(0, 1fr));
	}

	@media (width <= 480px) {
		grid-template-columns: minmax(0, 1fr);
	}
}

.quicklink {
	display: flex;
	align-items: center;
	gap: var(--space-3);
	inline-size: 100%;
	block-size: 100%;
	padding-block: var(--space-4);
	padding-inline: var(--space-4);
	background-color: var(--surface-primary);
	border: 1px solid var(--border-subtle);
	border-radius: var(--radius-lg);
	box-shadow: var(--shadow-sm);
	color: var(--text-primary);
	font-family: inherit;
	font-size: var(--text-body, 0.875rem);
	font-weight: 600;
	text-align: start;
	text-decoration: none;
	cursor: pointer;
	transition: border-color 0.15s ease, box-shadow 0.15s ease, transform 0.15s ease;

	&:hover,
	&:focus-visible {
		border-color: var(--accent-primary);
		box-shadow: var(--shadow-md);
		transform: translateY(-1px);
	}
}

.quicklink__icon {
	display: inline-flex;
	align-items: center;
	justify-content: center;
	flex-shrink: 0;
	inline-size: 2rem;
	block-size: 2rem;
	border-radius: var(--radius-full);
	background-color: var(--surface-elevated);
	color: var(--accent-primary);
	font-size: 0.875rem;
}

.quicklink__label {
	min-inline-size: 0;
}

@media (prefers-reduced-motion: reduce) {
	.quicklink {
		transition: none;

		&:hover,
		&:focus-visible {
			transform: none;
		}
	}
}
</style>
