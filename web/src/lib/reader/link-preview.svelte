<script lang="ts" module>
	import type { Annotation } from '#lib/annotations.js';
	import type { RichNode, RichParagraph } from '#lib/rich-text.js';

	/** Where a link leads: an element of a unit (none for its own), or a site. */
	export type Destination =
		{ unit: string | null; fragment: string; link: unknown } | { href: string };

	/** What pointing in the book shows: a note of the book's, a passage, a site, or a note a reader wrote on a passage. */
	export type Preview =
		| { kind: 'note'; unitId: string; body: RichParagraph[] }
		| { kind: 'link'; unitId: string; title: RichNode[]; body: RichParagraph[] }
		| { kind: 'external'; href: string }
		| { kind: 'annotation'; annotation: Annotation; own: boolean };
</script>

<script lang="ts">
	import CollectionDot from '#lib/components/collection-dot.svelte';
	import Markdown from '#lib/components/markdown.svelte';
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

	function kindOf(preview: Preview) {
		if (preview.kind === 'note') return { icon: StickyNote, label: m.reader_preview_note() };
		if (preview.kind === 'annotation') {
			const { user } = preview.annotation;
			return {
				icon: StickyNote,
				label: preview.own ? m.annotation_note() : user.name || user.username
			};
		}
		if (preview.kind === 'link') return { icon: BookOpen, label: m.reader_preview_passage() };
		if (/^mailto:/i.test(preview.href)) return { icon: Mail, label: m.reader_preview_email() };
		if (/^tel:/i.test(preview.href)) return { icon: Phone, label: m.reader_preview_phone() };
		return { icon: Globe, label: m.reader_preview_external() };
	}

	function addressOf(href: string): { site: string; rest: string } {
		const url = URL.parse(href);
		if (!url || !url.host) {
			return { site: decodeURIComponent(url?.pathname ?? href), rest: '' };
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
	{@const kind = kindOf(preview)}
	<div class="font-serif leading-relaxed">
		<p class="mb-1 flex items-center gap-1.5 font-sans text-xs text-muted-foreground">
			<kind.icon class="size-3.5 shrink-0" aria-hidden="true" />
			{kind.label}
			{#if preview.kind === 'annotation' && preview.own}
				{#each preview.annotation.collections ?? [] as collection (collection.id)}
					<span aria-hidden="true">·</span>
					<CollectionDot color={collection.color} />
					<span class="min-w-0 truncate">{collection.name}</span>
				{/each}
			{/if}
		</p>
		{#if preview.kind === 'annotation'}
			<div class="font-sans"><Markdown source={preview.annotation.body ?? ''} /></div>
		{:else if preview.kind === 'external'}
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
