/**
 * How the interface draws itself for the user: the motion they asked for,
 * else the device's, and the device's light or dark scheme, until lum has
 * themes to choose from.
 */
export type Motion = 'system' | 'reduce' | 'full';

export const display = $state<{ motion: Motion }>({ motion: 'system' });

function matches(query: string, onchange: () => void): () => boolean {
	const media = window.matchMedia(query);
	media.addEventListener('change', onchange);
	return () => media.matches;
}

/**
 * Keeps the root's `data-motion` (`reduce` or `full`) and its `dark` class in
 * step with the user's choice and the device's settings, for the root layout
 * to call once. The `motion-reduce:` and `motion-safe:` variants follow
 * `data-motion`, not the media query alone, so a user's choice wins over
 * the device's either way.
 */
export function followDisplay(): () => void {
	const root = document.documentElement;
	const apply = () => {
		const reduce = display.motion === 'reduce' || (display.motion === 'system' && reduced());
		root.dataset.motion = reduce ? 'reduce' : 'full';
		root.classList.toggle('dark', dark());
	};
	const reduced = matches('(prefers-reduced-motion: reduce)', apply);
	const dark = matches('(prefers-color-scheme: dark)', apply);
	$effect(apply);
	return apply;
}
