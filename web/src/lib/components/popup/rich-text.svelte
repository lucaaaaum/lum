<script lang="ts">
	import { tagOf, type RichNode } from '#lib/rich-text.js';
	import RichText from './rich-text.svelte';

	let { nodes }: { nodes: RichNode[] } = $props();
</script>

{#each nodes as node, index (index)}
	{#if typeof node === 'string'}{node}{:else if tagOf(node)}<svelte:element this={tagOf(node)}>
			<RichText nodes={node.children} />
		</svelte:element>{:else}<RichText nodes={node.children} />{/if}
{/each}
