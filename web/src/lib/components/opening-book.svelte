<!-- @component The book that opens over the screens as the reader loads, its blank pages growing into the reader's (DESIGN.md R126). -->
<script lang="ts">
	import { onMount } from 'svelte';
	import {
		type Box,
		bookOpening,
		endOpening,
		landBook,
		pageOfReader
	} from '#lib/book-opening.svelte.js';
	import FlyingBook, { duration, fade } from './flying-book.svelte';

	let {
		cover,
		from,
		turn,
		ajar,
		paper
	}: { cover: HTMLElement; from: Box; turn: string; ajar: number; paper: string } = $props();

	const narrowestSpread = 800;
	const barsOfReader = 140;

	let element: HTMLElement | undefined = $state();
	let opened = $state(false);
	let fading = $state(false);
	let columns = $state(1);
	let page = $state.raw<Box>(untouched());

	function untouched(): Box {
		return from;
	}

	onMount(() => {
		// The browser only moves the book from a place it has already drawn it in.
		element?.getBoundingClientRect();
		opened = true;
		let movedAt = performance.now();
		let frame = requestAnimationFrame(function follow(now) {
			const reader = pageOfReader();
			const target = reader?.page ?? likelyPage();
			columns = reader?.columns ?? columns;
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
</script>

<!-- Whoever acts before the book is open wants the reader, not the movement. -->
<svelte:window onkeydown={endOpening} onpointerdown={endOpening} />

<FlyingBook
	slot="opening-book"
	bind:element
	{cover}
	{from}
	{turn}
	{ajar}
	{paper}
	{page}
	{columns}
	{opened}
	{fading}
/>
