<!-- @component The colors of the page: a dialog shows a passage of the book in the colors being chosen, as they change, and only its button puts them in use. -->
<script lang="ts">
	import { RadioGroup } from 'bits-ui';
	import { announced } from '#lib/announcer.svelte.js';
	import ColorPicker from '#lib/components/color-picker.svelte';
	import DialogField from '#lib/components/dialog-field.svelte';
	import SteadyLabel from '#lib/components/steady-label.svelte';
	import { Button } from '#lib/components/ui/button/index.js';
	import { m } from '#lib/paraglide/messages.js';
	import { getLocale } from '#lib/paraglide/runtime.js';
	import TextSample from './text-sample.svelte';
	import {
		colorsOf,
		contrastOf,
		palettes,
		type Colors,
		type Palette,
		type Typography
	} from './typography.js';

	let {
		value = $bindable(),
		text = $bindable(),
		background = $bindable(),
		typography,
		id
	}: {
		value: Palette;
		/** The colors of the custom palette. */
		text: string;
		background: string;
		/** How the text looks, which the passage follows. */
		typography: Typography;
		id: string;
	} = $props();

	let open = $state(false);
	let draft = $state<{ palette: Palette } & Colors>({ palette: 'paper', ...palettes.paper });
	const shown = $derived({
		...typography,
		palette: draft.palette,
		text_color: draft.text,
		background_color: draft.background
	});

	const names: Record<Palette, string> = $derived({
		paper: m.reader_palette_paper(),
		white: m.reader_palette_white(),
		sepia: m.reader_palette_sepia(),
		night: m.reader_palette_night(),
		custom: m.reader_palette_custom()
	});
	const inUse = $derived(colorsOf(typography));
	const options = $derived(
		(Object.keys(names) as Palette[]).map((palette) => ({
			value: palette,
			label: names[palette],
			...(palette === 'custom'
				? { text: draft.text, background: draft.background }
				: palettes[palette])
		}))
	);

	/** The contrast WCAG 2.2 asks of text, success criterion 1.4.3. */
	const enoughContrast = 4.5;
	const contrast = $derived(contrastOf(draft));
	const shownContrast = $derived(
		new Intl.NumberFormat(getLocale(), { maximumFractionDigits: 1 }).format(contrast)
	);

	function start(opened: boolean) {
		if (opened) {
			draft = { palette: value, text, background };
		}
		open = opened;
	}

	function use() {
		value = draft.palette;
		text = draft.text;
		background = draft.background;
		open = false;
	}
</script>

<DialogField bind:open={() => open, start} {id} label={m.reader_palette()}>
	{#snippet chosen()}
		<span
			class="grid size-6 shrink-0 place-items-center rounded border"
			style:background={inUse.background}
			aria-hidden="true"
		>
			<span class="size-2.5 rounded-full" style:background={inUse.text}></span>
		</span>
		<span class="truncate">{names[value]}</span>
	{/snippet}
	<div class="grid h-40 items-start overflow-hidden"><TextSample typography={shown} /></div>
	<RadioGroup.Root
		bind:value={() => draft.palette, (chosen) => (draft.palette = chosen as Palette)}
		aria-label={m.reader_palette()}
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
	{#if draft.palette === 'custom'}
		<div class="grid gap-6 sm:grid-cols-2">
			<ColorPicker bind:value={draft.text} id="{id}-text" label={m.reader_text_color()} />
			<ColorPicker
				bind:value={draft.background}
				id="{id}-background"
				label={m.reader_background_color()}
			/>
		</div>
		{#if contrast < enoughContrast}
			<p class="text-sm" {@attach announced()}>
				{m.reader_low_contrast({ contrast: shownContrast })}
			</p>
		{/if}
	{/if}
	<div class="flex flex-wrap justify-end gap-3">
		<Button variant="ghost" onclick={() => (open = false)}>
			<SteadyLabel label={m.cancel()} />
		</Button>
		<Button onclick={use}><SteadyLabel label={m.reader_palette_use()} /></Button>
	</div>
</DialogField>
