<script lang="ts" setup>
import {computed} from 'vue'
import {useConfigStore} from '@/stores/config'
import {useBaseStore} from '@/stores/base'
import {useTickets} from '@/composables/useTickets'
const configStore = useConfigStore()
const baseStore = useBaseStore()
const migratorsEnabled = computed(() => configStore.available_migrators?.length > 0)
const query = useTickets({params: {per_page: 1}}, {enabled: () => migratorsEnabled.value && !baseStore.hasTickets})
const loading = query.isFetching
const show = computed(() => migratorsEnabled.value
	&& !baseStore.hasTickets
	&& query.isSuccess.value
	&& query.tickets.value.length === 0)
</script>

<template>
	<template v-if="show && !loading">
		<p class="mbs-4">
			{{ $t('home.project.importText') }}
		</p>
		<XButton
			:to="{ name: 'migrate.start' }"
			:shadow="false"
		>
			{{ $t('home.project.import') }}
		</XButton>
	</template>
</template>
