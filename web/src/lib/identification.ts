import { api, bodyOf } from '#lib/api/client.js';
import { documentQuery, queryClient } from '#lib/api/queries.js';
import type { components } from '#lib/api/schema.js';
import { languageName } from '#lib/document-filters.js';
import type { Document } from '#lib/documents.js';

/** A publication an external catalog has, which a document may be. */
export type Candidate = components['schemas']['CandidateDto'];

/**
 * What to search first for a document: its title and authors, else the name
 * its file was uploaded with, without what only separates words in it.
 */
export function firstSearchFor(document: Document): string {
	const { manifestation, original_filename } = document;
	const text = manifestation
		? [manifestation.title, ...(manifestation.authors?.map((author) => author.name) ?? [])].join(
				' '
			)
		: (original_filename ?? '').replace(/\.[a-z0-9]{1,5}$/i, '').replace(/[_\-.,()[\]]+/g, ' ');
	return text.replace(/\s+/g, ' ').trim().slice(0, 200);
}

/** What tells an edition from the others of its work, in one line. */
export function editionDetails(candidate: Candidate): string {
	return [
		candidate.publisher,
		candidate.date,
		candidate.languages?.map(languageName).join(', '),
		candidate.isbn && `ISBN ${candidate.isbn}`
	]
		.filter(Boolean)
		.join(' · ');
}

/** Says which publication a document is, which may change every list and author it is under. */
export async function identifyDocument(
	documentId: string,
	{ source, id }: Pick<Candidate, 'source' | 'id'>
): Promise<Document> {
	const identified = await bodyOf(
		api.PUT('/documents/{document_id}/identification', {
			params: { path: { document_id: documentId } },
			body: { source, id }
		})
	);
	queryClient.setQueryData(documentQuery(documentId).queryKey, identified);
	queryClient.invalidateQueries({ queryKey: ['documents', 'list'] });
	queryClient.invalidateQueries({ queryKey: ['documents', 'authors'] });
	queryClient.invalidateQueries({ queryKey: ['documents', 'languages'] });
	queryClient.invalidateQueries({ queryKey: ['agents'] });
	return identified;
}
