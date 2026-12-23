<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { page as currentPage } from '$app/state';
	import { createMutation, createQuery, keepPreviousData } from '@tanstack/svelte-query';
	import { BookOpen, ChevronLeft, Pencil, Trash2 } from '@lucide/svelte';
	import {
		type CollectedAnnotation,
		annotationCountOf,
		bookOf,
		deleteCollection
	} from '#lib/annotation-collections.js';
	import { placeInBook } from '#lib/annotations.js';
	import { describe } from '#lib/api/errors.js';
	import {
		annotationCollectionQuery,
		collectedAnnotationsQuery,
		serverQuery
	} from '#lib/api/queries.js';
	import CollectionDot from '#lib/components/collection-dot.svelte';
	import CollectionForm from '#lib/components/collection-form.svelte';
	import Markdown from '#lib/components/markdown.svelte';
	import Pagination from '#lib/components/pagination.svelte';
	import * as Alert from '#lib/components/ui/alert/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Dialog from '#lib/components/ui/dialog/index.js';
	import { authorsOf, formatDate, namesOf, titleOf } from '#lib/documents.js';
	import { m } from '#lib/paraglide/messages.js';
	import { formatProgress } from '#lib/readings.js';

	const server = createQuery(serverQuery);
	const instance = $derived(server.data?.name ?? 'lum');

	const perPage = 20;
	const collectionId = $derived(currentPage.params.collection_id ?? '');
	const collection = createQuery(() => annotationCollectionQuery(collectionId));
	let page = $state(0);
	const passages = createQuery(() => ({
		...collectedAnnotationsQuery(collectionId, page, perPage),
		enabled: collection.isSuccess,
		placeholderData: keepPreviousData
	}));
	const total = $derived(passages.data?.total_count ?? 0);

	let editing = $state(false);
	let deleting = $state(false);

	const remove = createMutation(() => ({
		mutationFn: () => deleteCollection(collectionId),
		onSuccess: () => {
			deleting = false;
			goto(resolve('/(app)/annotation-collections'));
		}
	}));
</script>

<svelte:head>
	<title>{collection.data?.name ?? m.collections()} · {instance}</title>
</svelte:head>

{#snippet quoted(passage: CollectedAnnotation, title: string, authors: string)}
	<span class="grid gap-2">
		<span class="text-sm">
			<span class="font-medium break-words">{title}</span>
			{#if authors}<span class="text-muted-foreground"> · {authors}</span>{/if}
		</span>
		<span
			class="line-clamp-6 border-s-2 ps-3 font-serif break-words"
			style:border-color={collection.data?.color}
		>
			{passage.target.exact}
		</span>
		<span class="text-xs text-muted-foreground">
			{formatProgress(passage.target.total_progression)} · {formatDate(passage.created_at)}
			{#if !passage.document}· {m.document_removed()}{/if}
		</span>
	</span>
{/snippet}

<div class="grid gap-6">
	<a
		href={resolve('/(app)/annotation-collections')}
		class="flex w-fit items-center gap-1 text-sm text-muted-foreground hover:text-foreground"
	>
		<ChevronLeft class="size-4" aria-hidden="true" />{m.collections()}
	</a>

	{#if collection.error}
		<Alert.Root variant="destructive">
			<Alert.Description>
				{describe(collection.error, instance, { 404: m.collection_not_found() })}
			</Alert.Description>
		</Alert.Root>
	{:else if collection.data}
		{@const shown = collection.data}
		{@const book = bookOf(shown)}
		<header class="flex flex-wrap items-start justify-between gap-4">
			<div class="grid min-w-0 gap-1">
				<h1 class="flex min-w-0 items-center gap-2.5 text-2xl font-semibold">
					<CollectionDot color={shown.color} />
					<span class="min-w-0 break-words">{shown.name}</span>
				</h1>
				{#if book}
					<p class="flex min-w-0 items-center gap-1.5 text-sm text-muted-foreground">
						<BookOpen class="size-4 shrink-0" aria-hidden="true" />
						{#if shown.document}
							<a
								href={resolve('/(app)/documents/[document_id]', {
									document_id: shown.document.id
								})}
								class="min-w-0 break-words underline-offset-4 hover:text-foreground hover:underline"
							>
								{book}
							</a>
						{:else}
							<span class="min-w-0 break-words">{book}</span>
						{/if}
					</p>
				{/if}
				<p class="text-sm text-muted-foreground">{annotationCountOf(shown)}</p>
			</div>
			<div class="flex items-center gap-2">
				<Button variant="outline" size="sm" onclick={() => (editing = true)}>
					<Pencil />{m.collection_edit()}
				</Button>
				<Button variant="outline" size="sm" onclick={() => (deleting = true)}>
					<Trash2 />{m.delete()}
				</Button>
			</div>
		</header>

		{#if passages.error}
			<Alert.Root variant="destructive">
				<Alert.Description>{describe(passages.error, instance)}</Alert.Description>
			</Alert.Root>
		{:else if passages.data && total === 0}
			<p class="rounded-lg border border-dashed p-10 text-center text-sm text-muted-foreground">
				{m.collection_empty()}
			</p>
		{:else if passages.data}
			<ul class="grid gap-4">
				{#each passages.data.items ?? [] as passage (passage.id)}
					<li class="overflow-hidden rounded-lg border">
						{#if passage.document}
							<a
								href={placeInBook(passage.document.id, passage.target)}
								class="block p-4 transition-colors hover:bg-muted/50"
							>
								{@render quoted(passage, titleOf(passage.document), authorsOf(passage.document))}
							</a>
						{:else}
							<div class="p-4">
								{@render quoted(
									passage,
									passage.removed_document?.title ?? m.untitled(),
									namesOf(passage.removed_document?.authors ?? [])
								)}
							</div>
						{/if}
						{#if passage.body}
							<div class="border-t px-4 py-3 text-sm"><Markdown source={passage.body} /></div>
						{/if}
					</li>
				{/each}
			</ul>
			<Pagination bind:page pages={Math.ceil(total / perPage)} />
		{/if}

		<CollectionForm bind:open={editing} collection={shown} {instance} />

		<Dialog.Root bind:open={deleting}>
			<Dialog.Content class="sm:max-w-md">
				<Dialog.Header>
					<Dialog.Title>{m.collection_delete_title({ name: shown.name })}</Dialog.Title>
					<Dialog.Description>{m.collection_delete_hint()}</Dialog.Description>
				</Dialog.Header>
				{#if remove.error}
					<Alert.Root variant="destructive">
						<Alert.Description>{describe(remove.error, instance)}</Alert.Description>
					</Alert.Root>
				{/if}
				<Dialog.Footer>
					<Button variant="ghost" onclick={() => (deleting = false)}>{m.cancel()}</Button>
					<Button variant="destructive" onclick={() => remove.mutate()} disabled={remove.isPending}>
						{m.delete()}
					</Button>
				</Dialog.Footer>
			</Dialog.Content>
		</Dialog.Root>
	{/if}
</div>
