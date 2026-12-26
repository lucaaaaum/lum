/**
 * How the interface draws itself for the user: the theme, the angle of the
 * books, the motion and the light or dark scheme they asked for, else the device's motion and scheme.
 */
export type Motion = 'system' | 'reduce' | 'full';
export type Theme = 'paper' | 'desk' | 'cabinet' | 'plain';
export type ColorScheme = 'system' | 'light' | 'dark';
export type BookView = 'front' | 'above' | 'above_turned' | 'side' | 'side_perspective';

const themes: Theme[] = ['paper', 'desk', 'cabinet', 'plain'];
// The account's theme kept on the device, so the next load opens in it
// instead of flashing the default while the settings arrive.
const storedTheme = 'lum.theme';

function rememberedTheme(): Theme {
	const theme = localStorage.getItem(storedTheme) as Theme | null;
	return theme && themes.includes(theme) ? theme : 'paper';
}

const schemes: ColorScheme[] = ['system', 'light', 'dark'];
// The account's scheme kept on the device, for the same reason as its theme.
const storedScheme = 'lum.color-scheme';

function rememberedScheme(): ColorScheme {
	const scheme = localStorage.getItem(storedScheme) as ColorScheme | null;
	return scheme && schemes.includes(scheme) ? scheme : 'system';
}

const bookViews: BookView[] = ['front', 'above', 'above_turned', 'side', 'side_perspective'];
// The account's view of the books kept on the device, for the same reason as its theme.
const storedBookView = 'lum.book-view';

function rememberedBookView(): BookView {
	const view = localStorage.getItem(storedBookView) as BookView | null;
	return view && bookViews.includes(view) ? view : 'front';
}

export const display = $state<{
	motion: Motion;
	theme: Theme;
	colorScheme: ColorScheme;
	bookView: BookView;
	/** Whether the screen is drawn dark now, whichever way it was chosen. */
	dark: boolean;
	/** Whether motion is reduced now, whichever way it was chosen. */
	still: boolean;
}>({
	motion: 'system',
	theme: rememberedTheme(),
	colorScheme: rememberedScheme(),
	bookView: rememberedBookView(),
	dark: false,
	still: false
});

/** Draws the interface in the account's theme, now and on the next load. */
export function showTheme(theme: Theme) {
	display.theme = theme;
	localStorage.setItem(storedTheme, theme);
}

/** Draws the interface light or dark as the account asks, now and on the next load. */
export function showColorScheme(scheme: ColorScheme) {
	display.colorScheme = scheme;
	localStorage.setItem(storedScheme, scheme);
}

/** Shows the books on the shelves from where the account asks, now and on the next load. */
export function showBookView(view: BookView) {
	display.bookView = view;
	localStorage.setItem(storedBookView, view);
}

function matches(query: string, onchange: () => void): () => boolean {
	const media = window.matchMedia(query);
	media.addEventListener('change', onchange);
	return () => media.matches;
}

/**
 * Keeps the root's `data-theme`, its `data-book-view`, its `data-motion` (`reduce` or `full`) and
 * its `dark` class in step with the user's choices and the device's
 * settings, for the root layout to call once. The `motion-reduce:` and
 * `motion-safe:` variants follow `data-motion`, and `dark:` the class, not
 * the media queries alone, so a user's choice wins over the device's either
 * way.
 */
export function followDisplay(): () => void {
	const root = document.documentElement;
	const apply = () => {
		const reduce = display.motion === 'reduce' || (display.motion === 'system' && reduced());
		display.still = reduce;
		root.dataset.motion = reduce ? 'reduce' : 'full';
		root.dataset.theme = display.theme;
		root.dataset.bookView = display.bookView;
		const isDark = display.colorScheme === 'dark' || (display.colorScheme === 'system' && dark());
		display.dark = isDark;
		root.classList.toggle('dark', isDark);
		root.style.colorScheme = isDark ? 'dark' : 'light';
	};
	const reduced = matches('(prefers-reduced-motion: reduce)', apply);
	const dark = matches('(prefers-color-scheme: dark)', apply);
	$effect(apply);
	return apply;
}
