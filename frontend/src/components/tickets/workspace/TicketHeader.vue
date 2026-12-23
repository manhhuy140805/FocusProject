<template>
	<header class="ticket-header">
		<div class="ticket-header__bar">
			<BaseButton
				class="back-button"
				@click="$emit('back')"
			>
				<Icon icon="arrow-left" />
				<span class="back-button__label">{{ $t('ticket.detail.back') }}</span>
			</BaseButton>

			<nav
				v-if="project?.id"
				aria-label="Breadcrumb"
				class="subtitle ticket-header__breadcrumb"
			>
				<template
					v-for="p in projectList.getAncestors(project)"
					:key="p.id"
				>
					<a
						v-if="typeof router.options.history.state.back === 'string' && router.options.history.state.back.includes('/projects/'+p.id+'/')"
						v-shortcut="p.id === project?.id ? SHORTCUTS.ticketDetail.openProject : ''"
						@click="router.back()"
					>
						{{ getProjectTitle(p) }}
					</a>
					<RouterLink
						v-else
						v-shortcut="p.id === project?.id ? SHORTCUTS.ticketDetail.openProject : ''"
						:to="{ name: 'project.index', params: { projectId: p.id } }"
					>
						{{ getProjectTitle(p) }}
					</RouterLink>
					<span
						v-if="p.id !== project?.id"
						class="breadcrumb-separator"
					> &gt; </span>
				</template>
				<span
					v-if="parentTicket"
					class="breadcrumb-separator"
				> &gt; </span>
				<RouterLink
					v-if="parentTicket"
					v-tooltip="parentTicket.title"
					:to="ticketRoute(parentTicket)"
					class="ticket-header__parent"
				>
					{{ getTicketCodeFromTitle(parentTicket.title) }}
				</RouterLink>
				<BucketSelect
					:ticket="ticket"
					:can-write="canWrite"
				/>
			</nav>

			<div class="header-tools ticket-header__actions">
				<BaseButton
					v-tooltip="$t('ticket.detail.copyLink')"
					v-cy="'ticketDetail.copyLink'"
					class="toolbar-icon-button copy-link"
					:aria-label="$t('ticket.detail.copyLink')"
					@click="copyLink"
				>
					<Icon icon="link" />
				</BaseButton>
			</div>
		</div>

		<div class="ticket-title-block">
			<Heading
				:ticket="ticket"
				:can-write="canWrite"
				@update:ticket="newTicket => $emit('updateTicket', newTicket)"
			/>
		</div>

		<!-- OpenProject-style status row: the state control on the left, the
			metadata on the right, all on one vertically centered line. -->
		<div
			v-if="ticket.id"
			class="ticket-header__status-row"
		>
			<!-- OpenProject/Linear-style status control: the prominent state button
				with a dropdown of every configured workflow status. -->
			<StatusControl
				:ticket="ticket"
				:can-write="canWrite"
			/>

			<p
				v-if="ticket.id"
				class="ticket-meta"
			>
				<span
					v-if="createdMeta"
					class="ticket-meta__separator"
					aria-hidden="true"
				>|</span>
				<span
					v-if="createdMeta"
					class="ticket-meta__created"
				>
					{{ createdMeta }}
				</span>
				<span
					v-if="updatedMeta"
					class="ticket-meta__separator"
					aria-hidden="true"
				>|</span>
				<span
					v-if="updatedMeta"
					class="ticket-meta__updated"
				>
					{{ updatedMeta }}
				</span>
			</p>

			<ChecklistSummary
				v-if="ticket.id"
				:ticket="ticket"
			/>

			<div
				v-if="canWrite"
				class="ticket-header__quick-actions"
			>
				<BaseButton
					v-shortcut="SHORTCUTS.ticketDetail.favorite"
					v-tooltip="favoriteLabel"
					class="toolbar-icon-button favorite-button"
					:class="{'is-favorite': ticket.is_favorite}"
					:aria-label="favoriteLabel"
					:aria-pressed="Boolean(ticket.is_favorite)"
					@click="$emit('toggleFavorite')"
				>
					<Icon :icon="ticket.is_favorite ? 'star' : ['far', 'star']" />
				</BaseButton>
				<Dropdown
					class="ticket-actions-menu"
					:trigger-label="$t('ticket.detail.moreActions')"
				>
					<template #trigger="{toggleOpen, open}">
						<BaseButton
							v-tooltip="$t('ticket.detail.moreActions')"
							v-cy="'ticketDetail.moreActions'"
							class="toolbar-icon-button"
							:aria-label="$t('ticket.detail.moreActions')"
							:aria-expanded="open"
							@click="toggleOpen"
						>
							<Icon icon="ellipsis-h" />
						</BaseButton>
					</template>
					<template #default="{close}">
						<div @click="close">
							<!-- Subscription is managed once, in the properties section. -->
							<DropdownItem
								icon="paperclip"
								@click="$emit('openAttachments')"
							>
								{{ $t('ticket.detail.actions.attachments') }}
							</DropdownItem>
							<DropdownItem
								icon="sitemap"
								@click="$emit('openRelatedTickets')"
							>
								{{ $t('ticket.detail.actions.relatedTickets') }}
							</DropdownItem>
							<DropdownItem
								v-if="timeTrackingEnabled"
								v-cy="'ticketTrackTimeAction'"
								:icon="['far', 'clock']"
								@click="$emit('openTimeTracking')"
							>
								{{ $t('ticket.detail.actions.timeTracking') }}
							</DropdownItem>
							<DropdownItem
								icon="list"
								@click="$emit('openMoveProject')"
							>
								{{ $t('ticket.detail.actions.moveProject') }}
							</DropdownItem>
							<DropdownItem
								icon="copy"
								@click="$emit('duplicate')"
							>
								{{ $t('ticket.detail.actions.duplicate') }}
							</DropdownItem>
							<hr class="dropdown-divider">
							<DropdownItem
								icon="trash-alt"
								icon-class="has-text-danger"
								class="has-text-danger"
								@click="$emit('delete')"
							>
								{{ $t('ticket.detail.actions.delete') }}
							</DropdownItem>
						</div>
					</template>
				</Dropdown>
			</div>
		</div>
	</header>
</template>

<script setup lang="ts">
import {computed} from 'vue'
import {useRouter} from 'vue-router'
import {useI18n} from 'vue-i18n'

import type {Ticket as ITicket} from '@/client/generated'

import {SHORTCUTS} from '@/constants/shortcuts'
import {useProjects} from '@/composables/useProjects'
import {useCopyToClipboard} from '@/composables/useCopyToClipboard'
import {getProjectTitle} from '@/helpers/getProjectTitle'
import {getDisplayName} from '@/helpers/user'
import {getTicketCodeFromTitle, ticketRoute} from '@/helpers/ticket'
import {formatDateSince} from '@/helpers/time/formatDate'
import {success} from '@/message'

import BaseButton from '@/components/base/BaseButton.vue'
import StatusControl from '@/components/tickets/workspace/StatusControl.vue'
import Dropdown from '@/components/misc/Dropdown.vue'
import DropdownItem from '@/components/misc/DropdownItem.vue'
import BucketSelect from '@/components/tickets/partials/BucketSelect.vue'
import ChecklistSummary from '@/components/tickets/partials/ChecklistSummary.vue'
import Heading from '@/components/tickets/partials/Heading.vue'

const props = defineProps<{
	ticket: ITicket,
	canWrite: boolean,
	timeTrackingEnabled: boolean,
}>()

defineEmits<{
	back: [],
	toggleFavorite: [],
	openAttachments: [],
	openRelatedTickets: [],
	openTimeTracking: [],
	openMoveProject: [],
	duplicate: [],
	delete: [],
	updateTicket: [ticket: ITicket],
}>()

const router = useRouter()
const {t} = useI18n({useScope: 'global'})
const projectList = useProjects()
const copy = useCopyToClipboard()

const project = computed(() => projectList.projects[props.ticket.project_id ?? 0])
const favoriteLabel = computed(() => props.ticket.is_favorite
	? t('ticket.detail.actions.unfavorite')
	: t('ticket.detail.actions.favorite'))

const parentTicket = computed<ITicket | null>(() => props.ticket.related_tickets?.parentticket?.[0] ?? null)

function isRealDate(value?: string | null): boolean {
	return Boolean(value) && new Date(value as string).getFullYear() > 1
}

const createdMeta = computed(() => isRealDate(props.ticket.created)
	? t('ticket.detail.created', [
		formatDateSince(props.ticket.created),
		getDisplayName(props.ticket.created_by),
	])
	: '')
const updatedMeta = computed(() => isRealDate(props.ticket.updated)
	? t('ticket.detail.updated', [formatDateSince(props.ticket.updated)])
	: '')

async function copyLink() {
	const resolved = router.resolve(ticketRoute(props.ticket))
	const absoluteURL = new URL(resolved.href, window.location.origin).href

	await copy(absoluteURL)
	success({message: t('ticket.detail.linkCopied')})
}
</script>

<style lang="scss" scoped>
.ticket-header {
	display: flex;
	flex-direction: column;
	// 16px between the breadcrumb bar, the title line and the status row.
	gap: 1rem;
	min-inline-size: 0;
}

// OpenProject-style status row: done/state control left, metadata center,
// quick actions right, all vertically centered on one line.
.ticket-header__status-row {
	display: flex;
	flex-wrap: wrap;
	align-items: center;
	gap: var(--space-2, .5rem) var(--space-4, 1rem);
	min-inline-size: 0;
}

.ticket-header__quick-actions {
	display: flex;
	align-items: center;
	gap: .375rem;
	margin-inline-start: auto;
}

.ticket-header__bar {
	grid-area: bar;
	display: flex;
	flex-wrap: wrap;
	align-items: center;
	gap: var(--space-2, .5rem);
	min-inline-size: 0;
}

.back-button {
	display: inline-flex;
	align-items: center;
	gap: var(--space-1, .25rem);
	min-inline-size: 0;
	min-block-size: 2.25rem;
	padding-inline: .5rem;
	font-size: var(--text-meta);
	color: var(--text-muted);
	background: transparent;
	border: 1px solid transparent;
	box-shadow: none;

	.icon {
		font-size: .875rem;
	}

	&:hover,
	&:focus-visible {
		color: var(--text-primary);
	}
}

@media screen and (max-width: $tablet) {
	.back-button__label {
		display: none;
	}
}

.subtitle {
	display: flex;
	flex-wrap: nowrap;
	align-items: center;
	gap: var(--space-1, .25rem);
	flex: 1 1 18rem;
	min-inline-size: 0;
	margin-block-end: 0;
	color: var(--text-muted);
	font-size: var(--text-meta);
	line-height: 1.4;
	// Keep the navigation on one line. The nav itself must not clip: the
	// bucket dropdown renders inside it and would be cut off.
	white-space: nowrap;

	a {
		color: var(--text-muted);
		font-weight: 500;
		// Long project names truncate on the link, not the nav, so the
		// dropdown stays unclipped.
		overflow: hidden;
		text-overflow: ellipsis;

		&:hover,
		&:focus-visible {
			color: var(--primary);
		}
	}

	.breadcrumb-separator {
		color: var(--text-muted);
	}
}

.ticket-header__parent {
	font-weight: 600;
}

.header-tools {
	display: flex;
	gap: .375rem;
	margin-inline-start: auto;
}

.ticket-title-block {
	display: flex;
	flex-direction: column;
	gap: var(--space-2, .5rem);
	min-inline-size: 0;
}

.ticket-meta {
	display: flex;
	flex-wrap: wrap;
	align-items: center;
	gap: var(--space-1, .25rem) .375rem;
	margin: 0;
	color: var(--text-muted);
	font-size: var(--text-meta);
	line-height: var(--leading-normal);
}

.ticket-meta__separator {
	color: var(--border);
}

.ticket-meta__created,
.ticket-meta__updated {
	min-inline-size: 0;
}

.ticket-header__toolbar {
	align-items: center;
}

.ticket-header__status-row :deep(.checklist-summary) {
	// Inline, compact: part of the status line instead of its own row.
	display: inline-flex;
	align-self: center;
	margin-inline-start: .25rem;
}

@media screen and (max-width: $tablet) {
	// Keep the stacked title block compact: one meta row that truncates
	// instead of pushing the rest of the page down on phones.
	.ticket-meta {
		flex-wrap: nowrap;
		overflow: hidden;
		white-space: nowrap;
	}

	.ticket-meta__created,
	.ticket-meta__updated {
		overflow: hidden;
		text-overflow: ellipsis;
	}
}

.header-toolbar {
	display: flex;
	flex-wrap: wrap;
	align-items: stretch;
	gap: .375rem;

	.button--mark-done {
		flex: 0 1 auto;
		line-height: 1.25;
		padding-block: .25rem;
		text-transform: none;
		justify-content: flex-start;
		text-align: start;
		background-color: transparent;
		box-shadow: none;

		// bright brand green with fixed dark text passes contrast in both themes
		&.is-pending {
			background-color: var(--success);
			color: hsl(215, 27.9%, 16.9%);

			&:hover,
			&:focus {
				filter: brightness(1.05);
			}
		}
	}
}

.toolbar-icon-button {
	display: inline-flex;
	align-items: center;
	justify-content: center;
	inline-size: 2.25rem;
	min-block-size: 2.25rem;
	font-size: .875rem;
	border-radius: $radius;
	border: 1px solid var(--grey-300);
	color: var(--grey-600);
	background: var(--scheme-main);
	transition: color $transition, background-color $transition, border-color $transition, transform 100ms ease;

	&:hover,
	&:focus-visible {
		color: var(--text);
		border-color: var(--grey-400);
	}

	&:active {
		transform: scale(.95);
	}

	&.is-favorite {
		color: var(--warning);
		border-color: color-mix(in srgb, var(--warning) 40%, transparent);
		background: color-mix(in srgb, var(--warning) 10%, var(--scheme-main));
	}
}

.checklist-summary {
	padding-inline-start: .25rem;
}
</style>
