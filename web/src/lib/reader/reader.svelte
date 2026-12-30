<script lang="ts" module>
	import type { Annotation as Highlight } from '#lib/annotations.js';
	export type Flow = 'paged' | 'scrolled';
	export type WheelPaging = 'forward' | 'backward' | 'off';

	/** Where a unit opens: its start, its end, a share of it, or an element. */
	export type Target = 'start' | 'end' | ({ at: number } & TextAnchor) | { fragment: string };

	/** The text at a place, as an EPUB CFI from its document's root and the passage that starts there. */
	export type TextAnchor = { cfi?: string; text?: string };

	/** The user's own highlights of a passage selected: of that very passage, the oldest first, and of a part of it. */
	export type HighlightsOver = { same: Highlight[]; overlapping: Highlight[] };

	/** Where the reader is, as the frame reports it. */
	export type Place = {
		unitId: string;
		index: number;
		/** The unit the screen ends in, another one only when it shows several pages of a fixed layout. */
		lastIndex: number;
		/** How far into the first unit the screen starts, and into the last it ends, from 0 to 1. */
		at: number;
		end: number;
		/** The page shown and how many there are, in the unit or, for a fixed layout, in the book; absent while scrolling. */
		page?: number;
		pages?: number;
	} & TextAnchor;
</script>

<script lang="ts">
	import { onMount, untrack } from 'svelte';
	import { on } from 'svelte/events';
	import type { Book } from './book.js';
	import type { Anchor } from '#lib/components/popup/popup.svelte';
	import type { Annotation, AnnotationTarget } from '#lib/annotations.js';
	import { PopupStack } from '#lib/components/popup/popup-stack.svelte.js';
	import { richParagraphs, type RichNode } from '#lib/rich-text.js';
	import LinkPreview, { type Destination, type Preview } from './link-preview.svelte';
	import {
		colorsOf,
		columnGapOf,
		columnsThatFit,
		fontFamilyOf,
		isDark,
		longestLineOf,
		narrowestColumnOf,
		pageGap,
		pagesThatFit,
		textSizeOf,
		type Typography
	} from './typography.js';
	import { loadTypeface } from './typefaces.js';
	import BookmarkRibbon from './bookmark-ribbon.svelte';
	import MarginNotes, { type PlacedNote } from './margin-notes.svelte';
	import { type NoteSide, widthBeside } from './note-places.js';
	import { pdfjsFile, pdfjsScripts } from './pdfjs.js';
	import { display } from '#lib/display.svelte.js';

	let {
		book,
		flow,
		wheelPaging,
		columnCount,
		typography,
		ahead,
		behind,
		popups,
		annotations,
		marginNotes,
		annotating,
		ribbon,
		userId,
		start,
		title,
		onselect,
		onannotations,
		onreach,
		onbookmarks,
		progress = 0,
		onbookmarkremove,
		onadjust,
		onadjusting,
		onplace,
		onjump,
		onmiddle,
		onerror
	}: {
		book: Book;
		flow: Flow;
		/** Which page turning the wheel down shows while turning pages. */
		wheelPaging: WheelPaging;
		/** How many columns of text, or pages of a fixed layout, show at once, where they fit. */
		columnCount: number;
		/** How the text and the page look; a fixed layout takes only the page's color. */
		typography: Typography;
		/** How many pages the reader fetches beyond the one shown, forward and back. */
		ahead: number;
		behind: number;
		/** Which links show a popup when pointed at. */
		popups: { notes: boolean; links: boolean; externalLinks: boolean };
		/** The annotations of the units near the one shown. */
		annotations: Annotation[];
		/** Whether notes show beside the page, or only in their highlights' popups. */
		marginNotes: boolean;
		/** Whether the user is working on an annotation, over which no note may open. */
		annotating: boolean;
		/** The color of the ribbon that marks a bookmarked page, the cover's. */
		ribbon: string;
		userId: string | undefined;
		start: { unitId?: string; at?: number } & TextAnchor;
		title: string;
		/**
		 * Called with the passage the user selected, where it is and the user's
		 * own highlights of it or of a part of it, and without them once none is.
		 */
		onselect: (target?: AnnotationTarget, anchor?: Anchor, over?: HighlightsOver) => void;
		/**
		 * Called when the user opens an annotation from its note, or those a
		 * click on the text falls on, the one on top first.
		 */
		onannotations: (annotations: Annotation[], anchor: Anchor) => void;
		/** Called once the reader went to an annotation it was asked to reach, with where its passage is on screen. */
		onreach: (annotation: Annotation, anchor?: Anchor) => void;
		/** Called with the bookmarks on screen. */
		onbookmarks: (bookmarks: Annotation[]) => void;
		/** How much of the book is behind the reader, from 0 to 1, shown by the edges of its leaves. */
		progress?: number;
		/** Called when the reader pulls back up the ribbon of the page on screen. */
		onbookmarkremove: (bookmarks: Annotation[]) => void;
		/** Called with the passage a highlight being adjusted marks now, and where it is when on screen. */
		onadjust: (annotationId: string, target: AnnotationTarget, anchor?: Anchor) => void;
		/** Called when the user starts dragging an end of a highlight, and when they let it go. */
		onadjusting: (dragging: boolean) => void;
		onplace: (place: Place) => void;
		/** Called before a link in the book leads elsewhere in it, so the page can keep the place it leaves. */
		onjump: () => void;
		/** Called when the user clicks the middle of a page, or anywhere on the text while scrolling, outside links and highlights; `touch` when a finger did. */
		onmiddle: (touch: boolean) => void;
		onerror: (error: unknown) => void;
	} = $props();

	const colors = $derived(colorsOf(typography));
	const fontFamily = $derived(fontFamilyOf(typography.typeface));
	const textSize = $derived(`${textSizeOf(typography.font_size)}rem`);

	const darkPage = $derived(isDark(colors.background));

	/**
	 * The ink of a highlight, the same mark in every theme (DESIGN.md R113):
	 * ink under the letters, and a line under them for each group more. The
	 * theme chooses only the ink's tone: the plain fill, the soft highlighter of
	 * paper and light and of the reading cabinet, or the paler colored pencil of
	 * the card-catalog desk, a little lighter on a dark page.
	 */
	const marker = $derived.by(() => {
		switch (display.theme) {
			case 'paper':
				return {
					own: darkPage ? '#d6b03c' : '#f0cd5a',
					alpha: darkPage ? '4d' : '61',
					fill: darkPage ? 'rgb(214 176 60 / 0.3)' : 'rgb(240 205 90 / 0.38)'
				};
			case 'cabinet':
				return {
					own: darkPage ? '#d0a840' : '#ecc44f',
					alpha: darkPage ? '4d' : '61',
					fill: darkPage ? 'rgb(208 168 64 / 0.3)' : 'rgb(236 196 79 / 0.4)'
				};
			case 'desk':
				return {
					own: darkPage ? '#c9a23a' : '#d4a52a',
					alpha: darkPage ? '40' : '4a',
					fill: darkPage ? 'rgb(201 162 58 / 0.25)' : 'rgb(212 165 42 / 0.29)'
				};
			default:
				return { own: '#d9a400', alpha: '59', fill: 'rgb(255 200 0 / 0.35)' };
		}
	});

	const tabs = $derived({ material: display.theme, still: display.still });

	// Translucent, so a PDF's page shows through its text layer.
	const highlightColors = $derived(`::highlight(lum-own) { background-color: ${marker.fill}; }
::highlight(lum-others) { background-color: rgb(74 144 194 / 0.25); }
::highlight(lum-emphasized) { background-color: rgb(255 160 0 / 0.55); }`);

	let frame: HTMLIFrameElement | undefined = $state();
	/** The space beside a page that holds a note comfortably, in pixels. */
	const noteRoom = 200;
	const hasNotes = $derived(
		marginNotes && annotations.some(({ motivation, body }) => motivation === 'highlighting' && body)
	);
	let bookWidth = $state(0);
	let areaWidth = $state(0);
	let areaHeight = $state(0);
	// The bench around the book, which the theme sizes; the book fits inside it.
	let inset = $state(0);
	const roomWidth = $derived(Math.max(0, areaWidth - 2 * inset));
	const roomHeight = $derived(Math.max(0, areaHeight - 2 * inset));
	let narrowest = $state(0);
	const typicalPage = $derived(book.typicalPage);
	const columns = $derived.by(() => {
		if (flow !== 'paged') {
			return 1;
		}
		return book.fixed
			? pagesThatFit(
					Math.min(columnCount, Math.max(book.readingOrder.length, 1)),
					{ width: roomWidth, height: roomHeight },
					typicalPage
				)
			: columnsThatFit(columnCount, roomWidth, narrowest);
	});
	let ready = $state(false);
	let current = -1;
	let queued: (() => void) | undefined;
	let markReady = () => {};
	const untilReady = new Promise<void>((resolve) => (markReady = resolve));

	const frameScript = new URL('/reader-frame.js', window.location.origin).href;
	const document = $derived(`<!doctype html>
<html><head><meta charset="utf-8">
<meta http-equiv="Content-Security-Policy" content="default-src 'none'; script-src ${frameScript}${book.fixed ? " blob: 'wasm-unsafe-eval'" : ''}; style-src 'unsafe-inline'; img-src blob: data:; font-src blob: data:; media-src blob:">
<style>@layer defaults, publisher, reader;</style>
<style id="lum-reader"></style>
<script src="${frameScript}"><\/script>
</head><body></body></html>`);

	/**
	 * WebKit stops handing wheel events to a page whose root hides its overflow
	 * once it is scrolled, as turning a page does, so the root scrolls, with no
	 * scrollbar, and leaves no gesture to scroll it.
	 */
	const turnedByScrolling =
		'overflow: auto hidden; scrollbar-width: none; touch-action: pinch-zoom;';

	const PROSE = ':where(body, body *):not(code, kbd, pre, samp, tt, svg, svg *, math, math *)';

	function readerStyles(flow: Flow): string {
		const { margin_inline, margin_block, text_align, hyphenation } = typography;
		// However large the margins chosen, they leave the text most of the screen.
		const side = `min(${margin_inline}px, ${30 / columns}vw)`;
		const edge = `min(${margin_block}px, 35vh)`;
		const layout =
			flow === 'paged'
				? `:root { height: 100vh; box-sizing: border-box; padding: ${edge} ${side}; column-count: ${columns}; column-gap: calc(2 * ${side}); column-fill: auto; ${turnedByScrolling} }`
				: `:root { padding: ${edge} ${side}; overflow-y: auto; ${scrollbar()} }`;
		// Headings are never justified, though the book may center them.
		return `@layer defaults { h1, h2, h3, h4, h5, h6, pre { text-align: start; } }
@layer reader {
:root { --lum-text-align: ${text_align}; font-size: ${textSize}; font-family: ${fontFamily}; text-align: var(--lum-text-align); background: ${colors.background} !important; color: ${colors.text} !important; }
body { margin: 0; }
h1, h2, h3, h4, h5, h6, pre { --lum-text-align: start; }
${proseStyles()}
body * { hyphens: ${hyphenation || text_align === 'justify' ? 'auto' : 'manual'}; }
img, svg, video { max-width: 100%; max-height: calc(100vh - 2 * ${edge}); height: auto; object-fit: contain; break-inside: avoid; }
a { color: inherit; }
${colorStyles()}
${highlightColors}
${layout}
}`;
	}

	// Settings at 0, and the publisher's typeface, leave what the book chose.
	function proseStyles(): string {
		const { typeface, line_height, letter_spacing, word_spacing, paragraph_spacing } = typography;
		const rules = [
			typeface !== 'publisher' && `${PROSE} { font-family: ${fontFamily} !important; }`,
			`${PROSE} { line-height: ${line_height} !important; }`,
			letter_spacing > 0 && `${PROSE} { letter-spacing: ${letter_spacing}em !important; }`,
			word_spacing > 0 && `${PROSE} { word-spacing: ${word_spacing}em !important; }`,
			paragraph_spacing > 0 && `p { margin-block-end: ${paragraph_spacing}em !important; }`
		];
		return rules.filter(Boolean).join('\n');
	}

	// The page is the reader's: whatever holds the whole of a unit, its body and
	// the elements alone in one another, never paints over it. What lies in it
	// keeps the book's own colors, chosen for a light page, so on any other they
	// give way too; an image may be black on nothing, and keeps a white page of
	// its own.
	function colorStyles(): string {
		const light = typography.palette !== 'night' && typography.palette !== 'custom';
		const repainted = light
			? 'body, body > :only-child, body > :only-child > :only-child'
			: 'body, body *';
		const images = isDark(colors.background) ? 'img { background-color: white !important; }' : '';
		return `:where(${repainted}):not(svg, svg *, img) { color: inherit !important; background-color: transparent !important; }
body { background-image: none !important; }
${images}`;
	}

	function scrollbar(): string {
		return `scrollbar-width: thin; scrollbar-color: color-mix(in srgb, ${colors.text} 30%, transparent) transparent;`;
	}

	// Fixed pages fit the screen when turning them, and the screen's width when
	// scrolling, though never past 125% of its size, as PDF.js's automatic
	// zoom does, so a wide screen does not blow a small page up.
	//
	// Pages not turned to keep their size, out of the row, so those close to the
	// screen can be drawn before they show.
	//
	// While there are notes to show, a page alone without room for them on its right
	// moves left by what it lacks, when the space on both sides is enough.
	function fixedStyles(flow: Flow, besideNotes: boolean): string {
		const width =
			flow === 'paged'
				? `min((100vw - ${(columns + 1) * pageGap}px) / ${columns}, (100vh - ${2 * pageGap}px) * var(--width) / var(--height))`
				: `min(100vw - ${2 * pageGap}px, var(--width) * 1.25px)`;
		const room = `calc((100vw - ${width}) / 2)`;
		const shift =
			besideNotes && columns === 1
				? `.lum-page { --room: ${room}; translate: calc(-1 * min(max(0px, ${noteRoom}px - var(--room)), max(0px, (2 * var(--room) - 1rem - ${noteRoom}px) * 1000))); }`
				: '';
		const layout =
			flow === 'paged'
				? `:root { height: 100vh; overflow: hidden; }
.lum-pages { display: flex; justify-content: center; align-items: center; gap: ${pageGap}px; height: 100vh; }
.lum-page { position: absolute; visibility: hidden; flex: none; width: ${width}; }
.lum-page.lum-current { position: relative; visibility: visible; }`
				: `:root { overflow-y: auto; ${scrollbar()} }
.lum-pages { display: flex; flex-direction: column; align-items: center; gap: ${pageGap}px; padding: ${pageGap}px; }
.lum-page { position: relative; width: min(100%, calc(var(--width) * 1.25px)); }`;
		return `@layer reader {
:root { background: ${colors.background}; color: ${colors.text}; }
body { margin: 0; }
.lum-page { aspect-ratio: var(--width) / var(--height); background: white; box-shadow: 0 1px 4px rgb(0 0 0 / 0.2); }
${shift}
${highlightColors}
${layout}
}`;
	}

	function settings() {
		const css = book.fixed ? fixedStyles(flow, hasNotes) : readerStyles(flow);
		const { own, alpha } = marker;
		return { flow, wheelPaging, columns, ahead, behind, css, marker: { own, alpha }, tabs };
	}

	function post(message: Record<string, unknown>) {
		frame?.contentWindow?.postMessage(message, '*');
	}

	function whenReady(work: () => void) {
		if (ready) {
			work();
		} else {
			queued = work;
		}
	}

	async function show(index: number, target: Target) {
		const unit = book.readingOrder[index];
		if (!unit) {
			return;
		}
		try {
			const prepared = await book.prepare(unit);
			await sendTypeface();
			current = index;
			whenReady(() =>
				post({
					type: 'unit',
					id: unit.id,
					...prepared,
					settings: settings(),
					target,
					language: book.publication.language,
					direction: book.publication.direction
				})
			);
		} catch (error) {
			onerror(error);
		}
	}

	const sentTypefaces = new Set<Typography['typeface']>();

	// Without its files, a typeface falls back on the system's, which is still
	// a book to read.
	async function sendTypeface() {
		const { typeface } = typography;
		const faces = await loadTypeface(typeface).catch(() => []);
		await untilReady;
		if (faces.length > 0 && !sentTypefaces.has(typeface)) {
			sentTypefaces.add(typeface);
			post({ type: 'typeface', faces });
		}
	}

	function rolledOnBench(event: WheelEvent) {
		if (event.ctrlKey || scrollsItself(event)) {
			return;
		}
		event.preventDefault();
		const inPixels = event.deltaMode === WheelEvent.DOM_DELTA_PIXEL;
		post({ type: 'wheel', inPixels, deltaX: event.deltaX, deltaY: event.deltaY });
	}

	/** Whether the wheel is over a note too long for its paper, which it scrolls. */
	function scrollsItself({ target }: WheelEvent): boolean {
		const paper = (target as Element).closest('[data-slot="margin-note-paper"]');
		return paper !== null && paper.scrollHeight > paper.clientHeight;
	}

	/** Turns to the next page, or the next unit at the end of one. */
	export function next() {
		post({ type: 'go', direction: 'next' });
	}

	export function previous() {
		post({ type: 'go', direction: 'previous' });
	}

	/** Opens a unit, at an element of it when fragment is given. */
	export function goTo(unitId: string, fragment = '') {
		open(unitId, fragment ? { fragment } : 'start');
	}

	function open(unitId: string, target: Target) {
		const index = book.indexOf(unitId);
		if (index < 0) {
			return;
		}
		if (book.fixed) {
			const at = typeof target === 'object' && 'at' in target ? target.at : 0;
			whenReady(() => post({ type: 'locate', target: { unit: unitId, at } }));
		} else if (index === current) {
			post({ type: 'locate', target });
		} else {
			show(index, target);
		}
	}

	/** Returns to a place the reader was at, as the frame reported it. */
	export function goToPlace(unitId: string, at: number, anchor: TextAnchor = {}) {
		open(unitId, { at, ...anchor });
	}

	/** Takes back the selection, once the passage was dealt with. */
	export function unselect() {
		post({ type: 'unselect' });
	}

	/**
	 * Lets the user stretch or narrow a highlight of their own by dragging its
	 * ends, or no highlight with null. Asking again for the same one puts it
	 * back where it is saved.
	 */
	export function adjust(annotationId: string | null) {
		if (ready) {
			post({ type: 'adjust', id: annotationId });
		}
	}

	/** Moves an end of the highlight being adjusted by a word, earlier (back) or later (forward). */
	export function step(edge: 'start' | 'end', direction: 'back' | 'forward') {
		post({ type: 'adjust-step', edge, direction });
	}

	/** Goes to an annotation's passage and makes it stand out; onreach tells when it is there. */
	export function reach({ id, target }: Annotation) {
		const unit = book.indexOf(target.unit_id);
		if (unit < 0) {
			return;
		}
		const place = {
			unit: target.unit_id,
			at: target.progression,
			cfi: target.cfi,
			text: target.exact
		};
		if (book.fixed || unit === current) {
			whenReady(() => post({ type: 'reveal', id, target: place }));
		} else {
			revealing = { id, target: place };
			open(target.unit_id, place);
		}
	}

	let revealing: { id: string; target: Record<string, unknown> } | undefined;

	/** Closes the previews of links, as Escape does, and says whether one was open. */
	export function closePreviews(): boolean {
		const open = previews.entries.length > 0;
		previews.close();
		return open;
	}

	/**
	 * Keeps the preview of the link that has focus open and moves focus into
	 * it, so its own links can be followed from the keyboard.
	 */
	export function enterPreview(): boolean {
		const level = previews.entries.length - 1;
		const popup = previewElements[level];
		if (level < 0 || !popup) {
			return false;
		}
		previews.lockAll();
		previews.point({ on: 'popup', level });
		const target =
			popup.querySelector<HTMLElement>('[role="link"]') ??
			popup.querySelector<HTMLElement>('[role="tooltip"]');
		target?.setAttribute('tabindex', target.getAttribute('tabindex') ?? '-1');
		target?.focus();
		return true;
	}

	const previewElements = $state<HTMLElement[]>([]);

	/** Makes an annotation's passage stand out, or none with null. */
	export function emphasize(annotationId: string | null) {
		post({ type: 'emphasize', id: annotationId });
	}

	// Only what finds the passages goes to the frame, never what users wrote.
	$effect(() => {
		const sent = annotations.map(({ id, motivation, body, user, target, collections }) => ({
			id,
			unit: target.unit_id,
			bookmark: motivation === 'bookmarking',
			own: user.id === userId,
			colors: (collections ?? []).map(({ color }) => color),
			marked: motivation === 'bookmarking' || !!body,
			cfi: target.cfi ?? '',
			exact: target.exact ?? '',
			prefix: target.prefix ?? '',
			suffix: target.suffix ?? '',
			at: target.progression
		}));
		if (ready) {
			post({ type: 'annotations', annotations: sent });
		}
	});

	type Mark = {
		id: string;
		top: number;
		bottom: number;
		column: number;
		left: number;
		right: number;
	};
	let marks = $state.raw<Mark[]>([]);
	/** The note whose passage the pointer is on, which stands out in the margin. */
	let pointedNote = $state<string | null>(null);

	const marked = $derived(
		marks.flatMap((mark) => {
			const annotation = annotations.find(({ id }) => id === mark.id);
			return annotation ? [{ annotation, ...mark }] : [];
		})
	);
	const bookmarks = $derived(
		marked.flatMap(({ annotation }) =>
			annotation.motivation === 'bookmarking' ? [annotation] : []
		)
	);
	$effect(() => onbookmarks(bookmarks));

	// The frame measures from its own edge, which moves as the area around it
	// changes width.
	const besideBook = $derived((areaWidth - bookWidth) / 2);
	const bookShift = $derived(
		hasNotes && !book.fixed && columns === 1 && 2 * besideBook >= noteRoom
			? Math.max(0, noteRoom - besideBook)
			: 0
	);
	const frameLeft = $derived(besideBook - bookShift);

	// The bookmark hangs from the top of the page beside the text, in the
	// margin, never over it (R22, R29); a fixed layout's pages have no margin
	// of the reader's to hang it in.
	const bookmarkWidth = 28;
	/** The page's margin beside its text, in pixels. */
	const pageMargin = $derived(Math.min(typography.margin_inline, (0.3 * bookWidth) / columns));
	const bookmarkLeft = $derived.by(() => {
		if (book.fixed || bookmarks.length === 0) {
			return undefined;
		}
		const side = pageMargin;
		const room = side + besideBook + bookShift;
		const gap = Math.min(18, (room - bookmarkWidth) / 2);
		return gap >= 4 ? bookWidth - side + gap : undefined;
	});
	const notesByColumn = $derived(
		Array.from({ length: columns }, (_, column) => ({
			side: sideOf(column),
			notes: marked
				.filter((mark) => mark.annotation.motivation !== 'bookmarking' && mark.column === column)
				.map(({ annotation, top, bottom, left, right }): PlacedNote => ({
					annotation,
					top: inset + top,
					bottom: inset + Math.max(top, bottom),
					edge: frameLeft + edgeOf(sideOf(column), left, right)
				}))
		}))
	);

	// As in a printed book, each outer column has its notes in its own margin.
	function sideOf(column: number): NoteSide {
		if (column === columns - 1) {
			return 'right';
		}
		return column === 0 ? 'left' : 'gutter';
	}

	function edgeOf(side: NoteSide, left: number, right: number): number {
		if (side === 'left') {
			return left;
		}
		return side === 'gutter' && book.fixed ? right + pageGap / 2 : right;
	}

	function marksOf(value: unknown): Mark[] {
		return (Array.isArray(value) ? value : []).filter(
			(mark) =>
				typeof mark?.id === 'string' &&
				typeof mark.top === 'number' &&
				typeof mark.bottom === 'number' &&
				typeof mark.column === 'number' &&
				typeof mark.left === 'number' &&
				typeof mark.right === 'number'
		);
	}

	function targetOf(message: Record<string, unknown>): AnnotationTarget | undefined {
		const { unit, at, cfi, exact, prefix, suffix } = message;
		const index = typeof unit === 'string' ? book.indexOf(unit) : -1;
		if (
			index < 0 ||
			typeof at !== 'number' ||
			![cfi, exact, prefix, suffix].every((value) => typeof value === 'string')
		) {
			return undefined;
		}
		return {
			unit_id: unit as string,
			cfi: cfi as string,
			exact: exact as string,
			prefix: prefix as string,
			suffix: suffix as string,
			progression: at,
			total_progression: book.progress(index, at)
		};
	}

	function ownAmong(ids: unknown): Annotation[] {
		return (Array.isArray(ids) ? ids : []).flatMap(
			(id) => annotations.find((each) => each.id === id && each.user.id === userId) ?? []
		);
	}

	function prefetch(index: number | undefined) {
		if (index !== undefined) {
			book.prepare(book.readingOrder[index]).catch(() => {});
		}
	}

	function received(event: MessageEvent) {
		if (!frame || event.source !== frame.contentWindow) {
			return;
		}
		const message = event.data;
		switch (message.type) {
			case 'point': {
				const anchor = anchorOf(message.rect);
				const to = destinationOf(message);
				const unitId = book.readingOrder[current]?.id;
				if (anchor && to && unitId) {
					pointed(0, `frame:${message.id}`, anchor, to, unitId);
				}
				break;
			}
			case 'unpoint':
				// Leaving the link for its preview, from the keyboard, keeps it open.
				if (!globalThis.document.activeElement?.closest('[data-preview]')) {
					previews.point({ on: 'nothing' });
				}
				break;
			case 'revealed': {
				const annotation = annotations.find(({ id }) => id === message.id);
				if (annotation) {
					onreach(annotation, anchorOf(message.rect));
				}
				break;
			}
			case 'summary':
				summarized(message);
				break;
			case 'marks':
				marks = marksOf(message.marks);
				break;
			case 'note-pointed':
				pointedNote = typeof message.id === 'string' ? message.id : null;
				peekAt(pointedNote, anchorOf(message.rect));
				break;
			case 'selected': {
				const target = targetOf(message);
				const anchor = anchorOf(message.rect);
				if (target && anchor) {
					onselect(target, anchor, {
						same: ownAmong(message.same),
						overlapping: ownAmong(message.overlapping)
					});
				}
				break;
			}
			case 'unselected':
				onselect();
				break;
			case 'adjusted': {
				const target = targetOf(message);
				if (typeof message.id === 'string' && target) {
					onadjust(message.id, target, anchorOf(message.rect));
				}
				break;
			}
			case 'adjusting':
				onadjusting(message.active === true);
				break;
			case 'annotation': {
				const ids: unknown[] = Array.isArray(message.ids) ? message.ids : [];
				const opened = ids.flatMap((id) => annotations.find((each) => each.id === id) ?? []);
				const anchor = anchorOf(message.rect);
				if (opened.length > 0 && anchor) {
					onannotations(opened, anchor);
				}
				break;
			}
			case 'middle':
				onmiddle(message.touch === true);
				break;
			case 'ready':
				ready = true;
				markReady();
				queued?.();
				queued = undefined;
				break;
			case 'position': {
				clearTimeout(peekTimer);
				previews.close();
				if (book.fixed) {
					current = book.indexOf(message.unit);
				}
				const unit = book.readingOrder[current];
				if (!unit) {
					break;
				}
				onplace({
					unitId: unit.id,
					index: current,
					lastIndex: book.fixed ? book.indexOf(message.last) : current,
					at: message.at,
					end: message.end,
					page: typeof message.page === 'number' ? message.page : undefined,
					pages: typeof message.pages === 'number' ? message.pages : undefined,
					cfi: message.cfi,
					text: message.text
				});
				if (revealing) {
					post({ type: 'reveal', ...revealing });
					revealing = undefined;
				}
				if (book.fixed) {
					break;
				}
				if (message.left < ahead) {
					prefetch(book.neighbor(current, 1));
				}
				if (message.passed < behind) {
					prefetch(book.neighbor(current, -1));
				}
				break;
			}
			case 'edge': {
				previews.close();
				if (book.fixed) {
					break;
				}
				const step = message.direction === 'next' ? 1 : -1;
				const index = book.neighbor(current, step);
				if (index !== undefined) {
					show(index, step === 1 ? 'start' : 'end');
				}
				break;
			}
			case 'need':
				for (const id of message.ids as string[]) {
					book
						.file(id)
						.then((blob) => post({ type: 'resource', id, blob }))
						.catch(() => post({ type: 'resource', id }));
				}
				break;
			case 'need-pages':
				for (const id of message.ids as string[]) {
					book
						.page(id)
						.then((blob) => post({ type: 'page', id, blob }))
						.catch(() => post({ type: 'page', id }));
				}
				break;
			case 'need-data':
				pdfjsFile(message.kind, message.filename)
					.catch(() => undefined)
					.then((bytes) => post({ type: 'data', request: message.request, bytes }));
				break;
			case 'navigate':
				previews.close();
				onjump();
				goTo(message.unit ?? book.readingOrder[current]?.id ?? '', message.fragment);
				break;
			case 'key':
				window.dispatchEvent(
					new KeyboardEvent('keydown', {
						key: String(message.key),
						ctrlKey: Boolean(message.ctrlKey),
						altKey: Boolean(message.altKey),
						metaKey: Boolean(message.metaKey),
						shiftKey: Boolean(message.shiftKey)
					})
				);
				break;
			case 'open':
				previews.close();
				if (/^(https?|mailto|tel):/i.test(message.href)) {
					window.open(message.href, '_blank', 'noopener,noreferrer');
				}
				break;
		}
	}

	// Popups lock after this long, so the pointer can reach them; see
	// PopupStack.
	const lockDelay = 1500;
	const pointDelay = 350;
	const external = /^(https?|mailto|tel):/i;
	const previews = new PopupStack<Preview>(lockDelay);
	const pending = new Map<
		number,
		{ level: number; opener: unknown; anchor: Anchor; unitId: string }
	>();
	let requests = 0;

	/**
	 * Previews where a link leads, at a level of the popups: 0 for a link in
	 * the book, one deeper than its popup for a link inside a popup.
	 */
	async function pointed(
		level: number,
		opener: unknown,
		anchor: Anchor,
		to: Destination,
		sourceUnitId: string
	) {
		previews.point({ on: 'opener', level, opener });
		if ('href' in to) {
			if (popups.externalLinks) {
				previews.show(level, opener, anchor, { kind: 'external', href: to.href });
			}
			return;
		}
		const unit = book.readingOrder[book.indexOf(to.unit ?? sourceUnitId)];
		if (!unit || !(popups.notes || popups.links)) {
			return;
		}
		const request = ++requests;
		pending.set(request, { level, opener, anchor, unitId: unit.id });
		try {
			// The unit on screen is summarized from the frame's own document.
			const markup =
				unit.id === book.readingOrder[current]?.id ? undefined : await book.markup(unit.id);
			post({
				type: 'summarize',
				request,
				fragment: to.fragment,
				link: to.link,
				markup,
				mediaType: unit.media_type
			});
		} catch {
			pending.delete(request);
		}
	}

	function destinationOf(value: unknown): Destination | undefined {
		if (!value || typeof value !== 'object') {
			return undefined;
		}
		const { unit, fragment, link, href } = value as Record<string, unknown>;
		if (typeof href === 'string') {
			return external.test(href) ? { href } : undefined;
		}
		if (typeof fragment !== 'string' || (unit !== null && typeof unit !== 'string')) {
			return undefined;
		}
		return { unit, fragment, link };
	}

	// The frame reports where the link is inside it; the popup is drawn over
	// the frame, in the window's coordinates.
	function anchorOf(rect: unknown): Anchor | undefined {
		const box = frame?.getBoundingClientRect();
		if (!box || !rect || typeof rect !== 'object') {
			return undefined;
		}
		const { left, top, right, bottom } = rect as Record<string, unknown>;
		if (![left, top, right, bottom].every((value) => typeof value === 'number')) {
			return undefined;
		}
		return {
			left: box.left + (left as number),
			top: box.top + (top as number),
			right: box.left + (right as number),
			bottom: box.top + (bottom as number)
		};
	}

	function summarized(message: Record<string, unknown>) {
		const request = pending.get(message.request as number);
		pending.delete(message.request as number);
		const preview = request && previewOf(message, request.unitId);
		if (request && preview) {
			previews.show(request.level, request.opener, request.anchor, preview);
		}
	}

	function previewOf(message: Record<string, unknown>, unitId: string): Preview | undefined {
		const body = richParagraphs(message.body);
		switch (message.kind) {
			case 'note':
				return popups.notes && body.length ? { kind: 'note', unitId, body } : undefined;
			case 'link': {
				const title = richParagraphs([message.title])[0] ?? [];
				return popups.links && (title.length || body.length)
					? { kind: 'link', unitId, title, body }
					: undefined;
			}
		}
		return undefined;
	}

	let peekTimer: ReturnType<typeof setTimeout> | undefined;

	/**
	 * Shows the note on the passage pointed at, unless it is already written
	 * beside the page or the user is working on an annotation.
	 */
	function peekAt(annotationId: string | null, anchor?: Anchor) {
		clearTimeout(peekTimer);
		const opener = `annotation:${annotationId}`;
		const open = previews.entries[0];
		if (open?.opener === opener) {
			previews.point({ on: 'opener', level: 0, opener });
			return;
		}
		if (open?.content.kind === 'annotation') {
			previews.point({ on: 'nothing' });
		}
		const annotation = annotations.find(({ id }) => id === annotationId);
		if (!annotation?.body || !anchor || annotating || writtenBeside(annotation.id)) {
			return;
		}
		peekTimer = setTimeout(() => {
			previews.point({ on: 'opener', level: 0, opener });
			previews.show(0, opener, anchor, {
				kind: 'annotation',
				annotation,
				own: annotation.user.id === userId
			});
		}, pointDelay);
	}

	function writtenBeside(annotationId: string): boolean {
		return (
			marginNotes &&
			notesByColumn.some(
				({ side, notes }) =>
					notes.some(({ annotation }) => annotation.id === annotationId) &&
					widthBeside(side, Math.max(...notes.map(({ edge }) => edge)), areaWidth) > 0
			)
		);
	}

	$effect(() => {
		if (annotating) {
			clearTimeout(peekTimer);
			untrack(() => previews.close());
		}
	});

	let linkTimer: ReturnType<typeof setTimeout> | undefined;

	function enteredLink(
		level: number,
		node: RichNode & object,
		element: HTMLElement,
		unitId: string
	) {
		const to = destinationOf(node.link);
		previews.point({ on: 'opener', level: level + 1, opener: node });
		clearTimeout(linkTimer);
		if (to) {
			const { left, top, right, bottom } = element.getBoundingClientRect();
			linkTimer = setTimeout(
				() => pointed(level + 1, node, { left, top, right, bottom }, to, unitId),
				pointDelay
			);
		}
	}

	function leftLink(level: number) {
		clearTimeout(linkTimer);
		previews.point({ on: 'popup', level });
	}

	function unitOf(preview: Preview): string {
		return 'unitId' in preview ? preview.unitId : '';
	}

	function followed(node: RichNode & object, unitId: string) {
		const to = destinationOf(node.link);
		previews.close();
		if (!to) {
			return;
		}
		if ('href' in to) {
			window.open(to.href, '_blank', 'noopener,noreferrer');
		} else {
			onjump();
			goTo(to.unit ?? unitId, to.fragment);
		}
	}

	async function showPages() {
		const pages = book.readingOrder.map((unit) => ({
			id: unit.id,
			mediaType: unit.media_type,
			width: unit.width ?? 0,
			height: unit.height ?? 0
		}));
		const known = start.unitId !== undefined && book.indexOf(start.unitId) >= 0;
		const target = known ? { unit: start.unitId, at: start.at ?? 0 } : 'start';
		try {
			const pdf = pages.some((page) => page.mediaType === 'application/pdf');
			const scripts = pdf ? await pdfjsScripts() : {};
			whenReady(() => post({ type: 'pages', pages, settings: settings(), target, ...scripts }));
		} catch (error) {
			onerror(error);
		}
	}

	onMount(() => {
		if (book.fixed) {
			showPages();
			return;
		}
		const index = start.unitId ? book.indexOf(start.unitId) : -1;
		const first = index >= 0 ? index : (book.neighbor(-1, 1) ?? 0);
		show(
			first,
			index >= 0 && start.at !== undefined
				? { at: start.at, cfi: start.cfi, text: start.text }
				: 'start'
		);
	});

	// The first unit opens with the settings in force when it is sent; later
	// changes re-lay it out where the reader is.
	let applied: string | undefined;
	$effect(() => {
		const look = book.fixed ? [hasNotes, colors] : typography;
		const chosen = JSON.stringify([flow, wheelPaging, columns, ahead, behind, look, marker, tabs]);
		if (applied === undefined) {
			applied = chosen;
		} else if (chosen !== applied) {
			applied = chosen;
			if (ready) {
				(book.fixed ? Promise.resolve() : sendTypeface()).then(() =>
					post({ type: 'settings', settings: settings() })
				);
			}
		}
	});
</script>

<svelte:window onmessage={received} />

<div
	class="relative h-full w-full overflow-hidden"
	bind:clientWidth={areaWidth}
	bind:clientHeight={areaHeight}
	{@attach (bench) => on(bench, 'wheel', rolledOnBench, { passive: false })}
>
	<div class="invisible absolute h-0 w-(--book-inset)" bind:clientWidth={inset}></div>
	<div
		data-slot="book"
		data-columns={columns}
		class="absolute inset-x-(--book-inset) inset-y-(--book-inset) mx-auto"
		bind:clientWidth={bookWidth}
		style:translate="{-bookShift}px"
		style:max-width={book.fixed
			? 'none'
			: `calc(${columns} * (${longestLineOf(typography)} + ${columnGapOf(typography)}))`}
		style:font-family={fontFamily}
		style:font-size-adjust="none"
		style:font-size={textSize}
	>
		<div
			class="invisible absolute h-0"
			style:width={narrowestColumnOf(typography)}
			bind:clientWidth={narrowest}
		></div>
		<!-- The edges of the leaves read and still to read, as on an open book's sides (DESIGN.md R113). -->
		<span
			data-slot="leaves"
			data-side="read"
			aria-hidden="true"
			class="pointer-events-none absolute inset-y-1 right-full"
			style:width="{2 + Math.round(8 * progress)}px"
		></span>
		<span
			data-slot="leaves"
			data-side="unread"
			aria-hidden="true"
			class="pointer-events-none absolute inset-y-1 left-full"
			style:width="{2 + Math.round(8 * (1 - progress))}px"
		></span>
		{#if bookmarkLeft !== undefined}
			<BookmarkRibbon {bookmarks} left={bookmarkLeft} {ribbon} onremove={onbookmarkremove} />
		{/if}
		<iframe
			bind:this={frame}
			id="book"
			{title}
			sandbox="allow-scripts"
			srcdoc={document}
			class="block h-full w-full border-0"
			style:background={colors.background}
		></iframe>
	</div>
	{#each marginNotes ? notesByColumn : [] as { side, notes }, column (column)}
		<MarginNotes
			{side}
			{notes}
			width={areaWidth}
			height={areaHeight}
			margin={pageMargin}
			{userId}
			onopen={(annotation, anchor) => onannotations([annotation], anchor)}
			pointed={pointedNote}
			onpeek={peekAt}
			onemphasize={emphasize}
		/>
	{/each}
</div>

{#each previews.entries as entry, level (entry.key)}
	<div
		data-preview
		bind:this={previewElements[level]}
		onfocusin={() => previews.point({ on: 'popup', level })}
		onfocusout={(event) => {
			if (!(event.relatedTarget as Element | null)?.closest('[data-preview]')) {
				previews.point({ on: 'nothing' });
			}
		}}
	>
		<LinkPreview
			preview={entry.content}
			anchor={entry.anchor}
			locked={entry.locked}
			{lockDelay}
			onpointerenter={() => previews.point({ on: 'popup', level })}
			onpointerleave={() => previews.point({ on: 'nothing' })}
			onlinkenter={(node, element) => enteredLink(level, node, element, unitOf(entry.content))}
			onlinkleave={() => leftLink(level)}
			onlinkclick={(node) => followed(node, unitOf(entry.content))}
		/>
	</div>
{/each}
