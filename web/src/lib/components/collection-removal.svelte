<script lang="ts">
	import SteadyLabel from '#lib/components/steady-label.svelte';
	import { createMutation } from '@tanstack/svelte-query';
	import { type AnnotationCollection, deleteCollection } from '#lib/annotation-collections.js';
	import { describe } from '#lib/api/errors.js';
	import * as Alert from '#lib/components/ui/alert/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Dialog from '#lib/components/ui/dialog/index.js';
	import { m } from '#lib/paraglide/messages.js';

	let {
		open = $bindable(),
		collection,
		instance,
		ondeleted
	}: {
		open: boolean;
		collection: AnnotationCollection;
		instance: string;
		ondeleted?: () => void;
	} = $props();

	const remove = createMutation(() => ({
		mutationFn: () => deleteCollection(collection.id),
		onSuccess: () => {
			open = false;
			ondeleted?.();
		}
	}));

	$effect(() => {
		if (open) {
			remove.reset();
		}
	});
</script>

<Dialog.Root bind:open>
	<Dialog.Content class="sm:max-w-md">
		<Dialog.Header>
			<Dialog.Title>{m.collection_delete_title({ name: collection.name })}</Dialog.Title>
			<Dialog.Description>{m.collection_delete_hint()}</Dialog.Description>
		</Dialog.Header>
		{#if remove.error}
			<Alert.Root variant="destructive">
				<Alert.Description>{describe(remove.error, instance)}</Alert.Description>
			</Alert.Root>
		{/if}
		<Dialog.Footer>
			<Button variant="ghost" onclick={() => (open = false)}>
				<SteadyLabel label={m.cancel()} />
			</Button>
			<Button variant="destructive" onclick={() => remove.mutate()} disabled={remove.isPending}>
				<SteadyLabel label={m.delete()} />
			</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>
