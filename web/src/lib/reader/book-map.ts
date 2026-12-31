import type { components } from '#lib/api/schema.js';
import type { Annotation } from '#lib/annotations.js';
import type { Heading, Unit } from './book.js';

export type PageTime = components['schemas']['PageTimeDto'];

/**
 * The pages a book would have in print, as the server numbers them: from 0,
 * in reading order, each unit starting a page of its own. A place in the
 * text falls on the same page on every screen.
 */
export class PageNumbers {
	readonly total: number;
	#firsts: number[];
	#pages: number[];

	constructor(readingOrder: Pick<Unit, 'pages'>[]) {
		this.#pages = readingOrder.map((unit) => Math.max(1, unit.pages));
		this.#firsts = [];
		let page = 0;
		for (const pages of this.#pages) {
			this.#firsts.push(page);
			page += pages;
		}
		this.total = page;
	}

	/** The page at a share of a unit, from 0 to 1. */
	pageAt(index: number, at: number): number {
		const pages = this.#pages[index] ?? 1;
		return (this.#firsts[index] ?? 0) + Math.min(pages - 1, Math.floor(Math.max(0, at) * pages));
	}

	firstOf(index: number): number {
		return this.#firsts[index] ?? this.total;
	}

	/** The unit a page is in and where in it the page starts. */
	placeOf(page: number): { index: number; at: number } {
		const index = Math.max(
			0,
			this.#firsts.findLastIndex((first) => first <= page)
		);
		return {
			index,
			at: Math.min(1, Math.max(0, (page - this.firstOf(index)) / this.#pages[index]))
		};
	}
}

/** An entry of the table of contents and the pages it spans, from first to before end. */
export type Section = {
	heading: Heading;
	first: number;
	end: number;
	children: Section[];
};

/**
 * The entries of the table of contents and their pages. An entry starts on
 * the first page of its unit, one that only groups others where its first
 * child does, and ends where the next entry that is not under it starts.
 */
export function sectionsOf(
	headings: Heading[],
	indexOf: (unitId: string) => number,
	numbers: PageNumbers
): Section[] {
	const sections = build(headings, indexOf, numbers);
	close(sections, numbers.total);
	return sections;
}

function build(
	headings: Heading[],
	indexOf: (unitId: string) => number,
	numbers: PageNumbers
): Section[] {
	return headings.flatMap((heading) => {
		const children = build(heading.children ?? [], indexOf, numbers);
		const index = heading.unit_id ? indexOf(heading.unit_id) : -1;
		const first = index >= 0 ? numbers.firstOf(index) : children[0]?.first;
		return first === undefined ? children : [{ heading, first, end: first, children }];
	});
}

function close(sections: Section[], end: number) {
	sections.forEach((section, i) => {
		section.end = Math.max(section.first, sections[i + 1]?.first ?? end);
		close(section.children, section.end);
	});
}

export type Reached = 'read' | 'partial' | 'unread';

/** How much of a section was read and how long it took. */
export function reachedIn(section: Pick<Section, 'first' | 'end'>, times: Map<number, PageTime>) {
	let read = 0;
	let seconds = 0;
	for (let page = section.first; page < section.end; page++) {
		const time = times.get(page);
		if (time) {
			read++;
			seconds += time.seconds;
		}
	}
	const pages = section.end - section.first;
	const reached: Reached = read === 0 ? 'unread' : read >= pages ? 'read' : 'partial';
	return { reached, seconds };
}

/**
 * How many pages each slot of a strip holds, so the longest strip has no
 * more slots than fit: one page each in a short book, a round number of
 * them in a long one.
 */
export function pagesPerSlot(longest: number, slots: number): number {
	const needed = Math.ceil(longest / slots);
	return [1, 2, 4, 5, 10, 20, 25, 50, 100].find((step) => step >= needed) ?? needed;
}

/** A slot of a strip: its pages, the average time on those read, and whether any was read today. */
export type Slot = {
	first: number;
	end: number;
	seconds: number;
	read: boolean;
	today: boolean;
};

export function slotsOf(
	section: Pick<Section, 'first' | 'end'>,
	perSlot: number,
	times: Map<number, PageTime>,
	todaySince: Date
): Slot[] {
	const slots: Slot[] = [];
	for (let first = section.first; first < section.end; first += perSlot) {
		const end = Math.min(first + perSlot, section.end);
		let seconds = 0;
		let read = 0;
		let today = false;
		for (let page = first; page < end; page++) {
			const time = times.get(page);
			if (time) {
				read++;
				seconds += time.seconds;
				today ||= new Date(time.last_read_at) >= todaySince;
			}
		}
		slots.push({ first, end, seconds: read ? seconds / read : 0, read: read > 0, today });
	}
	return slots;
}

/** The start of the day where the user is. */
export function startOfToday(now = new Date()): Date {
	return new Date(now.getFullYear(), now.getMonth(), now.getDate());
}

export type Mark = { page: number; kind: 'bookmark' | 'note' | 'highlight' };

/** Where the user's bookmarks, notes and highlights fall among the pages. */
export function marksOf(
	annotations: Annotation[],
	indexOf: (unitId: string) => number,
	numbers: PageNumbers
): Mark[] {
	return annotations.flatMap((annotation) => {
		const index = indexOf(annotation.target.unit_id);
		if (index < 0) {
			return [];
		}
		const page = numbers.pageAt(index, annotation.target.progression ?? 0);
		const kind =
			annotation.motivation === 'bookmarking' ? 'bookmark' : annotation.body ? 'note' : 'highlight';
		return [{ page, kind }];
	});
}

/** The sections the page falls in, from the outermost to the deepest. */
export function pathTo(sections: Section[], page: number): Section[] {
	const section = sections.find(({ first, end }) => page >= first && page < end);
	return section ? [section, ...pathTo(section.children, page)] : [];
}
