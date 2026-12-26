<!-- @component The book that opens over the screens as the reader loads, its blank pages growing into the reader's (DESIGN.md R126). -->
<script lang="ts">
	import { onMount } from 'svelte';
	import { type Box, bookOpening, endOpening, landBook } from '#lib/book-opening.svelte.js';

	let {
		cover,
		from,
		turn,
		ajar,
		paper
	}: { cover: HTMLElement; from: Box; turn: string; ajar: number; paper: string } = $props();

	const duration = 420;
	const fade = 140;
	const narrowestSpread = 800;
	const barsOfReader = 140;

	let leaf: HTMLElement;
	let opened = $state(false);
	let fading = $state(false);
	let columns = $state(1);
	let page = $state.raw<Box>(untouched());

	function untouched(): Box {
		return from;
	}

	onMount(() => {
		// The browser only moves the book from a place it has already drawn it in.
		leaf.getBoundingClientRect();
		opened = true;
		let movedAt = performance.now();
		let frame = requestAnimationFrame(function follow(now) {
			const target = pageOfReader() ?? likelyPage();
			if (differ(target, page)) {
				page = target;
				movedAt = now;
			}
			if (bookOpening.readable && now - movedAt >= duration) {
				landBook();
				fading = true;
				ending = setTimeout(endOpening, fade);
				return;
			}
			frame = requestAnimationFrame(follow);
		});
		let ending: ReturnType<typeof setTimeout> | undefined;
		return () => {
			cancelAnimationFrame(frame);
			clearTimeout(ending);
		};
	});

	/** The reader's only page, or the right one of its two. */
	function pageOfReader(): Box | undefined {
		const book = document.querySelector<HTMLElement>('main [data-slot="book"]');
		const box = book?.getBoundingClientRect();
		if (!book || !box?.width || !box.height) {
			return undefined;
		}
		columns = Number(book.dataset.columns) === 2 ? 2 : 1;
		const width = box.width / columns;
		return { left: box.right - width, top: box.top, width, height: box.height };
	}

	/** Where to head until the reader knows its page: about where a window of this size has it. */
	function likelyPage(): Box {
		const spread = window.innerWidth >= narrowestSpread;
		columns = spread ? 2 : 1;
		const height = window.innerHeight - barsOfReader;
		const whole = Math.min(window.innerWidth - 40, height * (spread ? 1.7 : 0.8));
		const width = whole / columns;
		return {
			left: (window.innerWidth + whole) / 2 - width,
			top: barsOfReader / 2,
			width,
			height
		};
	}

	function differ(one: Box, other: Box): boolean {
		return (['left', 'top', 'width', 'height'] as const).some(
			(side) => Math.abs(one[side] - other[side]) > 1
		);
	}

	const moved = $derived(
		`translate(${page.left - from.left}px, ${page.top - from.top}px) scale(${page.width / from.width}, ${page.height / from.height})`
	);
</script>

<!-- Whoever acts before the book is open wants the reader, not the movement. -->
<svelte:window onkeydown={endOpening} onpointerdown={endOpening} />

<div
	data-slot="opening-book"
	aria-hidden="true"
	class:fading
	class:opened
	style:--paper={paper}
	style:--duration="{duration}ms"
	style:--fade="{fade}ms"
	style:--turn={turn}
	style:--ajar="{ajar}deg"
	style:--eye="{from.left + from.width / 2}px {from.top + from.height * 0.4}px"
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
			<div class="page"></div>
			<div class="leaf" class:alone={columns === 1} bind:this={leaf}>
				<div class="face" {@attach (face) => face.append(cover)}></div>
				<div class="face inside"></div>
			</div>
		</div>
	</div>
</div>

<style>
	[data-slot='opening-book'] {
		position: fixed;
		inset: 0;
		z-index: 60;
		overflow: hidden;
		perspective: 2200px;
		/* It starts seen from where its shelf saw it. */
		perspective-origin: var(--eye);
		pointer-events: none;
		transition:
			opacity var(--fade) linear,
			perspective-origin var(--duration) ease;
	}

	.opened {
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

	/* A reader of one page has no place for the one on the left. */
	.opened .alone .inside {
		opacity: 0;
	}
</style>
