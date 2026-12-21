<script lang="ts">
	import { Star } from '@lucide/svelte';
	import { m } from '#lib/paraglide/messages.js';
	import { maxRating, ratingLabel } from '#lib/readings.js';

	let {
		value,
		onchange,
		disabled = false,
		size = 'size-5'
	}: {
		/** In half stars, from 1 to 10; undefined when not rated. */
		value: number | undefined;
		/** Makes the stars a choice; without it they only show the rating. */
		onchange?: (rating: number) => void;
		disabled?: boolean;
		size?: string;
	} = $props();

	let pointed = $state<number | undefined>();
	const shown = $derived(pointed ?? value ?? 0);
	const stars = [1, 2, 3, 4, 5];

	// The arrows move the rating by half a star, as a radio group moves its
	// choice, so the stars work without a pointer.
	function pressed(event: KeyboardEvent) {
		const step = { ArrowRight: 1, ArrowUp: 1, ArrowLeft: -1, ArrowDown: -1 }[event.key];
		if (step && onchange) {
			event.preventDefault();
			onchange(Math.min(maxRating, Math.max(1, (value ?? 0) + step)));
		}
	}
</script>

{#snippet star(fill: number)}
	<span class="relative inline-block {size}">
		<Star class="absolute inset-0 {size} text-current opacity-30" aria-hidden="true" />
		{#if fill > 0}
			<span class="absolute inset-y-0 left-0 overflow-hidden" style:width="{fill * 100}%">
				<Star class="{size} fill-amber-500 text-amber-500" aria-hidden="true" />
			</span>
		{/if}
	</span>
{/snippet}

{#if onchange}
	<div
		class="inline-flex"
		role="radiogroup"
		aria-label={m.rating()}
		tabindex={disabled ? -1 : 0}
		onkeydown={pressed}
		onpointerleave={() => (pointed = undefined)}
	>
		{#each stars as position (position)}
			<span class="relative inline-flex">
				{@render star(Math.min(1, Math.max(0, (shown - (position - 1) * 2) / 2)))}
				{#each [position * 2 - 1, position * 2] as rating (rating)}
					<button
						type="button"
						class={[
							'absolute inset-y-0 w-1/2 cursor-pointer disabled:cursor-default',
							rating % 2 ? 'left-0' : 'right-0'
						]}
						role="radio"
						aria-checked={value === rating}
						aria-label={ratingLabel(rating)}
						tabindex={-1}
						{disabled}
						onpointerenter={() => (pointed = rating)}
						onclick={() => onchange(rating)}
					></button>
				{/each}
			</span>
		{/each}
	</div>
{:else if value}
	<span class="inline-flex" role="img" aria-label={ratingLabel(value)}>
		{#each stars as position (position)}
			{@render star(Math.min(1, Math.max(0, (value - (position - 1) * 2) / 2)))}
		{/each}
	</span>
{/if}
