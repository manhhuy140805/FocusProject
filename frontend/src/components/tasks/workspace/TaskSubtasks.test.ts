import {describe, expect, it} from 'vitest'
import {mount} from '@vue/test-utils'
import {defineComponent} from 'vue'

import type {Task as ITask} from '@/client/generated'
import TaskSubtasks from './TaskSubtasks.vue'

const RelatedTasks = defineComponent({
	name: 'RelatedTasks',
	props: {
		taskId: {type: Number, default: 0},
		initialRelatedTasks: {type: Object, default: () => ({})},
		projectId: {type: Number, default: 0},
		editEnabled: {type: Boolean, default: false},
		showNoRelationsNotice: {type: Boolean, default: false},
		mode: {type: String, default: 'all'},
	},
	template: '<div class="related-tasks-stub" />',
})

function mountSubtasks(props: Record<string, unknown> = {}) {
	return mount(TaskSubtasks, {
		props: {
			taskId: 7,
			projectId: 3,
			editEnabled: true,
			...props,
		},
		global: {
			stubs: {RelatedTasks},
		},
	})
}

describe('TaskSubtasks', () => {
	it('renders the subtask view of the relation list', () => {
		const related = {subtask: [{id: 10, title: 'Ship it', done: false}]} as ITask['related_tasks']
		const wrapper = mountSubtasks({initialRelatedTasks: related})

		const relatedTasks = wrapper.findComponent(RelatedTasks)
		expect(relatedTasks.exists()).toBe(true)
		expect(relatedTasks.props()).toMatchObject({
			taskId: 7,
			projectId: 3,
			editEnabled: true,
			mode: 'subtasks',
			initialRelatedTasks: related,
			showNoRelationsNotice: false,
		})
	})

	it('defaults to no relation payload and hides the empty notice', () => {
		const wrapper = mountSubtasks()
		const relatedTasks = wrapper.findComponent(RelatedTasks)

		expect(relatedTasks.props('initialRelatedTasks')).toEqual({})
		expect(relatedTasks.props('showNoRelationsNotice')).toBe(false)
	})
})
