<script lang="ts" module>
	import type { components } from '#lib/api/schema.js';

	export type PickedCollection = components['schemas']['CollectionSummaryDto'];
</script>

<script lang="ts">
	import SteadyLabel from '#lib/components/steady-label.svelte';
	import { announced } from '#lib/announcer.svelte.js';
	import { BookOpen, Check, Plus } from '@lucide/svelte';
	import { createMutation, createQuery, keepPreviousData } from '@tanstack/svelte-query';
	import { tick } from 'svelte';
	import { createCollection, unusedColor } from '#lib/annotation-collections.js';
	import { describe } from '#lib/api/errors.js';
	import { annotationCollectionsQuery, mySettingsQuery } from '#lib/api/queries.js';
	import CollectionFields from '#lib/components/collection-fields.svelte';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import SwitchField from '#lib/components/switch-field.svelte';
	import { Debounced } from '#lib/debounced.svelte.js';
	import { m } from '#lib/paraglide/messages.js';

	let {
		documentId,
		chosen = [],
		disabled = false,
		instance,
		onpick
	}: {
		/** The book of the passage, whose own collections are offered with those of every book. */
		documentId: string;
		/** The collections the passage is in, pressed and shown first whatever the search. */
		chosen?: PickedCollection[];
		disabled?: boolean;
		instance: string;
		/** Called with the collection pressed, chosen or not, or just created. */
		onpick: (collection: PickedCollection) => void;
	} = $props();

	const perPage = 6;
	const search = new Debounced();
	const found = createQuery(() => ({
		...annotationCollectionsQuery(
			{ q: search.settled || undefined, usable_in: documentId, sort: 'recent' },
			0,
			perPage
		),
		placeholderData: keepPreviousData
	}));
	const others = $derived(
		(found.data?.items ?? []).filter(({ id }) => !chosen.some((picked) => picked.id === id))
	);
	const searchable = $derived(
		search.typed !== '' || (found.data?.total_count ?? 0) > (found.data?.items?.length ?? 0)
	);

	// Pressing a pan moves it between the chosen and the others, which draws it
	// anew: focus goes with it, so the keyboard stays where it was.
	let held: string | undefined;

	function press(collection: PickedCollection) {
		held = collection.id;
		onpick(collection);
	}

	function keepFocus(id: string) {
		return (pan: HTMLButtonElement) => {
			if (held === id && document.activeElement === document.body) {
				pan.focus();
			}
		};
	}

	const settings = createQuery(mySettingsQuery);

	let creating = $state(false);
	let name = $state('');
	let color = $state('');
	let onlyThisBook = $state(false);
	let fields: HTMLElement | undefined = $state();
	const instanceId = $props.id();

	const create = createMutation(() => ({
		mutationFn: () =>
			createCollection({ name, color, document_id: onlyThisBook ? documentId : undefined }),
		onSuccess: (created) => {
			creating = false;
			onpick({ ...created, document_id: created.document?.id });
		}
	}));

	async function start() {
		name = search.typed.trim();
		color = unusedColor(found.data?.items ?? []);
		onlyThisBook = settings.data?.new_collections_of_book ?? false;
		create.reset();
		creating = true;
		await tick();
		fields?.querySelector('input')?.focus();
	}

	// The picker is used inside another form, which must not take these keys.
	function pressed(event: KeyboardEvent) {
		if (event.key === 'Escape') {
			event.preventDefault();
			event.stopPropagation();
			creating = false;
		} else if (event.key === 'Enter' && event.target instanceof HTMLInputElement) {
			event.preventDefault();
			event.stopPropagation();
			if (name.trim() !== '' && !create.isPending) {
				create.mutate();
			}
		}
	}
</script>

{#snippet chip(collection: PickedCollection, pressed: boolean, ofThisBook: boolean)}
	<!-- A pan of color with its name under it, as in a box of watercolors (DESIGN.md R113, R117): pressed, it shows a check, a brush's mark and its name in bold, never only its color. -->
	<button
		type="button"
		data-slot="color-pan"
		class="flex w-[4.5rem] flex-col items-center gap-1 rounded-md p-0.5 text-xs disabled:opacity-50"
		aria-pressed={pressed}
		{disabled}
		onclick={() => press(collection)}
		{@attach keepFocus(collection.id)}
	>
		<span
			data-well
			class="relative grid h-8 w-12 place-items-center"
			style:--pan={collection.color}
		>
			{#if pressed}<Check class="relative size-4 text-black/75" aria-hidden="true" />{/if}
			{#if ofThisBook}
				<BookOpen
					class="absolute -right-1.5 -bottom-1.5 size-3.5 rounded-sm bg-background p-px text-muted-foreground"
					role="img"
					aria-label={m.collection_of_this_book()}
				/>
			{/if}
		</span>
		<span class={['max-w-full truncate', pressed && 'font-semibold']}>{collection.name}</span>
	</button>
{/snippet}

{#if creating}
	<!-- svelte-ignore a11y_no_static_element_interactions -->
	<div class="grid gap-3 rounded-md border p-3" bind:this={fields} onkeydown={pressed}>
		<CollectionFields bind:name bind:color />
		<SwitchField
			bind:checked={onlyThisBook}
			id="{instanceId}-only-this-book"
			label={m.collection_only_this_book()}
			hint={m.collection_only_this_book_hint()}
		/>
		{#if create.error}
			<p class="text-sm text-destructive" {@attach announced('assertive')}>
				{describe(create.error, instance, { 409: m.collection_name_taken() })}
			</p>
		{/if}
		<div class="flex gap-2">
			<Button
				size="sm"
				disabled={create.isPending || name.trim() === ''}
				onclick={() => create.mutate()}
			>
				<SteadyLabel label={m.collection_create()} />
			</Button>
			<Button size="sm" variant="ghost" onclick={() => (creating = false)}>
				<SteadyLabel label={m.cancel()} />
			</Button>
		</div>
	</div>
{:else}
	<div class="grid gap-2">
		{#if searchable}
			<Input
				type="search"
				class="h-8"
				placeholder={m.collections_search()}
				aria-label={m.collections_search()}
				value={search.typed}
				oninput={(event) => search.set(event.currentTarget.value)}
				onkeydown={(event) => event.key === 'Enter' && event.preventDefault()}
				maxlength={200}
			/>
		{/if}
		<div class="flex flex-wrap gap-1.5">
			{#each chosen as collection (collection.id)}
				{@render chip(collection, true, collection.document_id !== undefined)}
			{/each}
			{#each others as collection (collection.id)}
				{@render chip(collection, false, collection.document !== undefined)}
			{/each}
			<button
				type="button"
				data-slot="color-pan"
				data-new
				class="flex w-[4.5rem] flex-col items-center gap-1 rounded-md p-0.5 text-xs text-muted-foreground hover:text-foreground disabled:opacity-50"
				{disabled}
				onclick={start}
			>
				<span data-well class="grid h-8 w-12 place-items-center">
					<Plus class="size-4" aria-hidden="true" />
				</span>
				<span>{m.collection_new_color()}</span>
			</button>
		</div>
		{#if found.error}
			<p class="text-sm text-destructive" {@attach announced('assertive')}>
				{describe(found.error, instance)}
			</p>
		{/if}
	</div>
{/if}
