<!-- @component What others see of a document and of how the user reads it, and its removal. Each change is saved at once. -->
<script lang="ts">
	import { createMutation, createQuery } from '@tanstack/svelte-query';
	import { describe } from '#lib/api/errors.js';
	import { publicSettingsQuery } from '#lib/api/queries.js';
	import DocumentRemoval from '#lib/components/document-removal.svelte';
	import FieldGrid from '#lib/components/field-grid.svelte';
	import ReadingVisibility from '#lib/components/reading-visibility.svelte';
	import SelectField from '#lib/components/select-field.svelte';
	import SwitchField from '#lib/components/switch-field.svelte';
	import * as Alert from '#lib/components/ui/alert/index.js';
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
{#if owned}
	<DocumentRemoval {document} {instance} />
{/if}
