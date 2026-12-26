<script lang="ts">
	import SteadyLabel from '#lib/components/steady-label.svelte';
	import { X } from '@lucide/svelte';
	import { createMutation } from '@tanstack/svelte-query';
	import { describe } from '#lib/api/errors.js';
	import RatingStars from '#lib/components/rating-stars.svelte';
	import ReadingVisibility from '#lib/components/reading-visibility.svelte';
	import * as Alert from '#lib/components/ui/alert/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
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
		shareable = false,
		instance,
		onchose
	}: {
		documentId: string;
		reading: Reading;
		/** Whether to offer showing the reading to others, where the instance allows it. */
		shareable?: boolean;
		instance: string;
		/** Told as the user presses a status. */
		onchose?: () => void;
	} = $props();

	// The controls stay enabled while a change saves: disabling the one just
	// pressed would take focus from it (WCAG 2.4.3), and each change saves in
	// turn.
	const update = createMutation(() => ({
		mutationFn: (changes: ReadingChanges) => updateReading(documentId, changes)
	}));

	let previous: Reading['status'];

	// Choosing the status already chosen takes it back, along with the date it
	// stamped, so a status set by mistake can be undone.
	function chose(status: (typeof statuses)[number]) {
		onchose?.();
		if (reading.status !== status) {
			previous = reading.status;
			update.mutate({ status });
			return;
		}
		update.mutate({ undo: true, ...(previous ? { status: previous } : { clear: ['status'] }) });
		previous = undefined;
	}
</script>

<div class="@container">
	<div class="grid gap-4">
		<div class="flex flex-col gap-4 @xl:flex-row @xl:gap-12">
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
							<SteadyLabel label={statusLabel(status)} />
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
		</div>
		{#if shareable}
			<ReadingVisibility {documentId} {reading} {instance} />
		{/if}

		{#if update.error}
			<Alert.Root variant="destructive">
				<Alert.Description>{describe(update.error, instance)}</Alert.Description>
			</Alert.Root>
		{/if}
	</div>
</div>
