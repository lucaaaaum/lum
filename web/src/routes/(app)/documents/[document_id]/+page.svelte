<script lang="ts">
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import { createMutation, createQuery } from '@tanstack/svelte-query';
	import {
		BookOpen,
		BookSearch,
		ChevronLeft,
		Download,
		FileScan,
		LoaderCircle
	} from '@lucide/svelte';
	import { describe } from '#lib/api/errors.js';
	import {
		documentQuery,
		meQuery,
		publicSettingsQuery,
		publicationQuery,
		queryClient,
		readingQuery,
		readerProfilesQuery,
		readingsQuery,
		serverQuery
	} from '#lib/api/queries.js';
	import AuthorLinks from '#lib/components/author-links.svelte';
	import DateSlip from '#lib/components/date-slip.svelte';
	import DocumentAccessibility from '#lib/components/document-accessibility.svelte';
	import DocumentCover from '#lib/components/document-cover.svelte';
	import BookSummary from '#lib/components/book-summary.svelte';
	import OwnerNote from '#lib/components/owner-note.svelte';
	import DocumentSettings from '#lib/components/document-settings.svelte';
	import DocumentShelves from '#lib/components/document-shelves.svelte';
	import IdentificationDialog from '#lib/components/identification-dialog.svelte';
	import Panel from '#lib/components/panel.svelte';
	import ReadingFields from '#lib/components/reading-fields.svelte';
	import ReadingSummary from '#lib/components/reading-summary.svelte';
	import * as Alert from '#lib/components/ui/alert/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import SteadyLabel from '#lib/components/steady-label.svelte';
	import SteadyText from '#lib/components/steady-text.svelte';
	import * as Tabs from '#lib/components/ui/tabs/index.js';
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

	const server = createQuery(serverQuery);
	const instance = $derived(server.data?.name ?? 'lum');
	const me = createQuery(meQuery);
	const publicSettings = createQuery(publicSettingsQuery);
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
	// The book opens into pages of the color this device reads on.
	createQuery(() => ({ ...readerProfilesQuery(), enabled: document.data?.readable === true }));
	const shareable = $derived(publicSettings.data?.reading.visibility === 'user_choice');
	const position = $derived(reading.data?.position);
	let tab = $state('reading');
	let slip = $state<DateSlip>();
	let identifying = $state(false);

	const fetchFile = createMutation(() => ({
		mutationFn: (document: Document) => download(document)
	}));
</script>

<svelte:head>
	<title>{document.data ? titleOf(document.data) : m.documents()} · {instance}</title>
</svelte:head>

<div class="grid grid-cols-1 gap-6">
	<a
		href={resolve('/(app)/documents')}
		data-slot="plate"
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
		<Panel>
			{@const summary = shown.summaries?.[0]}
			<div data-slot="record" data-noted={shown.owner_note ? '' : undefined}>
				<div data-slot="book-stand" class="group relative w-[min(7rem,31vw)] self-start sm:w-48">
					<span data-slot="book-page" aria-hidden="true"></span>
					<div data-slot="book-front">
						<DocumentCover
							document={shown}
							width={window.matchMedia('(width >= 40rem)').matches ? 640 : 320}
						/>
					</div>
					{#if shown.readable}
						<a
							href={resolve('/(app)/documents/[document_id]/read', { document_id: shown.id })}
							data-slot="cover-link"
							onpointerdown={() => queryClient.prefetchQuery(publicationQuery(shown.id))}
							aria-hidden="true"
							tabindex="-1"
							class="absolute inset-0 rounded-md"
						></a>
					{/if}
				</div>
				<header class="grid content-start gap-1">
					<h1 class="text-2xl font-semibold wrap-anywhere sm:text-3xl">{titleOf(shown)}</h1>
					{#if shown.manifestation?.subtitle}
						<p class="text-lg break-words text-muted-foreground">{shown.manifestation.subtitle}</p>
					{/if}
					{#if shown.manifestation?.authors?.length}
						<p class="break-words"><AuthorLinks authors={shown.manifestation.authors} /></p>
					{/if}
				</header>
				{#if shown.owner_note}
					<OwnerNote document={shown} {owned} {instance} />
				{/if}
				<div data-slot="record-actions" class="flex flex-wrap items-center gap-2">
					{#if shown.readable}
						<Button
							href={resolve('/(app)/documents/[document_id]/read', { document_id: shown.id })}
							onpointerdown={() => queryClient.prefetchQuery(publicationQuery(shown.id))}
						>
							<BookOpen /><SteadyLabel
								label={position
									? m.continue_reading({ progress: formatProgress(position.total_progression) })
									: m.read()}
							/>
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
								<Download /><SteadyLabel label={m.download()} />
							{/if}
						</Button>
					{/if}
					{#if shown.manifestation}
						<DocumentAccessibility accessibility={shown.manifestation.accessibility} />
					{/if}
				</div>
				{#if summary}
					<div data-slot="record-summary"><BookSummary {summary} /></div>
				{/if}
			</div>
			{#if shown.can_identify && !shown.manifestation}
				<Alert.Root>
					<BookSearch />
					<Alert.Title>{m.identify_unknown()}</Alert.Title>
					<Alert.Description class="grid justify-items-start gap-3">
						{m.identify_unknown_hint()}
						<Button variant="outline" size="sm" onclick={() => (identifying = true)}>
							<SteadyLabel label={m.identify()} />
						</Button>
					</Alert.Description>
				</Alert.Root>
			{/if}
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
		</Panel>

		<Panel>
			<Tabs.Root bind:value={tab} class="gap-6">
				<Tabs.List class="grid h-auto! w-full grid-cols-2 sm:inline-flex sm:w-fit">
					{#if reading.data}
						<Tabs.Trigger value="reading" class="h-8 px-4">
							<SteadyLabel label={m.your_reading()} />
						</Tabs.Trigger>
					{/if}
					<Tabs.Trigger value="shelves" class="h-8 px-4">
						<SteadyLabel label={m.shelves()} />
					</Tabs.Trigger>
					<Tabs.Trigger value="details" class="h-8 px-4">
						<SteadyLabel label={m.document_details()} />
					</Tabs.Trigger>
					{#if owned || (shareable && reading.data)}
						<Tabs.Trigger value="settings" class="h-8 px-4">
							<SteadyLabel label={m.settings()} />
						</Tabs.Trigger>
					{/if}
				</Tabs.List>
				{#if reading.data}
					<Tabs.Content value="reading" class="grid gap-6">
						<div class="@container">
							<div data-slot="reading-sheet">
								<div class="grid content-start gap-6">
									<ReadingFields
										{documentId}
										reading={reading.data}
										{instance}
										onchose={() => slip?.follow()}
									/>
									{#if position}
										<div class="grid gap-2">
											<span class="text-sm font-medium">{m.reading_progress()}</span>
											<div class="flex items-center gap-3 text-sm text-muted-foreground">
												<span
													data-slot="progress"
													class="h-1.5 w-32 overflow-hidden rounded-full bg-muted"
													role="progressbar"
													aria-label={m.reading_progress()}
													aria-valuemin={0}
													aria-valuemax={100}
													aria-valuenow={Math.round(position.total_progression * 100)}
												>
													<span
														data-slot="progress-fill"
														class="block h-full bg-foreground/60"
														style:width="{position.total_progression * 100}%"
													></span>
												</span>
												{#if reading.data.last_read_at}
													<SteadyText
														text={m.reading_last_read({
															progress: formatProgress(position.total_progression),
															date: formatDate(reading.data.last_read_at)
														})}
													/>
												{/if}
											</div>
										</div>
									{/if}
								</div>
								<DateSlip bind:this={slip} {documentId} {instance} />
							</div>
						</div>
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
					</Tabs.Content>
				{/if}
				<Tabs.Content value="shelves">
					<DocumentShelves documentId={shown.id} {instance} />
				</Tabs.Content>
				<Tabs.Content value="details" class="grid gap-6">
					<dl class="grid gap-x-8 gap-y-3 sm:grid-cols-[max-content_1fr]">
						{#if shown.manifestation?.publication_date}
							<dt class="text-muted-foreground">{m.published()}</dt>
							<dd>{shown.manifestation.publication_date}</dd>
						{/if}
						<dt class="text-muted-foreground">{m.format()}</dt>
						<dd>{formatOf(shown)} · {formatSize(shown.file.size)}</dd>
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
					{#if shown.can_identify && shown.manifestation}
						<div class="grid justify-items-start gap-2 border-t pt-6">
							<p class="text-sm text-muted-foreground">{m.identify_section_hint()}</p>
							<Button variant="outline" onclick={() => (identifying = true)}>
								<BookSearch aria-hidden="true" /><SteadyLabel label={m.identify()} />
							</Button>
						</div>
					{/if}
				</Tabs.Content>
				<Tabs.Content value="settings" class="grid gap-6">
					<DocumentSettings
						document={shown}
						{owned}
						reading={shareable ? reading.data : undefined}
						{instance}
					/>
				</Tabs.Content>
			</Tabs.Root>
		</Panel>
		{#if shown.can_identify}
			<IdentificationDialog bind:open={identifying} document={shown} {instance} />
		{/if}
	{/if}
</div>
