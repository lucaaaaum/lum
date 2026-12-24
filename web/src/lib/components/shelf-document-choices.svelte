<script lang="ts">
	import SteadyLabel from '#lib/components/steady-label.svelte';
	import { createMutation, createQuery, keepPreviousData } from '@tanstack/svelte-query';
	import { Check, Search } from '@lucide/svelte';
	import { describe } from '#lib/api/errors.js';
	import { documentsPerPage, documentsQuery, onShelfQuery } from '#lib/api/queries.js';
	import DocumentCover from '#lib/components/document-cover.svelte';
	import Pagination from '#lib/components/pagination.svelte';
	import * as Alert from '#lib/components/ui/alert/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Debounced } from '#lib/debounced.svelte.js';
	import { type Document, authorsOf, titleOf } from '#lib/documents.js';
	import { m } from '#lib/paraglide/messages.js';
	import { type Shelf, setOnShelf } from '#lib/shelves.js';

	let { shelf, instance }: { shelf: Shelf; instance: string } = $props();

	const search = new Debounced();
	let onlyOnShelf = $state(false);
	let page = $state(0);
	$effect(() => {
		search.settled;
		onlyOnShelf;
		page = 0;
	});
	const documents = createQuery(() => ({
		...documentsQuery(page, {
			q: search.settled || undefined,
			shelf_id: onlyOnShelf ? [shelf.id] : undefined
		}),
		placeholderData: keepPreviousData
	}));
	const shown = $derived(documents.data?.items ?? []);
	const onShelf = createQuery(() => ({
		...onShelfQuery(
			shelf.id,
			shown.map((document) => document.id)
		),
		placeholderData: keepPreviousData
	}));
	const total = $derived(documents.data?.total_count ?? 0);

	// Each change shows at once, before lum confirms it, so choosing several
	// documents in a row never waits on the network.
	let pending = $state(new Map<string, boolean>());
	const change = createMutation(() => ({
		mutationFn: ({ document, put }: { document: Document; put: boolean }) =>
			setOnShelf(shelf.id, document.id, put),
		onSettled: (_data, _error, { document }) => {
			pending.delete(document.id);
			pending = new Map(pending);
		}
	}));

	function chosen(document: Document): boolean {
		return pending.get(document.id) ?? onShelf.data?.has(document.id) ?? false;
	}

	function choose(document: Document) {
		const put = !chosen(document);
		pending = new Map(pending).set(document.id, put);
		change.mutate({ document, put });
	}
</script>

<div class="flex flex-wrap items-center gap-2">
	<div class="relative min-w-48 flex-1">
		<Search
			class="pointer-events-none absolute top-1/2 left-2.5 size-4 -translate-y-1/2 text-muted-foreground"
			aria-hidden="true"
		/>
		<Input
			type="search"
			class="pl-8"
			placeholder={m.filter_search()}
			aria-label={m.filter_search()}
			value={search.typed}
			oninput={(event) => search.set(event.currentTarget.value)}
			maxlength={200}
		/>
	</div>
	<div class="flex gap-1" role="group" aria-label={m.shelf_choose_scope()}>
		<Button
			size="sm"
			variant={onlyOnShelf ? 'outline' : 'default'}
			aria-pressed={!onlyOnShelf}
			onclick={() => (onlyOnShelf = false)}
		>
			<SteadyLabel label={m.shelf_choose_all()} />
		</Button>
		<Button
			size="sm"
			variant={onlyOnShelf ? 'default' : 'outline'}
			aria-pressed={onlyOnShelf}
			onclick={() => (onlyOnShelf = true)}
		>
			<SteadyLabel label={m.shelf_choose_on_shelf()} />
		</Button>
	</div>
</div>

{#if documents.error || onShelf.error}
	<Alert.Root variant="destructive">
		<Alert.Description>{describe(documents.error ?? onShelf.error, instance)}</Alert.Description>
	</Alert.Root>
{:else if documents.data && total === 0}
	<p class="py-6 text-center text-sm text-muted-foreground">{m.filters_nothing()}</p>
{:else if documents.data}
	<ul class="-mx-2 grid min-h-0 gap-1 overflow-y-auto px-2" aria-label={m.documents()}>
		{#each shown as document (document.id)}
			{@const on = chosen(document)}
			<li>
				<button
					type="button"
					role="checkbox"
					aria-checked={on}
					disabled={!onShelf.data}
					class="flex w-full items-center gap-3 rounded-md p-1.5 text-left transition-colors hover:bg-muted/60 disabled:opacity-60"
					onclick={() => choose(document)}
				>
					<span
						class={[
							'flex size-5 shrink-0 items-center justify-center rounded border',
							on ? 'border-primary bg-primary text-primary-foreground' : 'border-input'
						]}
						aria-hidden="true"
					>
						{#if on}<Check class="size-3.5" />{/if}
					</span>
					<DocumentCover {document} bare class="w-9 shrink-0 rounded-sm" />
					<span class="grid min-w-0 gap-0.5">
						<span class="truncate text-sm font-medium">{titleOf(document)}</span>
						{#if authorsOf(document)}
							<span class="truncate text-xs text-muted-foreground">{authorsOf(document)}</span>
						{/if}
					</span>
				</button>
			</li>
		{/each}
	</ul>
	<Pagination bind:page pages={Math.max(1, Math.ceil(total / documentsPerPage))} />
{/if}

{#if change.error}
	<Alert.Root variant="destructive">
		<Alert.Description>{describe(change.error, instance)}</Alert.Description>
	</Alert.Root>
{/if}
