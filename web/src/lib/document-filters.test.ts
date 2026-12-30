import { describe, expect, test } from 'vitest';
import {
	type DocumentFilters,
	cycled,
	cycledHazards,
	documentsHref,
	filtersFrom,
	stateOf
} from './document-filters.js';

function filtersAt(href: string): DocumentFilters {
	return filtersFrom(new URL(href, 'http://lum.example').searchParams);
}

describe('documentsHref', () => {
	const cases: { name: string; filters: DocumentFilters }[] = [
		{ name: 'an author', filters: { author_id: ['01a2a43e-1682-736f-9482-dbc8bfeaa4fc'] } },
		{ name: 'several shelves', filters: { shelf_id: ['a', 'b'] } },
		{ name: 'a language', filters: { language: ['pt'] } },
		{
			name: 'every kind of filter',
			filters: {
				q: 'Dom Casmurro',
				author_id: ['machado'],
				language: ['pt', 'und'],
				status: ['reading', 'none'],
				min_rating: 7,
				shelf_id: ['favoritos'],
				format: ['epub'],
				owner: 'me',
				cataloged: 'false'
			}
		},
		{
			name: 'what they leave out',
			filters: {
				status: ['reading'],
				not_author_id: ['machado'],
				not_language: ['en'],
				not_status: ['abandoned', 'none'],
				not_shelf_id: ['estrangeiros'],
				not_format: ['pdf'],
				not_reading: ['audio'],
				not_hazards: 'none'
			}
		}
	];

	for (const { name, filters } of cases) {
		test(`leads to the documents filtered by ${name}`, () => {
			const href = documentsHref(filters);
			expect(href.startsWith('/documents?')).toBe(true);
			expect(href).not.toContain('??');
			expect(filtersAt(href)).toEqual(filters);
		});
	}

	test('leads to every document when nothing filters them', () => {
		expect(documentsHref({})).toBe('/documents');
	});
});

describe('cycled', () => {
	test('keeps a value, then leaves it out, then drops it', () => {
		const kept = cycled({}, 'language', 'pt');
		expect(kept).toEqual({ language: ['pt'] });
		expect(stateOf(kept, 'language', 'pt')).toBe('included');

		const left = cycled(kept, 'language', 'pt');
		expect(left).toEqual({ language: undefined, not_language: ['pt'] });
		expect(stateOf(left, 'language', 'pt')).toBe('excluded');

		const dropped = cycled(left, 'language', 'pt');
		expect(dropped).toEqual({ language: undefined, not_language: undefined });
		expect(stateOf(dropped, 'language', 'pt')).toBeUndefined();
	});

	test('leaves the other values of the filter as they were', () => {
		const filters: DocumentFilters = {
			author_id: ['machado', 'alencar'],
			not_author_id: ['lovelace']
		};
		expect(cycled(filters, 'author_id', 'machado')).toEqual({
			author_id: ['alencar'],
			not_author_id: ['lovelace', 'machado']
		});
		expect(cycled(filters, 'author_id', 'lovelace')).toEqual({
			author_id: ['machado', 'alencar'],
			not_author_id: undefined
		});
	});

	test('takes "no hazards" through the same three states', () => {
		const kept = cycledHazards({});
		expect(kept).toEqual({ hazards: 'none' });
		const left = cycledHazards(kept);
		expect(left).toEqual({ hazards: undefined, not_hazards: 'none' });
		expect(cycledHazards(left)).toEqual({ hazards: undefined, not_hazards: undefined });
	});
});
