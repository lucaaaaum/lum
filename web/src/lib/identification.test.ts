import { describe, expect, it } from 'vitest';
import type { Document } from './documents.js';
import { type Candidate, editionDetails, firstSearchFor } from './identification.js';

describe('firstSearchFor', () => {
	const named = (document: Partial<Document>) => firstSearchFor(document as Document);

	it('takes the title and the authors lum knows', () => {
		const manifestation = { title: 'Dom Casmurro', authors: [{ name: 'Machado de Assis' }] };
		expect(named({ manifestation, original_filename: 'x.epub' } as Partial<Document>)).toBe(
			'Dom Casmurro Machado de Assis'
		);
	});

	it("reads the words in a file's name", () => {
		expect(named({ original_filename: 'Machado_de_Assis - Dom.Casmurro (1899).pdf' })).toBe(
			'Machado de Assis Dom Casmurro 1899'
		);
	});

	it('is empty for a document with no name, and never longer than lum takes', () => {
		expect(named({})).toBe('');
		expect(named({ original_filename: 'a'.repeat(300) })).toHaveLength(200);
	});
});

describe('editionDetails', () => {
	it('joins what the source says, leaving out the rest', () => {
		const edition = { publisher: 'Garnier', date: '1900', isbn: '9780000000002' } as Candidate;
		expect(editionDetails(edition)).toBe('Garnier · 1900 · ISBN 9780000000002');
		expect(editionDetails({} as Candidate)).toBe('');
	});
});
