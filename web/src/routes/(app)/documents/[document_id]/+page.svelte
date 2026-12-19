<script lang="ts">
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import { createMutation, createQuery } from '@tanstack/svelte-query';
	import { ChevronLeft, Download, LoaderCircle } from '@lucide/svelte';
	import { api, bodyOf } from '#lib/api/client.js';
	import { describe } from '#lib/api/errors.js';
	import { documentQuery, meQuery, queryClient, serverQuery } from '#lib/api/queries.js';
	import * as Alert from '#lib/components/ui/alert/index.js';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import * as RadioGroup from '#lib/components/ui/radio-group/index.js';
	import { Switch } from '#lib/components/ui/switch/index.js';
	import { Textarea } from '#lib/components/ui/textarea/index.js';
	import {
		type Document,
		authorsOf,
		download,
		formatDate,
		formatOf,
		formatSize,
		titleOf
	} from '#lib/documents.js';
	import { m } from '#lib/paraglide/messages.js';

	type Draft = Pick<Document, 'visibility' | 'downloadable'> & { description: string };

	const server = createQuery(serverQuery);
	const instance = $derived(server.data?.name ?? 'lum');
	const me = createQuery(meQuery);

	const documentId = $derived(page.params.document_id ?? '');
	const document = createQuery(() => documentQuery(documentId));
	const owned = $derived(me.data !== undefined && document.data?.owner_id === me.data.id);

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
		<header class="grid gap-1">
			<h1 class="text-2xl font-semibold break-words">{titleOf(shown)}</h1>
			{#if shown.manifestation?.subtitle}
				<p class="text-lg break-words text-muted-foreground">{shown.manifestation.subtitle}</p>
			{/if}
			{#if authorsOf(shown)}
				<p class="break-words">{authorsOf(shown)}</p>
			{/if}
		</header>

		<div class="flex flex-wrap items-center gap-3">
			{#if shown.can_download}
				<Button onclick={() => fetchFile.mutate(shown)} disabled={fetchFile.isPending}>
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

		{#if fetchFile.error}
			<Alert.Root variant="destructive">
				<Alert.Description>
					{describe(fetchFile.error, instance, { 403: m.download_refused() })}
				</Alert.Description>
			</Alert.Root>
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

				<fieldset class="grid gap-3">
					<legend class="mb-3 text-sm font-medium">{m.visibility()}</legend>
					<RadioGroup.Root bind:value={draft.visibility} class="grid gap-3">
						<div class="flex items-start gap-3">
							<RadioGroup.Item value="private" id="visibility-private" />
							<div class="grid gap-1">
								<Label for="visibility-private">{m.visibility_private()}</Label>
								<p class="text-sm text-muted-foreground">{m.visibility_private_hint()}</p>
							</div>
						</div>
						<div class="flex items-start gap-3">
							<RadioGroup.Item value="public" id="visibility-public" />
							<div class="grid gap-1">
								<Label for="visibility-public">{m.visibility_public()}</Label>
								<p class="text-sm text-muted-foreground">
									{m.visibility_public_hint({ instance })}
								</p>
							</div>
						</div>
					</RadioGroup.Root>
				</fieldset>

				<div class="flex items-start gap-3">
					<Switch id="downloadable" bind:checked={draft.downloadable} class="mt-0.5" />
					<div class="grid gap-1">
						<Label for="downloadable">{m.downloadable()}</Label>
						<p class="text-sm text-muted-foreground">{m.downloadable_hint({ instance })}</p>
					</div>
				</div>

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
						<span class="text-sm text-muted-foreground" role="status">{m.saved()}</span>
					{/if}
				</div>
			</form>
		{:else if shown.description}
			<p class="border-t pt-6 break-words whitespace-pre-line">{shown.description}</p>
		{/if}
	{/if}
</div>
