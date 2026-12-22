export const fontFamily = 'ui-serif, serif';

/** The size of a book's text in rem, for a percentage of the default. */
export function textSizeOf(percent: number): number {
	return (1.125 * percent) / 100;
}
