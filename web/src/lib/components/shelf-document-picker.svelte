<script lang="ts">
	import SteadyLabel from '#lib/components/steady-label.svelte';
	import ShelfDocumentChoices from '#lib/components/shelf-document-choices.svelte';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Dialog from '#lib/components/ui/dialog/index.js';
	import { m } from '#lib/paraglide/messages.js';
	import type { Shelf } from '#lib/shelves.js';

	let {
		open = $bindable(),
		shelf,
		instance
	}: { open: boolean; shelf: Shelf; instance: string } = $props();
</script>

<Dialog.Root bind:open>
	<Dialog.Content class="flex max-h-[calc(100dvh-2rem)] flex-col sm:max-w-2xl">
		<Dialog.Header>
			<Dialog.Title>{m.shelf_choose_documents({ name: shelf.name })}</Dialog.Title>
			<Dialog.Description>{m.shelf_choose_documents_hint()}</Dialog.Description>
		</Dialog.Header>
		{#if open}
			<ShelfDocumentChoices {shelf} {instance} />
		{/if}
		<Dialog.Footer>
			<Button onclick={() => (open = false)}><SteadyLabel label={m.done()} /></Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>
