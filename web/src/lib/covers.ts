/**
 * The book cloths a cover drawn by lum is bound in, deep enough that light
 * lettering reads on each of them, in light and dark alike (DESIGN.md R42).
 */
export const cloths = [
	'#7a2e2a',
	'#2f4a3a',
	'#8a5f1f',
	'#2c3e5c',
	'#5b3a5e',
	'#84462a',
	'#3d5560',
	'#56561f'
] as const;

/** The cloth of a document's drawn cover, always the same for the same document. */
export function clothOf(key: string): (typeof cloths)[number] {
	let hash = 0;
	for (const character of key) {
		hash = (hash * 31 + character.codePointAt(0)!) >>> 0;
	}
	return cloths[hash % cloths.length];
}
