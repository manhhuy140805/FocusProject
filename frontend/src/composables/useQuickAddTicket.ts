import {computed} from 'vue'
import {useRouter} from 'vue-router'
import type {Ticket, Label} from '@/client/generated'
import {
	useCreateTicketMutation,
	useBulkCreateTicketsMutation,
	useAddTicketAssigneeMutation,
	useAddTicketLabelMutation,
} from '@/client/queries/ticketMutations'
import {ensureLabels, refreshLabels, getLabelByExactTitle, useCreateLabelMutation} from '@/client/queries/labels'
import {ensureProjects, findProjectByExactTitle} from '@/client/queries/projects'
import {searchProjectUsers} from '@/client/queries/userSearch'
import {useAuthStore} from '@/stores/auth'
import {useConfigStore} from '@/stores/config'
import {parseTicketText, PREFIXES} from '@/modules/quickAddMagic'
import {buildQuickAddTicket} from '@/helpers/ticket'
import {getRandomColorHex} from '@/helpers/color/randomColor'
import {runWrites} from '@/helpers/runWrites'
import {error} from '@/message'
import {i18n} from '@/i18n'
import {ticketRemindersFromSettings} from '@/helpers/userSettings'
import {
	assertClientRequestContext,
	captureClientRequestContext,
	type ClientRequestContext,
} from '@/client/requestContext'

interface ResolvedLabels {
	labels: Label[]
	skipped: string[]
}

export function reportSkippedLabels(skipped: string[]) {
	if (!skipped.length) return
	error({message: i18n.global.t('ticket.label.createFailed', {labels: skipped.join(', ')})})
}

export function useQuickAddTicket() {
	const create = useCreateTicketMutation()
	const bulk = useBulkCreateTicketsMutation()
	const addAssignee = useAddTicketAssigneeMutation()
	const addLabel = useAddTicketLabelMutation()
	const createLabel = useCreateLabelMutation()
	const auth = useAuthStore()
	const config = useConfigStore()
	const router = useRouter()

	async function findProjectId({project, projectId}: {project?: string | null, projectId: number}) {
		if (project) {
			const {projects} = await ensureProjects()
			const found = findProjectByExactTitle(projects, project)
				?? projects.find(item => item.identifier?.toLowerCase() === project.toLowerCase())
			if (found?.id) return found.id
		}
		const routeProjectId = Number(router.currentRoute.value.params.projectId)
		const id = routeProjectId > 0 ? routeProjectId : projectId
		if (id <= 0) throw new Error('NO_PROJECT')
		return id
	}

	async function ensureLabelsExist(titles: string[], context = captureClientRequestContext()): Promise<ResolvedLabels> {
		const wanted = [...new Set(titles)]
		if (!wanted.length) return {labels: [], skipped: []}
		assertClientRequestContext(context)
		let labels: Label[] = []
		try {
			labels = await ensureLabels()
			if (wanted.some(title => !getLabelByExactTitle(labels, title))) labels = await refreshLabels()
		} catch {
			assertClientRequestContext(context)
		}
		const found = await Promise.all(wanted.map(async title => {
			assertClientRequestContext(context)
			const existing = getLabelByExactTitle(labels, title)
			if (existing) return {title, label: existing}
			// A label must never fail the ticket it belongs to; the caller summarises what was skipped.
			try {
				return {title, label: await createLabel.mutateAsync({title, hex_color: getRandomColorHex()})}
			} catch {
				assertClientRequestContext(context)
				return {title, label: undefined}
			}
		}))
		return {
			labels: found.map(({label}) => label).filter((label): label is Label => label !== undefined),
			skipped: found.filter(({label}) => label === undefined).map(({title}) => title),
		}
	}

	async function build(input: Partial<Ticket>, context: ClientRequestContext) {
		const mode = auth.settings.frontend_settings.quick_add_magic_mode
		const parsed = parseTicketText(input.title ?? '', mode)
		// A title that is only magic stays a literal title: nothing parsed out of it may move or decorate the ticket.
		const magicOnly = !parsed.text
		const project_id = await findProjectId({
			project: magicOnly ? null : parsed.project,
			projectId: input.project_id ?? 0,
		})
		assertClientRequestContext(context)
		const matches = magicOnly ? [] : await Promise.all(parsed.assignees.map(async match => {
			const users = await searchProjectUsers(project_id, match)
			const query = match.toLowerCase()
			const user = users.find(user => [user.username, user.name, user.email].some(value => users.length === 1
				? value?.toLowerCase().includes(query)
				: value?.toLowerCase() === query))
			return user ? {...user, match} : undefined
		}))
		assertClientRequestContext(context)
		const defaults = ticketRemindersFromSettings(auth.settings.frontend_settings.quick_add_default_reminders)
		const built = buildQuickAddTicket(
			parsed,
			{...input, project_id},
			PREFIXES[mode],
			matches.filter(user => user !== undefined),
			defaults,
		)

		// The picker values in the create modal are explicit user choices, so they
		// win over whatever quick add magic parsed out of the title. `undefined`
		// means the picker was untouched and magic may still set the field; an
		// empty description is the form default, not an explicit choice, so it
		// must not clobber a description typed with quick add magic.
		const explicit = {
			...(input.description ? {description: input.description} : {}),
			...(input.priority !== undefined ? {priority: input.priority} : {}),
			...(input.due_date !== undefined ? {due_date: input.due_date} : {}),
			...(input.start_date !== undefined ? {start_date: input.start_date} : {}),
			...(input.end_date !== undefined ? {end_date: input.end_date} : {}),
			...(input.bucket_id !== undefined ? {bucket_id: input.bucket_id} : {}),
			...(input.assignees?.length ? {assignees: input.assignees} : {}),
		}
		const pickerLabels = (input.labels ?? []).flatMap(label => label.title ? [label.title] : [])

		return {
			ticket: {
				...built,
				...explicit,
			},
			parsedLabels: [...new Set([...(magicOnly ? [] : parsed.labels), ...pickerLabels])],
		}
	}

	async function addLabelsToTicket(
		{ticket, parsedLabels}: {ticket: Ticket, parsedLabels: string[]},
		context = captureClientRequestContext(),
	) {
		const {labels, skipped} = await ensureLabelsExist(parsedLabels, context)
		await runWrites(labels, label => {
			assertClientRequestContext(context)
			return addLabel.mutateAsync({ticketId: ticket.id!, label: {...label, id: label.id!}})
		}, config.concurrent_writes)
		return {ticket: {...ticket, labels: [...(ticket.labels ?? []), ...labels]}, skipped}
	}

	async function finishTicket(ticket: Ticket, built: Awaited<ReturnType<typeof build>>, context: ClientRequestContext) {
		assertClientRequestContext(context)
		await runWrites(built.ticket.assignees ?? [], user => {
			assertClientRequestContext(context)
			return addAssignee.mutateAsync({ticketId: ticket.id!, user: {...user, id: user.id!}})
		}, config.concurrent_writes)
		return addLabelsToTicket(
			{ticket: {...ticket, assignees: built.ticket.assignees}, parsedLabels: built.parsedLabels},
			context,
		)
	}

	async function createNewTicket(input: Partial<Ticket>) {
		const context = captureClientRequestContext()
		const built = await build(input, context)
		assertClientRequestContext(context)
		const created = await create.mutateAsync({...built.ticket, project_id: built.ticket.project_id!})
		const {ticket, skipped} = await finishTicket(created, built, context)
		reportSkippedLabels(skipped)
		return ticket
	}

	async function createNewTicketsBulk(entries: {title: string, project_id: number}[]) {
		const context = captureClientRequestContext()
		const built = await Promise.all(entries.map(entry => build(entry, context)))
		assertClientRequestContext(context)
		const result = await bulk.mutateAsync(built.map(item => item.ticket))
		await runWrites(built.map((item, index) => ({item, index})), async ({item, index}) => {
			const ticket = result.tickets[index]
			if (!ticket) return
			// `error` stays reserved for failed creates: the caller restores the typed title on it.
			try {
				result.tickets[index] = (await finishTicket(ticket, item, context)).ticket
			} catch {
				assertClientRequestContext(context)
			}
		}, config.concurrent_writes)
		return result
	}

	return {
		isLoading: computed(() => [create, bulk, addAssignee, addLabel].some(mutation => mutation.isPending.value)),
		createNewTicket,
		createNewTicketsBulk,
		findProjectId,
		ensureLabelsExist,
	}
}
