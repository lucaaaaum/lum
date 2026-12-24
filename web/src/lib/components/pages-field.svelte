<script lang="ts">
	import SteadyText from '#lib/components/steady-text.svelte';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Label } from '#lib/components/ui/label/index.js';

	let {
		value = $bindable(),
		id,
		label,
		hint,
		max,
		disabled = false
	}: {
		value: number;
		id: string;
		label: string;
		hint?: string;
		max?: number;
		disabled?: boolean;
	} = $props();
</script>

<div class="grid max-w-md min-w-0 content-start gap-2">
	<div class="grid content-start gap-1">
		<Label for={id}><SteadyText text={label} /></Label>
		{#if hint}
			<p id="{id}-hint" class="text-sm text-muted-foreground"><SteadyText text={hint} /></p>
		{/if}
	</div>
	<Input
		{id}
		type="number"
		class="w-24"
		bind:value
		min={0}
		{max}
		step={1}
		required
		{disabled}
		aria-describedby={hint ? `${id}-hint` : undefined}
	/>
</div>
