<script lang="ts">
	import { resolve } from '$app/paths';
	import { createMutation, createQuery, keepPreviousData } from '@tanstack/svelte-query';
	import { Plus } from '@lucide/svelte';
	import { describe } from '#lib/api/errors.js';
	import { mySettingsQuery, shelvesQuery } from '#lib/api/queries.js';
	import Pagination from '#lib/components/pagination.svelte';
	import ShelfForm from '#lib/components/shelf-form.svelte';
	import * as Alert from '#lib/components/ui/alert/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import { Switch } from '#lib/components/ui/switch/index.js';
	import { Debounced } from '#lib/debounced.svelte.js';
	import { m } from '#lib/paraglide/messages.js';
	import { type Shelf, setOnShelf } from '#lib/shelves.js';

	let { documentId, instance }: { documentId: string; instance: string } = $props();

	const perPage = 8;
	const othersShown = 10;
	const settings = createQuery(mySettingsQuery);
	const search = new Debounced();
	let page = $state(0);
	$effect(() => {
		search.settled;
		page = 0;
	});
	const editable = createQuery(() => ({
		...shelvesQuery({ editable: 'true', q: search.settled || undefined }, page, perPage),
		placeholderData: keepPreviousData
	}));
	const shown = $derived(editable.data?.items ?? []);
	const holding = createQuery(() => ({
		...shelvesQuery({ document_id: documentId, id: shown.map((shelf) => shelf.id) }, 0, perPage),
		enabled: shown.length > 0
	}));
	const on = $derived(new Set(holding.data?.items?.map((shelf) => shelf.id) ?? []));
	const others = createQuery(() =>
		shelvesQuery({ document_id: documentId, editable: 'false' }, 0, othersShown)
	);
	const total = $derived(editable.data?.total_count ?? 0);
	const searchable = $derived(search.settled !== '' || total > perPage);

	const change = createMutation(() => ({
		mutationFn: ({ shelf, put }: { shelf: Shelf; put: boolean }) =>
			setOnShelf(shelf.id, documentId, put)
	}));

	let creating = $state(false);
</script>

<section class="grid gap-3 border-t pt-6" aria-labelledby="document-shelves">
	<div class="flex items-center justify-between gap-3">
		<h2 id="document-shelves" class="text-lg font-medium">{m.shelves()}</h2>
		<Button variant="outline" size="sm" onclick={() => (creating = true)}>
			<Plus />{m.shelf_new()}
		</Button>
	</div>
	{#if searchable}
		<Input
			type="search"
			placeholder={m.shelves_find_yours()}
			aria-label={m.shelves_find_yours()}
			value={search.typed}
			oninput={(event) => search.set(event.currentTarget.value)}
			maxlength={200}
		/>
	{/if}
	{#if editable.data && total === 0}
		<p class="text-sm text-muted-foreground">
			{search.settled ? m.shelves_none_found() : m.shelves_none_yours()}
		</p>
	{:else if editable.data}
		<ul class="grid gap-2 sm:grid-cols-2">
			{#each shown as shelf (shelf.id)}
				<li class="flex items-center gap-3">
					<Switch
						id="shelf-{shelf.id}"
						checked={on.has(shelf.id)}
						disabled={change.isPending || !holding.data}
						onCheckedChange={(put) => change.mutate({ shelf, put })}
					/>
					<Label for="shelf-{shelf.id}" class="min-w-0 font-normal break-words">
						{shelf.name}
					</Label>
				</li>
			{/each}
		</ul>
		<Pagination bind:page pages={Math.ceil(total / perPage)} />
	{/if}
	{#if others.data?.items?.length}
		<p class="text-sm text-muted-foreground">
			{m.shelves_also_on()}
			{#each others.data.items as shelf, i (shelf.id)}
				{#if i > 0},
				{/if}<a
					href={resolve('/(app)/shelves/[shelf_id]', { shelf_id: shelf.id })}
					class="text-foreground underline-offset-4 hover:underline"
				>
					{shelf.name}
				</a>
			{/each}
			{#if others.data.total_count > othersShown}
				{m.shelves_also_on_more({ count: others.data.total_count - othersShown })}
			{/if}
		</p>
	{/if}
	{#if change.error}
		<Alert.Root variant="destructive">
			<Alert.Description>{describe(change.error, instance)}</Alert.Description>
		</Alert.Root>
	{/if}
</section>

<ShelfForm
	bind:open={creating}
	defaultVisibility={settings.data?.default_shelf_visibility}
	onsaved={(shelf) => change.mutate({ shelf, put: true })}
/>
