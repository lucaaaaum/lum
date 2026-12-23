import { describe, expect, test } from 'vitest';
import { type DocumentFilters, documentsHref, filtersFrom } from './document-filters.js';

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
