<!-- @component What others see of a document and of how the user reads it, and its removal. Each change is saved at once. -->
<script lang="ts">
	import SteadyLabel from '#lib/components/steady-label.svelte';
	import { createMutation, createQuery } from '@tanstack/svelte-query';
	import { StickyNote } from '@lucide/svelte';
	import { describe } from '#lib/api/errors.js';
	import { publicSettingsQuery } from '#lib/api/queries.js';
	import DocumentRemoval from '#lib/components/document-removal.svelte';
	import FieldGrid from '#lib/components/field-grid.svelte';
	import ReadingVisibility from '#lib/components/reading-visibility.svelte';
	import SelectField from '#lib/components/select-field.svelte';
	import SwitchField from '#lib/components/switch-field.svelte';
	import OwnerNoteDialog from '#lib/components/owner-note-dialog.svelte';
	import * as Alert from '#lib/components/ui/alert/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { type Document, type DocumentChanges, updateDocument } from '#lib/documents.js';
	import { m } from '#lib/paraglide/messages.js';
	import type { Reading } from '#lib/readings.js';

	let {
		document,
		owned,
		reading,
		instance
	}: {
		document: Document;
		owned: boolean;
		/** The user's reading, while the instance lets them show it. */
		reading?: Reading;
		instance: string;
	} = $props();

	let noting = $state(false);

	const publicSettings = createQuery(publicSettingsQuery);
	const update = createMutation(() => ({
		mutationFn: (changes: DocumentChanges) => updateDocument(document.id, changes)
	}));
	const saved = $derived(update.isSuccess ? update.variables : {});
</script>

<FieldGrid>
	{#if owned}
		<SelectField
			bind:value={() => document.visibility, (visibility) => update.mutate({ visibility })}
			id="visibility"
			label={m.visibility()}
			saved={saved.visibility !== undefined}
			options={[
				{ value: 'private', label: m.visibility_private(), hint: m.visibility_private_hint() },
				{
					value: 'public',
					label: m.visibility_public(),
					hint: m.visibility_public_hint({ instance })
				}
			]}
		/>
		{#if publicSettings.data?.documents.download === 'owner_choice'}
			<SwitchField
				bind:checked={
					() => document.downloadable, (downloadable) => update.mutate({ downloadable })
				}
				id="downloadable"
				label={m.downloadable()}
				hint={m.downloadable_hint()}
				saved={saved.downloadable !== undefined}
			/>
		{/if}
		{#if publicSettings.data?.documents.identification === 'owner_choice'}
			<SwitchField
				bind:checked={
					() => document.others_may_identify,
					(others_may_identify) => update.mutate({ others_may_identify })
				}
				id="others-may-identify"
				label={m.others_may_identify()}
				hint={m.others_may_identify_hint()}
				saved={saved.others_may_identify !== undefined}
			/>
		{/if}
	{/if}
	{#if reading}
		<ReadingVisibility documentId={document.id} {reading} {instance} />
	{/if}
</FieldGrid>
{#if update.error}
	<Alert.Root variant="destructive">
		<Alert.Description class="whitespace-pre-line">
			{describe(update.error, instance)}
		</Alert.Description>
	</Alert.Root>
{/if}
{#if owned && !document.owner_note}
	<div class="grid max-w-md justify-items-start gap-2">
		<h3 class="text-sm font-medium">{m.owner_note()}</h3>
		<p class="text-sm text-muted-foreground">{m.owner_note_hint()}</p>
		<Button variant="outline" onclick={() => (noting = true)}>
			<StickyNote aria-hidden="true" /><SteadyLabel label={m.owner_note_add()} />
		</Button>
	</div>
	<OwnerNoteDialog bind:open={noting} {document} {instance} />
{/if}
{#if owned}
	<DocumentRemoval {document} {instance} />
{/if}
