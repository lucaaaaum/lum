<script lang="ts">
	import { resolve } from '$app/paths';
	import { createQuery } from '@tanstack/svelte-query';
	import { ChevronLeft, ChevronRight, Lock, Upload } from '@lucide/svelte';
	import { describe } from '#lib/api/errors.js';
	import {
		documentsPerPage,
		documentsQuery,
		mySettingsQuery,
		publicSettingsQuery,
		serverQuery
	} from '#lib/api/queries.js';
	import DropOverlay from '#lib/components/drop-overlay.svelte';
	import SwitchField from '#lib/components/switch-field.svelte';
	import UploadButton from '#lib/components/upload-button.svelte';
	import UploadStatus from '#lib/components/upload-status.svelte';
	import * as Alert from '#lib/components/ui/alert/index.js';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { authorsOf, formatDate, formatOf, formatSize, titleOf } from '#lib/documents.js';
	import { m } from '#lib/paraglide/messages.js';
	import { Uploads } from '#lib/uploads.svelte.js';

	const server = createQuery(serverQuery);
	const instance = $derived(server.data?.name ?? 'lum');

	let page = $state(0);
	const documents = createQuery(() => documentsQuery(page));
	const total = $derived(documents.data?.total_count ?? 0);
	const pages = $derived(Math.max(1, Math.ceil(total / documentsPerPage)));

	const uploads = new Uploads(() => instance);
	const publicSettings = createQuery(publicSettingsQuery);
	const mySettings = createQuery(mySettingsQuery);
	const ownersChooseDownloads = $derived(
		publicSettings.data?.documents.download === 'owner_choice'
	);

	let downloadable = $state<{ value: boolean } | null>(null);
	$effect(() => {
		if (mySettings.data && downloadable === null) {
			downloadable = { value: mySettings.data.default_document_downloadable };
		}
	});

	function add(files: FileList) {
		uploads.add(files, ownersChooseDownloads ? downloadable?.value : undefined);
	}
</script>

<svelte:head>
	<title>{m.documents()} · {instance}</title>
</svelte:head>

<DropOverlay onfiles={add} />

<div class="grid gap-6">
	<div class="flex items-center justify-between gap-4">
		<h1 class="text-2xl font-semibold">{m.documents()}</h1>
		<UploadButton onfiles={add} />
	</div>

	{#if ownersChooseDownloads && downloadable}
		<SwitchField
			bind:checked={downloadable.value}
			id="upload-downloadable"
			label={m.downloadable()}
			hint={m.upload_downloadable_hint()}
		/>
	{/if}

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
		<ul class="divide-y rounded-lg border">
			{#each documents.data.items ?? [] as document (document.id)}
				<li>
					<a
						href={resolve('/(app)/documents/[document_id]', { document_id: document.id })}
						class="grid gap-1 p-3 transition-colors hover:bg-muted/50 sm:p-4"
					>
						<div class="flex items-start justify-between gap-3">
							<p class="min-w-0 font-medium break-words">{titleOf(document)}</p>
							<div class="flex shrink-0 items-center gap-1.5">
								{#if document.visibility === 'private'}
									<Lock
										class="size-3.5 text-muted-foreground"
										aria-label={m.visibility_private()}
									/>
								{/if}
								<Badge variant="secondary">{formatOf(document)}</Badge>
							</div>
						</div>
						{#if authorsOf(document)}
							<p class="text-sm break-words">{authorsOf(document)}</p>
						{/if}
						<p class="text-xs text-muted-foreground">
							{formatSize(document.file.size)} · {m.added_on({
								date: formatDate(document.created_at)
							})}
						</p>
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
