<script setup lang="ts" generic="T extends IUser">
import type {User as IUser} from '@/client/generated'
import BaseButton from '@/components/base/BaseButton.vue'
import User from '@/components/misc/User.vue'

withDefaults(defineProps<{
	assignees: T[],
	disabled?: boolean,
	avatarSize?: number,
	inline?: boolean,
	/** add this boolean prop to enable removal of assignees */
	canRemove?: boolean,
}>(), {
	avatarSize: 30,
	inline: false,
	canRemove: false,
})

defineEmits<{
	remove: [user: T],
}>()
</script>

<template>
	<div
		class="assignees-list"
		:class="{'is-inline': inline}"
	>
		<span
			v-for="user in assignees"
			:key="user.id"
			class="assignee"
		>
			<User
				:key="'user'+user.id"
				:avatar-size="avatarSize"
				:show-username="true"
				:user="user"
				:class="{'m-2': canRemove && !disabled}"
			/>
			<BaseButton
				v-if="canRemove && !disabled"
				:key="'delete'+user.id"
				class="remove-assignee"
				:aria-label="$t('ticket.detail.removeAssignee', {user: user.name || user.username})"
				@click="$emit('remove', user)"
			>
				<Icon icon="times" />
			</BaseButton>
		</span>
	</div>
</template>

<style scoped lang="scss">
.assignees-list {
	display: flex;
	flex-wrap: wrap;
	align-items: center;
	gap: .375rem .5rem;

	// Assignees always show avatar and name together.
	:deep(.user) {
		display: flex;
		align-content: center;
		align-items: center;
		gap: .375rem;
	}

	:deep(.user > .username) {
		font-size: .8125rem;
		white-space: nowrap;
	}

	&.is-inline {
		:deep(.user) {
			display: inline-flex;
			text-wrap: nowrap;
		}
	}
}

.assignee {
	position: relative;
	transition: all $transition;

	:deep(.user img) {
		border: 2px solid var(--white);
		margin-inline-end: 0;
	}
}

.remove-assignee {
	position: absolute;
	inset-block-start: 4px;
	inset-inline-start: 2px;
	color: var(--danger);
	background: var(--white);
	display: block;
	border-radius: 100%;
	font-size: .75rem;
	inline-size: 18px;
	block-size: 18px;
	// Only needs to beat the overlapping sibling avatars, so keep it low enough
	// for popups like the bucket dropdown (z-index 20) to paint above it.
	z-index: 1;
}
</style>
