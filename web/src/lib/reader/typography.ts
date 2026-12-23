import type { components } from '#lib/api/schema.js';

type Profile = components['schemas']['ProfileDto'];

/** The settings that decide how a book's text and page look, named as the API names them. */
const settings = [
	'font_size',
	'line_height',
	'typeface',
	'line_length',
	'letter_spacing',
	'word_spacing',
	'paragraph_spacing',
	'margin_inline',
	'margin_block',
	'text_align',
	'hyphenation',
	'palette',
	'text_color',
	'background_color'
] as const;

export type Typography = { [Name in (typeof settings)[number]]: Profile[Name]['value'] };
export type Typeface = Typography['typeface'];
export type Palette = Typography['palette'];

export function typographyOf(profile: Profile): Typography {
	return Object.fromEntries(
		settings.map((name) => [name, profile[name].value])
	) as unknown as Typography;
}

const families: Record<Typeface, string> = {
	serif: 'ui-serif, serif',
	sans_serif: 'ui-sans-serif, system-ui, sans-serif',
	literata: "'Literata', ui-serif, serif",
	atkinson_hyperlegible: "'Atkinson Hyperlegible', ui-sans-serif, sans-serif",
	open_dyslexic: "'OpenDyslexic', ui-sans-serif, sans-serif",
	publisher: 'ui-serif, serif'
};

/** The CSS font family of a typeface; for the publisher's, the one a book that chose none gets. */
export function fontFamilyOf(typeface: Typeface): string {
	return families[typeface];
}

/** The size of a book's text in rem, for a percentage of the default. */
export function textSizeOf(percent: number): number {
	return (1.125 * percent) / 100;
}

/** The space between two columns, and around the outer ones, half on each side. */
export function columnGapOf({ margin_inline }: Typography): string {
	return `${2 * margin_inline}px`;
}

/** The longest line of a column, in CSS. */
export function longestLineOf(typography: Typography): string {
	return lineOf(typography.line_length, typography);
}

/**
 * The least room a column needs, in CSS, its gap included: lines much shorter
 * than 40 characters disrupt reading, so there are fewer columns instead,
 * unless the reader asked for lines that short.
 */
export function narrowestColumnOf(typography: Typography): string {
	const characters = Math.min(40, typography.line_length);
	return `calc(${lineOf(characters, typography)} + ${columnGapOf(typography)})`;
}

// Space added between letters widens each character, so a line still holds as
// many as the reader chose.
function lineOf(characters: number, { letter_spacing }: Typography): string {
	return `(${characters} * (1ch + ${letter_spacing}em))`;
}

/** How many of the columns chosen fit a width, given the least room each needs. */
export function columnsThatFit(chosen: number, width: number, narrowest: number): number {
	return narrowest > 0 ? Math.min(chosen, Math.max(1, Math.floor(width / narrowest))) : 1;
}

/** The space between the pages of a fixed layout, and around them, in CSS pixels. */
export const pageGap = 16;

/** The share of its size a page shrinks to, at most, so another fits beside it. */
const smallestPage = 0.75;

/**
 * How many of the pages chosen fit side by side. A page's text shrinks with it,
 * so there are fewer pages instead of small ones; one the screen's height
 * already makes smaller than that shrinks no further.
 */
export function pagesThatFit(
	chosen: number,
	area: { width: number; height: number },
	page: { width: number; height: number }
): number {
	const least = Math.min(widthBeside(1, area, page), smallestPage * page.width);
	let count = chosen;
	while (count > 1 && widthBeside(count, area, page) < least) {
		count--;
	}
	return count;
}

function widthBeside(
	count: number,
	area: { width: number; height: number },
	page: { width: number; height: number }
): number {
	return Math.min(
		(area.width - (count + 1) * pageGap) / count,
		((area.height - 2 * pageGap) * page.width) / page.height
	);
}

export type Colors = { text: string; background: string };

export const palettes: Record<Exclude<Palette, 'custom'>, Colors> = {
	paper: { text: '#221e19', background: '#f8f2e6' },
	white: { text: '#000000', background: '#ffffff' },
	sepia: { text: '#3a2a1a', background: '#efdfbd' },
	night: { text: '#d8c8ae', background: '#1c1814' }
};

export function colorsOf({ palette, text_color, background_color }: Typography): Colors {
	return palette === 'custom'
		? { text: text_color, background: background_color }
		: palettes[palette];
}

/** The contrast between two colors, from 1 to 21, as WCAG 2.2 defines it. */
export function contrastOf({ text, background }: Colors): number {
	const [lighter, darker] = [luminanceOf(text), luminanceOf(background)].sort((a, b) => b - a);
	return (lighter + 0.05) / (darker + 0.05);
}

export function isDark(color: string): boolean {
	return luminanceOf(color) < 0.18;
}

function luminanceOf(color: string): number {
	const [red, green, blue] = [1, 3, 5].map((at) => {
		const channel = parseInt(color.slice(at, at + 2), 16) / 255;
		return channel <= 0.04045 ? channel / 12.92 : ((channel + 0.055) / 1.055) ** 2.4;
	});
	return 0.2126 * red + 0.7152 * green + 0.0722 * blue;
}
