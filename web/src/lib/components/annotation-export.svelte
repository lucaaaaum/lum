<script lang="ts">
	import SteadyLabel from '#lib/components/steady-label.svelte';
	import { createMutation } from '@tanstack/svelte-query';
	import { describe } from '#lib/api/errors.js';
	import ChoiceField from '#lib/components/choice-field.svelte';
	import * as Alert from '#lib/components/ui/alert/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Dialog from '#lib/components/ui/dialog/index.js';
	import { type ExportFormat, exportAnnotations } from '#lib/documents.js';
	import { m } from '#lib/paraglide/messages.js';

	let {
		open = $bindable(),
		documentId,
		instance
	}: {
		open: boolean;
		/** The book whose annotations are exported; without it, every book's. */
		documentId?: string;
		instance: string;
	} = $props();

	let format = $state<ExportFormat>('markdown');
	const id = $props.id();

	const save = createMutation(() => ({
		mutationFn: () => exportAnnotations(format, documentId),
		onSuccess: () => (open = false)
	}));

	$effect(() => {
		if (open) {
			save.reset();
		}
	});
</script>

<Dialog.Root bind:open>
	<Dialog.Content class="sm:max-w-md">
		<Dialog.Header>
			<Dialog.Title>
				{documentId ? m.annotations_export_book() : m.annotations_export_all()}
			</Dialog.Title>
			<Dialog.Description>
				{documentId ? m.annotations_export_book_hint() : m.annotations_export_all_hint()}
			</Dialog.Description>
		</Dialog.Header>
		<form
			class="grid gap-5"
			onsubmit={(event) => {
				event.preventDefault();
				save.mutate();
			}}
		>
			<ChoiceField
				bind:value={format}
				name="{id}-format"
				legend={m.annotations_export_format()}
				options={[
					{
						value: 'markdown',
						label: m.annotations_export_markdown(),
						hint: m.annotations_export_markdown_hint()
					},
					{
						value: 'json-ld',
						label: m.annotations_export_json_ld(),
						hint: m.annotations_export_json_ld_hint()
					}
				]}
			/>
			{#if save.error}
				<Alert.Root variant="destructive">
					<Alert.Description>{describe(save.error, instance)}</Alert.Description>
				</Alert.Root>
			{/if}
			<Dialog.Footer>
				<Button variant="ghost" onclick={() => (open = false)}>
					<SteadyLabel label={m.cancel()} />
				</Button>
				<Button type="submit" disabled={save.isPending}>
					<SteadyLabel label={m.annotations_export_download()} />
				</Button>
			</Dialog.Footer>
		</form>
	</Dialog.Content>
</Dialog.Root>
