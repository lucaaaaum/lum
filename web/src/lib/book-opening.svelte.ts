import { queryClient, readerProfilesQuery } from '#lib/api/queries.js';
import { coverOnScreen } from '#lib/book-transition.js';
import { deviceProfile } from '#lib/reader/device.svelte.js';
import { colorsOf, typographyOf } from '#lib/reader/typography.js';

export interface Box {
	left: number;
	top: number;
	width: number;
	height: number;
}

interface Opening {
	/** A copy, since the screen the cover stands on goes away as the book opens. */
	cover: HTMLElement;
	taken: HTMLElement;
	from: Box;
	paper: string;
}

let current = $state.raw<Opening>();
let readable = $state(false);
let landed = $state(false);

/** The book opening from its own screen into the reader (DESIGN.md R126). */
export const bookOpening = {
	get current() {
		return current;
	},
	/** Whether the reader's page is drawn, so the blank ones can give way to it. */
	get readable() {
		return readable;
	},
	/** Whether the reader's page must wait, or its text would show beside the paper on its way to cover it. */
	get covering() {
		return current !== undefined && !landed;
	}
};

/**
 * Opens the book on the screen into blank pages of the color this device reads
 * on. A device yet to choose its profile is asked for it first, so its book
 * stays closed.
 */
export function openBook(documentId: string) {
	const cover = coverOnScreen(documentId);
	const paper = paperOfDevice();
	if (!cover || !paper) {
		return;
	}
	const { left, top, width, height } = cover.getBoundingClientRect();
	const copy = cover.cloneNode(true) as HTMLElement;
	copy.removeAttribute('data-book');
	cover.style.visibility = 'hidden';
	readable = false;
	landed = false;
	current = { cover: copy, taken: cover, from: { left, top, width, height }, paper };
}

function paperOfDevice(): string | undefined {
	const profiles = queryClient.getQueryData<
		Awaited<ReturnType<ReturnType<typeof readerProfilesQuery>['queryFn']>>
	>(readerProfilesQuery().queryKey);
	const profile = profiles?.items?.find(({ id }) => id === deviceProfile.id);
	return profile && colorsOf(typographyOf(profile)).background;
}

export function showReadablePage() {
	readable = true;
}

/** The blank pages lie where the reader's are, and may fade into them. */
export function landBook() {
	landed = true;
}

export function endOpening() {
	current?.taken.style.removeProperty('visibility');
	current = undefined;
}
