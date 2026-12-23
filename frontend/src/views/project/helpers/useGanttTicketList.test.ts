import {describe, it, expectTypeOf} from 'vitest'
import {useGanttTicketList, type UseGanttTicketListReturn} from './useGanttTicketList'
import type {Filters} from '@/composables/useRouteFilters'

interface TestFilters extends Filters {
	projectId: number
}

describe('useGanttTicketList return type', () => {
	it('should match interface', () => {
		type Result = ReturnType<typeof useGanttTicketList<TestFilters>>
		expectTypeOf<Result>().toEqualTypeOf<UseGanttTicketListReturn>()
	})
})
