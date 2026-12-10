<template>
	<div class="admin-table">
		<table class="table has-actions is-hoverable is-fullwidth admin-table__table">
			<slot />
		</table>
	</div>
</template>

<script setup lang="ts">
defineOptions({name: 'AdminTable'})
</script>

<style lang="scss" scoped>
.admin-table {
	overflow-x: auto;
	border: 1px solid var(--border-subtle);
	border-radius: var(--radius-lg);
	background: var(--surface-primary);
}

.admin-table__table {
	margin-block-end: 0;
	background: transparent;
	color: var(--text-primary);
	font-size: var(--text-body);

	// Rows are slotted from the parent scope, so the cell styles need :deep().
	:deep(thead th) {
		padding-block: 0.6875rem;
		padding-inline: var(--space-3);
		border-block-end: 1px solid var(--border-subtle);
		background: var(--surface-elevated);
		color: var(--text-secondary);
		font-size: var(--text-meta-xs);
		font-weight: 600;
		letter-spacing: 0;
		text-align: start;
		text-transform: none;
		white-space: nowrap;
	}

	:deep(tbody td) {
		padding-block: 0.75rem;
		padding-inline: var(--space-3);
		border-block-end: 1px solid var(--border-subtle);
		color: var(--text-primary);
		font-size: var(--text-body);
		vertical-align: middle;
	}

	:deep(tbody tr:last-child td) {
		border-block-end: none;
	}

	:deep(thead th:first-child) {
		border-start-start-radius: var(--radius-lg);
	}

	:deep(thead th:last-child) {
		border-start-end-radius: var(--radius-lg);
	}

	&.is-striped :deep(tbody tr:nth-child(even)) {
		background-color: transparent;
	}

	&.is-hoverable :deep(tbody tr:hover) {
		background-color: var(--surface-elevated);
	}

	:deep(tbody td.actions) {
		text-align: end;
		white-space: nowrap;
	}

	:deep(tbody td.is-nowrap) {
		white-space: nowrap;
	}
}

@media screen and (max-width: $bp-mobile) {
	.admin-table {
		border: none;
		overflow: visible;
		background: transparent;
	}

	.admin-table__table {
		display: block;

		:deep(thead) {
			display: none;
		}

		:deep(tbody),
		:deep(tr),
		:deep(td) {
			display: block;
			inline-size: 100%;
		}

		:deep(tbody tr) {
			margin-block-end: var(--space-2);
			padding: var(--space-3);
			border: 1px solid var(--border-subtle);
			border-radius: var(--radius-lg);
			background: var(--surface-primary);
		}

		:deep(tbody td) {
			padding: 0;
			border: none;
		}

		:deep(tbody td[data-label]) {
			display: flex;
			align-items: center;
			justify-content: space-between;
			gap: var(--space-2);
			margin-block-start: var(--space-2);
			text-align: end;
		}

		:deep(tbody td[data-label]::before) {
			content: attr(data-label);
			color: var(--text-secondary);
			font-size: var(--text-meta-xs);
			font-weight: 600;
			text-align: start;
		}

		:deep(tbody td.actions) {
			justify-content: flex-start;
			margin-block-start: var(--space-3);
			text-align: start;
		}
	}
}
</style>
