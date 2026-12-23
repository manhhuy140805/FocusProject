<script setup lang="ts">
import {useQuery} from '@tanstack/vue-query'
import {apiTokensQuery, useDeleteApiTokenMutation, useRotateApiTokenMutation} from '@/client/queries/apiTokens'
import {isApiTokenExpired} from '@/helpers/apiToken'
import {computed, onMounted, ref} from 'vue'
import {useRoute, useRouter} from 'vue-router'
import {useRouteQuery} from '@vueuse/router'
import {normalizePageNumber} from '@/client/queries/pagination'
import {useClampedPage} from '@/composables/useClampedPage'
import {formatDateSince, formatDisplayDate} from '@/helpers/time/formatDate'
import XButton from '@/components/input/Button.vue'
import BaseButton from '@/components/base/BaseButton.vue'
import EmptyState from '@/components/misc/EmptyState.vue'
import Message from '@/components/misc/Message.vue'
import Pagination from '@/components/misc/Pagination.vue'
import type {ApiToken as IApiToken} from '@/client/generated'
import ApiTokenForm from '@/components/token/ApiTokenForm.vue'
import {useCopyToClipboard} from '@/composables/useCopyToClipboard'
import {getApiBaseUrl} from '@/helpers/apiUrl'

const page = useRouteQuery('page', '1', {transform: normalizePageNumber})
const {data, isFetching, isPlaceholderData} = useQuery(computed(() => apiTokensQuery(page.value)))
useClampedPage(page, {data, isPlaceholderData})
const tokens = computed(() => data.value?.items ?? [])
const totalPages = computed(() => data.value?.total_pages ?? 0)
const deleteMutation = useDeleteApiTokenMutation()
const apiDocsUrl = `${getApiBaseUrl()}/docs`
const showCreateForm = ref(false)
const createdToken = ref('')

const rotateMutation = useRotateApiTokenMutation()
const copy = useCopyToClipboard()
const rotation = ref<
	| {step: 'confirm' | 'pending', token: IApiToken}
	| {step: 'done', secret: string}
>()

function closeRotation() {
	if (rotation.value?.step !== 'pending') rotation.value = undefined
}

async function rotateToken() {
	if (rotation.value?.step !== 'confirm') return
	const {token} = rotation.value
	if (!token.id) return
	rotation.value = {step: 'pending', token}
	try {
		const secret = await rotateMutation.mutateAsync(token.id)
		createdToken.value = ''
		rotation.value = {step: 'done', secret}
	} catch {
		rotation.value = {step: 'confirm', token}
	}
}

const showDeleteModal = ref<boolean>(false)
const tokenToDelete = ref<IApiToken>()

const route = useRoute()
const router = useRouter()

const initialTitle = ref('')
const initialScopes = ref('')

// Query params seed a one-off create flow; drop them once consumed so a reload
// does not resurrect the dialog on top of the token list.
function clearCreateQuery() {
	if (!route.query.title && !route.query.scopes) return
	const query = {...route.query}
	delete query.title
	delete query.scopes
	router.replace({query})
}

function closeCreate() {
	showCreateForm.value = false
	clearCreateQuery()
}

onMounted(() => {
	// Apply query parameters if present
	const titleParam = Array.isArray(route.query.title) ? route.query.title[0] : route.query.title
	const scopesParam = Array.isArray(route.query.scopes) ? route.query.scopes[0] : route.query.scopes

	if (titleParam) {
		initialTitle.value = titleParam
	}
	if (scopesParam) {
		initialScopes.value = scopesParam
	}
	if (titleParam || scopesParam) {
		showCreateForm.value = true
	}
})

async function deleteToken() {
	const token = tokenToDelete.value
	if (!token?.id) {
		return
	}
	tokenToDelete.value = undefined
	showDeleteModal.value = false
	try {
		await deleteMutation.mutateAsync(token.id)
	} catch { /* Mutation reports the error. */ }
}

function formatPermissionTitle(title: string): string {
	return title.replaceAll('_', ' ')
}

function onTokenCreated(token: IApiToken) {
	createdToken.value = token.token ?? ''
	showCreateForm.value = false
	clearCreateQuery()
}
</script>

<template>
	<section class="settings-page">
		<header class="settings-page__header">
			<div>
				<h2 class="settings-page__title">
					{{ $t('user.settings.apiTokens.title') }}
				</h2>
				<p class="settings-page__description">
					{{ $t('user.settings.apiTokens.general') }}
					<BaseButton :href="apiDocsUrl">
						{{ $t('user.settings.apiTokens.apiDocs') }}
					</BaseButton>.
				</p>
			</div>
			<!-- The empty state carries the action on its own, so the header stays quiet then. -->
			<XButton
				v-if="tokens.length > 0"
				:loading="isFetching || deleteMutation.isPending.value"
				@click="showCreateForm = true"
			>
				{{ $t('user.settings.apiTokens.createAToken') }}
			</XButton>
		</header>

		<EmptyState
			v-if="!isFetching && tokens.length === 0"
			icon="lock"
			:title="$t('user.settings.apiTokens.emptyTitle')"
			:description="$t('user.settings.apiTokens.emptyDescription')"
		>
			<template #actions>
				<XButton @click="showCreateForm = true">
					{{ $t('user.settings.apiTokens.createAToken') }}
				</XButton>
			</template>
		</EmptyState>

		<div
			v-if="tokens.length > 0"
			class="has-horizontal-overflow"
		>
			<table class="table">
				<thead>
					<tr>
						<th>{{ $t('misc.id') }}</th>
						<th>{{ $t('user.settings.apiTokens.attributes.title') }}</th>
						<th>{{ $t('user.settings.apiTokens.attributes.permissions') }}</th>
						<th>{{ $t('user.settings.apiTokens.attributes.expiresAt') }}</th>
						<th>{{ $t('misc.created') }}</th>
						<th class="has-text-end">
							{{ $t('misc.actions') }}
						</th>
					</tr>
				</thead>
				<tbody>
					<tr
						v-for="tk in tokens"
						:key="tk.id"
					>
						<td>{{ tk.id }}</td>
						<td>{{ tk.title }}</td>
						<td class="is-capitalized">
							<template
								v-for="(v, p) in tk.permissions"
								:key="'permission-' + p"
							>
								<strong>{{ formatPermissionTitle(p) }}:</strong>
								{{ (v ?? []).map(formatPermissionTitle).join(', ') }}
								<br>
							</template>
						</td>
						<td>
							{{ formatDisplayDate(tk.expires_at) }}
							<p
								v-if="isApiTokenExpired(tk)"
								class="has-text-danger"
							>
								{{ $t('user.settings.apiTokens.expired', {ago: formatDateSince(tk.expires_at)}) }}
							</p>
						</td>
						<td>{{ formatDisplayDate(tk.created) }}</td>
						<td class="has-text-end">
							<div class="is-inline-flex">
								<XButton
									variant="secondary"
									:wrap="false"
									class="mie-2"
									@click="rotation = {step: 'confirm', token: tk}"
								>
									{{ $t('user.settings.apiTokens.rotate.action') }}
								</XButton>
								<XButton
									variant="secondary"
									:wrap="false"
									@click="() => {tokenToDelete = tk; showDeleteModal = true}"
								>
									{{ $t('misc.delete') }}
								</XButton>
							</div>
						</td>
					</tr>
				</tbody>
			</table>
		</div>

		<Pagination
			:total-pages="totalPages"
			:current-page="page"
		/>

		<Modal
			:enabled="showCreateForm"
			wide
			fit
			@close="closeCreate"
		>
			<template #header>
				{{ $t('user.settings.apiTokens.createDialogTitle') }}
			</template>
			<template #text>
				<ApiTokenForm
					plain
					:initial-title="initialTitle"
					:initial-scopes="initialScopes"
					@created="onTokenCreated"
					@cancel="closeCreate"
				/>
			</template>
			<template #actions>
				<span />
			</template>
		</Modal>

		<Modal
			:enabled="createdToken !== ''"
			@close="createdToken = ''"
		>
			<template #header>
				{{ $t('user.settings.apiTokens.createdTitle') }}
			</template>
			<template #text>
				<Message>
					<i18n-t
						keypath="user.settings.apiTokens.tokenCreatedSuccess"
						scope="global"
					>
						<template #token>
							<code class="created-token">{{ createdToken }}</code>
						</template>
					</i18n-t><br>
					{{ $t('user.settings.apiTokens.tokenCreatedNotSeeAgain') }}
				</Message>
			</template>
			<template #actions>
				<XButton
					variant="secondary"
					class="mie-2"
					@click="copy(createdToken)"
				>
					{{ $t('user.settings.apiTokens.copy') }}
				</XButton>
				<XButton @click="createdToken = ''">
					{{ $t('user.settings.apiTokens.done') }}
				</XButton>
			</template>
		</Modal>

		<Modal
			:enabled="!!rotation"
			@close="closeRotation"
		>
			<template #header>
				<template v-if="rotation?.step === 'done'">
					{{ $t('user.settings.apiTokens.rotate.success') }}
				</template>
				<template v-else-if="rotation">
					{{ $t('user.settings.apiTokens.rotate.confirm', {title: rotation.token.title}) }}
				</template>
			</template>
			<template #text>
				<template v-if="rotation?.step === 'done'">
					<p><code>{{ rotation.secret }}</code></p>
					<p>{{ $t('user.settings.apiTokens.tokenCreatedNotSeeAgain') }}</p>
				</template>
				<p v-else>
					{{ $t('user.settings.apiTokens.rotate.warning') }}
				</p>
			</template>
			<template #actions>
				<template v-if="rotation?.step === 'done'">
					<XButton
						variant="secondary"
						class="mie-2"
						@click="copy(rotation.secret)"
					>
						{{ $t('user.settings.apiTokens.rotate.copy') }}
					</XButton>
					<XButton @click="closeRotation">
						{{ $t('ticket.attributes.done') }}
					</XButton>
				</template>
				<template v-else>
					<XButton
						variant="tertiary"
						class="mie-2"
						:disabled="rotation?.step === 'pending'"
						@click="closeRotation"
					>
						{{ $t('misc.cancel') }}
					</XButton>
					<XButton
						:loading="rotation?.step === 'pending'"
						:disabled="rotation?.step === 'pending'"
						@click="rotateToken"
					>
						{{ $t('user.settings.apiTokens.rotate.action') }}
					</XButton>
				</template>
			</template>
		</Modal>

		<Modal
			:enabled="showDeleteModal"
			@close="showDeleteModal = false"
			@submit="deleteToken()"
		>
			<template #header>
				{{ $t('user.settings.apiTokens.delete.header') }}
			</template>

			<template #text>
				<p v-if="tokenToDelete">
					{{ $t('user.settings.apiTokens.delete.text1', {token: tokenToDelete.title}) }}<br>
					{{ $t('user.settings.apiTokens.delete.text2') }}
				</p>
			</template>
		</Modal>
	</section>
</template>

<style lang="scss" scoped>
.settings-page__header {
	display: flex;
	align-items: flex-start;
	justify-content: space-between;
	gap: var(--space-4);
	margin-block-end: var(--space-4);

	@media screen and (max-width: $tablet) {
		flex-direction: column;
	}
}

.settings-page__title {
	margin: 0 0 var(--space-1);
	font-size: var(--text-xl, 1.375rem);
	font-weight: 700;
	color: var(--text-primary, var(--text-strong));
}

.settings-page__description {
	margin: 0;
	color: var(--text-secondary, var(--text-muted));
	font-size: var(--text-body, 0.875rem);
	max-inline-size: 70ch;
}

.created-token {
	display: inline-block;
	margin-block: var(--space-2);
	padding: var(--space-2);
	overflow-wrap: anywhere;
}
</style>
