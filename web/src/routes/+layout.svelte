<script lang="ts">
	import './layout.css';
	import { afterNavigate, beforeNavigate, onNavigate } from '$app/navigation';
	import { QueryClientProvider } from '@tanstack/svelte-query';
	import { Tooltip } from 'bits-ui';
	import { documentQuery, queryClient } from '#lib/api/queries.js';
	import favicon from '#lib/assets/favicon.svg';
	import { bookOpening, endOpening, openBook } from '#lib/book-opening.svelte.js';
	import { moveBook } from '#lib/book-transition.js';
	import LiveRegions from '#lib/components/live-regions.svelte';
	import OpeningBook from '#lib/components/opening-book.svelte';
	import SkipLink from '#lib/components/skip-link.svelte';
	import { followDisplay } from '#lib/display.svelte.js';
	import { focusHeading } from '#lib/focus.js';
	import { m } from '#lib/paraglide/messages.js';
	import { getLocale, getTextDirection } from '#lib/paraglide/runtime.js';
	import type { LayoutProps } from './$types';

	let { children }: LayoutProps = $props();

	followDisplay();

	$effect(() => {
		document.documentElement.lang = getLocale();
		document.documentElement.dir = getTextDirection();
	});

	// Only a new screen moves focus: a change of its filters or of the place
	// in a book keeps it where the user is.
	afterNavigate(({ from, to, type }) => {
		if (type !== 'enter' && from && to && from.url.pathname !== to.url.pathname) {
			focusHeading(() => document.getElementById('content'));
		}
	});

	// A book taken off its shelf leaves its place empty, and goes back to the
	// same place (DESIGN.md R50, R95, R113): its cover moves between the shelf
	// and its own screen. Reduced motion skips it,
	// and so does a book lum takes long to answer about, whose screen would have
	// no cover for the one on the shelf to become.
	const longestWait = 300;

	onNavigate(async (navigation) => {
		const routes = [navigation.from?.route.id ?? '', navigation.to?.route.id ?? ''];
		const book = '/(app)/documents/[document_id]';
		const shelf = (id: string) => id === '/(app)/documents' || id.startsWith('/(app)/shelves');
		if (
			!routes.includes(book) ||
			!routes.some(shelf) ||
			!globalThis.document.startViewTransition ||
			globalThis.document.documentElement.dataset.motion === 'reduce'
		) {
			return;
		}
		const opened = navigation.to?.route.id === book;
		const documentId = (opened ? navigation.to : navigation.from)?.params?.document_id ?? '';
		if (opened && !(await known(documentId))) {
			return;
		}
		return new Promise<void>((resolve) => {
			const moves = moveBook(documentId, async () => {
				resolve();
				await navigation.complete;
			});
			if (!moves) {
				resolve();
			}
		});
	});

	// The book opens on the click, while the reader loads behind it (DESIGN.md R126).
	beforeNavigate(({ from, to, willUnload, complete }) => {
		endOpening();
		const book = '/(app)/documents/[document_id]';
		const documentId = to?.params?.document_id;
		if (
			willUnload ||
			from?.route.id !== book ||
			to?.route.id !== `${book}/read` ||
			!documentId ||
			documentId !== from.params?.document_id ||
			globalThis.document.documentElement.dataset.motion === 'reduce'
		) {
			return;
		}
		openBook(documentId);
		complete.catch(endOpening);
	});

	function known(documentId: string): Promise<boolean> {
		return Promise.race([
			queryClient.ensureQueryData(documentQuery(documentId)).then(
				() => true,
				() => false
			),
			new Promise<boolean>((resolve) => setTimeout(() => resolve(false), longestWait))
		]);
	}
</script>

<svelte:head>
	<link rel="icon" href={favicon} />
</svelte:head>

<SkipLink target="content" label={m.skip_to_content()} />
<QueryClientProvider client={queryClient}>
	<Tooltip.Provider>
		{@render children()}
	</Tooltip.Provider>
</QueryClientProvider>
{#if bookOpening.current}
	{@const { cover, from, paper } = bookOpening.current}
	{#key cover}
		<OpeningBook {cover} {from} {paper} />
	{/key}
{/if}
<LiveRegions />
