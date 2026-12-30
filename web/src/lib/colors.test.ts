import { describe, expect, it } from 'vitest';
import { hexOf, hslOf, typedColor } from './colors.js';

describe('hslOf and hexOf', () => {
	it.each([
		['#000000', { hue: 0, saturation: 0, lightness: 0 }],
		['#ffffff', { hue: 0, saturation: 0, lightness: 100 }],
		['#ff0000', { hue: 0, saturation: 100, lightness: 50 }],
		['#00ff00', { hue: 120, saturation: 100, lightness: 50 }],
		['#0000ff', { hue: 240, saturation: 100, lightness: 50 }]
	])('reads %s', (color, hsl) => {
		expect(hslOf(color)).toEqual(hsl);
	});

	it.each(['#221e19', '#f8f2e6', '#ff00aa', '#3a2a1a', '#808080'])(
		'writes %s back as it was',
		(color) => {
			expect(hexOf(hslOf(color))).toBe(color);
		}
	);
});

describe('typedColor', () => {
	it.each([
		['#A1B2C3', '#a1b2c3'],
		[' a1b2c3 ', '#a1b2c3'],
		['#a1b', undefined],
		['red', undefined]
	])('reads %s as %s', (text, color) => {
		expect(typedColor(text)).toBe(color);
	});
});
