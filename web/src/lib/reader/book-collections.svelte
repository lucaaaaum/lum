<script lang="ts">
	import SteadyLabel from '#lib/components/steady-label.svelte';
	import { announced } from '#lib/announcer.svelte.js';
	import { Pencil, Plus, Trash2 } from '@lucide/svelte';
	import { createQuery, keepPreviousData } from '@tanstack/svelte-query';
	import {
		type AnnotationCollection,
		type CollectionScope,
		annotationCountOf
	} from '#lib/annotation-collections.js';
	import { describe } from '#lib/api/errors.js';
	import { annotationCollectionsQuery } from '#lib/api/queries.js';
	import CollectionDot from '#lib/components/collection-dot.svelte';
	import CollectionForm from '#lib/components/collection-form.svelte';
	import CollectionRemoval from '#lib/components/collection-removal.svelte';
	import Pagination from '#lib/components/pagination.svelte';
	import { Button } from '#lib/components/ui/button/index.js';
	import { m } from '#lib/paraglide/messages.js';

	let {
		documentId,
		instance,
		onshow
	}: {
		documentId: string;
		instance: string;
		/** Called to show the highlights of a collection in this book. */
		onshow: (collection: AnnotationCollection) => void;
	} = $props();

	const perPage = 10;
	let ownPage = $state(0);
	let widePage = $state(0);
	const own = createQuery(() => ({
		...annotationCollectionsQuery(
			{ usable_in: documentId, scope: 'one_document' satisfies CollectionScope },
			ownPage,
			perPage
		),
		placeholderData: keepPreviousData
	}));
	const wide = createQuery(() => ({
		...annotationCollectionsQuery(
			{ document_id: documentId, scope: 'every_document' satisfies CollectionScope },
			widePage,
			perPage
		),
		placeholderData: keepPreviousData
	}));

	let creating = $state(false);
	let editing = $state<AnnotationCollection>();
	let editingOpen = $state(false);
	let deleting = $state<AnnotationCollection>();
	let deletingOpen = $state(false);

	function edit(collection: AnnotationCollection) {
		editing = collection;
		editingOpen = true;
	}

	function remove(collection: AnnotationCollection) {
		deleting = collection;
		deletingOpen = true;
	}
</script>

{#snippet rows(listed: typeof own, empty: string, page: number, setPage: (page: number) => void)}
	{#if listed.error}
		<p class="text-destructive" {@attach announced('assertive')}>
			{describe(listed.error, instance)}
		</p>
	{:else if listed.data?.total_count === 0}
		<p class="text-muted-foreground">{empty}</p>
	{:else}
		<ul class="grid gap-1">
			{#each listed.data?.items ?? [] as collection (collection.id)}
				<li class="flex items-center gap-1">
					<button
						class="flex min-w-0 flex-1 items-center gap-2 rounded-md px-2 py-1.5 text-left hover:bg-accent"
						onclick={() => onshow(collection)}
					>
						<CollectionDot color={collection.color} />
						<span class="min-w-0 flex-1 truncate">{collection.name}</span>
						<span class="shrink-0 text-xs text-muted-foreground">
							{annotationCountOf(collection)}
						</span>
					</button>
					<button
						class="rounded p-1.5 text-muted-foreground hover:bg-accent hover:text-foreground"
						aria-label={m.collection_edit_named({ name: collection.name })}
						onclick={() => edit(collection)}
					>
						<Pencil class="size-4" aria-hidden="true" />
					</button>
					<button
						class="rounded p-1.5 text-muted-foreground hover:bg-accent hover:text-destructive"
						aria-label={m.collection_delete_named({ name: collection.name })}
						onclick={() => remove(collection)}
					>
						<Trash2 class="size-4" aria-hidden="true" />
					</button>
				</li>
			{/each}
		</ul>
		<div class="mt-2">
			<Pagination
				bind:page={() => page, setPage}
				pages={Math.ceil((listed.data?.total_count ?? 0) / perPage)}
			/>
		</div>
	{/if}
{/snippet}

<section class="grid gap-2" aria-labelledby="book-collections-own">
	<div class="flex items-center justify-between gap-2">
		<h3 id="book-collections-own" class="font-medium">{m.collections_of_this_book()}</h3>
		<Button variant="outline" size="sm" onclick={() => (creating = true)}>
			<Plus /><SteadyLabel label={m.collection_new()} />
		</Button>
	</div>
	{@render rows(own, m.collections_of_this_book_empty(), ownPage, (page) => (ownPage = page))}
</section>

<section class="grid gap-2" aria-labelledby="book-collections-wide">
	<h3 id="book-collections-wide" class="font-medium">{m.collections_of_every_book_here()}</h3>
	{@render rows(
		wide,
		m.collections_of_every_book_here_empty(),
		widePage,
		(page) => (widePage = page)
	)}
</section>

<CollectionForm
	bind:open={creating}
	others={own.data?.items ?? []}
	{documentId}
	startOfBook
	{instance}
/>
{#if editing}
	<CollectionForm bind:open={editingOpen} collection={editing} {documentId} {instance} />
{/if}
{#if deleting}
	<CollectionRemoval bind:open={deletingOpen} collection={deleting} {instance} />
{/if}
