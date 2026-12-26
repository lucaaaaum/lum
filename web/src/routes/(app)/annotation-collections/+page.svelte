<script lang="ts">
	import SteadyLabel from '#lib/components/steady-label.svelte';
	import { resolve } from '$app/paths';
	import { createQuery, keepPreviousData } from '@tanstack/svelte-query';
	import { BookOpen, FileOutput, Highlighter, Plus, Search } from '@lucide/svelte';
	import { type CollectionScope, annotationCountOf, bookOf } from '#lib/annotation-collections.js';
	import { describe } from '#lib/api/errors.js';
	import { annotationCollectionsQuery, serverQuery } from '#lib/api/queries.js';
	import AnnotationExport from '#lib/components/annotation-export.svelte';
	import CollectionDot from '#lib/components/collection-dot.svelte';
	import CollectionForm from '#lib/components/collection-form.svelte';
	import Pagination from '#lib/components/pagination.svelte';
	import * as Alert from '#lib/components/ui/alert/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Debounced } from '#lib/debounced.svelte.js';
	import { m } from '#lib/paraglide/messages.js';

	const server = createQuery(serverQuery);
	const instance = $derived(server.data?.name ?? 'lum');

	const perPage = 24;
	const search = new Debounced();
	let page = $state(0);
	let scope = $state<CollectionScope | undefined>();
	$effect(() => {
		void search.settled;
		void scope;
		page = 0;
	});
	const collections = createQuery(() => ({
		...annotationCollectionsQuery({ q: search.settled || undefined, scope }, page, perPage),
		placeholderData: keepPreviousData
	}));
	const total = $derived(collections.data?.total_count ?? 0);

	let creating = $state(false);
	let exporting = $state(false);

	const scopes: { value: CollectionScope | undefined; label: () => string }[] = [
		{ value: undefined, label: m.collections_scope_all },
		{ value: 'every_document', label: m.collections_scope_every_book },
		{ value: 'one_document', label: m.collections_scope_one_book }
	];
</script>

<svelte:head>
	<title>{m.collections()} · {instance}</title>
</svelte:head>

<div class="grid grid-cols-1 gap-6">
	<div class="flex flex-wrap items-center justify-between gap-4">
		<h1 data-slot="plate" class="text-2xl font-semibold">{m.collections()}</h1>
		<div class="flex flex-wrap items-center justify-end gap-2">
			<Button variant="outline" onclick={() => (exporting = true)}>
				<FileOutput /><SteadyLabel label={m.annotations_export()} />
			</Button>
			<Button onclick={() => (creating = true)}>
				<Plus /><SteadyLabel label={m.collection_new()} />
			</Button>
		</div>
	</div>

	<div class="flex flex-wrap gap-1.5" role="group" aria-label={m.collections_scope()}>
		{#each scopes as choice (choice.value ?? 'all')}
			<button
				type="button"
				class="rounded-full border bg-card px-3 py-1 text-sm hover:bg-accent aria-pressed:border-foreground aria-pressed:bg-accent aria-pressed:font-medium"
				aria-pressed={scope === choice.value}
				onclick={() => (scope = choice.value)}
			>
				<SteadyLabel label={choice.label()} />
			</button>
		{/each}
	</div>

	{#if total > perPage || search.typed !== ''}
		<div class="relative">
			<Search
				class="pointer-events-none absolute top-1/2 left-2.5 size-4 -translate-y-1/2 text-muted-foreground"
				aria-hidden="true"
			/>
			<Input
				type="search"
				class="pl-8"
				placeholder={m.collections_search()}
				aria-label={m.collections_search()}
				value={search.typed}
				oninput={(event) => search.set(event.currentTarget.value)}
				maxlength={200}
			/>
		</div>
	{/if}

	{#if collections.error}
		<Alert.Root variant="destructive">
			<Alert.Description>{describe(collections.error, instance)}</Alert.Description>
		</Alert.Root>
	{:else if collections.data && total === 0}
		<div
			data-slot="panel"
			class="flex flex-col items-center gap-2 rounded-lg border bg-card p-10 text-center text-sm text-muted-foreground"
		>
			<Highlighter class="size-8" aria-hidden="true" />
			{#if search.settled}
				<p class="font-medium text-foreground">{m.collections_none_found()}</p>
			{:else if scope === 'every_document'}
				<p class="font-medium text-foreground">{m.collections_none_every_book()}</p>
			{:else if scope === 'one_document'}
				<p class="font-medium text-foreground">{m.collections_none_one_book()}</p>
			{:else}
				<p class="font-medium text-foreground">{m.collections_empty()}</p>
				<p>{m.collections_empty_hint()}</p>
			{/if}
		</div>
	{:else if collections.data}
		<ul class="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
			{#each collections.data.items ?? [] as collection (collection.id)}
				{@const book = bookOf(collection)}
				<li>
					<a
						href={resolve('/(app)/annotation-collections/[collection_id]', {
							collection_id: collection.id
						})}
						data-slot="sheet"
						class="grid gap-1 rounded-lg border p-4 transition-colors hover:bg-muted/50"
					>
						<span class="flex min-w-0 items-center gap-2">
							<CollectionDot color={collection.color} />
							<span class="min-w-0 font-medium break-words">{collection.name}</span>
						</span>
						{#if book}
							<span class="flex min-w-0 items-center gap-1.5 text-xs text-muted-foreground">
								<BookOpen class="size-3 shrink-0" aria-hidden="true" />
								<span class="min-w-0 truncate">{book}</span>
							</span>
						{/if}
						<span class="text-xs text-muted-foreground">{annotationCountOf(collection)}</span>
					</a>
				</li>
			{/each}
		</ul>
		<Pagination bind:page pages={Math.ceil(total / perPage)} />
	{/if}
</div>

<CollectionForm bind:open={creating} others={collections.data?.items ?? []} {instance} />
<AnnotationExport bind:open={exporting} {instance} />
