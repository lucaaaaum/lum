import { describe, expect, it } from 'vitest';
import { clothOf, cloths } from './covers.js';

describe('clothOf', () => {
	it('gives the same document the same cloth', () => {
		expect(clothOf('0193a9a2-dom-casmurro')).toBe(clothOf('0193a9a2-dom-casmurro'));
	});

	it('spreads documents over every cloth', () => {
		const used = new Set(Array.from({ length: 200 }, (_, index) => clothOf(`document-${index}`)));
		expect(used.size).toBe(cloths.length);
	});
});
