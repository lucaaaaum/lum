<!-- @component The typeface of the text: a dialog lists them, each setting the same line in its own face, so the reader chooses by seeing the text, not a name (DESIGN.md R113). -->
<script lang="ts">
	import { Check } from '@lucide/svelte';
	import DialogField from '#lib/components/dialog-field.svelte';
	import { m } from '#lib/paraglide/messages.js';
	import { loadTypeface } from './typefaces.js';
	import { fontFamilyOf, type Typeface } from './typography.js';

	let { value = $bindable(), id }: { value: Typeface; id: string } = $props();

	const options: { value: Typeface; label: string; hint?: string }[] = $derived([
		{ value: 'serif', label: m.reader_typeface_serif() },
		{ value: 'sans_serif', label: m.reader_typeface_sans_serif() },
		{ value: 'literata', label: 'Literata' },
		{
			value: 'atkinson_hyperlegible',
			label: 'Atkinson Hyperlegible',
			hint: m.reader_typeface_atkinson_hint()
		},
		{ value: 'open_dyslexic', label: 'OpenDyslexic', hint: m.reader_typeface_open_dyslexic_hint() },
		{
			value: 'publisher',
			label: m.reader_typeface_publisher(),
			hint: m.reader_typeface_publisher_hint()
		}
	]);
	const label = $derived(options.find((option) => option.value === value)?.label);

	let open = $state(false);
	$effect(() => {
		if (open) {
			for (const option of options) {
				loadTypeface(option.value).catch(() => {});
			}
		}
	});

	function choose(typeface: Typeface) {
		value = typeface;
		open = false;
	}
</script>

<DialogField bind:open {id} label={m.reader_typeface()}>
	{#snippet chosen()}
		<span class="truncate text-base" style:font-family={fontFamilyOf(value)}>{label}</span>
	{/snippet}
	<div role="group" aria-label={m.reader_typeface()} class="grid gap-2">
		{#each options as option (option.value)}
			<div
				data-slot="specimen"
				data-chosen={value === option.value || undefined}
				class="relative grid gap-1 rounded-md p-3"
			>
				<!-- The button covers the card, and is named by the typeface alone: the line is the same in every one. -->
				<button
					type="button"
					class="flex items-center gap-2 text-left text-sm outline-none after:absolute after:inset-0"
					aria-pressed={value === option.value}
					aria-describedby={option.hint && `${id}-${option.value}-hint`}
					onclick={() => choose(option.value)}
				>
					<span class={['flex-1', value === option.value && 'font-semibold']}>{option.label}</span>
					{#if value === option.value}<Check class="size-4" aria-hidden="true" />{/if}
				</button>
				<p
					data-slot="specimen-text"
					class="line-clamp-2 text-lg leading-snug"
					style:font-family={fontFamilyOf(option.value)}
					aria-hidden="true"
				>
					{m.reader_text_sample()}
				</p>
				{#if option.hint}
					<p id="{id}-{option.value}-hint" class="text-xs text-muted-foreground">{option.hint}</p>
				{/if}
			</div>
		{/each}
	</div>
</DialogField>
