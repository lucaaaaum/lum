<script lang="ts">
	import { createMutation } from '@tanstack/svelte-query';
	import {
		type AnnotationCollection,
		createCollection,
		unusedColor,
		updateCollection
	} from '#lib/annotation-collections.js';
	import { describe } from '#lib/api/errors.js';
	import CollectionFields from '#lib/components/collection-fields.svelte';
	import * as Alert from '#lib/components/ui/alert/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Dialog from '#lib/components/ui/dialog/index.js';
	import { m } from '#lib/paraglide/messages.js';

	let {
		open = $bindable(),
		collection,
		others = [],
		instance
	}: {
		open: boolean;
		/** The collection to change; a new one is created without it. */
		collection?: AnnotationCollection;
		/** The collections on screen, whose colors a new one does not start with. */
		others?: AnnotationCollection[];
		instance: string;
	} = $props();

	let name = $state('');
	let color = $state('');
	let wasOpen = false;

	// Only opening fills the fields in: what refreshes behind the dialog must
	// not undo what the user typed.
	$effect(() => {
		if (open && !wasOpen) {
			name = collection?.name ?? '';
			color = collection?.color ?? unusedColor(others);
			save.reset();
		}
		wasOpen = open;
	});

	const save = createMutation(() => ({
		mutationFn: () =>
			collection
				? updateCollection(collection.id, { name, color })
				: createCollection({ name, color }),
		onSuccess: () => (open = false)
	}));
</script>

<Dialog.Root bind:open>
	<Dialog.Content class="sm:max-w-md">
		<Dialog.Header>
			<Dialog.Title>{collection ? m.collection_edit() : m.collection_new()}</Dialog.Title>
		</Dialog.Header>
		<form
			class="grid gap-5"
			onsubmit={(event) => {
				event.preventDefault();
				save.mutate();
			}}
		>
			<CollectionFields bind:name bind:color />
			{#if save.error}
				<Alert.Root variant="destructive">
					<Alert.Description>
						{describe(save.error, instance, { 409: m.collection_name_taken() })}
					</Alert.Description>
				</Alert.Root>
			{/if}
			<Dialog.Footer>
				<Button variant="ghost" onclick={() => (open = false)}>{m.cancel()}</Button>
				<Button type="submit" disabled={save.isPending || name.trim() === ''}>
					{collection ? m.save() : m.collection_create()}
				</Button>
			</Dialog.Footer>
		</form>
	</Dialog.Content>
</Dialog.Root>
