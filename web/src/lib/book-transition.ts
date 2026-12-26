/**
 * Moves a book between its shelf and its own screen (DESIGN.md R50, R95,
 * R113): its cover alone is named while it moves, because WebKit draws every
 * named element of a screen on its own, and a shelf of them takes longer than
 * the whole movement.
 */
export function moveBook(documentId: string, change: () => Promise<void>): boolean {
	const taken = standOf(coverOnScreen(documentId));
	if (!taken) {
		return false;
	}
	name(taken, documentId);
	const root = document.documentElement;
	if (taken.dataset.slot === 'standing-book') {
		root.dataset.bookTaken = isAjar(taken) ? 'ajar' : 'shut';
	}
	let placed: HTMLElement | undefined;
	const transition = document.startViewTransition(async () => {
		unname(taken);
		await change();
		placed = standOf(coverOnScreen(documentId));
		name(placed, documentId);
	});
	const clear = () => {
		unname(taken);
		unname(placed);
		delete root.dataset.bookTaken;
	};
	transition.finished.then(clear, clear);
	return true;
}

/**
 * What holds the book's cover, on a shelf or on its own screen. It moves
 * whole: Firefox crashes when the cover it draws apart
 * lies inside a book turned in three dimensions.
 */
export function standOf(cover: HTMLElement | undefined): HTMLElement | undefined {
	return (
		cover?.closest<HTMLElement>('[data-slot="standing-book"], [data-slot="book-stand"]') ?? cover
	);
}

/** Whether a screen is the book's own, or one with a shelf it may stand on. */
export function showsBook(documentId: string, route: string, shownId?: string): boolean {
	return (
		(route === '/(app)/documents/[document_id]' && shownId === documentId) ||
		['/(app)/documents', '/(app)/shelves/[shelf_id]', '/(app)/agents/[agent_id]'].includes(route)
	);
}

/** The first, since a book on several shelves shows more than once on their screen. */
export function coverOnScreen(documentId: string): HTMLElement | undefined {
	const covers = document.querySelectorAll<HTMLElement>(
		`[data-slot="cover"][data-book="${CSS.escape(documentId)}"]`
	);
	return [...covers].find((cover) => {
		const { top, bottom } = cover.getBoundingClientRect();
		return bottom > 0 && top < window.innerHeight;
	});
}

export function isAjar(book: HTMLElement): boolean {
	const front = book.querySelector('[data-slot="book-front"]');
	return front !== null && getComputedStyle(front).transform !== 'none';
}

function name(cover: HTMLElement | undefined, documentId: string) {
	cover?.style.setProperty('view-transition-name', `cover-${documentId}`);
}

function unname(cover: HTMLElement | undefined) {
	cover?.style.removeProperty('view-transition-name');
}
