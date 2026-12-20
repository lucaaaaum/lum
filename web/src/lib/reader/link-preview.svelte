<script lang="ts" module>
	import type { Anchor } from '#lib/components/popup/popup.svelte';
	import type { RichNode, RichParagraph } from '#lib/rich-text.js';

	/** What pointing at a link in the book shows: a note, a passage, or a site. */
	export type Preview = { anchor: Anchor } & (
		| { kind: 'note'; body: RichParagraph[] }
		| { kind: 'link'; title: RichNode[]; body: RichParagraph[] }
		| { kind: 'external'; href: string }
	);
</script>

<script lang="ts">
	import Popup from '#lib/components/popup/popup.svelte';
	import RichText from '#lib/components/popup/rich-text.svelte';
	import { m } from '#lib/paraglide/messages.js';

	let {
		preview,
		onpointerenter,
		onpointerleave
	}: { preview: Preview; onpointerenter: () => void; onpointerleave: () => void } = $props();

	function addressOf(href: string): { site: string; rest: string } {
		const url = URL.parse(href);
		if (!url || !url.host) {
			return { site: href.replace(/^(mailto|tel):/i, ''), rest: '' };
		}
		return { site: url.host.replace(/^www\./, ''), rest: href };
	}
</script>

<Popup anchor={preview.anchor} {onpointerenter} {onpointerleave}>
	<div class="font-serif leading-relaxed">
		{#if preview.kind === 'external'}
			{@const address = addressOf(preview.href)}
			<p class="font-sans text-xs text-muted-foreground">{m.reader_preview_external()}</p>
			<p class="mt-1 font-sans font-semibold">{address.site}</p>
			{#if address.rest}
				<p class="mt-0.5 font-sans text-xs break-all text-muted-foreground">{address.rest}</p>
			{/if}
		{:else}
			{#if preview.kind === 'note'}
				<p class="mb-1 font-sans text-xs text-muted-foreground">{m.reader_preview_note()}</p>
			{:else if preview.title.length}
				<p class="mb-1 font-semibold"><RichText nodes={preview.title} /></p>
			{/if}
			{#each preview.body as paragraph, index (index)}
				<p class="not-first:mt-2"><RichText nodes={paragraph} /></p>
			{/each}
		{/if}
	</div>
</Popup>
