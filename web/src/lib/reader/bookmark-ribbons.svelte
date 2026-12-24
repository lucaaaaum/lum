<script lang="ts">
	import type { Annotation } from '#lib/annotations.js';
	import { m } from '#lib/paraglide/messages.js';

	/**
	 * The bookmarks as ribbons bound into the book's head, the same object in
	 * every theme, which chooses only their material (DESIGN.md R113, R117):
	 * the ribbon of the page on screen hangs long in the right margin, with its
	 * name near the tip, and every other bookmark is a short tip at the head,
	 * as far along it as it is in the book. Clicking a tip, or pulling it down,
	 * goes to its page; pulling the long ribbon back up, or clicking it, takes
	 * the bookmark off.
	 */
	let {
		here,
		elsewhere,
		left,
		width,
		ribbon,
		onopen,
		onremove
	}: {
		/** The bookmarks of the page on screen. */
		here: Annotation[];
		/** The user's other bookmarks in the book. */
		elsewhere: Annotation[];
		/** Where the long ribbon hangs, in the margin beside the text, if there is room. */
		left: number | undefined;
		/** The width of the book, along which the tips stand. */
		width: number;
		ribbon: string;
		onopen: (bookmark: Annotation) => void;
		onremove: (bookmarks: Annotation[]) => void;
	} = $props();

	/** The size every theme draws its ribbon in (R21). */
	const ribbonWidth = 28;
	const tipLength = 20;
	const ribbonLength = 150;
	/** How far a ribbon is pulled before letting go takes the bookmark off or follows it. */
	const pull = 24;

	const name = $derived(here.find(({ body }) => body)?.body ?? '');
	const tips = $derived(
		elsewhere
			.map((bookmark) => ({
				bookmark,
				along: Math.min(Math.max(bookmark.target.total_progression ?? 0, 0), 1)
			}))
			.sort((a, b) => a.along - b.along)
	);

	let dragged = $state(0);
	let start: number | undefined;
	let pulled = false;

	function down(event: PointerEvent) {
		start = event.clientY;
		pulled = false;
		(event.currentTarget as HTMLElement).setPointerCapture(event.pointerId);
	}

	function move(event: PointerEvent, upward: boolean) {
		if (start === undefined) {
			return;
		}
		const by = event.clientY - start;
		dragged = upward ? Math.min(0, by) : Math.max(0, Math.min(by, pull));
		pulled = Math.abs(by) >= pull;
	}

	function up(act: () => void) {
		if (start !== undefined && pulled) {
			act();
		}
		start = undefined;
		dragged = 0;
	}

	// A pull ends in a click too, which must not act a second time.
	function clicked(act: () => void) {
		if (pulled) {
			pulled = false;
			return;
		}
		act();
	}

	function percentOf(along: number): number {
		return Math.round(along * 100);
	}
</script>

<div
	data-slot="bookmarks"
	class="pointer-events-none absolute inset-x-0 top-0 z-10"
	style:--ribbon={ribbon}
>
	{#if tips.length > 0}
		<ul aria-label={m.bookmarks()}>
			{#each tips as { bookmark, along } (bookmark.id)}
				<li>
					<button
						data-slot="bookmark"
						data-tip
						class="pointer-events-auto absolute top-0 flex touch-none justify-center"
						style:left="calc({along} * (100% - {ribbonWidth}px))"
						style:width="{ribbonWidth}px"
						style:height="{tipLength}px"
						title={bookmark.body || undefined}
						aria-label={bookmark.body
							? m.bookmark_tip_named({ name: bookmark.body, percent: percentOf(along) })
							: m.bookmark_tip({ percent: percentOf(along) })}
						onpointerdown={down}
						onpointermove={(event) => move(event, false)}
						onpointerup={() => up(() => onopen(bookmark))}
						onpointercancel={() => up(() => {})}
						onclick={() => clicked(() => onopen(bookmark))}
					>
						<span data-ribbon></span>
						<span data-tag><span data-card><span data-hole></span></span></span>
					</button>
				</li>
			{/each}
		</ul>
	{/if}
	{#if left !== undefined && here.length > 0}
		<button
			data-slot="bookmark"
			class="pointer-events-auto absolute top-0 flex touch-none justify-center"
			style:left="{left}px"
			style:width="{ribbonWidth}px"
			style:height="{ribbonLength}px"
			style:translate="0 {dragged}px"
			aria-pressed="true"
			aria-label={m.bookmark_remove()}
			onpointerdown={down}
			onpointermove={(event) => move(event, true)}
			onpointerup={() => up(() => onremove(here))}
			onpointercancel={() => up(() => {})}
			onclick={() => clicked(() => onremove(here))}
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
				style:translate="0 {dragged}px"
			>
				{name}
			</span>
		{/if}
	{/if}
</div>
