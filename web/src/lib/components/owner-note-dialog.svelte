<!-- @component Where a document's owner writes what whoever sees this copy should know, or takes it back by leaving it empty. -->
<script lang="ts">
	import SteadyLabel from '#lib/components/steady-label.svelte';
	import { createMutation } from '@tanstack/svelte-query';
	import { describe } from '#lib/api/errors.js';
	import * as Alert from '#lib/components/ui/alert/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Dialog from '#lib/components/ui/dialog/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import { Textarea } from '#lib/components/ui/textarea/index.js';
	import { type Document, updateDocument } from '#lib/documents.js';
	import { m } from '#lib/paraglide/messages.js';

	let {
		open = $bindable(),
		document,
		instance
	}: { open: boolean; document: Document; instance: string } = $props();

	const id = $props.id();
	let draft = $state('');

	const save = createMutation(() => ({
		mutationFn: (note: string) => updateDocument(document.id, { owner_note: note.trim() }),
		onSuccess: () => (open = false)
	}));

	$effect(() => {
		if (open) {
			draft = document.owner_note ?? '';
		}
	});
</script>

<Dialog.Root bind:open onOpenChange={() => save.reset()}>
	<Dialog.Content class="sm:max-w-lg">
		<Dialog.Header>
			<Dialog.Title class="text-lg font-semibold">{m.owner_note()}</Dialog.Title>
			<Dialog.Description>{m.owner_note_hint()}</Dialog.Description>
		</Dialog.Header>
		<form
			class="grid gap-4"
			onsubmit={(event) => {
				event.preventDefault();
				save.mutate(draft);
			}}
		>
			<div class="grid gap-2">
				<Label for={id}>{m.owner_note_text()}</Label>
				<Textarea {id} bind:value={draft} maxlength={4000} rows={5} />
			</div>
			{#if save.error}
				<Alert.Root variant="destructive">
					<Alert.Description class="whitespace-pre-line">
						{describe(save.error, instance)}
					</Alert.Description>
				</Alert.Root>
			{/if}
			<Dialog.Footer>
				<Button variant="outline" onclick={() => (open = false)}>
					<SteadyLabel label={m.cancel()} />
				</Button>
				<Button type="submit" disabled={save.isPending}><SteadyLabel label={m.save()} /></Button>
			</Dialog.Footer>
		</form>
	</Dialog.Content>
</Dialog.Root>
