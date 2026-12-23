import { tick } from 'svelte';
import type { Attachment } from 'svelte/attachments';

export type Politeness = 'polite' | 'assertive';

/**
 * What the root layout's live regions say. They exist from the first load,
 * so assistive technology is already listening when a message arrives, which
 * a region inserted with its message is not (WCAG 4.1.3).
 */
export const regions = $state<Record<Politeness, string>>({ polite: '', assertive: '' });

/**
 * Has screen readers read a status (polite) or an error that stops the user
 * (assertive), without moving focus. Emptying the region first makes the
 * same message, said twice, be read twice.
 */
export async function announce(message: string, politeness: Politeness = 'polite') {
	regions[politeness] = '';
	await tick();
	regions[politeness] = message.trim();
}

/**
 * Announces an element's text when it appears and whenever it changes, for a
 * status or an error shown on screen where it happened.
 */
export function announced(politeness: Politeness = 'polite'): Attachment<HTMLElement> {
	return (element) => {
		let said = '';
		const say = () => {
			const text = element.textContent?.replace(/\s+/g, ' ').trim() ?? '';
			if (text && text !== said) {
				said = text;
				announce(text, politeness);
			}
		};
		say();
		const observer = new MutationObserver(say);
		observer.observe(element, { childList: true, subtree: true, characterData: true });
		return () => observer.disconnect();
	};
}
