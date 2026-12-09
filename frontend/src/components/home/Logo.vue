<script setup lang="ts">
import { computed } from 'vue'
import { useColorScheme } from '@/composables/useColorScheme'

const props = withDefaults(defineProps<{
	compact?: boolean,
}>(), {
	compact: false,
})

const { isDark } = useColorScheme()

const Logo = computed(() => {
	if (props.compact) {
		return '/images/logo-focus-project/focus-project-icon.png'
	}

	return isDark.value
		? '/images/logo-focus-project/focus-project-logo-dark.png'
		: '/images/logo-focus-project/focus-project-logo-light.png'
})

const CustomLogo = computed(() => {
	const lightLogo = window.CUSTOM_LOGO_URL
	const darkLogo = window.CUSTOM_LOGO_URL_DARK

	if (!lightLogo && !darkLogo) return ''
	if (!darkLogo) return lightLogo
	if (!lightLogo) return darkLogo

	return isDark.value ? darkLogo : lightLogo
})

const logoSrc = computed(() => CustomLogo.value || Logo.value)
</script>

<template>
	<div>
		<img
			:src="logoSrc"
			alt="FocusProject"
			class="logo"
			:class="{'is-compact': compact}"
		>
	</div>
</template>

<style lang="scss" scoped>
.logo {
	color: var(--logo-text-color);
	max-inline-size: 168px;
	max-block-size: 48px;

	&.is-compact {
		max-inline-size: 32px;
		max-block-size: 32px;
	}
}
</style>
