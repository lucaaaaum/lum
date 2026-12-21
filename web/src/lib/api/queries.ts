import { QueryClient } from '@tanstack/svelte-query';
import { ApiError, api, bodyOf } from './client.js';
import type { DocumentFilters } from '#lib/document-filters.js';

/** The cache every screen shares. */
export const queryClient = new QueryClient({
	defaultOptions: {
		queries: {
			// Asking again cannot change lum's answer to a request it refused.
			retry: (failures, error) => failures < 3 && !(error instanceof ApiError && error.status < 500)
		}
	}
});

/** The instance the interface belongs to, which anyone may read. */
export const serverQuery = () => ({
	queryKey: ['server'],
	queryFn: () => bodyOf(api.GET('/server'))
});

/** The signed-in user's account. */
export const meQuery = () => ({
	queryKey: ['users', 'me'],
	queryFn: () => bodyOf(api.GET('/users/me'))
});

/** How many documents a page of the list shows. */
export const documentsPerPage = 20;

/** One page of the documents the user sees that pass the filters, newest first. */
export const documentsQuery = (page: number, filters: DocumentFilters = {}) => ({
	queryKey: ['documents', 'list', { page, filters }],
	queryFn: () =>
		bodyOf(
			api.GET('/documents', {
				params: {
					query: {
						limit: documentsPerPage,
						offset: page * documentsPerPage,
						...filters
					}
				}
			})
		)
});

/** A document the user sees. */
export const documentQuery = (documentId: string) => ({
	queryKey: ['documents', 'one', documentId],
	queryFn: () =>
		bodyOf(api.GET('/documents/{document_id}', { params: { path: { document_id: documentId } } }))
});

/** The signed-in user's preferences. */
export const mySettingsQuery = () => ({
	queryKey: ['users', 'me', 'settings'],
	queryFn: () => bodyOf(api.GET('/users/me/settings'))
});

/** The instance settings in force that decide which choices are the user's. */
export const publicSettingsQuery = () => ({
	queryKey: ['system', 'settings', 'public'],
	queryFn: () => bodyOf(api.GET('/system/settings/public'))
});

/** The instance settings in force, which only the administrator reads. */
export const systemSettingsQuery = () => ({
	queryKey: ['system', 'settings'],
	queryFn: () => bodyOf(api.GET('/system/settings'))
});

/** A document seen as something to read: its units, contents and resources. */
export const publicationQuery = (documentId: string) => ({
	queryKey: ['documents', 'one', documentId, 'publication'],
	queryFn: () =>
		bodyOf(
			api.GET('/documents/{document_id}/publication', {
				params: { path: { document_id: documentId } }
			})
		)
});

/** The signed-in user's reader profiles, by name. */
export const readerProfilesQuery = () => ({
	queryKey: ['users', 'me', 'reader-profiles'],
	queryFn: () => bodyOf(api.GET('/users/me/reader-profiles', { params: { query: { limit: 100 } } }))
});

/** The signed-in user's reading of a document: where they stopped, status and rating. */
export const readingQuery = (documentId: string) => ({
	queryKey: ['documents', 'one', documentId, 'reading'],
	queryFn: () =>
		bodyOf(
			api.GET('/documents/{document_id}/reading', { params: { path: { document_id: documentId } } })
		)
});

/** The readings of a document other users let the signed-in user see. */
export const readingsQuery = (documentId: string) => ({
	queryKey: ['documents', 'one', documentId, 'readings'],
	queryFn: () =>
		bodyOf(
			api.GET('/documents/{document_id}/readings', {
				params: { path: { document_id: documentId }, query: { limit: 100 } }
			})
		)
});

/**
 * The image on a document's cover, or null when it has none. It is fetched
 * with the token, which an image's own request cannot send, and kept for the
 * whole session, since a File's cover never changes.
 */
export const coverQuery = (documentId: string) => ({
	queryKey: ['documents', 'one', documentId, 'cover'],
	staleTime: Infinity,
	queryFn: async () => {
		const { data, response } = await api.GET('/documents/{document_id}/cover', {
			params: { path: { document_id: documentId } },
			parseAs: 'blob'
		});
		if (response.status === 404) {
			return null;
		}
		if (!response.ok || !data) {
			throw new ApiError(response.status);
		}
		return data as Blob;
	}
});

/**
 * The shelves the user sees, the instance's first, then their own, then the
 * others'; those a document is on, when given.
 */
export const shelvesQuery = (documentId?: string) => ({
	queryKey: ['shelves', 'list', { documentId }],
	queryFn: () =>
		bodyOf(api.GET('/shelves', { params: { query: { limit: 100, document_id: documentId } } }))
});

/** A shelf the user sees. */
export const shelfQuery = (shelfId: string) => ({
	queryKey: ['shelves', 'one', shelfId],
	queryFn: () => bodyOf(api.GET('/shelves/{shelf_id}', { params: { path: { shelf_id: shelfId } } }))
});

/** The languages and authors the documents the user sees offer to filter by. */
export const facetsQuery = () => ({
	queryKey: ['documents', 'facets'],
	queryFn: () => bodyOf(api.GET('/documents/facets'))
});
