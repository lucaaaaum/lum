<script lang="ts">
	import type { Snippet } from 'svelte';
	import { tagOf, type RichNode } from '#lib/rich-text.js';
	import RichText from './rich-text.svelte';

	let {
		nodes,
		link
	}: {
		nodes: RichNode[];
		/** Draws a link; without it, a link's text is drawn as plain text. */
		link?: Snippet<[node: RichNode & object, text: Snippet]>;
	} = $props();
</script>

{#each nodes as node, index (index)}
	{#if typeof node === 'string'}{node}{:else if node.tag === 'a' && link}{#snippet text()}<RichText
				nodes={node.children}
				{link}
			/>{/snippet}{@render link(node, text)}{:else if tagOf(node)}<svelte:element
			this={tagOf(node)}
		>
			<RichText nodes={node.children} {link} />
		</svelte:element>{:else}<RichText nodes={node.children} {link} />{/if}
{/each}
