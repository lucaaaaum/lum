<script lang="ts">
	import SteadyLabel from '#lib/components/steady-label.svelte';
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { page as currentPage } from '$app/state';
	import { createMutation, createQuery } from '@tanstack/svelte-query';
	import { ChevronLeft, ListPlus, Pencil, Trash2 } from '@lucide/svelte';
	import { ApiError, api } from '#lib/api/client.js';
	import { describe } from '#lib/api/errors.js';
	import {
		documentsPerPage,
		documentsQuery,
		queryClient,
		serverQuery,
		shelfQuery
	} from '#lib/api/queries.js';
	import DocumentGrid from '#lib/components/document-grid.svelte';
	import Pagination from '#lib/components/pagination.svelte';
	import Panel from '#lib/components/panel.svelte';
	import ShelfDocumentPicker from '#lib/components/shelf-document-picker.svelte';
	import ShelfForm from '#lib/components/shelf-form.svelte';
	import * as Alert from '#lib/components/ui/alert/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Dialog from '#lib/components/ui/dialog/index.js';
	import { m } from '#lib/paraglide/messages.js';
	import { documentCountOf } from '#lib/shelves.js';

	const server = createQuery(serverQuery);
	const instance = $derived(server.data?.name ?? 'lum');

	const shelfId = $derived(currentPage.params.shelf_id ?? '');
	const shelf = createQuery(() => shelfQuery(shelfId));
	let page = $state(0);
	const documents = createQuery(() => ({
		...documentsQuery(page, { shelf_id: [shelfId] }),
		enabled: shelf.isSuccess
	}));
	const total = $derived(documents.data?.total_count ?? 0);
	const pages = $derived(Math.max(1, Math.ceil(total / documentsPerPage)));

	let choosing = $state(false);
	let editing = $state(false);
	let deleting = $state(false);

	const remove = createMutation(() => ({
		mutationFn: async () => {
			const { response } = await api.DELETE('/shelves/{shelf_id}', {
				params: { path: { shelf_id: shelfId } }
			});
			if (!response.ok) {
				throw new ApiError(response.status);
			}
		},
		onSuccess: async () => {
			deleting = false;
			queryClient.removeQueries({ queryKey: ['shelves', 'one', shelfId] });
			await queryClient.invalidateQueries({ queryKey: ['shelves', 'list'] });
			goto(resolve('/(app)/shelves'));
		}
	}));
</script>

<svelte:head>
	<title>{shelf.data?.name ?? m.shelves()} · {instance}</title>
</svelte:head>

<div class="grid grid-cols-1 gap-6">
	<a
		href={resolve('/(app)/shelves')}
		data-slot="plate"
		class="flex w-fit items-center gap-1 text-sm text-muted-foreground hover:text-foreground"
	>
		<ChevronLeft class="size-4" aria-hidden="true" />{m.shelves()}
	</a>

	{#if shelf.error}
		<Alert.Root variant="destructive">
			<Alert.Description>
				{describe(shelf.error, instance, { 404: m.shelf_not_found() })}
			</Alert.Description>
		</Alert.Root>
	{:else if shelf.data}
		{@const shown = shelf.data}
		<Panel>
			<header class="flex flex-wrap items-start justify-between gap-4">
				<div class="grid min-w-0 gap-1">
					<h1 class="text-2xl font-semibold break-words">{shown.name}</h1>
					{#if shown.description}
						<p class="break-words whitespace-pre-line text-muted-foreground">{shown.description}</p>
					{/if}
					<p class="text-sm text-muted-foreground">
						{shown.instance
							? m.shelf_instance()
							: shown.visibility === 'private'
								? m.visibility_private()
								: m.visibility_public()} · {documentCountOf(shown)}
					</p>
				</div>
				{#if shown.can_edit}
					<div class="flex flex-wrap items-center gap-2">
						<Button size="sm" onclick={() => (choosing = true)}>
							<ListPlus /><SteadyLabel label={m.shelf_add_documents()} />
						</Button>
						<Button variant="outline" size="sm" onclick={() => (editing = true)}>
							<Pencil /><SteadyLabel label={m.shelf_edit()} />
						</Button>
						<Button variant="outline" size="sm" onclick={() => (deleting = true)}>
							<Trash2 /><SteadyLabel label={m.delete()} />
						</Button>
					</div>
				{/if}
			</header>
		</Panel>

		{#if documents.error}
			<Alert.Root variant="destructive">
				<Alert.Description>{describe(documents.error, instance)}</Alert.Description>
			</Alert.Root>
		{:else if documents.data && total === 0}
			<div
				data-slot="panel"
				class="flex flex-col items-center gap-3 rounded-lg border bg-card p-10 text-center text-sm text-muted-foreground"
			>
				<p>{shown.can_edit ? m.shelf_empty_yours() : m.shelf_empty()}</p>
				{#if shown.can_edit}
					<Button variant="outline" size="sm" onclick={() => (choosing = true)}>
						<ListPlus /><SteadyLabel label={m.shelf_add_documents()} />
					</Button>
				{/if}
			</div>
		{:else if documents.data}
			<DocumentGrid documents={documents.data.items ?? []} />
			<Pagination bind:page {pages} />
		{/if}

		<ShelfForm bind:open={editing} shelf={shown} />
		{#if shown.can_edit && choosing}
			<ShelfDocumentPicker bind:open={choosing} shelf={shown} {instance} />
		{/if}

		<Dialog.Root bind:open={deleting}>
			<Dialog.Content class="sm:max-w-md">
				<Dialog.Header>
					<Dialog.Title>{m.shelf_delete_title({ name: shown.name })}</Dialog.Title>
					<Dialog.Description>{m.shelf_delete_hint()}</Dialog.Description>
				</Dialog.Header>
				{#if remove.error}
					<Alert.Root variant="destructive">
						<Alert.Description>{describe(remove.error, instance)}</Alert.Description>
					</Alert.Root>
				{/if}
				<Dialog.Footer>
					<Button variant="ghost" onclick={() => (deleting = false)}>
						<SteadyLabel label={m.cancel()} />
					</Button>
					<Button variant="destructive" onclick={() => remove.mutate()} disabled={remove.isPending}>
						<SteadyLabel label={m.delete()} />
					</Button>
				</Dialog.Footer>
			</Dialog.Content>
		</Dialog.Root>
	{/if}
</div>
