import {describe, it, expect, beforeEach} from 'vitest'
import {createPinia, setActivePinia} from 'pinia'
import {ref} from 'vue'
import {Editor} from '@tiptap/core'
import {Fragment, Slice} from '@tiptap/pm/model'
import {createEditorExtensions, type EditorExtensionDeps} from './editorExtensions'

const TICKET_URL = 'http://localhost:3000/tickets/123'

// Inert deps so the editor runs TipTap.vue's real extension set, whose markdown
// paste handler and Link mark both compete with TicketLink for pastes.
const stubDeps: EditorExtensionDeps = {
	t: key => key,
	isEditing: ref(true),
	isEditEnabled: () => true,
	placeholder: '',
	contentHasChanged: ref(false),
	bubbleSave: () => {},
	getEditor: () => undefined,
	uploadCallback: undefined,
	uploadAndInsertFiles: () => {},
}

// pasteText() leaves clipboardData empty, which the markdown paste handler bails
// on — go through the plugin chain the way ProseMirror does instead.
function paste(editor: Editor, text: string) {
	const event = {clipboardData: {getData: () => text, items: []}} as unknown as ClipboardEvent
	const slice = new Slice(Fragment.from(editor.schema.text(text)), 0, 0)
	editor.view.someProp('handlePaste', handler => handler(editor.view, event, slice))
}

beforeEach(() => {
	setActivePinia(createPinia())
})

describe('TicketLink extension', () => {
	const createEditor = (content: string = '') => {
		return new Editor({
			extensions: createEditorExtensions(stubDeps),
			content,
		})
	}

	const findTicketLinks = (editor: Editor) => {
		const found: {href: string}[] = []
		editor.state.doc.descendants(node => {
			if (node.type.name === 'ticketLink') {
				found.push({href: node.attrs.href})
			}
		})
		return found
	}

	it('upgrades a same-origin ticket url anchor whose text equals its href', () => {
		const editor = createEditor(`<p><a href="${TICKET_URL}">${TICKET_URL}</a></p>`)

		expect(findTicketLinks(editor)).toEqual([{href: TICKET_URL}])

		editor.destroy()
	})

	it('serializes back to the same plain anchor', () => {
		const html = `<p><a href="${TICKET_URL}">${TICKET_URL}</a></p>`
		const editor = createEditor(html)

		expect(editor.getHTML()).toBe(html)

		editor.destroy()
	})

	it('preserves target and rel attributes through the round-trip', () => {
		const html = `<p><a target="_blank" rel="noopener noreferrer nofollow" href="${TICKET_URL}">${TICKET_URL}</a></p>`
		const editor = createEditor(html)

		expect(findTicketLinks(editor)).toHaveLength(1)
		expect(editor.getHTML()).toBe(html)

		editor.destroy()
	})

	it('leaves a ticket url anchor with custom text as a plain link', () => {
		const html = `<p><a target="_blank" rel="noopener noreferrer nofollow" href="${TICKET_URL}">see this ticket</a></p>`
		const editor = createEditor(html)

		expect(findTicketLinks(editor)).toHaveLength(0)
		expect(editor.getHTML()).toBe(html)

		editor.destroy()
	})

	it('leaves a non-ticket anchor as a plain link', () => {
		const html = '<p><a target="_blank" rel="noopener noreferrer nofollow" href="https://example.com/">https://example.com/</a></p>'
		const editor = createEditor(html)

		expect(findTicketLinks(editor)).toHaveLength(0)
		expect(editor.getHTML()).toBe(html)

		editor.destroy()
	})

	it('leaves an other-origin ticket url as a plain link', () => {
		const html = '<p><a target="_blank" rel="noopener noreferrer nofollow" href="https://other.example.com/tickets/123">https://other.example.com/tickets/123</a></p>'
		const editor = createEditor(html)

		expect(findTicketLinks(editor)).toHaveLength(0)
		expect(editor.getHTML()).toBe(html)

		editor.destroy()
	})

	it('leaves a ticket url anchor containing child markup as a plain link', () => {
		const html = `<p><a target="_blank" rel="noopener noreferrer nofollow" href="${TICKET_URL}"><u>${TICKET_URL}</u></a></p>`
		const editor = createEditor(html)

		expect(findTicketLinks(editor)).toHaveLength(0)
		expect(editor.getHTML()).toBe(html)

		editor.destroy()
	})

	it('leaves a ticket url anchor with extra attributes as a plain link', () => {
		const html = `<p><a target="_blank" rel="noopener noreferrer nofollow" href="${TICKET_URL}" title="x">${TICKET_URL}</a></p>`
		const editor = createEditor(html)

		expect(findTicketLinks(editor)).toHaveLength(0)
		expect(editor.getHTML()).toBe(html)

		editor.destroy()
	})

	it('creates one node per link, even for the same ticket', () => {
		const editor = createEditor(
			`<p><a href="${TICKET_URL}">${TICKET_URL}</a> and <a href="${TICKET_URL}">${TICKET_URL}</a></p>`,
		)

		expect(findTicketLinks(editor)).toHaveLength(2)

		editor.destroy()
	})
})

describe('TicketLink paste handling', () => {
	const createEditor = (content: string = '<p></p>') => {
		return new Editor({
			extensions: createEditorExtensions(stubDeps),
			content,
		})
	}

	const countTicketLinks = (editor: Editor) => {
		let count = 0
		editor.state.doc.descendants(node => {
			if (node.type.name === 'ticketLink') {
				count++
			}
		})
		return count
	}

	it('inserts a ticketLink node when pasting a bare ticket url', () => {
		const editor = createEditor()
		editor.commands.focus('end')

		editor.view.pasteText(TICKET_URL)

		expect(countTicketLinks(editor)).toBe(1)
		expect(editor.getHTML()).toBe(`<p><a target="_blank" rel="noopener noreferrer nofollow" href="${TICKET_URL}">${TICKET_URL}</a></p>`)

		editor.destroy()
	})

	it('does not pill-ify a ticket url pasted as part of a longer text', () => {
		const editor = createEditor()
		editor.commands.focus('end')

		editor.view.pasteText(`see ${TICKET_URL} please`)

		expect(countTicketLinks(editor)).toBe(0)
		expect(editor.getText()).toBe(`see ${TICKET_URL} please`)

		editor.destroy()
	})

	it('leaves pastes inside code blocks alone', () => {
		const editor = createEditor('<pre><code></code></pre>')
		editor.commands.focus('end')

		editor.view.pasteText(TICKET_URL)

		expect(countTicketLinks(editor)).toBe(0)
		expect(editor.getHTML()).toBe(`<pre><code>${TICKET_URL}</code></pre><p></p>`)

		editor.destroy()
	})

	it('does not pill-ify when text is selected (link mark applies instead)', () => {
		const editor = createEditor('<p>hello</p>')
		editor.commands.setTextSelection({from: 1, to: 6})

		editor.view.pasteText(TICKET_URL)

		expect(countTicketLinks(editor)).toBe(0)
		expect(editor.getHTML()).toBe(`<p><a target="_blank" rel="noopener noreferrer nofollow" href="${TICKET_URL}">hello</a></p>`)
		expect(editor.getText()).toBe('hello')

		editor.destroy()
	})

	it('pill-ifies a ticket url containing markdown syntax characters', () => {
		const editor = createEditor()
		editor.commands.focus('end')
		const url = `${TICKET_URL}#comment-1`

		paste(editor, url)

		expect(countTicketLinks(editor)).toBe(1)
		expect(editor.getHTML()).toBe(`<p><a target="_blank" rel="noopener noreferrer nofollow" href="${url}">${url}</a></p>`)

		editor.destroy()
	})

	it('ignores non-ticket urls', () => {
		const editor = createEditor()
		editor.commands.focus('end')

		editor.view.pasteText('https://example.com/')

		expect(countTicketLinks(editor)).toBe(0)

		editor.destroy()
	})
})
