import {getFullBaseUrl} from '@/helpers/getFullBaseUrl'
import type {TicketAddress} from '@/helpers/ticket'
import {parseTicketAddress} from '@/helpers/ticket'
import {useConfigStore} from '@/stores/config'

interface AppBase {
	origin: string
	pathname: string // with trailing slash
}

function getAcceptedBases(): AppBase[] {
	const bases: AppBase[] = [{
		origin: window.location.origin,
		pathname: getFullBaseUrl(),
	}]

	// Permalinks the app generates (comment links, mails) use the configured frontend url,
	// which can differ from the open origin.
	const {frontend_url} = useConfigStore()
	if (!frontend_url) {
		return bases
	}

	let base: URL
	try {
		base = new URL(frontend_url)
	} catch {
		return bases
	}

	if (base.protocol !== 'http:' && base.protocol !== 'https:') {
		return bases
	}

	bases.push({
		origin: base.origin,
		pathname: base.pathname.endsWith('/') ? base.pathname : base.pathname + '/',
	})

	return bases
}

// The ticket a `href` addresses when it is this app's ticket detail route (current
// origin or configured frontend url, base path aware), else null. Accepts the
// legacy numeric id (/tickets/123) and the canonical ticket code (/tickets/PROJ-97,
// including the retired two-segment /tickets/3/97 form).
export function parseTicketAddressFromUrl(href: string): TicketAddress | null {
	if (!href) {
		return null
	}

	let url: URL
	try {
		url = new URL(href, window.location.origin)
	} catch {
		return null
	}

	for (const base of getAcceptedBases()) {
		if (url.origin !== base.origin) {
			continue
		}

		const prefix = base.pathname + 'tickets/'
		if (!url.pathname.startsWith(prefix)) {
			continue
		}

		// The retired two-segment form (/tickets/3/97) reads as the equivalent
		// ticket code; malformed two-segment paths ("by/upcoming") still fail
		// the code syntax below.
		const address = parseTicketAddress(url.pathname.slice(prefix.length).replaceAll('/', '-'))
		if (address) {
			return address
		}
	}

	return null
}
