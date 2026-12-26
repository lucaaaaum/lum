<!-- @component The book that shuts over the screens as the reader is left, back to its cover (DESIGN.md R50, R126). -->
<script lang="ts">
	import { onMount, tick } from 'svelte';
	import { bookClosing, endClosing } from '#lib/book-closing.svelte.js';
	import { type Box, type Standing, standingAs } from '#lib/book-opening.svelte.js';
	import { coverOnScreen } from '#lib/book-transition.js';
	import FlyingBook, { duration, fade } from './flying-book.svelte';

	let {
		documentId,
		page,
		columns,
		paper
	}: { documentId: string; page: Box; columns: number; paper: string } = $props();

	/** How long the screen may take to show its books before the pages give way to it. */
	const longestWait = 400;

	let element: HTMLElement | undefined = $state();
	let standing = $state.raw<Standing>();
	let from = $state.raw<Box>();
	let opened = $state(true);
	let fading = $state(false);

	onMount(() => {
		let arrivedAt: number | undefined;
		let shutAt: number | undefined;
		let ending: ReturnType<typeof setTimeout> | undefined;
		let watching: MutationObserver | undefined;

		const leave = () => {
			standing?.taken.style.removeProperty('visibility');
			fading = true;
			ending = setTimeout(endClosing, fade);
		};

		const shut = async (cover: HTMLElement) => {
			standing = standingAs(cover);
			from = standing.from;
			standing.taken.style.visibility = 'hidden';
			watching = keepAlike(cover, standing.cover);
			await tick();
			// The browser only moves the book from a place it has already drawn it in.
			element?.getBoundingClientRect();
			opened = false;
		};

		let frame = requestAnimationFrame(function follow(now) {
			if (standing) {
				shutAt ??= now;
				const { left, top, width, height } = standing.taken.getBoundingClientRect();
				from = { left, top, width, height };
				if (now - shutAt >= duration || !standing.taken.isConnected) {
					leave();
					return;
				}
			} else if (bookClosing.arrived) {
				arrivedAt ??= now;
				const cover = coverOnScreen(documentId);
				if (cover) {
					shut(cover);
				} else if (showsOtherBooks() || now - arrivedAt >= longestWait) {
					leave();
					return;
				}
			}
			frame = requestAnimationFrame(follow);
		});
		return () => {
			cancelAnimationFrame(frame);
			clearTimeout(ending);
			watching?.disconnect();
			standing?.taken.style.removeProperty('visibility');
		};
	});

	function showsOtherBooks(): boolean {
		return document.querySelector('[data-slot="cover"][data-book]') !== null;
	}

	/** The cover's image may come only after the book started to shut. */
	function keepAlike(cover: HTMLElement, copy: HTMLElement): MutationObserver {
		const observer = new MutationObserver(() => {
			copy.replaceChildren(...[...cover.childNodes].map((node) => node.cloneNode(true)));
			copy.toggleAttribute('data-drawn', cover.hasAttribute('data-drawn'));
		});
		observer.observe(cover, { childList: true, subtree: true, attributes: true });
		return observer;
	}
</script>

<!-- Whoever acts before the book is shut wants the screen, not the movement. -->
<svelte:window onkeydown={endClosing} onpointerdown={endClosing} />

{#key standing}
	<FlyingBook
		slot="closing-book"
		bind:element
		cover={standing?.cover}
		from={from ?? page}
		turn={standing?.turn ?? 'none'}
		ajar={standing?.ajar ?? 0}
		{paper}
		{page}
		{columns}
		{opened}
		shutting
		{fading}
	/>
{/key}
