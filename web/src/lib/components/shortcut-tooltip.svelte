<script lang="ts">
	import { Tooltip } from 'bits-ui';
	import type { Snippet } from 'svelte';
	import { type Action, shownKeys } from '#lib/shortcuts.svelte.js';

	let {
		action,
		label,
		trigger
	}: {
		/** The action whose keys the tooltip shows; the control declares them in `aria-keyshortcuts` itself. */
		action: Action;
		label: string;
		/** The control, given the props that show the tooltip while it is pointed at or focused. */
		trigger: Snippet<[Record<string, unknown>]>;
	} = $props();

	const keys = $derived(shownKeys(action));
</script>

<Tooltip.Root delayDuration={500}>
	<Tooltip.Trigger>
		{#snippet child({ props })}
			{@render trigger(props)}
		{/snippet}
	</Tooltip.Trigger>
	<Tooltip.Portal>
		<Tooltip.Content
			sideOffset={6}
			class="z-50 flex items-center gap-2 rounded-md bg-foreground px-2 py-1 text-xs text-background shadow-md"
		>
			{label}
			{#if keys}
				<kbd class="rounded border border-background/40 px-1 font-sans">{keys}</kbd>
			{/if}
		</Tooltip.Content>
	</Tooltip.Portal>
</Tooltip.Root>
