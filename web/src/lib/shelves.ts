import { ApiError, api } from '#lib/api/client.js';
import { queryClient } from '#lib/api/queries.js';
import type { components } from '#lib/api/schema.js';
import { m } from '#lib/paraglide/messages.js';

export type Shelf = components['schemas']['ShelfDto'];

/** Puts a document on a shelf, or takes it off, and refreshes what showed either. */
export async function setOnShelf(shelfId: string, documentId: string, on: boolean) {
	const params = { path: { shelf_id: shelfId, document_id: documentId } };
	const { response } = on
		? await api.PUT('/shelves/{shelf_id}/documents/{document_id}', { params })
		: await api.DELETE('/shelves/{shelf_id}/documents/{document_id}', { params });
	if (!response.ok) {
		throw new ApiError(response.status);
	}
	await Promise.all([
		queryClient.invalidateQueries({ queryKey: ['shelves'] }),
		queryClient.invalidateQueries({ queryKey: ['documents', 'list'] })
	]);
}

/** Saves a shelf the user created or changed where every screen shows it. */
export function remember(shelf: Shelf) {
	queryClient.setQueryData(['shelves', 'one', shelf.id], shelf);
	return queryClient.invalidateQueries({ queryKey: ['shelves', 'list'] });
}

/** How many of a shelf's documents the user sees, in words. */
export function documentCountOf(shelf: Shelf): string {
	return shelf.document_count === 0
		? m.shelf_no_documents()
		: m.shelf_document_count({ count: shelf.document_count });
}
