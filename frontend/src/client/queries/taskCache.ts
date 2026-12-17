import {hashKey, type QueryClient, type QueryKey} from '@tanstack/vue-query'
import type {ProjectView, Task} from '@/client/generated'
import {getDefaultBucketId, mapTasksDeep, mergeTask, removeTask} from '@/helpers/task'
import {
	normalizeTask,
	taskKeys,
	type PaginatedTaskResponse,
	type TaskFilterParams,
	type TaskResponse,
} from './tasks'
import {kanbanKeys, type BoardData} from './kanban'
import {totalPagesFor} from './pagination'
import {getCachedProject} from './projects'

// Applies `update` to every cached copy of task `id` (detail, lists, boards, nested relations),
// so a mutation response patches all mounted views without refetching them.
export function mapTaskEverywhere(
	client: QueryClient,
	id: number,
	update: (task: TaskResponse) => TaskResponse,
) {
	const map = (tasks: readonly TaskResponse[]) =>
		mapTasksDeep(tasks, id, task => update(normalizeTask(task))).map(normalizeTask)
	const holds = (tasks: readonly TaskResponse[]) => containsTask(tasks, id)
	client.setQueriesData<TaskResponse[]>({queryKey: taskKeys.allLists}, current =>
		current && holds(current) ? map(current) : undefined,
	)
	client.setQueriesData<TaskResponse>({queryKey: taskKeys.details}, current =>
		current && holds([current]) ? map([current])[0] : undefined,
	)
	client.setQueriesData<PaginatedTaskResponse>({queryKey: taskKeys.lists}, current => {
		if (!current) return undefined
		const pages = listPagesOf(current)
		if (!pages.some(page => holds(page.items))) return undefined
		const nextPages = pages.map(page => holds(page.items) ? {...page, items: map(page.items)} : page)
		return isInfiniteListData(current) ? {...current, pages: nextPages} : nextPages[0]
	})
	client.setQueriesData<BoardData>({queryKey: kanbanKeys.all}, current => {
		if (!current) return undefined
		const buckets = current.buckets.map(bucket =>
			holds(bucket.tasks) ? {...bucket, tasks: map(bucket.tasks)} : bucket,
		)
		return buckets.some((bucket, index) => bucket !== current.buckets[index])
			? {...current, buckets}
			: undefined
	})
}

// Resolves a /tasks/:project/:index address from the caches alone. Used as a
// fallback when the API cannot resolve the address — notably for tasks in
// trashed projects, whose read endpoints 404 but whose cached copies (from the
// kanban board the user navigated from) still carry the id. `projectKey` may be
// a numeric project id or a project identifier.
export function findCachedTaskIdByKey(client: QueryClient, projectKey: string, index: number): number | undefined {
	const wantedIndex = Number(index)
	if (!Number.isFinite(wantedIndex)) return undefined
	const numericKey = Number(projectKey)
	const keyIsId = projectKey !== '' && Number.isFinite(numericKey) && numericKey > 0

	const matches = (task: Task): boolean => {
		if ((task.index ?? 0) !== wantedIndex) return false
		if (keyIsId) return task.project_id === numericKey
		const project = getCachedProject(task.project_id ?? 0, client)
		return (project?.identifier ?? '') === projectKey
	}

	// The detail cache is the most precise source: a task just opened by its
	// legacy numeric id sits here even when no list or board holds it.
	for (const [, task] of client.getQueriesData<TaskResponse>({queryKey: taskKeys.details})) {
		if (task && matches(task)) return task.id
	}

	const scan = (tasks: readonly TaskResponse[] | undefined): number | undefined => {
		for (const task of tasks ?? []) {
			if (matches(task)) return task.id
		}
		return undefined
	}

	for (const [, data] of client.getQueriesData<TaskResponse[]>({queryKey: taskKeys.allLists})) {
		const id = scan(data)
		if (id !== undefined) return id
	}
	for (const [, data] of client.getQueriesData<PaginatedTaskResponse>({queryKey: taskKeys.lists})) {
		for (const page of data ? listPagesOf(data) : []) {
			const id = scan(page.items)
			if (id !== undefined) return id
		}
	}
	for (const [, data] of client.getQueriesData<BoardData>({queryKey: kanbanKeys.all})) {
		for (const bucket of data?.buckets ?? []) {
			const id = scan(bucket.tasks)
			if (id !== undefined) return id
		}
	}
	return undefined
}

// The lazy-loading variant stacks every fetched page under `pages`; the
// plain variant is a single page. Cache rewrites must handle both shapes.
type InfiniteListData = {pages: PaginatedTaskResponse[]}

function isInfiniteListData(list: unknown): list is InfiniteListData {
	return typeof list === 'object' && list !== null && Array.isArray((list as {pages?: unknown}).pages)
}

function listPagesOf(list: PaginatedTaskResponse | InfiniteListData): PaginatedTaskResponse[] {
	return isInfiniteListData(list) ? list.pages : [list]
}

// undefined: task absent, entry stays untouched
type TaskRemoval = (tasks: readonly TaskResponse[], id: number) => TaskResponse[] | undefined

// Relations cross projects, so a move only drops top-level membership.
const dropMembership: TaskRemoval = (tasks, id) => tasks.some(task => task.id === id)
	? tasks.filter(task => task.id !== id)
	: undefined

const dropEverywhere: TaskRemoval = (tasks, id) => containsTask(tasks, id)
	? removeTask(tasks, id).map(normalizeTask)
	: undefined

// Favorites and saved filters span projects.
const isRealProject = (project: number | null | undefined): project is number =>
	typeof project === 'number' && project > 0

function containsTask(tasks: readonly Task[], id: number): boolean {
	return tasks.some(task => task.id === id
		|| Object.values(task.related_tasks ?? {}).some(children => containsTask(children ?? [], id)))
}

export function taskQueryKeys(client: QueryClient, id: number): QueryKey[] {
	return [
		...client.getQueriesData<TaskResponse>({queryKey: taskKeys.details})
			.filter(([, task]) => task && containsTask([task], id)),
		...client.getQueriesData<TaskResponse[]>({queryKey: taskKeys.allLists})
			.filter(([, tasks]) => tasks && containsTask(tasks, id)),
		...client.getQueriesData<PaginatedTaskResponse>({queryKey: taskKeys.lists})
			.filter(([, list]) => list && listPagesOf(list).some(page => containsTask(page.items, id))),
		...client.getQueriesData<BoardData>({queryKey: kanbanKeys.all})
			.filter(([, board]) => board?.buckets.some(bucket => containsTask(bucket.tasks, id))),
	].map(([key]) => key)
}

type CollectionRemoval = {kind: 'move', project: number} | {kind: 'delete'}

function removeTaskFromCollections(client: QueryClient, id: number, removal: CollectionRemoval) {
	const movedTo = removal.kind === 'move' ? removal.project : undefined
	const remove: TaskRemoval = movedTo === undefined ? dropEverywhere : dropMembership
	const inScope = (project: number | null | undefined) =>
		movedTo === undefined || (isRealProject(project) && project !== movedTo)
	for (const [key, tasks] of client.getQueriesData<TaskResponse[]>({queryKey: taskKeys.allLists})) {
		if (!tasks || !inScope(taskKeys.projectOf(key))) continue
		const items = remove(tasks, id)
		if (items) client.setQueryData(key, items)
	}
	// Every cached page of a scope shares total and total_pages, not only the page holding the task.
	const removedPerScope = new Map<string, number>()
	const scopeOf = (key: QueryKey) => hashKey(key.slice(0, -1))
	for (const [key, list] of client.getQueriesData<PaginatedTaskResponse>({queryKey: taskKeys.lists})) {
		if (!list || !inScope(taskKeys.projectOf(key))) continue
		const pages = listPagesOf(list)
		let removedInList = 0
		const nextPages = pages.map(page => {
			if (!page.items) return page
			const items = remove(page.items, id)
			if (!items) return page
			removedInList += page.items.length - items.length
			return {...page, items}
		})
		if (removedInList === 0) continue
		removedPerScope.set(scopeOf(key), removedInList)
		client.setQueryData(key, isInfiniteListData(list) ? {...list, pages: nextPages} : nextPages[0])
	}
	for (const [key, list] of client.getQueriesData<PaginatedTaskResponse>({queryKey: taskKeys.lists})) {
		const removed = removedPerScope.get(scopeOf(key))
		if (!list || !removed) continue
		const pages = listPagesOf(list).map(page => {
			const total = Math.max(0, page.total - removed)
			return {...page, total, total_pages: totalPagesFor(page, total)}
		})
		client.setQueryData(key, isInfiniteListData(list) ? {...list, pages} : pages[0])
	}
	for (const [key, board] of client.getQueriesData<BoardData>({queryKey: kanbanKeys.all})) {
		if (!board || !inScope(kanbanKeys.projectOf(key))) continue
		const next = removeFromBoard(board, id, remove)
		if (next) client.setQueryData(key, next)
	}
}

function removeFromBoard(board: BoardData, id: number, remove: TaskRemoval): BoardData | undefined {
	const buckets = board.buckets.map(bucket => {
		const tasks = remove(bucket.tasks, id)
		if (!tasks) return bucket
		return {...bucket, tasks, count: Math.max(0, bucket.count - (bucket.tasks.length - tasks.length))}
	})
	return buckets.some((bucket, index) => bucket !== board.buckets[index]) ? {...board, buckets} : undefined
}

// A move keeps pseudo-project boards (membership is server-decided), so the drag source drops its own card.
export function removeTaskFromBoard(client: QueryClient, key: QueryKey, id: number) {
	client.setQueryData<BoardData>(key, board => board && removeFromBoard(board, id, dropMembership))
}

export function replaceTaskEverywhere(client: QueryClient, updated: Task) {
	if (updated.id === undefined) return
	if (updated.project_id) {
		removeTaskFromCollections(client, updated.id, {kind: 'move', project: updated.project_id})
	}
	mapTaskEverywhere(client, updated.id, current => normalizeTask(mergeTask(current, updated)))
}

export function removeTaskEverywhere(client: QueryClient, id: number) {
	removeTaskFromCollections(client, id, {kind: 'delete'})
	client.removeQueries({queryKey: [...taskKeys.details, id]})
	client.setQueriesData<TaskResponse>({queryKey: taskKeys.details}, current =>
		current ? removeTask([current], id).map(normalizeTask)[0] : current,
	)
}

// Mirror the server's placements for tasks without a stored position: created
// tasks go below the view's highest one, restored tasks above the lowest one so
// they show up on the first fetched page.
function positionBelowBoard(board: BoardData, task: TaskResponse): number {
	const highest = Math.max(...board.buckets.flatMap(bucket => bucket.tasks.map(item => item.position)))
	return Number.isFinite(highest) && highest > 0 ? highest * 2 : task.index * 2 ** 16
}

function positionAboveBoard(board: BoardData, task: TaskResponse): number {
	const lowest = Math.min(...board.buckets.flatMap(bucket => bucket.tasks.map(item => item.position)))
	return Number.isFinite(lowest) && lowest > 0 ? lowest / 2 : task.index * 2 ** 16
}

// Filter buckets are server-decided and a filtered or searched board may not match the task.
function canPatchBoard(view: ProjectView | undefined, params: TaskFilterParams | undefined): view is ProjectView {
	return view !== undefined
		&& view.bucket_configuration_mode !== 'filter'
		&& !params?.filter
		&& !params?.q
}

// Like the server, a done task goes to the done bucket even when another bucket was requested.
function targetBucketId(view: ProjectView, board: BoardData, task: TaskResponse): number | undefined {
	if (task.done && view.done_bucket_id) return view.done_bucket_id
	// The response only echoes the requested bucket, which belongs to the one view it was requested for.
	if (board.buckets.some(bucket => bucket.id === task.bucket_id)) return task.bucket_id
	return getDefaultBucketId(view, board.buckets)
}

export function insertTaskIntoBoards(client: QueryClient, created: Task, {placeAtTop = false} = {}) {
	const task = normalizeTask(created)
	const unpatchable: QueryKey[] = []
	for (const [key, board] of client.getQueriesData<BoardData>({queryKey: kanbanKeys.all})) {
		const project = kanbanKeys.projectOf(key)
		const viewId = kanbanKeys.viewOf(key)
		if (!board || project === undefined || project !== task.project_id || viewId === undefined) continue
		const view = getCachedProject(project, client)?.views?.find(item => item.id === viewId)
		if (!canPatchBoard(view, kanbanKeys.paramsOf(key))) {
			unpatchable.push(key)
			continue
		}
		const target = targetBucketId(view, board, task)
		if (target === undefined) continue
		// A card left over from another tab would otherwise show twice.
		const deduped = removeFromBoard(board, task.id, dropMembership) ?? board
		const fallback = placeAtTop ? positionAboveBoard(deduped, task) : positionBelowBoard(deduped, task)
		const position = task.positions?.find(item => item.project_view_id === viewId)?.position
			?? (task.position || fallback)
		client.setQueryData(key, {
			...deduped,
			buckets: deduped.buckets.map(bucket => {
				if (bucket.id !== target) return bucket
				// The server appends new tasks at the bottom, so slot the card in at its
				// position instead of prepending it.
				const cards = [...bucket.tasks]
				const at = cards.findIndex(item => (item.position ?? 0) > position)
				const inserted = {...task, bucket_id: target, position}
				const tasks = at === -1 ? [...cards, inserted] : [...cards.slice(0, at), inserted, ...cards.slice(at)]
				return {...bucket, count: bucket.count + 1, tasks}
			}),
		})
	}
	for (const queryKey of unpatchable) {
		void client.invalidateQueries({
			queryKey,
			exact: true,
			refetchType: 'active',
		})
	}
}

export async function invalidateTaskMembership(
	client: QueryClient,
	id?: number,
	refetchType: 'none' | 'active' = 'none',
) {
	await Promise.all([
		client.invalidateQueries({queryKey: taskKeys.lists, refetchType}),
		client.invalidateQueries({queryKey: taskKeys.allLists, refetchType}),
		// Refetching a board returns only the first page per bucket, so mutations patch it instead of refetching.
		client.invalidateQueries({queryKey: kanbanKeys.all, refetchType: 'none'}),
		...(id === undefined ? [] : [client.invalidateQueries({queryKey: [...taskKeys.details, id], refetchType})]),
	])
}
