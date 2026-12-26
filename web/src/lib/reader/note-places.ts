/** A note to place beside its passage, by the heights its paper takes, in pixels. */
export type NoteSize = {
	/** Where its passage starts. */
	passage: number;
	/** Its height without the line that names its passage. */
	height: number;
	/** What that line adds to it. */
	reference: number;
};

/** Where a note goes, and whether it is far enough below its passage to name it. */
export type NotePlace = { top: number; moved: boolean };

/** Where the notes go: in a margin of the book, or between two of its columns. */
export type NoteSide = 'left' | 'right' | 'gutter';

const gap = 8;
/** The narrowest a note's paper may be and still be read. */
const narrowest = 160;
/** How far below its passage a note may be and still read as beside it. */
const beside = 4;

/** How wide a note may be beside a column whose edge is at `edge`, or 0 where it would not be legible. */
export function widthBeside(side: NoteSide, edge: number, areaWidth: number): number {
	const room = side === 'gutter' ? 0 : (side === 'left' ? edge : areaWidth - edge) - 2 * gap;
	return room >= narrowest ? room : 0;
}

/**
 * Places the notes of a margin, in the order of their passages: each sits
 * beside its passage unless the one above needs the place, when it moves down,
 * and the last ones move back up to stay within the margin's height.
 *
 * A note moved down names its passage, which makes it taller and may move it
 * again. Which ones moved is decided once, by the heights without that line, or
 * a note could name its passage and not, in turn, for as long as it shows.
 */
export function placesOf(notes: NoteSize[], height: number, tallest: number): NotePlace[] {
	const passages = notes.map(({ passage }) => passage);
	const bare = notes.map((note) => Math.min(note.height, tallest));
	const moved = stacked(passages, bare, height).map((top, i) => top > passages[i] + beside);
	const sizes = notes.map((note, i) =>
		Math.min(note.height + (moved[i] ? note.reference : 0), tallest)
	);
	return stacked(passages, sizes, height).map((top, i) => ({ top, moved: moved[i] }));
}

function stacked(passages: number[], sizes: number[], height: number): number[] {
	const tops: number[] = [];
	let next = gap;
	passages.forEach((passage, i) => {
		tops[i] = Math.max(passage, next);
		next = tops[i] + sizes[i] + gap;
	});
	let limit = height - gap;
	for (let i = tops.length - 1; i >= 0; i--) {
		tops[i] = Math.max(gap, Math.min(tops[i], limit - sizes[i]));
		limit = tops[i] - gap;
	}
	return tops;
}
