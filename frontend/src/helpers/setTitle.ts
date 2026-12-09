export function setTitle(title : undefined | string) {
	document.title = (typeof title === 'undefined' || title === '')
		? 'FocusProject'
		: `${title} | FocusProject`
}
