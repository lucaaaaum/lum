import { describe, expect, it } from 'vitest';
import { clothOf, cloths, colorOfPixels, ribbonOf } from './covers.js';

describe('clothOf', () => {
	it('gives the same document the same cloth', () => {
		expect(clothOf('0193a9a2-dom-casmurro')).toBe(clothOf('0193a9a2-dom-casmurro'));
	});

	it('spreads documents over every cloth', () => {
		const used = new Set(Array.from({ length: 200 }, (_, index) => clothOf(`document-${index}`)));
		expect(used.size).toBe(cloths.length);
	});
});

describe('colorOfPixels', () => {
	it('takes the cover color over its whites and blacks', () => {
		const pixels = [
			...[255, 255, 255, 255],
			...[0, 0, 0, 255],
			...[200, 40, 40, 255],
			...[200, 40, 40, 255]
		];
		expect(colorOfPixels(pixels)).toBe('#c82828');
	});

	it('keeps a gray cover gray, and gives nothing for an empty one', () => {
		expect(colorOfPixels([100, 100, 100, 255, 200, 200, 200, 255])).toBe('#969696');
		expect(colorOfPixels([10, 20, 30, 0])).toBeUndefined();
	});
});

describe('ribbonOf', () => {
	it('deepens a pale color, keeping its hue', () => {
		const ribbon = ribbonOf('#f0c8c8');
		const [r, g, b] = [1, 3, 5].map((at) => parseInt(ribbon.slice(at, at + 2), 16));
		expect(r).toBeLessThan(0xf0);
		expect(r).toBeGreaterThan(g);
		expect(g).toBe(b);
	});

	it('leaves a deep color as it is', () => {
		expect(ribbonOf('#7a2e2a')).toBe('#7a2e2a');
	});
});
