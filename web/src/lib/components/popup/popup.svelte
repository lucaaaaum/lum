<script lang="ts" module>
	/** Where the thing a popup describes is, in the window's coordinates. */
	export type Anchor = { left: number; top: number; right: number; bottom: number };
</script>

<script lang="ts">
	import type { Snippet } from 'svelte';

	let {
		anchor,
		onpointerenter,
		onpointerleave,
		children
	}: {
		anchor: Anchor;
		onpointerenter?: () => void;
		onpointerleave?: () => void;
		children: Snippet;
	} = $props();

	const margin = 8;
	let width = $state(0);
	let height = $state(0);
	let viewport = $state({ width: window.innerWidth, height: window.innerHeight });

	// Below what it describes, as Wikipedia's previews are, unless only above
	// has room; never past the window's edges.
	const below = $derived(
		anchor.bottom + margin + height <= viewport.height || anchor.top - margin - height < 0
	);
	const top = $derived(below ? anchor.bottom + margin : anchor.top - margin - height);
	const left = $derived(Math.max(margin, Math.min(anchor.left, viewport.width - width - margin)));
</script>

<svelte:window
	onresize={() => (viewport = { width: window.innerWidth, height: window.innerHeight })}
/>

<div
	role="tooltip"
	class="fixed z-50 max-h-[min(24rem,60vh)] w-max max-w-[min(26rem,calc(100vw-1rem))] overflow-y-auto rounded-md border bg-popover p-3 text-sm text-popover-foreground shadow-md"
	style:top="{top}px"
	style:left="{left}px"
	style:visibility={width ? 'visible' : 'hidden'}
	bind:offsetWidth={width}
	bind:offsetHeight={height}
	{onpointerenter}
	{onpointerleave}
>
	{@render children()}
</div>
