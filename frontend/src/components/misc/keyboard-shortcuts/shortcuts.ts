import type {RouteLocation} from 'vue-router'

import {PRIMARY_MODIFIER_KEY, SHORTCUTS} from '@/constants/shortcuts'
import {shortcutBindingToDisplay} from '@/helpers/shortcut'

const ctrl = PRIMARY_MODIFIER_KEY

export interface Shortcut {
	title: string
	keys: string[]
	combination?: 'then'
}

export interface ShortcutGroup {
	title: string
	available?: (route: RouteLocation) => boolean
	shortcuts: Shortcut[]
}

export const KEYBOARD_SHORTCUTS: ShortcutGroup[] = [
	{
		title: 'keyboardShortcuts.general',
		shortcuts: [
			{
				title: 'keyboardShortcuts.toggleMenu',
				...shortcutBindingToDisplay(SHORTCUTS.toggleMenu),
			},
			{
				title: 'keyboardShortcuts.quickSearch',
				...shortcutBindingToDisplay(SHORTCUTS.quickSearch),
			},
		],
	},
	{
		title: 'keyboardShortcuts.navigation.title',
		shortcuts: [
			{
				title: 'keyboardShortcuts.navigation.upcoming',
				...shortcutBindingToDisplay(SHORTCUTS.navigation.upcoming),
			},
			{
				title: 'keyboardShortcuts.navigation.projects',
				...shortcutBindingToDisplay(SHORTCUTS.navigation.projects),
			},
			{
				title: 'keyboardShortcuts.navigation.labels',
				...shortcutBindingToDisplay(SHORTCUTS.navigation.labels),
			},
			{
				title: 'keyboardShortcuts.navigation.teams',
				...shortcutBindingToDisplay(SHORTCUTS.navigation.teams),
			},
		],
	},
	{
		title: 'keyboardShortcuts.list.title',
		available: (route) => route.name === 'project.view',
		shortcuts: [
			{
				title: 'keyboardShortcuts.list.navigateDown',
				keys: ['j'],
			},
			{
				title: 'keyboardShortcuts.list.navigateUp',
				keys: ['k'],
			},
			{
				title: 'keyboardShortcuts.list.open',
				keys: ['enter'],
			},
		],
	},
	{
		title: 'project.kanban.title',
		available: (route) => route.name === 'project.view',
		shortcuts: [
			{
				title: 'keyboardShortcuts.ticket.done',
				keys: [ctrl, 'click'],
			},
		],
	},
	{
		title: 'keyboardShortcuts.project.title',
		available: (route) => (route.name as string)?.startsWith('project.'),
		shortcuts: [
			{
				title: 'keyboardShortcuts.project.switchToListView',
				keys: ['g', 'l'],
				combination: 'then',
			},
			{
				title: 'keyboardShortcuts.project.switchToGanttView',
				keys: ['g', 'g'],
				combination: 'then',
			},
			{
				title: 'keyboardShortcuts.project.switchToTableView',
				keys: ['g', 't'],
				combination: 'then',
			},
			{
				title: 'keyboardShortcuts.project.switchToKanbanView',
				keys: ['g', 'k'],
				combination: 'then',
			},
		],
	},
	{
		title: 'keyboardShortcuts.gantt.title',
		available: (route) => route.name === 'project.view',
		shortcuts: [
			{
				title: 'keyboardShortcuts.gantt.moveTicketLeft',
				keys: ['←'],
			},
			{
				title: 'keyboardShortcuts.gantt.moveTicketRight',
				keys: ['→'],
			},
			{
				title: 'keyboardShortcuts.gantt.expandTicketLeft',
				keys: ['shift', '←'],
			},
			{
				title: 'keyboardShortcuts.gantt.expandTicketRight',
				keys: ['shift', '→'],
			},
			{
				title: 'keyboardShortcuts.gantt.shrinkTicketLeft',
				keys: [ctrl, '←'],
			},
			{
				title: 'keyboardShortcuts.gantt.shrinkTicketRight',
				keys: [ctrl, '→'],
			},
		],
	},
	{
		title: 'keyboardShortcuts.ticket.title',
		available: (route) => route.name === 'ticket.detail',
		shortcuts: [
			{
				title: 'keyboardShortcuts.ticket.done',
				...shortcutBindingToDisplay(SHORTCUTS.ticketDetail.done),
			},
			{
				title: 'keyboardShortcuts.ticket.doneAndBack',
				...shortcutBindingToDisplay(SHORTCUTS.ticketDetail.doneAndBack),
			},
			{
				title: 'keyboardShortcuts.ticket.assign',
				...shortcutBindingToDisplay(SHORTCUTS.ticketDetail.assignees),
			},
			{
				title: 'keyboardShortcuts.ticket.labels',
				...shortcutBindingToDisplay(SHORTCUTS.ticketDetail.labels),
			},
			{
				title: 'keyboardShortcuts.ticket.dueDate',
				...shortcutBindingToDisplay(SHORTCUTS.ticketDetail.dueDate),
			},
			{
				title: 'keyboardShortcuts.ticket.attachment',
				...shortcutBindingToDisplay(SHORTCUTS.ticketDetail.attachments),
			},
			{
				title: 'keyboardShortcuts.ticket.related',
				...shortcutBindingToDisplay(SHORTCUTS.ticketDetail.relatedTickets),
			},
			{
				title: 'keyboardShortcuts.ticket.move',
				...shortcutBindingToDisplay(SHORTCUTS.ticketDetail.moveProject),
			},
			{
				title: 'keyboardShortcuts.ticket.color',
				...shortcutBindingToDisplay(SHORTCUTS.ticketDetail.color),
			},
			{
				title: 'keyboardShortcuts.ticket.reminder',
				...shortcutBindingToDisplay(SHORTCUTS.ticketDetail.reminder),
			},
			{
				title: 'keyboardShortcuts.ticket.description',
				keys: ['e'],
			},
			{
				title: 'keyboardShortcuts.ticket.priority',
				...shortcutBindingToDisplay(SHORTCUTS.ticketDetail.priority),
			},
			{
				title: 'keyboardShortcuts.ticket.delete',
				...shortcutBindingToDisplay(SHORTCUTS.ticketDetail.delete),
			},
			{
				title: 'keyboardShortcuts.ticket.favorite',
				...shortcutBindingToDisplay(SHORTCUTS.ticketDetail.favorite),
			},
			{
				title: 'keyboardShortcuts.ticket.openProject',
				...shortcutBindingToDisplay(SHORTCUTS.ticketDetail.openProject),
			},
			{
				title: 'keyboardShortcuts.ticket.save',
				keys: [ctrl, 's'],
			},
			{
				title: 'keyboardShortcuts.ticket.copyIdentifier',
				keys: ['.'],
			},
			{
				title: 'keyboardShortcuts.ticket.copyIdentifierAndTitle',
				keys: ['.', '.'],
				combination: 'then',
			},
			{
				title: 'keyboardShortcuts.ticket.copyIdentifierTitleAndUrl',
				keys: ['.', '.', '.'],
				combination: 'then',
			},
			{
				title: 'keyboardShortcuts.ticket.copyUrl',
				keys: [ctrl, '.'],
			},
		],
	},
] as const
