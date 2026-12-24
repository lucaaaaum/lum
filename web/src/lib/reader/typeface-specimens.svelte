<script lang="ts" generics="T extends string">
	import { onMount } from 'svelte';
	import { m } from '#lib/paraglide/messages.js';
	import { fontFamilyOf } from './typography.js';
	import { loadTypeface } from './typefaces.js';

	/**
	 * The typefaces as a printer's specimen cards, each setting the same line
	 * of text in its own face, so the reader chooses by seeing the text, not a
	 * name (DESIGN.md R113, O9). It is one choice of native radio buttons, and
	 * each card keeps its explanation in sight (R111).
	 */
	let {
		value = $bindable(),
		id,
		options
	}: {
		value: T;
		id: string;
		options: { value: T; label: string; hint?: string }[];
	} = $props();

	onMount(() => {
		for (const option of options) {
			loadTypeface(option.value as Parameters<typeof loadTypeface>[0]).catch(() => {});
		}
	});
</script>

<fieldset class="grid gap-2">
	<legend class="mb-1 text-sm font-medium">{m.reader_typeface()}</legend>
	<div class="grid gap-2">
		{#each options as option (option.value)}
			<label
				data-slot="specimen"
				data-chosen={value === option.value || undefined}
				class="grid cursor-pointer gap-1 rounded-md p-3"
			>
				<span class="flex items-center gap-2 text-sm">
					<input
						type="radio"
						name={id}
						value={option.value}
						bind:group={value}
						class="accent-current"
					/>
					<span class={[value === option.value && 'font-semibold']}>{option.label}</span>
				</span>
				<span
					data-slot="specimen-text"
					class="line-clamp-2 text-lg leading-snug"
					style:font-family={fontFamilyOf(option.value as Parameters<typeof fontFamilyOf>[0])}
					aria-hidden="true"
				>
					{m.reader_text_sample()}
				</span>
				{#if option.hint}<span class="text-xs text-muted-foreground">{option.hint}</span>{/if}
			</label>
		{/each}
	</div>
</fieldset>
