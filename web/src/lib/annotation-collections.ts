import { ApiError, api, bodyOf } from '#lib/api/client.js';
import { annotationCollectionsKey, queryClient } from '#lib/api/queries.js';
import type { components } from '#lib/api/schema.js';
import { titleOf } from '#lib/documents.js';
import { m } from '#lib/paraglide/messages.js';

export type AnnotationCollection = components['schemas']['CollectionDto'];
export type CollectionDraft = components['schemas']['CreateAnnotationCollectionRequestBody'];
export type CollectionChanges = components['schemas']['UpdateAnnotationCollectionRequestBody'];
export type CollectionScope = NonNullable<CollectionChanges['scope']>;

/** The colors offered for a collection; the user may also pick any other. */
export const collectionColors = [
	{ value: '#ffc800', label: m.color_yellow },
	{ value: '#f76b15', label: m.color_orange },
	{ value: '#e5484d', label: m.color_red },
	{ value: '#d6409f', label: m.color_pink },
	{ value: '#8e4ec6', label: m.color_purple },
	{ value: '#3e63dd', label: m.color_blue },
	{ value: '#12a594', label: m.color_teal },
	{ value: '#46a758', label: m.color_green }
];

/** A color to start a new collection with, unlike those of the ones shown while any is left. */
export function unusedColor(shown: { color: string }[]): string {
	const used = new Set(shown.map(({ color }) => color));
	return (collectionColors.find(({ value }) => !used.has(value)) ?? collectionColors[0]).value;
}

export async function createCollection(body: CollectionDraft): Promise<AnnotationCollection> {
	const created = await bodyOf(api.POST('/users/me/annotation-collections', { body }));
	await queryClient.invalidateQueries({ queryKey: [...annotationCollectionsKey, 'list'] });
	return created;
}

export async function updateCollection(
	collectionId: string,
	body: CollectionChanges
): Promise<AnnotationCollection> {
	const saved = await bodyOf(
		api.PATCH('/users/me/annotation-collections/{collection_id}', {
			params: { path: { collection_id: collectionId } },
			body
		})
	);
	await refresh();
	return saved;
}

// Every annotation shows the name and the color of its collection.
function refresh() {
	return Promise.all([
		queryClient.invalidateQueries({ queryKey: annotationCollectionsKey }),
		queryClient.invalidateQueries({
			predicate: ({ queryKey }) => queryKey[0] === 'documents' && queryKey[3] === 'annotations'
		})
	]);
}

export async function deleteCollection(collectionId: string) {
	const { response } = await api.DELETE('/users/me/annotation-collections/{collection_id}', {
		params: { path: { collection_id: collectionId } }
	});
	// One already deleted on another device is gone, as asked.
	if (!response.ok && response.status !== 404) {
		throw new ApiError(response.status);
	}
	queryClient.removeQueries({ queryKey: [...annotationCollectionsKey, 'one', collectionId] });
	await refresh();
}

export type CollectedAnnotation = components['schemas']['CollectedAnnotationDto'];

/** How many highlights a collection holds, in words. */
export function annotationCountOf({ annotation_count: count }: AnnotationCollection): string {
	return count === 0 ? m.collection_no_annotations() : m.collection_annotation_count({ count });
}

/** Which book a collection belongs to alone, in words; nothing for one that spans every book. */
export function bookOf({ document, removed_document }: AnnotationCollection): string | undefined {
	if (document) {
		return m.collection_of_book({ title: titleOf(document) });
	}
	if (removed_document) {
		return m.collection_of_removed_book({ title: removed_document.title ?? m.untitled() });
	}
	return undefined;
}

/** Whether a collection belongs to one book alone, removed from the library or not. */
export function ofOneBook({ document, removed_document }: AnnotationCollection): boolean {
	return document !== undefined || removed_document !== undefined;
}

/**
 * The book a collection that spans every book can be narrowed to: the one its
 * passages are in, or, while it has none, the book being read.
 */
export function narrowTargetOf(
	collection: AnnotationCollection,
	reading?: string
): string | undefined {
	if (ofOneBook(collection)) {
		return undefined;
	}
	return collection.narrowable_to ?? (collection.annotation_count === 0 ? reading : undefined);
}
