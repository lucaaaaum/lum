import type { Theme } from '#lib/display.svelte.js';
import { m } from '#lib/paraglide/messages.js';

/** The themes in the order they are offered, with what sets each apart. */
export function themeOptions(): { value: Theme; label: string; hint: string }[] {
	return [
		{ value: 'paper', label: m.theme_paper(), hint: m.theme_paper_hint() },
		{ value: 'desk', label: m.theme_desk(), hint: m.theme_desk_hint() },
		{ value: 'cabinet', label: m.theme_cabinet(), hint: m.theme_cabinet_hint() },
		{ value: 'plain', label: m.theme_plain(), hint: m.theme_plain_hint() }
	];
}
