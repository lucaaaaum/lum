<script lang="ts" module>
	export type Flow = 'paged' | 'scrolled';

	/** Where a unit opens: its start, its end, a share of it, or an element. */
	export type Target = 'start' | 'end' | { at: number } | { fragment: string };

	/** Where the reader is, as the frame reports it. */
	export type Place = {
		unitId: string;
		index: number;
		/** How far into the unit the screen starts and ends, from 0 to 1. */
		at: number;
		end: number;
	};
</script>

<script lang="ts">
	import { onMount } from 'svelte';
	import type { Book } from './book.js';
	import { richParagraphs } from '#lib/rich-text.js';
	import LinkPreview, { type Preview } from './link-preview.svelte';

	let {
		book,
		flow,
		ahead,
		behind,
		popups,
		start,
		title,
		onplace,
		onjump,
		onerror
	}: {
		book: Book;
		flow: Flow;
		/** How many pages the reader fetches beyond the one shown, forward and back. */
		ahead: number;
		behind: number;
		/** Which links show a popup when pointed at. */
		popups: { notes: boolean; links: boolean; externalLinks: boolean };
		start: { unitId?: string; at?: number };
		title: string;
		onplace: (place: Place) => void;
		/** Called before a link in the book leads elsewhere in it, so the page can keep the place it leaves. */
		onjump: () => void;
		onerror: (error: unknown) => void;
	} = $props();

	// The size and colors of the first profile, after the research in
	// ARCHITECTURE.md: the system's serif typeface, lines of at most 60
	// characters, line height 1.5, dark text on a slightly warm background.
	const fontFamily = 'ui-serif, serif';
	const fontSize = '1.125rem';
	const gap = '3rem';
	const background = '#f8f2e6';
	const foreground = '#221e19';

	let frame: HTMLIFrameElement | undefined = $state();
	let ready = false;
	let current = -1;
	let queued: (() => void) | undefined;

	const frameScript = new URL('/reader-frame.js', window.location.origin).href;
	const document = `<!doctype html>
<html><head><meta charset="utf-8">
<meta http-equiv="Content-Security-Policy" content="default-src 'none'; script-src ${frameScript}; style-src 'unsafe-inline'; img-src blob: data:; font-src blob: data:; media-src blob:">
<style>@layer publisher, reader;</style>
<style id="lum-reader"></style>
<script src="${frameScript}"><\/script>
</head><body></body></html>`;

	function readerStyles(flow: Flow): string {
		const layout =
			flow === 'paged'
				? `:root { height: 100vh; box-sizing: border-box; padding: 2rem calc(${gap} / 2); column-count: 1; column-gap: ${gap}; column-fill: auto; overflow: hidden; }`
				: `:root { padding: 2rem calc(${gap} / 2); overflow-y: auto; scrollbar-width: thin; scrollbar-color: rgb(0 0 0 / 0.25) transparent; }`;
		return `@layer reader {
:root { font-size: ${fontSize}; background: ${background}; color: ${foreground}; }
body { margin: 0; }
:where(body, body *):not(code, kbd, pre, samp, tt, svg, svg *, math, math *) { font-family: ${fontFamily} !important; line-height: 1.5 !important; }
body * { hyphens: auto; }
img, svg, video { max-width: 100%; max-height: calc(100vh - 4rem); height: auto; object-fit: contain; break-inside: avoid; }
a { color: inherit; }
${layout}
}`;
	}

	function settings() {
		return { flow, ahead, behind, css: readerStyles(flow) };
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
			current = index;
			whenReady(() => post({ type: 'unit', ...prepared, settings: settings(), target }));
		} catch (error) {
			onerror(error);
		}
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
		if (index === current) {
			post({ type: 'locate', target });
		} else {
			show(index, target);
		}
	}

	/** Returns to a place the reader was at, as the frame reported it. */
	export function goToPlace(unitId: string, at: number) {
		open(unitId, { at });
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
			case 'peek':
				peek(message);
				break;
			case 'preview':
				previewed(message);
				break;
			case 'unpreview':
				closed = Math.max(closed, message.id);
				hideSoon();
				break;
			case 'ready':
				ready = true;
				queued?.();
				queued = undefined;
				break;
			case 'position': {
				hide();
				const unit = book.readingOrder[current];
				if (!unit) {
					break;
				}
				onplace({ unitId: unit.id, index: current, at: message.at, end: message.end });
				if (message.left < ahead) {
					prefetch(book.neighbor(current, 1));
				}
				if (message.passed < behind) {
					prefetch(book.neighbor(current, -1));
				}
				break;
			}
			case 'edge': {
				hide();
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
			case 'navigate':
				hide();
				onjump();
				goTo(message.unit ?? book.readingOrder[current]?.id ?? '', message.fragment);
				break;
			case 'open':
				hide();
				if (/^(https?|mailto|tel):/i.test(message.href)) {
					window.open(message.href, '_blank', 'noopener,noreferrer');
				}
				break;
		}
	}

	let preview: Preview | undefined = $state();
	let closed = 0;
	let hideTimer: ReturnType<typeof setTimeout> | undefined;

	async function peek(message: { id: number; unit: string }) {
		const unit = book.readingOrder[book.indexOf(message.unit)];
		if (!unit || !(popups.notes || popups.links)) {
			return;
		}
		try {
			const markup = await book.markup(unit.id);
			post({ ...message, type: 'peeked', markup, mediaType: unit.media_type });
		} catch {
			// A passage that cannot be fetched is simply not previewed.
		}
	}

	function previewed(message: Record<string, unknown>) {
		const anchor = anchorOf(message.rect);
		if (typeof message.id !== 'number' || message.id <= closed || !anchor) {
			return;
		}
		const shown = previewOf(message, anchor);
		if (shown) {
			clearTimeout(hideTimer);
			preview = shown;
		}
	}

	// The frame reports where the link is inside it; the popup is drawn over
	// the frame, in the window's coordinates.
	function anchorOf(rect: unknown): Preview['anchor'] | undefined {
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

	function previewOf(
		message: Record<string, unknown>,
		anchor: Preview['anchor']
	): Preview | undefined {
		const body = richParagraphs(message.body);
		switch (message.kind) {
			case 'note':
				return popups.notes && body.length ? { anchor, kind: 'note', body } : undefined;
			case 'link': {
				const title = richParagraphs([message.title])[0] ?? [];
				return popups.links && (title.length || body.length)
					? { anchor, kind: 'link', title, body }
					: undefined;
			}
			case 'external':
				return popups.externalLinks &&
					typeof message.href === 'string' &&
					/^(https?|mailto|tel):/i.test(message.href)
					? { anchor, kind: 'external', href: message.href }
					: undefined;
		}
		return undefined;
	}

	// Leaving the link gives the pointer a moment to reach the popup, so a
	// long note can be scrolled.
	function hideSoon() {
		clearTimeout(hideTimer);
		hideTimer = setTimeout(hide, 300);
	}

	function hide() {
		clearTimeout(hideTimer);
		preview = undefined;
	}

	onMount(() => {
		const index = start.unitId ? book.indexOf(start.unitId) : -1;
		const first = index >= 0 ? index : (book.neighbor(-1, 1) ?? 0);
		show(first, index >= 0 && start.at !== undefined ? { at: start.at } : 'start');
	});

	// The first unit opens with the settings in force; later changes re-lay it
	// out where the reader is.
	let applied: string | undefined;
	$effect(() => {
		const chosen = JSON.stringify([flow, ahead, behind]);
		if (applied === undefined) {
			applied = chosen;
		} else if (chosen !== applied) {
			applied = chosen;
			whenReady(() => post({ type: 'settings', settings: settings() }));
		}
	});
</script>

<svelte:window onmessage={received} />

<div
	class="mx-auto h-full w-full"
	style:max-width="calc(60ch + {gap})"
	style:font-family={fontFamily}
	style:font-size={fontSize}
>
	<iframe
		bind:this={frame}
		{title}
		sandbox="allow-scripts"
		srcdoc={document}
		class="block h-full w-full border-0"
		style:background
	></iframe>
</div>

{#if preview}
	<LinkPreview {preview} onpointerenter={() => clearTimeout(hideTimer)} onpointerleave={hideSoon} />
{/if}
