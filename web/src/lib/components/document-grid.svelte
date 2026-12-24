<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { roving } from '#lib/roving.js';
	import { ariaKeys, shortcut } from '#lib/shortcuts.svelte.js';
	import { Lock } from '@lucide/svelte';
	import DocumentCover from '#lib/components/document-cover.svelte';
	import ReadingSummary from '#lib/components/reading-summary.svelte';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import AuthorLinks from '#lib/components/author-links.svelte';
	import { type Document, authorListOf, formatOf, titleOf } from '#lib/documents.js';
	import { m } from '#lib/paraglide/messages.js';

	let { documents }: { documents: Document[] } = $props();

	// Reads the document whose card has focus.
	$effect(() =>
		shortcut('read', () => {
			const card = (document.activeElement as HTMLElement | null)?.closest<HTMLElement>(
				'[data-document]'
			);
			if (card?.dataset.document) {
				goto(
					resolve('/(app)/documents/[document_id]/read', { document_id: card.dataset.document })
				);
			}
		})
	);
</script>

<ul
	class="grid grid-cols-2 gap-x-4 gap-y-6 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5"
	{@attach roving('a[data-document]')}
>
	{#each documents as document (document.id)}
		{@const authors = authorListOf(document)}
		<li class="group relative grid gap-2">
			<div data-slot="cover-stand" class="relative">
				<DocumentCover
					{document}
					class="transition-transform group-hover:-translate-y-0.5 group-hover:shadow-md"
				/>
				<div class="absolute top-1.5 right-1.5 flex items-center gap-1">
					{#if document.visibility === 'private'}
						<span class="rounded-full bg-background/80 p-1 backdrop-blur-sm opaque:bg-background">
							<Lock class="size-3" aria-label={m.visibility_private()} />
						</span>
					{/if}
					{#if !document.readable}
						<Badge
							variant="secondary"
							class="bg-background/80 backdrop-blur-sm opaque:bg-background"
						>
							{formatOf(document)}
						</Badge>
					{/if}
				</div>
			</div>
			<div data-slot="document-label" class="grid gap-0.5">
				<!-- The title's link stretches over the whole card, so the cover opens the
				document too, while the authors' links sit above it. -->
				<a
					href={resolve('/(app)/documents/[document_id]', { document_id: document.id })}
					data-document={document.id}
					data-slot="document-title"
					aria-keyshortcuts={ariaKeys('read')}
					class="line-clamp-2 min-h-6 rounded-sm text-sm leading-snug font-medium break-words outline-offset-4 after:absolute after:inset-0 after:rounded-md"
				>
					{titleOf(document)}
				</a>
				{#if authors.length > 0}
					<p class="relative z-10 line-clamp-1 text-xs leading-6 break-words text-muted-foreground">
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
