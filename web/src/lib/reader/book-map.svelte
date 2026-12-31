<script lang="ts">
	import { ChevronDown, ChevronRight } from '@lucide/svelte';
	import type { Annotation } from '#lib/annotations.js';
	import { m } from '#lib/paraglide/messages.js';
	import type { Book, Heading } from './book.js';
	import {
		PageNumbers,
		marksOf,
		pagesPerSlot,
		pathTo,
		reachedIn,
		sectionsOf,
		slotsOf,
		startOfToday,
		type Mark,
		type PageTime,
		type Reached,
		type Section,
		type Slot
	} from './book-map.js';

	let {
		book,
		title,
		times,
		page,
		share,
		annotations,
		onopen,
		onpage
	}: {
		book: Book;
		title: string;
		times: Map<number, PageTime>;
		/** The page the reader shows. */
		page: number | undefined;
		/** How much of the book was read, from 0 to 1. */
		share: number;
		annotations: Annotation[];
		onopen: (heading: Heading) => void;
		onpage: (page: number) => void;
	} = $props();

	/** The most slots a strip under a section holds, and a strip beside a chapter's name. */
	const SLOTS_UNDER = 64;
	const SLOTS_BESIDE = 24;
	/** How wide a slot of a strip is drawn. */
	const width = 7;

	const id = $props.id();
	const numbers = $derived(new PageNumbers(book.readingOrder));
	const sections = $derived.by(() => {
		const found = sectionsOf(
			book.publication.table_of_contents ?? [],
			(unitId) => book.indexOf(unitId),
			numbers
		);
		return found.length
			? found
			: [{ heading: { title, children: [] }, first: 0, end: numbers.total, children: [] }];
	});
	const hasContents = $derived((book.publication.table_of_contents ?? []).length > 0);
	// A section that holds others draws its strip under its name while
	// folded; any other draws it beside its name, so a long list of chapters
	// keeps a line each.
	const parts = $derived(sections.filter(({ children }) => children.length > 0));
	const leaves = $derived(sections.filter(({ children }) => children.length === 0));
	const perUnder = $derived(
		pagesPerSlot(Math.max(0, ...parts.map(({ first, end }) => end - first)), SLOTS_UNDER)
	);
	const perBeside = $derived(
		pagesPerSlot(Math.max(0, ...leaves.map(({ first, end }) => end - first)), SLOTS_BESIDE)
	);
	const perSlot = $derived(parts.length ? perUnder : perBeside);
	const today = startOfToday();
	const marks = $derived(marksOf(annotations, (unitId) => book.indexOf(unitId), numbers));
	const current = $derived(page === undefined ? [] : pathTo(sections, page));
	const longest = $derived(Math.max(1, ...[...times.values()].map(({ seconds }) => seconds)));
	const totalSeconds = $derived([...times.values()].reduce((sum, { seconds }) => sum + seconds, 0));

	let keyOpen = $state(false);
	let folded = $state(new Set<Section>());
	let unfolded = $state(new Set<Section>());

	// The part being read opens by itself; every other one stays folded
	// until the user opens it.
	function isOpen(section: Section): boolean {
		if (unfolded.has(section)) {
			return true;
		}
		return !folded.has(section) && current[0] === section;
	}

	function toggle(section: Section) {
		const open = isOpen(section);
		folded = new Set(folded);
		unfolded = new Set(unfolded);
		if (open) {
			unfolded.delete(section);
			folded.add(section);
		} else {
			folded.delete(section);
			unfolded.add(section);
		}
	}

	function timeOf(seconds: number): string {
		const minutes = Math.max(1, Math.round(seconds / 60));
		return minutes < 60
			? `${minutes} min`
			: `${Math.floor(minutes / 60)} h ${String(minutes % 60).padStart(2, '0')}`;
	}

	function spokenTimeOf(seconds: number): string {
		return m.book_map_minutes({ minutes: Math.max(1, Math.round(seconds / 60)) });
	}

	function describeSection(reached: Reached, seconds: number): string {
		switch (reached) {
			case 'read':
				return m.book_map_section_read({ time: spokenTimeOf(seconds) });
			case 'partial':
				return m.book_map_section_partial({ time: spokenTimeOf(seconds) });
		}
		return m.book_map_section_unread();
	}

	function marksIn(section: Section): Mark[] {
		return marks.filter(({ page }) => page >= section.first && page < section.end);
	}

	let tip = $state<{ text: string; x: number; y: number }>();
	let mapElement: HTMLElement | undefined = $state();

	function pointed(event: PointerEvent, slots: Slot[], slotWidth: number) {
		const strip = event.currentTarget as SVGElement;
		const box = strip.getBoundingClientRect();
		const slot = slots[Math.floor((event.clientX - box.left) / slotWidth)];
		const frame = mapElement?.getBoundingClientRect();
		if (!slot || !frame) {
			tip = undefined;
			return;
		}
		const pageName =
			slot.end - slot.first > 1 ? `${slot.first + 1}–${slot.end}` : `${slot.first + 1}`;
		tip = {
			text: !slot.read
				? m.book_map_slot_unread({ page: pageName })
				: slot.today
					? m.book_map_slot_tip_today({
							page: pageName,
							time: timeOf(slot.seconds * (slot.end - slot.first))
						})
					: m.book_map_slot_tip({
							page: pageName,
							time: timeOf(slot.seconds * (slot.end - slot.first))
						}),
			x: event.clientX - frame.left,
			y: box.top - frame.top
		};
	}
</script>

{#snippet mark(reached: Reached, today: boolean)}
	<svg class="mark" class:today viewBox="0 0 28 28" aria-hidden="true">
		{#if reached === 'read'}
			<path d="M6 15 l5 6 l10 -14" />
		{:else if reached === 'partial'}
			<circle cx="14" cy="14" r="7.5" />
			<path class="fill" d="M14 6.5 A7.5 7.5 0 0 1 14 21.5 Z" />
		{/if}
	</svg>
{/snippet}

{#snippet strip(section: Section, per: number, beside: boolean)}
	{@const slots = slotsOf(section, per, times, today)}
	{@const here = page !== undefined && page >= section.first && page < section.end}
	<!-- The strip repeats, page by page, what the row's name already says to a screen reader, and its button opens the same place from the keyboard. -->
	<!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_static_element_interactions -->
	<svg
		class={['strip', beside && 'beside']}
		width={slots.length * width + 2}
		height="38"
		aria-hidden="true"
		onpointermove={(event) => pointed(event, slots, width)}
		onpointerleave={() => (tip = undefined)}
		onclick={(event) => {
			const box = (event.currentTarget as SVGElement).getBoundingClientRect();
			const slot = slots[Math.floor((event.clientX - box.left) / width)];
			if (slot) onpage(slot.first);
		}}
	>
		{#each slots as slot, i (slot.first)}
			{#if slot.read}
				{@const height = Math.max(3, (slot.seconds / longest) * 19)}
				<rect
					class={['bar', slot.today ? 'today' : 'before']}
					x={i * width + 1.6}
					y={22 - height}
					width={width - 1.6}
					{height}
				/>
			{/if}
		{/each}
		<rect class="box" x="1" y="2" width={slots.length * width} height="20" />
		{#each slots as slot, i (slot.first)}
			{#if i > 0}
				<line
					class="tick"
					x1={i * width + 1}
					x2={i * width + 1}
					y1="22"
					y2={i % 10 === 0 ? 17 : 19.5}
				/>
			{/if}
		{/each}
		{#each marksIn(section) as found, i (i)}
			{@const x = Math.floor((found.page - section.first) / per) * width + 1 + width / 2}
			{#if found.kind === 'bookmark'}
				<path class="sign" d="M{x - 3} 26h6v9l-3-2.4-3 2.4z" />
			{:else if found.kind === 'note'}
				<path class="sign" d="M{x - 4} 26h8v6l-2 2h-6z" />
			{:else}
				<rect class="sign highlight" x={x - 4} y="26" width="8" height="8" />
			{/if}
		{/each}
		{#if here}
			{@const x = Math.floor((page! - section.first) / per) * width + 1 + width / 2}
			<path class="here" d="M{x} 25 l5 10 h-10 z" />
		{/if}
	</svg>
{/snippet}

{#snippet row(section: Section, depth: number, per: number)}
	{@const { reached, seconds } = reachedIn(section, times)}
	{@const readToday =
		slotsOf(section, section.end - section.first || 1, times, today)[0]?.today ?? false}
	{@const isHere =
		current.at(-1) === section || (depth === 0 && current[0] === section && !isOpen(section))}
	{@const open = section.children.length > 0 && isOpen(section)}
	{@const described = `${id}-${section.first}-${depth}`}
	<li class={['section', `depth-${depth}`, reached]}>
		<div class="row">
			{#if isHere}
				<span class="here-label" aria-hidden="true">
					<span>{m.book_map_here()}</span>
					<svg viewBox="0 0 40 12"><path d="M2 7 C14 5 24 6 36 6 M30 2 l6 4 -6 4" /></svg>
				</span>
			{/if}
			{@render mark(reached, readToday)}
			{#if section.children.length}
				<button
					class="fold"
					aria-expanded={open}
					aria-label={open
						? m.book_map_fold({ title: section.heading.title })
						: m.book_map_open({ title: section.heading.title })}
					onclick={() => toggle(section)}
				>
					{#if open}<ChevronDown />{:else}<ChevronRight />{/if}
				</button>
			{/if}
			<button
				class="name"
				aria-describedby={described}
				aria-current={isHere ? 'location' : undefined}
				disabled={!section.heading.unit_id && hasContents}
				onclick={() => onopen(section.heading)}
			>
				<span class="title">{section.heading.title}</span>
				{#if section.children.length}
					<span class="count">{m.book_map_sections({ count: section.children.length })}</span>
				{/if}
			</button>
			<span id={described} class="sr-only">{describeSection(reached, seconds)}</span>
			{#if section.children.length === 0}
				{@render strip(section, per, true)}
			{/if}
			<span class="leader" aria-hidden="true"></span>
			<span class="page" aria-label={m.book_map_page({ page: section.first + 1 })}>
				{section.first + 1}
			</span>
			<span class="time" aria-hidden="true">{reached === 'unread' ? '' : timeOf(seconds)}</span>
		</div>
		{#if section.children.length > 0 && !open}
			<div class="under">{@render strip(section, perUnder, false)}</div>
		{/if}
		{#if open}
			{@const childPer = pagesPerSlot(
				Math.max(...section.children.map(({ first, end }) => end - first)),
				SLOTS_BESIDE
			)}
			<ol class="children">
				{#each section.children as child (child.first)}
					{@render row(child, depth + 1, childPer)}
				{/each}
			</ol>
		{/if}
	</li>
{/snippet}

<div
	class="book-map"
	data-slot="book-map"
	bind:this={mapElement}
	style:--hatch="url(#{id}-hatch)"
	style:--highlight="url(#{id}-highlight)"
	style:--graphite="url(#{id}-graphite)"
>
	<svg class="defs" width="0" height="0" aria-hidden="true">
		<defs>
			<pattern
				id="{id}-hatch"
				width="3"
				height="3"
				patternUnits="userSpaceOnUse"
				patternTransform="rotate(45)"
			>
				<line x1="0" y1="0" x2="0" y2="3" />
			</pattern>
			<pattern
				id="{id}-highlight"
				width="2.5"
				height="2.5"
				patternUnits="userSpaceOnUse"
				patternTransform="rotate(-45)"
			>
				<line x1="0" y1="0" x2="0" y2="2.5" />
			</pattern>
			<filter id="{id}-graphite" x="-10%" y="-10%" width="120%" height="120%">
				<feTurbulence
					type="fractalNoise"
					baseFrequency="0.9"
					numOctaves="2"
					seed="4"
					result="noise"
				/>
				<feDisplacementMap in="SourceGraphic" in2="noise" scale="1.6" result="drawn" />
				<feTurbulence
					type="fractalNoise"
					baseFrequency="2.2"
					numOctaves="1"
					seed="9"
					result="grain"
				/>
				<feColorMatrix
					in="grain"
					type="matrix"
					values="0 0 0 0 0  0 0 0 0 0  0 0 0 0 0  0 0 0 -1.4 1.25"
					result="paper"
				/>
				<feComposite in="drawn" in2="paper" operator="in" />
			</filter>
		</defs>
	</svg>

	<div class="head">
		<div class="top">
			<p class="book">{title}</p>
			<div class="totals">
				<p class="share">{m.book_map_read_share({ share: Math.round(share * 100) })}</p>
				{#if totalSeconds > 0}
					<p class="total">{m.book_map_total_time({ time: timeOf(totalSeconds) })}</p>
				{/if}
			</div>
			<button
				class="key-toggle"
				aria-expanded={keyOpen}
				aria-controls="{id}-key"
				aria-label={keyOpen ? m.book_map_hide_key() : m.book_map_show_key()}
				onclick={() => (keyOpen = !keyOpen)}
			>
				{keyOpen ? '✕' : '?'}
			</button>
		</div>
		<div id="{id}-key" class="key" hidden={!keyOpen}>
			<ul>
				<li>{@render mark('read', false)}{m.book_map_read()}</li>
				<li>{@render mark('partial', false)}{m.book_map_partial()}</li>
				<li>
					<svg class="swatch" viewBox="0 0 14 14" aria-hidden="true">
						<rect class="before" x="1" y="1" width="12" height="12" />
					</svg>{m.book_map_before()}
				</li>
				<li>
					<svg class="swatch" viewBox="0 0 14 14" aria-hidden="true">
						<rect class="today" x="1" y="1" width="12" height="12" />
					</svg>{m.book_map_today()}
				</li>
				<li>
					<svg class="swatch" viewBox="0 0 14 14" aria-hidden="true">
						<path class="here" d="M7 3 l5 10 h-10 z" />
					</svg>{m.book_map_where()}
				</li>
			</ul>
			<p>{m.book_map_taller()} {m.book_map_slot_pages({ pages: perSlot })}</p>
		</div>
	</div>

	{#if !hasContents}
		<p class="no-contents">{m.book_map_no_contents()}</p>
	{/if}
	<ol class="sections">
		{#each sections as section (section.first)}
			{@render row(section, 0, perBeside)}
		{/each}
	</ol>

	{#if tip}
		<p class="tip" role="presentation" style:left="{tip.x}px" style:top="{tip.y}px">{tip.text}</p>
	{/if}
</div>

<style>
	.book-map {
		position: relative;
		--pencil: color-mix(in srgb, var(--foreground) 62%, transparent);
		--pencil-strong: color-mix(in srgb, var(--foreground) 88%, transparent);
		--hand: 'Caveat', cursive;
		/* Pencil written as text is a little darker than the drawing, so it reads at AA's contrast. */
		--pencil-text: color-mix(in srgb, var(--pencil) 70%, var(--pencil-strong));
		color: var(--foreground);
	}
	:global([data-theme='plain']) .book-map {
		--pencil: var(--muted-foreground);
		--pencil-strong: var(--foreground);
		--hand: inherit;
	}
	.defs {
		position: absolute;
	}
	.defs line {
		stroke: var(--pencil);
		stroke-width: 1.9;
	}
	.head {
		position: sticky;
		top: 0;
		z-index: 2;
		background: var(--popover);
	}
	.top {
		display: flex;
		align-items: flex-end;
		justify-content: space-between;
		gap: 1rem;
		padding-block: 0.25rem 0.5rem;
		border-bottom: 1px solid var(--border);
	}
	.book {
		flex: 1;
		min-width: 0;
		margin: 0;
		padding-inline-start: 4.8rem;
		font-family: var(--font-title, inherit);
		font-size: 1.35rem;
		font-weight: 600;
		line-height: 1.2;
	}
	.totals {
		text-align: end;
	}
	.totals p {
		margin: 0;
		line-height: 1.1;
	}
	.share {
		font-family: var(--hand);
		font-size: 1.5rem;
		color: var(--pencil-strong);
	}
	.total {
		font-family: var(--hand);
		font-size: 1.2rem;
		color: var(--pencil-text);
	}
	:global([data-theme='plain']) .share {
		font-size: 1rem;
	}
	:global([data-theme='plain']) .total {
		font-size: 0.875rem;
	}
	.key-toggle {
		display: grid;
		place-items: center;
		width: 1.75rem;
		height: 1.75rem;
		flex: none;
		border: 1px solid var(--border);
		border-radius: 999px;
		color: var(--muted-foreground);
		font-weight: 700;
	}
	.key {
		padding-block: 0.5rem;
		padding-inline-start: 4.8rem;
		border-bottom: 1px solid var(--border);
		font-size: 0.8125rem;
		color: var(--muted-foreground);
	}
	.key[hidden] {
		display: none;
	}
	.key ul {
		display: flex;
		flex-wrap: wrap;
		gap: 0.25rem 0.9rem;
	}
	.key li {
		display: inline-flex;
		align-items: center;
		gap: 0.3rem;
	}
	.key p {
		margin-top: 0.25rem;
	}
	.swatch {
		width: 0.9rem;
		height: 0.9rem;
	}
	.swatch .before {
		fill: var(--hatch);
	}
	.swatch .today,
	.swatch .here {
		fill: var(--pencil-strong);
	}
	.no-contents {
		margin-top: 0.75rem;
		font-size: 0.875rem;
		color: var(--muted-foreground);
	}
	.sections,
	.children {
		display: grid;
	}
	.sections {
		padding-top: 0.5rem;
		/* The margin to the left of the ticks is where "you are here" is written. */
		padding-inline-start: 4.8rem;
	}
	.section.depth-0 {
		margin-top: 0.4rem;
	}
	.row {
		position: relative;
		display: flex;
		align-items: center;
		gap: 0.35rem;
		min-height: 2.25rem;
	}
	.depth-1 > .row {
		padding-inline-start: 1.6rem;
	}
	.mark {
		width: 1.5rem;
		height: 1.5rem;
		flex: none;
		fill: none;
		stroke: var(--pencil);
		stroke-width: 2.1;
		stroke-linecap: round;
		stroke-linejoin: round;
		filter: var(--graphite);
	}
	.mark.today {
		stroke: var(--pencil-strong);
	}
	.mark .fill {
		fill: var(--pencil);
		stroke: none;
	}
	.depth-1 > .row > .mark {
		margin-inline-start: -1.6rem;
		margin-inline-end: 1.6rem;
	}
	.fold {
		display: grid;
		place-items: center;
		flex: none;
		width: 1.5rem;
		height: 1.5rem;
		color: var(--muted-foreground);
	}
	.fold :global(svg) {
		width: 1rem;
		height: 1rem;
	}
	.name {
		display: inline-flex;
		align-items: baseline;
		gap: 0.5rem;
		min-width: 0;
		text-align: start;
	}
	.name:not(:disabled):hover .title {
		text-decoration: underline;
	}
	.title {
		font-family: var(--font-title, inherit);
		font-size: 1rem;
	}
	:global([data-theme='plain']) .title {
		font-family: inherit;
		font-size: inherit;
	}
	.depth-0 > .row .title {
		font-variant: small-caps;
		letter-spacing: 0.04em;
		font-weight: 600;
	}
	.count {
		font-size: 0.75rem;
		color: var(--muted-foreground);
		white-space: nowrap;
	}
	.unread > .row .title,
	.unread > .row .page {
		color: var(--muted-foreground);
	}
	.leader {
		flex: 1;
		min-width: 1rem;
		border-bottom: 1.5px dotted color-mix(in srgb, var(--muted-foreground) 55%, transparent);
		transform: translateY(0.3rem);
	}
	.page {
		font-variant-numeric: tabular-nums;
		font-size: 0.875rem;
	}
	.time {
		width: 3.6rem;
		flex: none;
		font-family: var(--hand);
		font-size: 1.15rem;
		color: var(--pencil-text);
		white-space: nowrap;
	}
	:global([data-theme='plain']) .time {
		font-size: 0.8125rem;
	}
	.here-label {
		position: absolute;
		inset-inline-end: calc(100% + 0.1rem);
		bottom: calc(50% - 0.55rem);
		display: flex;
		flex-direction: column;
		align-items: flex-end;
		width: max-content;
		max-width: 4.6rem;
		font-family: var(--hand);
		font-size: 1.05rem;
		line-height: 1;
		text-align: end;
		color: var(--pencil-strong);
	}
	.here-label svg {
		width: 2.2rem;
		height: 0.7rem;
		fill: none;
		stroke: var(--pencil-strong);
		stroke-width: 1.6;
		stroke-linecap: round;
		filter: var(--graphite);
	}
	:global([data-theme='plain']) .here-label {
		font-size: 0.75rem;
	}
	.under {
		padding-inline-start: 2rem;
	}
	.strip {
		flex: none;
		cursor: pointer;
		filter: var(--graphite);
	}
	.strip.beside {
		margin-inline-start: 0.5rem;
		translate: 0 0.5rem;
	}
	.strip .box {
		fill: none;
		stroke: var(--pencil);
		stroke-width: 1;
	}
	.strip .tick {
		stroke: var(--pencil);
		stroke-width: 0.8;
	}
	.strip .before {
		fill: var(--hatch);
	}
	.strip .today,
	.strip .here {
		fill: var(--pencil-strong);
	}
	.strip .sign {
		fill: none;
		stroke: var(--muted-foreground);
		stroke-width: 1.1;
	}
	.strip .sign.highlight {
		fill: var(--highlight);
		stroke: none;
	}
	:global([data-theme='plain']) .mark,
	:global([data-theme='plain']) .strip,
	:global([data-theme='plain']) .here-label svg {
		filter: none;
	}
	.tip {
		position: absolute;
		z-index: 3;
		translate: -50% calc(-100% - 0.4rem);
		padding: 0.3rem 0.55rem;
		border-radius: 0.375rem;
		background: var(--foreground);
		color: var(--background);
		font-size: 0.8125rem;
		white-space: nowrap;
		pointer-events: none;
	}
</style>
