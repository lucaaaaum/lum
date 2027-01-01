import { QueryClient } from '@tanstack/svelte-query';
import { ApiError, api, bodyOf } from './client.js';
import type { components, operations } from '#lib/api/schema.js';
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

/** How many publications a page of an external catalog's answer shows. */
export const candidatesPerPage = 10;

// Another try would only ask the external catalog the same thing at once.
const askedOnce = { retry: false, staleTime: 5 * 60_000 };

/** A page of the publications an external catalog finds for a document. */
export const candidatesQuery = (documentId: string, q: string, page: number) => ({
	...askedOnce,
	queryKey: ['documents', 'one', documentId, 'candidates', { q, page }],
	queryFn: () =>
		bodyOf(
			api.GET('/documents/{document_id}/identification/candidates', {
				params: {
					path: { document_id: documentId },
					query: { q, limit: candidatesPerPage, offset: page * candidatesPerPage }
				}
			})
		)
});

/** A page of the editions of a work found in an external catalog. */
export const editionsQuery = (
	documentId: string,
	work: Pick<components['schemas']['CandidateDto'], 'id' | 'source'> | undefined,
	page: number
) => ({
	...askedOnce,
	queryKey: ['documents', 'one', documentId, 'editions', { work: work?.id, page }],
	queryFn: () =>
		bodyOf(
			api.GET('/documents/{document_id}/identification/works/{work_id}/editions', {
				params: {
					path: { document_id: documentId, work_id: work?.id ?? '' },
					query: {
						source: work?.source,
						limit: candidatesPerPage,
						offset: page * candidatesPerPage
					}
				}
			})
		)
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

export const readThroughsPageSize = 20;

/** The times the signed-in user read a document, the latest first. */
export const readThroughsQuery = (documentId: string, page = 0) => ({
	queryKey: ['documents', 'one', documentId, 'read-throughs', page],
	queryFn: () =>
		bodyOf(
			api.GET('/documents/{document_id}/reading/read-throughs', {
				params: {
					path: { document_id: documentId },
					query: { limit: readThroughsPageSize, offset: page * readThroughsPageSize }
				}
			})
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

/** A place on a shelf, or the book's own screen where it is large. */
export type CoverWidth = 320 | 640;

/**
 * The image on a document's cover, or null when it has none. It is fetched
 * with the token, which an image's own request cannot send, and kept for the
 * whole session, since a File's cover never changes.
 */
export const coverQuery = (documentId: string, width: CoverWidth = 320) => ({
	queryKey: ['documents', 'one', documentId, 'cover', width],
	staleTime: Infinity,
	// A screen of covers never holds back what the user asks for meanwhile:
	// they come after it, and those not here yet are dropped with their screen.
	queryFn: async ({ signal }: { signal: AbortSignal }) => {
		const { data, response } = await api.GET('/documents/{document_id}/cover', {
			params: { path: { document_id: documentId }, query: { width } },
			parseAs: 'blob',
			priority: 'low',
			signal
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

export type ShelfFilters = Omit<
	NonNullable<operations['get-shelves']['parameters']['query']>,
	'limit' | 'offset'
>;

/**
 * A page of the shelves the user sees that pass filters: the instance's
 * first, then their own, then the others', each by name.
 */
export const shelvesQuery = (filters: ShelfFilters = {}, page = 0, perPage = 12) => ({
	queryKey: ['shelves', 'list', { filters, page, perPage }],
	queryFn: () =>
		bodyOf(
			api.GET('/shelves', {
				params: { query: { ...filters, limit: perPage, offset: page * perPage } }
			})
		)
});

/** A shelf the user sees. */
export const shelfQuery = (shelfId: string) => ({
	queryKey: ['shelves', 'one', shelfId],
	queryFn: () => bodyOf(api.GET('/shelves/{shelf_id}', { params: { path: { shelf_id: shelfId } } }))
});

/**
 * Which of documentIds are on a shelf, so a screen asks only about the
 * documents it shows. Kept with the lists, so putting a document on a shelf
 * refreshes it.
 */
export const onShelfQuery = (shelfId: string, documentIds: string[]) => ({
	queryKey: ['documents', 'list', 'on-shelf', shelfId, documentIds],
	queryFn: async () => {
		if (documentIds.length === 0) {
			return new Set<string>();
		}
		const found = await bodyOf(
			api.GET('/documents', {
				params: { query: { shelf_id: [shelfId], id: documentIds, limit: documentIds.length } }
			})
		);
		return new Set(found.items?.map((document) => document.id));
	}
});

/** The languages of the text of the documents the user sees. */
export const languagesQuery = () => ({
	queryKey: ['documents', 'languages'],
	queryFn: () => bodyOf(api.GET('/documents/languages'))
});

/** The first authors, by sort name, of the documents the user sees whose name holds search. */
export const authorsQuery = (search: string, perPage = 12) => ({
	queryKey: ['documents', 'authors', { search, perPage }],
	queryFn: () =>
		bodyOf(
			api.GET('/documents/authors', {
				params: { query: { q: search || undefined, limit: perPage } }
			})
		)
});

/** An agent of the catalog. */
export const agentQuery = (agentId: string) => ({
	queryKey: ['agents', agentId],
	queryFn: () => bodyOf(api.GET('/agents/{id}', { params: { path: { id: agentId } } }))
});

/** How often a pending profile is asked for again, and for how many times. */
const profilePolling = { interval: 3000, times: 40 };

/**
 * What external sources know of an agent. The first request schedules the
 * lookup and answers pending, so a pending profile is asked for again until
 * it is known, for two minutes at most.
 */
export const agentProfileQuery = (agentId: string) => ({
	queryKey: ['agents', agentId, 'profile'],
	queryFn: () => bodyOf(api.GET('/agents/{id}/profile', { params: { path: { id: agentId } } })),
	refetchInterval: (query: { state: { data?: { status: string }; dataUpdateCount: number } }) =>
		query.state.data?.status === 'pending' && query.state.dataUpdateCount < profilePolling.times
			? profilePolling.interval
			: false
});

/**
 * An agent's portrait, fetched with the token as a blob, as covers are, or
 * null when the agent has none.
 */
export const agentPortraitQuery = (agentId: string) => ({
	queryKey: ['agents', agentId, 'portrait'],
	staleTime: Infinity,
	queryFn: async () => {
		const { data, response } = await api.GET('/agents/{id}/portrait', {
			params: { path: { id: agentId } },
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

/** Every query of a document's annotations starts with this key. */
export const annotationsKey = (documentId: string) => [
	'documents',
	'one',
	documentId,
	'annotations'
];

export type AnnotationFilters = Omit<
	NonNullable<operations['get-documents-by-document-id-annotations']['parameters']['query']>,
	'limit' | 'offset'
>;

const annotationsPage = (
	documentId: string,
	filters: AnnotationFilters,
	limit: number,
	offset: number
) =>
	bodyOf(
		api.GET('/documents/{document_id}/annotations', {
			params: { path: { document_id: documentId }, query: { ...filters, limit, offset } }
		})
	);

/** A page of the annotations of a document that pass the filters. */
export const annotationsQuery = (
	documentId: string,
	filters: AnnotationFilters,
	page = 0,
	perPage = 20
) => ({
	queryKey: [...annotationsKey(documentId), 'list', { filters, page, perPage }],
	queryFn: () => annotationsPage(documentId, filters, perPage, page * perPage)
});

/** How many annotations of a document the user sees: their own and others'. */
export const annotationsSummaryQuery = (documentId: string) => ({
	queryKey: [...annotationsKey(documentId), 'summary'],
	queryFn: () =>
		bodyOf(
			api.GET('/documents/{document_id}/annotations/summary', {
				params: { path: { document_id: documentId } }
			})
		)
});

const mostPerRequest = 100;

/**
 * All of the user's own annotations in the units the reader shows, which only
 * grow with what one person writes in a chapter or a few pages.
 */
export const ownAnnotationsInQuery = (documentId: string, unitIds: string[]) => ({
	queryKey: [...annotationsKey(documentId), 'own-in', unitIds],
	enabled: unitIds.length > 0,
	queryFn: async () => {
		const filters: AnnotationFilters = { owner: 'me', unit_id: unitIds };
		const found = await annotationsPage(documentId, filters, mostPerRequest, 0);
		const items = [...(found.items ?? [])];
		while (items.length < found.total_count) {
			const next = await annotationsPage(documentId, filters, mostPerRequest, items.length);
			if (!next.items?.length) {
				break;
			}
			items.push(...next.items);
		}
		return items;
	}
});

/**
 * The latest annotations of other users in the units the reader shows. A
 * chapter thousands of people annotated shows only these; the panel pages
 * through them all.
 */
export const othersAnnotationsInQuery = (
	documentId: string,
	unitIds: string[],
	enabled: boolean
) => ({
	queryKey: [...annotationsKey(documentId), 'others-in', unitIds],
	enabled: enabled && unitIds.length > 0,
	queryFn: async () =>
		(
			await annotationsPage(
				documentId,
				{ owner: 'others', unit_id: unitIds, sort: 'newest' },
				mostPerRequest,
				0
			)
		).items ?? []
});

/** Every query of the user's annotation collections, and of what is in them, starts with this key. */
export const annotationCollectionsKey = ['annotation-collections'];

export type AnnotationCollectionFilters = Omit<
	NonNullable<operations['get-users-me-annotation-collections']['parameters']['query']>,
	'limit' | 'offset'
>;

/** A page of the user's annotation collections that pass the filters. */
export const annotationCollectionsQuery = (
	filters: AnnotationCollectionFilters = {},
	page = 0,
	perPage = 12
) => ({
	queryKey: [...annotationCollectionsKey, 'list', { filters, page, perPage }],
	queryFn: () =>
		bodyOf(
			api.GET('/users/me/annotation-collections', {
				params: { query: { ...filters, limit: perPage, offset: page * perPage } }
			})
		)
});

/** One of the user's annotation collections. */
export const annotationCollectionQuery = (collectionId: string) => ({
	queryKey: [...annotationCollectionsKey, 'one', collectionId],
	queryFn: () =>
		bodyOf(
			api.GET('/users/me/annotation-collections/{collection_id}', {
				params: { path: { collection_id: collectionId } }
			})
		)
});

/** A page of the passages in a collection, from every document, the last one made first. */
export const collectedAnnotationsQuery = (collectionId: string, page = 0, perPage = 20) => ({
	queryKey: [...annotationCollectionsKey, 'one', collectionId, 'annotations', { page, perPage }],
	queryFn: () =>
		bodyOf(
			api.GET('/users/me/annotation-collections/{collection_id}/annotations', {
				params: {
					path: { collection_id: collectionId },
					query: { limit: perPage, offset: page * perPage }
				}
			})
		)
});

/** How many invitation links a page of a list shows. */
export const invitationsPerPage = 20;

/** One page of the links the user created, newest first. */
export const myInvitationsQuery = (page: number) => ({
	queryKey: ['invitations', 'mine', page],
	queryFn: () =>
		bodyOf(
			api.GET('/users/me/invitations', {
				params: { query: { limit: invitationsPerPage, offset: page * invitationsPerPage } }
			})
		)
});

/** One page of every link that admits someone now, which only the administrator reads. */
export const validInvitationsQuery = (page: number) => ({
	queryKey: ['invitations', 'valid', page],
	queryFn: () =>
		bodyOf(
			api.GET('/invitations', {
				params: { query: { limit: invitationsPerPage, offset: page * invitationsPerPage } }
			})
		)
});

/** How many personal tokens a page of their list shows. */
export const personalTokensPerPage = 20;

/** One page of the user's personal tokens, newest first. */
export const personalTokensQuery = (page: number) => ({
	queryKey: ['personal-tokens', page],
	queryFn: () =>
		bodyOf(
			api.GET('/users/me/personal-tokens', {
				params: {
					query: { limit: personalTokensPerPage, offset: page * personalTokensPerPage }
				}
			})
		)
});
