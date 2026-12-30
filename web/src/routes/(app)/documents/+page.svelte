<script lang="ts">
	import SteadyLabel from '#lib/components/steady-label.svelte';
	import { goto } from '$app/navigation';
	import { page as currentPage } from '$app/state';
	import { createQuery, keepPreviousData } from '@tanstack/svelte-query';
	import { Upload } from '@lucide/svelte';
	import { describe } from '#lib/api/errors.js';
	import { documentsPerPage, documentsQuery, serverQuery } from '#lib/api/queries.js';
	import DocumentFilterBar from '#lib/components/document-filter-bar.svelte';
	import DocumentGrid from '#lib/components/document-grid.svelte';
	import DropOverlay from '#lib/components/drop-overlay.svelte';
	import UploadButton from '#lib/components/upload-button.svelte';
	import UploadStatus from '#lib/components/upload-status.svelte';
	import * as Alert from '#lib/components/ui/alert/index.js';
	import Pagination from '#lib/components/pagination.svelte';
	import { Button } from '#lib/components/ui/button/index.js';
	import { type DocumentFilters, documentsHref, filtersFrom } from '#lib/document-filters.js';
	import { m } from '#lib/paraglide/messages.js';
	import { Uploads } from '#lib/uploads.svelte.js';

	const server = createQuery(serverQuery);
	const instance = $derived(server.data?.name ?? 'lum');

	const filters = $derived(filtersFrom(currentPage.url.searchParams));
	const filtered = $derived(Object.keys(filters).length > 0);

	let page = $state(0);
	const documents = createQuery(() => ({
		...documentsQuery(page, filters),
		placeholderData: keepPreviousData
	}));
	const total = $derived(documents.data?.total_count ?? 0);
	const pages = $derived(Math.max(1, Math.ceil(total / documentsPerPage)));

	$effect(() => {
		void filters;
		page = 0;
	});

	function filter(next: DocumentFilters, replace = false) {
		goto(documentsHref(next), {
			replace,
			reset: false
		});
	}

	const uploads = new Uploads(() => instance);
</script>

<svelte:head>
	<title>{m.documents()} · {instance}</title>
</svelte:head>

<DropOverlay onfiles={(files) => uploads.add(files)} />

<div class="grid grid-cols-1 gap-6">
	<div class="flex flex-wrap items-center justify-between gap-4">
		<h1 data-slot="plate" class="text-2xl font-semibold">{m.documents()}</h1>
		<UploadButton onfiles={(files) => uploads.add(files)} />
	</div>

	<UploadStatus {uploads} />

	{#if filtered || total > 0}
		<DocumentFilterBar {filters} onchange={filter} />
	{/if}

	{#if documents.error}
		<Alert.Root variant="destructive">
			<Alert.Description>{describe(documents.error, instance)}</Alert.Description>
		</Alert.Root>
	{:else if documents.data && total === 0 && filtered}
		<div
			data-slot="panel"
			class="flex flex-col items-center gap-3 rounded-lg border bg-card p-10 text-center text-sm text-muted-foreground"
		>
			<p class="font-medium text-foreground">{m.filters_nothing()}</p>
			<Button variant="outline" size="sm" onclick={() => filter({})}>
				<SteadyLabel label={m.filters_clear()} />
			</Button>
		</div>
	{:else if documents.data && total === 0}
		<div
			data-slot="panel"
			class="flex flex-col items-center gap-2 rounded-lg border bg-card p-10 text-center text-sm text-muted-foreground"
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
