<script lang="ts">
	import { createQuery } from '@tanstack/svelte-query';
	import type { CollectionScope } from '#lib/annotation-collections.js';
	import { annotationCollectionsQuery } from '#lib/api/queries.js';
	import { m } from '#lib/paraglide/messages.js';

	/**
	 * The annotations panel as a notebook with a tab for each group of the
	 * book, "All" first, the same in every theme (DESIGN.md R113): the tab
	 * chosen stands in front. Only the groups this book uses get a tab, a page
	 * of them; the others are still found by the search under the tabs.
	 */
	let {
		documentId,
		chosen = $bindable([]),
		tabbed = $bindable(true),
		count = $bindable(0)
	}: {
		documentId: string;
		/** The groups whose highlights the notebook shows, none for all of them. */
		chosen?: string[];
		/** Whether a tab stands for what is chosen, which several groups or one without a tab have none for. */
		tabbed?: boolean;
		/** How many groups have a tab. */
		count?: number;
	} = $props();

	const perPage = 8;
	const own = createQuery(() =>
		annotationCollectionsQuery(
			{ usable_in: documentId, scope: 'one_document' satisfies CollectionScope },
			0,
			perPage
		)
	);
	const wide = createQuery(() =>
		annotationCollectionsQuery(
			{ document_id: documentId, scope: 'every_document' satisfies CollectionScope },
			0,
			perPage
		)
	);
	const tabs = $derived(
		[...(own.data?.items ?? []), ...(wide.data?.items ?? [])].filter(
			(group, i, all) => all.findIndex(({ id }) => id === group.id) === i
		)
	);
	const current = $derived.by(() => {
		if (chosen.length === 0) {
			return '';
		}
		return chosen.length === 1 && tabs.some(({ id }) => id === chosen[0]) ? chosen[0] : null;
	});

	$effect(() => {
		count = tabs.length;
		tabbed = current !== null || own.isPending || wide.isPending;
	});

	function choose(id: string) {
		chosen = id ? [id] : [];
	}

	// The tabs are one choice, moved through with the arrow keys (APG radio group).
	function moved(event: KeyboardEvent) {
		const keys = ['ArrowRight', 'ArrowDown', 'ArrowLeft', 'ArrowUp', 'Home', 'End'];
		if (!keys.includes(event.key)) {
			return;
		}
		event.preventDefault();
		const all = [
			...(event.currentTarget as HTMLElement).querySelectorAll<HTMLElement>('[role="radio"]')
		];
		const at = all.indexOf(event.target as HTMLElement);
		const next =
			event.key === 'Home'
				? 0
				: event.key === 'End'
					? all.length - 1
					: (at + (event.key === 'ArrowRight' || event.key === 'ArrowDown' ? 1 : -1) + all.length) %
						all.length;
		all[next]?.focus();
		all[next]?.click();
	}
</script>

{#snippet tab(id: string, name: string, color?: string, ofThisBook = false)}
	<button
		type="button"
		role="radio"
		data-slot="notebook-tab"
		aria-checked={current === id}
		tabindex={current === id || (current === null && id === '') ? 0 : -1}
		class="flex max-w-40 shrink-0 items-center gap-1.5 rounded-t-md px-3 py-1.5 text-sm"
		style:--tab-color={color}
		onclick={(event) => {
			choose(id);
			event.currentTarget.scrollIntoView({ block: 'nearest', inline: 'nearest' });
		}}
	>
		{#if color}<span data-tab-ink aria-hidden="true" class="size-2.5 shrink-0 rounded-sm"
			></span>{/if}
		<span class="truncate">{name}</span>
		{#if ofThisBook}<span class="sr-only">({m.collection_of_this_book()})</span>{/if}
	</button>
{/snippet}

<!-- svelte-ignore a11y_interactive_supports_focus -->
<div
	role="radiogroup"
	aria-label={m.notebook_tabs()}
	data-slot="notebook-tabs"
	class="-mb-px flex items-end gap-1 overflow-x-auto"
	onkeydown={moved}
>
	{@render tab('', m.notebook_all())}
	{#each tabs as group (group.id)}
		{@render tab(group.id, group.name, group.color, group.document !== undefined)}
	{/each}
</div>
