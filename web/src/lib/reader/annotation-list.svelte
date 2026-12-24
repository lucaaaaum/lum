<script lang="ts">
	import { announced } from '#lib/announcer.svelte.js';
	import { Globe, Pencil } from '@lucide/svelte';
	import { createQuery, keepPreviousData } from '@tanstack/svelte-query';
	import type { Annotation } from '#lib/annotations.js';
	import { describe } from '#lib/api/errors.js';
	import { type AnnotationFilters, annotationsQuery } from '#lib/api/queries.js';
	import CollectionDot from '#lib/components/collection-dot.svelte';
	import Markdown from '#lib/components/markdown.svelte';
	import Pagination from '#lib/components/pagination.svelte';
	import { formatDate } from '#lib/documents.js';
	import { m } from '#lib/paraglide/messages.js';
	import { formatProgress } from '#lib/readings.js';
	import AnnotationForm from './annotation-form.svelte';
	import type { Book } from './book.js';

	let {
		book,
		filters,
		empty,
		userId,
		shareable,
		instance,
		onopen
	}: {
		book: Book;
		filters: AnnotationFilters;
		/** What to say when there is none. */
		empty: string;
		userId: string | undefined;
		shareable: boolean;
		instance: string;
		/** Called to show an annotation's place in the book. */
		onopen: (annotation: Annotation) => void;
	} = $props();

	const perPage = 20;
	let page = $state(0);
	let editing = $state<string | undefined>();

	const listed = createQuery(() => ({
		...annotationsQuery(book.documentId, filters, page, perPage),
		placeholderData: keepPreviousData
	}));
	const pages = $derived(Math.ceil((listed.data?.total_count ?? 0) / perPage));

	$effect(() => {
		JSON.stringify(filters);
		page = 0;
	});

	// Deleting the last annotation of the last page leaves that page empty.
	$effect(() => {
		if (listed.data && page > 0 && page >= pages) {
			page = Math.max(0, pages - 1);
		}
	});

	function placeOf({ target }: Annotation): string {
		const heading = book.headingAt(book.indexOf(target.unit_id))?.title;
		const progress = formatProgress(target.total_progression);
		return heading ? `${heading} · ${progress}` : progress;
	}
</script>

{#if listed.error}
	<p class="text-destructive" {@attach announced('assertive')}>
		{describe(listed.error, instance)}
	</p>
{:else if listed.data?.total_count === 0}
	<p class="text-muted-foreground">{empty}</p>
{:else}
	<ul class="grid gap-4">
		{#each listed.data?.items ?? [] as annotation (annotation.id)}
			{@const own = annotation.user.id === userId}
			{@const bookmark = annotation.motivation === 'bookmarking'}
			<li data-slot="annotation-card" class="grid gap-1.5 rounded-md p-1.5">
				<div class="flex items-start gap-1">
					<button
						class="min-w-0 flex-1 rounded-md px-2 py-1 text-left hover:bg-accent"
						onclick={() => onopen(annotation)}
					>
						<span class="block text-xs text-muted-foreground">{placeOf(annotation)}</span>
						{#if bookmark && annotation.body}
							<span class="block font-medium break-words">{annotation.body}</span>
						{/if}
						{#if annotation.target.exact}
							<span
								class={[
									'mt-1 line-clamp-4 font-serif break-words',
									bookmark
										? 'text-muted-foreground'
										: own
											? 'border-s-2 border-[#d9a400] ps-2'
											: 'border-s-2 border-[#4a90c2] ps-2'
								]}
								style:border-color={annotation.collections?.[0]?.color}
							>
								{annotation.target.exact}
							</span>
						{/if}
					</button>
					{#if own && editing !== annotation.id}
						<button
							class="rounded p-1.5 text-muted-foreground hover:bg-accent hover:text-foreground"
							aria-label={bookmark ? m.bookmark_edit() : m.annotation_edit()}
							onclick={() => (editing = annotation.id)}
						>
							<Pencil class="size-4" aria-hidden="true" />
						</button>
					{/if}
				</div>
				{#if editing === annotation.id}
					<div class="rounded-md border p-3">
						<AnnotationForm
							documentId={book.documentId}
							{annotation}
							{shareable}
							defaultVisibility={annotation.visibility}
							{instance}
							onclose={() => (editing = undefined)}
						/>
					</div>
				{:else}
					{#if annotation.body && !bookmark}
						<div class="px-2"><Markdown source={annotation.body} /></div>
					{/if}
					<p class="flex items-center gap-1.5 px-2 text-xs text-muted-foreground">
						{#if !own}
							<span>{annotation.user.name || annotation.user.username} ·</span>
						{:else if shareable && annotation.visibility === 'public'}
							<Globe class="size-3" role="img" aria-label={m.annotation_public()} />
						{/if}
						{formatDate(annotation.created_at)}
						{#each annotation.collections ?? [] as collection (collection.id)}
							<span aria-hidden="true">·</span>
							<CollectionDot color={collection.color} />
							<span class="min-w-0 truncate">{collection.name}</span>
						{/each}
					</p>
				{/if}
			</li>
		{/each}
	</ul>
	<div class="mt-4"><Pagination bind:page {pages} /></div>
{/if}
