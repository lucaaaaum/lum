import { api, bodyOf } from '#lib/api/client.js';
import { today } from '#lib/days.js';
import { queryClient, readingQuery } from '#lib/api/queries.js';
import type { components } from '#lib/api/schema.js';
import { m } from '#lib/paraglide/messages.js';
import { getLocale } from '#lib/paraglide/runtime.js';

export type Reading = components['schemas']['ReadingDto'];
export type ReadingStatus = NonNullable<Reading['status']>;
export type ReadingChanges = components['schemas']['UpdateReadingRequestBody'];
export type ReadThrough = components['schemas']['ReadThroughDto'];
/** Either day of a read-through. */
export type ReadThroughEnd = 'started_on' | 'finished_on';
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
			body: { ...body, today: today() }
		})
	);
	showSaved(documentId, saved);
	return saved;
}

export function showSaved(documentId: string, saved: Reading) {
	queryClient.setQueryData(readingQuery(documentId).queryKey, saved);
	queryClient.invalidateQueries({ queryKey: ['documents', 'one', documentId, 'read-throughs'] });
	queryClient.invalidateQueries({ queryKey: ['documents', 'list'] });
	queryClient.invalidateQueries({ queryKey: ['documents', 'one', documentId], exact: true });
}

/** Changes one day of a read-through, or takes it away when given none; one left with no day goes with it. */
export async function correctReadThrough(
	documentId: string,
	readThrough: ReadThrough,
	end: ReadThroughEnd,
	day: string
) {
	const other = end === 'started_on' ? readThrough.finished_on : readThrough.started_on;
	const path = { document_id: documentId, read_through_id: readThrough.id };
	const address = '/documents/{document_id}/reading/read-throughs/{read_through_id}';
	if (day || other) {
		await bodyOf(
			api.PATCH(address, { params: { path }, body: day ? { [end]: day } : { clear: [end] } })
		);
	} else {
		await bodyOf(api.DELETE(address, { params: { path } }));
	}
	await queryClient.invalidateQueries({
		queryKey: ['documents', 'one', documentId, 'read-throughs']
	});
}
