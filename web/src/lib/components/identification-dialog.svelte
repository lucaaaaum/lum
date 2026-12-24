<!-- @component Where a person tells lum which book a document is, found in an external catalog, whether or not lum had identified it. -->
<script lang="ts">
	import { announce } from '#lib/announcer.svelte.js';
	import IdentificationChoices from '#lib/components/identification-choices.svelte';
	import SteadyLabel from '#lib/components/steady-label.svelte';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Dialog from '#lib/components/ui/dialog/index.js';
	import { type Document, titleOf } from '#lib/documents.js';
	import { focusHeading } from '#lib/focus.js';
	import { m } from '#lib/paraglide/messages.js';

	let {
		open = $bindable(),
		document,
		instance
	}: { open: boolean; document: Document; instance: string } = $props();

	let identified = false;

	function done(saved: Document) {
		identified = true;
		open = false;
		announce(m.identified({ title: titleOf(saved) }));
	}
</script>

<Dialog.Root bind:open>
	<Dialog.Content
		class="flex max-h-[calc(100dvh-2rem)] flex-col sm:max-w-2xl"
		onCloseAutoFocus={(event) => {
			// The button that opened the dialog may be gone, now that the book is
			// known, and the heading names the book chosen.
			if (identified) {
				event.preventDefault();
				identified = false;
				focusHeading();
			}
		}}
	>
		<Dialog.Header>
			<Dialog.Title class="text-lg font-semibold">{m.identify()}</Dialog.Title>
			<Dialog.Description>{m.identify_hint()}</Dialog.Description>
		</Dialog.Header>
		{#if open}
			<IdentificationChoices {document} {instance} onidentified={done} />
		{/if}
		<Dialog.Footer>
			<Button variant="outline" onclick={() => (open = false)}>
				<SteadyLabel label={m.cancel()} />
			</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>
