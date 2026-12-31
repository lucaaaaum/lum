import { describe, expect, it } from 'vitest';
import {
	PageNumbers,
	marksOf,
	pagesPerSlot,
	pathTo,
	reachedIn,
	sectionsOf,
	slotsOf,
	startOfToday,
	type PageTime
} from './book-map.js';
import type { Heading } from './book.js';
import type { Annotation } from '#lib/annotations.js';

const units = ['preface', 'ch1', 'ch2', 'ch3', 'notes'];
const numbers = new PageNumbers([
	{ pages: 1 },
	{ pages: 4 },
	{ pages: 3 },
	{ pages: 2 },
	{ pages: 0 }
]);
const indexOf = (unitId: string) => units.indexOf(unitId);

function heading(title: string, unitId?: string, children: Heading[] = []): Heading {
	return { title, unit_id: unitId, children };
}

function times(...pages: [number, number, string?][]): Map<number, PageTime> {
	return new Map(
		pages.map(([page, seconds, at]) => [
			page,
			{ page, seconds, last_read_at: at ?? '1899-12-01T12:00:00Z' }
		])
	);
}

describe('PageNumbers', () => {
	it('numbers the pages in reading order, each unit on pages of its own', () => {
		expect(numbers.total).toBe(11);
		expect(numbers.firstOf(2)).toBe(5);
		expect(numbers.pageAt(1, 0)).toBe(1);
		expect(numbers.pageAt(1, 0.5)).toBe(3);
		expect(numbers.pageAt(1, 1)).toBe(4);
		expect(numbers.pageAt(4, 0.9)).toBe(10);
	});

	it('finds the place a page starts at', () => {
		expect(numbers.placeOf(3)).toEqual({ index: 1, at: 0.5 });
		expect(numbers.placeOf(0)).toEqual({ index: 0, at: 0 });
		expect(numbers.placeOf(10)).toEqual({ index: 4, at: 0 });
	});
});

describe('sectionsOf', () => {
	const sections = sectionsOf(
		[
			heading('Prefácio', 'preface'),
			heading('Primeira parte', undefined, [heading('I', 'ch1'), heading('II', 'ch2')]),
			heading('III', 'ch3'),
			heading('Lost', 'nowhere')
		],
		indexOf,
		numbers
	);

	it('spans each entry until the next one, a group from its first child', () => {
		expect(sections.map(({ heading, first, end }) => [heading.title, first, end])).toEqual([
			['Prefácio', 0, 1],
			['Primeira parte', 1, 8],
			['III', 8, 11]
		]);
		expect(sections[1].children.map(({ first, end }) => [first, end])).toEqual([
			[1, 5],
			[5, 8]
		]);
	});

	it('finds the sections a page falls in', () => {
		expect(pathTo(sections, 6).map(({ heading }) => heading.title)).toEqual([
			'Primeira parte',
			'II'
		]);
		expect(pathTo(sections, 20)).toEqual([]);
	});
});

describe('reachedIn', () => {
	it('tells whether a section was read whole, in part or not at all, and for how long', () => {
		expect(reachedIn({ first: 1, end: 3 }, times([1, 30], [2, 40]))).toEqual({
			reached: 'read',
			seconds: 70
		});
		expect(reachedIn({ first: 1, end: 3 }, times([2, 40]))).toEqual({
			reached: 'partial',
			seconds: 40
		});
		expect(reachedIn({ first: 1, end: 3 }, times([5, 40]))).toEqual({
			reached: 'unread',
			seconds: 0
		});
	});
});

describe('pagesPerSlot', () => {
	it('keeps a page to each slot while the longest strip fits, and a round number after', () => {
		expect(pagesPerSlot(40, 64)).toBe(1);
		expect(pagesPerSlot(130, 64)).toBe(4);
		expect(pagesPerSlot(300, 64)).toBe(5);
		expect(pagesPerSlot(100_000, 64)).toBe(1563);
	});
});

describe('slotsOf', () => {
	it('averages the time of the pages read in each slot and notes those read today', () => {
		const today = new Date('1899-12-04T00:00:00Z');
		const slots = slotsOf(
			{ first: 0, end: 5 },
			2,
			times([0, 30], [1, 50, '1899-12-04T10:00:00Z'], [4, 20]),
			today
		);
		expect(slots).toEqual([
			{ first: 0, end: 2, seconds: 40, read: true, today: true },
			{ first: 2, end: 4, seconds: 0, read: false, today: false },
			{ first: 4, end: 5, seconds: 20, read: true, today: false }
		]);
	});
});

describe('startOfToday', () => {
	it('is midnight where the user is', () => {
		const start = startOfToday(new Date(1899, 11, 4, 15, 30));
		expect([start.getHours(), start.getMinutes(), start.getDate()]).toEqual([0, 0, 4]);
	});
});

describe('marksOf', () => {
	it('places bookmarks, notes and highlights on their pages', () => {
		const annotations = [
			{ motivation: 'bookmarking', target: { unit_id: 'ch1', progression: 0.5 } },
			{ motivation: 'highlighting', body: 'Olhos de ressaca', target: { unit_id: 'ch2' } },
			{ motivation: 'highlighting', target: { unit_id: 'ch3', progression: 0.9 } },
			{ motivation: 'highlighting', target: { unit_id: 'gone' } }
		] as Annotation[];
		expect(marksOf(annotations, indexOf, numbers)).toEqual([
			{ page: 3, kind: 'bookmark' },
			{ page: 5, kind: 'note' },
			{ page: 9, kind: 'highlight' }
		]);
	});
});
