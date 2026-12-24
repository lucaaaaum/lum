<script lang="ts">
	import SteadyLabel from '#lib/components/steady-label.svelte';
	import { ariaKeys } from '#lib/shortcuts.svelte.js';
	import { createQueries, createQuery } from '@tanstack/svelte-query';
	import { ListFilter, Search, X } from '@lucide/svelte';
	import {
		agentQuery,
		authorsQuery,
		languagesQuery,
		shelfQuery,
		shelvesQuery
	} from '#lib/api/queries.js';
	import SearchChoice from '#lib/components/search-choice.svelte';
	import RatingStars from '#lib/components/rating-stars.svelte';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import * as Sheet from '#lib/components/ui/sheet/index.js';
	import {
		type DocumentFilters,
		type FormatFilter,
		type ReadingFilter,
		type StatusFilter,
		chipsOf,
		languageName,
		readingLabel,
		toggled
	} from '#lib/document-filters.js';
	import { m } from '#lib/paraglide/messages.js';
	import { statusLabel } from '#lib/readings.js';

	let {
		filters,
		onchange
	}: {
		filters: DocumentFilters;
		/** replace is true while the user types, so each key is no step of history. */
		onchange: (filters: DocumentFilters, replace?: boolean) => void;
	} = $props();

	let open = $state(false);
	const languages = createQuery(() => ({ ...languagesQuery(), enabled: open }));
	// Only the chosen authors and shelves are named, one by one, never every one there is.
	const chosenAuthors = createQueries(() => ({
		queries: (filters.author_id ?? []).map(agentQuery)
	}));
	const chosenShelves = createQueries(() => ({
		queries: (filters.shelf_id ?? []).map(shelfQuery)
	}));

	function named(results: { data?: { id: string; name: string } }[]) {
		return results.flatMap((result) => (result.data ? [result.data] : []));
	}

	const names = $derived({
		authors: new Map(named(chosenAuthors).map((author) => [author.id, author.name])),
		shelves: new Map(named(chosenShelves).map((shelf) => [shelf.id, shelf.name]))
	});
	const chips = $derived(chipsOf(filters, names));

	let typed = $state('');
	let typing: ReturnType<typeof setTimeout> | undefined;
	$effect(() => {
		if (filters.q !== (typed.trim() || undefined) && typing === undefined) {
			typed = filters.q ?? '';
		}
	});

	function search(value: string) {
		typed = value;
		clearTimeout(typing);
		typing = setTimeout(() => {
			typing = undefined;
			onchange({ ...filters, q: value.trim() || undefined }, true);
		}, 300);
	}

	function set(change: Partial<DocumentFilters>) {
		onchange({ ...filters, ...change });
	}

	const statuses: StatusFilter[] = ['want_to_read', 'reading', 'read', 'abandoned', 'none'];
	const formats: FormatFilter[] = ['epub', 'pdf'];
	const ways: ReadingFilter[] = ['without_sight', 'audio'];
</script>

<div class="grid gap-3">
	<div class="flex items-center gap-2">
		<div class="relative flex-1">
			<Search
				class="pointer-events-none absolute top-1/2 left-2.5 size-4 -translate-y-1/2 text-muted-foreground"
				aria-hidden="true"
			/>
			<Input
				id="document-search"
				type="search"
				aria-keyshortcuts={ariaKeys('search')}
				class="pl-8"
				placeholder={m.filter_search()}
				aria-label={m.filter_search()}
				value={typed}
				oninput={(event) => search(event.currentTarget.value)}
				maxlength={200}
			/>
		</div>
		<Button variant="outline" onclick={() => (open = true)}>
			<ListFilter /><SteadyLabel label={m.filters()} />
			{#if chips.length > 0}
				<Badge class="ml-0.5 h-5 min-w-5 px-1 tabular-nums">{chips.length}</Badge>
			{/if}
		</Button>
	</div>

	{#if chips.length > 0}
		<ul class="flex flex-wrap items-center gap-1.5" aria-label={m.filters_active()}>
			{#each chips as chip (chip.key)}
				<li>
					<Badge variant="secondary" class="gap-1 pr-1">
						{chip.label}
						<button
							type="button"
							class="rounded-full p-0.5 hover:bg-foreground/10"
							aria-label={m.filter_remove({ filter: chip.label })}
							onclick={() => onchange(chip.without)}
						>
							<X class="size-3" aria-hidden="true" />
						</button>
					</Badge>
				</li>
			{/each}
			<li>
				<Button variant="ghost" size="sm" onclick={() => onchange({ q: filters.q })}>
					<SteadyLabel label={m.filters_clear()} />
				</Button>
			</li>
		</ul>
	{/if}
</div>

{#snippet toggle(pressed: boolean, label: string, onclick: () => void)}
	<Button
		variant={pressed ? 'default' : 'outline'}
		size="sm"
		aria-pressed={pressed}
		{onclick}
		class="font-normal"
	>
		<SteadyLabel {label} />
	</Button>
{/snippet}

<Sheet.Root bind:open>
	<Sheet.Content class="w-full overflow-y-auto sm:max-w-md">
		<Sheet.Header>
			<Sheet.Title>{m.filters()}</Sheet.Title>
			<Sheet.Description>{m.filters_hint()}</Sheet.Description>
		</Sheet.Header>
		<div class="grid gap-6 px-4 pb-4">
			<fieldset class="grid gap-2">
				<legend class="mb-2 text-sm font-medium">{m.reading_status()}</legend>
				<div class="flex flex-wrap gap-1.5">
					{#each statuses as status (status)}
						{@render toggle(
							filters.status?.includes(status) ?? false,
							status === 'none' ? m.filter_status_none() : statusLabel(status),
							() => set({ status: toggled(filters.status, status) })
						)}
					{/each}
				</div>
			</fieldset>

			<fieldset class="grid gap-2">
				<legend class="mb-2 text-sm font-medium">{m.filter_min_rating()}</legend>
				<div class="flex items-center gap-3">
					<RatingStars
						value={filters.min_rating}
						onchange={(rating) => set({ min_rating: rating })}
					/>
					{#if filters.min_rating}
						<Button variant="ghost" size="sm" onclick={() => set({ min_rating: undefined })}>
							<SteadyLabel label={m.filter_any()} />
						</Button>
					{/if}
				</div>
			</fieldset>

			<SearchChoice
				legend={m.shelves()}
				searchLabel={m.filter_shelves_search()}
				chosen={named(chosenShelves)}
				options={(search) => shelvesQuery({ q: search || undefined })}
				ontoggle={(id) => set({ shelf_id: toggled(filters.shelf_id, id) })}
			/>

			<SearchChoice
				legend={m.filter_authors()}
				searchLabel={m.filter_authors_search()}
				chosen={named(chosenAuthors)}
				options={(search) => authorsQuery(search)}
				ontoggle={(id) => set({ author_id: toggled(filters.author_id, id) })}
			/>

			{#if languages.data?.length}
				<fieldset class="grid gap-2">
					<legend class="mb-2 text-sm font-medium">{m.filter_languages()}</legend>
					<div class="flex flex-wrap gap-1.5">
						{#each languages.data as language (language)}
							{@render toggle(
								filters.language?.includes(language) ?? false,
								languageName(language),
								() => set({ language: toggled(filters.language, language) })
							)}
						{/each}
					</div>
				</fieldset>
			{/if}

			<fieldset class="grid gap-2">
				<legend class="mb-2 text-sm font-medium">{m.filter_format()}</legend>
				<div class="flex flex-wrap gap-1.5">
					{#each formats as format (format)}
						{@render toggle(filters.format?.includes(format) ?? false, format.toUpperCase(), () =>
							set({ format: toggled(filters.format, format) })
						)}
					{/each}
				</div>
			</fieldset>

			<fieldset class="grid gap-2">
				<legend class="mb-2 text-sm font-medium">{m.filter_accessibility()}</legend>
				<p class="-mt-1 text-xs text-muted-foreground">{m.filter_accessibility_hint()}</p>
				<div class="flex flex-wrap gap-1.5">
					{#each ways as way (way)}
						{@render toggle(filters.reading?.includes(way) ?? false, readingLabel(way), () =>
							set({ reading: toggled(filters.reading, way) })
						)}
					{/each}
					{@render toggle(filters.hazards === 'none', m.filter_no_hazards(), () =>
						set({ hazards: filters.hazards ? undefined : 'none' })
					)}
				</div>
			</fieldset>

			<fieldset class="grid gap-2">
				<legend class="mb-2 text-sm font-medium">{m.filter_owner()}</legend>
				<div class="flex flex-wrap gap-1.5">
					{@render toggle(!filters.owner, m.filter_any(), () => set({ owner: undefined }))}
					{@render toggle(filters.owner === 'me', m.filter_owner_me(), () => set({ owner: 'me' }))}
					{@render toggle(filters.owner === 'others', m.filter_owner_others(), () =>
						set({ owner: 'others' })
					)}
				</div>
			</fieldset>

			<fieldset class="grid gap-2">
				<legend class="mb-2 text-sm font-medium">{m.filter_catalog()}</legend>
				<div class="flex flex-wrap gap-1.5">
					{@render toggle(!filters.cataloged, m.filter_any(), () => set({ cataloged: undefined }))}
					{@render toggle(filters.cataloged === 'true', m.filter_cataloged(), () =>
						set({ cataloged: 'true' })
					)}
					{@render toggle(filters.cataloged === 'false', m.filter_uncataloged(), () =>
						set({ cataloged: 'false' })
					)}
				</div>
			</fieldset>
		</div>
	</Sheet.Content>
</Sheet.Root>
