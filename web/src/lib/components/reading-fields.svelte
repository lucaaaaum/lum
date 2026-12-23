<script lang="ts">
	import { X } from '@lucide/svelte';
	import { createMutation } from '@tanstack/svelte-query';
	import { describe } from '#lib/api/errors.js';
	import RatingStars from '#lib/components/rating-stars.svelte';
	import * as Alert from '#lib/components/ui/alert/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import { Switch } from '#lib/components/ui/switch/index.js';
	import { m } from '#lib/paraglide/messages.js';
	import {
		type Reading,
		type ReadingChanges,
		statusLabel,
		statuses,
		updateReading
	} from '#lib/readings.js';

	let {
		documentId,
		reading,
		shareable,
		instance
	}: {
		documentId: string;
		reading: Reading;
		/** Whether the instance lets users show their readings to others. */
		shareable: boolean;
		instance: string;
	} = $props();

	// The controls stay enabled while a change saves: disabling the one just
	// pressed would take focus from it (WCAG 2.4.3), and each change saves in
	// turn.
	const update = createMutation(() => ({
		mutationFn: (changes: ReadingChanges) => updateReading(documentId, changes)
	}));

	// Choosing the status already chosen takes it back, so a status set by
	// mistake can be undone.
	function chose(status: (typeof statuses)[number]) {
		update.mutate(reading.status === status ? { clear: ['status'] } : { status });
	}
</script>

<div class="grid gap-4">
	<fieldset class="grid gap-2">
		<legend class="mb-2 text-sm font-medium">{m.reading_status()}</legend>
		<div class="flex flex-wrap gap-2">
			{#each statuses as status (status)}
				<Button
					size="sm"
					variant={reading.status === status ? 'default' : 'outline'}
					aria-pressed={reading.status === status}
					onclick={() => chose(status)}
				>
					{statusLabel(status)}
				</Button>
			{/each}
		</div>
	</fieldset>

	<div class="grid gap-2">
		<span class="text-sm font-medium">{m.rating()}</span>
		<div class="flex items-center gap-2">
			<RatingStars value={reading.rating} onchange={(rating) => update.mutate({ rating })} />
			{#if reading.rating}
				<Button
					variant="ghost"
					size="icon"
					class="size-7"
					aria-label={m.rating_clear()}
					onclick={() => update.mutate({ clear: ['rating'] })}
				>
					<X />
				</Button>
			{/if}
		</div>
	</div>

	{#if shareable}
		<div class="flex items-start gap-3">
			<Switch
				id="reading-visibility-{documentId}"
				class="mt-0.5"
				checked={reading.visibility === 'public'}
				onCheckedChange={(checked) => update.mutate({ visibility: checked ? 'public' : 'private' })}
			/>
			<div class="grid gap-1">
				<Label for="reading-visibility-{documentId}">{m.reading_visibility_public()}</Label>
				<p class="text-sm text-muted-foreground">{m.reading_visibility_hint()}</p>
			</div>
		</div>
	{/if}

	{#if update.error}
		<Alert.Root variant="destructive">
			<Alert.Description>{describe(update.error, instance)}</Alert.Description>
		</Alert.Root>
	{/if}
</div>
