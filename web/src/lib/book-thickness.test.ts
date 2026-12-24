import { describe, expect, it } from 'vitest';
import { thicknessOf } from '#lib/book-thickness.js';

describe('the thickness of a book', () => {
	it('grows with its pages', () => {
		expect(thicknessOf(400)).toBeCloseTo((400 * 0.0635) / 140);
		expect(thicknessOf(600)).toBeGreaterThan(thicknessOf(400));
	});

	it('stops growing before the book fills the shelf', () => {
		expect(thicknessOf(1400)).toBeCloseTo(45 / 140);
		expect(thicknessOf(5000)).toBe(thicknessOf(1400));
	});

	it('still shows the pages of a booklet', () => {
		expect(thicknessOf(8)).toBeCloseTo(8 / 140);
	});

	it('is that of a novel when lum has not counted the pages', () => {
		expect(thicknessOf(undefined)).toBe(thicknessOf(250));
	});
});
