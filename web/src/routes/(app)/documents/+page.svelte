<script lang="ts">
	import { createQuery } from '@tanstack/svelte-query';
	import { Upload } from '@lucide/svelte';
	import { describe } from '#lib/api/errors.js';
	import { documentsPerPage, documentsQuery, serverQuery } from '#lib/api/queries.js';
	import DocumentGrid from '#lib/components/document-grid.svelte';
	import DropOverlay from '#lib/components/drop-overlay.svelte';
	import UploadButton from '#lib/components/upload-button.svelte';
	import UploadStatus from '#lib/components/upload-status.svelte';
	import * as Alert from '#lib/components/ui/alert/index.js';
	import Pagination from '#lib/components/pagination.svelte';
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
		<DocumentGrid documents={documents.data.items ?? []} />

		<Pagination bind:page {pages} />
	{/if}
</div>
