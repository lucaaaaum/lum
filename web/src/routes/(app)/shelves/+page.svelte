<script lang="ts">
	import SteadyLabel from '#lib/components/steady-label.svelte';
	import { createQuery } from '@tanstack/svelte-query';
	import { Library, Plus, Search } from '@lucide/svelte';
	import { mySettingsQuery, serverQuery } from '#lib/api/queries.js';
	import ShelfSection from '#lib/components/shelf-section.svelte';
	import ShelfForm from '#lib/components/shelf-form.svelte';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Debounced } from '#lib/debounced.svelte.js';
	import { m } from '#lib/paraglide/messages.js';

	const server = createQuery(serverQuery);
	const instance = $derived(server.data?.name ?? 'lum');
	const settings = createQuery(mySettingsQuery);
	const search = new Debounced();
	const q = $derived(search.settled || undefined);
	const sections = $derived([
		{ key: 'instance', title: m.shelves_instance({ instance }), filters: { instance: 'true', q } },
		{ key: 'mine', title: m.shelves_mine(), filters: { owner: 'me', q } },
		{ key: 'others', title: m.shelves_others(), filters: { owner: 'others', q } }
	] as const);
	let found = $state<Record<string, number>>({});
	const counted = $derived(sections.every((section) => section.key in found));
	const none = $derived(counted && sections.every((section) => found[section.key] === 0));

	let creating = $state(false);
</script>

<svelte:head>
	<title>{m.shelves()} · {instance}</title>
</svelte:head>

<div class="grid grid-cols-1 gap-6">
	<div class="flex flex-wrap items-center justify-between gap-4">
		<h1 data-slot="plate" class="text-2xl font-semibold">{m.shelves()}</h1>
		<Button onclick={() => (creating = true)}><Plus /><SteadyLabel label={m.shelf_new()} /></Button>
	</div>

	<div class="relative">
		<Search
			class="pointer-events-none absolute top-1/2 left-2.5 size-4 -translate-y-1/2 text-muted-foreground"
			aria-hidden="true"
		/>
		<Input
			type="search"
			class="pl-8"
			placeholder={m.shelves_search()}
			aria-label={m.shelves_search()}
			value={search.typed}
			oninput={(event) => search.set(event.currentTarget.value)}
			maxlength={200}
		/>
	</div>

	{#each sections as section (section.key)}
		<ShelfSection
			title={section.title}
			filters={section.filters}
			{instance}
			onfound={(total) => (found[section.key] = total)}
		/>
	{/each}

	{#if none}
		<div
			data-slot="panel"
			class="flex flex-col items-center gap-2 rounded-lg border bg-card p-10 text-center text-sm text-muted-foreground"
		>
			<Library class="size-8" aria-hidden="true" />
			{#if q}
				<p class="font-medium text-foreground">{m.shelves_none_found()}</p>
			{:else}
				<p class="font-medium text-foreground">{m.shelves_empty()}</p>
				<p>{m.shelves_empty_hint()}</p>
			{/if}
		</div>
	{/if}
</div>

<ShelfForm bind:open={creating} defaultVisibility={settings.data?.default_shelf_visibility} />
