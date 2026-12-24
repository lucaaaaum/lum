import type { components } from '#lib/api/schema.js';
import { getLocale } from '#lib/paraglide/runtime.js';

export type AgentProfile = components['schemas']['AgentProfileDto'];
export type ProfileText = components['schemas']['ProfileTextDto'];
export type Credit = components['schemas']['CreditDto'];

/**
 * The text in the interface's language, else in English, else the first one:
 * a biography in another language still says more than none.
 */
export function textIn(texts: ProfileText[] | null | undefined, locale = getLocale()) {
	const language = locale.split('-')[0].toLowerCase();
	return (
		texts?.find((text) => text.language === language) ??
		texts?.find((text) => text.language === 'en') ??
		texts?.[0]
	);
}

/**
 * The years an agent lived, or a collective agent lasted, from their EDTF
 * dates, keeping the marks of uncertain (?) and approximate (~) years:
 * "1839–1908", "1564?–1616", "1950–".
 */
export function lifespanOf(agent: { begin_date?: string; end_date?: string }) {
	const begin = yearOf(agent.begin_date);
	const end = yearOf(agent.end_date);
	if (!begin && !end) {
		return '';
	}
	return `${begin}–${end}`;
}

function yearOf(date: string | undefined) {
	return date?.match(/^-?[\dX]{1,4}[?~%]?/)?.[0].replace('%', '?') ?? '';
}

const identifierPages: Record<string, { name: string; url: (value: string) => string }> = {
	wikidata: { name: 'Wikidata', url: (value) => `https://www.wikidata.org/wiki/${value}` },
	open_library: {
		name: 'Open Library',
		url: (value) => `https://openlibrary.org/authors/${value}`
	},
	viaf: { name: 'VIAF', url: (value) => `https://viaf.org/viaf/${value}` },
	isni: { name: 'ISNI', url: (value) => `https://isni.org/isni/${value}` }
};

/** The page of each of an agent's identifiers, in its authority. */
export function identifierLinks(
	identifiers: { scheme: string; value: string }[] | null | undefined
) {
	return (identifiers ?? []).flatMap(({ scheme, value }) => {
		const page = identifierPages[scheme];
		return page ? [{ name: page.name, href: page.url(encodeURIComponent(value)) }] : [];
	});
}

/**
 * The first sentences of a text's first paragraph that fit in limit
 * characters, for a preview.
 */
export function summaryOf(text: string, limit = 280) {
	text = text.trim().split(/\n+/)[0];
	if (text.length <= limit) {
		return text;
	}
	const cut = text.slice(0, limit);
	const end = Math.max(cut.lastIndexOf('. '), cut.lastIndexOf('! '), cut.lastIndexOf('? '));
	return end > 0 ? cut.slice(0, end + 1) : `${cut.trimEnd()}…`;
}

/**
 * The letters a portrait drawn without a picture shows: the first letters of
 * the first and last words of the name that start with a capital, so
 * "Machado de Assis" is "MA" and "Platão" is "P".
 */
export function initialsOf(name: string) {
	const words = name.split(/[\s,.]+/).filter((word) => /^\p{Lu}/u.test(word));
	const chosen = words.length > 1 ? [words[0], words[words.length - 1]] : words;
	return chosen.map((word) => [...word][0]).join('') || [...name.trim()][0] || '';
}
