/**
 * Moves focus to the screen's heading once it is drawn, so a screen reader
 * reads where a client-side navigation led: a single-page application loads
 * no new page for it to announce. A screen that draws its heading only after
 * its data arrives gets it then, as long as the user has not moved focus
 * meanwhile.
 */
export function focusHeading(within: () => ParentNode | null = () => document, wait = 5000) {
	const before = document.activeElement;
	const found = () => within()?.querySelector<HTMLElement>('h1') ?? null;
	const give = (heading: HTMLElement) => {
		if (document.activeElement !== before && document.activeElement !== document.body) {
			return;
		}
		if (!heading.hasAttribute('tabindex')) {
			heading.tabIndex = -1;
		}
		heading.focus({ preventScroll: true });
	};

	const heading = found();
	if (heading) {
		give(heading);
		return;
	}
	const observer = new MutationObserver(() => {
		const heading = found();
		if (heading) {
			observer.disconnect();
			give(heading);
		}
	});
	observer.observe(document.body, { childList: true, subtree: true });
	setTimeout(() => observer.disconnect(), wait);
}
