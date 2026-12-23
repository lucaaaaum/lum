<script lang="ts">
	import { tick } from 'svelte';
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

	const buttons: HTMLButtonElement[] = [];
	// The APG's Radio Group: one tab stop, on the chosen half star or the first,
	// and the arrows move the choice by half a star, wrapping at the ends,
	// with focus following it. In a right-to-left page the horizontal arrows
	// keep their direction on screen.
	const tabStop = $derived(value ?? 1);

	async function pressed(event: KeyboardEvent, rating: number) {
		const forward = getComputedStyle(event.currentTarget as Element).direction === 'rtl' ? -1 : 1;
		const step = {
			ArrowRight: forward,
			ArrowDown: 1,
			ArrowLeft: -forward,
			ArrowUp: -1
		}[event.key];
		const to =
			event.key === 'Home'
				? 1
				: event.key === 'End'
					? maxRating
					: step
						? ((rating - 1 + step + maxRating) % maxRating) + 1
						: undefined;
		if (to === undefined || !onchange) {
			return;
		}
		event.preventDefault();
		onchange(to);
		await tick();
		buttons[to]?.focus();
	}
</script>

{#snippet star(fill: number)}
	<span class="relative inline-block {size}">
		<Star class="absolute inset-0 {size} text-muted-foreground" aria-hidden="true" />
		{#if fill > 0}
			<span class="absolute inset-y-0 left-0 overflow-hidden" style:width="{fill * 100}%">
				<Star
					class="{size} fill-amber-600 text-amber-600 dark:fill-amber-500 dark:text-amber-500"
					aria-hidden="true"
				/>
			</span>
		{/if}
	</span>
{/snippet}

{#if onchange}
	<!-- The radios hold the tab stop, as the APG's Radio Group asks, so the
	group itself takes none. -->
	<!-- svelte-ignore a11y_interactive_supports_focus -->
	<div
		class="inline-flex"
		role="radiogroup"
		aria-label={m.rating()}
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
						tabindex={rating === tabStop && !disabled ? 0 : -1}
						{disabled}
						bind:this={buttons[rating]}
						onkeydown={(event) => pressed(event, rating)}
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
