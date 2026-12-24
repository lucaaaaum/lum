<script lang="ts">
	import { roving } from '#lib/roving.js';
	import { createQuery, keepPreviousData } from '@tanstack/svelte-query';
	import { describe } from '#lib/api/errors.js';
	import { type ShelfFilters, shelvesQuery } from '#lib/api/queries.js';
	import Pagination from '#lib/components/pagination.svelte';
	import ShelfCard from '#lib/components/shelf-card.svelte';
	import * as Alert from '#lib/components/ui/alert/index.js';

	let {
		title,
		filters,
		instance,
		onfound
	}: {
		title: string;
		filters: ShelfFilters;
		instance: string;
		/** Tells how many shelves the section holds, so the page knows when all are empty. */
		onfound?: (total: number) => void;
	} = $props();

	const perPage = 12;
	let page = $state(0);
	$effect(() => {
		JSON.stringify(filters);
		page = 0;
	});
	const shelves = createQuery(() => ({
		...shelvesQuery(filters, page, perPage),
		placeholderData: keepPreviousData
	}));
	const total = $derived(shelves.data?.total_count ?? 0);
	$effect(() => {
		if (shelves.data) {
			onfound?.(total);
		}
	});
</script>

{#if shelves.error}
	<Alert.Root variant="destructive">
		<Alert.Description>{describe(shelves.error, instance)}</Alert.Description>
	</Alert.Root>
{:else if total > 0}
	<section class="grid gap-3">
		<h2 data-slot="plate" class="text-lg font-medium">{title}</h2>
		<ul class="grid gap-3 sm:grid-cols-2 lg:grid-cols-3" {@attach roving('a[data-shelf]')}>
			{#each shelves.data?.items ?? [] as shelf (shelf.id)}
				<li><ShelfCard {shelf} /></li>
			{/each}
		</ul>
		<Pagination bind:page pages={Math.ceil(total / perPage)} />
	</section>
{/if}
