<!-- @component How many columns a page shows, each choice drawn as the page it gives. -->
<script lang="ts">
	import { announced } from '#lib/announcer.svelte.js';
	import { RadioGroup } from 'bits-ui';
	import { m } from '#lib/paraglide/messages.js';
	import {
		columnsThatFit,
		fontFamilyOf,
		narrowestColumnOf,
		textSizeOf,
		type Typography
	} from './typography.js';

	let {
		value = $bindable(),
		name,
		typography
	}: {
		value: number;
		name: string;
		/** How the text looks, which decides how many columns fit this screen. */
		typography: Typography;
	} = $props();

	const options = [1, 2, 3, 4];
	const lines = [12, 18, 24, 30, 36, 42];

	let screenWidth = $state(0);
	let narrowest = $state(0);
	const shown = $derived(columnsThatFit(value, screenWidth, narrowest));

	function columnsOf(count: number): { from: number; to: number }[] {
		const width = 64 / count;
		return Array.from({ length: count }, (_, i) => ({
			from: 8 + i * width + 3,
			to: 8 + (i + 1) * width - 3
		}));
	}
</script>

<svelte:window bind:innerWidth={screenWidth} />

<fieldset class="grid gap-3" aria-describedby="{name}-hint">
	<legend class="mb-1 text-sm font-medium">{m.reader_columns()}</legend>
	<p id="{name}-hint" class="text-sm text-muted-foreground">{m.reader_columns_hint()}</p>
	<RadioGroup.Root
		bind:value={() => String(value), (chosen) => (value = Number(chosen))}
		{name}
		class="grid grid-cols-4 gap-2"
	>
		{#each options as count (count)}
			<RadioGroup.Item
				value={String(count)}
				class="grid justify-items-center gap-1 rounded-lg border p-2 outline-none hover:bg-accent focus-visible:ring-3 focus-visible:ring-ring/50 data-[state=checked]:border-primary data-[state=checked]:ring-1 data-[state=checked]:ring-primary"
			>
				<svg
					viewBox="0 0 80 54"
					class="w-full text-muted-foreground"
					fill="none"
					stroke="currentColor"
					stroke-linecap="round"
					aria-hidden="true"
				>
					<rect x="6" y="4" width="68" height="46" rx="2" class="fill-background" />
					{#each columnsOf(count) as column (column.from)}
						{#each lines as y (y)}
							<line x1={column.from} x2={column.to} y1={y} y2={y} stroke-opacity="0.6" />
						{/each}
					{/each}
				</svg>
				<span class="text-sm font-medium">{count}</span>
			</RadioGroup.Item>
		{/each}
	</RadioGroup.Root>
	<div class="h-0 overflow-hidden" aria-hidden="true">
		<div
			style:width={narrowestColumnOf(typography)}
			style:font-family={fontFamilyOf(typography.typeface)}
			style:font-size="{textSizeOf(typography.font_size)}rem"
			bind:clientWidth={narrowest}
		></div>
	</div>
	<p class="text-sm" {@attach announced()}>
		{#if narrowest > 0 && shown < value}{m.reader_columns_fewer({ chosen: value, shown })}{/if}
	</p>
</fieldset>
