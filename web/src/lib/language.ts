import {
	baseLocale,
	defineCustomClientStrategy,
	locales,
	type Locale
} from '#lib/paraglide/runtime.js';
import { session } from '#lib/session.svelte.js';

const deviceKey = 'lum.language';
const accountKey = 'lum.language.account';

let shown: Locale = baseLocale;

/**
 * Makes the interface speak the language chosen for it: the account's while
 * signed in, else the one chosen on this device, else the browser's first
 * language lum has, else English. A page shows one language from load to
 * reload, so every change of choice reloads it.
 */
export function useChosenLanguage() {
	shown = chosenLocale() ?? baseLocale;
	defineCustomClientStrategy('custom-choice', {
		getLocale: () => shown,
		setLocale: () => {}
	});
}

function chosenLocale(): Locale | undefined {
	return (session.token ? localeOf(stored(accountKey)) : undefined) ?? deviceLocale();
}

/**
 * The locale lum has for a BCP 47 tag: the same tag, else one of the same
 * language, so a Portuguese reader gets Portuguese whatever their region.
 */
export function localeOf(tag: string | null | undefined): Locale | undefined {
	if (!tag) {
		return undefined;
	}
	const wanted = tag.toLowerCase();
	return (
		locales.find((locale) => locale.toLowerCase() === wanted) ??
		locales.find((locale) => languageOf(locale) === languageOf(wanted))
	);
}

function languageOf(tag: string): string {
	return tag.split('-')[0].toLowerCase();
}

function stored(key: string): string | null {
	try {
		return localStorage.getItem(key);
	} catch {
		return null;
	}
}

/** The language this device speaks when the account leaves it the choice. */
export function deviceLocale(): Locale | undefined {
	return localeOf(stored(deviceKey)) ?? browserLocale();
}

/** The browser's first language that lum has. */
export function browserLocale(): Locale | undefined {
	for (const tag of navigator.languages ?? [navigator.language]) {
		const locale = localeOf(tag);
		if (locale) {
			return locale;
		}
	}
	return undefined;
}

/** The language chosen on this device, or undefined to follow the browser. */
export function deviceChoice(): Locale | undefined {
	return localeOf(stored(deviceKey));
}

export function chooseDeviceLanguage(locale: Locale | undefined) {
	store(deviceKey, locale);
	showChosenLanguage();
}

function store(key: string, value: string | undefined) {
	try {
		if (value) {
			localStorage.setItem(key, value);
		} else {
			localStorage.removeItem(key);
		}
	} catch {
		// Without storage, the page keeps the language it shows.
	}
}

/** Reloads the page when the language chosen now is not the one it shows. */
export function showChosenLanguage() {
	if ((chosenLocale() ?? baseLocale) !== shown) {
		location.reload();
	}
}

/** Keeps the account's choice on the device, so the next load opens in it. */
export function rememberAccountLanguage(tag: string | undefined) {
	store(accountKey, tag);
	showChosenLanguage();
}

/** A language's name in that language, as people look for their own. */
export function nameOf(locale: Locale): string {
	const name = new Intl.DisplayNames([locale], { type: 'language' }).of(locale) ?? locale;
	return name.charAt(0).toLocaleUpperCase(locale) + name.slice(1);
}
