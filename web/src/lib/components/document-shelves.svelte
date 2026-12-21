<script lang="ts">
	import { resolve } from '$app/paths';
	import { createMutation, createQuery } from '@tanstack/svelte-query';
	import { Plus } from '@lucide/svelte';
	import { describe } from '#lib/api/errors.js';
	import { mySettingsQuery, shelvesQuery } from '#lib/api/queries.js';
	import ShelfForm from '#lib/components/shelf-form.svelte';
	import * as Alert from '#lib/components/ui/alert/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import { Switch } from '#lib/components/ui/switch/index.js';
	import { m } from '#lib/paraglide/messages.js';
	import { type Shelf, setOnShelf } from '#lib/shelves.js';

	let { documentId, instance }: { documentId: string; instance: string } = $props();

	const settings = createQuery(mySettingsQuery);
	const shelves = createQuery(() => shelvesQuery());
	const holding = createQuery(() => shelvesQuery(documentId));
	const on = $derived(new Set(holding.data?.items?.map((shelf) => shelf.id) ?? []));
	const editable = $derived(shelves.data?.items?.filter((shelf) => shelf.can_edit) ?? []);
	const othersHolding = $derived(holding.data?.items?.filter((shelf) => !shelf.can_edit) ?? []);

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
	{#if shelves.data && holding.data}
		{#if editable.length === 0}
			<p class="text-sm text-muted-foreground">{m.shelves_none_yours()}</p>
		{:else}
			<ul class="grid gap-2 sm:grid-cols-2">
				{#each editable as shelf (shelf.id)}
					<li class="flex items-center gap-3">
						<Switch
							id="shelf-{shelf.id}"
							checked={on.has(shelf.id)}
							disabled={change.isPending}
							onCheckedChange={(put) => change.mutate({ shelf, put })}
						/>
						<Label for="shelf-{shelf.id}" class="min-w-0 font-normal break-words">
							{shelf.name}
						</Label>
					</li>
				{/each}
			</ul>
		{/if}
		{#if othersHolding.length > 0}
			<p class="text-sm text-muted-foreground">
				{m.shelves_also_on()}
				{#each othersHolding as shelf, i (shelf.id)}
					{#if i > 0},
					{/if}<a
						href={resolve('/(app)/shelves/[shelf_id]', { shelf_id: shelf.id })}
						class="text-foreground underline-offset-4 hover:underline"
					>
						{shelf.name}
					</a>
				{/each}
			</p>
		{/if}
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
