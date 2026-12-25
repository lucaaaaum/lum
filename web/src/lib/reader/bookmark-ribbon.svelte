<script lang="ts">
	import type { Annotation } from '#lib/annotations.js';
	import { m } from '#lib/paraglide/messages.js';

	/**
	 * The bookmark of the page on screen as a ribbon bound into the book's head,
	 * the same object in every theme, which chooses only its material (DESIGN.md
	 * R113): it hangs in the right margin, with its name near the tip. Pulling it
	 * back up, or clicking it, takes the bookmark off. Bookmarks of other pages
	 * are only on their list, so a page without one shows none.
	 */
	let {
		bookmarks,
		left,
		ribbon,
		onremove
	}: {
		/** The bookmarks of the page on screen. */
		bookmarks: Annotation[];
		/** Where the ribbon hangs, in the margin beside the text. */
		left: number;
		ribbon: string;
		onremove: (bookmarks: Annotation[]) => void;
	} = $props();

	/** The size every theme draws its ribbon in (R21). */
	const ribbonWidth = 28;
	const ribbonLength = 150;
	/** How far the ribbon is pulled before letting go takes the bookmark off. */
	const pull = 24;

	const name = $derived(bookmarks.find(({ body }) => body)?.body ?? '');

	let dragged = $state(0);
	let start: number | undefined;
	let pulled = false;

	function down(event: PointerEvent) {
		start = event.clientY;
		pulled = false;
		(event.currentTarget as HTMLElement).setPointerCapture(event.pointerId);
	}

	function move(event: PointerEvent) {
		if (start === undefined) {
			return;
		}
		const by = event.clientY - start;
		dragged = Math.min(0, by);
		pulled = Math.abs(by) >= pull;
	}

	function up() {
		if (start !== undefined && pulled) {
			onremove(bookmarks);
		}
		release();
	}

	function release() {
		start = undefined;
		dragged = 0;
	}

	// A pull ends in a click too, which must not act a second time.
	function clicked() {
		if (pulled) {
			pulled = false;
			return;
		}
		onremove(bookmarks);
	}
</script>

<div
	class="pointer-events-none absolute inset-x-0 top-0 z-10"
	style:--ribbon={ribbon}
	style:translate="0 {dragged}px"
>
	<button
		data-slot="bookmark"
		class="pointer-events-auto absolute top-0 flex touch-none justify-center"
		style:left="{left}px"
		style:width="{ribbonWidth}px"
		style:height="{ribbonLength}px"
		aria-pressed="true"
		aria-label={m.bookmark_remove()}
		onpointerdown={down}
		onpointermove={move}
		onpointerup={up}
		onpointercancel={release}
		onclick={clicked}
	>
		<span data-ribbon></span>
		<span data-tag><span data-card><span data-hole></span></span></span>
	</button>
	{#if name}
		<span
			data-slot="bookmark-name"
			aria-hidden="true"
			class="absolute max-w-32 truncate text-xs"
			style:left="{left + 4}px"
			style:top="{ribbonLength + 6}px"
		>
			{name}
		</span>
	{/if}
</div>
