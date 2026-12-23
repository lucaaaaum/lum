import { ApiError, api } from '#lib/api/client.js';
import type { components } from '#lib/api/schema.js';

export type Publication = components['schemas']['PublicationDto'];
export type Unit = components['schemas']['UnitDto'];
export type Heading = components['schemas']['HeadingDto'];

/** What the frame needs to show a unit, all fetched with the user's token. */
export type PreparedUnit = {
	markup: string;
	mediaType: string;
	styles: Record<string, string>;
	files: Record<string, Blob>;
};

const resourceReference = /lum:([^"'&)\s]+)/g;

/**
 * A document's publication, with the units and resources already fetched.
 * The browser never loads anything from the book by URL: every part comes
 * through the API, with the token, and is kept for as long as the book is
 * open.
 */
export class Book {
	readonly documentId: string;
	readonly publication: Publication;
	private readonly units = new Map<string, Promise<PreparedUnit>>();
	private readonly markups = new Map<string, Promise<string>>();
	private readonly styleSheets = new Map<string, Promise<string>>();
	private readonly files = new Map<string, Promise<Blob>>();
	private readonly pages = new Map<string, Promise<Blob>>();
	private readonly loadingOf = new Map<string, string>();

	constructor(documentId: string, publication: Publication) {
		this.documentId = documentId;
		this.publication = publication;
		for (const resource of publication.resources ?? []) {
			this.loadingOf.set(resource.id, resource.loading);
		}
	}

	get readingOrder(): Unit[] {
		return this.publication.reading_order ?? [];
	}

	/** Whether every unit keeps the page its author laid out, as a PDF's pages do. */
	get fixed(): boolean {
		return this.publication.layout === 'fixed';
	}

	/** The size of a fixed layout's page of middling width, which a cover or a folded map does not change. */
	get typicalPage(): { width: number; height: number } {
		const sizes = this.readingOrder
			.map(({ width, height }) => ({ width: width || 816, height: height || 1056 }))
			.sort((a, b) => a.width - b.width);
		return sizes[Math.floor(sizes.length / 2)] ?? { width: 816, height: 1056 };
	}

	indexOf(unitId: string): number {
		return this.readingOrder.findIndex((unit) => unit.id === unitId);
	}

	/**
	 * A unit with the stylesheets and fonts it cannot be laid out without,
	 * and every file its styles refer to. Images wait until they come close
	 * to the screen.
	 */
	prepare(unit: Unit): Promise<PreparedUnit> {
		return cached(this.units, unit.id, async () => {
			const markup = await this.markup(unit.id);
			const styles: Record<string, string> = {};
			const eager = (unit.resources ?? []).filter((id) => this.loadingOf.get(id) === 'eager');
			await Promise.all(
				eager
					.filter((id) => this.isStyleSheet(id))
					.map(async (id) => (styles[id] = await this.styleSheet(id)))
			);
			const referenced = new Set([
				...eager.filter((id) => !this.isStyleSheet(id)),
				...referencesIn(markup),
				...Object.values(styles).flatMap(referencesIn)
			]);
			const files: Record<string, Blob> = {};
			await Promise.all(
				[...referenced].map(async (id) => {
					try {
						files[id] = await this.file(id);
					} catch {
						// A missing image or font must not keep the text from showing.
					}
				})
			);
			return { markup, mediaType: unit.media_type, styles, files };
		});
	}

	private isStyleSheet(id: string): boolean {
		return (
			this.publication.resources?.find((resource) => resource.id === id)?.media_type === 'text/css'
		);
	}

	/** A unit's rewritten markup alone, as previews of its passages need it. */
	markup(unitId: string): Promise<string> {
		return cached(this.markups, unitId, () => this.fetchUnit(unitId));
	}

	private fetchUnit(unitId: string): Promise<string> {
		return this.unit(unitId, 'text') as Promise<string>;
	}

	private async unit(unitId: string, parseAs: 'text' | 'blob'): Promise<string | Blob> {
		const { data, response } = await api.GET(
			'/documents/{document_id}/publication/units/{unit_id}',
			{ params: { path: { document_id: this.documentId, unit_id: unitId } }, parseAs }
		);
		if (!response.ok || data === undefined) {
			throw new ApiError(response.status);
		}
		return data as string | Blob;
	}

	/** A fixed-layout unit as it comes, such as a PDF of one page, which the frame draws. */
	page(unitId: string): Promise<Blob> {
		return cached(this.pages, unitId, async () => (await this.unit(unitId, 'blob')) as Blob);
	}

	private styleSheet(id: string): Promise<string> {
		return cached(this.styleSheets, id, async () => (await this.resource(id, 'text')) as string);
	}

	file(id: string): Promise<Blob> {
		return cached(this.files, id, async () => (await this.resource(id, 'blob')) as Blob);
	}

	private async resource(id: string, parseAs: 'text' | 'blob'): Promise<string | Blob> {
		const { data, response } = await api.GET(
			'/documents/{document_id}/publication/resources/{resource_id}',
			{ params: { path: { document_id: this.documentId, resource_id: id } }, parseAs }
		);
		if (!response.ok || data === undefined) {
			throw new ApiError(response.status);
		}
		return data as string | Blob;
	}

	/**
	 * The next unit to read after (or before) the one at index, skipping the
	 * parts read only when something links to them.
	 */
	neighbor(index: number, step: 1 | -1): number | undefined {
		for (let i = index + step; i >= 0 && i < this.readingOrder.length; i += step) {
			if (this.readingOrder[i].linear) {
				return i;
			}
		}
		return undefined;
	}

	/**
	 * How much of the book lies before a place, from the characters of each
	 * unit, so it is known before every unit is loaded. `within` is how far
	 * into the unit at index the place is, from 0 to 1.
	 */
	progress(index: number, within: number): number {
		const lengths = this.readingOrder.map((unit) => Math.max(unit.characters, 1));
		const total = lengths.reduce((sum, length) => sum + length, 0);
		const before = lengths.slice(0, index).reduce((sum, length) => sum + length, 0);
		return total === 0 ? 0 : Math.min(1, (before + within * (lengths[index] ?? 0)) / total);
	}

	/** The entry of the table of contents the unit at index falls under. */
	headingAt(index: number): Heading | undefined {
		let found: Heading | undefined;
		for (const heading of flatten(this.publication.table_of_contents ?? [])) {
			const at = heading.unit_id ? this.indexOf(heading.unit_id) : -1;
			if (
				at >= 0 &&
				at <= index &&
				(found === undefined || at >= this.indexOf(found.unit_id ?? ''))
			) {
				found = heading;
			}
		}
		return found;
	}
}

function cached<T>(
	cache: Map<string, Promise<T>>,
	key: string,
	fetch: () => Promise<T>
): Promise<T> {
	let promise = cache.get(key);
	if (!promise) {
		promise = fetch();
		cache.set(key, promise);
		// A failed request may succeed later; only answers are kept.
		promise.catch(() => cache.delete(key));
	}
	return promise;
}

function referencesIn(text: string): string[] {
	return [...text.matchAll(resourceReference)].map((match) => match[1]);
}

export function flatten(headings: Heading[]): Heading[] {
	return headings.flatMap((heading) => [heading, ...flatten(heading.children ?? [])]);
}
