<script lang="ts">
	import RatingStars from '#lib/components/rating-stars.svelte';
	import type { components } from '#lib/api/schema.js';
	import { m } from '#lib/paraglide/messages.js';
	import { formatProgress, statusLabel } from '#lib/readings.js';

	let { reading }: { reading: components['schemas']['ReadingSummaryDto'] } = $props();

	// Progress means little once a book is finished or before it is opened.
	const showsProgress = $derived(
		reading.total_progression > 0 && reading.status !== 'read' && reading.status !== 'want_to_read'
	);
</script>

<span class="inline-flex flex-wrap items-center gap-x-2 gap-y-1 text-xs text-muted-foreground">
	{#if reading.status}
		<span class="font-medium text-foreground">{statusLabel(reading.status)}</span>
	{/if}
	{#if showsProgress}
		<span class="inline-flex items-center gap-1.5">
			<span
				data-slot="progress"
				class="h-1 w-16 overflow-hidden rounded-full bg-muted"
				role="progressbar"
				aria-label={m.reader_progress()}
				aria-valuemin={0}
				aria-valuemax={100}
				aria-valuenow={Math.round(reading.total_progression * 100)}
			>
				<span
					data-slot="progress-fill"
					class="block h-full bg-foreground/60"
					style:width="{reading.total_progression * 100}%"
				></span>
			</span>
			<span class="tabular-nums">{formatProgress(reading.total_progression)}</span>
		</span>
	{/if}
	{#if reading.rating}
		<RatingStars value={reading.rating} size="size-3.5" />
	{/if}
</span>
