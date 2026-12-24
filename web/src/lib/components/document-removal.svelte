<!-- @component Removes a document of the user's, telling them first whose annotations are on it. -->
<script lang="ts">
	import SteadyLabel from '#lib/components/steady-label.svelte';
	import { announced } from '#lib/announcer.svelte.js';
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { createMutation, createQuery } from '@tanstack/svelte-query';
	import { Trash2 } from '@lucide/svelte';
	import { describe } from '#lib/api/errors.js';
	import { annotationsSummaryQuery, documentQuery, queryClient } from '#lib/api/queries.js';
	import * as Alert from '#lib/components/ui/alert/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Dialog from '#lib/components/ui/dialog/index.js';
	import { type Document, removeDocument, titleOf } from '#lib/documents.js';
	import { m } from '#lib/paraglide/messages.js';

	let { document, instance }: { document: Document; instance: string } = $props();

	let open = $state(false);
	const summary = createQuery(() => ({
		...annotationsSummaryQuery(document.id),
		enabled: open,
		// The user decides on these numbers, so they are never older than the
		// dialog.
		staleTime: 0
	}));

	const remove = createMutation(() => ({
		mutationFn: () => removeDocument(document.id),
		onSuccess: async () => {
			const { queryKey } = documentQuery(document.id);
			await goto(resolve('/(app)/documents'), { replaceState: true });
			queryClient.removeQueries({ queryKey });
			await queryClient.invalidateQueries();
		}
	}));
	const error = $derived(remove.error ?? summary.error);
</script>

<div class="border-t pt-6">
	<Button variant="outline" class="text-destructive" onclick={() => (open = true)}>
		<Trash2 /><SteadyLabel label={m.document_remove()} />
	</Button>
</div>

<Dialog.Root bind:open>
	<Dialog.Content class="sm:max-w-md">
		<Dialog.Header>
			<Dialog.Title class="break-words">
				{m.document_remove_title({ title: titleOf(document) })}
			</Dialog.Title>
			<Dialog.Description>{m.document_remove_hint()}</Dialog.Description>
		</Dialog.Header>
		{#if summary.isFetching}
			<p class="text-sm text-muted-foreground" {@attach announced()}>
				{m.document_remove_counting()}
			</p>
		{:else if summary.data}
			{@const { own_count: own, others_count: others, other_users_count: users } = summary.data}
			<div class="grid gap-2 text-sm">
				<p class={others > 0 ? 'font-medium' : ''}>
					{others > 0
						? m.document_remove_others({
								annotations: m.annotation_count({ count: others }),
								users: m.other_reader_count({ count: users })
							})
						: m.document_remove_no_others()}
				</p>
				{#if own > 0}
					<p>{m.document_remove_own({ annotations: m.annotation_count({ count: own }) })}</p>
				{/if}
				<p>{m.document_remove_kept()}</p>
			</div>
		{/if}
		{#if error}
			<Alert.Root variant="destructive">
				<Alert.Description>{describe(error, instance)}</Alert.Description>
			</Alert.Root>
		{/if}
		<Dialog.Footer>
			<Button variant="ghost" onclick={() => (open = false)}>
				<SteadyLabel label={m.cancel()} />
			</Button>
			<Button
				variant="destructive"
				onclick={() => remove.mutate()}
				disabled={!summary.data || summary.isFetching || remove.isPending}
			>
				<SteadyLabel label={m.document_remove()} />
			</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>
