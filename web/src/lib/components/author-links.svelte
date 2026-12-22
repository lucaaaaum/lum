<script lang="ts">
	import { getLocale } from '#lib/paraglide/runtime.js';
	import AuthorLink from './author-link.svelte';

	type Agent = { id: string; name: string };

	let { authors, class: className }: { authors: Agent[]; class?: string } = $props();

	// The list reads as the locale joins names ("A, B e C"), with each name a
	// link to its author.
	const parts = $derived(
		new Intl.ListFormat(getLocale(), { type: 'conjunction' }).formatToParts(
			authors.map((author) => author.id)
		)
	);
	const byId = $derived(new Map(authors.map((author) => [author.id, author])));
</script>

{#each parts as part, index (index)}{#if part.type === 'element' && byId.get(part.value)}<AuthorLink
			agent={byId.get(part.value)!}
			class={className}
		/>{:else}{part.value}{/if}{/each}
