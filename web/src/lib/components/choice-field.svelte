<script lang="ts" generics="T extends string">
	import SteadyText from '#lib/components/steady-text.svelte';
	import { Label } from '#lib/components/ui/label/index.js';
	import * as RadioGroup from '#lib/components/ui/radio-group/index.js';

	let {
		value = $bindable(),
		name,
		legend,
		description,
		options,
		disabled = false
	}: {
		value: T;
		name: string;
		legend: string;
		description?: string;
		options: { value: T; label: string; hint?: string; lang?: string }[];
		disabled?: boolean;
	} = $props();
</script>

<fieldset
	data-slot="choice"
	class="grid gap-3"
	{disabled}
	aria-describedby={description ? `${name}-description` : undefined}
>
	<legend class={['text-sm font-medium', description ? 'mb-1' : 'mb-3']}>{legend}</legend>
	{#if description}
		<p id="{name}-description" class="text-sm text-muted-foreground">
			<SteadyText text={description} />
		</p>
	{/if}
	<RadioGroup.Root
		bind:value={() => value, (chosen) => (value = chosen as T)}
		class="grid gap-3 pointer-coarse:gap-6"
		{disabled}
	>
		{#each options as option (option.value)}
			<div class="flex items-start gap-3">
				<RadioGroup.Item value={option.value} id="{name}-{option.value}" />
				<div class="grid gap-1">
					<Label for="{name}-{option.value}" lang={option.lang}>{option.label}</Label>
					{#if option.hint}
						<p class="text-sm text-muted-foreground"><SteadyText text={option.hint} /></p>
					{/if}
				</div>
			</div>
		{/each}
	</RadioGroup.Root>
</fieldset>
