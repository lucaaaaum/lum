<script lang="ts">
	import SteadyText from '#lib/components/steady-text.svelte';
	import SavedMark from '#lib/components/saved-mark.svelte';
	import { Label } from '#lib/components/ui/label/index.js';
	import { Switch } from '#lib/components/ui/switch/index.js';

	let {
		checked = $bindable(),
		id,
		label,
		hint,
		saved = false,
		disabled = false
	}: {
		checked: boolean;
		id: string;
		label: string;
		hint?: string;
		/** Whether it was just saved on its own, outside a form. */
		saved?: boolean;
		disabled?: boolean;
	} = $props();
</script>

<div class="grid max-w-md min-w-0 grid-cols-[auto_minmax(0,1fr)] items-start gap-3">
	<Switch
		{id}
		bind:checked
		class="mt-0.5"
		{disabled}
		aria-describedby={hint ? `${id}-hint` : undefined}
	/>
	<div class="grid gap-1">
		<div class="flex flex-wrap items-center gap-x-3 gap-y-1">
			<Label for={id}><SteadyText text={label} /></Label>
			{#if saved}<SavedMark />{/if}
		</div>
		{#if hint}
			<p id="{id}-hint" class="text-sm text-muted-foreground"><SteadyText text={hint} /></p>
		{/if}
	</div>
</div>
