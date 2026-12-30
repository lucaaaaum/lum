<script lang="ts">
	import type { Attachment } from 'svelte/attachments';
	import { createQuery } from '@tanstack/svelte-query';
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { roving } from '#lib/roving.js';
	import { ariaKeys, shortcut } from '#lib/shortcuts.svelte.js';
	import { Lock } from '@lucide/svelte';
	import {
		documentQuery,
		publicationQuery,
		queryClient,
		readerProfilesQuery
	} from '#lib/api/queries.js';
	import StandingBook from '#lib/components/standing-book.svelte';
	import ReadingSummary from '#lib/components/reading-summary.svelte';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import AuthorLinks from '#lib/components/author-links.svelte';
	import { type Document, authorListOf, formatOf, titleOf } from '#lib/documents.js';
	import { m } from '#lib/paraglide/messages.js';

	let { documents }: { documents: Document[] } = $props();

	// A book opens into pages of the color this device reads on.
	createQuery(readerProfilesQuery);

	// Each row of books stands on one shelf that runs the width of the case,
	// so the first book of a row carries the board for all of them.
	let columns = $state(1);
	const countColumns: Attachment<HTMLElement> = (list) => {
		const observer = new ResizeObserver(() => {
			columns = getComputedStyle(list).gridTemplateColumns.split(' ').length;
		});
		observer.observe(list);
		return () => observer.disconnect();
	};

	/** Where a book's cover leads: to its text, or to its own screen when lum cannot show it. */
	function opens({ id, readable }: Document): string {
		return readable
			? resolve('/(app)/documents/[document_id]/read', { document_id: id })
			: resolve('/(app)/documents/[document_id]', { document_id: id });
	}

	function prepare({ id, readable }: Document) {
		if (readable) {
			queryClient.prefetchQuery(publicationQuery(id));
		} else {
			queryClient.prefetchQuery(documentQuery(id));
		}
	}

	// Reads the document whose card has focus.
	$effect(() =>
		shortcut('read', () => {
			const card = (document.activeElement as HTMLElement | null)?.closest<HTMLElement>(
				'[data-document]'
			);
			const focused = documents.find(({ id }) => id === card?.dataset.document);
			if (focused) {
				goto(opens(focused));
			}
		})
	);
</script>

<ul
	class="grid grid-cols-2 gap-x-4 gap-y-6 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5"
	{@attach roving('a[data-document]')}
	{@attach countColumns}
>
	{#each documents as document, index (document.id)}
		{@const authors = authorListOf(document)}
		<li data-slot="book-card" class="relative grid content-start gap-2">
			<div data-slot="cover-stand" class="group relative">
				{#if index % columns === 0}
					<span
						data-slot="shelf-board"
						aria-hidden="true"
						class="pointer-events-none absolute top-full -left-[100vw] w-[300vw]"
					></span>
				{/if}
				<StandingBook {document}>
					<div class="absolute top-1.5 right-1.5 flex items-center gap-1">
						{#if document.visibility === 'private'}
							<span class="rounded-full bg-background/90 p-1 opaque:bg-background">
								<Lock class="size-3" aria-label={m.visibility_private()} />
							</span>
						{/if}
						{#if !document.readable}
							<Badge variant="secondary" class="bg-background/90 opaque:bg-background">
								{formatOf(document)}
							</Badge>
						{/if}
					</div>
				</StandingBook>
				<a
					href={opens(document)}
					data-slot="cover-link"
					onpointerdown={() => prepare(document)}
					aria-label={document.readable ? m.read_book({ title: titleOf(document) }) : undefined}
					aria-hidden={document.readable ? undefined : true}
					tabindex="-1"
					class="absolute inset-0 rounded-md"
				></a>
			</div>
			<div data-slot="document-label" class="grid gap-0.5">
				<a
					href={resolve('/(app)/documents/[document_id]', { document_id: document.id })}
					data-document={document.id}
					data-slot="document-title"
					onpointerdown={() => queryClient.prefetchQuery(documentQuery(document.id))}
					aria-keyshortcuts={ariaKeys('read')}
					class="line-clamp-2 min-h-[2lh] rounded-sm text-sm leading-snug font-medium break-words outline-offset-4 hover:underline"
				>
					{titleOf(document)}
				</a>
				{#if authors.length > 0}
					<p class="line-clamp-1 text-xs leading-6 break-words text-muted-foreground">
						<AuthorLinks {authors} class="py-1 hover:text-foreground" />
					</p>
				{/if}
				{#if document.reading}
					<ReadingSummary reading={document.reading} />
				{/if}
			</div>
		</li>
	{/each}
</ul>
