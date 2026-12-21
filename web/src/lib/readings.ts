import { api, bodyOf } from '#lib/api/client.js';
import { queryClient, readingQuery } from '#lib/api/queries.js';
import type { components } from '#lib/api/schema.js';
import { m } from '#lib/paraglide/messages.js';
import { getLocale } from '#lib/paraglide/runtime.js';

export type Reading = components['schemas']['ReadingDto'];
export type ReadingStatus = NonNullable<Reading['status']>;
export type ReadingChanges = components['schemas']['UpdateReadingRequestBody'];
export type Position = components['schemas']['SavePositionRequestBody'];

export const statuses: ReadingStatus[] = ['want_to_read', 'reading', 'read', 'abandoned'];

export function statusLabel(status: ReadingStatus): string {
	switch (status) {
		case 'want_to_read':
			return m.reading_status_want_to_read();
		case 'reading':
			return m.reading_status_reading();
		case 'read':
			return m.reading_status_read();
		case 'abandoned':
			return m.reading_status_abandoned();
	}
}

/** A rating counts half stars, so 9 is four stars and a half. */
export const maxRating = 10;

export function ratingLabel(rating: number): string {
	return m.rating_stars({
		stars: new Intl.NumberFormat(getLocale(), { maximumFractionDigits: 1 }).format(rating / 2)
	});
}

export function formatProgress(progress: number): string {
	return new Intl.NumberFormat(getLocale(), { style: 'percent', maximumFractionDigits: 0 }).format(
		progress
	);
}

/** Applies a user's choices to their reading, and shows it wherever it appears. */
export async function updateReading(documentId: string, body: ReadingChanges): Promise<Reading> {
	const saved = await bodyOf(
		api.PATCH('/documents/{document_id}/reading', {
			params: { path: { document_id: documentId } },
			body
		})
	);
	showSaved(documentId, saved);
	return saved;
}

export function showSaved(documentId: string, saved: Reading) {
	queryClient.setQueryData(readingQuery(documentId).queryKey, saved);
	queryClient.invalidateQueries({ queryKey: ['documents', 'list'] });
	queryClient.invalidateQueries({ queryKey: ['documents', 'one', documentId], exact: true });
}
