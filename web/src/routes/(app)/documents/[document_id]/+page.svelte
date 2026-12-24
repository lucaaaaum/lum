<script lang="ts">
	import { announced } from '#lib/announcer.svelte.js';
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import { createMutation, createQuery } from '@tanstack/svelte-query';
	import { BookOpen, ChevronLeft, Download, FileScan, LoaderCircle } from '@lucide/svelte';
	import { api, bodyOf } from '#lib/api/client.js';
	import { describe } from '#lib/api/errors.js';
	import {
		documentQuery,
		meQuery,
		publicSettingsQuery,
		publicationQuery,
		queryClient,
		readingQuery,
		readingsQuery,
		serverQuery
	} from '#lib/api/queries.js';
	import AuthorLinks from '#lib/components/author-links.svelte';
	import DocumentAccessibility from '#lib/components/document-accessibility.svelte';
	import DocumentCover from '#lib/components/document-cover.svelte';
	import DocumentRemoval from '#lib/components/document-removal.svelte';
	import DocumentShelves from '#lib/components/document-shelves.svelte';
	import ChoiceField from '#lib/components/choice-field.svelte';
	import ReadingFields from '#lib/components/reading-fields.svelte';
	import ReadingSummary from '#lib/components/reading-summary.svelte';
	import SwitchField from '#lib/components/switch-field.svelte';
	import * as Alert from '#lib/components/ui/alert/index.js';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import { Textarea } from '#lib/components/ui/textarea/index.js';
	import {
		type Document,
		download,
		formatDate,
		formatOf,
		formatSize,
		titleOf
	} from '#lib/documents.js';
	import { m } from '#lib/paraglide/messages.js';
	import { formatProgress } from '#lib/readings.js';

	type Draft = Pick<Document, 'visibility' | 'downloadable'> & { description: string };

	const server = createQuery(serverQuery);
	const instance = $derived(server.data?.name ?? 'lum');
	const me = createQuery(meQuery);
	const publicSettings = createQuery(publicSettingsQuery);
	const ownersChooseDownloads = $derived(
		publicSettings.data?.documents.download === 'owner_choice'
	);

	const documentId = $derived(page.params.document_id ?? '');
	const document = createQuery(() => documentQuery(documentId));
	const owned = $derived(me.data !== undefined && document.data?.owner_id === me.data.id);
	const reading = createQuery(() => readingQuery(documentId));
	// Only a PDF can be pages of images with no text, which a screen reader
	// cannot read; the reader would open it all the same.
	const pdf = $derived(
		document.data?.readable && document.data.file.media_type === 'application/pdf'
	);
	const publication = createQuery(() => ({ ...publicationQuery(documentId), enabled: !!pdf }));
	const readings = createQuery(() => readingsQuery(documentId));
	const shareable = $derived(publicSettings.data?.reading.visibility === 'user_choice');
	const position = $derived(reading.data?.position);

	let draft = $state<Draft | null>(null);
	let draftOf = '';
	$effect(() => {
		if (document.data && draftOf !== document.data.id) {
			draftOf = document.data.id;
			draft = draftFrom(document.data);
		}
	});

	function draftFrom(document: Document): Draft {
		return {
			description: document.description ?? '',
			visibility: document.visibility,
			downloadable: document.downloadable
		};
	}

	const changed = $derived(
		draft !== null &&
			document.data !== undefined &&
			JSON.stringify(draft) !== JSON.stringify(draftFrom(document.data))
	);

	const save = createMutation(() => ({
		mutationFn: (changes: Draft) =>
			bodyOf(
				api.PATCH('/documents/{document_id}', {
					params: { path: { document_id: documentId } },
					body: changes
				})
			),
		onSuccess: (saved: Document) => {
			queryClient.setQueryData(documentQuery(saved.id).queryKey, saved);
			queryClient.invalidateQueries({ queryKey: ['documents', 'list'] });
			draft = draftFrom(saved);
		}
	}));

	const visibilityOptions = $derived([
		{ value: 'private' as const, label: m.visibility_private(), hint: m.visibility_private_hint() },
		{
			value: 'public' as const,
			label: m.visibility_public(),
			hint: m.visibility_public_hint({ instance })
		}
	]);

	const fetchFile = createMutation(() => ({
		mutationFn: (document: Document) => download(document)
	}));
</script>

<svelte:head>
	<title>{document.data ? titleOf(document.data) : m.documents()} · {instance}</title>
</svelte:head>

<div class="grid gap-6">
	<a
		href={resolve('/(app)/documents')}
		class="flex w-fit items-center gap-1 text-sm text-muted-foreground hover:text-foreground"
	>
		<ChevronLeft class="size-4" aria-hidden="true" />{m.documents()}
	</a>

	{#if document.error}
		<Alert.Root variant="destructive">
			<Alert.Description>
				{describe(document.error, instance, { 404: m.document_not_found() })}
			</Alert.Description>
		</Alert.Root>
	{:else if document.data}
		{@const shown = document.data}
		<header class="flex items-end gap-4 sm:gap-6">
			<DocumentCover document={shown} class="w-28 shrink-0 sm:w-36" />
			<div class="grid min-w-0 gap-1">
				<h1 class="text-2xl font-semibold break-words">{titleOf(shown)}</h1>
				{#if shown.manifestation?.subtitle}
					<p class="text-lg break-words text-muted-foreground">{shown.manifestation.subtitle}</p>
				{/if}
				{#if shown.manifestation?.authors?.length}
					<p class="break-words"><AuthorLinks authors={shown.manifestation.authors} /></p>
				{/if}
			</div>
		</header>

		<div class="flex flex-wrap items-center gap-3">
			{#if shown.readable}
				<Button href={resolve('/(app)/documents/[document_id]/read', { document_id: shown.id })}>
					<BookOpen />{position
						? m.continue_reading({ progress: formatProgress(position.total_progression) })
						: m.read()}
				</Button>
			{/if}
			{#if shown.can_download}
				<Button
					variant={shown.readable ? 'outline' : 'default'}
					onclick={() => fetchFile.mutate(shown)}
					disabled={fetchFile.isPending}
				>
					{#if fetchFile.isPending}
						<LoaderCircle class="animate-spin" />{m.downloading()}
					{:else}
						<Download />{m.download()}
					{/if}
				</Button>
			{/if}
			<Badge variant="secondary">{formatOf(shown)}</Badge>
			<span class="text-sm text-muted-foreground">{formatSize(shown.file.size)}</span>
		</div>

		{#if pdf && publication.data?.textless}
			<Alert.Root>
				<FileScan />
				<Alert.Title>{m.document_textless()}</Alert.Title>
				<Alert.Description>{m.document_textless_hint()}</Alert.Description>
			</Alert.Root>
		{/if}
		{#if fetchFile.error}
			<Alert.Root variant="destructive">
				<Alert.Description>
					{describe(fetchFile.error, instance, { 403: m.download_refused() })}
				</Alert.Description>
			</Alert.Root>
		{/if}
		{#if shown.manifestation}
			<DocumentAccessibility accessibility={shown.manifestation.accessibility} />
		{/if}
		{#if reading.data}
			<section class="grid gap-4 border-t pt-6" aria-labelledby="your-reading">
				<h2 id="your-reading" class="text-lg font-medium">{m.your_reading()}</h2>
				<ReadingFields {documentId} reading={reading.data} {shareable} {instance} />
				{#if position}
					<div class="grid gap-2">
						<span class="text-sm font-medium">{m.reading_progress()}</span>
						<div class="flex items-center gap-3 text-sm text-muted-foreground">
							<span
								class="h-1.5 w-32 overflow-hidden rounded-full bg-muted"
								role="progressbar"
								aria-label={m.reading_progress()}
								aria-valuemin={0}
								aria-valuemax={100}
								aria-valuenow={Math.round(position.total_progression * 100)}
							>
								<span
									class="block h-full bg-foreground/60"
									style:width="{position.total_progression * 100}%"
								></span>
							</span>
							{#if reading.data.last_read_at}
								{m.reading_last_read({
									progress: formatProgress(position.total_progression),
									date: formatDate(reading.data.last_read_at)
								})}
							{/if}
						</div>
					</div>
				{/if}
			</section>
		{/if}
		<DocumentShelves documentId={shown.id} {instance} />

		{#if readings.data?.items?.length}
			<section class="grid gap-3 border-t pt-6" aria-labelledby="other-readers">
				<h2 id="other-readers" class="text-lg font-medium">{m.other_readers()}</h2>
				<ul class="grid gap-2">
					{#each readings.data.items as other (other.user.id)}
						<li class="flex flex-wrap items-center justify-between gap-x-4 gap-y-1 text-sm">
							<span class="font-medium">{other.user.name || other.user.username}</span>
							<ReadingSummary reading={other.reading} />
						</li>
					{/each}
				</ul>
			</section>
		{/if}

		<dl class="grid gap-x-6 gap-y-2 text-sm sm:grid-cols-[max-content_1fr]">
			{#if shown.manifestation?.publication_date}
				<dt class="text-muted-foreground">{m.published()}</dt>
				<dd>{shown.manifestation.publication_date}</dd>
			{/if}
			{#if shown.original_filename}
				<dt class="text-muted-foreground">{m.file_name()}</dt>
				<dd class="break-all">{shown.original_filename}</dd>
			{/if}
			<dt class="text-muted-foreground">{m.added()}</dt>
			<dd>{formatDate(shown.created_at)}</dd>
			{#if !owned}
				<dt class="text-muted-foreground">{m.visibility()}</dt>
				<dd>
					{shown.visibility === 'private' ? m.visibility_private() : m.visibility_public()}
				</dd>
			{/if}
		</dl>

		{#if owned && draft}
			<form
				class="grid gap-6 border-t pt-6"
				onsubmit={(event) => {
					event.preventDefault();
					if (draft) {
						save.mutate($state.snapshot(draft));
					}
				}}
			>
				<div class="grid gap-2">
					<Label for="description">{m.description()}</Label>
					<Textarea id="description" bind:value={draft.description} maxlength={4000} rows={5} />
				</div>

				<ChoiceField
					bind:value={draft.visibility}
					name="visibility"
					legend={m.visibility()}
					options={visibilityOptions}
				/>

				{#if ownersChooseDownloads}
					<SwitchField
						bind:checked={draft.downloadable}
						id="downloadable"
						label={m.downloadable()}
						hint={m.downloadable_hint()}
					/>
				{/if}

				{#if save.error}
					<Alert.Root variant="destructive">
						<Alert.Description class="whitespace-pre-line">
							{describe(save.error, instance)}
						</Alert.Description>
					</Alert.Root>
				{/if}

				<div class="flex items-center gap-3">
					<Button type="submit" disabled={!changed || save.isPending}>{m.save()}</Button>
					{#if changed}
						<Button
							variant="ghost"
							onclick={() => (draft = draftFrom(shown))}
							disabled={save.isPending}
						>
							{m.discard_changes()}
						</Button>
					{:else if save.isSuccess}
						<span class="text-sm text-muted-foreground" {@attach announced()}>{m.saved()}</span>
					{/if}
				</div>
			</form>
		{:else if shown.description}
			<p class="border-t pt-6 break-words whitespace-pre-line">{shown.description}</p>
		{/if}

		{#if owned}
			<DocumentRemoval document={shown} {instance} />
		{/if}
	{/if}
</div>
