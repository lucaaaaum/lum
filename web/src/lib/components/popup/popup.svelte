<script lang="ts" module>
	/** Where the thing a popup describes is, in the window's coordinates. */
	export type Anchor = { left: number; top: number; right: number; bottom: number };
</script>

<script lang="ts">
	import type { Snippet } from 'svelte';

	let {
		anchor,
		locked = true,
		lockDelay = 0,
		role = 'tooltip',
		label,
		onpointerenter,
		onpointerleave,
		children
	}: {
		anchor: Anchor;
		/** Whether the popup stays while the pointer is on it; until then a bar fills over lockDelay. */
		locked?: boolean;
		lockDelay?: number;
		/** A dialog holds something to do; a tooltip only describes. */
		role?: 'tooltip' | 'dialog';
		label?: string;
		onpointerenter?: () => void;
		onpointerleave?: () => void;
		children: Snippet;
	} = $props();

	let element = $state<HTMLElement>();

	// A popup the user acts in hands focus back, when it closes, to what had
	// it before: the control that opened it, or the book's frame for one opened
	// from a selection, so focus is never lost to the page's start.
	$effect(() => {
		if (role !== 'dialog') {
			return;
		}
		const opener = document.activeElement as HTMLElement | null;
		return () => {
			const lost =
				!document.activeElement ||
				document.activeElement === document.body ||
				element?.contains(document.activeElement);
			if (lost && opener?.isConnected && opener !== document.body) {
				opener.focus({ preventScroll: true });
			}
		};
	});

	const margin = 8;
	let width = $state(0);
	let height = $state(0);
	let viewport = $state({ width: window.innerWidth, height: window.innerHeight });

	// Below what it describes, as Wikipedia's previews are, unless only above
	// has room; never past the window's edges.
	const below = $derived(
		anchor.bottom + margin + height <= viewport.height || anchor.top - margin - height < 0
	);
	const top = $derived(
		Math.max(
			margin,
			Math.min(
				below ? anchor.bottom + margin : anchor.top - margin - height,
				viewport.height - height - margin
			)
		)
	);
	const left = $derived(Math.max(margin, Math.min(anchor.left, viewport.width - width - margin)));
	// Where neither side has room for all of it, it takes the larger one and
	// scrolls, rather than cover what it describes.
	const minHeight = 160;
	const room = $derived(
		Math.max(minHeight, viewport.height - anchor.bottom - 2 * margin, anchor.top - 2 * margin)
	);
</script>

<svelte:window
	onresize={() => (viewport = { width: window.innerWidth, height: window.innerHeight })}
/>

<div
	bind:this={element}
	data-slot="popup"
	{role}
	aria-label={label}
	class={[
		'fixed z-50 w-max max-w-[min(26rem,calc(100vw-1rem))] overflow-hidden rounded-md border bg-popover text-sm text-popover-foreground shadow-md transition-colors motion-reduce:transition-none',
		locked && 'border-primary/50'
	]}
	style:top="{top}px"
	style:left="{left}px"
	style:opacity={width ? 1 : 0}
	bind:offsetWidth={width}
	bind:offsetHeight={height}
	{onpointerenter}
	{onpointerleave}
>
	<div class="overflow-y-auto p-3" style:max-height="min(24rem, 60vh, {room}px)">
		{@render children()}
	</div>
	{#if !locked}
		<div
			class="lock absolute bottom-0 left-0 h-0.5 bg-primary/60"
			style:animation-duration="{lockDelay}ms"
		></div>
	{/if}
</div>

<style>
	.lock {
		animation: fill linear forwards;
	}

	@media (prefers-reduced-motion: reduce) {
		.lock {
			display: none;
		}
	}

	@keyframes fill {
		from {
			width: 0;
		}
		to {
			width: 100%;
		}
	}
</style>
