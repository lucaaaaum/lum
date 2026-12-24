<!-- @component What a document's owner tells whoever sees this copy, on a slip of paper stuck to the corner of its record. -->
<script lang="ts">
	import { Pencil } from '@lucide/svelte';
	import OwnerNoteDialog from '#lib/components/owner-note-dialog.svelte';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Dialog from '#lib/components/ui/dialog/index.js';
	import type { Document } from '#lib/documents.js';
	import { watchCut } from '#lib/overflow.js';
	import { m } from '#lib/paraglide/messages.js';

	let { document, owned, instance }: { document: Document; owned: boolean; instance: string } =
		$props();

	const id = $props.id();
	let editing = $state(false);
	let cut = $state(false);
</script>

<aside data-slot="owner-note" aria-labelledby={id}>
	<div data-slot="owner-note-paper">
		<div data-slot="owner-note-head" class="flex min-h-6 items-center justify-between gap-2">
			<h2 {id} data-slot="owner-note-title" class="text-sm font-semibold">{m.owner_note()}</h2>
			{#if owned}
				<Button
					data-slot="owner-note-edit"
					variant="ghost"
					size="icon-sm"
					class="-my-1 -me-1.5"
					aria-label={m.owner_note_edit()}
					onclick={() => (editing = true)}
				>
					<Pencil aria-hidden="true" />
				</Button>
			{/if}
		</div>
		<p
			data-slot="owner-note-text"
			class="line-clamp-4 break-words whitespace-pre-line"
			{@attach watchCut((now) => (cut = now))}
		>
			{document.owner_note}
		</p>
		{#if cut}
			<Dialog.Root>
				<Dialog.Trigger>
					{#snippet child({ props })}
						<button
							{...props}
							type="button"
							data-slot="owner-note-more"
							class="cursor-pointer justify-self-start text-sm font-semibold underline underline-offset-2"
						>
							{m.read_whole_note()}
						</button>
					{/snippet}
				</Dialog.Trigger>
				<Dialog.Content class="max-h-[85vh] overflow-y-auto sm:max-w-lg">
					<Dialog.Header>
						<Dialog.Title class="text-lg font-semibold">{m.owner_note()}</Dialog.Title>
					</Dialog.Header>
					<p class="leading-relaxed break-words whitespace-pre-line">{document.owner_note}</p>
				</Dialog.Content>
			</Dialog.Root>
		{/if}
	</div>
</aside>
{#if owned}
	<OwnerNoteDialog bind:open={editing} {document} {instance} />
{/if}
