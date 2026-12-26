import { queryClient, readerProfilesQuery } from '#lib/api/queries.js';
import { coverOnScreen, isAjar } from '#lib/book-transition.js';
import { deviceProfile } from '#lib/reader/device.svelte.js';
import { colorsOf, typographyOf } from '#lib/reader/typography.js';

export interface Box {
	left: number;
	top: number;
	width: number;
	height: number;
}

/** A book as it stands on its shelf or its own screen. */
export interface Standing {
	/** A copy, since the screen the cover stands on goes away as the book opens. */
	cover: HTMLElement;
	taken: HTMLElement;
	from: Box;
	/** How the book stands: turned as `turn` says, with its cover `ajar` by so many degrees. */
	turn: string;
	ajar: number;
	/** The faces that give it its thickness, of `depth` pixels, their paper drawn with `leaves`. */
	faces: HTMLElement[];
	depth: number;
	leaves: string;
	/** How far the eye that sees it is, and where, on the screen. */
	perspective: string;
	eye: { left: number; top: number };
}

interface Opening extends Standing {
	paper: string;
}

let current = $state.raw<Opening>();
let readable = $state(false);
let landed = $state(false);

/** The book opening from its shelf or its own screen into the reader (DESIGN.md R126). */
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
	const standing = standingAs(cover);
	standing.taken.style.visibility = 'hidden';
	readable = false;
	landed = false;
	current = { ...standing, paper };
}

export function standingAs(cover: HTMLElement): Standing {
	// A turned book's own cover is measured as it is seen, slanted; its stand is not.
	const stand = cover.closest<HTMLElement>('[data-slot="standing-book"]');
	const taken = stand ?? cover;
	const { left, top, width, height } = taken.getBoundingClientRect();
	const copy = cover.cloneNode(true) as HTMLElement;
	copy.removeAttribute('data-book');
	const looks = getComputedStyle(taken);
	const turn = (stand && looks.getPropertyValue('--book-turn').trim()) || 'rotateY(0deg)';
	const ajar = stand && isAjar(stand) ? degreesIn(looks.getPropertyValue('--book-ajar')) : 0;
	const depth = stand ? Number(looks.getPropertyValue('--thickness')) * width : 0;
	const shift = Number(looks.getPropertyValue('--book-shift')) * depth;
	const body = stand?.querySelector<HTMLElement>('[data-slot="book-body"]');
	const [eyeLeft, eyeTop] = looks.perspectiveOrigin.split(' ').map(parseFloat);
	return {
		cover: copy,
		taken,
		from: { left, top, width, height },
		turn: `translateX(${shift}px) ${turn}`,
		ajar,
		faces: body ? facesOf(body) : [],
		depth,
		leaves: body ? getComputedStyle(body).getPropertyValue('--book-leaves') : '',
		perspective: perspectiveOf(looks),
		eye: { left: left + eyeLeft, top: top + eyeTop }
	};
}

function facesOf(body: HTMLElement): HTMLElement[] {
	const slots = ['book-shadow', 'book-back', 'book-fore-edge', 'book-head'];
	return slots.flatMap((slot) =>
		[...body.querySelectorAll<HTMLElement>(`:scope > [data-slot="${slot}"]`)].map((face) => {
			const copy = face.cloneNode(true) as HTMLElement;
			copy.style.background = getComputedStyle(face).background;
			return copy;
		})
	);
}

/** A book turned without perspective is seen from so far that none shows, since browsers cannot move to `none`. */
function perspectiveOf(looks: CSSStyleDeclaration): string {
	if (looks.perspective !== 'none') {
		return looks.perspective;
	}
	return looks.getPropertyValue('--book-turn') ? '20000px' : '2200px';
}

function degreesIn(transform: string): number {
	return Number(/rotateY\((-?[\d.]+)deg\)/.exec(transform)?.[1] ?? 0);
}

/** The reader's only page, or the right one of its two. */
export function pageOfReader(): { page: Box; columns: number } | undefined {
	const book = document.querySelector<HTMLElement>('main [data-slot="book"]');
	const box = book?.getBoundingClientRect();
	if (!book || !box?.width || !box.height) {
		return undefined;
	}
	const columns = Number(book.dataset.columns) === 2 ? 2 : 1;
	const width = box.width / columns;
	return { page: { left: box.right - width, top: box.top, width, height: box.height }, columns };
}

export function paperOfDevice(): string | undefined {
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
