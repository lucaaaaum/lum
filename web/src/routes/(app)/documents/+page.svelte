<script lang="ts">
	import { resolve } from '$app/paths';
	import { createQuery } from '@tanstack/svelte-query';
	import { ChevronLeft, ChevronRight, Lock, Upload } from '@lucide/svelte';
	import { describe } from '#lib/api/errors.js';
	import { documentsPerPage, documentsQuery, serverQuery } from '#lib/api/queries.js';
	import DocumentCover from '#lib/components/document-cover.svelte';
	import DropOverlay from '#lib/components/drop-overlay.svelte';
	import UploadButton from '#lib/components/upload-button.svelte';
	import UploadStatus from '#lib/components/upload-status.svelte';
	import * as Alert from '#lib/components/ui/alert/index.js';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { authorsOf, formatOf, titleOf } from '#lib/documents.js';
	import ReadingSummary from '#lib/components/reading-summary.svelte';
	import { m } from '#lib/paraglide/messages.js';
	import { Uploads } from '#lib/uploads.svelte.js';

	const server = createQuery(serverQuery);
	const instance = $derived(server.data?.name ?? 'lum');

	let page = $state(0);
	const documents = createQuery(() => documentsQuery(page));
	const total = $derived(documents.data?.total_count ?? 0);
	const pages = $derived(Math.max(1, Math.ceil(total / documentsPerPage)));

	const uploads = new Uploads(() => instance);
</script>

<svelte:head>
	<title>{m.documents()} · {instance}</title>
</svelte:head>

<DropOverlay onfiles={(files) => uploads.add(files)} />

<div class="grid gap-6">
	<div class="flex items-center justify-between gap-4">
		<h1 class="text-2xl font-semibold">{m.documents()}</h1>
		<UploadButton onfiles={(files) => uploads.add(files)} />
	</div>

	<UploadStatus {uploads} />

	{#if documents.error}
		<Alert.Root variant="destructive">
			<Alert.Description>{describe(documents.error, instance)}</Alert.Description>
		</Alert.Root>
	{:else if documents.data && total === 0}
		<div
			class="flex flex-col items-center gap-2 rounded-lg border border-dashed p-10 text-center text-sm text-muted-foreground"
		>
			<Upload class="size-8" aria-hidden="true" />
			<p class="font-medium text-foreground">{m.documents_empty()}</p>
			<p>{m.upload_prompt()}</p>
			<p>{m.upload_formats()}</p>
		</div>
	{:else if documents.data}
		<ul class="grid grid-cols-2 gap-x-4 gap-y-6 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5">
			{#each documents.data.items ?? [] as document (document.id)}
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

		{#if pages > 1}
			<nav class="flex items-center justify-between gap-3 text-sm" aria-label={m.pagination()}>
				<Button variant="outline" size="sm" disabled={page === 0} onclick={() => page--}>
					<ChevronLeft />{m.previous()}
				</Button>
				<span class="text-muted-foreground">{m.page_of({ page: page + 1, pages })}</span>
				<Button variant="outline" size="sm" disabled={page + 1 >= pages} onclick={() => page++}>
					{m.next()}<ChevronRight />
				</Button>
			</nav>
		{/if}
	{/if}
</div>
