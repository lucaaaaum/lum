import { describe, expect, it } from 'vitest';
import { placesOf, type NoteSize, widthBeside } from './note-places.js';

const note = (passage: number, height: number, reference = 20): NoteSize => ({
	passage,
	height,
	reference
});

describe('placesOf', () => {
	it('puts a note beside its passage', () => {
		expect(placesOf([note(100, 50)], 600, 400)).toEqual([{ top: 100, moved: false }]);
	});

	it('moves a note down when the one above needs its place, and says so', () => {
		expect(placesOf([note(100, 80), note(110, 50)], 600, 400)).toEqual([
			{ top: 100, moved: false },
			{ top: 188, moved: true }
		]);
	});

	it('moves the last notes up to stay on the page', () => {
		expect(placesOf([note(560, 100)], 600, 400)).toEqual([{ top: 492, moved: false }]);
	});

	it('keeps notes at the foot of the page apart, whatever the line that names their passage adds', () => {
		const places = placesOf([note(480, 40), note(490, 40, 24)], 600, 400);
		expect(places[1].moved).toBe(true);
		expect(places[1].top + 64).toBeLessThanOrEqual(592);
		expect(places[0].top + 40).toBeLessThanOrEqual(places[1].top - 8);
	});

	it('gives a note no more than the tallest', () => {
		const places = placesOf([note(10, 900), note(20, 900)], 600, 280);
		expect(places.map(({ top }) => top)).toEqual([10, 298]);
	});

	it('places nothing where there are no notes', () => {
		expect(placesOf([], 600, 400)).toEqual([]);
	});
});

describe('the width of a note beside a column', () => {
	it('is the margin left beside it', () => {
		expect(widthBeside('left', 300, 1200)).toBe(284);
		expect(widthBeside('right', 900, 1200)).toBe(284);
	});

	it('is nothing where a note would not be legible', () => {
		expect(widthBeside('right', 1100, 1200)).toBe(0);
		expect(widthBeside('gutter', 600, 1200)).toBe(0);
	});
});
