import type { Attachment } from 'svelte/attachments';

/**
 * A roving tab stop over a list laid out as a grid of cards, such as the
 * documents or the shelves: the list is one stop of the Tab key, on the
 * card last focused, and the arrow keys move between cards as they lie on
 * screen, Home and End to the first and the last, so the keyboard crosses a
 * page of a hundred cards in a few presses instead of a hundred (WCAG
 * 2.1.1). It keeps the list's own semantics, a list of N items, which tells
 * a screen reader more than a grid whose number of columns changes with the
 * window's width; the APG has no pattern for such a list, and this follows
 * its roving tabindex. `selector` names each card's one focusable element;
 * the other controls of a card leave the tab order.
 */
export function roving(selector: string, others = 'a, button'): Attachment<HTMLElement> {
	return (list) => {
		let active = 0;
		const cards = () => [...list.querySelectorAll<HTMLElement>(selector)];

		const arrange = () => {
			const all = cards();
			active = Math.max(0, Math.min(active, all.length - 1));
			for (const element of list.querySelectorAll<HTMLElement>(others)) {
				if (!element.matches(selector)) {
					element.tabIndex = -1;
				}
			}
			all.forEach((card, index) => (card.tabIndex = index === active ? 0 : -1));
		};

		const focused = (event: FocusEvent) => {
			const index = cards().indexOf(event.target as HTMLElement);
			if (index >= 0 && index !== active) {
				active = index;
				arrange();
			}
		};

		const pressed = (event: KeyboardEvent) => {
			const all = cards();
			const from = all.indexOf(event.target as HTMLElement);
			if (from < 0 || event.altKey || event.ctrlKey || event.metaKey) {
				return;
			}
			const top = (card: HTMLElement) => Math.round(card.getBoundingClientRect().top);
			const columns = Math.max(1, all.filter((card) => top(card) === top(all[0])).length);
			const ahead = getComputedStyle(list).direction === 'rtl' ? -1 : 1;
			const to = {
				ArrowRight: from + ahead,
				ArrowLeft: from - ahead,
				ArrowDown: from + columns,
				ArrowUp: from - columns,
				Home: 0,
				End: all.length - 1
			}[event.key];
			if (to === undefined) {
				return;
			}
			event.preventDefault();
			if (to >= 0 && to < all.length) {
				active = to;
				arrange();
				all[to].focus();
			}
		};

		arrange();
		const observer = new MutationObserver(arrange);
		observer.observe(list, { childList: true, subtree: true });
		list.addEventListener('focusin', focused);
		list.addEventListener('keydown', pressed);
		return () => {
			observer.disconnect();
			list.removeEventListener('focusin', focused);
			list.removeEventListener('keydown', pressed);
		};
	};
}
