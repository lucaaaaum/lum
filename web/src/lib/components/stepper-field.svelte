<!-- @component A number typed, or changed a step at a time. -->
<script lang="ts">
	import { Minus, Plus } from '@lucide/svelte';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import { m } from '#lib/paraglide/messages.js';

	let {
		value = $bindable(),
		id,
		label,
		unit,
		min,
		step
	}: {
		value: number;
		id: string;
		label: string;
		unit?: string;
		min: number;
		/** How much each button changes the value; any other may be typed. */
		step: number;
	} = $props();

	// Steps land on round values even from one typed between them.
	function stepped(direction: 1 | -1): number {
		const steps = value / step;
		const next = direction > 0 ? Math.floor(steps + 1.001) : Math.ceil(steps - 1.001);
		return Math.max(min, Number((next * step).toFixed(2)));
	}
</script>

<div class="grid gap-2">
	<Label for={id}>{label}</Label>
	<div class="flex items-center gap-2">
		<Button
			variant="outline"
			size="icon"
			aria-label={m.decrease({ label })}
			disabled={value <= min}
			onclick={() => (value = stepped(-1))}
		>
			<Minus />
		</Button>
		<Input {id} type="number" class="w-20 text-center" bind:value {min} step="any" required />
		{#if unit}<span class="text-sm text-muted-foreground">{unit}</span>{/if}
		<Button
			variant="outline"
			size="icon"
			aria-label={m.increase({ label })}
			onclick={() => (value = stepped(1))}
		>
			<Plus />
		</Button>
	</div>
</div>
