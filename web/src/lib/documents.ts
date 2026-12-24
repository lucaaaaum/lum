import { ApiError, api, bodyOf } from '#lib/api/client.js';
import { documentQuery, queryClient } from '#lib/api/queries.js';
import type { components } from '#lib/api/schema.js';
import { m } from '#lib/paraglide/messages.js';
import { getLocale } from '#lib/paraglide/runtime.js';

export type Document = components['schemas']['DocumentDto'];

export type DocumentChanges = Omit<components['schemas']['UpdateDocumentRequestBody'], '$schema'>;

export async function updateDocument(documentId: string, body: DocumentChanges): Promise<Document> {
	const saved = await bodyOf(
		api.PATCH('/documents/{document_id}', { params: { path: { document_id: documentId } }, body })
	);
	queryClient.setQueryData(documentQuery(documentId).queryKey, saved);
	queryClient.invalidateQueries({ queryKey: ['documents', 'list'] });
	return saved;
}

/** Removes a document from the library; everyone's annotations on it are kept. */
export async function removeDocument(documentId: string) {
	const { error, response } = await api.DELETE('/documents/{document_id}', {
		params: { path: { document_id: documentId } }
	});
	// One already removed on another device is gone, as asked.
	if (!response.ok && response.status !== 404) {
		throw new ApiError(response.status, error);
	}
}

/** What names a document, which its summaries carry too. */
type Named = Pick<Document, 'manifestation' | 'original_filename'>;

/** The title a document goes by: its edition's, else the name it was uploaded with. */
export function titleOf(document: Named): string {
	return document.manifestation?.title ?? document.original_filename ?? m.untitled();
}

export function authorsOf(document: Named): string {
	return namesOf(document.manifestation?.authors?.map((author) => author.name) ?? []);
}

/** The authors of a document, each with the id that links to their screen. */
export function authorListOf(document: Named): { id: string; name: string }[] {
	return document.manifestation?.authors ?? [];
}

export function namesOf(names: string[]): string {
	return new Intl.ListFormat(getLocale(), { type: 'conjunction' }).format(names);
}

const formats: Record<string, string> = {
	'application/epub+zip': 'EPUB',
	'application/pdf': 'PDF'
};

export function formatOf(document: Document): string {
	return formats[document.file.media_type] ?? document.file.media_type;
}

const sizeUnits = ['byte', 'kilobyte', 'megabyte', 'gigabyte'] as const;

export function formatSize(bytes: number): string {
	let unit = 0;
	let value = bytes;
	while (value >= 1000 && unit < sizeUnits.length - 1) {
		value /= 1000;
		unit++;
	}
	return new Intl.NumberFormat(getLocale(), {
		style: 'unit',
		unit: sizeUnits[unit],
		unitDisplay: 'short',
		maximumFractionDigits: unit === 0 ? 0 : 1
	}).format(value);
}

export function formatDate(timestamp: string): string {
	return new Intl.DateTimeFormat(getLocale(), { dateStyle: 'medium' }).format(new Date(timestamp));
}

/**
 * Saves a document's whole file under the name lum gives it. The request
 * needs the bearer token, which a plain link cannot send, so the file is
 * fetched first and then handed to the browser.
 */
export async function download(document: Document) {
	const { data, response } = await api.GET('/documents/{document_id}/file/download', {
		params: { path: { document_id: document.id } },
		parseAs: 'blob'
	});
	if (!response.ok || !data) {
		throw new ApiError(response.status);
	}
	const link = window.document.createElement('a');
	link.href = URL.createObjectURL(data);
	link.download = fileNameOf(response) ?? titleOf(document);
	link.click();
	setTimeout(() => URL.revokeObjectURL(link.href));
}

/** The formats an export of annotations is written in. */
export type ExportFormat = 'markdown' | 'json-ld';

/**
 * Saves the user's own highlights, notes and bookmarks, of one book or of
 * all, fetched with the token as a download is.
 */
export async function exportAnnotations(format: ExportFormat, documentId?: string) {
	const { data, response } = await api.GET('/users/me/annotations/export', {
		params: { query: { format, document_id: documentId } },
		parseAs: 'blob'
	});
	if (!response.ok || !data) {
		throw new ApiError(response.status);
	}
	const link = window.document.createElement('a');
	link.href = URL.createObjectURL(data);
	link.download = fileNameOf(response) ?? `lum${format === 'json-ld' ? '.jsonld' : '.md'}`;
	link.click();
	setTimeout(() => URL.revokeObjectURL(link.href));
}

// RFC 6266: filename* carries the UTF-8 name (RFC 8187), filename an ASCII
// fallback.
function fileNameOf(response: Response): string | undefined {
	const disposition = response.headers.get('Content-Disposition') ?? '';
	const encoded = /filename\*=UTF-8''([^;]+)/i.exec(disposition);
	if (encoded) {
		return decodeURIComponent(encoded[1]);
	}
	return /filename="([^"]*)"/i.exec(disposition)?.[1];
}
