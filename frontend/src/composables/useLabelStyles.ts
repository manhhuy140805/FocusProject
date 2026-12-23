import type {Label} from '@/client/generated'

export function getLabelColor(label: Label): string {
	const color = label.hex_color ?? ''
	if (color === '' || color.startsWith('#') || color.startsWith('var(')) {
		return color
	}

	return `#${color}`
}

export function useLabelStyles() {
	function getLabelStyles(label: Label) {
		const color = getLabelColor(label)
		return {
			'background': color || 'var(--grey-200)',
			'color': '#fff',
		}
	}

	return {
		getLabelStyles,
	}
}
