<script lang="ts">
	import { resolve } from '$app/paths';
	import { Lock } from '@lucide/svelte';
	import DocumentCover from '#lib/components/document-cover.svelte';
	import ReadingSummary from '#lib/components/reading-summary.svelte';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { type Document, authorsOf, formatOf, titleOf } from '#lib/documents.js';
	import { m } from '#lib/paraglide/messages.js';

	let { documents }: { documents: Document[] } = $props();
</script>

<ul class="grid grid-cols-2 gap-x-4 gap-y-6 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5">
	{#each documents as document (document.id)}
		<li>
			<a
				href={resolve('/(app)/documents/[document_id]', { document_id: document.id })}
				class="group grid gap-2 rounded-md outline-offset-4"
			>
				<div class="relative">
					<DocumentCover
						{document}
						class="transition-transform group-hover:-translate-y-0.5 group-hover:shadow-md"
					/>
					<div class="absolute top-1.5 right-1.5 flex items-center gap-1">
						{#if document.visibility === 'private'}
							<span class="rounded-full bg-background/80 p-1 backdrop-blur-sm">
								<Lock class="size-3" aria-label={m.visibility_private()} />
							</span>
						{/if}
						{#if !document.readable}
							<Badge variant="secondary" class="bg-background/80 backdrop-blur-sm">
								{formatOf(document)}
							</Badge>
						{/if}
					</div>
				</div>
				<div class="grid gap-0.5">
					<p class="line-clamp-2 text-sm leading-snug font-medium break-words">
						{titleOf(document)}
					</p>
					{#if authorsOf(document)}
						<p class="line-clamp-1 text-xs break-words text-muted-foreground">
							{authorsOf(document)}
						</p>
					{/if}
					{#if document.reading}
						<ReadingSummary reading={document.reading} />
					{/if}
				</div>
			</a>
		</li>
	{/each}
</ul>
