import { getLocale } from '#lib/paraglide/runtime.js';

/** Today's date where the user is (ISO 8601), which UTC's may be a day away from. */
export function today(now = new Date()): string {
	const [year, month, day] = [now.getFullYear(), now.getMonth() + 1, now.getDate()];
	return [
		String(year).padStart(4, '0'),
		String(month).padStart(2, '0'),
		String(day).padStart(2, '0')
	].join('-');
}

export function formatDay(day: string, locale: string = getLocale()): string {
	return new Intl.DateTimeFormat(locale, { dateStyle: 'medium', timeZone: 'UTC' }).format(
		new Date(day)
	);
}

/** A day as a library's stamp prints it, in the order the language says it: 26 DEZ 2026. */
export function stampOf(day: string, locale: string = getLocale()): string {
	return new Intl.DateTimeFormat(locale, {
		day: '2-digit',
		month: 'short',
		year: 'numeric',
		timeZone: 'UTC'
	})
		.formatToParts(new Date(day))
		.filter(({ type }) => type !== 'literal')
		.map(({ value }) => value.replace('.', '').toLocaleUpperCase(locale))
		.join(' ');
}
