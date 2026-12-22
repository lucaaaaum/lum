import { ApiError, api, bodyOf } from '#lib/api/client.js';
import { annotationsKey, queryClient } from '#lib/api/queries.js';
import type { components } from '#lib/api/schema.js';

export type Annotation = components['schemas']['AnnotationDto'];
export type AnnotationTarget = components['schemas']['TargetDto'];
export type NewAnnotation = components['schemas']['CreateAnnotationRequestBody'];
export type AnnotationChanges = components['schemas']['UpdateAnnotationRequestBody'];

/** The most characters the API takes in a note, and in a passage. */
export const maxNoteLength = 10_000;
export const maxPassageLength = 10_000;

export async function createAnnotation(
	documentId: string,
	body: NewAnnotation
): Promise<Annotation> {
	const created = await bodyOf(
		api.POST('/documents/{document_id}/annotations', {
			params: { path: { document_id: documentId } },
			body
		})
	);
	await refresh(documentId);
	return created;
}

function refresh(documentId: string) {
	return queryClient.invalidateQueries({ queryKey: annotationsKey(documentId) });
}

export async function updateAnnotation(
	documentId: string,
	annotationId: string,
	body: AnnotationChanges
): Promise<Annotation> {
	const saved = await bodyOf(
		api.PATCH('/documents/{document_id}/annotations/{annotation_id}', {
			params: { path: { document_id: documentId, annotation_id: annotationId } },
			body
		})
	);
	await refresh(documentId);
	return saved;
}

export async function deleteAnnotation(documentId: string, annotationId: string) {
	const { response } = await api.DELETE('/documents/{document_id}/annotations/{annotation_id}', {
		params: { path: { document_id: documentId, annotation_id: annotationId } }
	});
	// One already deleted on another device is gone, as asked.
	if (!response.ok && response.status !== 404) {
		throw new ApiError(response.status);
	}
	await refresh(documentId);
}
