import {describe, expect, it} from 'vitest'
import {parseSubticketsViaIndention} from '@/helpers/parseSubticketsViaIndention'
import {PrefixMode} from '@/modules/quickAddMagic'

describe('Parse Subtickets via Relation', () => {
	it('Should not return a parent for a single ticket', () => {
		const tickets = parseSubticketsViaIndention('single ticket', PrefixMode.Default)
		
		expect(tickets).to.have.length(1)
		expect(tickets[0].parent).toBeNull()
	})
	it('Should not return a parent for multiple tickets without indention', () => {
		const tickets = parseSubticketsViaIndention(`ticket one
ticket two`, PrefixMode.Default)

		expect(tickets).to.have.length(2)
		expect(tickets[0].parent).toBeNull()
		expect(tickets[1].parent).toBeNull()
	})
	it('Should return a parent for two tickets with indention', () => {
		const tickets = parseSubticketsViaIndention(`parent ticket
  sub ticket`, PrefixMode.Default)

		expect(tickets).to.have.length(2)
		expect(tickets[0].parent).toBeNull()
		expect(tickets[0].title).to.eq('parent ticket')
		expect(tickets[1].parent).to.eq('parent ticket')
		expect(tickets[1].title).to.eq('sub ticket')
	})
	it('Should return a parent for tickets indented with tabs', () => {
		const tickets = parseSubticketsViaIndention('parent ticket\n\tsub ticket\n\t\tsub sub ticket\n\tsub ticket two', PrefixMode.Default)

		expect(tickets).to.have.length(4)
		expect(tickets[0].parent).toBeNull()
		expect(tickets[0].title).to.eq('parent ticket')
		expect(tickets[1].title).to.eq('sub ticket')
		expect(tickets[1].parent).to.eq('parent ticket')
		expect(tickets[2].title).to.eq('sub sub ticket')
		expect(tickets[2].parent).to.eq('sub ticket')
		expect(tickets[3].title).to.eq('sub ticket two')
		expect(tickets[3].parent).to.eq('parent ticket')
	})
	it('Should return a parent for tab-indented tickets with list markers', () => {
		const tickets = parseSubticketsViaIndention('- parent ticket\n\t- [ ] sub ticket', PrefixMode.Default)

		expect(tickets).to.have.length(2)
		expect(tickets[0].title).to.eq('parent ticket')
		expect(tickets[1].title).to.eq('sub ticket')
		expect(tickets[1].parent).to.eq('parent ticket')
	})
	it('Should return a parent for multiple subtickets', () => {
		const tickets = parseSubticketsViaIndention(`parent ticket
  sub ticket one
  sub ticket two`, PrefixMode.Default)

		expect(tickets).to.have.length(3)
		expect(tickets[0].parent).toBeNull()
		expect(tickets[0].title).to.eq('parent ticket')
		expect(tickets[1].title).to.eq('sub ticket one')
		expect(tickets[1].parent).to.eq('parent ticket')
		expect(tickets[2].title).to.eq('sub ticket two')
		expect(tickets[2].parent).to.eq('parent ticket')
	})
	it('Should work with multiple indention levels', () => {
		const tickets = parseSubticketsViaIndention(`parent ticket
  sub ticket
    sub sub ticket`, PrefixMode.Default)

		expect(tickets).to.have.length(3)
		expect(tickets[0].parent).toBeNull()
		expect(tickets[0].title).to.eq('parent ticket')
		expect(tickets[1].title).to.eq('sub ticket')
		expect(tickets[1].parent).to.eq('parent ticket')
		expect(tickets[2].title).to.eq('sub sub ticket')
		expect(tickets[2].parent).to.eq('sub ticket')
	})
	it('Should work with multiple indention levels and multiple tickets', () => {
		const tickets = parseSubticketsViaIndention(`parent ticket
  sub ticket
    sub sub ticket one
    sub sub ticket two`, PrefixMode.Default)

		expect(tickets).to.have.length(4)
		expect(tickets[0].parent).toBeNull()
		expect(tickets[0].title).to.eq('parent ticket')
		expect(tickets[1].title).to.eq('sub ticket')
		expect(tickets[1].parent).to.eq('parent ticket')
		expect(tickets[2].title).to.eq('sub sub ticket one')
		expect(tickets[2].parent).to.eq('sub ticket')
		expect(tickets[3].title).to.eq('sub sub ticket two')
		expect(tickets[3].parent).to.eq('sub ticket')
	})
	it('Should work with multiple indention levels and multiple tickets', () => {
		const tickets = parseSubticketsViaIndention(`parent ticket
  sub ticket
    sub sub ticket one
      sub sub sub ticket
    sub sub ticket two`, PrefixMode.Default)

		expect(tickets).to.have.length(5)
		expect(tickets[0].parent).toBeNull()
		expect(tickets[0].title).to.eq('parent ticket')
		expect(tickets[1].title).to.eq('sub ticket')
		expect(tickets[1].parent).to.eq('parent ticket')
		expect(tickets[2].title).to.eq('sub sub ticket one')
		expect(tickets[2].parent).to.eq('sub ticket')
		expect(tickets[3].title).to.eq('sub sub sub ticket')
		expect(tickets[3].parent).to.eq('sub sub ticket one')
		expect(tickets[4].title).to.eq('sub sub ticket two')
		expect(tickets[4].parent).to.eq('sub ticket')
	})
	it('Should return a parent for multiple subtickets with special stuff', () => {
		const tickets = parseSubticketsViaIndention(`* parent ticket
  * sub ticket one
  sub ticket two`, PrefixMode.Default)

		expect(tickets).to.have.length(3)
		expect(tickets[0].parent).toBeNull()
		expect(tickets[0].title).to.eq('parent ticket')
		expect(tickets[1].title).to.eq('sub ticket one')
		expect(tickets[1].parent).to.eq('parent ticket')
		expect(tickets[2].title).to.eq('sub ticket two')
		expect(tickets[2].parent).to.eq('parent ticket')
	})
	it('Should not break when the first line is indented', () => {
		const tickets = parseSubticketsViaIndention('  single ticket', PrefixMode.Default)

		expect(tickets).to.have.length(1)
		expect(tickets[0].parent).toBeNull()
	})
	it('Should add the list of the parent ticket as list for all sub tickets', () => {
		const tickets = parseSubticketsViaIndention(
`parent ticket +list
  sub ticket 1
  sub ticket 2`, PrefixMode.Default)
		
		expect(tickets).to.have.length(3)
		expect(tickets[0].project).to.eq('list')
		expect(tickets[1].project).to.eq('list')
		expect(tickets[2].project).to.eq('list')
	})
	it('Should clean the indention if there is indention on the first line', () => {
		const tickets = parseSubticketsViaIndention(
`  parent ticket
  sub ticket one
    sub ticket two`, PrefixMode.Default)

		expect(tickets).to.have.length(3)
		expect(tickets[0].parent).toBeNull()
		expect(tickets[0].title).to.eq('parent ticket')
		expect(tickets[1].title).to.eq('sub ticket one')
		expect(tickets[1].parent).toBeNull()
		expect(tickets[2].title).to.eq('sub ticket two')
		expect(tickets[2].parent).to.eq('sub ticket one')
	})
	it('Should clean the indention if there is indention on the first line but not for subsequent tickets', () => {
		const tickets = parseSubticketsViaIndention(
			`  parent ticket
  sub ticket one
first level ticket one
  sub ticket two`, PrefixMode.Default)

		expect(tickets).to.have.length(4)
		expect(tickets[0].parent).toBeNull()
		expect(tickets[0].title).to.eq('parent ticket')
		expect(tickets[1].title).to.eq('sub ticket one')
		expect(tickets[1].parent).toBeNull()
		expect(tickets[2].title).to.eq('first level ticket one')
		expect(tickets[2].parent).toBeNull()
		expect(tickets[3].title).to.eq('sub ticket two')
		expect(tickets[3].parent).to.eq('first level ticket one')
	})
	it('Should clean the indention if there is indention on the first line for subsequent tickets with less indention', () => {
		const tickets = parseSubticketsViaIndention(
			`  parent ticket
  sub ticket one
 first level ticket one
   sub ticket two`, PrefixMode.Default)

		expect(tickets).to.have.length(4)
		expect(tickets[0].parent).toBeNull()
		expect(tickets[0].title).to.eq('parent ticket')
		expect(tickets[1].title).to.eq('sub ticket one')
		expect(tickets[1].parent).toBeNull()
		expect(tickets[2].title).to.eq('first level ticket one')
		expect(tickets[2].parent).toBeNull()
		expect(tickets[3].title).to.eq('sub ticket two')
		expect(tickets[3].parent).to.eq('first level ticket one')
	})
})
