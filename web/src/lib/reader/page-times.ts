import { api, bodyOf } from '#lib/api/client.js';
import type { PageTime } from './book-map.js';

/** The most pages one request covers, as the server takes them. */
const PAGES_PER_REQUEST = 1000;

export const pageTimesKey = (documentId: string) => ['documents', 'one', documentId, 'page-times'];

/** The time the signed-in user spent on each page of a book, asked a range of pages at a time. */
export const pageTimesQuery = (documentId: string, pages: number) => ({
	queryKey: [...pageTimesKey(documentId), pages],
	queryFn: async () => {
		const times = new Map<number, PageTime>();
		for (let first = 0; first < Math.max(pages, 1); first += PAGES_PER_REQUEST) {
			const { items } = await bodyOf(
				api.GET('/documents/{document_id}/reading/page-times', {
					params: {
						path: { document_id: documentId },
						query: { first, count: PAGES_PER_REQUEST }
					}
				})
			);
			for (const time of items ?? []) {
				times.set(time.page, time);
			}
		}
		return times;
	}
});
