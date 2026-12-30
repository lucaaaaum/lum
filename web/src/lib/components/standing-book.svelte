<script lang="ts">
	import type { Snippet } from 'svelte';
	import DocumentCover from '#lib/components/document-cover.svelte';
	import { thicknessOf } from '#lib/book-thickness.js';
	import { clothOf } from '#lib/covers.js';
	import type { Document } from '#lib/documents.js';

	let {
		document,
		children
	}: {
		document: Document;
		/** What lies on the cover, such as its badges. */
		children?: Snippet;
	} = $props();
</script>

<div
	data-slot="standing-book"
	style:--thickness={thicknessOf(document.file.pages)}
	style:--cloth={clothOf(document.id)}
>
	<div data-slot="book-body" class="relative transition-[translate] group-hover:-translate-y-0.5">
		<span data-slot="book-shadow" aria-hidden="true"></span>
		<span data-slot="book-back" aria-hidden="true"></span>
		<span data-slot="book-fore-edge" aria-hidden="true"></span>
		<span data-slot="book-head" aria-hidden="true"></span>
		<span data-slot="book-page" aria-hidden="true"></span>
		<div data-slot="book-front" class="relative">
			<DocumentCover {document} class="group-hover:shadow-md" />
			{@render children?.()}
		</div>
	</div>
</div>
