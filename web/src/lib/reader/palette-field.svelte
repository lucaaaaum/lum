<!-- @component The colors of the page, each choice drawn in its own; custom ones are picked, with a warning when they are hard to read. -->
<script lang="ts">
	import { announced } from '#lib/announcer.svelte.js';
	import { RadioGroup } from 'bits-ui';
	import { Label } from '#lib/components/ui/label/index.js';
	import { m } from '#lib/paraglide/messages.js';
	import { getLocale } from '#lib/paraglide/runtime.js';
	import { contrastOf, palettes, type Palette } from './typography.js';

	let {
		value = $bindable(),
		text = $bindable(),
		background = $bindable(),
		name
	}: {
		value: Palette;
		/** The colors of the custom palette. */
		text: string;
		background: string;
		name: string;
	} = $props();

	const options = $derived([
		{ value: 'paper' as const, label: m.reader_palette_paper(), ...palettes.paper },
		{ value: 'white' as const, label: m.reader_palette_white(), ...palettes.white },
		{ value: 'sepia' as const, label: m.reader_palette_sepia(), ...palettes.sepia },
		{ value: 'night' as const, label: m.reader_palette_night(), ...palettes.night },
		{ value: 'custom' as const, label: m.reader_palette_custom(), text, background }
	]);

	/** The contrast WCAG 2.2 asks of text, success criterion 1.4.3. */
	const enoughContrast = 4.5;
	const contrast = $derived(contrastOf({ text, background }));
	const shownContrast = $derived(
		new Intl.NumberFormat(getLocale(), { maximumFractionDigits: 1 }).format(contrast)
	);
</script>

<fieldset class="grid gap-3">
	<legend class="mb-3 text-sm font-medium">{m.reader_palette()}</legend>
	<RadioGroup.Root
		bind:value={() => value, (chosen) => (value = chosen as Palette)}
		{name}
		class="grid grid-cols-3 gap-2"
	>
		{#each options as option (option.value)}
			<RadioGroup.Item
				value={option.value}
				class="grid min-h-14 place-items-center rounded-lg border p-2 text-sm font-medium outline-none focus-visible:ring-3 focus-visible:ring-ring/50 data-[state=checked]:border-primary data-[state=checked]:ring-2 data-[state=checked]:ring-primary"
				style="color: {option.text}; background-color: {option.background}"
			>
				{option.label}
			</RadioGroup.Item>
		{/each}
	</RadioGroup.Root>
	{#if value === 'custom'}
		<div class="flex flex-wrap gap-x-8 gap-y-3">
			<div class="flex items-center gap-2">
				<input
					id="{name}-text"
					type="color"
					class="h-9 w-12 cursor-pointer rounded border bg-transparent p-1"
					bind:value={text}
				/>
				<Label for="{name}-text">{m.reader_text_color()}</Label>
			</div>
			<div class="flex items-center gap-2">
				<input
					id="{name}-background"
					type="color"
					class="h-9 w-12 cursor-pointer rounded border bg-transparent p-1"
					bind:value={background}
				/>
				<Label for="{name}-background">{m.reader_background_color()}</Label>
			</div>
		</div>
	{/if}
	<p class="text-sm" {@attach announced()}>
		{#if value === 'custom' && contrast < enoughContrast}
			{m.reader_low_contrast({ contrast: shownContrast })}
		{/if}
	</p>
</fieldset>
