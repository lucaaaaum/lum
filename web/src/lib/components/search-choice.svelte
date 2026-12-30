<script lang="ts" generics="T extends { id: string; name: string; color?: string }">
	import { createQuery, keepPreviousData } from '@tanstack/svelte-query';
	import CollectionDot from '#lib/components/collection-dot.svelte';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Debounced } from '#lib/debounced.svelte.js';
	import { CircleMinus } from '@lucide/svelte';
	import { m } from '#lib/paraglide/messages.js';

	let {
		legend,
		searchLabel,
		chosen,
		excluded = [],
		options,
		ontoggle
	}: {
		legend: string;
		searchLabel: string;
		/** What the user chose, shown first whatever the search. */
		chosen: T[];
		/** What the user chose to leave out, shown after what they chose. */
		excluded?: T[];
		/** The first page of what matches search, from lum. */
		options: (search: string) => {
			queryKey: unknown[];
			queryFn: () => Promise<{ items?: T[] | null; total_count: number }>;
		};
		ontoggle: (id: string) => void;
	} = $props();

	const search = new Debounced();
	const found = createQuery(() => ({
		...options(search.settled),
		placeholderData: keepPreviousData
	}));
	const chosenIds = $derived(new Set([...chosen, ...excluded].map((item) => item.id)));
	const others = $derived((found.data?.items ?? []).filter((item) => !chosenIds.has(item.id)));
	const total = $derived(found.data?.total_count ?? 0);
	const shown = $derived(found.data?.items?.length ?? 0);
	const searchable = $derived(search.settled !== '' || total > shown);
</script>

{#if chosen.length > 0 || excluded.length > 0 || total > 0 || search.settled !== ''}
	<fieldset class="grid gap-2">
		<legend class="mb-2 text-sm font-medium">{legend}</legend>
		{#if searchable}
			<Input
				type="search"
				placeholder={searchLabel}
				aria-label={searchLabel}
				value={search.typed}
				oninput={(event) => search.set(event.currentTarget.value)}
				maxlength={200}
			/>
		{/if}
		<div class="flex flex-wrap gap-1.5">
			{#each chosen as item (item.id)}
				<Button size="sm" aria-pressed="true" class="font-normal" onclick={() => ontoggle(item.id)}>
					{#if item.color}<CollectionDot color={item.color} />{/if}
					{item.name}
				</Button>
			{/each}
			{#each excluded as item (item.id)}
				<Button
					variant="secondary"
					size="sm"
					aria-pressed="true"
					class="font-normal line-through decoration-1"
					onclick={() => ontoggle(item.id)}
				>
					<CircleMinus aria-hidden="true" />
					{#if item.color}<CollectionDot color={item.color} />{/if}
					{m.filter_except({ filter: item.name })}
				</Button>
			{/each}
			{#each others as item (item.id)}
				<Button
					variant="outline"
					size="sm"
					aria-pressed="false"
					class="font-normal"
					onclick={() => ontoggle(item.id)}
				>
					{#if item.color}<CollectionDot color={item.color} />{/if}
					{item.name}
				</Button>
			{/each}
		</div>
		{#if total > shown}
			<p class="text-xs text-muted-foreground">{m.filter_more({ shown, total })}</p>
		{:else if search.settled !== '' && total === 0}
			<p class="text-xs text-muted-foreground">{m.filter_none_found()}</p>
		{/if}
	</fieldset>
{/if}
