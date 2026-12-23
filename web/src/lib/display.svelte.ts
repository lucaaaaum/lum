/**
 * How the interface draws itself for the user: the theme and the motion
 * they asked for, else the device's motion, and the device's light or dark
 * scheme.
 */
export type Motion = 'system' | 'reduce' | 'full';
export type Theme = 'paper' | 'desk' | 'plain';

const themes: Theme[] = ['paper', 'desk', 'plain'];
// The account's theme kept on the device, so the next load opens in it
// instead of flashing the default while the settings arrive.
const storedTheme = 'lum.theme';

function rememberedTheme(): Theme {
	const theme = localStorage.getItem(storedTheme) as Theme | null;
	return theme && themes.includes(theme) ? theme : 'paper';
}

export const display = $state<{ motion: Motion; theme: Theme }>({
	motion: 'system',
	theme: rememberedTheme()
});

/** Draws the interface in the account's theme, now and on the next load. */
export function showTheme(theme: Theme) {
	display.theme = theme;
	localStorage.setItem(storedTheme, theme);
}

function matches(query: string, onchange: () => void): () => boolean {
	const media = window.matchMedia(query);
	media.addEventListener('change', onchange);
	return () => media.matches;
}

/**
 * Keeps the root's `data-theme`, its `data-motion` (`reduce` or `full`) and
 * its `dark` class in step with the user's choices and the device's
 * settings, for the root layout to call once. The `motion-reduce:` and
 * `motion-safe:` variants follow `data-motion`, not the media query alone, so
 * a user's choice wins over the device's either way.
 */
export function followDisplay(): () => void {
	const root = document.documentElement;
	const apply = () => {
		const reduce = display.motion === 'reduce' || (display.motion === 'system' && reduced());
		root.dataset.motion = reduce ? 'reduce' : 'full';
		root.dataset.theme = display.theme;
		root.classList.toggle('dark', dark());
	};
	const reduced = matches('(prefers-reduced-motion: reduce)', apply);
	const dark = matches('(prefers-color-scheme: dark)', apply);
	$effect(apply);
	return apply;
}
