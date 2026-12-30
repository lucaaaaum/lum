<script lang="ts">
	import { createQuery } from '@tanstack/svelte-query';
	import { type CoverWidth, coverQuery, queryClient } from '#lib/api/queries.js';
	import { clothOf } from '#lib/covers.js';
	import { type Document, authorsOf, titleOf } from '#lib/documents.js';
	import { cn } from '#lib/utils.js';

	let {
		document,
		bare = false,
		width = 320,
		class: className
	}: {
		document: Document;
		/** Leaves the title and authors out of a missing cover, for covers too small to read them. */
		bare?: boolean;
		/** How many pixels wide the image comes, twice what a dense screen draws it at. */
		width?: CoverWidth;
		class?: string;
	} = $props();

	let element = $state<HTMLElement>();
	let near = $state(false);
	$effect(() => {
		if (!element || near) {
			return;
		}
		const observer = new IntersectionObserver(
			(entries) => {
				if (entries.some((entry) => entry.isIntersecting)) {
					near = true;
				}
			},
			{ rootMargin: '400px' }
		);
		observer.observe(element);
		return () => observer.disconnect();
	});

	const cover = createQuery(() => ({
		...coverQuery(document.id, width),
		// The shelf's copy stands in for the larger one until it comes.
		placeholderData: () => queryClient.getQueryData<Blob | null>(coverQuery(document.id).queryKey),
		enabled: near && document.readable
	}));

	let url = $state<string>();
	$effect(() => {
		const image = cover.data;
		if (!image) {
			url = undefined;
			return;
		}
		const objectUrl = URL.createObjectURL(image);
		url = objectUrl;
		return () => URL.revokeObjectURL(objectUrl);
	});
	let broken = $state(false);
</script>

<div
	bind:this={element}
	data-slot="cover"
	data-book={bare ? undefined : document.id}
	data-drawn={url && !broken ? undefined : ''}
	style:--cloth={clothOf(document.id)}
	class={cn('relative aspect-[2/3] overflow-hidden rounded-md bg-muted shadow-sm', className)}
>
	{#if url && !broken}
		<img src={url} alt="" class="size-full object-cover" onerror={() => (broken = true)} />
	{:else if bare}
		<div
			class="size-full bg-gradient-to-br from-muted to-muted-foreground/20"
			aria-hidden="true"
		></div>
	{:else}
		<div
			class="flex size-full flex-col justify-between gap-2 bg-gradient-to-br from-muted to-muted-foreground/20 p-3 text-left"
			aria-hidden="true"
		>
			<p class="line-clamp-5 font-serif text-sm leading-snug font-semibold break-words">
				{titleOf(document)}
			</p>
			{#if authorsOf(document)}
				<p class="line-clamp-2 text-xs break-words text-muted-foreground">{authorsOf(document)}</p>
			{/if}
		</div>
	{/if}
</div>
