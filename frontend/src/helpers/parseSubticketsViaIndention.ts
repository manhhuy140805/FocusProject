import {getProjectFromPrefix, PrefixMode} from '@/modules/quickAddMagic'

export interface TicketWithParent {
	title: string,
	parent: string | null,
	project: string | null,
}

function cleanupTitle(title: string) {
	return title.replace(/^((\* |\+ |- )(\[ \] )?)/g, '')
}

// Indention can be spaces or tabs (lists pasted from outliners and editors often use tabs)
const spaceRegex = /^[ \t]*/

/**
 * @param ticketTitles should be multiple lines of ticket tiles with indention to declare their parent/subticket
 * relation between each other.
 */
export function parseSubticketsViaIndention(ticketTitles: string, prefixMode: PrefixMode): TicketWithParent[] {
	let titles = ticketTitles
		.split(/[\r\n]+/)
		.filter(t => t.replace(/\s/g, '').length > 0) // Remove titles which are empty or only contain spaces / tabs

	if (titles.length == 0) {
		return []
	}

	const spaceOnFirstLine = /^(\t| )+/
	const spaces = spaceOnFirstLine.exec(titles[0])
	if (spaces !== null) {
		let spacesToCut = spaces[0].length
		titles = titles.map(title => {
			const spacesOnThisLine = spaceOnFirstLine.exec(title)
			if (spacesOnThisLine === null) {
				// This means the current ticket title does not start with indention, but the very first one did
				// To prevent cutting actual ticket data we now need to update the number of spaces to cut
				spacesToCut = 0
			}
			if (spacesOnThisLine !== null && spacesOnThisLine[0].length < spacesToCut) {
				spacesToCut = spacesOnThisLine[0].length
			}
			return title.substring(spacesToCut)
		})
	}

	return titles.map((title, index) => {
		const ticket: TicketWithParent = {
			title: cleanupTitle(title),
			parent: null,
			project: null,
		}

		ticket.project = getProjectFromPrefix(ticket.title, prefixMode)

		if (index === 0) {
			return ticket
		}

		const matched = spaceRegex.exec(ticket.title)
		const matchedSpaces = matched ? matched[0].length : 0

		if (matchedSpaces > 0) {
			// Go up the tree to find the first ticket with less indention than the current one
			let pi = 1
			let parentSpaces: number
			do {
				ticket.parent = cleanupTitle(titles[index - pi])
				pi++
				const parentMatched = spaceRegex.exec(ticket.parent)
				parentSpaces = parentMatched ? parentMatched[0].length : 0
			} while (parentSpaces >= matchedSpaces)
			ticket.title = cleanupTitle(ticket.title.replace(spaceRegex, ''))
			ticket.parent = ticket.parent.replace(spaceRegex, '')
			if (ticket.project === null) {
				// This allows to specify a project once for the parent ticket and inherit it to all subtickets
				ticket.project = getProjectFromPrefix(ticket.parent, prefixMode)
			}
		}

		return ticket
	})
}
