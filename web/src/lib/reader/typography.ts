export const fontFamily = 'ui-serif, serif';

/** The space between two columns, and around the outer ones, half on each side. */
export const columnGap = '3rem';

/** The longest line of a column, in CSS. */
export const lineLength = '60ch';

/**
 * The least room a column needs, in CSS, its gap included: lines much shorter
 * than 40 characters disrupt reading, so there are fewer columns instead.
 */
export const narrowestColumn = `calc(40ch + ${columnGap})`;

/** How many of the columns chosen fit a width, given the least room each needs. */
export function columnsThatFit(chosen: number, width: number, narrowest: number): number {
	return narrowest > 0 ? Math.min(chosen, Math.max(1, Math.floor(width / narrowest))) : 1;
}

/** The size of a book's text in rem, for a percentage of the default. */
export function textSizeOf(percent: number): number {
	return (1.125 * percent) / 100;
}
