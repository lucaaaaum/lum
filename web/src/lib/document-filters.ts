import { resolve } from '$app/paths';
import type { components, operations } from '#lib/api/schema.js';
import { m } from '#lib/paraglide/messages.js';
import { getLocale } from '#lib/paraglide/runtime.js';
import { statusLabel } from '#lib/readings.js';

type ListQuery = NonNullable<operations['get-documents']['parameters']['query']>;

export type StatusFilter = NonNullable<ListQuery['status']>[number];
export type FormatFilter = NonNullable<ListQuery['format']>[number];
export type ReadingFilter = NonNullable<ListQuery['reading']>[number];

/** The filters of the document listing, as the API takes them. */
export type DocumentFilters = {
	q?: string;
	author_id?: string[];
	language?: string[];
	status?: StatusFilter[];
	min_rating?: number;
	shelf_id?: string[];
	format?: FormatFilter[];
	owner?: 'me' | 'others';
	cataloged?: 'true' | 'false';
	reading?: ReadingFilter[];
	hazards?: 'none';
};

const lists = ['author_id', 'language', 'status', 'shelf_id', 'format', 'reading'] as const;

/** Reads the filters kept in the address, so they survive going back and can be shared. */
export function filtersFrom(params: Pick<URLSearchParams, 'get' | 'getAll'>): DocumentFilters {
	const filters: DocumentFilters = {};
	const q = params.get('q')?.trim();
	if (q) {
		filters.q = q;
	}
	for (const key of lists) {
		const values = params.getAll(key).filter(Boolean);
		if (values.length > 0) {
			(filters as Record<string, string[]>)[key] = values;
		}
	}
	const rating = Number(params.get('min_rating'));
	if (rating >= 1 && rating <= 10) {
		filters.min_rating = rating;
	}
	const owner = params.get('owner');
	if (owner === 'me' || owner === 'others') {
		filters.owner = owner;
	}
	const cataloged = params.get('cataloged');
	if (cataloged === 'true' || cataloged === 'false') {
		filters.cataloged = cataloged;
	}
	if (params.get('hazards') === 'none') {
		filters.hazards = 'none';
	}
	return filters;
}

/**
 * The address of the documents screen showing the filters, whole, so a link
 * or a navigation never adds a second `?` of its own.
 */
export function documentsHref(filters: DocumentFilters): string {
	return resolve('/(app)/documents') + searchOf(filters);
}

function searchOf(filters: DocumentFilters): string {
	const params = new URLSearchParams();
	for (const [key, value] of Object.entries(filters)) {
		for (const one of Array.isArray(value) ? value : [value]) {
			if (one !== undefined && one !== '') {
				params.append(key, String(one));
			}
		}
	}
	const search = params.toString();
	return search ? `?${search}` : '';
}

/** Adds a value to a filter that takes several, or takes it away. */
export function toggled<T extends string>(values: T[] | undefined, value: T): T[] | undefined {
	const next = values?.includes(value)
		? values.filter((one) => one !== value)
		: [...(values ?? []), value];
	return next.length > 0 ? next : undefined;
}

export type Chip = { key: string; label: string; without: DocumentFilters };

/**
 * One removable chip per value filtered by, each carrying the filters left
 * once it is removed. The search has none, since its box shows it.
 */
export function chipsOf(
	filters: DocumentFilters,
	names: { authors: Map<string, string>; shelves: Map<string, string> }
): Chip[] {
	const chips: Chip[] = [];
	const listChips = <K extends (typeof lists)[number]>(
		key: K,
		label: (value: string) => string
	) => {
		for (const value of (filters[key] ?? []) as string[]) {
			chips.push({
				key: `${key}:${value}`,
				label: label(value),
				without: { ...filters, [key]: toggled(filters[key] as string[], value) }
			});
		}
	};
	listChips('status', (value) =>
		value === 'none' ? m.filter_status_none() : statusLabel(value as Exclude<StatusFilter, 'none'>)
	);
	if (filters.min_rating) {
		chips.push({
			key: 'min_rating',
			label: m.filter_min_rating_chip({ stars: formatStars(filters.min_rating) }),
			without: { ...filters, min_rating: undefined }
		});
	}
	listChips('shelf_id', (id) => names.shelves.get(id) ?? m.shelf_unknown());
	listChips('author_id', (id) => names.authors.get(id) ?? m.author_unknown());
	listChips('language', languageName);
	listChips('format', (format) => format.toUpperCase());
	listChips('reading', (way) => readingLabel(way as ReadingFilter));
	if (filters.hazards) {
		chips.push({
			key: 'hazards',
			label: m.filter_no_hazards(),
			without: { ...filters, hazards: undefined }
		});
	}
	if (filters.owner) {
		chips.push({
			key: 'owner',
			label: filters.owner === 'me' ? m.filter_owner_me() : m.filter_owner_others(),
			without: { ...filters, owner: undefined }
		});
	}
	if (filters.cataloged) {
		chips.push({
			key: 'cataloged',
			label: filters.cataloged === 'true' ? m.filter_cataloged() : m.filter_uncataloged(),
			without: { ...filters, cataloged: undefined }
		});
	}
	return chips;
}

/** A way of reading as the filters name it, after the W3C's Accessibility Metadata Display Guide. */
export function readingLabel(way: ReadingFilter): string {
	return way === 'without_sight' ? m.filter_reading_without_sight() : m.filter_reading_audio();
}

export function formatStars(halfStars: number): string {
	return new Intl.NumberFormat(getLocale(), { maximumFractionDigits: 1 }).format(halfStars / 2);
}

/** A language's name in the interface's language, from its BCP 47 tag. */
export function languageName(tag: string): string {
	if (tag === 'und') {
		return m.language_undetermined();
	}
	try {
		return new Intl.DisplayNames([getLocale()], { type: 'language' }).of(tag) ?? tag;
	} catch {
		return tag;
	}
}
