import type {DatabaseNotification, User, Ticket, Project, Team} from '@/client/generated'
import type {RouteLocationRaw} from 'vue-router'
import {getDisplayName} from '@/helpers/user'
import {getTicketIdentifier} from '@/helpers/ticket'

export const NOTIFICATION_NAMES = {
	'TICKET_COMMENT': 'ticket.comment',
	'TICKET_ASSIGNED': 'ticket.assigned',
	'TICKET_DELETED': 'ticket.deleted',
	'TICKET_CREATED': 'ticket.created',
	'TICKET_REMINDER': 'ticket.reminder',
	'PROJECT_CREATED': 'project.created',
	'TEAM_MEMBER_ADDED': 'team.member.added',
	'TICKET_MENTIONED': 'ticket.mentioned',
} as const

function record(value: unknown): Record<string, unknown> {
	return typeof value === 'object' && value !== null ? value as Record<string, unknown> : {}
}

export function notificationDoer(n: DatabaseNotification): User | undefined {
	const doer = record(record(n.notification).doer)
	return typeof doer.id === 'number' ? doer as User : undefined
}

export function notificationText(n: DatabaseNotification, user: Pick<User, 'id'> | null = null): string {
	const payload = record(n.notification)
	const ticket = record(payload.ticket) as Ticket
	const project = record(payload.project) as Project
	const assignee = record(payload.assignee) as User
	const member = record(payload.member) as User
	const team = record(payload.team) as Team
	const doer = record(payload.doer) as User
	let who: string
	switch (n.name) {
		case NOTIFICATION_NAMES.TICKET_COMMENT:
			return `commented on ${getTicketIdentifier(ticket)}`
		case NOTIFICATION_NAMES.TICKET_ASSIGNED:
			who = `${getDisplayName(assignee)}`

			if (user !== null && user.id === assignee.id) {
				who = 'you'
			}

			return `assigned ${who} to ${getTicketIdentifier(ticket)}`
		case NOTIFICATION_NAMES.TICKET_DELETED:
			return `deleted ${getTicketIdentifier(ticket)}`
		case NOTIFICATION_NAMES.TICKET_CREATED:
			return `created ${getTicketIdentifier(ticket)}`
		case NOTIFICATION_NAMES.PROJECT_CREATED:
			return `created ${project.title}`
		case NOTIFICATION_NAMES.TEAM_MEMBER_ADDED:
			who = `${getDisplayName(member)}`

			if (user !== null && user.id === member.id) {
				who = 'you'
			}

			return `added ${who} to the ${team.name} team`
		case NOTIFICATION_NAMES.TICKET_REMINDER:
			return `Reminder for ${getTicketIdentifier(ticket)} ${ticket.title} (${project.title})`
		case NOTIFICATION_NAMES.TICKET_MENTIONED:
			return `${getDisplayName(doer)} mentioned you on ${getTicketIdentifier(ticket)}`
	}

	return ''
}

export interface NotificationTarget {
	kind: 'ticket' | 'project' | 'team'
	identifier: string
	title: string
}

export function notificationTarget(n: DatabaseNotification): NotificationTarget | null {
	const payload = record(n.notification)
	const ticket = record(payload.ticket) as Pick<Ticket, 'id' | 'identifier' | 'index' | 'title'>
	const ticketNames = [
		NOTIFICATION_NAMES.TICKET_COMMENT,
		NOTIFICATION_NAMES.TICKET_ASSIGNED,
		NOTIFICATION_NAMES.TICKET_REMINDER,
		NOTIFICATION_NAMES.TICKET_MENTIONED,
		NOTIFICATION_NAMES.TICKET_CREATED,
	] as string[]
	if (ticketNames.includes(n.name ?? '') && typeof ticket.id === 'number' && ticket.id > 0) {
		return {
			kind: 'ticket',
			identifier: getTicketIdentifier(ticket),
			title: typeof ticket.title === 'string' ? ticket.title : '',
		}
	}

	if (n.name === NOTIFICATION_NAMES.PROJECT_CREATED) {
		const project = record(payload.project) as Pick<Project, 'id' | 'title'>
		if (typeof project.id === 'number' && project.id > 0) {
			return {kind: 'project', identifier: '', title: typeof project.title === 'string' ? project.title : ''}
		}
	}

	if (n.name === NOTIFICATION_NAMES.TEAM_MEMBER_ADDED) {
		const team = record(payload.team) as Pick<Team, 'id' | 'name'>
		if (typeof team.id === 'number' && team.id > 0) {
			return {kind: 'team', identifier: '', title: typeof team.name === 'string' ? team.name : ''}
		}
	}

	return null
}

export function notificationRoute(n: DatabaseNotification): RouteLocationRaw | null {
	const payload = record(n.notification)
	const ticketNames = [
		NOTIFICATION_NAMES.TICKET_COMMENT,
		NOTIFICATION_NAMES.TICKET_ASSIGNED,
		NOTIFICATION_NAMES.TICKET_REMINDER,
		NOTIFICATION_NAMES.TICKET_MENTIONED,
		NOTIFICATION_NAMES.TICKET_CREATED,
	] as string[]
	if (ticketNames.includes(n.name ?? '')) {
		const id = record(payload.ticket).id
		return typeof id === 'number' && id > 0 ? {name: 'ticket.detail', params: {id}} : null
	}
	if (n.name === NOTIFICATION_NAMES.PROJECT_CREATED) {
		const projectId = record(payload.project).id
		return typeof projectId === 'number' && projectId > 0 ? {name: 'ticket.index', params: {projectId}} : null
	}
	if (n.name === NOTIFICATION_NAMES.TEAM_MEMBER_ADDED) {
		const id = record(payload.team).id
		return typeof id === 'number' && id > 0 ? {name: 'teams.edit', params: {id}} : null
	}
	return null
}
