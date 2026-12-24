<!-- @component Whether those who see a document see how the user reads it. -->
<script lang="ts">
	import { createMutation } from '@tanstack/svelte-query';
	import { describe } from '#lib/api/errors.js';
	import SwitchField from '#lib/components/switch-field.svelte';
	import * as Alert from '#lib/components/ui/alert/index.js';
	import { m } from '#lib/paraglide/messages.js';
	import { type Reading, updateReading } from '#lib/readings.js';

	let {
		documentId,
		reading,
		instance
	}: { documentId: string; reading: Reading; instance: string } = $props();

	const update = createMutation(() => ({
		mutationFn: (shown: boolean) =>
			updateReading(documentId, { visibility: shown ? 'public' : 'private' })
	}));
</script>

<div class="grid gap-3">
	<SwitchField
		bind:checked={() => reading.visibility === 'public', (shown) => update.mutate(shown)}
		id="reading-visibility-{documentId}"
		label={m.reading_visibility_public()}
		hint={m.reading_visibility_hint()}
		saved={update.isSuccess}
	/>
	{#if update.error}
		<Alert.Root variant="destructive">
			<Alert.Description>{describe(update.error, instance)}</Alert.Description>
		</Alert.Root>
	{/if}
</div>
