<!-- @component Picks a color by hue, strength and lightness, which change it as they are dragged (DESIGN.md R13), or by its code. The browser's own picker differs in each and may only answer once closed. -->
<script lang="ts">
	import { hexOf, hslOf, typedColor, type Hsl } from '#lib/colors.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import { m } from '#lib/paraglide/messages.js';

	let { value = $bindable(), id, label }: { value: string; id: string; label: string } = $props();

	// A gray has no hue and black no strength: what the user picked is kept, so
	// passing through either loses neither.
	let picked = $state.raw<Hsl>();
	const hsl = $derived(picked && hexOf(picked) === value ? picked : hslOf(value));

	const sliders = $derived([
		{
			part: 'hue' as const,
			label: m.color_hue(),
			max: 360,
			track: 'red, yellow, lime, cyan, blue, magenta, red'
		},
		{
			part: 'saturation' as const,
			label: m.color_saturation(),
			max: 100,
			track: `${hexOf({ ...hsl, saturation: 0 })}, ${hexOf({ ...hsl, saturation: 100 })}`
		},
		{
			part: 'lightness' as const,
			label: m.color_lightness(),
			max: 100,
			track: `black, ${hexOf({ ...hsl, lightness: 50 })}, white`
		}
	]);

	function pick(part: keyof Hsl, amount: number) {
		picked = { ...hsl, [part]: amount };
		value = hexOf(picked);
	}

	function type(text: string) {
		value = typedColor(text) ?? value;
	}
</script>

<fieldset class="grid content-start gap-3">
	<legend class="mb-2 text-sm font-medium">{label}</legend>
	<div class="flex items-center gap-2">
		<span class="size-9 shrink-0 rounded-md border" style:background={value} aria-hidden="true"
		></span>
		<Input
			class="w-28 font-mono"
			value={value.toUpperCase()}
			maxlength={7}
			spellcheck={false}
			autocapitalize="none"
			aria-label={m.color_code({ color: label })}
			oninput={(event) => type(event.currentTarget.value)}
			onblur={(event) => (event.currentTarget.value = value.toUpperCase())}
		/>
	</div>
	{#each sliders as slider (slider.part)}
		<div class="grid gap-1">
			<Label for="{id}-{slider.part}" class="text-xs font-normal">{slider.label}</Label>
			<input
				id="{id}-{slider.part}"
				type="range"
				data-slot="color-slider"
				min={0}
				max={slider.max}
				step={1}
				value={Math.round(hsl[slider.part])}
				style:--track="linear-gradient(90deg, {slider.track})"
				oninput={(event) => pick(slider.part, event.currentTarget.valueAsNumber)}
			/>
		</div>
	{/each}
</fieldset>
