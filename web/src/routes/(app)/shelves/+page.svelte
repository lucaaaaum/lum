<script lang="ts">
	import { createQuery } from '@tanstack/svelte-query';
	import { Library, Plus } from '@lucide/svelte';
	import { describe } from '#lib/api/errors.js';
	import { meQuery, mySettingsQuery, serverQuery, shelvesQuery } from '#lib/api/queries.js';
	import ShelfCard from '#lib/components/shelf-card.svelte';
	import ShelfForm from '#lib/components/shelf-form.svelte';
	import * as Alert from '#lib/components/ui/alert/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { m } from '#lib/paraglide/messages.js';

	const server = createQuery(serverQuery);
	const instance = $derived(server.data?.name ?? 'lum');
	const me = createQuery(meQuery);
	const settings = createQuery(mySettingsQuery);
	const shelves = createQuery(() => shelvesQuery());

	const items = $derived(shelves.data?.items ?? []);
	const sections = $derived([
		{ title: m.shelves_instance({ instance }), shelves: items.filter((s) => s.instance) },
		{
			title: m.shelves_mine(),
			shelves: items.filter((s) => !s.instance && s.owner_id === me.data?.id)
		},
		{
			title: m.shelves_others(),
			shelves: items.filter((s) => !s.instance && s.owner_id !== me.data?.id)
		}
	]);

	let creating = $state(false);
</script>

<svelte:head>
	<title>{m.shelves()} · {instance}</title>
</svelte:head>

<div class="grid gap-6">
	<div class="flex items-center justify-between gap-4">
		<h1 class="text-2xl font-semibold">{m.shelves()}</h1>
		<Button onclick={() => (creating = true)}><Plus />{m.shelf_new()}</Button>
	</div>

	{#if shelves.error}
		<Alert.Root variant="destructive">
			<Alert.Description>{describe(shelves.error, instance)}</Alert.Description>
		</Alert.Root>
	{:else if shelves.data && items.length === 0}
		<div
			class="flex flex-col items-center gap-2 rounded-lg border border-dashed p-10 text-center text-sm text-muted-foreground"
		>
			<Library class="size-8" aria-hidden="true" />
			<p class="font-medium text-foreground">{m.shelves_empty()}</p>
			<p>{m.shelves_empty_hint()}</p>
		</div>
	{:else if shelves.data}
		{#each sections as section (section.title)}
			{#if section.shelves.length > 0}
				<section class="grid gap-3">
					<h2 class="text-lg font-medium">{section.title}</h2>
					<ul class="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
						{#each section.shelves as shelf (shelf.id)}
							<li><ShelfCard {shelf} /></li>
						{/each}
					</ul>
				</section>
			{/if}
		{/each}
	{/if}
</div>

<ShelfForm bind:open={creating} defaultVisibility={settings.data?.default_shelf_visibility} />
