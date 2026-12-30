import { type Box, pageOfReader, paperOfDevice } from '#lib/book-opening.svelte.js';

interface Closing {
	documentId: string;
	/** Where its page lay in the reader, and how many showed. */
	page: Box;
	columns: number;
	paper: string;
}

let current = $state.raw<Closing>();
let arrived = $state(false);

/** The book closing on its way from the reader back to its cover (DESIGN.md R50, R126). */
export const bookClosing = {
	get current() {
		return current;
	},
	/** Whether the screen it goes back to is drawn, so its cover can be looked for. */
	get arrived() {
		return arrived;
	}
};

/** Takes the reader's page, blank, over the screen that comes next, until that screen shows its cover. */
export function closeBook(documentId: string) {
	const reader = pageOfReader();
	const paper = paperOfDevice();
	if (reader && paper) {
		arrived = false;
		current = { documentId, ...reader, paper };
	}
}

export function arriveAtShelf() {
	arrived = true;
}

export function endClosing() {
	current = undefined;
}
