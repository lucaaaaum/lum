<script lang="ts" module>
	import type { RichNode, RichParagraph } from '#lib/rich-text.js';

	/** Where a link leads: an element of a unit (none for its own), or a site. */
	export type Destination =
		{ unit: string | null; fragment: string; link: unknown } | { href: string };

	/** What pointing at a link in the book shows: a note, a passage, or a site. */
	export type Preview =
		| { kind: 'note'; unitId: string; body: RichParagraph[] }
		| { kind: 'link'; unitId: string; title: RichNode[]; body: RichParagraph[] }
		| { kind: 'external'; href: string };
</script>

<script lang="ts">
	import Popup, { type Anchor } from '#lib/components/popup/popup.svelte';
	import RichText from '#lib/components/popup/rich-text.svelte';
	import { m } from '#lib/paraglide/messages.js';
	import { BookOpen, Globe, Mail, Phone, StickyNote } from '@lucide/svelte';

	let {
		preview,
		anchor,
		locked,
		lockDelay,
		onpointerenter,
		onpointerleave,
		onlinkenter,
		onlinkleave,
		onlinkclick
	}: {
		preview: Preview;
		anchor: Anchor;
		locked: boolean;
		lockDelay: number;
		onpointerenter: () => void;
		onpointerleave: () => void;
		onlinkenter: (node: RichNode & object, element: HTMLElement) => void;
		onlinkleave: () => void;
		onlinkclick: (node: RichNode & object) => void;
	} = $props();

	function iconOf(preview: Preview) {
		if (preview.kind === 'note') return StickyNote;
		if (preview.kind === 'link') return BookOpen;
		if (/^mailto:/i.test(preview.href)) return Mail;
		if (/^tel:/i.test(preview.href)) return Phone;
		return Globe;
	}

	function addressOf(href: string): { site: string; rest: string } {
		const url = URL.parse(href);
		if (!url || !url.host) {
			return { site: href.replace(/^(mailto|tel):/i, ''), rest: '' };
		}
		return { site: url.host.replace(/^www\./, ''), rest: href };
	}
</script>

{#snippet link(node: RichNode & object, text: import('svelte').Snippet)}
	<span
		role="link"
		tabindex="0"
		class="cursor-pointer underline decoration-primary/50 underline-offset-2 hover:decoration-primary"
		onpointerenter={(event) => onlinkenter(node, event.currentTarget)}
		onpointerleave={onlinkleave}
		onclick={() => onlinkclick(node)}
		onkeydown={(event) => event.key === 'Enter' && onlinkclick(node)}
	>
		{@render text()}
	</span>
{/snippet}

<Popup {anchor} {locked} {lockDelay} {onpointerenter} {onpointerleave}>
	{@const Icon = iconOf(preview)}
	<div class="font-serif leading-relaxed">
		<p class="mb-1 flex items-center gap-1.5 font-sans text-xs text-muted-foreground">
			<Icon class="size-3.5 shrink-0" aria-hidden="true" />
			{#if preview.kind === 'note'}
				{m.reader_preview_note()}
			{:else if preview.kind === 'link'}
				{m.reader_preview_passage()}
			{:else}
				{m.reader_preview_external()}
			{/if}
		</p>
		{#if preview.kind === 'external'}
			{@const address = addressOf(preview.href)}
			<p class="font-sans font-semibold">{address.site}</p>
			{#if address.rest}
				<p class="mt-0.5 font-sans text-xs break-all text-muted-foreground">{address.rest}</p>
			{/if}
		{:else}
			{#if preview.kind === 'link' && preview.title.length}
				<p class="mb-1 font-semibold"><RichText nodes={preview.title} {link} /></p>
			{/if}
			{#each preview.body as paragraph, index (index)}
				<p class="not-first:mt-2"><RichText nodes={paragraph} {link} /></p>
			{/each}
		{/if}
	</div>
</Popup>
