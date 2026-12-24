<script lang="ts" module>
	import type { Annotation } from '#lib/annotations.js';

	/** A note and where its passage is on screen, in the pixels of the area the book fills. */
	export type PlacedNote = {
		annotation: Annotation;
		top: number;
		/** Where the passage ends in the column it starts in. */
		bottom: number;
		/** The edge of the column the note goes beside. */
		edge: number;
	};

	/** Where the notes go: in a margin of the book, or between two of its columns. */
	export type NoteSide = 'left' | 'right' | 'gutter';
</script>

<script lang="ts">
	import { Pencil, StickyNote } from '@lucide/svelte';
	import type { Anchor } from '#lib/components/popup/popup.svelte';
	import Markdown from '#lib/components/markdown.svelte';
	import { m } from '#lib/paraglide/messages.js';

	let {
		side,
		notes,
		width,
		height,
		margin,
		userId,
		pointed,
		onopen,
		onemphasize
	}: {
		side: NoteSide;
		notes: PlacedNote[];
		/** The size of the area the book fills, whose margins the notes take. */
		width: number;
		height: number;
		/** The page's margin beside the column, between its text and its edge, where the line is drawn. */
		margin: number;
		userId: string | undefined;
		/** The note whose passage the pointer is on in the book, which stands out. */
		pointed: string | null;
		onopen: (annotation: Annotation, anchor: Anchor) => void;
		/** Called with the note pointed at, so its passage stands out, and with null when none is. */
		onemphasize: (annotationId: string | null) => void;
	} = $props();

	const gap = 8;
	const narrowest = 160;
	const widest = 288;
	const iconSize = 24;

	const heights = $state<Record<string, number>>({});
	/** The note pointed at or focused here, whose passage and line stand out. */
	let held = $state<string | null>(null);
	/**
	 * The line a reader draws in the page's margin along a passage, a bracket
	 * open toward the text, level with the note beside it (DESIGN.md R113): the
	 * same in every theme, which draws it in its own ink.
	 */
	const lineWidth = 6;

	function hold(id: string | null) {
		held = id;
		onemphasize(id);
	}

	const ordered = $derived([...notes].sort((a, b) => a.top - b.top));
	const edge = $derived(Math.max(0, ...notes.map((note) => note.edge)));
	const lineLeft = $derived(
		{
			left: edge + margin / 2 - lineWidth / 2,
			gutter: edge - lineWidth / 2,
			right: edge - margin / 2 - lineWidth / 2
		}[side]
	);
	const room = $derived(side === 'gutter' ? 0 : (side === 'left' ? edge : width - edge) - 2 * gap);
	// Without room beside the column, as on a phone, each note is an icon at its
	// edge that opens it.
	const roomy = $derived(room >= narrowest);
	const noteWidth = $derived(Math.min(room, widest));
	const noteLeft = $derived(side === 'left' ? edge - gap - noteWidth : edge + gap);
	const iconLeft = $derived(
		{
			left: Math.max(edge - iconSize, 0),
			gutter: edge - iconSize / 2,
			right: Math.min(edge, width - iconSize)
		}[side]
	);
	const tallest = $derived(
		Math.max(48, Math.min(height * 0.6, height / Math.max(notes.length, 1) - gap))
	);

	// Each note sits beside its passage unless the one above needs the place:
	// it then moves down, and the last ones move back up to stay on screen.
	const tops = $derived.by(() => {
		const sizes = ordered.map(({ annotation }) =>
			roomy ? Math.min(heights[annotation.id] ?? 0, tallest) : iconSize
		);
		const tops: number[] = [];
		let next = gap;
		ordered.forEach((note, i) => {
			tops[i] = Math.max(note.top, next);
			next = tops[i] + sizes[i] + gap;
		});
		let limit = height - gap;
		for (let i = tops.length - 1; i >= 0; i--) {
			tops[i] = Math.max(gap, Math.min(tops[i], limit - sizes[i]));
			limit = tops[i] - gap;
		}
		return tops;
	});

	// A note is named by the start of its passage, so a screen reader moving
	// through the notes, in the order of their passages, can tell them apart.
	function startOf({ target }: Annotation): string {
		const words = (target.exact ?? '').replace(/\s+/g, ' ').trim().split(' ');
		return words.length > 6 ? `${words.slice(0, 6).join(' ')}…` : words.join(' ');
	}

	function open(annotation: Annotation, event: MouseEvent) {
		const element = event.currentTarget as HTMLElement;
		const { left, top, right, bottom } = (
			element.closest('[data-note]') ?? element
		).getBoundingClientRect();
		onopen(annotation, { left, top, right, bottom });
	}
</script>

{#each ordered as { annotation, top, bottom }, i (annotation.id)}
	{@const own = annotation.user.id === userId}
	{@const passage = startOf(annotation)}
	{@const who = annotation.user.name || annotation.user.username}
	{@const group = own ? annotation.collections?.[0] : undefined}
	{@const ink = annotation.collections?.[0]?.color ?? (own ? '#d9a400' : '#4a90c2')}
	{@const lit = held === annotation.id || pointed === annotation.id}
	{#if roomy}
		<span
			data-slot="margin-line"
			data-side={side}
			data-pointed={lit || undefined}
			aria-hidden="true"
			class="pointer-events-none absolute"
			style:left="{lineLeft}px"
			style:top="{top}px"
			style:width="{lineWidth}px"
			style:height="{Math.max(bottom - top, 12)}px"
			style:--group={ink}
		></span>
		<aside
			data-note
			data-slot="margin-note"
			data-side={side}
			data-pointed={lit || undefined}
			class="absolute"
			style:left="{noteLeft}px"
			style:top="{tops[i]}px"
			style:width="{noteWidth}px"
			style:--group={ink}
			aria-label={m.annotation_note_on({ passage })}
			onpointerenter={() => hold(annotation.id)}
			onpointerleave={() => hold(null)}
			bind:offsetHeight={heights[annotation.id]}
		>
			<div
				data-slot="margin-note-paper"
				class="overflow-y-auto rounded-md border border-current/15 bg-(--reader-panel) px-3 py-2 text-sm text-(--reader-text) shadow-sm"
				style:max-height="{tallest}px"
			>
				{#if own}
					<button
						class="float-right ms-2 rounded p-1 text-current/70 hover:bg-current/10 hover:text-current"
						aria-label={m.annotation_edit_note_on({ passage })}
						onclick={(event) => open(annotation, event)}
						onfocus={() => hold(annotation.id)}
						onblur={() => hold(null)}
					>
						<Pencil class="size-3.5" aria-hidden="true" />
					</button>
				{:else}
					<button
						class="mb-0.5 block rounded text-xs text-current/70 hover:text-current"
						aria-label={m.annotation_open_note_by({ who, passage })}
						onclick={(event) => open(annotation, event)}
						onfocus={() => hold(annotation.id)}
						onblur={() => hold(null)}
					>
						{who}
					</button>
				{/if}
				{#if group}
					<p data-slot="margin-note-group" class="hidden" style:--group={group.color}>
						{group.name}
					</p>
				{/if}
				{#if tops[i] > top + 4}
					<!-- Moved down below another note: it names the start of its passage, as one writes the reference on a slip. -->
					<p data-slot="margin-note-about" class="mb-1 text-xs text-current/70 italic">
						{m.annotation_note_about({ passage })}
					</p>
				{/if}
				<div data-slot="margin-note-text"><Markdown source={annotation.body ?? ''} /></div>
			</div>
		</aside>
	{:else}
		<button
			data-slot="margin-note-icon"
			class={[
				'absolute grid place-items-center rounded-full border border-current/20 bg-(--reader-panel) shadow-sm',
				own ? 'text-[#a87b00] dark:text-[#e0b030]' : 'text-[#2f6f9f] dark:text-[#7fb8e0]'
			]}
			style:border-color={annotation.collections?.[0]?.color}
			style:left="{iconLeft}px"
			style:top="{tops[i]}px"
			style:width="{iconSize}px"
			style:height="{iconSize}px"
			aria-label={own
				? m.annotation_open_note_on({ passage })
				: m.annotation_open_note_by({ who, passage })}
			onclick={(event) => open(annotation, event)}
			onfocus={() => hold(annotation.id)}
			onblur={() => hold(null)}
		>
			<StickyNote class="size-3.5" aria-hidden="true" />
		</button>
	{/if}
{/each}
