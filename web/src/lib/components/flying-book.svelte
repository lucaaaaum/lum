<!-- @component A book in the air between its shelf and the reader, open over blank pages or shut under its cover (DESIGN.md R126). -->
<script lang="ts" module>
	export const duration = 420;
	export const fade = 140;
</script>

<script lang="ts">
	import type { Box, Standing } from '#lib/book-opening.svelte.js';

	let {
		slot,
		standing,
		from,
		paper,
		page,
		columns,
		opened,
		shutting = false,
		fading,
		element = $bindable()
	}: {
		slot: string;
		/** How it stands on its shelf; until that is known, only its pages show. */
		standing?: Standing;
		/** Where it stands on its shelf. */
		from: Box;
		paper: string;
		/** Where its page lies in the reader, the right one when there are two. */
		page: Box;
		columns: number;
		opened: boolean;
		/** Whether it is on its way back to the shelf. */
		shutting?: boolean;
		fading: boolean;
		element?: HTMLElement;
	} = $props();

	const moved = $derived(
		opened
			? `translate(${page.left - from.left}px, ${page.top - from.top}px) scale(${page.width / from.width}, ${page.height / from.height})`
			: 'translate(0px, 0px) scale(1, 1)'
	);
</script>

<div
	bind:this={element}
	data-slot={slot}
	aria-hidden="true"
	class="flying-book"
	class:fading
	class:opened
	class:shutting
	style:--paper={paper}
	style:--duration="{duration}ms"
	style:--fade="{fade}ms"
	style:--turn={standing?.turn ?? 'none'}
	style:--ajar="{standing?.ajar ?? 0}deg"
	style:--perspective={standing?.perspective ?? '2200px'}
	style:--eye={standing ? `${standing.eye.left}px ${standing.eye.top}px` : '50% 50%'}
>
	<div
		class="book"
		style:left="{from.left}px"
		style:top="{from.top}px"
		style:width="{from.width}px"
		style:height="{from.height}px"
		style:transform={moved}
	>
		<div class="pose">
			<div
				class="thickness"
				style:--depth="{standing?.depth ?? 0}px"
				style:--book-leaves={standing?.leaves}
				{@attach (thickness) => thickness.append(...(standing?.faces ?? []))}
			></div>
			<div class="page"></div>
			<div class="leaf" class:alone={columns === 1}>
				<div class="face" {@attach (face) => standing && face.append(standing.cover)}></div>
				<div class="face inside"></div>
			</div>
		</div>
	</div>
</div>

<style>
	.flying-book {
		position: fixed;
		inset: 0;
		z-index: 60;
		overflow: hidden;
		/* On its shelf it is seen as the shelf shows it. */
		perspective: var(--perspective);
		perspective-origin: var(--eye);
		pointer-events: none;
		transition:
			opacity var(--fade) linear,
			perspective var(--duration) cubic-bezier(0, 0, 0.3, 1),
			perspective-origin var(--duration) ease;
	}

	.shutting {
		transition-timing-function: linear, cubic-bezier(0.7, 0, 1, 1), ease;
	}

	.opened {
		perspective: 2200px;
		perspective-origin: 50% 50%;
	}

	.fading {
		opacity: 0;
	}

	.book {
		position: absolute;
		transform-origin: 0 0;
		transform-style: preserve-3d;
		transition: transform var(--duration) cubic-bezier(0.3, 0.1, 0.2, 1);
	}

	.pose,
	.thickness,
	.page,
	.leaf,
	.face {
		position: absolute;
		inset: 0;
	}

	.page,
	.inside {
		background: var(--paper);
	}

	.pose {
		transform: var(--turn);
		transform-origin: 50% 100%;
		transform-style: preserve-3d;
		transition: transform var(--duration) cubic-bezier(0.3, 0.1, 0.2, 1);
	}

	.thickness {
		transform-style: preserve-3d;
	}

	/* The shadow falls on the shelf, so a book in the air has none. */
	.thickness > :global([data-slot='book-shadow']) {
		transition: opacity calc(var(--duration) / 3) linear;
	}

	.shutting .thickness > :global([data-slot='book-shadow']) {
		transition-delay: calc(var(--duration) * 2 / 3);
	}

	.opened .thickness > :global([data-slot='book-shadow']) {
		opacity: 0;
	}

	.opened .pose {
		transform: none;
	}

	.leaf {
		transform: translateZ(0.5px) rotateY(var(--ajar));
		transform-origin: 0 50%;
		transform-style: preserve-3d;
		transition: transform var(--duration) cubic-bezier(0.4, 0.1, 0.4, 1);
	}

	.opened .leaf {
		transform: translateZ(0.5px) rotateY(-180deg);
	}

	.face {
		backface-visibility: hidden;
	}

	.face > :global([data-slot='cover']) {
		width: 100%;
		height: 100%;
		/* Chromium cuts a shadowed layer in the wrong place where it crosses the page. */
		box-shadow: none;
	}

	.inside {
		transform: rotateY(180deg);
		transition: opacity calc(var(--duration) / 3) linear calc(var(--duration) * 2 / 3);
	}

	/* A shutting leaf has its blank side before it turns away from the reader. */
	.shutting .inside {
		transition-delay: 0s;
	}

	/* A reader of one page has no place for the one on the left. */
	.opened .alone .inside {
		opacity: 0;
	}
</style>
