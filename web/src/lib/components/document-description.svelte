<!-- @component What a document is about, in its owner's words, which they write where everyone reads them. -->
<script lang="ts">
	import { tick } from 'svelte';
	import { createMutation } from '@tanstack/svelte-query';
	import { Pencil } from '@lucide/svelte';
	import { describe } from '#lib/api/errors.js';
	import * as Alert from '#lib/components/ui/alert/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import { Textarea } from '#lib/components/ui/textarea/index.js';
	import { type Document, updateDocument } from '#lib/documents.js';
	import { m } from '#lib/paraglide/messages.js';

	let { document, owned, instance }: { document: Document; owned: boolean; instance: string } =
		$props();

	let editing = $state(false);
	let draft = $state('');
	let field = $state<HTMLElement | null>(null);
	let opener = $state<HTMLElement | null>(null);

	const save = createMutation(() => ({
		mutationFn: (description: string) => updateDocument(document.id, { description }),
		onSuccess: close
	}));

	async function edit() {
		save.reset();
		draft = document.description ?? '';
		editing = true;
		await tick();
		field?.focus();
	}

	async function close() {
		editing = false;
		await tick();
		opener?.focus();
	}
</script>

{#if editing}
	<form
		class="grid gap-3"
		onsubmit={(event) => {
			event.preventDefault();
			save.mutate(draft);
		}}
	>
		<Label for="description">{m.description()}</Label>
		<Textarea id="description" bind:ref={field} bind:value={draft} maxlength={4000} rows={5} />
		{#if save.error}
			<Alert.Root variant="destructive">
				<Alert.Description class="whitespace-pre-line">
					{describe(save.error, instance)}
				</Alert.Description>
			</Alert.Root>
		{/if}
		<div class="flex items-center gap-3">
			<Button type="submit" size="sm" disabled={save.isPending}>{m.save()}</Button>
			<Button variant="ghost" size="sm" onclick={close} disabled={save.isPending}>
				{m.cancel()}
			</Button>
		</div>
	</form>
{:else if document.description || owned}
	<div class="grid max-w-prose justify-items-start gap-2">
		{#if document.description}
			<p class="leading-relaxed break-words whitespace-pre-line">{document.description}</p>
		{/if}
		{#if owned}
			<Button bind:ref={opener} variant="ghost" size="sm" class="-ms-2.5" onclick={edit}>
				<Pencil aria-hidden="true" />
				{document.description ? m.description_edit() : m.description_add()}
			</Button>
		{/if}
	</div>
{/if}
